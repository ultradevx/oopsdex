package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

func newWatcher(t *testing.T) (*Watcher, *Known) {
	t.Helper()
	signs, err := handbook.LoadSigns(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	known, err := OpenKnown(filepath.Join(t.TempDir(), "guard.json"))
	if err != nil {
		t.Fatal(err)
	}
	return NewWatcher(signs, known), known
}

// told gives the events in short, like "new Editor" or "finding Update".
func told(events []Event) string {
	var out []string
	for _, e := range events {
		name, what := "", "new"
		if e.Start != nil {
			name = e.Start.Name
		} else {
			name = e.Connection.Name
		}
		if e.Changed {
			what = "changed"
		}
		if len(e.Findings) > 0 {
			what = "finding"
		}
		out = append(out, what+" "+name)
	}
	return strings.Join(out, ", ")
}

func TestWatchStarts(t *testing.T) {
	w, known := newWatcher(t)
	program := func(name, command string) Start {
		return Start{Name: name, Command: command, Program: programOf(command), From: "HKCU"}
	}
	look := func(what, want string, unread []string, starts ...Start) {
		t.Helper()
		if got := told(w.LookAtStarts(starts, unread)); got != want {
			t.Errorf("%s: got %q, want %q", what, got, want)
		}
	}
	editor := program("Editor", `C:\Program Files\Editor\editor.exe`)
	loader := program("Loader", "mshta https://203.0.113.24/a.hta")
	look("the first look", "finding Loader", nil, editor, loader)
	look("nothing is new", "", nil, editor, loader)

	chat := program("Chat", `C:\Program Files\Chat\chat.exe`)
	look("a new program", "new Chat", nil, editor, loader, chat)
	look("the system doesn't answer", "", []string{"HKCU"})
	look("it answers again", "", nil, editor, loader, chat)
	look("another command", "changed Editor", nil, program("Editor", `C:\Program Files\Editor\editor.exe --quiet`), chat)

	hidden := program("Hidden", `C:\Users\Sara\AppData\Local\Temp\a.exe`)
	look("a new one with a finding is one event", "finding Hidden", nil, editor, hidden)
	look("the finding only once", "", nil, editor, hidden)

	mine := program("Mine", `C:\Users\Sara\AppData\Local\Temp\mine.exe`)
	if err := known.Add(mine.Judge(nil)...); err != nil {
		t.Fatal(err)
	}
	look("one that somebody knows", "", nil, editor, mine)

	two := []Start{program("Two", "one.exe"), program("Two", "two.exe")}
	look("one program with two commands", "new Two, new Two", nil, two...)

	// A signature that isn't right any more: somebody has changed the file.
	tool := program("Tool", `C:\Users\Sara\AppData\Local\Tool\tool.exe`)
	tool.Signed = Valid
	look("a signed program", "new Tool", nil, tool)
	tool.Signed = Unsigned
	look("its file is replaced", "finding Tool", nil, tool)
}

func TestWatchUpdates(t *testing.T) {
	w, _ := newWatcher(t)
	updater := func(version, id string) []Start {
		name := "UpdaterTask" + version + "{" + id + "}"
		file := `C:\Program Files\Updater\` + version + `\updater.exe`
		return []Start{{Name: name, From: `Task Scheduler: \` + name, Command: `"` + file + `" --wake`, Program: file}}
	}
	w.LookAtStarts(updater("134.0.6985.0", "8c3e4f1a-0000-4000-8000-000000000001"), nil)
	if got := told(w.LookAtStarts(updater("135.0.7001.2", "8c3e4f1a-0000-4000-8000-000000000002"), nil)); got != "" {
		t.Errorf("only the version is new, got %q", got)
	}
	other := updater("135.0.7001.2", "8c3e4f1a-0000-4000-8000-000000000002")
	other[0].Command += " https://203.0.113.24"
	if got := told(w.LookAtStarts(other, nil)); !strings.HasPrefix(got, "changed UpdaterTask") {
		t.Errorf("the command is new, got %q", got)
	}
}

// TestWatchUnread starts with the computer, when the task scheduler doesn't answer yet.
func TestWatchUnread(t *testing.T) {
	w, _ := newWatcher(t)
	task := func(name, command string) Start {
		return Start{Name: name, Command: command, Program: programOf(command), From: `Task Scheduler: \` + name}
	}
	list := []Start{task("Backup", `C:\Program Files\Backup\backup.exe`), task("Bad", `C:\Users\Sara\AppData\Local\Temp\a.exe`)}
	w.LookAtStarts(nil, []string{"Task Scheduler"})
	if got := told(w.LookAtStarts(nil, []string{"Task Scheduler"})); got != "" {
		t.Errorf("still no answer: got %q", got)
	}
	if got := told(w.LookAtStarts(list, nil)); got != "finding Bad" {
		t.Errorf("the tasks were there before, so only the finding counts: got %q", got)
	}
	if got := told(w.LookAtStarts(append(list, task("Later", `C:\Later\later.exe`)), nil)); got != "new Later" {
		t.Errorf("got %q", got)
	}
}

func TestWatchReplacedFile(t *testing.T) {
	w, _ := newWatcher(t)
	file := filepath.Join(t.TempDir(), "run")
	os.WriteFile(file, []byte("one"), 0o755)
	starts := []Start{{Name: "Run", Command: "mshta https://203.0.113.24/a.hta", Program: file, From: "HKCU"}}
	w.LookAtStarts(starts, nil)
	if got := told(w.LookAtStarts(starts, nil)); got != "" {
		t.Errorf("got %q", got)
	}
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(file, later, later); err != nil {
		t.Fatal(err)
	}
	if got := told(w.LookAtStarts(starts, nil)); got != "finding Run" {
		t.Errorf("the file is another one, so it should be there again: got %q", got)
	}
}

// Somebody said that they know a program, and takes that back.
func TestForget(t *testing.T) {
	w, known := newWatcher(t)
	starts := []Start{{Name: "Loader", Command: "mshta https://203.0.113.24/a.hta", From: "HKCU"}, {Name: "Other", Command: "mshta https://203.0.113.25/b.hta", From: "HKCU"}}
	online := []Connection{{Program: "/tmp/.x/run", Name: "run", Remote: to("203.0.113.24:443")}}
	var all []Finding
	for _, e := range append(w.LookAtStarts(starts, nil), w.LookAtConnections(online)...) {
		all = append(all, e.Findings...)
	}
	if err := known.Add(all...); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Loader", "/tmp/.x/run"} {
		if err := known.RemoveName(name); err != nil {
			t.Fatal(err)
		}
		w.Forget(name)
	}
	if got := told(w.LookAtStarts(starts, nil)); got != "finding Loader" {
		t.Errorf("got %q", got)
	}
	if got := told(w.LookAtConnections(online)); got != "finding run" {
		t.Errorf("got %q", got)
	}
}

func TestWatchConnections(t *testing.T) {
	w, known := newWatcher(t)
	talks := func(program string, pid int) Connection {
		return Connection{Program: program, Name: baseName(program), PID: pid, Remote: to("203.0.113.24:443")}
	}
	look := func(what, want string, list ...Connection) {
		t.Helper()
		if got := told(w.LookAtConnections(list)); got != want {
			t.Errorf("%s: got %q, want %q", what, got, want)
		}
	}
	browser := talks(`C:\Program Files\Browser\browser.exe`, 10)
	look("the first look", "finding a.exe", browser, talks(`C:\Users\Sara\AppData\Local\Temp\a.exe`, 11), talks(`C:\Users\Sara\AppData\Local\Temp\a.exe`, 12))
	look("nothing is new", "", browser, talks(`c:\users\sara\appdata\local\temp\A.EXE`, 13))
	look("its connection is closed", "")
	look("it is open again", "", talks(`C:\Users\Sara\AppData\Local\Temp\a.exe`, 14))
	look("two others", "finding game.exe, finding run", talks(`C:\Users\Sara\Downloads\game.exe`, 15), talks("/tmp/.x/run", 16))
	look("a program that nobody can see", "", Connection{Name: "svchost.exe", PID: 4, Remote: to("203.0.113.24:443")})

	// "go run" uses another folder each time.
	look("go run", "finding main", talks("/tmp/go-build123/b001/exe/main", 17))
	look("go run again", "", talks("/tmp/go-build456/b001/exe/main", 18))

	// UDP counts like TCP: only the place of the program does.
	quic, other := talks("/tmp/.x/quic", 21), talks("/tmp/.x/quic", 21)
	quic.UDP, other.UDP, other.Remote = true, true, to("203.0.113.25:443")
	look("UDP", "finding quic", quic, other)
	look("UDP again", "", quic)

	unsigned := talks(`C:\Users\Sara\AppData\Roaming\tool.exe`, 19)
	look("not signed, or nobody knows it", "", unsigned)
	unsigned.Signed = Unsigned
	look("not signed", "finding tool.exe", unsigned)

	file := filepath.Join(t.TempDir(), "mine")
	os.WriteFile(file, []byte("one"), 0o755)
	if placeOf(file) != placeTemporary {
		t.Skipf("the temporary folder is somewhere else: %s", file)
	}
	f, ok := ProgramFinding(file)
	if !ok || f.Name() != file {
		t.Fatalf("got %+v, %v", f, ok)
	}
	if err := known.Add(f); err != nil {
		t.Fatal(err)
	}
	look("one that somebody knows", "", talks(file, 20))
	os.WriteFile(file, []byte("two"), 0o755)
	if known.Has(f) {
		t.Error("another program took its place, and it is still known")
	}
	for _, wrong := range []string{file + "-missing", filepath.Dir(file), "mine", ""} {
		if _, ok := ProgramFinding(wrong); ok {
			t.Errorf("%q is no program", wrong)
		}
	}
}
