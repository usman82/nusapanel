package osdrv

import (
	"os"
	"strings"
)

type Info struct {
	ID        string // "almalinux" | "ubuntu" | "unknown"
	Version   string // e.g. "9.4", "22.04"
	Supported bool
}

type Paths struct {
	NginxConfDir  string
	ApacheConfDir string
	PHPFPMDir     string
	HomeBaseDir   string
}

// OSDriver abstracts OS-specific package management, service control, and paths
// for AlmaLinux 9+ and Ubuntu 22.04+.
type OSDriver interface {
	Info() Info
	Paths() Paths
	InstallPackage(pkg string) error
	ServiceControl(service, action string) error
	FirewallAllowPort(port int, proto string) error
}

// Detect reads /etc/os-release to identify the Linux distribution.
func Detect() Info {
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return Info{ID: "unknown", Version: "0", Supported: false}
	}

	var id, versionID string
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "ID=") {
			id = strings.Trim(strings.TrimPrefix(line, "ID="), "\"\r ")
		} else if strings.HasPrefix(line, "VERSION_ID=") {
			versionID = strings.Trim(strings.TrimPrefix(line, "VERSION_ID="), "\"\r ")
		}
	}

	supported := false
	switch id {
	case "almalinux":
		supported = strings.HasPrefix(versionID, "9") || strings.HasPrefix(versionID, "10")
	case "ubuntu":
		supported = versionID >= "22.04"
	}

	return Info{
		ID:        id,
		Version:   versionID,
		Supported: supported,
	}
}
