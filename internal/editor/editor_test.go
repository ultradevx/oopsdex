package editor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestMain lets the test program play an editor: then it writes the arguments that it got into a file.
func TestMain(m *testing.M) {
	if got := os.Getenv("OOPSDEX_TEST_EDITOR"); got != "" {
		data, _ := json.Marshal(os.Args[1:])
		os.WriteFile(got, data, 0o600)
		if os.Getenv("OOPSDEX_TEST_EDITOR_FAILS") != "" {
			os.Exit(3)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// strange is a file of a project from a stranger. Its name looks like an option, and has what a shell or cmd.exe
// would read.
func strange(t *testing.T) string {
	name := `--inspect=9229 & echo %PATH% ^ (1) 'ü'.js` // Windows allows no " in a name
	if runtime.GOOS != "windows" {
		name = "--inspect=9229 & echo $HOME `id` \"x\" ; rm -rf ~ 'ü'.js"
	}
	return filepath.Join(t.TempDir(), "my project", name)
}

// The arguments for a file with a strange name are exact: one whole path that never becomes an option.
func TestArgs(t *testing.T) {
	file := strange(t)
	type example struct {
		file string
		line int
		want []string
	}
	examples := []example{
		{file, 7, []string{"--goto", file + ":7"}},
		{file, 0, []string{file}},
	}
	if runtime.GOOS == "windows" {
		examples = append(examples,
			example{`C:\Users\Ann\shop\api\orders.js`, 12, []string{"--goto", `C:\Users\Ann\shop\api\orders.js:12`}},
			example{`\\server\share\my shop\a.js`, 3, []string{"--goto", `\\server\share\my shop\a.js:3`}},
		)
	} else {
		examples = append(examples,
			example{"/home/ann/shop/api/orders.js", 12, []string{"--goto", "/home/ann/shop/api/orders.js:12"}},
			example{"/home/ann/shop/x:5", 3, []string{"/home/ann/shop/x:5"}}, // --goto would open x at line 5
			example{"/home/ann/shop/a::b.js", 3, []string{"/home/ann/shop/a::b.js"}},
		)
	}
	for _, e := range examples {
		if got, err := args(e.file, e.line); err != nil || !reflect.DeepEqual(got, e.want) {
			t.Errorf("%q, line %d: got %q, %v, want %q", e.file, e.line, got, err, e.want)
		}
	}
	for _, file := range []string{"--version", filepath.Join("shop", "a.js"), ""} {
		if got, err := args(file, 7); err == nil {
			t.Errorf("%q isn't a whole path, but it gives %q", file, got)
		}
	}
}

// The editor gets exactly these arguments from the system, without a shell.
// A workspace would open with its folders, settings and tasks. In the project of a stranger, nobody wants that.
func TestWorkspace(t *testing.T) {
	folder := t.TempDir()
	for name, can := range map[string]bool{"shop.code-workspace": false, "SHOP.Code-Workspace": false, "shop.code-workspace. ": false, "code-workspace": true, "shop.code-workspace.js": true, "a.js": true} {
		if CanOpen(name) != can {
			t.Errorf("%q: want %v", name, can)
		}
		if got, err := args(filepath.Join(folder, name), 4); (err == nil) != can {
			t.Errorf("%q gives %q, %v", name, got, err)
		}
	}
}

func TestOpen(t *testing.T) {
	test, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	got := filepath.Join(t.TempDir(), "got.json")
	t.Setenv("OOPSDEX_TEST_EDITOR", got)
	file, e := strange(t), Editor{Name: "Test", program: test}
	read := func() []string {
		t.Helper()
		var list []string
		for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
			if data, err := os.ReadFile(got); err == nil && json.Unmarshal(data, &list) == nil {
				return list
			}
		}
		t.Fatal("the editor didn't start")
		return nil
	}
	if err := e.Open(file, 7); err != nil {
		t.Fatal(err)
	}
	if list, want := read(), []string{"--goto", file + ":7"}; !reflect.DeepEqual(list, want) {
		t.Errorf("the editor got %q, want %q", list, want)
	}

	os.Remove(got)
	t.Setenv("OOPSDEX_TEST_EDITOR_FAILS", "1")
	if err := e.Open(file, 7); err == nil || !strings.Contains(err.Error(), filepath.Base(test)) {
		t.Errorf("an editor that ends with an error: got %v", err)
	}
	read()

	os.Remove(got)
	if err := e.Open("--version", 7); err == nil {
		t.Error("a path that isn't whole gets to the editor")
	}
	time.Sleep(200 * time.Millisecond)
	if _, err := os.Stat(got); err == nil {
		t.Error("the editor started with a path that isn't whole")
	}
}

// Only a program that is there counts, and only the first place of each editor.
func TestFound(t *testing.T) {
	dir := t.TempDir()
	program := func(name string, mode os.FileMode) string {
		file := filepath.Join(dir, name)
		if err := os.WriteFile(file, nil, mode); err != nil {
			t.Fatal(err)
		}
		return file
	}
	code, other, cursor := program("code", 0o755), program("other", 0o755), program("cursor", 0o755)
	list := []place{
		{"VS Code", filepath.Join(dir, "missing")},
		{"VS Code", dir},    // a folder
		{"VS Code", "code"}, // not a whole path, so it would depend on the folder that Oopsdex runs in
		{"VS Code", ""},
		{"VS Code", code},
		{"VS Code", other},
		{"Cursor", cursor},
	}
	want := []Editor{{"VS Code", code}, {"Cursor", cursor}}
	if got := found(list); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if runtime.GOOS != "windows" {
		if got := found([]place{{"VS Code", program("plain", 0o644)}}); len(got) != 0 {
			t.Errorf("a file that can't run counts: %+v", got)
		}
	}
	if names := Names(want); !reflect.DeepEqual(names, []string{"VS Code", "Cursor"}) {
		t.Errorf("names: %q", names)
	}
	if names, _ := json.Marshal(Names(nil)); string(names) != "[]" {
		t.Errorf("without an editor, the page gets %s", names)
	}
}

// Find looks where the installers put the editors.
func TestFind(t *testing.T) {
	dir := t.TempDir()
	install := func(parts ...string) string {
		file := filepath.Join(append([]string{dir}, parts...)...)
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, nil, 0o755); err != nil {
			t.Fatal(err)
		}
		return file
	}
	switch runtime.GOOS {
	case "windows":
		t.Setenv("LOCALAPPDATA", filepath.Join(dir, "local"))
		t.Setenv("ProgramFiles", filepath.Join(dir, "all"))
		if got := Find(); len(got) != 0 {
			t.Errorf("without an editor: %+v", got)
		}
		everybody := install("all", "Microsoft VS Code", "Code.exe")
		if got := Find(); !reflect.DeepEqual(got, []Editor{{"VS Code", everybody}}) {
			t.Errorf("for everybody: %+v", got)
		}
		mine, cursor := install("local", "Programs", "Microsoft VS Code", "Code.exe"), install("local", "Programs", "cursor", "Cursor.exe")
		if got := Find(); !reflect.DeepEqual(got, []Editor{{"VS Code", mine}, {"Cursor", cursor}}) {
			t.Errorf("for one person: %+v", got)
		}
	case "linux":
		t.Setenv("PATH", dir)
		if got := Find(); len(got) != 0 {
			t.Errorf("without an editor: %+v", got)
		}
		code := install("code")
		if got := Find(); !reflect.DeepEqual(got, []Editor{{"VS Code", code}}) {
			t.Errorf("got %+v", got)
		}
	case "darwin":
		t.Setenv("HOME", dir)
		code := install("Applications", "Visual Studio Code.app", "Contents", "Resources", "app", "bin", "code")
		if got := Find(); len(got) != 1 || got[0] != (Editor{"VS Code", code}) {
			t.Errorf("got %+v", got)
		}
	}
}
