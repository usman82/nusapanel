package backupdrv

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	osuser "os/user"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const BackupRootDir = "/opt/webpanel/backups"

var validDBIdent = regexp.MustCompile(`^[a-zA-Z0-9_]{1,64}$`)

type BackupMeta struct {
	Domain    string `json:"domain"`
	Scope     string `json:"scope"` // "full" | "files" | "db"
	DBName    string `json:"db_name,omitempty"`
	DBEngine  string `json:"db_engine,omitempty"`
	CreatedAt string `json:"created_at"`
}

func CreateBackup(domain, user, scope, dbName, dbEngine string) (string, int64, error) {
	if domain == "" || strings.Contains(domain, "..") || strings.ContainsAny(domain, "/\\") {
		return "", 0, errors.New("invalid domain")
	}
	switch scope {
	case "full", "files", "db":
	default:
		scope = "full"
	}

	if err := os.MkdirAll(BackupRootDir, 0o750); err != nil {
		return "", 0, err
	}
	destDir := filepath.Join(BackupRootDir, domain)
	if err := os.MkdirAll(destDir, 0o750); err != nil {
		return "", 0, err
	}
	if grp, err := osuser.LookupGroup("paneluser"); err == nil {
		if gid, err := strconv.Atoi(grp.Gid); err == nil {
			_ = os.Chown(BackupRootDir, -1, gid)
			_ = os.Chown(destDir, -1, gid)
		}
	}

	tmpDir, err := os.MkdirTemp("", "nusabak-*")
	if err != nil {
		return "", 0, err
	}
	defer os.RemoveAll(tmpDir)

	meta := BackupMeta{
		Domain:    domain,
		Scope:     scope,
		DBName:    dbName,
		DBEngine:  dbEngine,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	metaBytes, _ := json.MarshalIndent(meta, "", "  ")
	if err := os.WriteFile(filepath.Join(tmpDir, "meta.json"), metaBytes, 0o600); err != nil {
		return "", 0, err
	}

	tarArgs := []string{"-czf"}
	archiveName := fmt.Sprintf("%s-%s-%s.tar.gz", domain, scope, time.Now().Format("20060102-150405"))
	archivePath := filepath.Join(destDir, archiveName)
	tarArgs = append(tarArgs, archivePath, "-C", tmpDir, "meta.json")

	if (scope == "full" || scope == "db") && dbName != "" {
		sqlPath := filepath.Join(tmpDir, "database.sql")
		if err := dumpDatabase(dbEngine, dbName, user, sqlPath); err != nil {
			return "", 0, fmt.Errorf("dump database %s: %w", dbName, err)
		}
		tarArgs = append(tarArgs, "-C", tmpDir, "database.sql")
	}

	if scope == "full" || scope == "files" {
		docRoot := filepath.Join("/home", user, "web", domain, "public_html")
		if _, err := os.Stat(docRoot); err != nil {
			return "", 0, fmt.Errorf("docroot not found: %w", err)
		}
		tarArgs = append(tarArgs, "-C", filepath.Dir(docRoot), "public_html")
	}

	if out, err := exec.Command("tar", tarArgs...).CombinedOutput(); err != nil {
		var exitErr *exec.ExitError
		// GNU tar exits with 1 when a file changes while being archived; archive is still valid.
		if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
			_ = os.Remove(archivePath)
			return "", 0, fmt.Errorf("tar create: %s: %w", string(out), err)
		}
	}
	_ = os.Chmod(archivePath, 0o640)
	if grp, err := osuser.LookupGroup("paneluser"); err == nil {
		if gid, err := strconv.Atoi(grp.Gid); err == nil {
			_ = os.Chown(archivePath, -1, gid)
		}
	}

	st, err := os.Stat(archivePath)
	if err != nil {
		return "", 0, err
	}
	return archivePath, st.Size(), nil
}

func dumpDatabase(engine, dbName, sysUser, dstPath string) error {
	switch engine {
	case "postgresql":
		cmd := exec.Command("runuser", "-u", "postgres", "--", "pg_dump", "--clean", "--if-exists", dbName)
		out, err := cmd.Output()
		if err != nil {
			return fmt.Errorf("pg_dump: %w", err)
		}
		return os.WriteFile(dstPath, out, 0o600)
	case "sqlite":
		src := filepath.Join("/home", sysUser, "db", dbName+".db")
		data, err := os.ReadFile(src)
		if err != nil {
			return err
		}
		return os.WriteFile(dstPath, data, 0o600)
	default: // mariadb
		dumpBin := "mysqldump"
		if _, err := exec.LookPath("mariadb-dump"); err == nil {
			dumpBin = "mariadb-dump"
		}
		out, err := exec.Command(dumpBin, "--single-transaction", "--routines", "--triggers", dbName).Output()
		if err != nil {
			return fmt.Errorf("%s: %w", dumpBin, err)
		}
		return os.WriteFile(dstPath, out, 0o600)
	}
}

