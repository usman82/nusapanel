package dbdrv

import "testing"

func TestDatabaseIdentifierValidation(t *testing.T) {
	if err := ValidateIdentifier("niagapulse_db"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := ValidateIdentifier("bad;drop"); err == nil {
		t.Fatal("expected error for SQL injection attempt in identifier")
	}
}
