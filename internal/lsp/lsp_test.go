package lsp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// editor talks to a server like a real editor.
type editor struct {
	t      *testing.T
	keys   *io.PipeWriter
	shows  *bufio.Reader
	end    chan error
	checks int // how often the server has checked a text
	id     int
}

// open starts a server that finds the word "bad".
func open(t *testing.T) *editor {
	fromEditor, keys := io.Pipe()
	shows, toEditor := io.Pipe()
	e := &editor{t: t, keys: keys, shows: bufio.NewReader(shows), end: make(chan error, 1)}
	find := func(_ string, _ []string, text []byte) []Problem {
		var list []Problem
		for i, line := range strings.Split(string(text), "\n") {
			if at := strings.Index(line, "bad"); at >= 0 {
				list = append(list, Problem{Line: i, Start: at, End: at + 3, ID: "x/bad", Page: "https://example.com/bad",
					Message: "It is bad", Details: "**Bad**"})
			}
		}
		return list
	}
	s := &Server{Name: "Test", Version: "v1", Wait: 300 * time.Millisecond,
		Check: func(file string, folders []string, text []byte) []Problem {
			e.checks++
			return find(file, folders, text)
		},
		Actions: func(file string, folders []string, text []byte, first, last int) []Action {
			var list []Action
			for _, p := range find(file, folders, text) {
				if p.Line >= first && p.Line <= last {
					list = append(list, Action{Title: "Make it good", Problem: p, Edit: Edit{p.Line, p.Start, p.End, "good"}, Preferred: true})
				}
			}
			return list
		}}
	go func() {
		err := s.Serve(fromEditor, toEditor)
		toEditor.Close()
		fromEditor.Close()
		e.end <- err
	}()
	return e
}

func (e *editor) raw(text string) {
	e.t.Helper()
	if _, err := io.WriteString(e.keys, fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(text), text)); err != nil {
		e.t.Fatal(err)
	}
}

func (e *editor) send(method, params string) {
	e.t.Helper()
	e.raw(fmt.Sprintf(`{"jsonrpc":"2.0","method":%q,"params":%s}`, method, params))
}

// ask sends a request and returns the answer.
func (e *editor) ask(method, params string) string {
	e.t.Helper()
	e.id++
	e.raw(fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":%q,"params":%s}`, e.id, method, params))
	got := e.read()
	if !strings.Contains(got, fmt.Sprintf(`"id":%d`, e.id)) {
		e.t.Fatalf("this isn't the answer to %d: %s", e.id, got)
	}
	return got
}

func (e *editor) read() string {
	e.t.Helper()
	data, err := read(e.shows)
	if err != nil {
		e.t.Fatal(err)
	}
	if !json.Valid(data) {
		e.t.Fatalf("not JSON: %s", data)
	}
	return string(data)
}

func (e *editor) wants(got string, parts ...string) {
	e.t.Helper()
	for _, part := range parts {
		if !strings.Contains(got, part) {
			e.t.Errorf("%s\nis missing in\n%s", part, got)
		}
	}
}

func (e *editor) start(capabilities string) string {
	e.t.Helper()
	got := e.ask("initialize", `{"processId":1,"rootUri":"file:///app","capabilities":`+capabilities+`}`)
	e.send("initialized", "{}")
	return got
}

func (e *editor) close() {
	e.t.Helper()
	e.wants(e.ask("shutdown", "null"), `"result":null`)
	e.send("exit", "null")
	if err := <-e.end; err != nil {
		e.t.Errorf("it ended with %v", err)
	}
}

const modern = `{"workspace":{"workspaceEdit":{"documentChanges":true}},"textDocument":{"publishDiagnostics":{"codeDescriptionSupport":true},` +
	`"codeAction":{"codeActionLiteralSupport":{"codeActionKind":{"valueSet":["quickfix"]}}}}}`

func TestEditor(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := open(t)
		e.wants(e.start(modern), `"openClose":true`, `"change":1`, `"codeActionProvider"`, `"hoverProvider":true`, `"name":"Test"`)

		// "é" is one unit of UTF-16 and two bytes, the emoji two units and four bytes.
		e.send("textDocument/didOpen", `{"textDocument":{"uri":"file:///app/a.js","languageId":"javascript","version":1,"text":"ok\né😀 bad\n"}}`)
		e.wants(e.read(), `"textDocument/publishDiagnostics"`, `"uri":"file:///app/a.js"`, `"version":1`, `"severity":2`, `"source":"Test"`,
			`"range":{"start":{"line":1,"character":4},"end":{"line":1,"character":7}}`, `"message":"It is bad"`, `"code":"x/bad"`,
			`"codeDescription":{"href":"https://example.com/bad"}`)

		at := `{"textDocument":{"uri":"file:///app/a.js"},"range":{"start":{"line":1,"character":0},"end":{"line":1,"character":0}},"context":{"diagnostics":[]}}`
		e.wants(e.ask("textDocument/codeAction", at), `"title":"Make it good"`, `"kind":"quickfix"`, `"isPreferred":true`, `"newText":"good"`,
			`"documentChanges"`, `"version":1`, `"start":{"line":1,"character":4}`)
		e.wants(e.ask("textDocument/codeAction", strings.ReplaceAll(at, `"line":1`, `"line":0`)), `"result":[]`)
		e.wants(e.ask("textDocument/codeAction", strings.Replace(at, `[]`, `[],"only":["refactor"]`, 1)), `"result":[]`)

		e.wants(e.ask("textDocument/hover", `{"textDocument":{"uri":"file:///app/a.js"},"position":{"line":1,"character":5}}`), `**Bad**`, `"markdown"`)
		e.wants(e.ask("textDocument/hover", `{"textDocument":{"uri":"file:///app/a.js"},"position":{"line":1,"character":1}}`), `"result":null`)

		e.send("textDocument/didClose", `{"textDocument":{"uri":"file:///app/a.js"}}`)
		e.wants(e.read(), `"diagnostics":[]`)
		e.close()
	})
}

