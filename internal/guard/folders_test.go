package guard

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestTooOpen(t *testing.T) {
	root := string(filepath.Separator)
	home := filepath.Join(root, "users", "sara")
	temp := filepath.Join(root, "data", "scratch")
	for _, folder := range []string{root, filepath.Dir(home), home, filepath.Join(home, "Downloads"), filepath.Join(home, "AppData"),
		filepath.Join(home, "AppData", "Local", "x"), filepath.Join(root, "data"), temp, filepath.Join(root, "temp"),
		filepath.Join(root, "ProgramData", "x"), filepath.Join(root, "users", "Public"),
		filepath.Join(home, "Library"), filepath.Join(home, "library", "Application Support", "x"), filepath.Join(root, "Library", "x"),
		filepath.Join(root, "Users", "omar", "Library", "x"), filepath.Join(home, "code", "node_modules"), filepath.Join(home, "code", "Node_Modules", "x")} {
		if tooOpen(folder, home, temp) == "" {
			t.Errorf("%s is accepted", folder)
		}
	}
	for _, folder := range []string{filepath.Join(home, "code"), filepath.Join(home, "temperature"), filepath.Join(root, "work"),
		filepath.Join(home, "code", "library"), filepath.Join(home, "library-app"), filepath.Join(home, "node_modules-app")} {
		if why := tooOpen(folder, home, temp); why != "" {
			t.Errorf("%s: %s", folder, why)
		}
	}
}

