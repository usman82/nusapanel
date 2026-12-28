package fwdrv

import "testing"

func TestFirewallValidators(t *testing.T) {
	if err := ValidatePortProto(443, "tcp"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := ValidatePortProto(70000, "tcp"); err == nil {
		t.Fatal("expected error for port > 65535")
	}
	if err := ValidatePortProto(80, "icmp"); err == nil {
		t.Fatal("expected error for invalid proto")
	}
	if err := ValidateIP("192.168.1.10"); err != nil {
		t.Fatalf("unexpected error for valid ip: %v", err)
	}
	if err := ValidateIP("999.999.1.1"); err == nil {
		t.Fatal("expected error for invalid ip")
	}
	if err := ValidateIPOrCIDR("192.168.1.0/24"); err != nil {
		t.Fatalf("unexpected error for valid CIDR: %v", err)
	}
	if err := ValidatePortRangeProto("3000-3010", "tcp"); err != nil {
		t.Fatalf("unexpected error for valid port range: %v", err)
	}
}
