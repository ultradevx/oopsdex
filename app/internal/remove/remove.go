// Package remove takes Oopsdex away again: what it made for this user, and the program where it can do that
// itself. On Windows the uninstaller does the rest, see build/windows/installer.nsi.
//
// It only deletes files whose names it knows. Files in the quarantine only go away or back when somebody chose that,
// and the list of programs that somebody knows stays, because "oopsdex" for the terminal uses it too.
package remove

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/peek"
)

// Files is what should happen to the files in the quarantine.
type Files string

const (
	Keep   Files = "keep"   // they stay where they are, and ReadMe says what they are
	Delete Files = "delete" // for good
	Back   Files = "back"   // to their old places
)

// Choice is what somebody chose.
type Choice struct {
	Files    Files
	Settings bool // also delete the settings and the history
	Known    bool // also delete the list of programs that somebody knows
	Rules    int  // so many rules of Oopsdex stay in Windows, see internal/control
}

// Downloaded is the folder for the download of an update, next to the quarantine. See package newer.
const Downloaded = "update"

// ReadMe is a text next to the quarantine, if it stays.
const ReadMe = "READ ME.txt"

// Control is the file with what was there before Oopsdex changed the rules of Windows. See internal/control.
const Control = "control.json"

// Startup is the entry that starts Oopsdex with the computer.
type Startup interface {
	Has() bool // also if somebody turned it off in Windows
	Set(on bool) error
}

// Options is what a Remover needs.
type Options struct {
	Config  string   // the folder of Oopsdex with the settings
	Data    string   // the one with the quarantine and the history, see guard.DataFolder
	Web     []string // what the window keeps, only for itself
	Program Program
	Startup Startup

	Stop  func()                   // ends what still writes, like a scan
	Trash func(place string) error // moves a file or an app into the trash
	Rest  func()                   // ends what is still running of the window, so that it writes nothing more. Or nil
	Last  func(c Choice) error     // calls Sweep after the end of the app, if the app can't do that itself. Or nil
}

// Remover removes Oopsdex once.
type Remover struct {
	o Options

	mu     sync.Mutex
	result *Result
	choice Choice
}

// View is what the page shows, as JSON.
type View struct {
	Kind    Kind    `json:"kind"`
	Files   int     `json:"files"`   // in the quarantine
	Unknown bool    `json:"unknown"` // nobody can read the quarantine, so there can be files
	Done    *Result `json:"done"`    // what happened, or null
}

// Result is what happened.
type Result struct {
	Stuck    int      `json:"stuck"`    // so many files didn't go away or back. Then nothing else has happened
	Why      string   `json:"why"`      // and why
	Left     int      `json:"left"`     // so many files are still in the quarantine
	Folder   string   `json:"folder"`   // of the quarantine, if something is left there
	Program  string   `json:"program"`  // the file or the app that somebody still has to delete. "" if it is gone
	Command  string   `json:"command"`  // or the command that removes the package
	Settings bool     `json:"settings"` // the settings and the history are still there
	Known    bool     `json:"known"`    // the list of programs that somebody knows is still there
	Problems []string `json:"problems"` // what didn't work, in sentences
}

// New makes a Remover.
func New(o Options) *Remover { return &Remover{o: o} }

// View counts the files in the quarantine.
func (r *Remover) View() View {
	n, err := Count(r.o.Data)
	r.mu.Lock()
	defer r.mu.Unlock()
	return View{Kind: r.o.Program.Kind, Files: n, Unknown: err != nil, Done: r.result}
}

// Done says whether Oopsdex is removed. It then only has to end.
func (r *Remover) Done() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.result != nil
}

// Command is the command that removes the package, after the click. "" if there is none.
func (r *Remover) Command() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.result == nil {
		return ""
	}
	return r.result.Command
}

// Place is what somebody still has to delete, after the click.
func (r *Remover) Place() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.result == nil {
		return ""
	}
	return r.result.Program
}

// Start opens the uninstaller of Windows, which ends this app then.
func (r *Remover) Start() error {
	if r.o.Program.Kind != Installer {
		return errors.New("Oopsdex has no uninstaller here")
	}
	return exec.Command(filepath.Join(filepath.Dir(r.o.Program.Place), Uninstaller)).Start()
}

