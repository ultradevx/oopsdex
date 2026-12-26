// Package mcp is a small server for the Model Context Protocol (MCP), so that AI tools like
// Claude Code, Cursor or VS Code can call the tools of a program. It speaks the protocol over
// standard input and output: one JSON message per line.
//
// It knows two kinds of clients. Since version 2026-07-28, each request names its version in
// _meta, and there is no handshake. Older clients start with "initialize". The server answers
// both, so that it works with every current AI tool.
package mcp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
)

// Versions are the protocol versions that the server speaks, the newest first.
var Versions = []string{"2026-07-28", "2025-11-25", "2025-06-18", "2025-03-26"}

// stateless is the first version without a handshake. Every request names its version.
const stateless = "2026-07-28"

const (
	versionKey     = "io.modelcontextprotocol/protocolVersion"
	serverInfoKey  = "io.modelcontextprotocol/serverInfo"
	maxMessage     = 16 << 20 // bytes. A log that somebody pastes can be long, but not endless
	cacheTools     = 3600000  // milliseconds that a client may keep the list of tools
	parseError     = -32700
	invalidRequest = -32600
	methodNotFound = -32601
	invalidParams  = -32602
	wrongVersion   = -32022
)

// Tool is one thing that an AI tool can ask the server to do.
type Tool struct {
	Name        string
	Title       string
	Description string         // what it does and when to use it. The AI reads this
	Input       map[string]any // the JSON Schema of the arguments
	ReadOnly    bool           // it changes nothing, so a client may run it without asking
	OpenWorld   bool           // it talks to the internet
	Call        func(arguments json.RawMessage) Result
}

// Result is the answer of a tool.
type Result struct {
	Text       string // for the AI to read
	Structured any    // the same as data, or nil
	Error      bool   // the tool couldn't do it. Text says why
}

// Failed is a Result that says what went wrong.
func Failed(format string, a ...any) Result {
	return Result{Text: fmt.Sprintf(format, a...), Error: true}
}

// Server answers the requests of one client.
type Server struct {
	Name         string
	Version      string
	Instructions string // tells the AI when to use which tool
	Tools        []Tool
}

