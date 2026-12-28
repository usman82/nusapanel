package fwdrv

import (
	"errors"
	"fmt"
	"net"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

var portRangeRegex = regexp.MustCompile(`^(\d{1,5})(?:-(\d{1,5}))?$`)

type Backend string

const (
	BackendFirewallD Backend = "firewalld"
	BackendCSF       Backend = "csf"
)

type FirewallDriver interface {
	Name() Backend
	AllowPort(port int, proto string) error
	DenyPort(port int, proto string) error
	BlockIP(ip string) error
	UnblockIP(ip string) error
}

func ValidatePortProto(port int, proto string) error {
	if port < 1 || port > 65535 {
		return errors.New("port must be between 1 and 65535")
	}
	if proto != "tcp" && proto != "udp" {
		return errors.New("proto must be tcp or udp")
	}
	return nil
}

func ValidateIPOrCIDR(ipOrCIDR string) error {
	if net.ParseIP(ipOrCIDR) != nil {
		return nil
	}
	if _, _, err := net.ParseCIDR(ipOrCIDR); err == nil {
		return nil
	}
	return errors.New("invalid IP or CIDR range (example: 1.2.3.4 or 192.168.1.0/24)")
}

func ValidatePortRangeProto(portSpec, proto string) error {
	if proto != "tcp" && proto != "udp" {
		return errors.New("proto must be tcp or udp")
	}
	m := portRangeRegex.FindStringSubmatch(strings.TrimSpace(portSpec))
	if m == nil {
		return errors.New("port must be N or START-END (e.g. 80 or 3000-3010)")
	}
	start, _ := strconv.Atoi(m[1])
	if start < 1 || start > 65535 {
		return errors.New("port must be between 1 and 65535")
	}
	if m[2] != "" {
		end, _ := strconv.Atoi(m[2])
		if end < start || end > 65535 {
			return errors.New("invalid port range")
		}
	}
	return nil
}

func (f *FirewallDDriver) AllowPortRange(portSpec, proto string) error {
	if err := ValidatePortRangeProto(portSpec, proto); err != nil {
		return err
	}
	spec := strings.TrimSpace(portSpec) + "/" + proto
	if out, err := exec.Command("firewall-cmd", "--permanent", "--add-port="+spec).CombinedOutput(); err != nil {
		return fmt.Errorf("firewalld add-port: %s: %w", string(out), err)
	}
	_, _ = exec.Command("firewall-cmd", "--reload").CombinedOutput()
	return nil
}

func (f *FirewallDDriver) DenyPortRange(portSpec, proto string) error {
	if err := ValidatePortRangeProto(portSpec, proto); err != nil {
		return err
	}
	spec := strings.TrimSpace(portSpec) + "/" + proto
	if out, err := exec.Command("firewall-cmd", "--permanent", "--remove-port="+spec).CombinedOutput(); err != nil {
		return fmt.Errorf("firewalld remove-port: %s: %w", string(out), err)
	}
	_, _ = exec.Command("firewall-cmd", "--reload").CombinedOutput()
	return nil
}

func (f *FirewallDDriver) WhitelistIPOrCIDR(ipOrCIDR string) error {
	if err := ValidateIPOrCIDR(ipOrCIDR); err != nil {
		return err
	}
	rule := fmt.Sprintf("rule family='ipv4' source address='%s' accept", ipOrCIDR)
	if out, err := exec.Command("firewall-cmd", "--permanent", "--add-rich-rule="+rule).CombinedOutput(); err != nil {
		return fmt.Errorf("firewalld whitelist: %s: %w", string(out), err)
	}
	_, _ = exec.Command("firewall-cmd", "--reload").CombinedOutput()
	return nil
}

func ValidateIP(ip string) error {
	return ValidateIPOrCIDR(ip)
}

type FirewallDDriver struct{}

func NewFirewallDDriver() *FirewallDDriver {
	return &FirewallDDriver{}
}

func (f *FirewallDDriver) Name() Backend { return BackendFirewallD }

func (f *FirewallDDriver) AllowPort(port int, proto string) error {
	if err := ValidatePortProto(port, proto); err != nil {
		return err
	}
	spec := strconv.Itoa(port) + "/" + proto
	if out, err := exec.Command("firewall-cmd", "--permanent", "--add-port="+spec).CombinedOutput(); err != nil {
		return fmt.Errorf("firewalld add-port: %s: %w", string(out), err)
	}
	if out, err := exec.Command("firewall-cmd", "--reload").CombinedOutput(); err != nil {
		return fmt.Errorf("firewalld reload: %s: %w", string(out), err)
	}
	return nil
}

func (f *FirewallDDriver) DenyPort(port int, proto string) error {
	if err := ValidatePortProto(port, proto); err != nil {
		return err
	}
	spec := strconv.Itoa(port) + "/" + proto
	if out, err := exec.Command("firewall-cmd", "--permanent", "--remove-port="+spec).CombinedOutput(); err != nil {
		return fmt.Errorf("firewalld remove-port: %s: %w", string(out), err)
	}
	if out, err := exec.Command("firewall-cmd", "--reload").CombinedOutput(); err != nil {
		return fmt.Errorf("firewalld reload: %s: %w", string(out), err)
	}
	return nil
}

func (f *FirewallDDriver) BlockIP(ip string) error {
	if err := ValidateIP(ip); err != nil {
		return err
	}
	rule := fmt.Sprintf("rule family='ipv4' source address='%s' reject", ip)
	if out, err := exec.Command("firewall-cmd", "--permanent", "--add-rich-rule="+rule).CombinedOutput(); err != nil {
		return fmt.Errorf("firewalld block ip: %s: %w", string(out), err)
	}
	_, _ = exec.Command("firewall-cmd", "--reload").CombinedOutput()
	return nil
}

func (f *FirewallDDriver) UnblockIP(ip string) error {
	if err := ValidateIP(ip); err != nil {
		return err
	}
	rule := fmt.Sprintf("rule family='ipv4' source address='%s' reject", ip)
	if out, err := exec.Command("firewall-cmd", "--permanent", "--remove-rich-rule="+rule).CombinedOutput(); err != nil {
		return fmt.Errorf("firewalld unblock ip: %s: %w", string(out), err)
	}
	_, _ = exec.Command("firewall-cmd", "--reload").CombinedOutput()
	return nil
}

type CSFDriver struct{}

func NewCSFDriver() *CSFDriver {
	return &CSFDriver{}
}

func (c *CSFDriver) Name() Backend { return BackendCSF }

func (c *CSFDriver) AllowPort(port int, proto string) error {
	if err := ValidatePortProto(port, proto); err != nil {
		return err
	}
	return errors.New("CSF port config editing not yet enabled; manage via /etc/csf/csf.conf")
}

func (c *CSFDriver) DenyPort(port int, proto string) error {
	if err := ValidatePortProto(port, proto); err != nil {
		return err
	}
	return errors.New("CSF port config editing not yet enabled; manage via /etc/csf/csf.conf")
}

func (c *CSFDriver) BlockIP(ip string) error {
	if err := ValidateIP(ip); err != nil {
		return err
	}
	if out, err := exec.Command("csf", "-d", ip, "Blocked via WebPanel").CombinedOutput(); err != nil {
		return fmt.Errorf("csf deny: %s: %w", string(out), err)
	}
	return nil
}

func (c *CSFDriver) UnblockIP(ip string) error {
	if err := ValidateIP(ip); err != nil {
		return err
	}
	if out, err := exec.Command("csf", "-dr", ip).CombinedOutput(); err != nil {
		return fmt.Errorf("csf unban: %s: %w", string(out), err)
	}
	return nil
}
