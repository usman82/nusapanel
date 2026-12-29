package osdrv

import (
	"os"
	"strconv"
	"strings"
)

type Info struct {
	ID        string // normalized family driver ID: "almalinux" (RHEL-family) | "ubuntu" (Debian-family) | "unknown"
	RawID     string // actual /etc/os-release ID: "almalinux", "rocky", "centos", "rhel", "ubuntu", "debian"
	Version   string // e.g. "9.4", "22.04", "12"
	Codename  string // e.g. "bookworm", "trixie", "noble"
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

	var rawID, versionID, codename string
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "ID=") {
			rawID = strings.Trim(strings.TrimPrefix(line, "ID="), "\"\r ")
		} else if strings.HasPrefix(line, "VERSION_ID=") {
			versionID = strings.Trim(strings.TrimPrefix(line, "VERSION_ID="), "\"\r ")
		} else if strings.HasPrefix(line, "VERSION_CODENAME=") {
			codename = strings.Trim(strings.TrimPrefix(line, "VERSION_CODENAME="), "\"\r ")
		}
	}

	familyID := rawID
	supported := false
	switch rawID {
	case "almalinux", "rocky", "centos", "rhel":
		familyID = "almalinux"
		supported = strings.HasPrefix(versionID, "9") || strings.HasPrefix(versionID, "10")
	case "ubuntu":
		familyID = "ubuntu"
		supported = versionID >= "22.04"
	case "debian":
		familyID = "ubuntu"
		majStr := strings.SplitN(versionID, ".", 2)[0]
		if maj, err := strconv.Atoi(majStr); err == nil && maj >= 12 {
			supported = true
		}
	}

	return Info{
		ID:        familyID,
		RawID:     rawID,
		Version:   versionID,
		Codename:  codename,
		Supported: supported,
	}
}
