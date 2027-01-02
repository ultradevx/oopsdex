package peek

import (
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	// What one answer has at most. An AI pays for each word, and a stranger can have written most of them.
	mostPath    = 500
	mostHeaders = 60
	mostHeader  = 300
	mostBody    = 8000
	mostLog     = 6000
	mostLogs    = 3

	mostConnections = 8
)

// Source has the requests. Its methods can be called at the same time.
type Source interface {
	List(q Question) List
	Request(id int) (r Request, ok bool)
}

// Door is open from Open to Close.
type Door struct {
	folder string
	way    way
	key    []byte
	source Source
	server *http.Server
	port   net.Listener
}

// Open opens a port that only this computer reaches, and writes the file with the way to it.
func Open(folder string, source Source) (*Door, error) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	d := &Door{folder: folder, key: random(), source: source, port: l}
	d.way = way{Port: l.Addr().(*net.TCPAddr).Port, Key: hex.EncodeToString(d.key)}
	d.server = &http.Server{
		Handler: d, ErrorLog: log.New(io.Discard, "", 0), MaxHeaderBytes: 4 << 10,
		ReadTimeout: 3 * time.Second, WriteTimeout: 10 * time.Second,
	}
	d.server.SetKeepAlivesEnabled(false)
	if err := write(folder, d.way); err != nil {
		l.Close()
		return nil, err
	}
	go d.server.Serve(&few{Listener: l, free: make(chan struct{}, mostConnections), closed: make(chan struct{})})
	return d, nil
}

// Close ends it at once, also for somebody who reads right now. The file goes, if it is still the one of this door.
func (d *Door) Close() {
	d.server.Close()
	d.port.Close() // the server only knows it a moment after Open
	if now, err := read(d.folder); err != nil || now == d.way {
		os.Remove(filepath.Join(d.folder, File))
	}
}

// few is a listener with only some connections at a time.
type few struct {
	net.Listener
	free   chan struct{}
	closed chan struct{}
	once   sync.Once
}

func (f *few) Accept() (net.Conn, error) {
	select {
	case f.free <- struct{}{}:
	case <-f.closed:
		return nil, net.ErrClosed
	}
	c, err := f.Listener.Accept()
	if err != nil {
		<-f.free
		return nil, err
	}
	return &counted{Conn: c, free: f.free}, nil
}

func (f *few) Close() error {
	f.once.Do(func() { close(f.closed) })
	return f.Listener.Close()
}

type counted struct {
	net.Conn
	free chan struct{}
	once sync.Once
}

func (c *counted) Close() error {
	c.once.Do(func() { <-c.free })
	return c.Conn.Close()
}

// allowed says whether "oopsdex mcp" of the same user asks.
func (d *Door) allowed(r *http.Request) bool {
	if r.Method != http.MethodGet || r.Host != "127.0.0.1:"+strconv.Itoa(d.way.Port) {
		return false
	}
	for name := range r.Header { // only a browser sends these
		if name == "Origin" || name == "Referer" || name == "Cookie" || len(name) > 4 && name[:4] == "Sec-" {
			return false
		}
	}
	nonce := r.Header.Get(nonceHeader)
	return len(nonce) == 2*keySize && same(r.Header.Get(proofHeader), proof(d.key, "question", nonce, []byte(r.RequestURI)))
}

func (d *Door) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	if !d.allowed(r) {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	var answer any
	q := r.URL.Query()
	switch r.URL.Path {
	case "/requests":
		most, _ := strconv.Atoi(q.Get("most"))
		if most < 1 || most > MostRows {
			most = MostRows
		}
		answer = limitList(d.source.List(Question{Failed: q.Get("failed") == "true", Most: most}), most)
	case "/request":
		id, _ := strconv.Atoi(q.Get("id"))
		if one, ok := d.source.Request(id); ok {
			answer = limit(one)
		}
	}
	data, err := json.Marshal(answer) // null if it isn't there
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set(proofHeader, proof(d.key, "answer", r.Header.Get(nonceHeader), data))
	w.Write(data)
}

func limitList(l List, most int) List {
	l.App = cut(l.App, 100)
	rows := []Row{}
	for _, r := range l.Rows[:min(len(l.Rows), most)] {
		rows = append(rows, limitRow(r))
	}
	l.Rows = rows
	return l
}

func limitRow(r Row) Row {
	r.Method, r.Path, r.Means = cut(r.Method, 20), cut(r.Path, mostPath), cut(r.Means, mostPath)
	return r
}

func limit(r Request) Request {
	r.Row = limitRow(r.Row)
	for _, m := range []*Message{&r.Sent, &r.Came} {
		headers := []string{}
		for _, h := range m.Headers[:min(len(m.Headers), mostHeaders)] {
			headers = append(headers, cut(h, mostHeader))
		}
		m.Headers, m.Body = headers, cut(m.Body, mostBody)
	}
	logs := []LogLines{}
	for _, l := range r.Log[:min(len(r.Log), mostLogs)] {
		logs = append(logs, LogLines{cut(l.Name, mostHeader), cut(l.Lines, mostLog), l.Known})
	}
	r.Log = logs
	return r
}

// cut shortens a text, and says so.
func cut(text string, most int) string {
	if len(text) <= most {
		return text
	}
	for most > 0 && !utf8.RuneStart(text[most]) {
		most--
	}
	return text[:most] + "… (cut, " + strconv.Itoa(len(text)) + " bytes in all)"
}
