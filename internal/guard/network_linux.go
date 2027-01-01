package guard

import (
	"os"
	"os/exec"
	"slices"
)

func networkSettings() (list []NetworkSetting, unread []string) {
	list, unread = readProxyVariables(os.Getenv)
	if tool, err := exec.LookPath("gsettings"); err == nil { // the settings of GNOME. Without it, they aren't there
		if out, err := output(nil, tool, "list-recursively", "org.gnome.system.proxy"); err == nil {
			for _, s := range readGnomeProxy(string(out)) {
				list = appendSetting(list, s)
			}
		}
	}
	dns, err := os.ReadFile("/etc/resolv.conf")
	if err != nil && !os.IsNotExist(err) {
		unread = append(unread, "/etc/resolv.conf")
	}
	servers := readResolv(string(dns))
	// systemd puts itself in between. Its own file has the real ones.
	if slices.ContainsFunc(servers, func(s NetworkSetting) bool { return s.Address == "127.0.0.53" }) {
		const real = "/run/systemd/resolve/resolv.conf"
		if dns, err := os.ReadFile(real); err != nil {
			unread = append(unread, real)
		} else if found := readResolv(string(dns)); len(found) > 0 {
			servers = found
		}
	}
	return append(list, servers...), unread
}