// Do removes everything. If files can't go away or back, it says so and removes nothing else. Then somebody can
// choose again, also Keep.
func (r *Remover) Do(ctx context.Context, c Choice) Result {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.result != nil {
		return *r.result
	}
	left, why := Quarantine(ctx, r.o.Data, c.Files)
	if left > 0 && c.Files != Keep {
		return Result{Stuck: left, Why: why, Problems: []string{}}
	}
	out := Result{Left: left, Settings: !c.Settings, Problems: []string{}}
	if left > 0 {
		out.Folder = r.o.Data
	}
	if r.o.Stop != nil {
		r.o.Stop()
	}
	if err := r.stopStart(); err != nil {
		out.Problems = append(out.Problems, "Oopsdex couldn't remove its entry for the start of the computer. After this, it starts nothing.")
	}
	if err := Clear(r.o.Config, r.o.Data, c, left); err != nil {
		out.Problems = append(out.Problems, "Some files of Oopsdex are still there: "+err.Error())
	}
	if _, err := os.Lstat(filepath.Join(r.o.Config, "guard.json")); err == nil {
		out.Known = true
	}
	if r.o.Last != nil { // before the program goes away
		if err := r.o.Last(c); err != nil {
			out.Problems = append(out.Problems, "Some files of the window can stay: "+err.Error())
		}
	}
	switch p := r.o.Program; p.Kind {
	case AppImage, App:
		if err := r.o.Trash(p.Place); err != nil {
			out.Program = p.Place
		}
	case Package:
		out.Command = p.Command
	default:
		out.Program = p.Place
	}
	r.result, r.choice = &out, c
	return out
}

// stopStart removes the entry only if it starts this program. Another Oopsdex can have one with the same name.
func (r *Remover) stopStart() error {
	if !r.o.Startup.Has() {
		return nil
	}
	return r.o.Startup.Set(false)
}

// Sweep is for the end of the app, when nothing writes any more. It does nothing if Oopsdex stays.
func (r *Remover) Sweep() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.result == nil {
		return
	}
	r.stopStart()
	if r.o.Rest != nil {
		r.o.Rest()
	}
	Sweep(r.o.Config, r.o.Data, r.o.Web, r.choice)
}

// Sweep removes what the window keeps, and what the app wrote after somebody removed it. Parts of the window end
// a moment later than the app, so it looks more than once.
func Sweep(config, data string, web []string, c Choice) {
	for range 6 {
		for _, place := range web {
			if !sameFolder(place, data) && !sameFolder(place, config) {
				os.RemoveAll(place)
			}
		}
		n, err := Count(data)
		if err != nil {
			n = 1 // nobody knows, so it stays
		}
		Clear(config, data, c, n)
		time.Sleep(sweepPause)
	}
}

var sweepPause = 300 * time.Millisecond

// sameFolder is for disks where "Oopsdex" and "oopsdex" are the same name.
func sameFolder(a, b string) bool {
	x, err := os.Stat(a)
	if err != nil {
		return false
	}
	y, err := os.Stat(b)
	return err == nil && os.SameFile(x, y)
}

// Count says how many files are in the quarantine, also the damaged ones. It makes no folder.
func Count(data string) (int, error) {
	if _, err := os.Lstat(filepath.Join(data, "quarantine")); errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	q, err := guard.OpenQuarantine(data)
	if err != nil {
		return 0, err
	}
	list, broken, err := q.List()
	return len(list) + len(broken), err
}

// Quarantine does with the files what somebody chose. left is how many are still there after that, and why is the
// first reason. If nobody can read the quarantine, left is 1.
func Quarantine(ctx context.Context, data string, what Files) (left int, why string) {
	n, err := Count(data)
	if err != nil {
		return 1, reason(err)
	}
	if n == 0 || what == Keep {
		return n, ""
	}
	q, err := guard.OpenQuarantine(data)
	if err != nil {
		return n, reason(err)
	}
	list, broken, err := q.List()
	if err != nil {
		return n, reason(err)
	}
	history := guard.OpenHistory(data)
	for _, k := range list {
		word := guard.WhatDeleted
		if what == Back {
			word = guard.WhatRestored
			_, err = q.Restore(ctx, k.ID)
		} else {
			err = q.Delete(ctx, k.ID)
		}
		if err != nil && !errors.Is(err, guard.ErrNotKept) {
			left++
			if why == "" {
				why = reason(err)
			}
			continue
		}
		history.Add(k.Record(word))
	}
	for _, file := range broken {
		if what == Delete {
			if err := os.Remove(file); err == nil || errors.Is(err, fs.ErrNotExist) {
				continue
			}
		}
		left++
		if why == "" {
			why = "It is damaged, so nobody can bring it back."
		}
	}
	return left, why
}

