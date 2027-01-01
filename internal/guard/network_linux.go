package guard

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/project"
)

func merged(list, more []NetworkSetting) []NetworkSetting {
	for _, s := range more {
		list = appendSetting(list, s)
	}
	return list
}

func networkSettings() (list []NetworkSetting, unread []string) {
	list, unread = readProxyVariables(os.Getenv)
	if tool, err := exec.LookPath("gsettings"); err == nil { // the settings of GNOME. Without it, they aren't there
		out, err := output(nil, tool, "list-recursively", "org.gnome.system.proxy")
		var ended *exec.ExitError
		found, closed := readGnomeProxy(string(out))
		if err != nil && !(errors.As(err, &ended) && strings.Contains(string(ended.Stderr), "No such schema")) { // then there are no such settings
			closed = append(closed, unreadProxy+"the settings of GNOME")
		}
		list, unread = merged(list, found), append(unread, closed...)
	}
	config := os.Getenv("XDG_CONFIG_HOME")
	if home, err := os.UserHomeDir(); config == "" && err == nil {
		config = filepath.Join(home, ".config")
	}
	if data, err := project.ReadFile(filepath.Join(config, "kioslaverc"), maxStart); err == nil {
		found, closed := readKDEProxy(string(data))
		list, unread = merged(list, found), append(unread, closed...)
	} else if !os.IsNotExist(err) {
		unread = append(unread, unreadProxy+"the settings of KDE")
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
