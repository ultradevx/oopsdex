// Package web is the page Requests: what the browser sends to a web app of a developer, and what the app answers. It uses
// the recorder of the dashboard in the terminal. Nothing opens before a click, all of it stays in the memory, and it ends with
// a click on Stop or with the app.
package web

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/ultradevx/oopsdex/app/internal/clean"
	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/internal/guard"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/requests"
)

// Slow is from when on an answer is slow. The page says it too.
const Slow = time.Second

// Options is what a Web needs.
type Options struct {
	Listeners func() ([]guard.Listener, []string)
	Folders   func(pids []int) map[int]string // where these programs run, if the system says it. Folders of this package
	Start     func(port int, o requests.Options) (*requests.Recorder, error)
	Knows     func(text string) string // the title of an error that the handbook knows, or ""
	Clean     *clean.Cleaner
	Checks    []handbook.Check // they find secrets in a log
	System    string           // like runtime.GOOS
	Data      string           // the data folder of Oopsdex. The way for AI tools is in there while somebody wants it

	// The folder that somebody chose for the log of an app, for the next time. "" forgets it.
	Remembered func(port int, app string) string
	Remember   func(port int, app, folder string) error
}

// Web shows the requests to one app. Its methods can be called at the same time.
type Web struct {
	o Options

	mu       sync.Mutex
	recorder *requests.Recorder // nil before somebody chose an app
	name     string             // of the app
	known    map[int]string     // a request → what the handbook says about its answer
	session  *session           // what the log of the app says. nil like recorder
	shared   shared             // with the AI tools
}

// New makes a Web. It opens nothing.
func New(o Options) *Web { return &Web{o: o} }

// View is what the page shows, as JSON. Everything in it is plain text.
type View struct {
	State  string `json:"state"`  // StateChoose or StateLive
	Apps   []App  `json:"apps"`   // that run now. Only with StateChoose
	Hidden string `json:"hidden"` // what nobody could see, or ""

	Name    string `json:"name"`
	Port    int    `json:"port"`
	Address string `json:"address"` // where somebody opens the app
	Rows    []Row  `json:"rows"`    // the newest first
	LeftOut int    `json:"leftOut"` // scripts, styles and images
	Most    int    `json:"most"`    // how many requests stay
	Folder  string `json:"folder"`  // the name of the one with the log, or ""
	AI      AI     `json:"ai"`
}

// The states of the page.
const (
	StateChoose = "choose"
	StateLive   = "live"
)

// Row is a request in the list.
type Row struct {
	ID     int    `json:"id"`
	Method string `json:"method"`
	URL    string `json:"url"`
	Status int    `json:"status"` // 0 without an answer
	Means  string `json:"means"`  // the same in some words
	Took   string `json:"took"`   // "" while it waits
	Time   string `json:"time"`
	Done   bool   `json:"done"`
	Failed bool   `json:"failed"`
	Slow   bool   `json:"slow"`
	Found  bool   `json:"found"` // the words of the search are in it, also in what was sent and came back
}

// View gives what the page shows now. find are the words that somebody searches.
func (w *Web) View(find string) View {
	w.mu.Lock()
	r, s, name, ai := w.recorder, w.session, w.name, w.ai()
	w.mu.Unlock()
	if r == nil {
		apps, hidden := w.apps()
		return View{State: StateChoose, Apps: apps, Hidden: hidden, Rows: []Row{}}
	}
	v := View{State: StateLive, Apps: []App{}, Name: name, Port: r.AppPort, Address: address(r.Port), Rows: []Row{}, Most: requests.Keep, AI: ai}
	list, leftOut := r.List()
	v.LeftOut, v.Folder = leftOut, s.folderName()
	find = strings.ToLower(strings.TrimSpace(find))
	for _, e := range list {
		row := rowOf(e)
		row.Found = find != "" && (has(e, find) || s.has(e.ID, find))
		v.Rows = append(v.Rows, row)
	}
	return v
}

func rowOf(e requests.Exchange) Row {
	row := Row{ID: e.ID, Method: line(e.Method), URL: line(e.URL), Status: e.Status, Means: means(e), Time: e.Start.Format("15:04:05"), Done: e.Done, Failed: failed(e), Slow: slow(e)}
	if e.Done {
		row.Took = took(e.Duration)
	}
	return row
}

func address(port int) string { return "http://localhost:" + strconv.Itoa(port) }

func failed(e requests.Exchange) bool { return e.Status >= 400 || e.Problem != "" }
func slow(e requests.Exchange) bool   { return e.Done && e.Duration >= Slow }

// took is a time that is easy to read.
func took(d time.Duration) string {
	switch {
	case d >= 10*time.Second:
		return fmt.Sprintf("%.0f s", d.Seconds())
	case d >= Slow:
		return fmt.Sprintf("%.1f s", d.Seconds())
	}
	return fmt.Sprintf("%d ms", max(1, d.Milliseconds()))
}

