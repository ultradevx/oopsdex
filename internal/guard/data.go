package guard

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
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

// ErrOtherHome says that an administrator would write into the folder of another user. After that, this user couldn't
// read these files any more. "sudo -H" gives the administrator the own folder.
var ErrOtherHome = errors.New("you are an administrator now, but this folder belongs to another user. Start Oopsdex without sudo, or with sudo -H")

// inOtherHome says whether that is so. The folder can be new, so the first one that is there counts.
func inOtherHome(folder string) bool {
	for {
		info, err := os.Lstat(folder)
		if err == nil {
			o := ownerOf(info)
			return o != nil && os.Geteuid() == 0 && o.User != 0
		}
		up := filepath.Dir(folder)
		if up == folder || !errors.Is(err, fs.ErrNotExist) {
			return false
		}
		folder = up
	}
}

// ownFolder makes a folder that only this user can read.
func ownFolder(folder string) error {
	if inOtherHome(folder) {
		return fmt.Errorf("%w: %s", ErrOtherHome, folder)
	}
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
