package explain

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

func inJSON(t testing.TB, fields ...any) string {
	t.Helper()
	parts := make([]string, 0, len(fields)/2)
	for pair := range slices.Chunk(fields, 2) {
		value, err := json.Marshal(pair[1])
		if err != nil {
			t.Fatal(err)
		}
		parts = append(parts, `"`+pair[0].(string)+`":`+string(value))
	}
	return "{" + strings.Join(parts, ",") + "}"
}

// Every error of the handbook is found in a JSON log too. bot/bot.test.js tests the same.
func TestExamplesInJSON(t *testing.T) {
	entries, err := handbook.LoadErrors(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	ids := func(log string) (ids []string) {
		report, err := Log(strings.NewReader(log), entries)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range report.Findings {
			ids = append(ids, f.Entry.ID)
			if f.Count != 1 {
				t.Errorf("%s counts %d times in one line", f.Entry.ID, f.Count)
			}
		}
		return ids
	}
	for _, e := range entries {
		for _, example := range e.Examples {
			want := ids(example)
			docker := inJSON(t, "log", example+"\n", "stream", "stderr", "time", "2026-12-23T11:54:41Z")
			pino := inJSON(t, "level", 50, "time", 1766490881, "err", json.RawMessage(inJSON(t, "stack", "at start (a.js:1)\n"+example+"\nat main (b.js:2)")), "msg", "request failed")
			both := inJSON(t, "log", pino+"\n", "stream", "stdout")
			for name, log := range map[string]string{"Docker": docker, "pino": pino, "pino in Docker": both} {
				if got := ids(log); !slices.Equal(got, want) {
					t.Errorf("%s in the JSON of %s: found %v, want %v", e.ID, name, got, want)
				}
			}
		}
	}
}

func TestJSONTexts(t *testing.T) {
	entries := []handbook.Entry{entry(t, "a", "^first \"problem\"$")}
	for line, want := range map[string]string{
		`{"log":"first \"problem\"\n"}`:                             `first "problem"`,
		`  {"a":[1,{"b":"ok then\nfirst \"problem\""}],"c":null}  `: `first "problem"`,
		`{"log":"\u001b[31mfirst \"problem\"\u001b[0m"}`:            `first "problem"`,
		`{"log":"first \"problem\""} and more`:                      "", // not JSON
		`{"log":"first \"problem\""`:                                "",
		`["first \"problem\""]`:                                     "",
		`{}`:                                                        "",
		`{`:                                                         "",
		`{"a b":{"c d":"{\"e\":\"{\\\"f\\\":\\\"{}\\\"}\"}"},"x":"y \\u0000 z"}`: "", // nested, and no end
	} {
		report, err := Log(strings.NewReader("start\n"+line+"\n"), entries)
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		if len(report.Findings) == 1 && report.Findings[0].FirstLine == 2 && report.Findings[0].Count == 1 {
			got = report.Findings[0].Text
		}
		if got != want {
			t.Errorf("%s: found %q, want %q", line, got, want)
		}
	}
}

// TestJSONHidesSecrets checks that a password is hidden in a text too, when only its field says
// what it is.
func TestJSONHidesSecrets(t *testing.T) {
	entries := []handbook.Entry{entry(t, "a", "^first problem")}
	app := `{"password":"hunter2x99","msg":"first problem for hunter2x99"}`
	for _, line := range []string{
		app,
		`{"msg":"first problem for hunter2x99","password":"hunter2x99"}`,
		`{"msg":"first problem for hunter2&x99","password":"hunter2\u0026x99"}`,
		`{"msg":"first problem for hunter2\u0026x99","password":"hunter2\u0026x99"}`,
		inJSON(t, "log", app+"\n", "stream", "stdout"),
	} {
		report, err := Log(strings.NewReader(line), entries)
		if err != nil || len(report.Findings) != 1 {
			t.Fatalf("%s: %v, %+v", line, err, report)
		}
		if text := report.Findings[0].Text; strings.Contains(text, "hunter2") || !strings.HasPrefix(text, "first problem for ") {
			t.Errorf("%s: shows %q", line, text)
		}
	}
}

// BenchmarkJSONLog shows how many MB of an ordinary JSON log are read per second.
func BenchmarkJSONLog(b *testing.B) {
	entries, err := handbook.LoadErrors(os.DirFS("../.."))
	if err != nil {
		b.Fatal(err)
	}
	line := inJSON(b, "level", "info", "time", "2026-12-23T11:54:41Z", "msg", "Request handled in 37 ms", "path", "/orders/42", "user", 1289) + "\n"
	log := strings.Repeat(line, 20_000)
	b.SetBytes(int64(len(log)))
	for b.Loop() {
		if _, err := Log(strings.NewReader(log), entries); err != nil {
			b.Fatal(err)
		}
	}
}
