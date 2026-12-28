package ftpdrv

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"strings"
)

var ftpUserRegex = regexp.MustCompile(`^[a-zA-Z0-9._-]{3,32}$`)

const purePasswdFile = "/etc/pure-ftpd/pureftpd.passwd"

// CreateVirtualUser provisions a chrooted Pure-FTPd virtual user mapped to a non-root system user.
func CreateVirtualUser(ftpUser, sysUser, homeDir, password string) error {
	if !ftpUserRegex.MatchString(ftpUser) {
		return errors.New("invalid ftp username")
	}
	if len(password) < 8 {
		return errors.New("ftp password min 8 chars")
	}

	// Ensure non-root system user exists; fallback to www-data if missing
	if sysUser == "" || sysUser == "root" {
		sysUser = "www-data"
	}
	if _, err := user.Lookup(sysUser); err != nil {
		if _, err2 := user.Lookup("www-data"); err2 == nil {
			sysUser = "www-data"
		} else {
			sysUser = "nobody"
		}
	}

	if err := os.MkdirAll(homeDir, 0o755); err != nil {
		return fmt.Errorf("mkdir ftp home: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(purePasswdFile), 0o755); err != nil {
		return err
	}
	if _, err := os.Stat(purePasswdFile); os.IsNotExist(err) {
		if f, err := os.OpenFile(purePasswdFile, os.O_CREATE|os.O_RDWR, 0o600); err == nil {
			_ = f.Close()
		}
	}

	cmd := exec.Command("pure-pw", "useradd", ftpUser, "-f", purePasswdFile, "-u", sysUser, "-g", sysUser, "-d", homeDir, "-m")
	cmd.Stdin = strings.NewReader(password + "\n" + password + "\n")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("pure-pw useradd: %s: %w", string(out), err)
	}
	return nil
}

func DeleteVirtualUser(ftpUser string) error {
	if !ftpUserRegex.MatchString(ftpUser) {
		return errors.New("invalid ftp username")
	}
	out, err := exec.Command("pure-pw", "userdel", ftpUser, "-f", purePasswdFile, "-m").CombinedOutput()
	if err != nil {
		return fmt.Errorf("pure-pw userdel: %s: %w", string(out), err)
	}
	return nil
}
