package guard

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"golang.org/x/sys/windows"
)

// TestRealWMI only reads. Windows itself has an event and a consumer that writes to its log, also for a
// user who is no administrator.
func TestRealWMI(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if windows.CoInitializeEx(0, windows.COINIT_MULTITHREADED) == nil {
		defer windows.CoUninitialize()
	}
	services, err := wmiConnect(`root\subscription`)
	if err != nil {
		t.Skip("no WMI here: ", err)
	}
	defer services.release()
	events := map[string]bool{}
	if err := services.each("__EventFilter", func(o *wmiObject) {
		if o.text("Query") == "" || o.text("NoSuchValue") != "" {
			t.Errorf("%s: the values are wrong", o.text("Name"))
		}
		events[o.text("Name")] = true
	}); err != nil {
		t.Fatal(err)
	}
	if err := services.each("__FilterToConsumerBinding", func(o *wmiObject) {
		_, event := reference(o.text("Filter"))
		if class, name := reference(o.text("Consumer")); class == "" || name == "" || !events[event] {
			t.Errorf("can't read %q and %q", o.text("Consumer"), o.text("Filter"))
		}
	}); err != nil {
		t.Fatal(err)
	}
	t.Logf("%d events", len(events))
	if services.each("NoSuchClass", func(*wmiObject) {}) == nil {
		t.Error("a class that isn't there gives no error")
	}
	if _, err := wmiConnect(`root\nosuchplace`); err == nil {
		t.Error("a namespace that isn't there gives no error")
	}
}

func TestSignedInCatalog(t *testing.T) {
	folder, err := windows.GetSystemWindowsDirectory()
	if err != nil {
		t.Fatal(err)
	}
	if cmd := filepath.Join(folder, `System32\cmd.exe`); signed(cmd) != Valid {
		t.Error("cmd.exe of Windows counts as unsigned")
	}
	mine := filepath.Join(t.TempDir(), "a.exe")
	if err := os.WriteFile(mine, []byte("MZ made up"), 0o600); err != nil {
		t.Fatal(err)
	}
	if signed(mine) != Unsigned {
		t.Error("a made-up program counts as signed")
	}
}
