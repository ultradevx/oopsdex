package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/clean"
	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/requests"
)

func waits(name string, port int, pid int) guard.Listener {
	l := guard.Listener{Name: name, PID: pid, At: netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), uint16(port))}
	if name != "" {
		l.Program = "/usr/bin/" + name
	}
	return l
}

func TestApps(t *testing.T) {
	list := []guard.Listener{
		waits("postgres", 5432, 1), waits("node", 41234, 2), waits("rapportd", 49152, 3), waits("php8.3", 8000, 4), waits("php8.3", 8000, 4),
		waits("ControlCenter", 5000, 5), waits("oopsdex", 18000, 6), waits("shop-server", 8080, 7), waits("spotify", 57621, 8), waits("node", 6379, 9), waits("", 3000, 0),
	}
	list = append(list, guard.Listener{Name: "node", UDP: true, At: netip.MustParseAddrPort("127.0.0.1:3001")})
	w := New(Options{
		Listeners: func() ([]guard.Listener, []string) { return list, []string{guard.PathOf + "x"} },
		Folders: func(pids []int) map[int]string {
			if !slices.Equal(pids, []int{4, 2, 7}) {
				t.Errorf("asks for %v", pids)
			}
			return map[int]string{4: "/home/sara/shop", 7: "/"}
		},
		Start: func(int) (*requests.Recorder, error) { t.Fatal("it opens something without a click"); return nil, nil },
		Clean: clean.New(nil),
	})
	v := w.View("")
	want := []App{{"shop", "php8.3, in /home/sara/shop", 8000}, {"node", "/usr/bin/node", 41234}, {"A program of another user", "It waits at this port", 3000}, {"shop-server", "/usr/bin/shop-server", 8080}}
	if v.State != StateChoose || !slices.Equal(v.Apps, want) || v.Hidden != "" {
		t.Errorf("got %+v", v)
	}
	list = nil
	for port := 3000; port < 3011; port++ {
		list = append(list, waits("node", port, 0))
	}
	if v := w.View(""); len(v.Apps) != mostApps {
		t.Errorf("got %d apps", len(v.Apps))
	}
	list = nil
	w.o.Listeners = func() ([]guard.Listener, []string) { return nil, []string{"the programs of other users"} }
	if v := w.View(""); len(v.Apps) != 0 || !strings.Contains(v.Hidden, "yours can be missing") {
		t.Errorf("got %+v", v)
	}
}

func TestReadFolders(t *testing.T) {
	got := readFolders("p12\nfcwd\nn/Users/sara/My Shop\np13\nfcwd\nn(denied)\n")
	if len(got) != 1 || got[12] != "/Users/sara/My Shop" {
		t.Errorf("got %v", got)
	}
}

// live runs an app, and listens to it like the program does.
func live(t *testing.T, app http.HandlerFunc) (*Web, func(method, path, body string, header ...string)) {
	t.Helper()
	server := httptest.NewServer(app)
	t.Cleanup(server.Close)
	w := New(Options{
		Listeners: func() ([]guard.Listener, []string) { return nil, nil }, Clean: clean.New(nil), System: "linux",
		Start: func(port int) (*requests.Recorder, error) {
			return requests.StartWith(port, requests.Options{Values: true})
		},
		Knows: func(text string) string {
			if strings.Contains(text, "ECONNREFUSED") {
				return "The database doesn't answer"
			}
			return ""
		},
	})
	t.Cleanup(w.Stop)
	if err := w.Listen(server.Listener.Addr().(*net.TCPAddr).Port); err != nil {
		t.Fatal(err)
	}
	return w, sender(t, w)
}

