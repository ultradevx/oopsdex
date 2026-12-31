package folder

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/godbus/dbus/v5"
)

// Show opens the folder of a file. Most file managers can also mark the file. For the others, this
// only gives the folder away, because some of them would start a file.
func Show(file string) error {
	folder := filepath.Dir(file)
	info, err := os.Stat(folder)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s isn't a folder", folder)
	}
	if bus, err := dbus.SessionBus(); err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		address := (&url.URL{Scheme: "file", Path: file}).String()
		err := bus.Object("org.freedesktop.FileManager1", "/org/freedesktop/FileManager1").
			CallWithContext(ctx, "org.freedesktop.FileManager1.ShowItems", 0, []string{address}, "").Err
		if err == nil || ctx.Err() != nil { // or it is slow, and still comes
			return nil
		}
	}
	return start(exec.Command("xdg-open", folder))
}
