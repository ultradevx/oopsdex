package guard

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// DataFolder is where the quarantine and the history are. It stays on this computer: on Windows, a company can
// copy the folder for settings to other computers, so it isn't there.
func DataFolder() (string, error) {
	var folder string
	var err error
	switch runtime.GOOS {
	case "windows":
		folder, err = os.UserCacheDir() // %LocalAppData%
	case "darwin":
		folder, err = os.UserConfigDir()
	default:
		if folder = os.Getenv("XDG_DATA_HOME"); !filepath.IsAbs(folder) {
			folder, err = os.UserHomeDir()
			folder = filepath.Join(folder, ".local", "share")
		}
	}
	if err != nil {
		return "", err
	}
	return filepath.Join(folder, "oopsdex"), nil
}

// lockWait is how long somebody waits for another Oopsdex that works in the same folder.
const lockWait = 20 * time.Second

var errBusy = errors.New("another Oopsdex is working with this right now. Try again in a moment")

// lock makes sure that only one Oopsdex at a time changes something in a folder.
func lock(ctx context.Context, folder string, wait time.Duration) (unlock func(), err error) {
	f, err := os.OpenFile(filepath.Join(folder, "lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	for end := time.Now().Add(wait); ; {
		ok, err := tryLock(f)
		switch {
		case ok:
			return func() { f.Close() }, nil
		case err != nil:
			f.Close()
			return nil, err
		case time.Now().After(end):
			f.Close()
			return nil, errBusy
		}
		select {
		case <-ctx.Done():
			f.Close()
			return nil, ctx.Err()
		case <-time.After(20 * time.Millisecond):
		}
	}
}

// ownFolder makes a folder that only this user can read.
func ownFolder(folder string) error {
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return err
	}
	info, err := os.Lstat(folder)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New(folder + " is only a link, so Oopsdex doesn't use it")
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o700 {
		return os.Chmod(folder, 0o700)
	}
	return nil
}

// syncFolder makes sure that a new name in a folder is on the disk. Windows does that itself.
func syncFolder(folder string) {
	if f, err := os.Open(folder); err == nil {
		f.Sync()
		f.Close()
	}
}