func sender(t *testing.T, w *Web) func(method, path, body string, header ...string) {
	return func(method, path, body string, header ...string) {
		t.Helper()
		address, err := w.Address()
		if err != nil {
			t.Fatal(err)
		}
		before := len(w.View("").Rows)
		req, _ := http.NewRequest(method, address+path, strings.NewReader(body))
		for i := 0; i < len(header); i += 2 {
			req.Header.Set(header[i], header[i+1])
		}
		if resp, err := http.DefaultTransport.RoundTrip(req); err == nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
		for range 400 {
			if rows := w.View("").Rows; (len(rows) > before || before == requests.Keep) && rows[0].Done {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatal("the request never appeared")
	}
}

func TestLive(t *testing.T) {
	w, send := live(t, func(rw http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/slow":
			time.Sleep(Slow + 20*time.Millisecond)
		case "/old":
			http.Redirect(rw, r, "/new", http.StatusFound)
		case "/error":
			rw.Header().Set("Content-Type", "application/json")
			rw.WriteHeader(500)
			io.WriteString(rw, `{"error":"connect ECONNREFUSED 127.0.0.1:5432","token":"token-of-the-answer"}`)
		case "/break":
			panic(http.ErrAbortHandler)
		}
	})
	send("GET", "/", "")
	send("GET", "/old", "")
	send("GET", "/slow", "")
	send("POST", "/error", `{"email":"sara@example.com","password":"geheim-geheim"}`, "Content-Type", "application/json")
	send("GET", "/break", "")

	v := w.View("sara@EXAMPLE.com")
	if v.State != StateLive || v.Most != requests.Keep || !strings.HasPrefix(v.Address, "http://localhost:") || v.Name != fmt.Sprintf("port %d", v.Port) || len(v.Rows) != 5 {
		t.Fatalf("got %+v", v)
	}
	var got []string
	for _, r := range v.Rows {
		got = append(got, fmt.Sprintf("%s %s %d %s failed=%v slow=%v found=%v", r.Method, r.URL, r.Status, r.Means, r.Failed, r.Slow, r.Found))
	}
	want := []string{
		"GET /break 0 No complete answer failed=true slow=false found=false",
		"POST /error 500 The app has an error failed=true slow=false found=true",
		"GET /slow 200 OK failed=false slow=true found=false",
		"GET /old 302 Goes to /new failed=false slow=false found=false",
		"GET / 200 OK failed=false slow=false found=false",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %s", strings.Join(got, "\n"))
	}
	if !strings.HasPrefix(v.Rows[2].Took, "1.") || !strings.HasSuffix(v.Rows[2].Took, " s") {
		t.Errorf("got %s", v.Rows[2].Took)
	}

	d, err := w.Details(v.Rows[1].ID)
	if err != nil || d.Known != "The database doesn't answer" || d.Title == "" || d.Sent.Kind != "JSON" || d.Came.Kind != "JSON" || !strings.Contains(d.Sent.Body, "\n  \"email\": \"sara@example.com\"") || d.Sent.Size != "55 bytes" || !strings.Contains(d.Gaps, "Write your own values") {
		t.Errorf("got %+v, %v", d, err)
	}
	if text, err := w.Error(d.ID); err != nil || !strings.Contains(text, "ECONNREFUSED") || strings.Contains(text, "token-of") {
		t.Errorf("got %q, %v", text, err)
	}
	if _, err := w.Error(v.Rows[4].ID); err == nil {
		t.Error("there is nothing to explain")
	}
	if d, _ := w.Details(v.Rows[0].ID); d.Title != "The app ended the connection without a complete answer." || d.Came.Note != "Nothing came back." {
		t.Errorf("got %+v", d)
	}
	if d, _ := w.Details(v.Rows[4].ID); d.Title != "" || d.Known != "" || d.Sent.Note != "Nothing was sent here, only the address and the headers." || d.Came.Note != "Nothing came back here, only the headers." {
		t.Errorf("got %+v", d)
	}
}

// A hidden value only comes after a question for exactly this one.
func TestValue(t *testing.T) {
	w, send := live(t, func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Content-Type", "application/json")
		io.WriteString(rw, `{"token":"token-of-the-answer"}`)
	})
	send("POST", "/login", `{"email":"a@example.com","password":"geheim-geheim"}`, "Content-Type", "application/json", "Cookie", "id=cookie-of-sara")
	secrets := []string{"geheim-geheim", "cookie-of-sara", "token-of-the-answer"}
	id := w.View("").Rows[0].ID
	d, _ := w.Details(id)

	all, _ := json.Marshal(d)
	view, _ := json.Marshal(w.View("geheim-geheim"))
	curl, _ := w.Curl(id)
	outs := []string{string(all), string(view), curl}
	for _, part := range []string{"sent", "came", "sent-headers", "came-headers"} {
		text, err := w.Part(id, part)
		if err != nil || !strings.Contains(text, hiddenSign) && part != "came-headers" {
			t.Errorf("%s: got %q, %v", part, text, err)
		}
		outs = append(outs, text)
	}
	for _, out := range outs {
		for _, s := range secrets {
			if strings.Contains(out, s) {
				t.Errorf("%s is in %s", s, out)
			}
		}
	}
	if w.View("geheim-geheim").Rows[0].Found {
		t.Error("the search finds a hidden value")
	}
	if text, _ := w.Part(id, "sent"); text != d.Sent.Body {
		t.Errorf("Copy isn't what the page shows: %q", text)
	}

	var got []string
	for _, s := range slices.Concat(d.Sent.Secrets, d.Came.Secrets) {
		value, err := w.Value(id, s.N)
		if err != nil {
			t.Error(err)
		}
		got = append(got, s.Name+"="+value)
	}
	if want := []string{"password=geheim-geheim", "id=cookie-of-sara", "token=token-of-the-answer"}; !slices.Equal(got, want) {
		t.Errorf("got %q", got)
	}
	for _, n := range []int{-1, 99} {
		if value, err := w.Value(id, n); err == nil || value != "" {
			t.Errorf("got %q", value)
		}
	}
	w.Stop()
	if value, err := w.Value(id, 0); err == nil || value != "" {
		t.Errorf("after Stop: got %q", value)
	}
	if _, err := w.Details(id); err == nil {
		t.Error("after Stop it still has the request")
	}
	if v := w.View(""); v.State != StateChoose || len(v.Rows) != 0 {
		t.Errorf("got %+v", v)
	}
}

