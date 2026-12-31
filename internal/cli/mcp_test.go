package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/packages"
)

// repo is the main folder of Oopsdex. The tests below change the current folder.
var repo, _ = filepath.Abs("../..")

// callTool runs "oopsdex mcp" in folder, like an AI tool does, and calls one tool.
func callTool(t *testing.T, folder, tool string, arguments any) (text string, structured map[string]any, isError bool) {
	t.Helper()
	return callToolWith(t, packages.Sources{}, folder, tool, arguments)
}

// callToolWith also says where check_packages asks.
func callToolWith(t *testing.T, sources packages.Sources, folder, tool string, arguments any) (text string, structured map[string]any, isError bool) {
	t.Helper()
	t.Chdir(folder)
	args, _ := json.Marshal(arguments)
	in := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25"}}` + "\n" +
		fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":%q,"arguments":%s}}`, tool, args) + "\n"
	var out, errOut bytes.Buffer
	app := App{Handbook: os.DirFS(repo), Advisories: sources, Stdin: strings.NewReader(in), Stdout: &out, Stderr: &errOut}
	if code := app.Run([]string{"mcp"}); code != exitOK {
		t.Fatalf("exit code %d: %s", code, errOut.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	var answer struct {
		Result struct {
			Content    []struct{ Text string }
			Structured map[string]any `json:"structuredContent"`
			IsError    bool
		}
		Error any
	}
	if len(lines) != 2 || json.Unmarshal([]byte(lines[1]), &answer) != nil || answer.Error != nil {
		t.Fatalf("not the answer of a tool:\n%s", out.String())
	}
	return answer.Result.Content[0].Text, answer.Result.Structured, answer.Result.IsError
}

func TestMCPExplain(t *testing.T) {
	dir := t.TempDir()
	text, data, failed := callTool(t, dir, "explain_error", map[string]string{"text": "npm error code ERESOLVE\nnpm error ERESOLVE unable to resolve dependency tree"})
	findings, _ := data["findings"].([]any)
	if failed || data["found"] != true || len(findings) != 1 || !strings.Contains(text, "❌ npm packages need different versions") {
		t.Fatalf("explain_error didn't find ERESOLVE:\n%s\n%v", text, data)
	}
	first := findings[0].(map[string]any)
	if first["id"] != "js/npm/eresolve" || first["page"] != website+"errors/js/npm/eresolve/" || first["fix"] == "" {
		t.Errorf("the finding needs the ID, the fix and the page: %v", first)
	}

	// A log in the project
	os.MkdirAll(filepath.Join(dir, "storage", "logs"), 0o755)
	os.WriteFile(filepath.Join(dir, "storage", "logs", "laravel.log"), []byte("[2026-12-26 11:04:05] local.ERROR: SQLSTATE[HY000] [2002] Connection refused\n"), 0o644)
	text, data, failed = callTool(t, dir, "explain_error", map[string]string{"file": "storage/logs/laravel.log"})
	if failed || data["found"] != true || !strings.Contains(text, "Laravel can't reach the database server") {
		t.Errorf("explain_error didn't read the log:\n%s", text)
	}

	// Nothing known: a clear answer, not a guess
	text, data, failed = callTool(t, dir, "explain_error", map[string]string{"text": "Error: the flux capacitor is out of plutonium"})
	if failed || data["found"] != false || strings.Contains(text, "❌") {
		t.Errorf("an unknown error must say so:\n%s\n%v", text, data)
	}
}

func TestMCPOnlyReadsTheProject(t *testing.T) {
	parent := t.TempDir()
	project := filepath.Join(parent, "shop")
	os.Mkdir(project, 0o755)
	os.WriteFile(filepath.Join(parent, "secret.log"), []byte("npm error code ERESOLVE\n"), 0o644)
	files := []string{"../secret.log", filepath.Join(parent, "secret.log")}
	// Windows only lets administrators and developers make links.
	if err := os.Symlink(filepath.Join(parent, "secret.log"), filepath.Join(project, "link.log")); err == nil {
		files = append(files, "link.log")
	} else if runtime.GOOS != "windows" {
		t.Fatal(err)
	}
	for _, file := range files {
		text, _, failed := callTool(t, project, "explain_error", map[string]string{"file": file})
		if !failed || !strings.Contains(text, "only reads files in") {
			t.Errorf("%s is outside the project, so the tool must refuse it: %s", file, text)
		}
	}
	text, _, failed := callTool(t, project, "check_project", map[string]string{"path": ".."})
	if !failed || !strings.Contains(text, "only reads files in") {
		t.Errorf("check_project must not read the folder above: %s", text)
	}
}

// TestMCPReadsNoPipe has a pipe in the project, from which text comes. In a real one, nothing
// may ever come, and then the server would hang.
func TestMCPReadsNoPipe(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs mkfifo")
	}
	dir := t.TempDir()
	pipe := filepath.Join(dir, "error.log")
	if out, err := exec.Command("mkfifo", pipe).CombinedOutput(); err != nil {
		t.Skipf("this system has no mkfifo: %v %s", err, out)
	}
	go func() {
		for {
			f, err := os.OpenFile(pipe, os.O_WRONLY, 0) // waits for a reader
			if err != nil {
				return
			}
			f.WriteString("npm error code ERESOLVE\n")
			f.Close()
		}
	}()
	for _, tool := range []string{"explain_error", "find_cause", "redact"} {
		if text, _, failed := callTool(t, dir, tool, map[string]string{"file": "error.log"}); !failed || !strings.Contains(text, "isn't a normal file") {
			t.Errorf("%s has read a pipe:\n%s", tool, text)
		}
	}
}

func TestMCPSearchAndGet(t *testing.T) {
	dir := t.TempDir()
	text, data, failed := callTool(t, dir, "search_handbook", map[string]string{"query": "laravel csrf"})
	results, _ := data["results"].([]any)
	if failed || len(results) == 0 || results[0].(map[string]any)["id"] != "php/laravel/csrf-token-mismatch" {
		t.Fatalf("search_handbook didn't find the CSRF error first:\n%s", text)
	}
	text, data, failed = callTool(t, dir, "search_handbook", map[string]string{"query": "sql injection"})
	if failed || !strings.Contains(text, "(security)") {
		t.Errorf("search_handbook must find security checks too:\n%s", text)
	}

	text, data, failed = callTool(t, dir, "get_entry", map[string]string{"id": "csrf-token-mismatch"})
	if failed || data["kind"] != "error" || data["fix"] == "" || data["page"] != website+"errors/php/laravel/csrf-token-mismatch/" || !strings.Contains(text, "Fix:") {
		t.Errorf("get_entry: %s\n%v", text, data)
	}
	text, _, failed = callTool(t, dir, "get_entry", map[string]string{"id": "nope-nope"})
	if !failed || !strings.Contains(text, "search_handbook") {
		t.Errorf("an unknown ID must point to search_handbook: %s", text)
	}
}

func TestMCPCheck(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "orders.js"), []byte("db.query(\"SELECT * FROM orders WHERE id=\" + req.query.id);\n"), 0o644)
	text, data, failed := callTool(t, dir, "check_project", map[string]any{})
	problems, _ := data["problems"].([]any)
	if failed || len(problems) != 1 || !strings.Contains(text, "SQL query") {
		t.Fatalf("check_project didn't find the SQL injection:\n%s\n%v", text, data)
	}
	if p := problems[0].(map[string]any); p["file"] != "orders.js" || p["line"] != float64(1) || p["page"] == nil {
		t.Errorf("a problem needs the file, the line and the page: %v", p)
	}

	empty := t.TempDir()
	if text, _, failed := callTool(t, empty, "check_project", map[string]any{}); !failed || !strings.Contains(text, "no code") {
		t.Errorf("an empty folder must not look like secure code: %s", text)
	}
}

