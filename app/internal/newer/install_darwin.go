package newer

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ultradevx/oopsdex/app/internal/remove"
)

func possible(p remove.Program) error { return mayChange(filepath.Dir(p.Place)) }

// install copies the app out of the .dmg, checks it, and puts it in the place of this one.
func install(ctx context.Context, o Options, file, version string) error {
	place := o.Program.Place
	fresh := filepath.Join(filepath.Dir(place), ".new-"+filepath.Base(place))
	if err := os.RemoveAll(fresh); err != nil {
		return err
	}
	defer os.RemoveAll(fresh) // it isn't there any more if all went well
	if err := copyApp(ctx, file, fresh); err != nil {
		return err
	}
	if err := do(ctx, "codesign", "--verify", "--deep", "--strict", fresh); err != nil {
		return err
	}
	if err := knowsVersion(ctx, filepath.Join(fresh, "Contents/MacOS/Oopsdex"), version, nil); err != nil {
		return err
	}
	if err := swap(fresh, place); err != nil {
		return err
	}
	return afterThis(nil, "open", place)
}

func copyApp(ctx context.Context, image, to string) (err error) {
	folder, err := os.MkdirTemp("", "oopsdex-")
	if err != nil {
		return err
	}
	defer os.Remove(folder)
	if err := do(ctx, "hdiutil", "attach", "-nobrowse", "-readonly", "-noautoopen", "-mountpoint", folder, image); err != nil {
		return err
	}
	defer func() {
		if do(context.WithoutCancel(ctx), "hdiutil", "detach", folder) != nil {
			do(context.WithoutCancel(ctx), "hdiutil", "detach", "-force", folder)
		}
	}()
	return do(ctx, "ditto", filepath.Join(folder, "Oopsdex.app"), to)
}

func do(ctx context.Context, name string, args ...string) error {
	if out, err := exec.CommandContext(ctx, name, args...).CombinedOutput(); err != nil {
		return fmt.Errorf("%s %s: %w. %s", name, args[0], err, strings.TrimSpace(string(out)))
	}
	return nil
}
