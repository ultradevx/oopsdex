package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/check"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/lsp"
	"github.com/ultradevx/oopsdex/internal/project"
)

func handbookChecks(t *testing.T) []handbook.Check {
	t.Helper()
	checks, err := handbook.LoadChecks(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	return checks
}

// apply does what an editor does with an edit. The tests use no other signs than ASCII here.
func apply(text string, e lsp.Edit) string {
	lines := strings.SplitAfter(text, "\n")
	lines[e.Line] = lines[e.Line][:e.Start] + e.Text + lines[e.Line][e.End:]
	return strings.Join(lines, "")
}

// The whole way: an editor opens a file, and the text differs from the one on the disk.
func TestLSP(t *testing.T) {
	root := t.TempDir()
	for name, text := range map[string]string{"app.js": "", ".gitignore": "secret.js\n"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	address := "file://" + filepath.ToSlash(root)
	if !strings.HasPrefix(filepath.ToSlash(root), "/") {
		address = "file:///" + filepath.ToSlash(root)
	}
	var in strings.Builder
	send := func(text string) { fmt.Fprintf(&in, "Content-Length: %d\r\n\r\n%s", len(text), text) }
	doc := func(name, text string) {
		data, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": "textDocument/didOpen", "params": map[string]any{
			"textDocument": map[string]any{"uri": address + "/" + name, "languageId": "javascript", "version": 1, "text": text}}})
		send(string(data))
	}
	key := `const key = "sk_` + `live_51H8xYzAbCdEfGhIjKlMnOpQr";`
	send(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"rootUri":"` + address + `","capabilities":{"textDocument":{"codeAction":{"codeActionLiteralSupport":{}}}}}}`)
	doc("app.js", "const id = req.query.id;\n\tdb.query(\"SELECT * FROM users WHERE id=\" + req.query.id);\n")
	doc("node_modules/x/app.js", "db.query(\"SELECT * FROM users WHERE id=\" + req.query.id);\n")
	doc("secret.js", key)
	doc("open.js", key)
	send(`{"jsonrpc":"2.0","id":2,"method":"textDocument/codeAction","params":{"textDocument":{"uri":"` + address + `/app.js"},"range":{"start":{"line":1,"character":3},"end":{"line":1,"character":3}},"context":{"diagnostics":[]}}}`)
	send(`{"jsonrpc":"2.0","id":3,"method":"shutdown"}`)
	send(`{"jsonrpc":"2.0","method":"exit"}`)

	var out, errOut strings.Builder
	app := App{Handbook: os.DirFS("../.."), Stdin: strings.NewReader(in.String()), Stdout: &out, Stderr: &errOut}
	if code := app.Run([]string{"lsp", "--stdio"}); code != exitOK || errOut.String() != "" {
		t.Fatalf("exit code %d: %s", code, errOut.String())
	}
	answers := strings.Split(out.String(), "Content-Length: ")[1:]
	if len(answers) != 7 {
		t.Fatalf("got %d messages, want 7:\n%s", len(answers), out.String())
	}
	for i, want := range []string{
		`"serverInfo"`,
		`security/js/node/sql-injection`,
		`"diagnostics":[]`,
		`"diagnostics":[]`,
		`security/secrets/`,
		`// oopsdex:ignore`,
		`"result":null`,
	} {
		if !strings.Contains(answers[i], want) {
			t.Errorf("message %d should have %s:\n%s", i, want, answers[i])
		}
	}
	if !strings.Contains(answers[1], `"start":{"line":1,"character":1}`) {
		t.Errorf("the place is wrong:\n%s", answers[1])
	}
	if strings.Contains(out.String(), "sk_"+"live") {
		t.Error("it repeats the key")
	}
}

// Every change that the editor offers must solve the problem, with every check in the handbook.
func TestLSPActions(t *testing.T) {
	checks := handbookChecks(t)
	l := language{checks: checks, ignored: map[string]*project.Ignored{}}
	offered, total := 0, 0
	for i := range checks {
		c := &checks[i]
		name := strings.NewReplacer("*", "name", "?", "x").Replace(c.Files[0])
		if !c.Reads(name) || !project.IsOwn(name, nil) {
			continue
		}
		for _, unsafe := range c.Unsafe {
			text := "\n" + unsafe + "\n\n"
			if path.Ext(name) == ".php" {
				text = "<?php\n" + unsafe + "\n\n"
			}
			total++
			for _, a := range l.actions("/app/"+name, []string{"/app"}, []byte(text), 1, 1) {
				left := check.Text(name, []byte(apply(text, a.Edit)), checks)
				for _, m := range left {
					if m.Check.ID == a.Problem.ID {
						t.Errorf("%s: %q doesn't solve %q: %q", c.ID, a.Title, unsafe, apply(text, a.Edit))
					}
				}
				if strings.Contains(a.Edit.Text, "oopsdex:ignore") {
					offered++
				}
			}
		}
	}
	t.Logf("%d of %d examples can get the comment", offered, total)
	if offered*10 < total*8 {
		t.Errorf("only %d of %d examples can get the comment", offered, total)
	}
}

// TestLSPActionsOfManyLines: somebody selects several lines, or the whole file.
func TestLSPActionsOfManyLines(t *testing.T) {
	const bad = "db.query(\"SELECT * FROM users WHERE id=\" + req.query.id);\n"
	l := language{checks: handbookChecks(t)}
	text := []byte(bad + "ok();\n" + bad + bad)
	for _, tt := range []struct {
		first, last int
		want        []int
	}{{0, 0, []int{0}}, {1, 1, nil}, {1, 2, []int{2}}, {0, 3, []int{0, 2, 3}}, {3, 1, nil}} {
		var got []int
		for _, a := range l.actions("/app/a.js", []string{"/app"}, text, tt.first, tt.last) {
			got = append(got, a.Edit.Line)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("lines %d to %d: got changes in %v, want %v", tt.first, tt.last, got, tt.want)
		}
	}
}
