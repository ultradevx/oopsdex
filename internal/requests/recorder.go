// Package requests shows what a browser sends to an app that is being developed,
// and what the app answers.
//
// The browser opens an address of Oopsdex, which passes everything on to the app.
// Secrets are hidden before anything is kept, only the newest requests are kept, and
// only in memory.
package requests

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// Keep is how many requests are kept.
	Keep = 200

	// maxBody is how much of a body is kept. The browser and the app always get all of it.
	maxBody = 128 << 10
)

// Exchange is one request and its answer, without the secrets that Oopsdex recognizes.
type Exchange struct {
	ID       int
	Start    time.Time
	Method   string
	URL      string // the path and what comes after "?"
	Status   int    // 0 if there is no answer (yet)
	Duration time.Duration
	Done     bool
	Problem  string // why there is no complete answer

	Request, Response Message
}

// Message is what one side sent.
type Message struct {
	Headers []string // "Name: value"
	Body    string   // laid out to be read
	Note    string   // about the body, for example that it is an image
	Size    int64

	Fields []Field // of a form. Body has the same, laid out to be read
	Cut    bool    // Body is only the start

	Secrets []Secret // what somebody can ask Value for. Only with Options.Values
}

// Field is a field of a form, without its secret.
type Field struct {
	Name, Value string
	File        bool // Value is the name of a file. What is in the file isn't kept
}

// Recorder passes requests on to an app and keeps the newest ones.
type Recorder struct {
	AppPort int
	Port    int // where the browser finds it

	server   *http.Server
	listener net.Listener
	proxy    *httputil.ReverseProxy

	mu        sync.Mutex
	exchanges []*Exchange // the oldest first
	lastID    int
	version   int
	leftOut   int

	options Options
	values  map[int][]string // a request → its hidden values. Only with Options.Values
	closed  bool
}

// Start makes the app on a port of this computer available on a second port. The app
// doesn't have to run yet.
func Start(appPort int) (*Recorder, error) { return StartWith(appPort, Options{}) }

// StartWith is Start with options.
func StartWith(appPort int, o Options) (*Recorder, error) {
	listener, err := listen(appPort)
	if err != nil {
		return nil, fmt.Errorf("can't open a port on this computer: %w", err)
	}
	r := newRecorder(appPort)
	r.options, r.listener = o, listener
	r.Port = listener.Addr().(*net.TCPAddr).Port
	r.server = &http.Server{Handler: r, ReadHeaderTimeout: 30 * time.Second, ErrorLog: silent}
	go r.server.Serve(listener)
	return r, nil
}

// silent is used because a message in the terminal would destroy the dashboard.
var silent = log.New(io.Discard, "", 0)

// listen uses the app's port plus 10000, so the address is easy to remember and stays
// the same. If that one isn't free, any other will do. Only this computer can use it.
func listen(appPort int) (net.Listener, error) {
	port := appPort + 10000
	if port == 10080 {
		port = 18080 // browsers block 10080
	}
	if port <= 65535 {
		if l, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port)); err == nil {
			return l, nil
		}
	}
	return net.Listen("tcp", "127.0.0.1:0")
}

// Close stops passing on requests, and forgets all hidden values.
func (r *Recorder) Close() {
	r.server.Close()
	r.listener.Close() // the server only knows it a moment after Start
	r.mu.Lock()
	defer r.mu.Unlock()
	r.closed, r.values = true, nil
}

// Version changes when there is something new to show.
func (r *Recorder) Version() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.version
}

// List returns the requests, the newest first, and how many scripts, styles and images
// were left out.
func (r *Recorder) List() (list []Exchange, leftOut int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, e := range slices.Backward(r.exchanges) {
		list = append(list, *e)
	}
	return list, r.leftOut
}

// Find returns one request. It is gone when newer ones took its place.
func (r *Recorder) Find(id int) (e Exchange, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, e := range r.exchanges {
		if e.ID == id {
			return *e, true
		}
	}
	return Exchange{}, false
}

// recording is a request on its way.
type recording struct {
	exchange          *Exchange
	request, response *copied
	header            http.Header                             // of the response
	ended             func(id int, known func(string) string) // what Options.During gave, or nil
}

type recordingKey struct{}