type message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// Serve answers each message from in on out, until in ends.
func (s *Server) Serve(in io.Reader, out io.Writer) error {
	r := bufio.NewReaderSize(in, 64<<10)
	w := bufio.NewWriter(out)
	for {
		line, err := readLine(r)
		if len(bytes.TrimSpace(line)) > 0 {
			if reply := s.answer(line); reply != nil {
				w.Write(reply)
				w.WriteByte('\n')
				if err := w.Flush(); err != nil {
					return err
				}
			}
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// readLine reads one message. A line that is too long is skipped, and answered as an error.
func readLine(r *bufio.Reader) ([]byte, error) {
	var line []byte
	for {
		part, err := r.ReadSlice('\n')
		if len(line)+len(part) > maxMessage {
			for errors.Is(err, bufio.ErrBufferFull) {
				_, err = r.ReadSlice('\n')
			}
			return []byte("too long"), err // not JSON, so it gets a parse error
		}
		line = append(line, part...)
		if !errors.Is(err, bufio.ErrBufferFull) {
			return line, err
		}
	}
}

// answer returns the reply to one message, or nil if it needs none.
func (s *Server) answer(line []byte) []byte {
	var m message
	if err := json.Unmarshal(line, &m); err != nil {
		return reply(nil, nil, &rpcError{Code: parseError, Message: "This isn't a JSON-RPC message."})
	}
	if len(m.ID) == 0 || m.Method == "" {
		return nil // a notification, like notifications/initialized, or an answer to nothing we asked
	}
	if m.JSONRPC != "2.0" {
		return reply(m.ID, nil, &rpcError{Code: invalidRequest, Message: `"jsonrpc" must be "2.0".`})
	}

	var params struct {
		Meta map[string]any `json:"_meta"`
	}
	json.Unmarshal(m.Params, &params)
	version, _ := params.Meta[versionKey].(string)
	if version != "" && !slices.Contains(Versions, version) {
		return reply(m.ID, nil, &rpcError{Code: wrongVersion, Message: "Unsupported protocol version " + version + ".",
			Data: map[string]any{"supported": Versions, "requested": version}})
	}
	modern := version != "" && version >= stateless

	result, failure := s.call(m, modern)
	if failure != nil {
		return reply(m.ID, nil, failure)
	}
	if modern {
		result["resultType"] = "complete"
		result["_meta"] = map[string]any{serverInfoKey: s.info()}
	}
	return reply(m.ID, result, nil)
}

func (s *Server) call(m message, modern bool) (map[string]any, *rpcError) {
	capabilities := map[string]any{"tools": map[string]any{}}
	switch m.Method {
	case "initialize": // only older clients
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		json.Unmarshal(m.Params, &p)
		version := Versions[1] // the newest one with a handshake
		if slices.Contains(Versions[1:], p.ProtocolVersion) {
			version = p.ProtocolVersion
		}
		result := map[string]any{"protocolVersion": version, "capabilities": capabilities, "serverInfo": s.info()}
		if s.Instructions != "" {
			result["instructions"] = s.Instructions
		}
		return result, nil

	case "server/discover":
		result := map[string]any{"supportedVersions": Versions, "capabilities": capabilities,
			"ttlMs": cacheTools, "cacheScope": "public"}
		if s.Instructions != "" {
			result["instructions"] = s.Instructions
		}
		return result, nil

	case "ping":
		return map[string]any{}, nil

	case "tools/list":
		tools := []map[string]any{}
		for _, t := range s.Tools {
			tools = append(tools, map[string]any{
				"name": t.Name, "title": t.Title, "description": t.Description, "inputSchema": t.Input,
				"annotations": map[string]any{"title": t.Title, "readOnlyHint": t.ReadOnly, "openWorldHint": t.OpenWorld},
			})
		}
		result := map[string]any{"tools": tools}
		if modern {
			result["ttlMs"], result["cacheScope"] = cacheTools, "public"
		}
		return result, nil

	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil || p.Name == "" {
			return nil, &rpcError{Code: invalidParams, Message: "tools/call needs the name of a tool."}
		}
		i := slices.IndexFunc(s.Tools, func(t Tool) bool { return t.Name == p.Name })
		if i < 0 {
			return nil, &rpcError{Code: invalidParams, Message: "There is no tool called " + p.Name + "."}
		}
		if len(p.Arguments) == 0 || string(p.Arguments) == "null" {
			p.Arguments = json.RawMessage("{}")
		}
		r := run(s.Tools[i], p.Arguments)
		result := map[string]any{"content": []map[string]any{{"type": "text", "text": r.Text}}, "isError": r.Error}
		if r.Structured != nil {
			result["structuredContent"] = r.Structured
		}
		return result, nil
	}
	return nil, &rpcError{Code: methodNotFound, Message: "This server doesn't know the method " + m.Method + "."}
}

// run calls a tool. A tool that crashes becomes an error that the AI can read, and the server
// keeps running.
func run(t Tool, arguments json.RawMessage) (r Result) {
	defer func() {
		if p := recover(); p != nil {
			r = Failed("The tool %s crashed: %v. Please tell us: https://github.com/ultradevx/oopsdex/issues", t.Name, p)
		}
	}()
	return t.Call(arguments)
}

func (s *Server) info() map[string]any {
	return map[string]any{"name": s.Name, "version": s.Version}
}

func reply(id json.RawMessage, result map[string]any, failure *rpcError) []byte {
	if id == nil {
		id = json.RawMessage("null")
	}
	m := map[string]any{"jsonrpc": "2.0", "id": id}
	if failure != nil {
		m["error"] = failure
	} else {
		m["result"] = result
	}
	data, err := json.Marshal(m)
	if err != nil { // a result that can't be JSON is a mistake in a tool
		data, _ = json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id,
			"error": rpcError{Code: -32603, Message: "The answer couldn't be written as JSON: " + err.Error()}})
	}
	return data
}
