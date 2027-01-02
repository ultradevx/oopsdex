package cli

import (
	"fmt"
	"io"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/internal/project"
)

// quietLooks is how often runAgain waits at most until no more files change. Another program
// could write something all the time.
const quietLooks = 10

// runAgain runs the command, and again after each change in the current folder, until Ctrl+C.
func runAgain(once func() (code int, stopped bool, err error), log string, wait func() bool, stderr io.Writer) (int, error) {
	if wait == nil {
		var done func()
		wait, done = untilStopped(logPause)
		defer done()
	}
	now := lookAt(".")
	during := map[string]bool{} // files that changed while the command was running. true = we said so
	for first := true; ; first = false {
		code, stopped, err := once()
		switch {
		case stopped:
			return stoppedCode, nil
		case err != nil && first:
			return 0, err
		case err != nil: // another program may be building it right now
			fmt.Fprintln(stderr)
			say(stderr, "oopsdex: "+printableError(err))
		}

		// Somebody can save a file while the command is running. But many commands write files
		// too, and they must not start themselves again and again. So a new file doesn't count
		// here, and a changed one only the first time.
		before := now
		now = lookAt(".")
		var changed, again []string
		for _, name := range changes(before, now, log) {
			_, old := before[name]
			_, still := now[name]
			if !old || !still {
				continue
			}
			told, known := during[name]
			during[name] = known
			if !known {
				changed = append(changed, name)
			} else if !told {
				again = append(again, name)
			}
		}
		if len(changed) == 0 {
			if len(again) > 0 {
				fmt.Fprintln(stderr)
				say(stderr, "oopsdex: "+someFiles(again)+" changed in each run, so the command probably writes it. If it was you, save it again.")
			}
			text := "oopsdex: Waiting for a change in this folder. Ctrl+C ends it."
			if err == nil && code == exitOK {
				text = strings.Replace(text, "W", "the command worked. W", 1)
			}
			fmt.Fprintln(stderr)
			say(stderr, text)
		}
		for len(changed) == 0 {
			if !wait() {
				return stoppedCode, nil
			}
			next := lookAt(".")
			changed = changes(now, next, log)
			now = next
			for _, name := range changed {
				delete(during, name) // the command isn't running, so it was a person
			}
		}

		// Saving often changes several files, one after the other.
		for range quietLooks {
			if !wait() {
				return stoppedCode, nil
			}
			next := lookAt(".")
			more := changes(now, next, log)
			now = next
			if len(more) == 0 {
				break
			}
			changed = append(changed, more...)
		}
		slices.Sort(changed)
		fmt.Fprintln(stderr)
		say(stderr, "oopsdex: "+someFiles(slices.Compact(changed))+" changed. Running the command again.")
		fmt.Fprintln(stderr)
	}
}

// fileState is enough to see that a file has changed, without reading it.
type fileState struct {
	size int64
	time time.Time
}

// lookAt returns the state of all files in a folder by their name with "/", without installed packages and build
// results. Tests are part of it.
func lookAt(root string) map[string]fileState {
	files := map[string]fileState{}
	project.Exclude(nil).WalkDir(root, func(file string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return nil // it was deleted in the meantime, or belongs to somebody else
		case d.IsDir():
			if file != root && project.SkipDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if info, err := d.Info(); err == nil && d.Type().IsRegular() {
			files[filepath.ToSlash(file)] = fileState{info.Size(), info.ModTime()}
		}
		return nil
	})
	return files
}

// changes returns the files that are new, different or gone. It leaves out the log that the
// command writes, the files of editors, and what Git ignores, like caches and other logs. But
// .env counts, although Git ignores it: it is often what somebody has to fix.
func changes(before, after map[string]fileState, log string) []string {
	var changed []string
	var ignored *project.Ignored
	log = filepath.ToSlash(filepath.Clean(log))
	look := func(name string) {
		base := path.Base(name)
		if name == log || ofEditor(base) {
			return
		}
		if ignored == nil {
			ignored = project.NewIgnored(".") // only now, because .gitignore can change too
		}
		if strings.HasPrefix(base, ".env") || !ignored.Has(name) {
			changed = append(changed, name)
		}
	}
	for name, state := range after {
		if old, ok := before[name]; !ok || old.size != state.size || !old.time.Equal(state.time) {
			look(name)
		}
	}
	for name := range before {
		if _, ok := after[name]; !ok {
			look(name)
		}
	}
	slices.Sort(changed)
	return changed
}

// ofEditor finds the files that editors and macOS write next to the ones people work on.
func ofEditor(name string) bool {
	switch path.Ext(name) {
	case ".swp", ".swo", ".swx", ".tmp":
		return true
	}
	return strings.HasSuffix(name, "~") || strings.HasPrefix(name, ".#") || name == "4913" || name == ".DS_Store"
}