// An editor that can do less gets less.
func TestOldEditor(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := open(t)
		e.start(`{}`)
		e.send("textDocument/didOpen", `{"textDocument":{"uri":"file:///app/a.js","version":1,"text":"bad"}}`)
		if got := e.read(); strings.Contains(got, "codeDescription") {
			t.Errorf("it doesn't know codeDescription: %s", got)
		}
		e.wants(e.ask("textDocument/codeAction", `{"textDocument":{"uri":"file:///app/a.js"},"range":{"start":{"line":0,"character":0},"end":{"line":0,"character":0}},"context":{}}`), `"result":[]`)
		e.close()
	})
}

func TestFastTyping(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := open(t)
		e.start(modern)
		e.send("textDocument/didOpen", `{"textDocument":{"uri":"file:///app/a.js","version":0,"text":""}}`)
		e.read()
		for i := 1; i <= 50; i++ {
			e.send("textDocument/didChange", fmt.Sprintf(`{"textDocument":{"uri":"file:///app/a.js","version":%d},"contentChanges":[{"text":"bad %d"}]}`, i, i))
			time.Sleep(100 * time.Millisecond)
		}
		start := time.Now()
		e.wants(e.read(), `"version":50`)
		if e.checks != 2 {
			t.Errorf("it checked %d times, want 2: when the file opened, and after the last change", e.checks)
		}
		if waited := time.Since(start); waited != 200*time.Millisecond {
			t.Errorf("it waited %v after the last change", waited+100*time.Millisecond)
		}
		// Somebody closes the file before the check: nothing more may come for it.
		e.send("textDocument/didChange", `{"textDocument":{"uri":"file:///app/a.js","version":51},"contentChanges":[{"text":"bad"}]}`)
		e.send("textDocument/didClose", `{"textDocument":{"uri":"file:///app/a.js"}}`)
		e.wants(e.read(), `"diagnostics":[]`)
		time.Sleep(time.Second)
		e.close()
		if e.checks != 2 {
			t.Errorf("it checked a closed file")
		}
	})
}