func TestMCPPackages(t *testing.T) {
	asked := 0
	sources := fakeOSV(t, &asked)
	dir := projectWith(t, map[string]string{"package-lock.json": npmLock("lodash 4.17.15", "fine 1.0.0")})
	text, data, failed := callToolWith(t, sources, dir, "check_packages", map[string]any{})
	problems, _ := data["problems"].([]any)
	if failed || len(problems) != 1 || data["packages"] != float64(2) || !strings.Contains(text, "npm update lodash") {
		t.Fatalf("check_packages didn't find the problem of lodash:\n%s\n%v", text, data)
	}
	if p := problems[0].(map[string]any); p["package"] != "lodash" || p["update_to"] != "4.17.21" || p["severity"] != "high" || p["link"] == nil {
		t.Errorf("a problem needs the package, the fixed version, the severity and the link: %v", p)
	}
	if unread, ok := data["unread"].([]any); !ok || len(unread) != 0 {
		t.Errorf("unread must be an empty list, not %v", data["unread"])
	}
	if strings.Contains(text, "--json") {
		t.Errorf("an AI tool has no --json:\n%s", text)
	}

	fine := projectWith(t, map[string]string{"package-lock.json": npmLock("fine 1.0.0")})
	text, data, failed = callToolWith(t, sources, fine, "check_packages", map[string]any{})
	if problems, _ := data["problems"].([]any); failed || len(problems) != 0 || !strings.Contains(text, "doesn't prove") {
		t.Errorf("no problems:\n%s\n%v", text, data)
	}

	// Nothing to check must not look like safe packages, and must not ask anybody.
	before := asked
	if text, _, failed := callToolWith(t, sources, t.TempDir(), "check_packages", map[string]any{}); !failed || !strings.Contains(text, "nothing was checked") {
		t.Errorf("a folder without lists: %s", text)
	}
	if text, _, failed := callToolWith(t, sources, dir, "check_packages", map[string]any{"path": "../"}); !failed || !strings.Contains(text, "only reads files in") {
		t.Errorf("a folder outside the project: %s", text)
	}
	if asked != before {
		t.Error("it asked OSV.dev although there was nothing to check")
	}

	// Without internet it says so.
	if text, _, failed := callToolWith(t, packages.Sources{OSV: "http://127.0.0.1:1", Packagist: "http://127.0.0.1:1"}, dir, "check_packages", map[string]any{}); !failed || !strings.Contains(text, "weren't checked") {
		t.Errorf("without internet: %s", text)
	}
}

