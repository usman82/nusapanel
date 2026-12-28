package ipc

import (
	"encoding/json"
	"errors"
	"regexp"
)

var (
	domainRegex = regexp.MustCompile(`^([a-zA-Z0-9-]+\.)+[a-zA-Z]{2,}$`)
	userRegex   = regexp.MustCompile(`^[a-z][a-z0-9_-]{2,31}$`)
)

// Request represents a strictly-typed JSON-RPC call from panel-web to panel-agent.
// Raw shell strings are intentionally forbidden.
type Request struct {
	ID     string          `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params,omitempty"`
}

type Response struct {
	ID     string          `json:"id"`
	OK     bool            `json:"ok"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  string          `json:"error,omitempty"`
}

type SystemInfoResult struct {
	OS          string  `json:"os"`
	OSVersion   string  `json:"os_version"`
	Arch        string  `json:"arch"`
	Hostname    string  `json:"hostname"`
	CPUCores    int     `json:"cpu_cores"`
	MemTotalMB  uint64  `json:"mem_total_mb"`
	MemUsedMB   uint64  `json:"mem_used_mb"`
	DiskTotalGB uint64  `json:"disk_total_gb"`
	DiskFreeGB  uint64  `json:"disk_free_gb"`
	UptimeSec   uint64  `json:"uptime_sec"`
	MemPercent  float64 `json:"mem_percent"`
	DiskPercent float64 `json:"disk_percent"`
}

type CreateVhostParams struct {
	Domain         string `json:"domain"`
	User           string `json:"user"`
	Engine         string `json:"engine"`          // "nginx" | "apache"
	Runtime        string `json:"runtime"`         // "php" | "nodejs" | "static" | "proxy"
	RuntimeVersion string `json:"runtime_version"` // e.g. "8.2", "20"
	ProxyPort      int    `json:"proxy_port,omitempty"`
}

func ValidateDomain(domain string) error {
	if !domainRegex.MatchString(domain) {
		return errors.New("invalid domain format")
	}
	return nil
}

func ValidateUsername(user string) error {
	if !userRegex.MatchString(user) {
		return errors.New("invalid username format")
	}
	return nil
}
