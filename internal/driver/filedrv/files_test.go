package filedrv

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestSafeJoinPreventsTraversal(t *testing.T) {
	base := "/home/arjun/web"
	if _, err := SafeJoin(base, "../../etc/passwd"); err == nil {
		t.Fatal("expected path traversal error")
	}
	got, err := SafeJoin(base, "site.com/public_html")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == "" {
		t.Fatal("expected non-empty path")
	}
}

func TestWriteBytesPreservesBinaryPayload(t *testing.T) {
	base := t.TempDir()
	want := make([]byte, 1024)
	for i := range want {
		want[i] = byte(i % 256)
	}
	if err := WriteBytes(base, "site.test/public_html/bin.dat", want); err != nil {
		t.Fatalf("WriteBytes failed: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(base, "site.test", "public_html", "bin.dat"))
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("binary mismatch: got %d bytes, want %d bytes", len(got), len(want))
	}
}
