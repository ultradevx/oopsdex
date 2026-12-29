// Package lsp is a small language server. Editors like Neovim, Helix, Zed or Emacs start it and
// send it the text of the open files. It sends back the problems in them, and changes that solve
// them. It speaks the Language Server Protocol (LSP) over standard input and output.
//
// It knows nothing about the checks: Check and Actions do the work.
package lsp

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"
)

const (
	// Wait is how long the server waits after a change. Somebody who types fast makes many.
	Wait = 300 * time.Millisecond

	maxMessage     = 64 << 20 // bytes
	maxHeader      = 4 << 10
	parseError     = -32700
	invalidRequest = -32600
	methodNotFound = -32601
	invalidParams  = -32602
	notStarted     = -32002
)

// Problem is something in a text that the editor should underline.
type Problem struct {
	Line       int // from 0
	Start, End int // in bytes from the start of the line
	ID         string
	Page       string // the address of a page about it
	Message    string // plain text
	Details    string // Markdown, for the window that opens at the mouse
}

// Action is a change that solves a problem.
type Action struct {
	Title     string
	Problem   Problem
	Edit      Edit
	Preferred bool // the editor may do it with one key, without a menu
}

// Edit replaces a part of a line. Start and End are bytes. The new text can have several lines.
type Edit struct {
	Line       int // from 0
	Start, End int
	Text       string
}

// Server answers one editor.
type Server struct {
	Name    string
	Version string
	// Check returns the problems in a text. file is the path of the file, and folders are the
	// open folders of the editor, both with "/".
	Check func(file string, folders []string, text []byte) []Problem
	// Actions returns what can solve the problems from the line first to the line last (from 0).
	// Somebody can select a whole file, so it gets all lines at once.
	Actions func(file string, folders []string, text []byte, first, last int) []Action
	Wait    time.Duration // after a change
}

type message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type textRange struct {
	Start position `json:"start"`
	End   position `json:"end"`
}

type link struct {
	Href string `json:"href"`
}

type diagnostic struct {
	Range    textRange `json:"range"`
	Severity int       `json:"severity"`
	Code     string    `json:"code"`
	About    *link     `json:"codeDescription,omitempty"`
	Source   string    `json:"source"`
	Message  string    `json:"message"`
}

type document struct {
	file    string // empty if the text has no file yet
	version int
	text    string
	due     time.Time // when to check it, or zero
}

type session struct {
	*Server
	out     *bufio.Writer
	folders []string
	docs    map[string]*document // by the address that the editor uses
	started bool
	ended   bool // the editor said that it will stop
	// What the editor can do:
	versions bool // it compares the version of the text before it makes a change
	links    bool // it can open the page of a problem
	literals bool // it takes changes, and not only commands
}

// ErrNoShutdown means that the editor went away without a word.
var ErrNoShutdown = errors.New("the editor ended the connection without shutdown")

// Serve answers the messages from in on out, until the editor says exit or in ends.
func (s *Server) Serve(in io.Reader, out io.Writer) error {
	e := &session{Server: s, out: bufio.NewWriter(out), docs: map[string]*document{}}
	type part struct {
		data []byte
		err  error
	}
	parts := make(chan part)
	done := make(chan struct{})
	defer close(done)
	go func() {
		r := bufio.NewReader(in)
		for {
			data, err := read(r)
			select {
			case parts <- part{data, err}:
			case <-done:
				return
			}
			if err != nil {
				return
			}
		}
	}()

	timer := time.NewTimer(time.Hour)
	defer timer.Stop()
	for {
		timer.Reset(e.next())
		select {
		case <-timer.C:
			e.checkDue(time.Now())
		case p := <-parts:
			if p.err != nil {
				if errors.Is(p.err, io.EOF) {
					if e.ended {
						return nil
					}
					return ErrNoShutdown
				}
				return p.err
			}
			if exit := e.handle(p.data); exit {
				if !e.ended {
					return ErrNoShutdown
				}
				return e.out.Flush()
			}
		}
		if err := e.out.Flush(); err != nil {
			return err
		}
	}
}

