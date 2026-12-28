package main

import (
	"bufio"
	"encoding/json"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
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

	// Restrict socket permissions so only paneluser/root group can access it.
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

func handleConn(conn net.Conn, router *agent.Router) {
	defer conn.Close()
	_ = conn.SetReadDeadline(time.Now().Add(15 * time.Second))
	reader := bufio.NewReader(io.LimitReader(conn, 2<<20))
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
