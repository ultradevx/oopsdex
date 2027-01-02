package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/control"
	"github.com/ultradevx/oopsdex/app/internal/menu"
	"github.com/ultradevx/oopsdex/app/internal/page"
	"github.com/ultradevx/oopsdex/app/internal/remove"
	"github.com/ultradevx/oopsdex/app/internal/startup"
	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/internal/guard"
)

// Arguments for the installer and the uninstaller of Windows. Except for removes, they never open a window and don't
// need the app of Wails.
const (
	setup   = "--setup="  // what somebody chose in the installer, like --setup=start:on,menu:on,terminal:off
	counts  = "--kept"    // the number of files in the quarantine is the exit code
	removes = "--remove=" // removes what Oopsdex made for this user, and says what to do with the quarantine: keep, delete or back
	sweeps  = "--sweep"   // removes the rest when the app has ended, see remover
	alsoAll = "--settings"
	left    = "--control-left" // how many rules of Oopsdex Windows still has, as the exit code
	back    = "--control-back" // takes them back, after a question of Windows. The exit code is the number of those that stay
	alsoSet = "--known"
)

// folders are the places of Oopsdex for this user.
type folders struct{ home, settings, config, data string }

func findFolders() (f folders, err error) {
	if f.home, err = os.UserHomeDir(); err != nil {
		return f, err
	}
	if f.settings, err = os.UserConfigDir(); err != nil {
		return f, err
	}
	f.config = filepath.Join(f.settings, "oopsdex")
	f.data, err = guard.DataFolder()
	return f, err
}

func controlFile(config string) string { return filepath.Join(config, remove.Control) }

func (f folders) web() []string {
	cache, _ := os.UserCacheDir()
	return remove.Web(runtime.GOOS, f.home, f.settings, cache)
}

// inTerminal is where the installer puts the program for the terminal. It can't be next to the app: for Windows,
// oopsdex.exe and Oopsdex.exe are the same name.
func inTerminal(program string) string { return filepath.Join(filepath.Dir(program), "bin") }

// handleSetup does what the installer asks for. done is false if there is nothing like that in the arguments.
func handleSetup(args []string) (code int, done bool) {
	fail := func(err error) (int, bool) {
		fmt.Fprintln(os.Stderr, "oopsdex:", err)
		return 1, true
	}
	f, err := findFolders()
	for _, arg := range args {
		switch {
		case strings.HasPrefix(arg, setup), arg == counts, arg == sweeps, arg == left, arg == back, runtime.GOOS == "windows" && strings.HasPrefix(arg, removes):
			if err != nil {
				return fail(err)
			}
		default:
			continue
		}
		switch {
		case arg == counts:
			n, err := remove.Count(f.data)
			if err != nil {
				return -1, true
			}
			return n, true
		case arg == left || arg == back:
			program, err := startup.Program()
			if err != nil {
				return fail(err)
			}
			return control.Leave(control.New(program), control.NewAsker(program), controlFile(f.config), arg == back), true
		case arg == sweeps:
			io.Copy(io.Discard, os.Stdin) // it ends together with the app
			time.Sleep(time.Second)
			c, _ := removeChoice(append(args, removes+string(remove.Keep)))
			remove.Sweep(f.config, f.data, f.web(), c)
			return 0, true
		case strings.HasPrefix(arg, removes):
			return removeData(f, args)
		}
		if err := set(strings.TrimPrefix(arg, setup)); err != nil {
			return fail(err)
		}
		return 0, true
	}
	return 0, false
}

// set turns the parts on and off that somebody chose in the installer.
func set(choices string) error {
	program, err := startup.Program()
	if err != nil {
		return err
	}
	start, err := startup.New()
	if err != nil {
		return err
	}
	var all []error
	for _, one := range strings.Split(choices, ",") {
		what, state, _ := strings.Cut(one, ":")
		on := state == "on"
		if !on && state != "off" {
			return fmt.Errorf("%q is neither on nor off", one)
		}
		switch what {
		case "start":
			all = append(all, start.Set(on))
		case "menu":
			all = append(all, menu.Set(program, on))
		case "terminal":
			all = append(all, remove.UserPath(inTerminal(program), on))
		default:
			return fmt.Errorf("nobody knows %q", what)
		}
	}
	return errors.Join(all...)
}

