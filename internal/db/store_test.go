package db

import "testing"

func TestInitSuperAdminAtomicAndWebsiteIDOR(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer store.Close()

	u1, err := store.InitSuperAdmin("admin", "admin@test.local", "hash1")
	if err != nil {
		t.Fatalf("first init: %v", err)
	}
	if _, err := store.InitSuperAdmin("admin2", "admin2@test.local", "hash2"); err == nil {
		t.Fatal("second InitSuperAdmin should fail")
	}

	u2, err := store.CreateUser("tenant2", "t2@test.local", "hash3", "user")
	if err != nil {
		t.Fatalf("create tenant2: %v", err)
	}
	if _, err := store.CreateWebsite(u1.ID, "site1.test", "/home/admin/web/site1.test/public_html", "nginx", "php", "8.3"); err != nil {
		t.Fatalf("create site1: %v", err)
	}

	// Non-admin tenant2 cannot fetch site1 owned by u1
	if _, err := store.GetWebsiteForUser("site1.test", u2.ID, false); err == nil {
		t.Fatal("expected IDOR check to reject tenant2 accessing site1.test")
	}
	// Owner u1 can fetch site1
	if _, err := store.GetWebsiteForUser("site1.test", u1.ID, false); err != nil {
		t.Fatalf("expected owner to fetch site1.test: %v", err)
	}
}
