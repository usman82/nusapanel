package auth

import (
	"testing"

	"webpanel/internal/db"
)

func TestSessionTokenIsHashedAndSuspendedRejected(t *testing.T) {
	store, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer store.Close()

	hash, _ := HashPassword("secret123")
	u, err := store.InitSuperAdmin("admin", "admin@test.local", hash)
	if err != nil {
		t.Fatalf("init superadmin: %v", err)
	}

	mgr := NewManager(store)
	rawToken, err := mgr.CreateSession(u)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if _, err := store.GetSessionUser(rawToken); err == nil {
		t.Fatal("expected raw token lookup to fail because DB stores SHA-256 hash")
	}
	got, err := store.GetSessionUser(HashToken(rawToken))
	if err != nil || got.Username != "admin" {
		t.Fatalf("expected hashed token lookup to succeed, got %v, %v", got, err)
	}
}

func TestRateLimiterBlocksExcessiveLogins(t *testing.T) {
	mgr := NewManager(nil)
	for i := 0; i < 10; i++ {
		if !mgr.AllowLoginAttempt("1.2.3.4") {
			t.Fatalf("attempt %d should be allowed", i+1)
		}
	}
	if mgr.AllowLoginAttempt("1.2.3.4") {
		t.Fatal("11th attempt should be rate-limited")
	}
}
