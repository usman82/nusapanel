package filedrv

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type Entry struct {
	Name    string `json:"name"`
	IsDir   bool   `json:"is_dir"`
	Size    int64  `json:"size"`
	ModTime string `json:"mod_time"`
	Perms   string `json:"perms"`
}

// SafeJoin resolves relPath inside baseDir, rejects lexical traversal and symlink escapes.
func SafeJoin(baseDir, relPath string) (string, error) {
	cleanBase := filepath.Clean(baseDir)
	joined := filepath.Clean(filepath.Join(cleanBase, relPath))
	if joined != cleanBase && !strings.HasPrefix(joined, cleanBase+string(filepath.Separator)) {
		return "", errors.New("path traversal denied")
	}

	realBase, err := filepath.EvalSymlinks(cleanBase)
	if err != nil {
		// Base dir might not exist yet in unit tests or first-run; fall back to lexical check
		return joined, nil
	}

	// Walk up until we find an existing ancestor to resolve symlinks safely
	probe := joined
	var suffix []string
	for {
		if _, err := os.Lstat(probe); err == nil {
			resolved, err := filepath.EvalSymlinks(probe)
			if err != nil {
				return "", errors.New("symlink resolution failed")
			}
			if resolved != realBase && !strings.HasPrefix(resolved, realBase+string(filepath.Separator)) {
				return "", errors.New("symlink escape denied")
			}
			for i := len(suffix) - 1; i >= 0; i-- {
				resolved = filepath.Join(resolved, suffix[i])
			}
			return resolved, nil
		}
		parent := filepath.Dir(probe)
		if parent == probe {
			break
		}
		suffix = append(suffix, filepath.Base(probe))
		probe = parent
	}
	return joined, nil
}

func ListDir(baseDir, relPath string) ([]Entry, error) {
	target, err := SafeJoin(baseDir, relPath)
	if err != nil {
		return nil, err
	}
	items, err := os.ReadDir(target)
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, 0, len(items))
	for _, item := range items {
		info, err := item.Info()
		var size int64
		modTime := ""
		perms := ""
		if err == nil {
			size = info.Size()
			modTime = info.ModTime().Format("Jan 02 15:04")
			perms = info.Mode().String()
		}
		entries = append(entries, Entry{
			Name:    item.Name(),
			IsDir:   item.IsDir(),
			Size:    size,
			ModTime: modTime,
			Perms:   perms,
		})
	}
	return entries, nil
}

func ReadFile(baseDir, relPath string) (string, error) {
	target, err := SafeJoin(baseDir, relPath)
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(target)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func WriteBytes(baseDir, relPath string, data []byte) error {
	target, err := SafeJoin(baseDir, relPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, data, 0o644)
}

func WriteFile(baseDir, relPath, content string) error {
	return WriteBytes(baseDir, relPath, []byte(content))
}

func DeletePath(baseDir, relPath string) error {
	target, err := SafeJoin(baseDir, relPath)
	if err != nil {
		return err
	}
	realBase, err := filepath.EvalSymlinks(filepath.Clean(baseDir))
	if err == nil && target == realBase {
		return errors.New("cannot delete root directory")
	}
	if target == filepath.Clean(baseDir) {
		return errors.New("cannot delete root directory")
	}
	return os.RemoveAll(target)
}

func RenameOrMove(baseDir, srcRel, dstRel string) error {
	src, err := SafeJoin(baseDir, srcRel)
	if err != nil {
		return err
	}
	dst, err := SafeJoin(baseDir, dstRel)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.Rename(src, dst)
}

func CopyPath(baseDir, srcRel, dstRel string) error {
	src, err := SafeJoin(baseDir, srcRel)
	if err != nil {
		return err
	}
	dst, err := SafeJoin(baseDir, dstRel)
	if err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func ChmodPath(baseDir, relPath, modeOctal string) error {
	target, err := SafeJoin(baseDir, relPath)
	if err != nil {
		return err
	}
	val, err := strconv.ParseUint(modeOctal, 8, 32)
	if err != nil {
		return errors.New("invalid octal permission (e.g. 0755 or 0644)")
	}
	return os.Chmod(target, os.FileMode(val))
}

func CompressZip(baseDir, relPath, zipRel string) error {
	src, err := SafeJoin(baseDir, relPath)
	if err != nil {
		return err
	}
	dst, err := SafeJoin(baseDir, zipRel)
	if err != nil {
		return err
	}
	cmd := exec.Command("zip", "-r", dst, filepath.Base(src))
	cmd.Dir = filepath.Dir(src)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("zip: %s: %w", string(out), err)
	}
	return nil
}

// ExtractZip safely extracts a zip archive using archive/zip with Zip-Slip and zip-bomb limits.
func ExtractZip(baseDir, zipRel, destDirRel string) error {
	src, err := SafeJoin(baseDir, zipRel)
	if err != nil {
		return err
	}
	dstDir, err := SafeJoin(baseDir, destDirRel)
	if err != nil {
		return err
	}
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()

	const maxFiles = 2000
	const maxTotalBytes int64 = 256 << 20 // 256 MB
	if len(r.File) > maxFiles {
		return errors.New("zip archive has too many files")
	}

	var total int64
	for _, f := range r.File {
		target, err := SafeJoin(dstDir, f.Name)
		if err != nil {
			return fmt.Errorf("zip-slip blocked: %s", f.Name)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		outFile, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
		if err != nil {
			_ = rc.Close()
			return err
		}
		n, err := io.Copy(outFile, io.LimitReader(rc, maxTotalBytes-total+1))
		_ = outFile.Close()
		_ = rc.Close()
		if err != nil {
			return err
		}
		total += n
		if total > maxTotalBytes {
			return errors.New("zip archive exceeds 256 MB extraction limit")
		}
	}
	return nil
}
