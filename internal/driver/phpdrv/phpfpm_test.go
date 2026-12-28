package phpdrv

import (
	"strings"
	"testing"
)

func TestPHPFPMMinVersionAndRender(t *testing.T) {
	mgr := NewManager("ubuntu")

	if err := mgr.EnsurePool(PoolSpec{Domain: "old.test", User: "arjun", Version: "8.1"}); err == nil {
		t.Fatal("expected error for PHP < 8.2")
	}

	out, err := mgr.RenderPool(PoolSpec{
		Domain:     "site.test",
		User:       "arjun",
		Version:    "8.2",
		SocketPath: mgr.SocketPath("site.test", "8.2"),
	})
	if err != nil {
		t.Fatalf("render pool: %v", err)
	}
	if !strings.Contains(out, "user = arjun") || !strings.Contains(out, "panel-site.test-php8.2.sock") {
		t.Fatalf("unexpected pool output:\n%s", out)
	}
}
