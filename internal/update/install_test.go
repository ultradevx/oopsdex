package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// program builds a small program that says its version like Oopsdex does.
func program(t *testing.T, folder, version string) []byte {
	t.Helper()
	source := filepath.Join(t.TempDir(), "main.go")
	code := fmt.Sprintf("package main\n\nimport \"os\"\n\nfunc main() { os.Stdout.WriteString(\"oopsdex %s\\n\") }\n", version)
	if err := os.WriteFile(source, []byte(code), 0o600); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(folder, "oopsdex-"+version+".exe")
	if out, err := exec.Command("go", "build", "-o", file, source).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestInstall(t *testing.T) {
	built := t.TempDir()
	old, good, other := program(t, built, "v0.5.0"), program(t, built, "v0.6.0"), program(t, built, "v0.7.0")
	sum := func(data []byte) string {
		hash := sha256.Sum256(data)
		return hex.EncodeToString(hash[:])
	}
	name := "oopsdex_" + runtime.GOOS + "_" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	for _, tt := range []struct {
		name string
		sums string
		send func(w http.ResponseWriter, r *http.Request)
		want string // the error, or empty if the update works
	}{
		{"a good download", sum(good), func(w http.ResponseWriter, r *http.Request) { w.Write(good) }, ""},
		{"at another address, like at GitHub", sum(good), func(w http.ResponseWriter, r *http.Request) {
			if r.URL.RawQuery == "" {
				http.Redirect(w, r, r.URL.Path+"?file", http.StatusFound)
				return
			}
			w.Write(good)
		}, ""},
		{"a wrong checksum", sum(other), func(w http.ResponseWriter, r *http.Request) { w.Write(good) }, "doesn't match checksums.txt"},
		{"it stops halfway", sum(good), func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", fmt.Sprint(len(good)))
			w.Write(good[:len(good)/2])
		}, "can't download " + name},
		{"no such file", sum(good), func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) }, "404"},
		{"another website", sum(good), func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "https://example.com/oopsdex", http.StatusFound)
		}, "isn't GitHub"},
		{"not a program", sum([]byte("hello")), func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("hello")) }, "doesn't start"},
		{"another version", sum(other), func(w http.ResponseWriter, r *http.Request) { w.Write(other) }, "doesn't start"},
		{"no checksum", "", func(w http.ResponseWriter, r *http.Request) { w.Write(good) }, "no checksum for " + name},
	} {
		t.Run(tt.name, func(t *testing.T) {
			github := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/releases/download/v0.6.0/checksums.txt":
					fmt.Fprintf(w, "%s  oopsdex.vsix\n", sum(old))
					if tt.sums != "" {
						fmt.Fprintf(w, "%s  %s\n", tt.sums, name)
					}
				case "/releases/download/v0.6.0/" + name:
					tt.send(w, r)
				default:
					t.Errorf("it asked for %s", r.URL)
				}
			}))
			defer github.Close()
			folder := t.TempDir()
			place := filepath.Join(folder, "oopsdex.exe")
			if err := os.WriteFile(place, old, 0o755); err != nil {
				t.Fatal(err)
			}
			p := Program{Version: "v0.5.0", Release: true, Path: place, System: runtime.GOOS, Processor: runtime.GOARCH}
			var said []string
			err := p.Install(context.Background(), github.URL+"/releases/latest", "v0.6.0", func(s string) { said = append(said, s) })
			want := "oopsdex v0.6.0\n"
			if tt.want != "" {
				want = "oopsdex v0.5.0\n"
				if err == nil || !strings.Contains(err.Error(), tt.want) || !strings.Contains(err.Error(), "The old program is still there") {
					t.Errorf("got error %v, want one with %q", err, tt.want)
				}
			} else if err != nil {
				t.Error(err)
			}
			if out, err := exec.Command(place, "version").Output(); err != nil || string(out) != want {
				t.Errorf("the program says %q (%v), want %q", out, err, want)
			}
			if info, err := os.Stat(place); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o755 {
				t.Errorf("its rights are %v (%v)", info.Mode(), err)
			}
			p.RemoveOld()
			if files, _ := os.ReadDir(folder); len(files) != 1 {
				t.Errorf("there should be only the program: %v", files)
			}
		})
	}
}

// On Windows, a program that runs can't be overwritten. So this updates one while it runs.
func TestInstallWhileItRuns(t *testing.T) {
	folder := t.TempDir()
	source := filepath.Join(t.TempDir(), "main.go")
	if err := os.WriteFile(source, []byte("package main\n\nimport \"os\"\n\nfunc main() { os.Stdin.Read(make([]byte, 1)) }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	place, file := filepath.Join(folder, "oopsdex.exe"), filepath.Join(folder, "new.exe")
	if out, err := exec.Command("go", "build", "-o", place, source).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	running := exec.Command(place)
	keys, err := running.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := running.Start(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("new"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := replace(file, place); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(place); err != nil || string(data) != "new" {
		t.Errorf("the program is %q (%v)", data, err)
	}
	keys.Close()
	if err := running.Wait(); err != nil {
		t.Errorf("the old program stopped with %v", err)
	}
	Program{Release: true, Path: place, System: runtime.GOOS}.RemoveOld()
	if files, _ := os.ReadDir(folder); len(files) != 1 {
		t.Errorf("there should be only the new program: %v", files)
	}
}

func TestInstallWithoutRights(t *testing.T) {
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("everybody may write here")
	}
	folder := t.TempDir()
	place := filepath.Join(folder, "oopsdex")
	if err := os.WriteFile(place, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(folder, 0o555); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(folder, 0o755)
	p := Program{Version: "v0.5.0", Release: true, Path: place, System: runtime.GOOS, Processor: runtime.GOARCH}
	// Nothing may be downloaded, so there is no server.
	err := p.Install(context.Background(), "http://127.0.0.1:1/releases/latest", "v0.6.0", func(s string) { t.Errorf("it said %q", s) })
	if !errors.Is(err, ErrRights) {
		t.Errorf("got %v, want ErrRights", err)
	}
	if data, _ := os.ReadFile(place); string(data) != "old" {
		t.Errorf("the program is %q", data)
	}
}

func TestInstallStopped(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	github := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		stop() // Ctrl+C
		<-r.Context().Done()
	}))
	defer github.Close()
	folder := t.TempDir()
	place := filepath.Join(folder, "oopsdex")
	if err := os.WriteFile(place, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	p := Program{Release: true, Path: place, System: "linux", Processor: "amd64"}
	if err := p.Install(ctx, github.URL+"/latest", "v0.6.0", func(string) {}); err == nil || !strings.Contains(err.Error(), "you stopped it") {
		t.Errorf("got %v", err)
	}
	if files, _ := os.ReadDir(folder); len(files) != 1 {
		t.Errorf("there should be only the old program: %v", files)
	}
}

func TestManaged(t *testing.T) {
	for _, tt := range []struct {
		p    Program
		want bool
	}{
		{Program{Release: true, System: "linux", Path: "/usr/local/bin/oopsdex"}, false},
		{Program{Release: true, System: "windows", Path: `C:\Tools\oopsdex.exe`}, false},
		{Program{System: "linux", Path: "/home/ana/go/bin/oopsdex"}, true},
		{Program{Release: true, System: "linux", Path: "/usr/bin/oopsdex", Package: "deb"}, true},
		{Program{Release: true, System: "darwin", Path: "/opt/homebrew/Cellar/oopsdex/0.24.0/bin/oopsdex"}, true},
	} {
		if got := tt.p.Managed(); got != tt.want {
			t.Errorf("%+v: got %v, want %v", tt.p, got, tt.want)
		}
	}
}
