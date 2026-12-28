package dnsdrv

import "testing"

func TestValidateRecordType(t *testing.T) {
	for _, valid := range []string{"A", "AAAA", "CNAME", "MX", "TXT", "NS"} {
		if err := ValidateRecordType(valid); err != nil {
			t.Fatalf("expected %s valid, got %v", valid, err)
		}
	}
	if err := ValidateRecordType("INVALID"); err == nil {
		t.Fatal("expected error for unsupported record type")
	}
}
