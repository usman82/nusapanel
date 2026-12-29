package backupdrv

import (
	"archive/tar"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func TestRestoreBackupRejectsTarSlip(t *testing.T) {
	tmpDir := t.TempDir()
	archive := filepath.Join(tmpDir, "evil.tar.gz")

	f, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)

	payload := []byte("pwned")
	if err := tw.WriteHeader(&tar.Header{
		Name: "../evil.txt",
		Mode: 0o644,
		Size: int64(len(payload)),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(payload); err != nil {
		t.Fatal(err)
	}
	_ = tw.Close()
	_ = gz.Close()
	_ = f.Close()

	_, err = RestoreBackup(archive, "example.com", "nonexistent_test_user", "", "")
	if err == nil {
		t.Fatal("expected Tar-Slip archive to be rejected")
	}
}

func TestImportDatabaseValidation(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "dump.sql")
	if err := os.WriteFile(tmp, []byte("SELECT 1;\n\\! id\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := importDatabase("mariadb", "bad;drop", "user", tmp); err == nil {
		t.Fatal("expected invalid db identifier to be rejected")
	}
	if err := importDatabase("postgresql", "valid_db", "user", tmp); err == nil {
		t.Fatal("expected psql meta-command \\! to be rejected")
	}
}
