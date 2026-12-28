package filedrv

import "testing"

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
