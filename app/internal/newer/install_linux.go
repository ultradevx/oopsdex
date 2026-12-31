package newer

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/app/internal/remove"
)

func possible(p remove.Program) error { return mayChange(filepath.Dir(p.Place)) }

// install puts the new AppImage in the place of this one.
func install(ctx context.Context, o Options, file, version string) error {
	place := o.Program.Place
	old, err := os.Stat(place)
	if err != nil {
		return err
	}
	fresh := filepath.Join(filepath.Dir(place), ".new-"+filepath.Base(place)) // the download can be on another disk
	if err := os.RemoveAll(fresh); err != nil {
		return err
	}
	defer os.Remove(fresh) // it isn't there any more if all went well
	if err := copyFile(file, fresh, old.Mode().Perm()|0o100); err != nil {
		return err
	}
	env := outside(os.Environ())
	if err := knowsVersion(ctx, fresh, version, env); err != nil {
		return err
	}
	if err := swap(fresh, place); err != nil {
		return err
	}
	return afterThis(env, place)
}

// outside is the environment without what the AppImage added. The new one adds its own.
func outside(env []string) []string {
	inside := os.Getenv("APPDIR")
	return slices.DeleteFunc(slices.Clone(env), func(one string) bool {
		name, value, _ := strings.Cut(one, "=")
		return slices.Contains([]string{"APPIMAGE", "APPDIR", "ARGV0", "OWD"}, name) || inside != "" && strings.Contains(value, inside)
	})
}
