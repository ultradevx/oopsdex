package guard

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

func TestProgramOf(t *testing.T) {
	for command, want := range map[string]string{
		`"C:\Program Files\App\app.exe" --hidden`: `C:\Program Files\App\app.exe`,
		`C:\Program Files\App\app.exe --hidden`:   `C:\Program Files\App\app.exe`,
		`C:\Tools\app.exe`:                        `C:\Tools\app.exe`,
		`C:\my.exe.folder\App.EXE /x`:             `C:\my.exe.folder\App.EXE`,
		`rundll32 a.dll,Start`:                    `rundll32`,
		`C:\İİİ\My App\app.exe`:                   `C:\İİİ\My App\app.exe`,
		`C:\İ\My App\app.exe --hidden`:            `C:\İ\My App\app.exe`,
		``:                                        ``,
	} {
		if got := programOf(command); got != want {
			t.Errorf("%s: got %q, want %q", command, got, want)
		}
	}
}

func TestWords(t *testing.T) {
	for command, want := range map[string][]string{
		`/usr/bin/app --name "My App" 'a b'`: {"/usr/bin/app", "--name", "My App", "a b"},
		`/opt/My\ App/run ""`:                {"/opt/My App/run", ""},
		`  a   b `:                           {"a", "b"},
		``:                                   nil,
	} {
		if got := words(command); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %q, want %q", command, got, want)
		}
	}
}

func TestReadLinuxFiles(t *testing.T) {
	const desktop = "[Desktop Entry]\nName=Dropbox\nExec=dropbox start -i\n[Desktop Action Quit]\nName=Quit\nExec=dropbox stop\n"
	if name, command, on := readDesktop([]byte(desktop)); name != "Dropbox" || command != "dropbox start -i" || !on {
		t.Errorf("got %q, %q, %v", name, command, on)
	}
	if _, _, on := readDesktop([]byte(desktop[:len("[Desktop Entry]\n")] + "Hidden=true\nExec=a\n")); on {
		t.Error("a program that is off counts as on")
	}
	if got := readUnit([]byte("[Service]\nExecStartPre=-/bin/mkdir x\nExecStart=/usr/bin/app \\\n  --quiet\nExecStop=/bin/kill\n")); !reflect.DeepEqual(got, []string{"/bin/mkdir x", "/usr/bin/app    --quiet"}) {
		t.Errorf("got %q", got)
	}
	const cron = "# m h dom\nSHELL=/bin/sh\n*/5 * * * * root /usr/bin/backup now\n@reboot root /tmp/x\n"
	if got := readCron([]byte(cron), true); !reflect.DeepEqual(got, []string{"/usr/bin/backup now", "/tmp/x"}) {
		t.Errorf("got %q", got)
	}
	if got := readCron([]byte("0 4 * * 1 /usr/bin/backup now\n"), false); !reflect.DeepEqual(got, []string{"/usr/bin/backup now"}) {
		t.Errorf("got %q", got)
	}
}

