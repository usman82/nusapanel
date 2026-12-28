package appdrv

import (
	"strings"
	"testing"
)

func TestRenderNodeJSUnit(t *testing.T) {
	mgr := NewManager()
	unit, err := mgr.RenderUnit(AppSpec{
		Name:      "niagapulse-wa",
		Runtime:   "nodejs",
		User:      "arjun",
		WorkDir:   "/home/arjun/web/wa.niagapulse.com/app",
		ExecStart: "/usr/bin/node index.js",
		Port:      3000,
	})
	if err != nil {
		t.Fatalf("render unit: %v", err)
	}
	if !strings.Contains(unit, "Environment=PORT=3000") || !strings.Contains(unit, "User=arjun") {
		t.Fatalf("unexpected unit:\n%s", unit)
	}
	if err := ValidateAppName("../bad"); err == nil {
		t.Fatal("expected error for invalid app name")
	}
}
