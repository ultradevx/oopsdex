package web

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf16"

	files "github.com/ultradevx/oopsdex/handbook"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/requests"
)

func write(t testing.TB, folder, name, text string) string {
	t.Helper()
	file := filepath.Join(folder, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

func add(t testing.TB, file, text string) {
	t.Helper()
	f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := io.WriteString(f, text); err != nil {
		t.Fatal(err)
	}
}

func allChecks(t testing.TB) []handbook.Check {
	checks, err := handbook.LoadChecks(files.Files)
	if err != nil {
		t.Fatal(err)
	}
	return checks
}

func said1(t *testing.T, w *Web, id int) Log {
	t.Helper()
	for range 400 {
		d, err := w.Details(id)
		if err != nil {
			t.Fatal(err)
		}
		if d.Log.State != LogWaits {
			return d.Log
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("nobody read the log")
	return Log{}
}

func newest(w *Web) int { return w.View("").Rows[0].ID }

func TestLog(t *testing.T) {
	folder := t.TempDir()
	log := write(t, folder, "storage/logs/laravel.log", "an old line with old-secret\n")
	write(t, folder, "node_modules/x/logs/x.log", "not this\n")
	w, send := live(t, func(rw http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		switch r.URL.Path {
		case "/login":
			add(t, log, "[2026-10-01] local.ERROR: connect ECONNREFUSED 127.0.0.1:5432\nDB_PASSWORD=from-the-log\nsaw "+string(body)+"\nthe words sun-flower-77 and ghp_0123456789abcdefghijklmnopqrstuvwxyz\n\x1b[31mred\x1b[0m \u202Eturned\n")
			add(t, filepath.Join(folder, "node_modules/x/logs/x.log"), "not this either\n")
			rw.WriteHeader(500)
		case "/late":
			time.AfterFunc(200*time.Millisecond, func() { add(t, log, "written after the answer\n") })
		}
	})
	w.o.Checks = allChecks(t)
	send("GET", "/", "")
	if l := said1(t, w, newest(w)); l.State != LogOff || l.Says == "" {
		t.Errorf("without a folder: got %+v", l)
	}
	remembered := ""
	w.o.Remember = func(port int, app, place string) error {
		remembered = fmt.Sprint(port == w.View("").Port, " ", app == w.View("").Name, " ", filepath.Base(place))
		return nil
	}
	if err := w.LogFolder(folder); err != nil {
		t.Fatal(err)
	}
	if want := "true true " + filepath.Base(folder); remembered != want || w.View("").Folder != filepath.Base(folder) {
		t.Errorf("got %q, want %q, and the page %q", remembered, want, w.View("").Folder)
	}
	if l := said1(t, w, newest(w)); l.State != LogNone || !strings.Contains(l.Says, "from the next one on") {
		t.Errorf("the request before: got %+v", l)
	}

	send("POST", "/login", `{"password":"sun-flower-77"}`, "Content-Type", "application/json")
	id := newest(w)
	l := said1(t, w, id)
	if l.State != LogLines || len(l.Files) != 1 || l.Files[0].Name != "storage/logs/laravel.log" || l.Files[0].Known != "The database doesn't answer" || len(l.Notes) != 0 {
		t.Fatalf("got %+v", l)
	}
	want := "[2026-10-01] local.ERROR: connect ECONNREFUSED 127.0.0.1:5432\nDB_PASSWORD=[hidden]\nsaw {\"password\":[hidden]}\nthe words [hidden] and [hidden]\nred \uFFFDturned"
	if l.Files[0].Text != want {
		t.Errorf("got %q\nwant %q", l.Files[0].Text, want)
	}
	if text, err := w.Part(id, "log-0"); err != nil || text != want {
		t.Errorf("Copy gives %q, %v", text, err)
	}
	if text, err := w.LogError(id, 0); err != nil || text != want {
		t.Errorf("the page Errors gets %q, %v", text, err)
	}
	for _, part := range []string{"log-1", "log--1", "log-x"} {
		if text, err := w.Part(id, part); err == nil || text != "" {
			t.Errorf("%s: got %q", part, text)
		}
	}
	if !w.View("econnrefused").Rows[0].Found || w.View("from-the-log").Rows[0].Found || w.View("sun-flower").Rows[0].Found {
		t.Error("the search finds the lines, but no secret in them")
	}
	all, _ := json.Marshal([]any{w.View("")})
	one, _ := w.Details(id)
	details, _ := json.Marshal(one)
	if !strings.HasSuffix(one.Text, "look at what the log says, further down.") {
		t.Errorf("got %q", one.Text)
	}
	for _, secret := range []string{"sun-flower-77", "from-the-log", "ghp_0123", "old-secret", folder} {
		if strings.Contains(string(all)+string(details), secret) {
			t.Errorf("the page gets %s", secret)
		}
	}

	send("GET", "/late", "")
	if l := said1(t, w, newest(w)); l.State != LogLines || l.Files[0].Text != "written after the answer" {
		t.Errorf("got %+v", l)
	}
	send("GET", "/quiet", "")
	if l := said1(t, w, newest(w)); l.State != LogNone || l.Says != "Your app wrote nothing into its log during this request." {
		t.Errorf("got %+v", l)
	}

	if err := w.ForgetFolder(); err != nil || !strings.HasSuffix(remembered, " .") || w.View("").Folder != "" {
		t.Errorf("got %v, %q", err, remembered)
	}
	if l := said1(t, w, id); l.State != LogOff || len(l.Files) != 0 {
		t.Errorf("after Forget: got %+v", l)
	}
	s := w.session
	w.Stop()
	if s.said != nil && len(s.said) != 0 || s.folder != nil || s.knowing != nil {
		t.Error("after Stop it still has lines")
	}
	if err := w.LogFolder(folder); err == nil {
		t.Error("nobody listens, so there is no app for this folder")
	}
}

// The folder comes back for the same app, and not for another one at the same port.
func TestLogFolderIsRemembered(t *testing.T) {
	folder := t.TempDir()
	write(t, folder, "app.log", "")
	name := "shop"
	w, _ := live(t, func(http.ResponseWriter, *http.Request) {})
	w.o.Remembered = func(_ int, app string) string {
		if app == name {
			return folder
		}
		return ""
	}
	at := w.View("").Port
	w.Stop()
	w.o.Listeners = func() ([]guard.Listener, []string) { return []guard.Listener{waits("shop", at, 0)}, nil }
	for _, ok := range []bool{true, false} {
		if err := w.Listen(at); err != nil {
			t.Fatal(err)
		}
		if got := w.View("").Folder != ""; w.View("").Name == "shop" && got != ok {
			t.Errorf("%s: got %q", name, w.View("").Folder)
		}
		w.Stop()
		name = "blog"
	}
	name = "shop"
	os.RemoveAll(folder)
	if err := w.Listen(at); err != nil || w.View("").Folder != "" {
		t.Errorf("the folder is gone: got %v, %q", err, w.View("").Folder)
	}
}

// One request and its lines, without the recorder.
func during1(t *testing.T, place string, writes func()) ([]added, *folder) {
	t.Helper()
	f, err := openFolder(place, allChecks(t))
	if err != nil {
		t.Fatal(err)
	}
	before, err := f.sizes()
	if err != nil {
		t.Fatal(err)
	}
	writes()
	now, err := f.sizes()
	if err != nil {
		t.Fatal(err)
	}
	got, err := f.since(before, now, func(text string) string { return text })
	if err != nil {
		t.Fatal(err)
	}
	return got, f
}

func TestLogChanges(t *testing.T) {
	long := strings.Repeat("x", 20<<10)
	lines := strings.Repeat("line\n", 1000)
	wide := strings.Repeat(strings.Repeat("y", 999)+"\n", 200)
	utf := func(text string) string {
		var out []byte
		for _, u := range utf16.Encode([]rune(text)) {
			out = append(out, byte(u), byte(u>>8))
		}
		return string(out)
	}
	for name, tt := range map[string]struct {
		before string
		writes func(file string)
		want   string
		more   bool
	}{
		"added":     {"old\n", func(f string) { add(t, f, "new\r\nand more\n") }, "new\nand more", false},
		"emptied":   {"old and longer\n", func(f string) { write(t, filepath.Dir(f), "app.log", "new\n") }, "new", false},
		"replaced":  {"old\n", func(f string) { os.Rename(f, f+".1"); add(t, f+".1", "last\n"); add(t, f, "first\n") }, "last\nfirst", false},
		"renamed":   {"old\n", func(f string) { add(t, f, "last\n"); os.Rename(f, f+".1") }, "last", false},
		"half":      {"old\npassword=half-", func(f string) { add(t, f, "of-it\n") }, "password=[hidden]", false},
		"a key":     {"-----BEGIN RSA PRIVATE KEY-----\nAAAA\n", func(f string) { add(t, f, "TUlJRXBB\n-----END RSA PRIVATE KEY-----\nafter\n") }, "", false},
		"seen":      {"password=sun-flower-77\n", func(f string) { add(t, f, "got sun-flower-77\n") }, "got [hidden]", false},
		"long":      {"", func(f string) { add(t, f, "a\n"+long+"\nb\n") }, "a\n" + longLine + "\nb", false},
		"long half": {long, func(f string) { add(t, f, "end of it\nb\n") }, longLine + "\nb", false},
		"too long":  {"", func(f string) { add(t, f, strings.Repeat(long, 10)) }, longLine, true},
		"many":      {"", func(f string) { add(t, f, lines) }, strings.TrimSuffix(strings.Repeat("line\n", mostLines), "\n"), true},
		"large":     {"", func(f string) { add(t, f, wide) }, strings.TrimSuffix(strings.Repeat(strings.Repeat("y", 999)+"\n", mostAdded/1000), "\n"), true},
		"utf-16":    {"\xff\xfe" + utf("old سڵاو\r\n"), func(f string) { add(t, f, utf("new سڵاو\r\npassword=geheim-77\r\n")) }, "new سڵاو\npassword=[hidden]", false},
		"blank":     {"old\n", func(f string) { add(t, f, "\n \n") }, "", false},
		"gzip":      {"", func(f string) { add(t, f, "\x1f\x8b\x08\x00bomb\n") }, "\uFFFD\bbomb", false},
	} {
		t.Run(name, func(t *testing.T) {
			folder := t.TempDir()
			file := write(t, folder, "app.log", tt.before)
			got, _ := during1(t, folder, func() { tt.writes(file) })
			text, more := "", false
			if len(got) > 0 {
				text, more = got[0].text, got[0].more
			}
			switch name {
			case "a key":
				if strings.Contains(text, "TUlJ") || !strings.Contains(text, "after") {
					t.Errorf("got %q", text)
				}
				return
			case "gzip": // whatever it is, nobody unpacks it
				if !strings.Contains(text, "bomb") {
					t.Errorf("got %q", text)
				}
				return
			}
			if text != tt.want || more != tt.more || len(got) > 1 {
				t.Errorf("got %d: %.300q, %v, want %.300q, %v", len(got), text, more, tt.want, tt.more)
			}
		})
	}
}

// A new log counts from its start, also in a folder that wasn't there. One that nobody knew before doesn't.
func TestNewLogs(t *testing.T) {
	folder := t.TempDir()
	write(t, folder, "logs/2026-10-01.log", "old\n")
	got, f := during1(t, folder, func() {
		write(t, folder, "logs/2026-10-02.log", "new day\n")
		write(t, folder, "storage/logs/laravel.log", "first\n")
		write(t, folder, "far/away/logs/x.log", "nobody knows when\n")
		write(t, folder, "logs/notes.txt", "no log\n")
	})
	text := ""
	for _, a := range got {
		text += a.name + ":" + a.text + ";"
	}
	if len(got) != 2 || !strings.Contains(text, "logs/2026-10-02.log:new day;") || !strings.Contains(text, "storage/logs/laravel.log:first;") {
		t.Errorf("got %s", text)
	}
	f.look()
	before, _ := f.sizes()
	add(t, filepath.Join(folder, "far/away/logs/x.log"), "now it does\n")
	now, _ := f.sizes()
	if got, _ := f.since(before, now, strings.ToUpper); len(got) != 1 || got[0].text != "NOW IT DOES" {
		t.Errorf("got %+v", got)
	}
	got, _ = during1(t, folder, func() {
		for i := range 20 {
			write(t, folder, fmt.Sprintf("logs/many-%d.log", i), "x\n")
		}
	})
	if len(got) != mostFiles {
		t.Errorf("got %d logs", len(got))
	}
}

// The project can be from a stranger. Nothing in it may lead out of it, and nothing may make Oopsdex wait.
func TestLogStaysInTheFolder(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("links need an administrator there")
	}
	outside := t.TempDir()
	secret := write(t, outside, "logs/secret.log", "outside\n")
	write(t, outside, "secret.log", "outside\n")
	link := func(from, to string) {
		t.Helper()
		os.MkdirAll(filepath.Dir(to), 0o700)
		if err := os.Symlink(from, to); err != nil {
			t.Fatal(err)
		}
	}
	for name, begin := range map[string]func(folder string) (writes func()){
		"a link": func(folder string) func() {
			link(secret, filepath.Join(folder, "app.log"))
			return func() { add(t, secret, "outside\n") }
		},
		"a linked folder": func(folder string) func() {
			link(filepath.Dir(secret), filepath.Join(folder, "logs"))
			return func() { add(t, secret, "outside\n") }
		},
		"a folder in a linked one": func(folder string) func() {
			link(outside, filepath.Join(folder, "storage"))
			return func() { add(t, secret, "outside\n") }
		},
		"a link during the request": func(folder string) func() {
			file := write(t, folder, "app.log", "x\n")
			return func() { os.Remove(file); link(secret, file) }
		},
		"a linked folder during the request": func(folder string) func() {
			write(t, folder, "logs/secret.log", "x\n")
			return func() {
				os.RemoveAll(filepath.Join(folder, "logs"))
				link(filepath.Dir(secret), filepath.Join(folder, "logs"))
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			folder := t.TempDir()
			writes := begin(folder)
			if got, _ := during1(t, folder, writes); len(got) != 0 {
				t.Errorf("got %+v", got)
			}
		})
	}
	t.Run("a link right before it opens the log", func(t *testing.T) {
		folder := t.TempDir()
		file := write(t, folder, "app.log", "x\n")
		f, _ := openFolder(folder, nil)
		before, _ := f.sizes()
		add(t, file, "y\n")
		now, _ := f.sizes()
		for what, change := range map[string]func(){"link": func() { link(secret, file) }, "pipe": func() { pipe(t, file) }} {
			os.Remove(file)
			change()
			done := make(chan []added, 1)
			go func() { got, _ := f.since(before, now, strings.ToUpper); done <- got }()
			select {
			case got := <-done:
				if len(got) != 0 {
					t.Errorf("%s: got %+v", what, got)
				}
			case <-time.After(5 * time.Second):
				t.Fatalf("%s: it waits forever", what)
			}
		}
	})
}

func TestLogFolderIsOneProject(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, place := range []string{home, filepath.Dir(home), filepath.VolumeName(home) + string(filepath.Separator)} {
		if _, err := openFolder(place, nil); err == nil || !strings.Contains(err.Error(), "more than one project") {
			t.Errorf("%s: got %v", place, err)
		}
	}
	if _, err := openFolder(filepath.Join(home, "gone"), nil); err == nil {
		t.Error("it opens a folder that isn't there")
	}
	os.Mkdir(filepath.Join(home, "shop"), 0o700)
	if _, err := openFolder(filepath.Join(home, "shop"), nil); err != nil {
		t.Error(err)
	}
}

func TestNoLog(t *testing.T) {
	w, send := live(t, func(http.ResponseWriter, *http.Request) {})
	folder := t.TempDir()
	if err := w.LogFolder(folder); err != nil {
		t.Fatal(err)
	}
	send("GET", "/", "")
	if l := said1(t, w, newest(w)); l.State != LogNoFile || !strings.Contains(l.Says, "only writes into its terminal") || !strings.Contains(l.Says, "| tee app.log") {
		t.Errorf("got %+v", l)
	}
	if !strings.Contains(noFile("shop", "windows"), "Tee-Object") {
		t.Error("Windows has no tee")
	}
}

// Two requests at once: nobody knows whose lines these are, and the secret of one is hidden in the lines of both.
func TestLogOfTwo(t *testing.T) {
	folder := t.TempDir()
	log := write(t, folder, "app.log", "")
	var both sync.WaitGroup
	both.Add(2)
	w, _ := live(t, func(rw http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		both.Done()
		both.Wait()
		add(t, log, r.URL.Path+" and sun-flower-77\n")
		if r.URL.Path == "/slow" {
			time.Sleep(1500 * time.Millisecond) // the other one has its lines already
		}
	})
	if err := w.LogFolder(folder); err != nil {
		t.Fatal(err)
	}
	address, _ := w.Address()
	var done sync.WaitGroup
	for path, body := range map[string]string{"/slow": `{"password":"sun-flower-77"}`, "/other": `{"a":1}`} {
		done.Go(func() {
			if resp, err := http.Post(address+path, "application/json", strings.NewReader(body)); err == nil {
				resp.Body.Close()
			}
		})
	}
	done.Wait()
	for range 400 {
		ready := 0
		for _, row := range w.View("").Rows {
			if d, _ := w.Details(row.ID); d.Log.State == LogLines && !strings.Contains(d.Log.Files[0].Text, "sun-flower") {
				ready++
			}
		}
		if ready == 2 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	for _, row := range w.View("").Rows {
		l := said1(t, w, row.ID)
		if l.State != LogLines || len(l.Notes) != 1 || !strings.Contains(l.Notes[0], "also belong to another request") || !strings.Contains(l.Files[0].Text, "[hidden]") || strings.Contains(l.Files[0].Text, "sun-flower") {
			t.Errorf("%s: got %+v", row.URL, l)
		}
	}
}

func TestLogForgetsOldRequests(t *testing.T) {
	folder := t.TempDir()
	write(t, folder, "app.log", "")
	f, err := openFolder(folder, nil)
	if err != nil {
		t.Fatal(err)
	}
	s := newSession(nil)
	s.use(f, "shop")
	s.waiting = mostWaiting // so that it doesn't wait for each of them
	for id := 1; id <= requests.Keep+50; id++ {
		s.begin()(id, strings.ToUpper)
	}
	if len(s.said) != requests.Keep || s.said[50] != nil || s.said[51] == nil || len(s.knowing) != 50 || len(s.open) != 0 {
		t.Errorf("got %d, %d, %d", len(s.said), len(s.knowing), len(s.open))
	}
	if l := s.log(requests.Exchange{ID: 51, Done: true}, "linux"); !strings.Contains(l.Says, "too many requests") {
		t.Errorf("got %+v", l)
	}
	s.stop()
	s.begin()(900, strings.ToUpper)
	if len(s.said) != 0 {
		t.Error("it goes on after Stop")
	}
}