const hiddenSign = "[hidden]"

func TestStop(t *testing.T) {
	w, _ := live(t, func(http.ResponseWriter, *http.Request) {})
	address, _ := w.Address()
	w.Stop()
	w.Stop()
	if _, err := net.DialTimeout("tcp", strings.TrimPrefix(address, "http://"), time.Second); err == nil {
		t.Error("the second address still answers")
	}
	if _, err := w.Address(); err == nil {
		t.Error("there is no address")
	}
}

func TestListen(t *testing.T) {
	w := New(Options{Listeners: func() ([]guard.Listener, []string) { return nil, nil }, Clean: clean.New(nil), Start: func(int) (*requests.Recorder, error) { return nil, errors.New("no place") }})
	for _, port := range []int{-1, 0, 65536} {
		var p *watch.Problem
		if err := w.Listen(port); !errors.As(err, &p) || !strings.Contains(p.Says, "1 to 65535") {
			t.Errorf("%d: got %v", port, err)
		}
	}
	var p *watch.Problem
	if err := w.Listen(8000); !errors.As(err, &p) || p.Detail != "no place" {
		t.Errorf("got %v", err)
	}
}

func TestAppIsNotRunning(t *testing.T) {
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	w := New(Options{Listeners: func() ([]guard.Listener, []string) { return []guard.Listener{waits("node", 3000, 0)}, nil }, Clean: clean.New(nil), Start: requests.Start})
	t.Cleanup(w.Stop)
	if err := w.Listen(port); err != nil {
		t.Fatal(err)
	}
	sender(t, w)("GET", "/", "")
	row := w.View("").Rows[0]
	d, err := w.Details(row.ID)
	if err != nil || !row.Failed || row.Means != "No answer" || d.Title != fmt.Sprintf("Nothing answers at port %d.", port) || !strings.Contains(d.Text, "Start it again") {
		t.Errorf("got %+v, %v", d, err)
	}
	// Another app takes the place of the first one, and a second click on the same one changes nothing.
	if err := w.Listen(3000); err != nil || w.View("").Name != "node" || len(w.View("").Rows) != 0 {
		t.Errorf("got %v, %+v", err, w.View(""))
	}
	before, _ := w.Address()
	w.Listen(3000)
	if after, _ := w.Address(); after != before {
		t.Errorf("got %s and %s", before, after)
	}
}

func TestMost(t *testing.T) {
	w, send := live(t, func(http.ResponseWriter, *http.Request) {})
	send("GET", "/first", "")
	first := w.View("").Rows[0].ID
	for range requests.Keep {
		send("GET", "/", "")
	}
	v := w.View("")
	if len(v.Rows) != requests.Keep || v.Rows[len(v.Rows)-1].URL == "/first" {
		t.Errorf("got %d rows", len(v.Rows))
	}
	if _, err := w.Details(first); err == nil || !strings.Contains(err.Error(), "newest 200") {
		t.Errorf("got %v", err)
	}
}

func TestPlain(t *testing.T) {
	for in, want := range map[string]string{
		"\uFEFFa\r\nb\tc":        "a\nb\tc",
		"a\x1b[31m\u202Eb\x9b":   "a\uFFFD[31m\uFFFDb\uFFFD",
		"می\u200cخواهم 👩\u200d💻": "می\u200cخواهم 👩\u200d💻",
	} {
		if got := plain(in); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	if got := line("a\nb"); got != "a\uFFFDb" {
		t.Errorf("got %q", got)
	}
}

// Every number has words, and a number that nobody knows too.
func TestMeans(t *testing.T) {
	for _, status := range []int{200, 226, 302, 404, 418, 500, 599} {
		if means(requests.Exchange{Status: status, Done: true}) == "" {
			t.Errorf("%d has no words", status)
		}
	}
	title, text := about(requests.Exchange{Status: 405, Method: "PUT", Done: true, Response: requests.Message{Headers: []string{"Allow: GET, POST"}}}, 8000)
	if !strings.Contains(title, "PUT") || text != "It takes: GET, POST." {
		t.Errorf("got %q, %q", title, text)
	}
}
