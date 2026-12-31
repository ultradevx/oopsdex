package newer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// mayChange says whether this user can put something into the folder.
func mayChange(folder string) error {
	file, err := os.CreateTemp(folder, ".oopsdex-*")
	if err != nil {
		return err
	}
	return errors.Join(file.Close(), os.Remove(file.Name()))
}

// knowsVersion starts the new program, which only says its version then.
func knowsVersion(ctx context.Context, program, version string, env []string) error {
	ctx, end := context.WithTimeout(ctx, time.Minute)
	defer end()
	cmd := exec.CommandContext(ctx, program, "--version")
	cmd.Env = env
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("the new version doesn't start on this computer: %w", err)
	}
	if got := strings.TrimSpace(string(out)); got != version {
		return fmt.Errorf("the new program says that it is %q, and not %s", got, version)
	}
	return nil
}

// swap puts the new file or folder in the place of the old one. If that doesn't work, the old one comes back.
func swap(fresh, place string) error {
	old := filepath.Join(filepath.Dir(place), ".old-"+filepath.Base(place))
	if err := os.RemoveAll(old); err != nil {
		return err
	}
	if err := os.Rename(place, old); err != nil {
		return err
	}
	if err := os.Rename(fresh, place); err != nil {
		return errors.Join(err, os.Rename(old, place))
	}
	os.RemoveAll(old) // the program that runs doesn't need its file any more
	return nil
}

func copyFile(from, to string, mode os.FileMode) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return errors.Join(err, out.Sync(), out.Chmod(mode), out.Close())
}