// removeChoice reads what somebody chose in the uninstaller.
func removeChoice(args []string) (remove.Choice, error) {
	c := remove.Choice{Settings: slices.Contains(args, alsoAll), Known: slices.Contains(args, alsoSet)}
	for _, arg := range args {
		if files, ok := strings.CutPrefix(arg, removes); ok {
			c.Files = remove.Files(files)
		}
	}
	if !slices.Contains([]remove.Files{remove.Keep, remove.Delete, remove.Back}, c.Files) {
		return c, fmt.Errorf("say %skeep, %sdelete or %sback", removes, removes, removes)
	}
	return c, nil
}

// removeData is for the uninstaller of Windows, which removes the program and its entries itself. The exit code is the
// number of files that are still in the quarantine, and the text is the reason. If they should go away or back, nothing
// else happens then, and somebody can choose again.
func removeData(f folders, args []string) (code int, done bool) {
	c, err := removeChoice(args)
	if err != nil {
		fmt.Println(err)
		return -1, true
	}
	left, why := remove.Quarantine(context.Background(), f.data, c.Files)
	if left > 0 && c.Files != remove.Keep {
		fmt.Print(why)
		return left, true
	}
	program, err := startup.Program()
	if err == nil {
		c.Rules = control.Leave(control.New(program), control.Asker{}, controlFile(f.config), false)
	}
	remove.Clear(f.config, f.data, c, left)
	if err == nil {
		remove.UserPath(inTerminal(program), false)
	}
	return left, true
}

// rightClick is "Check with Oopsdex" in the menu of the right mouse button.
type rightClick struct{ program string }

func (r rightClick) Has() bool         { return menu.Has }
func (r rightClick) On() bool          { return menu.On(r.program) }
func (r rightClick) Set(on bool) error { return menu.Set(r.program, on) }

// fileToCheck is the file or folder that somebody chose in that menu.
func fileToCheck(args []string, folder string) string {
	at := slices.Index(args, menu.Check)
	if at < 0 || at+1 >= len(args) || args[at+1] == "" {
		return ""
	}
	if file := args[at+1]; filepath.IsAbs(file) || folder == "" {
		return file
	}
	return filepath.Join(folder, args[at+1])
}

// check opens the window and looks at one file.
func (d *desktop) check(file string) {
	d.open()
	page.Dropped(d.parts, []string{file})
}

func removeWanted(args []string) bool {
	return slices.ContainsFunc(args, func(a string) bool { return strings.HasPrefix(a, removes) })
}

// remove is for "--remove=" while the app is open. It does the same as the page Settings, and then ends the app.
func (d *desktop) remove(args []string) {
	c, err := removeChoice(args)
	if err != nil {
		return
	}
	if r := d.remover.Do(context.Background(), c); r.Stuck > 0 {
		d.watch.Say(&watch.Problem{Says: "Oopsdex is still installed, because files are still in the quarantine.", Detail: r.Why})
		d.open()
		return
	}
	d.Quit()
}

// removeAll is for "--remove=" in a terminal while no app is open.
func (d *desktop) removeAll(args []string) error {
	c, err := removeChoice(args)
	if err != nil {
		return err
	}
	r := d.remover.Do(context.Background(), c)
	if r.Stuck > 0 {
		return fmt.Errorf("nothing was removed, because files are still in the quarantine: %s", r.Why)
	}
	for _, line := range r.Problems {
		fmt.Println(line)
	}
	if r.Left > 0 {
		fmt.Println("Files are still in the quarantine:", r.Folder)
	}
	if r.Program != "" {
		fmt.Println("Now delete this:", r.Program)
	}
	if r.Command != "" {
		fmt.Println("Now remove the package:", r.Command)
	}
	return nil
}
