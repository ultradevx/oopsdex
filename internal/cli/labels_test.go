package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ultradevx/oopsdex/internal/cause"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

// labeledHandbook has one error and one check with two steps each. A test ran step 2 of the error,
// and nothing ran for the check.
func labeledHandbook() fstest.MapFS {
	logs, err := os.ReadFile("../../" + cause.File) // the MCP server needs it
	if err != nil {
		panic(err)
	}
	const fix = "1. Ask somebody:\n   - a friend\n   - a teacher\n2. Install it:\n   `npm install flux`\n\nGood luck.\n"
	return fstest.MapFS{
		"handbook/errors/js/flux.md": {Data: []byte("---\ntitle: The flux is empty\nmatch: 'flux is empty'\nexample: 'Error: flux is empty'\nlinks: https://example.com/\n---\n" +
			"## Cause\nNobody filled it.\n## Fix\n" + fix)},
		"handbook/security/js/flux.md": {Data: []byte("---\ntitle: The flux is open\nfiles: '*.js'\nmatch: 'openFlux\\('\nunsafe: 'openFlux(1)'\nsafe: 'closeFlux(1)'\n---\n" +
			"## Risk\nAnybody can drink it.\n## Fix\n1. Close it: `closeFlux(1)`\n2. Ask.\n")},
		"handbook/services/flux.md": {Data: []byte("---\ntitle: Flux\nhosts: 'flux.example.com'\nabout: fills it\nlinks: https://flux.example.com/\n---\n")},
		cause.File:                  {Data: logs},
		handbook.TestsFile: {Data: []byte(`{"js/flux": [{"steps": [2], "date": "2026-12-30", "with": ["Node.js 22.24.0", "flux 2.0.1"], "mark": "` +
			handbook.Mark("2. Install it:\n   `npm install flux`") + `",
			"row": {"program": "Node.js", "works": ["20.11.0", "22.24.0"], "fails": ["21.1.0"]}}]}`)},
	}
}

// runLabeled runs the program with labeledHandbook.
func runLabeled(stdin string, args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	app := App{Handbook: labeledHandbook(), Stdin: strings.NewReader(stdin), Stdout: &out, Stderr: &errOut}
	code = app.Run(args)
	return code, out.String(), errOut.String()
}

// What people read about the two fixes.
const (
	labeledError = "     1. Ask somebody:\n        - a friend\n        - a teacher\n\n        ○ Not tested yet\n" +
		"     2. Install it:\n        `npm install flux`\n        ✓ Fixed it on Linux on 30 Dec 2026, with Node.js 22.24.0, flux 2.0.1\n" +
		"        ✓ Works with Node.js 20.11.0 and 22.24.0. ✗ Doesn't work with 21.1.0.\n\n     Good luck.\n"
	labeledCheck = "     1. Close it: `closeFlux(1)`\n     2. Ask.\n\n     ○ Not tested on a real app yet\n"
)

func TestLabels(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "app.js", "openFlux(1)\n")
	writeFile(t, dir, "app.log", "Error: flux is empty\n")
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"explain", dir + "/app.log"}, labeledError},
		{[]string{"show", "js/flux"}, labeledError},
		{[]string{"check", "--no-cache", dir}, labeledCheck},
		{[]string{"show", "security/js/flux"}, labeledCheck},
	} {
		_, out, errOut := runLabeled("", tt.args...)
		// The same lines, but next to the name of the part.
		want := "  Fix:   " + strings.TrimPrefix(strings.ReplaceAll("\n"+tt.want, "\n     ", "\n         "), "\n         ")
		if !strings.Contains(out, want) {
			t.Errorf("%q should have the text\n%s\nbut it says\n%s%s", tt.args, want, out, errOut)
		}
		for _, line := range strings.Split(out, "\n") {
			if strings.HasSuffix(line, " ") {
				t.Errorf("%q has spaces at the end of %q", tt.args, line)
			}
		}
	}
}