func TestMCPCheckFix(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "app.js"), []byte(unsafeAgent+"\n"), 0o644)
	text, data, failed := callTool(t, dir, "check_project", map[string]any{})
	problems, _ := data["problems"].([]any)
	if failed || len(problems) != 1 || !strings.Contains(text, "Fix it: "+safeAgent) {
		t.Fatalf("check_project:\n%s\n%v", text, data)
	}
	if fix, _ := problems[0].(map[string]any)["autofix"].(map[string]any); fix["old"] != unsafeAgent || fix["new"] != safeAgent {
		t.Errorf("autofix: %v", problems[0])
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "app.js")); string(data) != unsafeAgent+"\n" {
		t.Errorf("check_project must not change files: %q", data)
	}
}

func TestMCPCheckExclude(t *testing.T) {
	dir := t.TempDir()
	query := "db.query(\"SELECT * FROM orders WHERE id=\" + req.query.id);\n"
	os.WriteFile(filepath.Join(dir, "orders.js"), []byte(query), 0o644)
	os.Mkdir(filepath.Join(dir, "fixtures"), 0o755)
	os.WriteFile(filepath.Join(dir, "fixtures", "orders.js"), []byte(query), 0o644)

	text, data, failed := callTool(t, dir, "check_project", map[string]any{"exclude": []string{"fixtures/**"}})
	problems, _ := data["problems"].([]any)
	if failed || len(problems) != 1 || problems[0].(map[string]any)["file"] != "orders.js" {
		t.Errorf("exclude must leave out fixtures/, and keep orders.js: %s\n%v", text, data)
	}
	if text, _, failed := callTool(t, dir, "check_project", map[string]any{"exclude": []string{"../x"}}); !failed || !strings.Contains(text, "invalid --exclude pattern") {
		t.Errorf("a wrong pattern must give a clear error: %s", text)
	}
	if text, _, failed := callTool(t, dir, "check_project", map[string]any{"exclude": "fixtures/**"}); !failed || text == "" {
		t.Errorf("exclude must be a list of patterns: %s", text)
	}
}

