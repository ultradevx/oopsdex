package guard

import (
	"context"
	"encoding/binary"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func protectionLooks() ([]look, []string) {
	return []look{
		{"antivirus", "Antivirus program", func(context.Context) answer {
			return winAntivirus(securityProducts(wscAntivirus), securityHealth(wscAntivirus), defenderListTime(), time.Now())
		}},
		{"firewall", "Firewall", func(context.Context) answer {
			return winFirewall(securityProducts(wscFirewall), securityHealth(wscFirewall), firewallProfiles(), serviceRuns("mpssvc"))
		}},
		{"updates", "Windows updates", func(context.Context) answer { return winUpdate(windowsUpdates(), time.Now()) }},
		{"disk", "Disk encryption", func(context.Context) answer {
			folder, err := windows.GetSystemWindowsDirectory()
			if err != nil {
				return winDisk(0, false)
			}
			return winDisk(driveProtection(filepath.VolumeName(folder) + `\`))
		}},
		{"login", "Login", func(context.Context) answer {
			automatic, _ := machineText(`SOFTWARE\Microsoft\Windows NT\CurrentVersion\Winlogon`, "AutoAdminLogon")
			return winLogin(automatic == "1", hasPIN())
		}},
	}, []string{"windows"}
}

// openMachine opens a key of the whole computer. A 32-bit program would see another part of the registry
// without the last flag.
func openMachine(path string, more uint32) (registry.Key, error) {
	return registry.OpenKey(registry.LOCAL_MACHINE, path, registry.QUERY_VALUE|registry.WOW64_64KEY|more)
}

func machineNumber(path, name string) (uint64, bool) {
	key, err := openMachine(path, 0)
	if err != nil {
		return 0, false
	}
	defer key.Close()
	n, _, err := key.GetIntegerValue(name)
	return n, err == nil
}

func machineText(path, name string) (string, bool) {
	key, err := openMachine(path, 0)
	if err != nil {
		return "", false
	}
	defer key.Close()
	text, _, err := key.GetStringValue(name)
	return text, err == nil
}

// defenderListTime is when Microsoft Defender got its last list.
func defenderListTime() time.Time {
	key, err := openMachine(`SOFTWARE\Microsoft\Windows Defender\Signature Updates`, 0)
	if err != nil {
		return time.Time{}
	}
	defer key.Close()
	for _, name := range []string{"SignaturesLastUpdated", "AVSignatureApplied"} {
		if data, _, err := key.GetBinaryValue(name); err == nil && len(data) == 8 {
			return winTime(uint64(binary.LittleEndian.Uint32(data[4:])), uint64(binary.LittleEndian.Uint32(data)))
		}
	}
	return time.Time{}
}

func firewallProfiles() []winProfile {
	var out []winProfile
	for _, p := range []struct{ key, policy, networks string }{
		{"PublicProfile", "PublicProfile", "public networks"},
		{"StandardProfile", "PrivateProfile", "private networks"},
		{"DomainProfile", "DomainProfile", "networks of a company"},
	} {
		// What an administrator of a company sets is stronger than the switch.
		n, known := machineNumber(`SOFTWARE\Policies\Microsoft\WindowsFirewall\`+p.policy, "EnableFirewall")
		if !known {
			n, known = machineNumber(`SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\`+p.key, "EnableFirewall")
		}
		out = append(out, winProfile{p.networks, n != 0, known})
	}
	return out
}

func serviceRuns(name string) bool {
	manager, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return false
	}
	defer windows.CloseServiceHandle(manager)
	wide, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return false
	}
	service, err := windows.OpenService(manager, wide, windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return false
	}
	defer windows.CloseServiceHandle(service)
	var status windows.SERVICE_STATUS
	return windows.QueryServiceStatus(service, &status) == nil && status.CurrentState == windows.SERVICE_RUNNING
}

func windowsUpdates() winUpdates {
	var u winUpdates
	if text, ok := machineText(`SOFTWARE\Microsoft\WindowsUpdate\UX\Settings`, "PauseUpdatesExpiryTime"); ok {
		u.paused, _ = time.Parse(time.RFC3339, text)
	}
	n, _ := machineNumber(`SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU`, "NoAutoUpdate")
	u.noAuto = n == 1
	if key, err := openMachine(`SOFTWARE\Microsoft\Windows\CurrentVersion\WindowsUpdate\Auto Update\RebootRequired`, 0); err == nil {
		key.Close()
		u.restart = true
	}
	// Windows also writes down when it last installed any update. But the lists of Microsoft Defender count
	// there too, so that would nearly always be today.
	const packages = `SOFTWARE\Microsoft\Windows\CurrentVersion\Component Based Servicing\Packages`
	key, err := openMachine(packages, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return u
	}
	defer key.Close()
	names, _ := key.ReadSubKeyNames(-1)
	for _, name := range names {
		if !winPackage(name, 112) {
			continue // there are thousands of them, and only a few are updates like this
		}
		path := packages + `\` + name
		state, _ := machineNumber(path, "CurrentState")
		high, ok1 := machineNumber(path, "InstallTimeHigh")
		low, ok2 := machineNumber(path, "InstallTimeLow")
		if t := winTime(high, low); ok1 && ok2 && winPackage(name, state) && t.After(u.newest) {
			u.newest = t
		}
	}
	return u
}

// hasPIN says whether this user has a PIN of Windows Hello.
func hasPIN() bool {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return false
	}
	const pins = `SOFTWARE\Microsoft\Windows\CurrentVersion\Authentication\Credential Providers\{D6886603-9D2F-4EB2-B667-1971041FA96B}\`
	n, _ := machineNumber(pins+user.User.Sid.String(), "LogonCredsAvailable")
	return n == 1
}

// OtherFirewall gives the name of another firewall that is on, or "". Then the rules of Windows do nothing.
func OtherFirewall() string {
	for _, p := range securityProducts(wscFirewall) {
		if p.state == winOn && !strings.Contains(p.name, "Windows") {
			return p.name
		}
	}
	return ""
}
