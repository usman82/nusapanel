package geodrv

import "testing"

func TestIsPrivateOrLocal(t *testing.T) {
	if !IsPrivateOrLocal("127.0.0.1") {
		t.Fatal("expected 127.0.0.1 to be local")
	}
	if !IsPrivateOrLocal("192.168.1.10") {
		t.Fatal("expected 192.168.1.10 to be private")
	}
	if IsPrivateOrLocal("8.8.8.8") {
		t.Fatal("expected 8.8.8.8 to be public")
	}
}

func TestLookupCFHeaderPriority(t *testing.T) {
	svc := NewGeoIPService(t.TempDir())
	if got := svc.LookupCountry("8.8.8.8", "id"); got != "ID" {
		t.Fatalf("expected ID from CF header, got %q", got)
	}
	if got := svc.LookupCountry("127.0.0.1", "US"); got != "LOCAL" {
		t.Fatalf("expected LOCAL for loopback, got %q", got)
	}
}
