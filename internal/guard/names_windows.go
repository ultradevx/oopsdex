package guard

import (
	"context"
	"net/netip"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/ultradevx/oopsdex/internal/project"
	"golang.org/x/sys/windows"
)

// Names gives the names of addresses from the hosts file and from the cache of the DNS client. It asks
// no server. why says what is missing, or is "".
func Names(addresses []netip.Addr) (names map[netip.Addr][]string, why string) {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return nil, "Oopsdex couldn't find the names of the addresses: " + err.Error()
	}
	var records []nameRecord
	if hosts, err := project.ReadFile(filepath.Join(system, `drivers\etc\hosts`), 1<<20); err == nil {
		records = parseHosts(string(hosts))
	}
	// PowerShell takes a moment to start, but Microsoft documents this command. The function of
	// dnsapi.dll that lists the cache is not documented.
	ctx, stop := context.WithTimeout(context.Background(), 20*time.Second)
	defer stop()
	ask := exec.CommandContext(ctx, filepath.Join(system, `WindowsPowerShell\v1.0\powershell.exe`), "-NoProfile", "-NonInteractive", "-Command",
		"Get-DnsClientCache | Select-Object Entry,Data | ConvertTo-Json -Compress")
	ask.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := ask.Output()
	if err == nil {
		var cached []nameRecord
		if cached, err = parseDNSCache(out); err == nil {
			return namesFor(addresses, append(records, cached...)), ""
		}
	}
	return namesFor(addresses, records), "Windows didn't show which names it looked up lately, so only the hosts file was read."
}