// RestoreBackup safely extracts public_html and/or imports database.sql from a .tar.gz backup.
func RestoreBackup(archivePath, domain, user, fallbackDBName, fallbackDBEngine string) (BackupMeta, error) {
	var meta BackupMeta
	f, err := os.Open(archivePath)
	if err != nil {
		return meta, err
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return meta, err
	}
	defer gz.Close()

	tmpSQL := ""
	tmpDir, err := os.MkdirTemp("", "nusarestore-*")
	if err != nil {
		return meta, err
	}
	defer os.RemoveAll(tmpDir)

	docRoot := filepath.Join("/home", user, "web", domain, "public_html")
	if err := os.MkdirAll(docRoot, 0o755); err != nil {
		return meta, err
	}

	tr := tar.NewReader(gz)
	const maxFiles = 50000
	const maxTotalExtractBytes int64 = 2 << 30 // 2 GiB cap
	count := 0
	var totalExtracted int64
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return meta, err
		}
		count++
		if count > maxFiles {
			return meta, errors.New("backup archive exceeds file limit")
		}
		clean := filepath.Clean(hdr.Name)
		if clean == "." || strings.HasPrefix(clean, "..") || filepath.IsAbs(clean) {
			return meta, fmt.Errorf("unsafe tar entry: %s", hdr.Name)
		}

		if clean == "meta.json" && hdr.Typeflag == tar.TypeReg {
			b, _ := io.ReadAll(io.LimitReader(tr, 1<<20))
			_ = json.Unmarshal(b, &meta)
			continue
		}
		if clean == "database.sql" && hdr.Typeflag == tar.TypeReg {
			tmpSQL = filepath.Join(tmpDir, "database.sql")
			outF, err := os.OpenFile(tmpSQL, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
			if err != nil {
				return meta, err
			}
			n, copyErr := io.Copy(outF, io.LimitReader(tr, 1<<30))
			_ = outF.Close()
			if copyErr != nil {
				return meta, copyErr
			}
			totalExtracted += n
			if totalExtracted > maxTotalExtractBytes {
				return meta, errors.New("backup archive exceeds total size limit")
			}
			continue
		}
		if clean == "public_html" || strings.HasPrefix(clean, "public_html"+string(filepath.Separator)) || strings.HasPrefix(clean, "public_html/") {
			rel := strings.TrimPrefix(clean, "public_html")
			rel = strings.TrimPrefix(rel, string(filepath.Separator))
			rel = strings.TrimPrefix(rel, "/")
			if rel == "" {
				continue
			}
			dst := filepath.Join(docRoot, rel)
			if !strings.HasPrefix(dst, docRoot+string(filepath.Separator)) {
				return meta, fmt.Errorf("unsafe extract path: %s", hdr.Name)
			}
			switch hdr.Typeflag {
			case tar.TypeDir:
				if err := os.MkdirAll(dst, 0o755); err != nil {
					return meta, err
				}
			case tar.TypeReg:
				if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
					return meta, err
				}
				outF, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
				if err != nil {
					return meta, err
				}
				n, copyErr := io.Copy(outF, io.LimitReader(tr, 512<<20))
				_ = outF.Close()
				if copyErr != nil {
					return meta, copyErr
				}
				totalExtracted += n
				if totalExtracted > maxTotalExtractBytes {
					return meta, errors.New("backup archive exceeds total size limit")
				}
			}
		}
	}

	if tmpSQL != "" && fallbackDBName != "" {
		if !validDBIdent.MatchString(fallbackDBName) {
			return meta, errors.New("invalid database identifier")
		}
		dbEngine := fallbackDBEngine
		if dbEngine == "" {
			dbEngine = "mariadb"
		}
		if err := importDatabase(dbEngine, fallbackDBName, user, tmpSQL); err != nil {
			return meta, fmt.Errorf("restore database %s: %w", fallbackDBName, err)
		}
	}
	return meta, nil
}

func importDatabase(engine, dbName, sysUser, sqlPath string) error {
	if !validDBIdent.MatchString(dbName) {
		return errors.New("invalid database identifier")
	}
	f, err := os.Open(sqlPath)
	if err != nil {
		return err
	}
	defer f.Close()

	switch engine {
	case "postgresql":
		raw, err := io.ReadAll(io.LimitReader(f, 512<<20))
		if err != nil {
			return err
		}
		if strings.Contains(string(raw), `\!`) {
			return errors.New("unsafe psql meta-command detected in SQL dump")
		}
		cmd := exec.Command("runuser", "-u", "postgres", "--", "psql", "-v", "ON_ERROR_STOP=1", dbName)
		cmd.Stdin = strings.NewReader(string(raw))
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("psql restore: %s: %w", string(out), err)
		}
		return nil
	case "sqlite":
		dst := filepath.Join("/home", sysUser, "db", dbName+".db")
		if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
			return err
		}
		data, err := io.ReadAll(f)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, data, 0o640)
	default: // mariadb
		bin := "mysql"
		if _, err := exec.LookPath("mariadb"); err == nil {
			bin = "mariadb"
		}
		cmd := exec.Command(bin, dbName)
		cmd.Stdin = f
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("%s restore: %s: %w", bin, string(out), err)
		}
		return nil
	}
}