// read returns one message. Each has a header with its length, like in HTTP.
func read(r *bufio.Reader) ([]byte, error) {
	size, header := -1, 0
	for {
		line, err := r.ReadSlice('\n')
		if header += len(line); err != nil || header > maxHeader {
			if errors.Is(err, io.EOF) && header == 0 {
				return nil, io.EOF
			}
			return nil, errors.New("this isn't a message of an editor. Editors start oopsdex lsp by themselves")
		}
		text := strings.TrimRight(string(line), "\r\n")
		if text == "" {
			if size >= 0 {
				break
			}
			continue
		}
		name, value, _ := strings.Cut(text, ":")
		if strings.EqualFold(name, "Content-Length") {
			if size, err = strconv.Atoi(strings.TrimSpace(value)); err != nil || size < 0 || size > maxMessage {
				return nil, fmt.Errorf("a message can't have the length %q", strings.TrimSpace(value))
			}
		}
	}
	data := make([]byte, size)
	if _, err := io.ReadFull(r, data); err != nil {
		return nil, fmt.Errorf("a message ended too early: %w", err)
	}
	return data, nil
}

func (e *session) write(m map[string]any) {
	m["jsonrpc"] = "2.0"
	data, err := json.Marshal(m)
	if err != nil {
		return // only possible with a type that JSON doesn't know, and there is none
	}
	fmt.Fprintf(e.out, "Content-Length: %d\r\n\r\n%s", len(data), data)
}

func (e *session) fail(id json.RawMessage, code int, text string) {
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	e.write(map[string]any{"id": id, "error": rpcError{code, text}})
}

// handle answers one message. It returns true if the editor wants the server to end.
func (e *session) handle(data []byte) (exit bool) {
	var m message
	if err := json.Unmarshal(data, &m); err != nil {
		e.fail(nil, parseError, "This isn't a JSON-RPC message.")
		return false
	}
	switch {
	case m.Method == "exit":
		return true
	case m.Method == "": // an answer to something that the server never asked
		return false
	case len(m.ID) == 0:
		if e.started && !e.ended {
			e.notice(m)
		}
		return false
	case e.ended:
		e.fail(m.ID, invalidRequest, "The server is shutting down.")
		return false
	case !e.started && m.Method != "initialize":
		e.fail(m.ID, notStarted, "The first request must be initialize.")
		return false
	}

	var result any
	var err error
	switch m.Method {
	case "initialize":
		if e.started {
			e.fail(m.ID, invalidRequest, "The server was initialized already.")
			return false
		}
		result, err = e.initialize(m.Params)
	case "shutdown":
		e.ended = true
	case "textDocument/codeAction":
		result, err = e.codeActions(m.Params)
	case "textDocument/hover":
		result, err = e.hover(m.Params)
	default:
		e.fail(m.ID, methodNotFound, "This server doesn't know "+m.Method+".")
		return false
	}
	if err != nil {
		e.fail(m.ID, invalidParams, err.Error())
		return false
	}
	e.write(map[string]any{"id": m.ID, "result": result})
	return false
}