func newRecorder(appPort int) *Recorder {
	r := &Recorder{AppPort: appPort}
	r.proxy = &httputil.ReverseProxy{
		Rewrite: func(p *httputil.ProxyRequest) {
			// "Host" stays the address in the browser, so the links that the app makes
			// and its protection against foreign websites work.
			p.Out.URL.Scheme, p.Out.URL.Host = "http", "localhost:"+strconv.Itoa(appPort)
			p.Out.URL.RawQuery = p.In.URL.RawQuery // also if it is broken
			// Go can only unpack gzip, and the browser understands that too.
			if strings.Contains(p.In.Header.Get("Accept-Encoding"), "gzip") {
				p.Out.Header.Set("Accept-Encoding", "gzip")
			} else {
				p.Out.Header.Del("Accept-Encoding")
			}
		},
		Transport: &http.Transport{
			DialContext:        func(ctx context.Context, _, _ string) (net.Conn, error) { return dialApp(ctx, appPort) },
			DisableCompression: true, // the browser gets exactly what the app sent
		},
		FlushInterval:  -1, // pass on a stream at once
		ErrorLog:       silent,
		ModifyResponse: r.answered,
		ErrorHandler:   r.failed,
	}
	return r
}

// dialApp connects to the app. Some listen only on the old or only on the new kind of
// address for "this computer".
func dialApp(ctx context.Context, port int) (net.Conn, error) {
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		if other, err6 := dialer.DialContext(ctx, "tcp", net.JoinHostPort("::1", strconv.Itoa(port))); err6 == nil {
			return other, nil
		}
	}
	return conn, err
}

func (r *Recorder) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	// A website could give its own name the address of this computer, and then read what
	// the app answers. Its name gives it away.
	if !isLocal(req.Host) {
		http.Error(w, "Oopsdex only answers at http://localhost:"+strconv.Itoa(r.Port), http.StatusForbidden)
		return
	}
	rec := &recording{exchange: &Exchange{Start: time.Now(), Method: req.Method}, request: &copied{ReadCloser: req.Body}}
	header := req.Header.Clone()
	header.Set("Host", req.Host)
	hide := &hider{}
	rec.exchange.URL = hide.Known(hide.URL(req.URL.RequestURI()))

	if r.options.During != nil {
		rec.ended = r.options.During()
	}
	part := isPagePart(req)
	if !part {
		r.add(rec.exchange)
	}
	// This also runs if the browser went away, which ends the request with a panic.
	defer func() {
		took := time.Since(rec.exchange.Start)
		// Not here, because the browser waits until this function returns.
		go func() {
			id, known := r.finish(rec, header, req.URL.RequestURI(), took, part)
			if rec.ended != nil {
				rec.ended(id, known)
			}
		}()
	}()
	req.Body = rec.request
	r.proxy.ServeHTTP(w, req.WithContext(context.WithValue(req.Context(), recordingKey{}, rec)))
}

func isLocal(hostPort string) bool {
	host := hostPort
	if h, _, err := net.SplitHostPort(hostPort); err == nil {
		host = h
	}
	host = strings.ToLower(strings.Trim(host, "[]"))
	ip := net.ParseIP(host)
	return host == "localhost" || strings.HasSuffix(host, ".localhost") || ip != nil && ip.IsLoopback()
}

// isPagePart reports whether the browser loads a script, a style, an image or similar for
// a page. Development servers send hundreds of them, and nobody would find the rest.
func isPagePart(req *http.Request) bool {
	switch req.Header.Get("Sec-Fetch-Dest") {
	case "script", "style", "image", "font", "audio", "video", "track", "manifest", "worker", "sharedworker", "serviceworker":
		return true
	}
	return false
}

// add puts a request in the list. The caller must not hold the lock.
func (r *Recorder) add(e *Exchange) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lastID++
	e.ID = r.lastID
	r.exchanges = append(r.exchanges, e)
	if len(r.exchanges) > Keep {
		for _, old := range r.exchanges[:len(r.exchanges)-Keep] {
			delete(r.values, old.ID)
		}
		r.exchanges = slices.Delete(r.exchanges, 0, len(r.exchanges)-Keep)
	}
	r.version++
}