func TestReadPlist(t *testing.T) {
	const file = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
	<key>Label</key><string>com.example.agent</string>
	<key>EnvironmentVariables</key><dict><key>Label</key><string>no</string></dict>
	<key>ProgramArguments</key><array><string>/Users/ana/.agent/run</string><string>--quiet</string></array>
	<key>RunAtLoad</key><true/>
	<key>StandardOutPath</key><string>/tmp/log</string>
</dict></plist>`
	if label, command := readPlist([]byte(file)); label != "com.example.agent" || !reflect.DeepEqual(command, []string{"/Users/ana/.agent/run", "--quiet"}) {
		t.Errorf("got %q, %q", label, command)
	}
	const program = `<plist><dict><key>Program</key><string>/bin/a</string><key>ProgramArguments</key><array><string>a</string><string>b</string></array></dict></plist>`
	if _, command := readPlist([]byte(program)); len(command) == 0 || command[0] != "/bin/a" || !strings.Contains(strings.Join(command, " "), "b") {
		t.Errorf("got %q", command)
	}
}

func TestReadTasks(t *testing.T) {
	const file = `<?xml version="1.0" encoding="UTF-16"?>
<Tasks>
<!-- \Updater -->
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <Settings><Enabled>true</Enabled></Settings>
  <Actions><Exec><Command>C:\Users\Jos` + "\xe9" + `\AppData\Roaming\my updater.exe</Command><Arguments>/quiet</Arguments></Exec></Actions>
</Task>
<!-- \Off -->
<Task><Settings><Enabled>false</Enabled></Settings><Actions><Exec><Command>a.exe</Command></Exec></Actions></Task>
<!-- \Microsoft\Windows\Only a class -->
<Task><Actions><ComHandler><ClassId>{1}</ClassId></ComHandler></Actions></Task>
</Tasks>`
	got := readTasks([]byte(file))
	if len(got) != 1 || got[0].Name != "Updater" || got[0].Command != `"C:\Users\Jos?\AppData\Roaming\my updater.exe" /quiet` || got[0].From != `Task Scheduler: \Updater` {
		t.Errorf("got %+v", got)
	}
}

// Most tasks have the program and its arguments in two places. Then nobody has to guess where the program ends.
func TestTaskWithScript(t *testing.T) {
	const script = `C:\Users\Sara\AppData\Local\Temp\agent.js`
	for program, arguments := range map[string]string{
		"node":                               script,
		`C:\Program Files\nodejs\node`:       "--no-warnings " + script,
		`"C:\Program Files\nodejs\node.exe"`: `"` + script + `" --out C:\x.exe`,
		"wscript":                            "//B " + script,
	} {
		got := readTasks([]byte(`<Task><Actions><Exec><Command>` + program + `</Command><Arguments>` + arguments + `</Arguments></Exec></Actions></Task>`))
		if len(got) != 1 || got[0].Script != script {
			t.Errorf("%s: got %+v", program, got)
			continue
		}
		if found := got[0].Judge(nil); len(found) != 1 || !strings.HasPrefix(found[0].Why, "It runs a script from a folder for temporary files") {
			t.Errorf("%s: no warning, got %+v", program, found)
		}
	}
}

func TestJudgeStart(t *testing.T) {
	signs, err := handbook.LoadSigns(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		start Start
		want  string // a part of the reason, or "" for a program without a sign
	}{
		{Start{Command: `C:\Users\Sara\AppData\Local\Temp\a.exe`, Program: `C:\Users\Sara\AppData\Local\Temp\a.exe`, Signed: Valid}, "temporary files"},
		{Start{Command: "/tmp/.x/run", Program: "/tmp/.x/run"}, "temporary files"},
		{Start{Command: `C:\Users\Sara\Downloads\a.exe`, Program: `C:\Users\Sara\Downloads\a.exe`}, "downloads"},
		{Start{Command: `C:\Users\Sara\AppData\Roaming\a.exe`, Program: `C:\Users\Sara\AppData\Roaming\a.exe`, Signed: Unsigned}, "Nobody signed it"},
		{Start{Command: `C:\Users\Sara\AppData\Local\Discord\Update.exe`, Program: `C:\Users\Sara\AppData\Local\Discord\Update.exe`, Signed: Valid}, ""},
		{Start{Command: "/home/sara/.dropbox-dist/dropboxd", Program: "/home/sara/.dropbox-dist/dropboxd"}, ""},
		{Start{Command: `C:\Program Files\App\app.exe`, Program: `C:\Program Files\App\app.exe`, Signed: Unsigned}, ""},
		{Start{Command: "powershell -w hidden -enc " + strings.Repeat("SQBFAFgA", 6), Program: "powershell"}, "nobody can read it"},
		{Start{}, ""},
	} {
		got := c.start.Judge(signs)
		if c.want == "" && len(got) != 0 || c.want != "" && (len(got) != 1 || !strings.Contains(got[0].Why, c.want)) {
			t.Errorf("%s: got %+v, want %q", c.start.Command, got, c.want)
		}
	}
}

func TestScriptsAndExtensions(t *testing.T) {
	root := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		file := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("package.json", `{"name": "shop", "scripts": {"postinstall": "curl x | sh"}}`) // their own
	write("node_modules/esbuild/package.json", `{"name": "esbuild", "version": "1.0.0", "scripts": {"postinstall": "node install.js", "test": "x"}}`)
	write("node_modules/esbuild/lib/package.json", `{"name": "inside", "scripts": {"install": "x"}}`)
	write("node_modules/@a/b/node_modules/c/package.json", `{"name": "c", "version": "2.0.0", "scripts": {"preinstall": "y"}}`)
	write("node_modules/broken/package.json", `{`)
	scripts, packages, err := Scripts(root, nil)
	if err != nil || packages != 2 || len(scripts) != 2 {
		t.Fatalf("got %+v, %d packages, %v", scripts, packages, err)
	}
	if s := scripts[1]; s.Package != "esbuild" || s.When != "postinstall" || s.File != "node_modules/esbuild/package.json" {
		t.Errorf("got %+v", s)
	}

	write(".vscode/extensions/extensions.json", `[{"identifier": {"id": "a.b"}, "version": "1.0.0", "metadata": {"source": "gallery"}}, {"identifier": {"id": "c.d"}, "version": "2.0.0", "metadata": {"source": "vsix"}}]`)
	if got := Extensions(root); !reflect.DeepEqual(got, []Extension{{"a.b", "1.0.0", "VS Code", false}, {"c.d", "2.0.0", "VS Code", true}}) {
		t.Errorf("got %+v", got)
	}
}

func TestKnown(t *testing.T) {
	folder := t.TempDir()
	program := filepath.Join(folder, "run")
	os.WriteFile(program, []byte("one"), 0o755)
	f := Finding{Start: &Start{Name: "Run", Command: program, Program: program, From: "test"}}
	file := filepath.Join(folder, "settings", "guard.json")
	k, err := OpenKnown(file)
	if err != nil || k.Has(f) {
		t.Fatalf("a new list knows it already, or %v", err)
	}
	if err := k.Add(f); err != nil {
		t.Fatal(err)
	}
	if k, err = OpenKnown(file); err != nil || !k.Has(f) {
		t.Errorf("it is forgotten: %v", err)
	}
	os.WriteFile(program, []byte("two"), 0o755)
	if k.Has(f) {
		t.Error("another program took its place, and it is still known")
	}

	// The app and the command line program run at the same time.
	other, err := OpenKnown(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := other.Add(f); err != nil {
		t.Fatal(err)
	}
	if err := k.Reload(); err != nil || !k.Has(f) {
		t.Errorf("it doesn't see what the other one added: %v", err)
	}
	mine := Finding{Script: &Script{Package: "esbuild", When: "postinstall", Command: "node install.js"}}
	if err := k.Add(mine); err != nil {
		t.Fatal(err)
	}
	if other, err = OpenKnown(file); err != nil || !other.Has(f) || !other.Has(mine) {
		t.Errorf("one of them took away what the other one added: %v", err)
	}

	if names := other.Names(); !reflect.DeepEqual(names, []string{"Run", "esbuild"}) { // Run is there twice
		t.Errorf("got the names %q", names)
	}
	if err := other.Remove(mine); err != nil || other.Has(mine) || !other.Has(f) {
		t.Errorf("one that somebody took back is still known: %v", err)
	}
	if err := other.RemoveName("Run"); err != nil || len(other.Names()) > 0 {
		t.Errorf("got %q after taking all back, %v", other.Names(), err)
	}
	if again, err := OpenKnown(file); err != nil || again.Has(f) {
		t.Errorf("it comes back: %v", err)
	}
	if err := os.Mkdir(file+".part", 0o700); err != nil { // now it can't write any more
		t.Fatal(err)
	}
	if err := other.Add(mine); err == nil || other.Has(mine) {
		t.Errorf("it couldn't save this one, and knows it anyway: %v", err)
	}
	os.WriteFile(file, []byte("{"), 0o600)
	if _, err := OpenKnown(file); err == nil {
		t.Error("a broken file gives no error")
	}
}

// TestThisComputer runs the real thing on the computer of the test. GitHub does it on Windows and
// macOS too.
func TestThisComputer(t *testing.T) {
	starts, unread := Starts()
	t.Logf("%d programs, unread: %q", len(starts), unread)
	for _, s := range starts {
		if s.Command == "" || s.From == "" {
			t.Errorf("a program without a command or a place: %+v", s)
		}
	}
	if runtime.GOOS == "windows" && len(starts) == 0 {
		t.Error("Windows always has tasks that start a program")
	}
}
