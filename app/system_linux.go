package main

import (
	"cmp"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/ultradevx/oopsdex/app/internal/remove"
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

// darkDesktop says whether somebody chose dark colors for the whole desktop. WebKit only looks at the
// settings of GTK, and some desktops, like GNOME, keep it somewhere else.
func darkDesktop() bool {
	bus, err := dbus.ConnectSessionBus()
	if err != nil {
		return false
	}
	defer bus.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var colors dbus.Variant
	err = bus.Object("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop").
		CallWithContext(ctx, "org.freedesktop.portal.Settings.Read", 0, "org.freedesktop.appearance", "color-scheme").Store(&colors)
	if inner, ok := colors.Value().(dbus.Variant); ok { // most desktops put it into another one
		colors = inner
	}
	const dark = uint32(1)
	return err == nil && colors.Value() == dark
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

// moveToTrash is for an AppImage. A package goes away with a command.
func moveToTrash(file string) error {
	data := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(data) {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		data = filepath.Join(home, ".local", "share")
	}
	return remove.Trash(data, file)
}

// endWindow ends the part of the window that writes its files. It is still there for a moment after the window is gone,
// and would make its folders again.
func endWindow() {
	all, _ := filepath.Glob("/proc/[0-9]*/stat")
	for _, file := range all {
		data, _ := os.ReadFile(file) // like "123 (WebKitNetworkPr) S 100 ...", where 100 is the program that started it
		number, rest, _ := strings.Cut(string(data), " (")
		name, rest, _ := strings.Cut(rest, ") ")
		fields := strings.Fields(rest)
		if !strings.HasPrefix(name, "WebKit") || len(fields) < 2 || fields[1] != strconv.Itoa(os.Getpid()) {
			continue
		}
		if pid, err := strconv.Atoi(number); err == nil {
			syscall.Kill(pid, syscall.SIGKILL)
		}
	}
}

// sweepLater isn't needed here: the app does that itself at its end.
var sweepLater func(remove.Choice) error