// reasons are the errors that somebody can do something about.
var reasons = []error{guard.ErrPlaceTaken, guard.ErrNoSpace, guard.ErrNoRight, guard.ErrFileInUse, guard.ErrOtherHome}

// reason never has the name of a file in it, because the uninstaller shows it too.
func reason(err error) string {
	for _, known := range reasons {
		if errors.Is(err, known) {
			text := known.Error()
			return strings.ToUpper(text[:1]) + text[1:] + "."
		}
	}
	return "The computer didn't allow it. Maybe the antivirus program stopped it."
}

// Clear deletes the files of Oopsdex that somebody doesn't want to keep, and the folders that are empty after that.
// left is how many files are in the quarantine.
func Clear(config, data string, c Choice, left int) error {
	var files, folders []string
	if c.Settings {
		files = append(files, filepath.Join(config, "app.json"), filepath.Join(data, "history.jsonl"))
		if c.Rules == 0 { // otherwise, an Oopsdex that comes back can still undo them
			files = append(files, filepath.Join(config, Control))
		}
		files = append(files, parts(data)...)
	}
	if c.Known {
		known := filepath.Join(config, "guard.json")
		files = append(files, known, known+".part")
	}
	if runtime.GOOS == "windows" {
		// "oopsdex check" remembers its results here. It can always make them again.
		if err := os.RemoveAll(filepath.Join(data, "check")); err != nil {
			return err
		}
	}
	if err := os.RemoveAll(filepath.Join(data, Downloaded)); err != nil {
		return err
	}
	files = append(files, filepath.Join(data, ReadMe), filepath.Join(data, peek.File))
	if left == 0 {
		quarantine := filepath.Join(data, "quarantine")
		files = append(files, filepath.Join(quarantine, "lock"))
		folders = append(folders, quarantine)
	}
	var first error
	for _, file := range files {
		if err := os.Remove(file); err != nil && !gone(err) && first == nil {
			first = err
		}
	}
	for _, folder := range folders {
		os.Remove(folder)
	}
	if left > 0 || c.Rules > 0 {
		if err := os.MkdirAll(data, 0o700); err != nil && first == nil {
			first = err
		}
		if err := os.WriteFile(filepath.Join(data, ReadMe), []byte(readMe(left, c.Rules)), 0o600); err != nil && first == nil {
			first = err
		}
	} else if onlyLock(data) {
		os.Remove(filepath.Join(data, "lock"))
	}
	os.Remove(data) // only if it is empty
	os.Remove(config)
	return first
}

// gone is also for a folder that isn't there, or that is a file.
func gone(err error) bool { return errors.Is(err, fs.ErrNotExist) }

// parts are what a crash left of the history.
func parts(data string) (out []string) {
	entries, _ := os.ReadDir(data)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "history-") && strings.HasSuffix(e.Name(), ".part") {
			out = append(out, filepath.Join(data, e.Name()))
		}
	}
	return out
}

func onlyLock(folder string) bool {
	entries, err := os.ReadDir(folder)
	return err == nil && len(entries) == 1 && entries[0].Name() == "lock"
}

func readMe(files, rules int) (text string) {
	if files > 0 {
		are := "1 file is"
		if files != 1 {
			are = fmt.Sprintf("%d files are", files)
		}
		text = "Somebody removed Oopsdex, but " + are + ` still in its quarantine. That is the folder "quarantine" next to this text.
Nothing can start there.

To bring the files back or to look at them, install Oopsdex again: https://oopsdex.com/
To delete them for good, delete the whole folder where this text is.
`
	}
	if rules > 0 {
		are := "1 rule of Oopsdex is"
		if rules != 1 {
			are = fmt.Sprintf("%d rules of Oopsdex are", rules)
		}
		if text != "" {
			text += "\n"
		}
		text += "Somebody removed Oopsdex, but " + are + ` still in Windows: what it asks before a change, or which programs and
websites are blocked.

To take them back, install Oopsdex again and open its pages Rules and Firewall: https://oopsdex.com/
In Windows itself, the blocked programs are in the firewall, in the group "Oopsdex". The blocked websites are in the file
C:\Windows\System32\drivers\etc\hosts, in the lines that end with "Oopsdex blocks" and the name of the website.
`
	}
	if runtime.GOOS == "windows" {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	return text
}