// TestLabelsJSON looks at every field of tests, because the VS Code extension reads them.
func TestLabelsJSON(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "app.js", "openFlux(1)\n")
	const ran = `[{"steps":[2],"date":"2026-12-30","with":["Node.js 22.24.0","flux 2.0.1"],"row":{"program":"Node.js","works":["20.11.0","22.24.0"],"fails":["21.1.0"]}}]`
	for _, tt := range []struct {
		stdin string
		args  []string
		tests string // "" if there must be no field
	}{
		{"Error: flux is empty\n", []string{"explain", "--json"}, ran},
		{"", []string{"show", "--json", "js/flux"}, ran},
		{"", []string{"check", "--no-cache", "--json", dir}, "[]"},
		{"", []string{"show", "--json", "security/js/flux"}, "[]"},
		{"", []string{"show", "--json", "services/flux"}, ""},
		{"", []string{"list", "--json", "js"}, ""},
	} {
		_, out, errOut := runLabeled(tt.stdin, tt.args...)
		if strings.HasPrefix(out, "{") {
			out = "[" + out + "]"
		}
		var list []struct {
			Fix   string
			Tests json.RawMessage
		}
		if err := json.Unmarshal([]byte(out), &list); err != nil || len(list) == 0 {
			t.Errorf("%q: %v\n%s%s", tt.args, err, out, errOut)
			continue
		}
		var tests bytes.Buffer
		if len(list[0].Tests) > 0 {
			json.Compact(&tests, list[0].Tests)
		}
		if tests.String() != tt.tests {
			t.Errorf("%q has the tests %s, want %s", tt.args, tests.String(), tt.tests)
		}
		if strings.Contains(list[0].Fix, handbook.Ran) || strings.Contains(list[0].Fix, handbook.NotRan) {
			t.Errorf("%q: the fix must stay as it is in the handbook, because programs read it: %s", tt.args, list[0].Fix)
		}
	}

	if _, out, _ := runLabeled("", "check", "--no-cache", "--sarif", dir); strings.Contains(out, "Not tested") {
		t.Errorf("SARIF has a label:\n%s", out)
	}
}

func TestLabelsMCP(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "app.js", "openFlux(1)\n")
	for _, tt := range []struct {
		tool, arguments, list, text string
		tests                       int
	}{
		{"explain_error", `{"text":"Error: flux is empty"}`, "findings", labeledError, 1},
		{"get_entry", `{"id":"js/flux"}`, "", labeledError, 1},
		{"check_project", `{}`, "problems", labeledCheck, 0},
	} {
		_, out, errOut := runLabeled(fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":%q,"arguments":%s,"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"}}}`+"\n",
			tt.tool, tt.arguments), "mcp", dir)
		var answer struct {
			Result struct {
				Content           []struct{ Text string }
				StructuredContent map[string]any
			}
		}
		if err := json.Unmarshal([]byte(out), &answer); err != nil || len(answer.Result.Content) == 0 {
			t.Errorf("%s: %v\n%s%s", tt.tool, err, out, errOut)
			continue
		}
		if text := answer.Result.Content[0].Text + "\n"; !strings.Contains(text, tt.text) {
			t.Errorf("%s should have the text\n%s\nbut it says\n%s", tt.tool, tt.text, text)
		}
		entry := answer.Result.StructuredContent
		if tt.list != "" {
			entry = entry[tt.list].([]any)[0].(map[string]any)
		}
		if tests, ok := entry["tests"].([]any); !ok || len(tests) != tt.tests {
			t.Errorf("%s has the tests %v, want %d", tt.tool, entry["tests"], tt.tests)
		}
	}
	for _, sign := range []string{handbook.Ran, handbook.NotRan} {
		if !strings.Contains(mcpInstructions, sign) {
			t.Errorf("the instructions don't say what %s means", sign)
		}
	}
}