func TestPartOfTheText(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := open(t)
		e.start(modern)
		e.send("textDocument/didOpen", `{"textDocument":{"uri":"file:///app/a.js","version":1,"text":"one\n😀 two\nthree"}}`)
		e.read()
		e.send("textDocument/didChange", `{"textDocument":{"uri":"file:///app/a.js","version":2},"contentChanges":[`+
			`{"range":{"start":{"line":1,"character":3},"end":{"line":1,"character":6}},"text":"bad"},`+
			`{"range":{"start":{"line":0,"character":0},"end":{"line":1,"character":0}},"text":""}]}`)
		e.wants(e.read(), `"start":{"line":0,"character":3}`)
		e.close()
	})
}

func TestMistakes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := open(t)
		e.wants(e.ask("textDocument/hover", `{}`), `-32002`)
		e.send("textDocument/didOpen", `{"textDocument":{"uri":"file:///app/a.js","version":1,"text":"bad"}}`) // too early
		e.start(modern)
		e.raw("{")
		e.wants(e.read(), `-32700`, `"id":null`)
		e.wants(e.ask("initialize", `{}`), `-32600`)
		e.wants(e.ask("textDocument/rename", `{}`), `-32601`)
		e.wants(e.ask("textDocument/hover", `[]`), `-32602`)
		e.send("$/setTrace", `{"value":"off"}`)
		e.send("textDocument/didChange", `{"textDocument":{"uri":"file:///app/never-opened.js","version":2},"contentChanges":[{"text":"bad"}]}`)
		e.send("textDocument/didOpen", `{"textDocument":{"uri":"untitled:Untitled-1","version":1,"text":"bad"}}`) // no file, so no language
		e.wants(e.ask("textDocument/hover", `{"textDocument":{"uri":"file:///app/never-opened.js"},"position":{"line":0,"character":0}}`), `"result":null`)
		e.wants(e.ask("shutdown", "null"), `"result":null`)
		e.wants(e.ask("textDocument/hover", `{}`), `-32600`)
		e.send("exit", "null")
		if err := <-e.end; err != nil {
			t.Error(err)
		}
	})
	synctest.Test(t, func(t *testing.T) {
		e := open(t)
		e.start(modern)
		e.keys.Close() // the editor crashed
		if err := <-e.end; !errors.Is(err, ErrNoShutdown) {
			t.Errorf("got %v", err)
		}
	})
}

func TestRead(t *testing.T) {
	for in, want := range map[string]string{
		"Content-Length: 2\r\n\r\n{}": "{}",
		"content-length:2\r\nContent-Type: application/vscode-jsonrpc; charset=utf-8\r\n\r\n{}": "{}",
		"Content-Length: 5\r\n\r\n{}":               "ended too early",
		"Content-Length: -1\r\n\r\n{}":              "can't have the length",
		"Content-Length: 99999999999\r\n\r\n{}":     "can't have the length",
		"hello":                                     "isn't a message",
		strings.Repeat("a: b\r\n", 2000) + "\r\n{}": "isn't a message",
	} {
		data, err := read(bufio.NewReader(bytes.NewReader([]byte(in))))
		got := string(data)
		if err != nil {
			got = err.Error()
		}
		if !strings.Contains(got, want) {
			t.Errorf("%.40q: got %q, want %q", in, got, want)
		}
	}
}

func TestFilePath(t *testing.T) {
	for address, want := range map[string]string{
		"file:///home/ana/my%20app/a.js": "/home/ana/my app/a.js",
		"file:///c%3A/app/a.js":          "C:/app/a.js",
		"file:///C:/app/a.js":            "C:/app/a.js",
		"file://server/app/a.js":         "//server/app/a.js",
		"untitled:Untitled-1":            "",
		"git:/app/a.js?ref":              "",
		"%":                              "",
		"":                               "",
	} {
		if got := filePath(address); got != want {
			t.Errorf("%s: got %q, want %q", address, got, want)
		}
	}
}

func FuzzOffset(f *testing.F) {
	f.Add("one\n😀 two\r\nthree", 1, 3)
	f.Add("\xff\n", 0, 9)
	f.Fuzz(func(t *testing.T, text string, line, character int) {
		if line > 1000 || line < 0 {
			return
		}
		if at := offset(text, position{line, character}); at < 0 || at > len(text) {
			t.Errorf("%d is outside", at)
		}
	})
}
