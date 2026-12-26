package mcp

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func testServer() *Server {
	return &Server{
		Name: "test", Version: "1.2.3", Instructions: "Use echo.",
		Tools: []Tool{
			{Name: "echo", Title: "Echo", Description: "Says it back.", ReadOnly: true,
				Input: map[string]any{"type": "object"},
				Call: func(a json.RawMessage) Result {
					var in struct{ Say string }
					json.Unmarshal(a, &in)
					return Result{Text: in.Say, Structured: map[string]any{"said": in.Say}}
				}},
			{Name: "crash", Call: func(json.RawMessage) Result { panic("on purpose") }},
		},
	}
}

// talk sends messages, one per line, and returns the answers.
func talk(t *testing.T, messages ...string) []map[string]any {
	t.Helper()
	var out bytes.Buffer
	if err := testServer().Serve(strings.NewReader(strings.Join(messages, "\n")), &out); err != nil {
		t.Fatal(err)
	}
	var answers []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		if line == "" {
			continue
		}
		var a map[string]any
		if err := json.Unmarshal([]byte(line), &a); err != nil {
			t.Fatalf("not one JSON message per line: %q", line)
		}
		answers = append(answers, a)
	}
	return answers
}

func result(t *testing.T, answer map[string]any) map[string]any {
	t.Helper()
	r, ok := answer["result"].(map[string]any)
	if !ok {
		t.Fatalf("no result: %v", answer)
	}
	return r
}

func errorCode(answer map[string]any) float64 {
	e, _ := answer["error"].(map[string]any)
	code, _ := e["code"].(float64)
	return code
}

func TestOlderClients(t *testing.T) {
	answers := talk(t,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"c","version":"1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":"three","method":"tools/call","params":{"name":"echo","arguments":{"say":"hi"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"initialize","params":{"protocolVersion":"2099-01-01"}}`,
	)
	if len(answers) != 4 {
		t.Fatalf("a notification must get no answer, so 4 answers, not %d: %v", len(answers), answers)
	}
	init := result(t, answers[0])
	if init["protocolVersion"] != "2025-06-18" || init["instructions"] != "Use echo." || init["serverInfo"].(map[string]any)["version"] != "1.2.3" {
		t.Errorf("initialize: %v", init)
	}
	if _, ok := init["resultType"]; ok {
		t.Error("older clients don't know resultType")
	}
	tools := result(t, answers[1])["tools"].([]any)
	echo := tools[0].(map[string]any)
	if len(tools) != 2 || echo["name"] != "echo" || echo["annotations"].(map[string]any)["readOnlyHint"] != true {
		t.Errorf("tools/list: %v", tools)
	}
	if answers[2]["id"] != "three" {
		t.Errorf("the answer must have the id of the request: %v", answers[2])
	}
	call := result(t, answers[2])
	if call["isError"] != false || call["content"].([]any)[0].(map[string]any)["text"] != "hi" || call["structuredContent"].(map[string]any)["said"] != "hi" {
		t.Errorf("tools/call: %v", call)
	}
	if v := result(t, answers[3])["protocolVersion"]; v != "2025-11-25" {
		t.Errorf("an unknown version must get the newest one with a handshake, not %v", v)
	}
}

const meta = `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}`

func TestClientsWithoutHandshake(t *testing.T) {
	answers := talk(t,
		`{"jsonrpc":"2.0","id":1,"method":"server/discover","params":{`+meta+`}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{`+meta+`}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"echo","arguments":{"say":"hi"},`+meta+`}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2030-01-01"}}}`,
	)
	discover := result(t, answers[0])
	versions, _ := discover["supportedVersions"].([]any)
	if len(versions) == 0 || versions[0] != "2026-07-28" || discover["resultType"] != "complete" || discover["cacheScope"] != "public" {
		t.Errorf("server/discover: %v", discover)
	}
	if discover["_meta"].(map[string]any)["io.modelcontextprotocol/serverInfo"].(map[string]any)["name"] != "test" {
		t.Errorf("each answer names the server: %v", discover)
	}
	if list := result(t, answers[1]); list["resultType"] != "complete" || list["ttlMs"] == nil {
		t.Errorf("tools/list: %v", list)
	}
	if call := result(t, answers[2]); call["resultType"] != "complete" || call["isError"] != false {
		t.Errorf("tools/call: %v", call)
	}
	if errorCode(answers[3]) != wrongVersion {
		t.Errorf("an unknown version must get error %d: %v", wrongVersion, answers[3])
	}
	data := answers[3]["error"].(map[string]any)["data"].(map[string]any)
	if data["requested"] != "2030-01-01" || len(data["supported"].([]any)) == 0 {
		t.Errorf("the error must say which versions work: %v", data)
	}
}

func TestMistakes(t *testing.T) {
	answers := talk(t,
		`this isn't JSON`,
		`{"jsonrpc":"2.0","id":1,"method":"resources/list"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"nope"}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"crash"}}`,
		`{"jsonrpc":"1.0","id":4,"method":"ping"}`,
		`{"jsonrpc":"2.0","id":5,"method":"ping"}`,
		`{"jsonrpc":"2.0","id":6,"result":{}}`,
	)
	if len(answers) != 6 {
		t.Fatalf("an answer from the client needs no answer, so 6, not %d: %v", len(answers), answers)
	}
	if errorCode(answers[0]) != parseError || answers[0]["id"] != nil {
		t.Errorf("not JSON: %v", answers[0])
	}
	if errorCode(answers[1]) != methodNotFound {
		t.Errorf("unknown method: %v", answers[1])
	}
	if errorCode(answers[2]) != invalidParams {
		t.Errorf("unknown tool: %v", answers[2])
	}
	crash := result(t, answers[3])
	if crash["isError"] != true || !strings.Contains(crash["content"].([]any)[0].(map[string]any)["text"].(string), "crashed") {
		t.Errorf("a tool that crashes must become an error, and the server must go on: %v", crash)
	}
	if errorCode(answers[4]) != invalidRequest {
		t.Errorf("wrong jsonrpc: %v", answers[4])
	}
	if _, ok := answers[5]["result"]; !ok {
		t.Errorf("ping: %v", answers[5])
	}
}

func TestLongMessage(t *testing.T) {
	long := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"echo","arguments":{"say":"` + strings.Repeat("a", maxMessage) + `"}}}`
	answers := talk(t, long, `{"jsonrpc":"2.0","id":2,"method":"ping"}`)
	if len(answers) != 2 || errorCode(answers[0]) != parseError || answers[1]["id"] != float64(2) {
		t.Errorf("a message that is too long must get an error, and the next one an answer: %v", answers)
	}
}