func TestMCPWrongArguments(t *testing.T) {
	dir := t.TempDir()
	for tool, args := range map[string]any{
		"explain_error":   map[string]string{},
		"search_handbook": map[string]string{"query": " "},
		"get_entry":       map[string]string{"id": ""},
		"check_project":   map[string]string{"folder": "."}, // the argument is called path
	} {
		if text, _, failed := callTool(t, dir, tool, args); !failed || text == "" {
			t.Errorf("%s with %v must say what is wrong: %s", tool, args, text)
		}
	}
	for _, args := range [][]string{{"mcp", dir, dir}, {"mcp", "/"}, {"mcp", filepath.Join(dir, "nope")}} {
		var out, errOut bytes.Buffer
		app := App{Handbook: os.DirFS(repo), Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errOut}
		if code := app.Run(args); code != exitFailure || errOut.Len() == 0 {
			t.Errorf("%v must fail with a message, but exited with %d: %s", args, code, errOut.String())
		}
	}
}

func TestMCPFolder(t *testing.T) {
	project := t.TempDir()
	os.WriteFile(filepath.Join(project, "app.log"), []byte("npm error code ERESOLVE\n"), 0o644)
	t.Chdir(t.TempDir()) // started somewhere else, with the folder of the project
	in := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"explain_error","arguments":{"file":"app.log"}}}` + "\n"
	var out, errOut bytes.Buffer
	app := App{Handbook: os.DirFS(repo), Stdin: strings.NewReader(in), Stdout: &out, Stderr: &errOut}
	if code := app.Run([]string{"mcp", project}); code != exitOK || !strings.Contains(out.String(), "npm packages need different versions") {
		t.Errorf("mcp must read the files of the folder that it gets (%d): %s%s", code, out.String(), errOut.String())
	}
}

func TestMCPRedact(t *testing.T) {
	dir := t.TempDir()
	log := "Login failed for ana@shop.io from 85.12.34.56\npassword=Winter2024\nana@shop.io again\nSQLSTATE[HY000] [2002] Connection refused\n"
	text, data, failed := callTool(t, dir, "redact", map[string]string{"text": log})
	want := "[email-1] from [ip-1]\npassword=[hidden]\n[email-1] again\nSQLSTATE[HY000] [2002] Connection refused\n"
	if failed || data["text"] != "Login failed for "+want || data["cut"] != false || !strings.HasPrefix(text, "Hid 1 secret, 1 email address and 1 public IP address.") {
		t.Fatalf("redact:\n%s\n%v", text, data)
	}
	counts, _ := data["counts"].(map[string]any)
	if counts["secrets"] != 1.0 || counts["emails"] != 1.0 || counts["ips"] != 1.0 {
		t.Errorf("counts: %v", counts)
	}

	// A log in the project, and one outside of it
	os.WriteFile(filepath.Join(dir, "app.log"), []byte(log), 0o644)
	if _, data, failed = callTool(t, dir, "redact", map[string]string{"file": "app.log"}); failed || !strings.HasSuffix(data["text"].(string), want) {
		t.Errorf("redact of a file: %v", data)
	}
	outside := filepath.Join(t.TempDir(), "secret.log")
	os.WriteFile(outside, []byte(log), 0o644)
	if text, _, failed = callTool(t, dir, "redact", map[string]string{"file": outside}); !failed || !strings.Contains(text, "only reads files in") {
		t.Errorf("a file outside of the project: %s", text)
	}
	if text, _, failed = callTool(t, dir, "redact", map[string]string{}); !failed || !strings.Contains(text, "Give either text") {
		t.Errorf("without anything: %s", text)
	}

	// A long log: the first part, in whole lines, and how to get all of it
	long := strings.Repeat("all is fine here, nothing to hide in this line at all\n", 8000) + "password=Winter2024\n"
	os.WriteFile(filepath.Join(dir, "long.log"), []byte(long), 0o644)
	text, data, _ = callTool(t, dir, "redact", map[string]string{"file": "long.log"})
	clean := data["text"].(string)
	if data["cut"] != true || len(clean) > maxRedacted || !strings.HasSuffix(clean, "at all\n") || !strings.Contains(text, "oopsdex redact long.log --output safe.log") ||
		!strings.HasPrefix(text, "Hid 1 secret.") {
		t.Errorf("a long log: cut %v, %d bytes, ends with %q", data["cut"], len(clean), clean[max(0, len(clean)-20):])
	}
}
