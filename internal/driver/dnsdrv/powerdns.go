package dnsdrv

import (
	"errors"
	"fmt"
	"os/exec"
	"strconv"

	"webpanel/internal/ipc"
)

var allowedRecordTypes = map[string]bool{
	"A":     true,
	"AAAA":  true,
	"CNAME": true,
	"MX":    true,
	"TXT":   true,
	"NS":    true,
}

type PowerDNSDriver struct{}

func NewPowerDNSDriver() *PowerDNSDriver {
	return &PowerDNSDriver{}
}

func ValidateRecordType(rtype string) error {
	if !allowedRecordTypes[rtype] {
		return errors.New("unsupported DNS record type")
	}
	return nil
}

func (p *PowerDNSDriver) CreateZone(domain, nameserver string) error {
	if err := ipc.ValidateDomain(domain); err != nil {
		return err
	}
	if err := ipc.ValidateDomain(nameserver); err != nil {
		return err
	}
	out, err := exec.Command("pdnsutil", "create-zone", domain, nameserver).CombinedOutput()
	if err != nil {
		return fmt.Errorf("pdnsutil create-zone: %s: %w", string(out), err)
	}
	return nil
}

func (p *PowerDNSDriver) AddRecord(domain, name, rtype string, ttl int, content string) error {
	if err := ipc.ValidateDomain(domain); err != nil {
		return err
	}
	if err := ValidateRecordType(rtype); err != nil {
		return err
	}
	if ttl <= 0 {
		ttl = 3600
	}
	if name == "" {
		name = "@"
	}
	out, err := exec.Command("pdnsutil", "add-record", domain, name, rtype, strconv.Itoa(ttl), content).CombinedOutput()
	if err != nil {
		return fmt.Errorf("pdnsutil add-record: %s: %w", string(out), err)
	}
	return nil
}

func (p *PowerDNSDriver) DeleteZone(domain string) error {
	if err := ipc.ValidateDomain(domain); err != nil {
		return err
	}
	out, err := exec.Command("pdnsutil", "delete-zone", domain).CombinedOutput()
	if err != nil {
		return fmt.Errorf("pdnsutil delete-zone: %s: %w", string(out), err)
	}
	return nil
}