func (e *session) initialize(params json.RawMessage) (any, error) {
	var p struct {
		RootURI          string `json:"rootUri"`
		WorkspaceFolders []struct {
			URI string `json:"uri"`
		} `json:"workspaceFolders"`
		Capabilities struct {
			Workspace struct {
				WorkspaceEdit struct {
					DocumentChanges bool `json:"documentChanges"`
				} `json:"workspaceEdit"`
			} `json:"workspace"`
			TextDocument struct {
				PublishDiagnostics struct {
					CodeDescriptionSupport bool `json:"codeDescriptionSupport"`
				} `json:"publishDiagnostics"`
				CodeAction struct {
					Literals json.RawMessage `json:"codeActionLiteralSupport"`
				} `json:"codeAction"`
			} `json:"textDocument"`
		} `json:"capabilities"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, err
	}
	for _, f := range p.WorkspaceFolders {
		if folder := filePath(f.URI); folder != "" {
			e.folders = append(e.folders, folder)
		}
	}
	if folder := filePath(p.RootURI); folder != "" && len(e.folders) == 0 {
		e.folders = []string{folder}
	}
	e.started = true
	e.versions = p.Capabilities.Workspace.WorkspaceEdit.DocumentChanges
	e.links = p.Capabilities.TextDocument.PublishDiagnostics.CodeDescriptionSupport
	e.literals = len(p.Capabilities.TextDocument.CodeAction.Literals) > 0
	return map[string]any{
		"capabilities": map[string]any{
			// 1 is the whole text after each change. The checks read all of it anyway.
			"textDocumentSync":   map[string]any{"openClose": true, "change": 1},
			"codeActionProvider": map[string]any{"codeActionKinds": []string{"quickfix"}},
			"hoverProvider":      true,
		},
		"serverInfo": map[string]any{"name": e.Name, "version": e.Version},
	}, nil
}

func (e *session) notice(m message) {
	var p struct {
		TextDocument struct {
			URI     string `json:"uri"`
			Version int    `json:"version"`
			Text    string `json:"text"`
		} `json:"textDocument"`
		ContentChanges []struct {
			Range *textRange `json:"range"`
			Text  string     `json:"text"`
		} `json:"contentChanges"`
	}
	if err := json.Unmarshal(m.Params, &p); err != nil {
		return
	}
	uri := p.TextDocument.URI
	switch m.Method {
	case "textDocument/didOpen":
		doc := &document{file: filePath(uri), version: p.TextDocument.Version, text: p.TextDocument.Text}
		e.docs[uri] = doc
		e.publish(uri, doc)
	case "textDocument/didChange":
		doc := e.docs[uri]
		if doc == nil || len(p.ContentChanges) == 0 {
			return
		}
		for _, change := range p.ContentChanges {
			if change.Range == nil {
				doc.text = change.Text
				continue
			}
			// The server asks for the whole text, but some editors send only a part anyway.
			start, end := offset(doc.text, change.Range.Start), offset(doc.text, change.Range.End)
			doc.text = doc.text[:start] + change.Text + doc.text[max(start, end):]
		}
		doc.version = p.TextDocument.Version
		doc.due = time.Now().Add(e.Wait)
	case "textDocument/didClose":
		if e.docs[uri] != nil {
			delete(e.docs, uri)
			e.write(map[string]any{"method": "textDocument/publishDiagnostics",
				"params": map[string]any{"uri": uri, "diagnostics": []diagnostic{}}})
		}
	}
}

// next is how long there is nothing to do.
func (e *session) next() time.Duration {
	wait := time.Hour
	for _, doc := range e.docs {
		if !doc.due.IsZero() {
			wait = min(wait, max(0, time.Until(doc.due)))
		}
	}
	return wait
}

func (e *session) checkDue(now time.Time) {
	for uri, doc := range e.docs {
		if !doc.due.IsZero() && !now.Before(doc.due) {
			e.publish(uri, doc)
		}
	}
}

func (e *session) publish(uri string, doc *document) {
	doc.due = time.Time{}
	if doc.file == "" {
		return
	}
	lines := strings.Split(doc.text, "\n")
	list := []diagnostic{}
	for _, p := range e.Check(doc.file, e.folders, []byte(doc.text)) {
		list = append(list, e.diagnostic(p, lines))
	}
	e.write(map[string]any{"method": "textDocument/publishDiagnostics",
		"params": map[string]any{"uri": uri, "version": doc.version, "diagnostics": list}})
}

func (e *session) diagnostic(p Problem, lines []string) diagnostic {
	d := diagnostic{Range: inLine(lines, p.Line, p.Start, p.End), Severity: 2, Code: p.ID, Source: e.Name, Message: p.Message}
	if e.links && p.Page != "" {
		d.About = &link{p.Page}
	}
	return d
}

func (e *session) codeActions(params json.RawMessage) (any, error) {
	var p struct {
		TextDocument struct {
			URI string `json:"uri"`
		} `json:"textDocument"`
		Range   textRange `json:"range"`
		Context struct {
			Only []string `json:"only"`
		} `json:"context"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, err
	}
	list := []map[string]any{}
	doc := e.docs[p.TextDocument.URI]
	wanted := len(p.Context.Only) == 0 || slices.Contains(p.Context.Only, "quickfix") || slices.Contains(p.Context.Only, "")
	if doc == nil || doc.file == "" || !e.literals || !wanted {
		return list, nil
	}
	lines := strings.Split(doc.text, "\n")
	first, last := max(0, p.Range.Start.Line), min(p.Range.End.Line, len(lines)-1)
	if last > first && last == p.Range.End.Line && p.Range.End.Character == 0 {
		last-- // the selection ends before this line
	}
	for _, a := range e.Actions(doc.file, e.folders, []byte(doc.text), first, last) {
		edits := []map[string]any{{"range": inLine(lines, a.Edit.Line, a.Edit.Start, a.Edit.End), "newText": a.Edit.Text}}
		edit := map[string]any{"changes": map[string]any{p.TextDocument.URI: edits}}
		if e.versions {
			edit = map[string]any{"documentChanges": []map[string]any{{
				"textDocument": map[string]any{"uri": p.TextDocument.URI, "version": doc.version}, "edits": edits,
			}}}
		}
		action := map[string]any{"title": a.Title, "kind": "quickfix", "edit": edit,
			"diagnostics": []diagnostic{e.diagnostic(a.Problem, lines)}}
		if a.Preferred {
			action["isPreferred"] = true
		}
		list = append(list, action)
	}
	return list, nil
}