// AI tools get the same layout as from mcp.oopsdex.com, see bot/mcp.js. So it doesn't change with the one for people.
func TestMCPTexts(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "app.js", "a()\nopenFlux(1)\n")
	for _, tt := range []struct{ tool, arguments, want string }{
		{"explain_error", `{"text":"Error: flux is empty"}`, "❌ The flux is empty\n   flux is empty\n   (line 1)\n\n   Cause:\n     Nobody filled it.\n\n   Fix:\n" + labeledError +
			"\n   More:\n     https://example.com/"},
		{"get_entry", `{"id":"js/flux"}`, "The flux is empty\n(js/flux)\n\n   Example: Error: flux is empty\n\n   Cause:\n     Nobody filled it.\n\n   Fix:\n" + labeledError +
			"\n   More:\n     https://example.com/"},
		{"get_entry", `{"id":"security/js/flux"}`, "The flux is open\n(security/js/flux)\n\n   Unsafe: openFlux(1)\n   Safe:   closeFlux(1)\n\n   Risk:\n     Anybody can drink it.\n\n   Fix:\n" +
			strings.TrimSuffix(labeledCheck, "\n")},
		{"check_project", `{}`, "Read 1 code file. Tests and installed packages are left out.\n\n⚠️  Possible problem: The flux is open\n   app.js:2\n     openFlux(1)\n\n" +
			"   Risk:\n     Anybody can drink it.\n\n   Fix:\n" + labeledCheck + "\n1 possible problem in 1 place:\n\n     1  The flux is open\n\n" +
			"Oopsdex reads most code line by line, so some of them can be fine. Look at each one.\nTo hide one that is fine, add this comment to its line: oopsdex:ignore and the reason"},
	} {
		_, out, errOut := runLabeled(fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":%q,"arguments":%s,"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"}}}`+"\n",
			tt.tool, tt.arguments), "mcp", dir)
		var answer struct {
			Result struct{ Content []struct{ Text string } }
		}
		if err := json.Unmarshal([]byte(out), &answer); err != nil || len(answer.Result.Content) == 0 || answer.Result.Content[0].Text != tt.want {
			t.Errorf("%s %s: %v %s\ngot  %q\nwant %q", tt.tool, tt.arguments, err, errOut, answer.Result.Content, tt.want)
		}
	}
}

func TestMCPServiceAndChange(t *testing.T) {
	var out strings.Builder
	mcpService(&out, &handbook.Service{ID: "services/flux", Title: "Flux", About: "sends emails", Hosts: []string{"flux.example", "*.flux.example"}, Warning: "Look twice.", Shared: true, Links: []string{"https://flux.example/docs"}})
	if want := "Flux\n(services/flux)\n\n   For:       sends emails\n   Addresses: flux.example, *.flux.example\n\n   ⚠️  Look twice.\n\n   Anybody can get an address or an account there.\n\n   More:\n     https://flux.example/docs\n"; out.String() != want {
		t.Errorf("a service:\n%s\nwant\n%s", out.String(), want)
	}
	out.Reset()
	mcpChange(&out, &handbook.Change{ID: "updates/js/flux-2/quiet", Title: "Flux is quiet", Old: "Flux 1", New: "Flux 2", Hits: []string{"a new app", "an old app"}, Happens: "Nothing.", Example: "```js\nflux()\n```", Why: "Nobody knows.", Fix: "Ask.", Links: []string{"https://flux.example/2"}})
	if want := "Flux is quiet\n(updates/js/flux-2/quiet)\n\n   From Flux 1 to Flux 2, without an error. It can happen in a new app, an old app.\n\n   What happens:\n     Nothing.\n\n   Example:\n     flux()\n\n   Why it changed:\n     Nobody knows.\n\n   Fix:\n     Ask."; !strings.HasPrefix(out.String(), want) || !strings.HasSuffix(out.String(), "\n\n   More:\n     https://flux.example/2\n") {
		t.Errorf("a silent change:\n%s\nwant\n%s", out.String(), want)
	}
}

func TestLabelsLSP(t *testing.T) {
	var in strings.Builder
	for _, text := range []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"capabilities":{}}}`,
		`{"jsonrpc":"2.0","method":"textDocument/didOpen","params":{"textDocument":{"uri":"file:///shop/app.js","languageId":"javascript","version":1,"text":"openFlux(1)\n"}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"textDocument/hover","params":{"textDocument":{"uri":"file:///shop/app.js"},"position":{"line":0,"character":1}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"shutdown"}`,
		`{"jsonrpc":"2.0","method":"exit"}`,
	} {
		fmt.Fprintf(&in, "Content-Length: %d\r\n\r\n%s", len(text), text)
	}
	_, out, errOut := runLabeled(in.String(), "lsp")
	if want := `1. Close it: ` + "`closeFlux(1)`" + `\n2. Ask.\n\n○ Not tested on a real app yet\n\n[More about it]`; !strings.Contains(out, want) {
		t.Errorf("the hover has no %s:\n%s%s", want, out, errOut)
	}
}