func TestTrustedFolder(t *testing.T) {
	base := t.TempDir()
	// The tests run in the folder for temporary files, which no real folder of code is in.
	path := func(parts ...string) string { return filepath.Join(append([]string{base}, parts...)...) }
	for _, dir := range []string{"code/shop", "code-old", "outside"} {
		if err := os.MkdirAll(path(dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{"code/shop/shop.exe", "code/shop/loaded.exe", "code-old/shop.exe", "outside/evil.exe"} {
		if err := os.WriteFile(path(file), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	real, err := realPath(path("code"))
	if err != nil {
		t.Fatal(err)
	}
	f := &Folders{file: path("guard-folders.json"), list: []string{real}, system: runtime.GOOS, resolve: realPath,
		origin: func(p string) Origin { return Origin{Internet: filepath.Base(p) == "loaded.exe"} }}

	// placeOf sees the folder for temporary files in these paths, so under is checked by itself.
	for file, want := range map[string]bool{"code/shop/shop.exe": true, "code/shop/../shop/shop.exe": true,
		"code-old/shop.exe": false, "code/../outside/evil.exe": false} {
		got, err := realPath(path(file))
		if err != nil {
			t.Fatal(err)
		}
		if under(real, got) != want {
			t.Errorf("%s: got %v", file, !want)
		}
	}
	if runtime.GOOS == "windows" {
		if !under(real, filepath.Join(real, "SHOP", "Shop.EXE")) || !under(`C:\Code`, `c:\code\a.exe`) {
			t.Error("capital letters count")
		}
		// A junction in the folder leads outside of it.
		if out, err := exec.Command("cmd", "/c", "mklink", "/J", path("code", "link"), path("outside")).CombinedOutput(); err != nil {
			t.Fatal(string(out))
		}
	} else if err := os.Symlink(path("outside"), path("code", "link")); err != nil {
		t.Fatal(err)
	}
	if got, err := realPath(path("code", "link", "evil.exe")); err != nil || under(real, got) {
		t.Errorf("a link that leads outside counts: %s, %v", got, err)
	}

	// With made-up paths, the whole decision.
	code, projects := string(filepath.Separator)+filepath.Join("users", "sara", "code"), ""
	if runtime.GOOS == "windows" {
		code = `C:\Users\Sara\code`
	}
	projects = code + "-old"
	f.list, f.resolve = []string{code}, func(p string) (string, error) { return filepath.Clean(p), nil }
	build := filepath.Join(code, "shop", "shop.exe")
	if folder, ok := f.Trusts(build); !ok || folder != code {
		t.Errorf("the own build isn't trusted: %v", ok)
	}
	for _, other := range []string{filepath.Join(projects, "shop.exe"), filepath.Join(code, "loaded.exe"), filepath.Join(code, "Downloads", "x.exe")} {
		if runtime.GOOS != "linux" {
			if _, ok := f.Trusts(other); ok {
				t.Errorf("%s is trusted", other)
			}
		}
	}

	// Other people wrote the packages of npm. A folder with nearly the same name is still the own code.
	for file, want := range map[string]bool{
		filepath.Join(code, "shop", "node_modules", "evil", "evil.exe"): false,
		filepath.Join(code, "NODE_MODULES", ".bin", "evil.exe"):         false,
		filepath.Join(code, "my_node_modules", "shop.exe"):              true,
	} {
		if _, ok := f.Trusts(file); ok != want {
			t.Errorf("%s: trusted is %v", file, ok)
		}
	}

	// A link in the folder can lead to its downloads.
	linked := filepath.Join(code, "latest.exe")
	links := &Folders{list: f.list, origin: f.origin, resolve: func(string) (string, error) { return filepath.Join(code, "Downloads", "x.exe"), nil }}
	if _, ok := links.Trusts(linked); ok {
		t.Error("a link to the downloads is trusted")
	}

	// The same build is left out again after it changed, and one next to the folder is shown.
	w := NewWatcher(nil, &Known{list: map[string]string{}})
	w.Trust(f)
	events := w.LookAtConnections([]Connection{
		{Program: build, Name: "shop.exe", Signed: Unsigned},
		{Program: filepath.Join(projects, "shop.exe"), Name: "shop.exe", Signed: Unsigned},
	})
	if len(events) != 1 || len(w.LeftOut()) != 1 || w.LeftOut()[code] != 1 {
		t.Errorf("%d events, left out %v", len(events), w.LeftOut())
	}

	// It can be seen and taken out again.
	if err := f.Remove(code); err != nil || len(f.List()) != 0 {
		t.Error(err, f.List())
	}
	if err := f.Remove(code); err == nil {
		t.Error("taken out twice")
	}
	f.system = "linux"
	if _, err := f.Add(code); err == nil {
		t.Error("Linux has nothing to trust")
	}
}

// A program in a trusted folder can run a script from somewhere else, like Node.js. That is still shown.
func TestTrustedFolderShowsScripts(t *testing.T) {
	home, slash := "/users/sara/", "/"
	if runtime.GOOS == "windows" {
		home, slash = `C:\Users\Sara\`, `\`
	}
	code := home + "code"
	node := code + slash + "tools" + slash + "node.exe"
	f := &Folders{list: []string{code}, resolve: func(p string) (string, error) { return p, nil }, origin: func(string) Origin { return Origin{} }}
	if _, ok := f.Trusts(node); !ok {
		t.Fatal("Node.js isn't trusted, so this proves nothing")
	}
	w := NewWatcher(nil, &Known{list: map[string]string{}})
	w.Trust(f)
	for _, script := range []string{"/tmp/agent.js", home + "Downloads" + slash + "agent.js"} {
		s := Start{Name: script, Command: node + " " + script, Program: node, Script: script, From: "HKCU", Signed: Unsigned}
		if events := w.LookAtStarts([]Start{s}, nil); len(events) != 1 || len(events[0].Findings) != 1 || events[0].Findings[0].Do != doUnknownScript {
			t.Errorf("%s: got %+v", script, events)
		}
	}
	if len(w.LeftOut()) != 0 {
		t.Errorf("left out %v", w.LeftOut())
	}
}

// Windows would connect to the other computer to find out where a path really leads.
func TestRealPathOfAnotherComputer(t *testing.T) {
	if real, err := realPath(`\\203.0.113.24\share\shop.exe`); err != errNetwork {
		t.Errorf("got %q, %v", real, err)
	}
	f := &Folders{file: filepath.Join(t.TempDir(), "guard-folders.json"), system: "windows", resolve: func(string) (string, error) { return "", errNetwork }}
	if _, err := f.Add("shop"); err != errFolderAway {
		t.Errorf("a folder of another computer: %v", err)
	}
}
