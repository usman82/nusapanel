package main

import (
	"bufio"
	"encoding/json"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"os/user"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"webpanel/internal/agent"
	"webpanel/internal/config"
	"webpanel/internal/ipc"
)

func main() {
	cfg := config.Load()

	sockDir := filepath.Dir(cfg.SocketPath)
	if err := os.MkdirAll(sockDir, 0o750); err != nil {
		log.Fatalf("create socket dir: %v", err)
	}
	_ = os.Remove(cfg.SocketPath)

	ln, err := net.Listen("unix", cfg.SocketPath)
	if err != nil {
		log.Fatalf("listen unix socket %s: %v", cfg.SocketPath, err)
	}
	defer ln.Close()

	// Restrict socket permissions so paneluser/root group can access it.
	if grp, err := user.LookupGroup("paneluser"); err == nil {
		if gid, err := strconv.Atoi(grp.Gid); err == nil {
			if err := os.Chown(cfg.SocketPath, 0, gid); err != nil {
				log.Printf("warn: chown socket: %v", err)
			}
		}
	}
	if err := os.Chmod(cfg.SocketPath, 0o660); err != nil {
		log.Printf("warn: chmod socket: %v", err)
	}

	router := agent.NewRouter()
	log.Printf("panel-agent listening on %s", cfg.SocketPath)

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		_ = ln.Close()
		_ = os.Remove(cfg.SocketPath)
		os.Exit(0)
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("accept error: %v", err)
			continue
		}
		go handleConn(conn, router)
	}
}

func resolveAllowedUID() (uint32, bool) {
	if raw := os.Getenv("PANEL_ALLOWED_UID"); raw != "" {
		if id, err := strconv.ParseUint(raw, 10, 32); err == nil {
			return uint32(id), true
		}
	}
	if u, err := user.Lookup("paneluser"); err == nil {
		if id, err := strconv.ParseUint(u.Uid, 10, 32); err == nil {
			return uint32(id), true
		}
	}
	return 0, false
}

func verifyPeerCred(conn net.Conn, allowedUID uint32, hasAllowed bool) bool {
	uc, ok := conn.(*net.UnixConn)
	if !ok {
		return false
	}
	raw, err := uc.SyscallConn()
	if err != nil {
		return false
	}
	var cred *syscall.Ucred
	var credErr error
	if err := raw.Control(func(fd uintptr) {
		cred, credErr = syscall.GetsockoptUcred(int(fd), syscall.SOL_SOCKET, syscall.SO_PEERCRED)
	}); err != nil || credErr != nil || cred == nil {
		return false
	}
	if cred.Uid == 0 || cred.Uid == uint32(os.Getuid()) {
		return true
	}
	return hasAllowed && cred.Uid == allowedUID
}

func handleConn(conn net.Conn, router *agent.Router) {
	defer conn.Close()
	allowedUID, hasAllowed := resolveAllowedUID()
	if !verifyPeerCred(conn, allowedUID, hasAllowed) {
		return
	}
	_ = conn.SetReadDeadline(time.Now().Add(30 * time.Second))
	reader := bufio.NewReader(io.LimitReader(conn, 48<<20))
	line, err := reader.ReadBytes('\n')
	if err != nil {
		return
	}

	var req ipc.Request
	if err := json.Unmarshal(line, &req); err != nil {
		writeResp(conn, ipc.Response{OK: false, Error: "invalid json request"})
		return
	}

	resp := router.Dispatch(req)
	writeResp(conn, resp)
}

func writeResp(conn net.Conn, resp ipc.Response) {
	b, _ := json.Marshal(resp)
	_, _ = conn.Write(append(b, '\n'))
}