func (e *session) hover(params json.RawMessage) (any, error) {
	var p struct {
		TextDocument struct {
			URI string `json:"uri"`
		} `json:"textDocument"`
		Position position `json:"position"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, err
	}
	doc := e.docs[p.TextDocument.URI]
	if doc == nil || doc.file == "" {
		return nil, nil
	}
	lines := strings.Split(doc.text, "\n")
	var texts []string
	var at textRange
	for _, problem := range e.Check(doc.file, e.folders, []byte(doc.text)) {
		place := inLine(lines, problem.Line, problem.Start, problem.End)
		if problem.Line != p.Position.Line || p.Position.Character < place.Start.Character || p.Position.Character > place.End.Character {
			continue
		}
		if len(texts) == 0 {
			at = place
		}
		texts = append(texts, problem.Details)
	}
	if len(texts) == 0 {
		return nil, nil
	}
	return map[string]any{"range": at, "contents": map[string]any{"kind": "markdown", "value": strings.Join(texts, "\n\n---\n\n")}}, nil
}

// inLine turns a place in bytes into one that the editor understands. LSP counts the units of
// UTF-16, so an "é" is 1 and most emojis are 2.
func inLine(lines []string, line, start, end int) textRange {
	at := func(bytes int) position {
		if line < 0 || line >= len(lines) {
			return position{Line: max(0, line)}
		}
		return position{line, units(lines[line][:min(max(0, bytes), len(lines[line]))])}
	}
	return textRange{at(start), at(end)}
}

func units(s string) int {
	n := 0
	for _, r := range s {
		n += max(1, utf16.RuneLen(r))
	}
	return n
}

// offset is where a position of the editor is in the text, in bytes.
func offset(text string, p position) int {
	at := 0
	for range p.Line {
		n := strings.IndexByte(text[at:], '\n')
		if n < 0 {
			return len(text)
		}
		at += n + 1
	}
	for n := 0; n < p.Character && at < len(text) && text[at] != '\n'; {
		r, size := utf8.DecodeRuneInString(text[at:])
		n += max(1, utf16.RuneLen(r))
		at += size
	}
	return at
}

// filePath turns the address of a file into its path with "/", like C:/app/a.js. It gives
// nothing for a text that isn't in a file.
func filePath(address string) string {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "file" {
		return ""
	}
	file := u.Path
	if len(file) > 2 && file[0] == '/' && file[2] == ':' { // /c:/app of Windows
		return strings.ToUpper(file[1:2]) + file[2:]
	}
	if u.Host != "" && u.Host != "localhost" {
		return "//" + u.Host + file // a folder of another computer in the network
	}
	return file
}
