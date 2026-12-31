package main

import (
	"cmp"
	"os"
	"os/exec"
	"path/filepath"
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

// ownBar says whether Oopsdex draws the bar with its name itself. That is only for Wayland, where some
// desktops, like GNOME, draw none. On X11 all of them do, and an own one would jump away when somebody
// moves the window a second time: Wails then uses the place of an old click.
func ownBar() bool {
	for _, kind := range strings.Split(os.Getenv("GDK_BACKEND"), ",") {
		switch kind {
		case "x11":
			return false
		case "wayland":
			return true
		}
	}
	// GTK uses Wayland if this file is there, and X11 otherwise.
	screen := cmp.Or(os.Getenv("WAYLAND_DISPLAY"), "wayland-0")
	if !filepath.IsAbs(screen) {
		screen = filepath.Join(os.Getenv("XDG_RUNTIME_DIR"), screen)
	}
	_, err := os.Stat(screen)
	return err == nil && filepath.IsAbs(screen)
}

// noWindow says why the system would end Oopsdex as soon as it shows a page. The pages are in a
// sandbox, which the program bwrap makes. Ubuntu only allows that for programs with a file in
// /etc/apparmor.d. The .deb brings one, but an AppImage can't.
func noWindow() string {
	const bwrap = "/usr/bin/bwrap"
	const why = "This system doesn't allow the sandbox that protects its pages. Ubuntu only allows it for installed programs. Please install the .deb file of Oopsdex, or the .rpm file on Fedora."
	if os.Getenv("WEBKIT_DISABLE_SANDBOX_THIS_IS_DANGEROUS") != "" { // somebody decided that for themselves
		return ""
	}
	if _, err := os.Stat(bwrap); err != nil && os.Getenv("APPIMAGE") != "" { // a package brings it
		return why
	}
	data, _ := os.ReadFile("/proc/sys/kernel/apparmor_restrict_unprivileged_userns")
	if strings.TrimSpace(string(data)) != "1" || exec.Command(bwrap, "--unshare-user", "--ro-bind", "/", "/", "true").Run() == nil {
		return ""
	}
	return why
}
