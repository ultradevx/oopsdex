package main

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/godbus/dbus/v5"
)

// portal answers like the part of the desktop that knows its colors.
type portal struct{ colors any }

func (p portal) Read(space, key string) (dbus.Variant, *dbus.Error) {
	if space != "org.freedesktop.appearance" || key != "color-scheme" {
		return dbus.Variant{}, dbus.MakeFailedError(os.ErrNotExist)
	}
	return dbus.MakeVariant(p.colors), nil
}

func TestDarkDesktop(t *testing.T) {
	if _, err := exec.LookPath("dbus-daemon"); err != nil {
		t.Skip("there is no dbus-daemon here")
	}
	// An own bus, so that the test neither asks nor changes the real desktop.
	config := filepath.Join(t.TempDir(), "bus.conf")
	os.WriteFile(config, []byte(`<busconfig><type>session</type><listen>unix:tmpdir=/tmp</listen><auth>EXTERNAL</auth>
<policy context="default"><allow send_destination="*" eavesdrop="true"/><allow eavesdrop="true"/><allow own="*"/></policy></busconfig>`), 0o600)
	daemon := exec.Command("dbus-daemon", "--config-file="+config, "--nofork", "--print-address")
	out, err := daemon.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := daemon.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { daemon.Process.Kill(); daemon.Wait() })
	address, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", strings.TrimSpace(address))

	if darkDesktop() {
		t.Error("nobody answers, and it is dark")
	}
	bus, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	defer bus.Close()
	if _, err := bus.RequestName("org.freedesktop.portal.Desktop", dbus.NameFlagDoNotQueue); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		colors any
		dark   bool
	}{
		{uint32(1), true}, {dbus.MakeVariant(uint32(1)), true}, // desktops do both
		{uint32(0), false}, {dbus.MakeVariant(uint32(2)), false}, {"dark", false},
	} {
		bus.Export(portal{c.colors}, "/org/freedesktop/portal/desktop", "org.freedesktop.portal.Settings")
		if got := darkDesktop(); got != c.dark {
			t.Errorf("%v: dark is %v", c.colors, got)
		}
	}
}