// answered runs when the app has sent the headers of its answer.
func (r *Recorder) answered(resp *http.Response) error {
	rec := resp.Request.Context().Value(recordingKey{}).(*recording)
	rec.header = resp.Header.Clone()
	if resp.StatusCode != http.StatusSwitchingProtocols {
		rec.response = &copied{ReadCloser: resp.Body}
		resp.Body = rec.response
	}
	if to := resp.Header.Get("Location"); to != "" {
		resp.Header.Set("Location", r.stay(to, resp.Request.Host))
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	rec.exchange.Status = resp.StatusCode
	r.version++
	return nil
}

// stay changes a redirect to the app's own port, so the browser stays with Oopsdex.
func (r *Recorder) stay(location, host string) string {
	u, err := url.Parse(location)
	if err != nil || u.Scheme != "http" || !isLocal(u.Host) || cmp.Or(u.Port(), "80") != strconv.Itoa(r.AppPort) {
		return location
	}
	u.Host = host
	return u.String()
}

func (r *Recorder) failed(w http.ResponseWriter, req *http.Request, err error) {
	rec := req.Context().Value(recordingKey{}).(*recording)
	problem := fmt.Sprintf("The app didn't answer on port %d. Is it running?", r.AppPort)
	var refused *net.OpError
	switch {
	case errors.Is(err, context.Canceled):
		problem = "The browser stopped waiting for the answer."
	case !errors.As(err, &refused) || refused.Op != "dial":
		problem = "The app ended the connection without a complete answer."
	}
	r.mu.Lock()
	rec.exchange.Problem = problem
	r.mu.Unlock()
	http.Error(w, "Oopsdex: "+problem, http.StatusBadGateway)
}

// finish makes a request ready to be shown. It gives what hides the secrets of this request in another text, or nil if
// there is nothing like that. Without a place in the list, the ID is 0.
func (r *Recorder) finish(rec *recording, header http.Header, target string, took time.Duration, part bool) (id int, known func(string) string) {
	e := rec.exchange
	r.mu.Lock()
	status, problem := e.Status, e.Problem
	r.mu.Unlock()
	if part {
		if problem == "" && status < 400 {
			r.mu.Lock()
			r.leftOut++
			r.version++
			r.mu.Unlock()
			return 0, nil
		}
		r.add(e) // a script that is missing is worth seeing
	}

	var keep *keeper
	if r.options.Values {
		keep = newKeeper()
	}
	link, request, response, known := describe(rec, header, target, keep)
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(request.Secrets)+len(response.Secrets) > 0 && !r.closed && slices.Contains(r.exchanges, e) {
		if r.values == nil {
			r.values = map[int][]string{}
		}
		kept := make([]string, len(keep.values)) // only the ones that somebody can ask for
		for _, s := range slices.Concat(request.Secrets, response.Secrets) {
			kept[s.ID] = keep.values[s.ID]
		}
		r.values[e.ID] = kept
	}
	if problem == "" && rec.response.broken() {
		e.Problem = "The connection ended before the answer was complete."
	}
	e.URL, e.Request, e.Response, e.Duration, e.Done = link, request, response, took, true
	r.version++
	return e.ID, known
}

// describe turns what was sent into text without secrets. If that goes wrong, nothing of
// it is shown, because it could contain one. known hides the secrets of this request in another text.
func describe(rec *recording, header http.Header, target string, keep *keeper) (link string, request, response Message, known func(string) string) {
	defer func() {
		if recover() != nil {
			failed := Message{Note: "Oopsdex couldn't read this. Please report it, without your data."}
			link, request, response, known = "(unknown)", failed, failed, nil
		}
	}()
	hide := &hider{keep: keep}
	link = hide.URL(target)
	request = hide.message(header, rec.request)
	response = hide.message(rec.header, rec.response)

	// A secret can appear in other places again, like a wrong password in the answer.
	link = hide.Known(link)
	for _, m := range []*Message{&request, &response} {
		m.Body = hide.Known(m.Body)
		for i := range m.Headers {
			m.Headers[i] = hide.Known(m.Headers[i])
		}
		for i := range m.Fields {
			m.Fields[i].Value = hide.Known(m.Fields[i].Value)
		}
		keep.takeAll(m)
	}
	return link, request, response, hide.Known
}

// copied keeps the start of what is read through it.
type copied struct {
	io.ReadCloser
	mu     sync.Mutex // the app can answer while it still reads the request
	start  []byte
	size   int64
	failed bool
}

func (c *copied) Read(p []byte) (int, error) {
	n, err := c.ReadCloser.Read(p)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.size += int64(n)
	c.start = append(c.start, p[:min(n, maxBody-len(c.start))]...)
	c.failed = c.failed || err != nil && err != io.EOF
	return n, err
}

func (c *copied) broken() bool {
	if c == nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.failed
}

func (c *copied) read() (start []byte, size int64) {
	if c == nil {
		return nil, 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.start), c.size
}
