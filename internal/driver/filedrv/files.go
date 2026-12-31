package filedrv

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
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

func WriteChunk(baseDir, relPath string, data []byte, reset bool) error {
	target, err := SafeJoin(baseDir, relPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	flags := os.O_CREATE | os.O_WRONLY
	if reset {
		flags |= os.O_TRUNC
	} else {
		flags |= os.O_APPEND
	}
	f, err := os.OpenFile(target, flags, 0o644)
	if err != nil {
		return err
	}
	_, werr := f.Write(data)
	_ = f.Close()
	return werr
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
	if st, err := os.Stat(dst); err == nil && st.IsDir() {
		dst = filepath.Join(dst, filepath.Base(src))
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
	srcInfo, err := os.Stat(src)
	if err != nil {
		return err
	}
	if st, err := os.Stat(dst); err == nil && st.IsDir() {
		dst = filepath.Join(dst, filepath.Base(src))
	}
	if srcInfo.IsDir() {
		// Prevent copying a directory into itself
		cleanSrc := filepath.Clean(src)
		cleanDst := filepath.Clean(dst)
		if cleanDst == cleanSrc || strings.HasPrefix(cleanDst, cleanSrc+string(filepath.Separator)) {
			return errors.New("cannot copy directory into itself")
		}
		return filepath.WalkDir(src, func(path string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			rel, err := filepath.Rel(src, path)
			if err != nil {
				return err
			}
			target := filepath.Join(dst, rel)
			if d.IsDir() {
				return os.MkdirAll(target, 0o755)
			}
			if d.Type()&os.ModeSymlink != 0 {
				return nil
			}
			return copySingleFile(path, target)
		})
	}
	return copySingleFile(src, dst)
}

func copySingleFile(src, dst string) error {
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
	_, _, err := ExtractArchive(baseDir, zipRel, destDirRel)
	return err
}

// ExtractArchive safely extracts .zip, .tar.gz, .tgz, or .gz archives with traversal & size limits.
func ExtractArchive(baseDir, archiveRel, destDirRel string) (int, int64, error) {
	src, err := SafeJoin(baseDir, archiveRel)
	if err != nil {
		return 0, 0, err
	}
	dstDir, err := SafeJoin(baseDir, destDirRel)
	if err != nil {
		return 0, 0, err
	}

	const maxFiles = 250000
	const maxTotalBytes int64 = 10 << 30 // 10 GiB

	lower := strings.ToLower(src)
	if strings.HasSuffix(lower, ".tar.gz") || strings.HasSuffix(lower, ".tgz") {
		f, err := os.Open(src)
		if err != nil {
			return 0, 0, err
		}
		defer f.Close()
		gz, err := gzip.NewReader(f)
		if err != nil {
			return 0, 0, err
		}
		defer gz.Close()
		tr := tar.NewReader(gz)
		filesCount := 0
		var total int64
		for {
			hdr, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return filesCount, total, err
			}
			filesCount++
			if filesCount > maxFiles {
				return filesCount, total, errors.New("archive exceeds 250000 files limit")
			}
			target, err := SafeJoin(dstDir, hdr.Name)
			if err != nil {
				return filesCount, total, fmt.Errorf("tar-slip blocked: %s", hdr.Name)
			}
			switch hdr.Typeflag {
			case tar.TypeDir:
				if err := os.MkdirAll(target, 0o755); err != nil {
					return filesCount, total, err
				}
			case tar.TypeReg:
				if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
					return filesCount, total, err
				}
				outF, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
				if err != nil {
					return filesCount, total, err
				}
				n, err := io.Copy(outF, io.LimitReader(tr, maxTotalBytes-total+1))
				_ = outF.Close()
				if err != nil {
					return filesCount, total, err
				}
				total += n
				if total > maxTotalBytes {
					return filesCount, total, errors.New("archive exceeds 10 GB extraction limit")
				}
			}
		}
		return filesCount, total, nil
	}

	if strings.HasSuffix(lower, ".gz") {
		f, err := os.Open(src)
		if err != nil {
			return 0, 0, err
		}
		defer f.Close()
		gz, err := gzip.NewReader(f)
		if err != nil {
			return 0, 0, err
		}
		defer gz.Close()
		outName := strings.TrimSuffix(filepath.Base(src), filepath.Ext(src))
		if outName == "" {
			outName = "extracted_file"
		}
		target, err := SafeJoin(dstDir, outName)
		if err != nil {
			return 0, 0, err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return 0, 0, err
		}
		outF, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
		if err != nil {
			return 0, 0, err
		}
		n, err := io.Copy(outF, io.LimitReader(gz, maxTotalBytes+1))
		_ = outF.Close()
		if err != nil {
			return 0, 0, err
		}
		if n > maxTotalBytes {
			return 1, n, errors.New("gzip exceeds 10 GB extraction limit")
		}
		return 1, n, nil
	}

	r, err := zip.OpenReader(src)
	if err != nil {
		return 0, 0, err
	}
	defer r.Close()

	if len(r.File) > maxFiles {
		return 0, 0, errors.New("zip archive exceeds 250000 files limit")
	}

	var total int64
	count := 0
	for _, f := range r.File {
		target, err := SafeJoin(dstDir, f.Name)
		if err != nil {
			return count, total, fmt.Errorf("zip-slip blocked: %s", f.Name)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return count, total, err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return count, total, err
		}
		rc, err := f.Open()
		if err != nil {
			return count, total, err
		}
		outFile, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
		if err != nil {
			_ = rc.Close()
			return count, total, err
		}
		n, err := io.Copy(outFile, io.LimitReader(rc, maxTotalBytes-total+1))
		_ = outFile.Close()
		_ = rc.Close()
		if err != nil {
			return count, total, err
		}
		count++
		total += n
		if total > maxTotalBytes {
			return count, total, errors.New("zip archive exceeds 2 GB extraction limit")
		}
	}
	return count, total, nil
}