// has says whether these small letters are somewhere in a request or its answer.
func has(e requests.Exchange, find string) bool {
	all := []string{e.Method + " " + e.URL, e.Problem}
	for _, m := range []requests.Message{e.Request, e.Response} {
		all = append(append(all, m.Headers...), m.Body, m.Note)
	}
	return slices.ContainsFunc(all, func(text string) bool { return strings.Contains(strings.ToLower(text), find) })
}

// Listen opens the second address for the app at a port. Only this computer reaches it.
func (w *Web) Listen(port int) error {
	if port < 1 || port > 65535 {
		return &watch.Problem{Says: "A port is a number from 1 to 65535. You find it at the end of the address of your app, like 8000 in http://localhost:8000."}
	}
	name := "port " + strconv.Itoa(port)
	apps, _ := w.apps()
	if n := slices.IndexFunc(apps, func(a App) bool { return a.Port == port }); n >= 0 {
		name = apps[n].Name
	}
	s := newSession(w.o.Knows)
	s.use(w.remembered(port, name))
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.recorder != nil {
		if w.recorder.AppPort == port {
			return nil // the second half of a double click
		}
		w.stop()
	}
	r, err := w.o.Start(port, requests.Options{Values: true, During: s.begin})
	if err != nil {
		return watch.ProblemOf("Oopsdex couldn't open a second address for your app.", err)
	}
	w.recorder, w.session, w.name, w.known = r, s, name, map[int]string{}
	return nil
}

// Stop closes the second address, and forgets all requests. No AI tool sees them any more.
func (w *Web) Stop() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.stop()
}

func (w *Web) stop() {
	w.unshare() // first: nobody may see the next app by mistake
	if w.recorder != nil {
		w.recorder.Close()
		w.session.stop()
	}
	w.recorder, w.session, w.name, w.known = nil, nil, "", nil
}

var errStopped = &watch.Problem{Says: "Oopsdex doesn't listen to an app right now."}

// Address is where somebody opens the app, so that Oopsdex sees the requests.
func (w *Web) Address() (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.recorder == nil {
		return "", errStopped
	}
	return address(w.recorder.Port), nil
}

// ---- One request ----

// Details are all of one request.
type Details struct {
	Row
	Title string `json:"title"` // what happened in one sentence, or "" if there is nothing to say
	Text  string `json:"text"`  // and what somebody can do
	Known string `json:"known"` // the title of the error in the handbook, or ""
	Gaps  string `json:"gaps"`  // what the command for curl misses, or ""

	Sent Message `json:"sent"`
	Came Message `json:"came"`
	Log  Log     `json:"log"`
}

// Message is what one side sent.
type Message struct {
	Kind    string   `json:"kind"` // "JSON", "HTML", "XML", "Form" or "Text", or "" without a body
	Body    string   `json:"body"`
	Note    string   `json:"note"` // why the body is missing, or not whole
	Size    string   `json:"size"`
	Headers []Header `json:"headers"`
	Secrets []Secret `json:"secrets"` // hidden values that somebody can look at, one by one
}

// Secret says which "[hidden]" has a button, and never its value.
type Secret struct {
	N      int    `json:"n"` // for Value
	Name   string `json:"name"`
	Header int    `json:"header"` // its place in Headers, or -1 for the body
	Nth    int    `json:"nth"`    // which one it is there, from 0
}

// Header is one line before the body.
type Header struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

func (w *Web) find(id int) (requests.Exchange, *requests.Recorder, error) {
	w.mu.Lock()
	r := w.recorder
	w.mu.Unlock()
	if r == nil {
		return requests.Exchange{}, nil, errStopped
	}
	e, ok := r.Find(id)
	if !ok {
		return requests.Exchange{}, nil, &watch.Problem{Says: fmt.Sprintf("This request isn't there any more. Oopsdex keeps the newest %d.", requests.Keep)}
	}
	return e, r, nil
}

// Details gives all of one request.
func (w *Web) Details(id int) (Details, error) {
	e, r, err := w.find(id)
	if err != nil {
		return Details{}, err
	}
	w.mu.Lock()
	s := w.session
	w.mu.Unlock()
	if s == nil {
		return Details{}, errStopped
	}
	d := Details{Row: rowOf(e), Sent: message(e.Request, true, e.Done), Came: message(e.Response, false, e.Done)}
	d.Log = s.log(e, w.o.System)
	d.Title, d.Text = about(e, r.AppPort)
	if d.Log.State == LogLines {
		d.Text = strings.Replace(d.Text, lookInLog, "If not, look at what the log says, further down.", 1)
	}
	if e.Done && failed(e) {
		d.Known = w.knows(r, e)
	}
	if e.Done {
		_, d.Gaps = curl(e, r.AppPort, w.o.System)
	}
	return d, nil
}

// knows looks the answer up in the handbook, once.
func (w *Web) knows(r *requests.Recorder, e requests.Exchange) string {
	w.mu.Lock()
	title, ok := w.known[e.ID]
	w.mu.Unlock()
	if ok || w.o.Knows == nil {
		return title
	}
	title = w.o.Knows(e.Response.Body)
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.recorder == r {
		w.known[e.ID] = title
	}
	return title
}

