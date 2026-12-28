package appdrv

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// InstallOfficialApp downloads and extracts an official open-source app directly into docRoot.
func InstallOfficialApp(appID, docRoot, gitURL, version string) (string, error) {
	if docRoot == "" || !strings.HasPrefix(filepath.Clean(docRoot), "/home/") {
		return "", errors.New("doc_root must be inside /home/")
	}
	if err := os.MkdirAll(docRoot, 0o755); err != nil {
		return "", err
	}

	switch appID {
	case "wordpress":
		f, err := os.CreateTemp("", "wp-*.tar.gz")
		if err != nil {
			return "", err
		}
		tmp := f.Name()
		_ = f.Close()
		defer os.Remove(tmp)
		if out, err := exec.Command("curl", "-fsSL", "https://wordpress.org/latest.tar.gz", "-o", tmp).CombinedOutput(); err != nil {
			return "", fmt.Errorf("download wordpress.org: %s: %w", string(out), err)
		}
		if out, err := exec.Command("tar", "-xzf", tmp, "-C", docRoot, "--strip-components=1").CombinedOutput(); err != nil {
			return "", fmt.Errorf("extract wordpress: %s: %w", string(out), err)
		}
		return "WordPress resmi (wordpress.org/latest.tar.gz) berhasil dipasang di " + docRoot, nil

	case "laravel":
		branch := "HEAD"
		switch version {
		case "13.x", "12.x", "11.x":
			branch = "refs/heads/" + version
		case "":
			branch = "HEAD"
		default:
			return "", fmt.Errorf("unsupported laravel version: %s", version)
		}
		url := fmt.Sprintf("https://github.com/laravel/laravel/archive/%s.tar.gz", branch)
		f, err := os.CreateTemp("", "laravel-*.tar.gz")
		if err != nil {
			return "", err
		}
		tmp := f.Name()
		_ = f.Close()
		defer os.Remove(tmp)
		if out, err := exec.Command("curl", "-fsSL", url, "-o", tmp).CombinedOutput(); err != nil {
			return "", fmt.Errorf("download laravel: %s: %w", string(out), err)
		}
		if out, err := exec.Command("tar", "-xzf", tmp, "-C", docRoot, "--strip-components=1").CombinedOutput(); err != nil {
			return "", fmt.Errorf("extract laravel: %s: %w", string(out), err)
		}
		if version == "" {
			version = "terbaru"
		}
		return "Laravel " + version + " resmi (github.com/laravel/laravel) berhasil dipasang di " + docRoot, nil

	case "adminer":
		outPath := filepath.Join(docRoot, "adminer.php")
		if out, err := exec.Command("curl", "-fsSL", "https://www.adminer.org/latest.php", "-o", outPath).CombinedOutput(); err != nil {
			return "", fmt.Errorf("download adminer: %s: %w", string(out), err)
		}
		return "Adminer resmi (adminer.org/latest.php) berhasil dipasang di " + outPath, nil

	case "git":
		if !strings.HasPrefix(gitURL, "https://") || strings.ContainsAny(gitURL, " ;|&$`\"'") {
			return "", errors.New("git_url must be a valid https:// repository URL")
		}
		if _, err := exec.LookPath("git"); err != nil {
			return "", errors.New("git is not installed on server")
		}
		targetDir := filepath.Join(docRoot, "repo")
		if out, err := exec.Command("git", "clone", "--depth", "1", gitURL, targetDir).CombinedOutput(); err != nil {
			return "", fmt.Errorf("git clone: %s: %w", string(out), err)
		}
		return "Repository berhasil di-clone ke " + targetDir, nil

	default:
		return "", fmt.Errorf("unsupported app: %s", appID)
	}
}
