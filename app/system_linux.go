package main

import (
	"os"
	"os/exec"
	"strings"

	"github.com/godbus/dbus/v5"
)

// hasTray says whether the desktop shows icons near the clock. GNOME only does that with an extension,
// which Ubuntu has and Fedora hasn't.
func hasTray() bool {
	bus, err := dbus.SessionBus()
	if err != nil {
		return false
	}
	var has bool
	err = bus.BusObject().Call("org.freedesktop.DBus.NameHasOwner", 0, "org.kde.StatusNotifierWatcher").Store(&has)
	return err == nil && has
}

// noWindow says whether the system would end Oopsdex as soon as it shows a page. The pages are in a
// sandbox, which the program bwrap makes. Ubuntu only allows that for programs with a file in
// /etc/apparmor.d. The .deb brings one, but an AppImage can't.
func noWindow() bool {
	const bwrap = "/usr/bin/bwrap"
	if os.Getenv("WEBKIT_DISABLE_SANDBOX_THIS_IS_DANGEROUS") != "" { // somebody decided that for themselves
		return false
	}
	if _, err := os.Stat(bwrap); err != nil && os.Getenv("APPIMAGE") != "" { // a package brings it
		return true
	}
	data, _ := os.ReadFile("/proc/sys/kernel/apparmor_restrict_unprivileged_userns")
	if strings.TrimSpace(string(data)) != "1" {
		return false
	}
	return exec.Command(bwrap, "--unshare-user", "--ro-bind", "/", "/", "true").Run() != nil
}