func message(m requests.Message, sent, done bool) Message {
	out := Message{Kind: kind(m), Body: plain(m.Body), Note: m.Note, Size: size(m.Size), Headers: []Header{}, Secrets: []Secret{}}
	for _, s := range m.Secrets {
		out.Secrets = append(out.Secrets, Secret{N: s.ID, Name: line(s.Name), Header: s.Header, Nth: s.Nth})
	}
	for _, h := range m.Headers {
		name, value, _ := strings.Cut(h, ": ")
		out.Headers = append(out.Headers, Header{line(name), plain(value)})
	}
	switch {
	case m.Cut:
		out.Note += " Your app and your browser got all of it."
	case m.Body != "" || m.Note != "":
	case !done:
		out.Note = "It isn't complete yet."
	case sent:
		out.Note = "Nothing was sent here, only the address and the headers."
	case len(m.Headers) == 0:
		out.Note = "Nothing came back."
	default:
		out.Note = "Nothing came back here, only the headers."
	}
	return out
}

func kind(m requests.Message) string {
	is := strings.ToLower(header(m, "Content-Type"))
	first := strings.TrimSpace(m.Body)
	switch {
	case first == "":
		return ""
	case len(m.Fields) > 0:
		return "Form"
	case strings.Contains(is, "json"), !strings.Contains(is, "html") && !strings.Contains(is, "xml") && (first[0] == '{' || first[0] == '['):
		return "JSON"
	case strings.Contains(is, "html"):
		return "HTML"
	case strings.Contains(is, "xml"):
		return "XML"
	}
	return "Text"
}

func size(n int64) string {
	switch {
	case n == 0:
		return ""
	case n == 1:
		return "1 byte"
	case n < 1000:
		return fmt.Sprintf("%d bytes", n)
	case n < 1000*1000:
		return fmt.Sprintf("%.1f KB", float64(n)/1000)
	}
	return fmt.Sprintf("%.1f MB", float64(n)/1000/1000)
}

// plain changes what nobody sees, and what turns the direction of the letters. Lines and tabs stay, and the two signs that
// join letters: Kurdish, Persian and emojis need them.
func plain(text string) string {
	text = strings.TrimPrefix(strings.ReplaceAll(text, "\r\n", "\n"), "\uFEFF")
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n', r == '\t', r == '\u200C', r == '\u200D':
			return r
		case unicode.IsControl(r), unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp, unicode.Bidi_Control):
			return '\uFFFD'
		}
		return r
	}, text)
}

// line is plain for a text that has only one line.
func line(text string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return '\uFFFD'
		}
		return r
	}, plain(text))
}

// Part gives a part of a request for a button Copy, exactly as the page shows it: "sent", "came", "sent-headers",
// "came-headers", or "log-0" for the lines of the first log.
func (w *Web) Part(id int, part string) (string, error) {
	if n, ok := strings.CutPrefix(part, "log-"); ok {
		file, err := strconv.Atoi(n)
		if err != nil {
			file = -1
		}
		l, err := w.logFile(id, file)
		return l.Text, err
	}
	nothing := &watch.Problem{Says: "There is nothing to copy."}
	e, _, err := w.find(id)
	if err != nil {
		return "", err
	}
	side, headers := strings.CutSuffix(part, "-headers")
	var m Message
	switch side {
	case "sent":
		m = message(e.Request, true, e.Done)
	case "came":
		m = message(e.Response, false, e.Done)
	default:
		return "", nothing
	}
	text := m.Body
	if headers {
		var lines []string
		for _, h := range m.Headers {
			lines = append(lines, h.Name+": "+h.Value)
		}
		text = strings.Join(lines, "\n")
	}
	if text == "" {
		return "", nothing
	}
	return text, nil
}

// Error gives the answer of a request that the handbook knows, for the page Errors.
func (w *Web) Error(id int) (string, error) {
	e, r, err := w.find(id)
	if err != nil {
		return "", err
	}
	if !e.Done || !failed(e) || w.knows(r, e) == "" {
		return "", &watch.Problem{Says: "The handbook doesn't know this one yet."}
	}
	return e.Response.Body, nil
}

// LogError is like Error, for the lines of a log.
func (w *Web) LogError(id, file int) (string, error) {
	l, err := w.logFile(id, file)
	if err != nil {
		return "", err
	}
	if l.Known == "" {
		return "", &watch.Problem{Says: "The handbook doesn't know this one yet."}
	}
	return l.Text, nil
}

// Value gives one hidden value after a click on it. Nothing else has these values: not the list, not the details, no button
// Copy and not the search.
func (w *Web) Value(id, n int) (string, error) {
	e, r, err := w.find(id)
	if err != nil {
		return "", err
	}
	value, ok := r.Value(e.ID, n)
	if !ok {
		return "", &watch.Problem{Says: "Oopsdex can't show this value."}
	}
	return plain(value), nil
}

// Curl gives a command that sends the same request again, straight to the app. Details says what it misses.
func (w *Web) Curl(id int) (string, error) {
	e, r, err := w.find(id)
	if err != nil {
		return "", err
	}
	if !e.Done {
		return "", &watch.Problem{Says: "This request isn't complete yet."}
	}
	command, _ := curl(e, r.AppPort, w.o.System)
	return command, nil
}
