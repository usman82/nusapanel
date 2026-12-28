package osdrv

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

var (
	repoRe = regexp.MustCompile(`^[a-zA-Z0-9_.-]+/[a-zA-Z0-9_.-]+$`)
	tagRe  = regexp.MustCompile(`^v?[0-9]+\.[0-9]+\.[0-9]+([.-][a-zA-Z0-9]+)?$`)
)

func SelfUpdatePanel(repo, tag string) (string, error) {
	repo = strings.TrimSpace(repo)
	tag = strings.TrimSpace(tag)
	if !repoRe.MatchString(repo) {
		return "", fmt.Errorf("format repo tidak valid")
	}
	if !tagRe.MatchString(tag) {
		return "", fmt.Errorf("format tag versi tidak valid")
	}
	arch := runtime.GOARCH
	if arch != "amd64" && arch != "arm64" {
		return "", fmt.Errorf("arsitektur %s belum didukung untuk auto-update", arch)
	}

	sumsURL := fmt.Sprintf("https://github.com/%s/releases/download/%s/SHA256SUMS", repo, tag)
	sumsBody, err := httpGetBytes(sumsURL, 1<<20)
	if err != nil {
		return "", fmt.Errorf("gagal mengunduh SHA256SUMS untuk %s (pastikan rilis memiliki SHA256SUMS): %w", tag, err)
	}

	sums := parseSHA256Sums(string(sumsBody))
	agentAsset := "panel-agent-linux-" + arch
	webAsset := "panel-web-linux-" + arch
	wantAgentSum := sums[agentAsset]
	wantWebSum := sums[webAsset]
	if wantAgentSum == "" || wantWebSum == "" {
		return "", fmt.Errorf("checksum untuk %s/%s tidak ditemukan di SHA256SUMS", agentAsset, webAsset)
	}

	binDir := "/usr/local/bin"
	if exe, err := os.Executable(); err == nil {
		binDir = filepath.Dir(exe)
	}
	agentDst := filepath.Join(binDir, "panel-agent")
	webDst := filepath.Join(binDir, "panel-web")
	agentTmp := agentDst + ".new"
	webTmp := webDst + ".new"

	agentURL := fmt.Sprintf("https://github.com/%s/releases/download/%s/%s", repo, tag, agentAsset)
	webURL := fmt.Sprintf("https://github.com/%s/releases/download/%s/%s", repo, tag, webAsset)

	if err := downloadAndVerify(agentURL, agentTmp, wantAgentSum); err != nil {
		_ = os.Remove(agentTmp)
		return "", fmt.Errorf("verifikasi panel-agent gagal: %w", err)
	}
	if err := downloadAndVerify(webURL, webTmp, wantWebSum); err != nil {
		_ = os.Remove(agentTmp)
		_ = os.Remove(webTmp)
		return "", fmt.Errorf("verifikasi panel-web gagal: %w", err)
	}

	if err := os.Rename(agentTmp, agentDst); err != nil {
		_ = os.Remove(agentTmp)
		_ = os.Remove(webTmp)
		return "", fmt.Errorf("gagal mengganti binary panel-agent: %w", err)
	}
	if err := os.Rename(webTmp, webDst); err != nil {
		_ = os.Remove(webTmp)
		return "", fmt.Errorf("gagal mengganti binary panel-web: %w", err)
	}

	// Schedule restart 2s later so HTTP response returns cleanly to the browser first.
	if _, err := exec.LookPath("systemd-run"); err == nil {
		_ = exec.Command("systemd-run", "--on-active=2s", "--unit=nusapanel-self-update-restart", "systemctl", "restart", "panel-agent", "panel-web").Run()
	}

	return fmt.Sprintf("NusaPanel %s berhasil diverifikasi SHA-256 dan dipasang. Panel sedang restart (±3 detik)...", tag), nil
}

func parseSHA256Sums(raw string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(raw, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && len(fields[0]) == 64 {
			name := filepath.Base(strings.TrimPrefix(fields[1], "*"))
			out[name] = strings.ToLower(fields[0])
		}
	}
	return out
}

func httpGetBytes(url string, maxBytes int64) ([]byte, error) {
	client := &http.Client{Timeout: 25 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, maxBytes))
}

func downloadAndVerify(url, dstPath, wantHex string) error {
	client := &http.Client{Timeout: 90 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	f, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	h := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, 128<<20))
	closeErr := f.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	gotHex := hex.EncodeToString(h.Sum(nil))
	if gotHex != strings.ToLower(wantHex) {
		return fmt.Errorf("checksum mismatch (got %s, want %s)", gotHex, wantHex)
	}
	return nil
}
