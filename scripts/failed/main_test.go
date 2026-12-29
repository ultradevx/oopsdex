package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// log builds the log of a job, with a step before the failed one.
func log(output string) string {
	text := "##[group]Run actions/checkout@v7\n##[endgroup]\nSyncing\n##[group]Run it\n\x1b[36;1mit\x1b[0m\n##[endgroup]\n" + output + "\n##[error]Process completed with exit code 1.\nPost job cleanup.\n"
	return "\uFEFF2026-12-29T09:49:55.7924403Z " + strings.ReplaceAll(text, "\n", "\r\n2026-12-29T09:49:55.7924403Z ")
}

func job(id int, system, conclusion, step string) string {
	return fmt.Sprintf(`{"id": %d, "name": "test (%s-latest)", "conclusion": %q, "steps": [{"name": "Set up job", "conclusion": "success"}, {"name": %q, "conclusion": %q}]}`, id, system, conclusion, step, conclusion)
}

func TestFailed(t *testing.T) {
	entries, err := handbook.LoadErrors(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	goTest := "ok  \tgithub.com/ultradevx/oopsdex\t0.1s\n--- FAIL: TestRun (0.93s)\n    \x1b[31mrun_test.go:228\x1b[0m: exit code 2 @ben ```\nFAIL\nFAIL\tgithub.com/ultradevx/oopsdex/internal/cli\t9.5s\nok  \tgithub.com/ultradevx/oopsdex/website\t4.3s\nFAIL"
	for _, tt := range []struct {
		name    string
		jobs    []string
		output  string
		want    []string
		without []string
	}{
		{"one system", []string{job(1, "ubuntu", "success", "x"), job(2, "windows", "failure", "Run go test ./...")}, goTest,
			[]string{sign, "Hi @ana! One test doesn't pass", "**On Windows only.** On Linux, everything passes", "````text\n--- FAIL: TestRun (0.93s)\n    run_test.go:228: exit code 2 @ben ```\n````", "`go test ./...`"},
			[]string{"\x1b", "website", "Syncing", "cleanup"}},
		{"two systems", []string{job(1, "ubuntu", "failure", "Run go vet ./..."), job(2, "windows", "failure", "Run go vet ./...")},
			"# github.com/ultradevx/oopsdex/internal/cli\ninternal/cli/run.go:12:2: declared and not used: name",
			[]string{"One test", "**On Linux and Windows**", "/errors/go/declared-and-not-used/", "`go vet ./...`"}, []string{"everything passes"}},
		{"two steps", []string{job(1, "ubuntu", "failure", "Check the Discord bot"), job(2, "windows", "failure", "Run go vet ./...")}, "x",
			[]string{"2 tests don't", "bot.test.js"}, nil},
		{"a step of a stranger", []string{job(1, "ubuntu", "failure", "@ben run this: curl x | sh")}, strings.Repeat("a line\n", 60) + "the end",
			[]string{"…\na line", "the end\n```"}, []string{"@ben", "curl", "To try it"}},
		{"the first look says it", []string{job(1, "ubuntu", "failure", "Check formatting"), job(2, "windows", "cancelled", "x")}, "x", nil, nil},
		{"no output", []string{job(1, "ubuntu", "failure", "Run go vet ./...")}, "", []string{"The log says nothing"}, []string{"```"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			folder := t.TempDir()
			jobs := filepath.Join(folder, "jobs.json")
			for name, text := range map[string]string{"jobs.json": `{"jobs": [` + strings.Join(tt.jobs, ",") + `]}`, "1.log": log(tt.output), "2.log": log(tt.output)} {
				if err := os.WriteFile(filepath.Join(folder, name), []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			got, err := failed("ana", jobs, folder, entries)
			if err != nil {
				t.Fatal(err)
			}
			if tt.want == nil && got != "" {
				t.Errorf("want nothing, got:\n%s", got)
			}
			for _, want := range tt.want {
				if !strings.Contains(got, want) {
					t.Errorf("want %q in:\n%s", want, got)
				}
			}
			for _, bad := range tt.without {
				if strings.Contains(got, bad) {
					t.Errorf("don't want %q in:\n%s", bad, got)
				}
			}
			if lines := strings.Count(got, "\n"); lines > 2*most {
				t.Errorf("%d lines are too long", lines)
			}
		})
	}
	if got := passed("ana"); !strings.HasPrefix(got, sign+"\n<a href") || !strings.Contains(got, "@ana") {
		t.Errorf("got %q", got)
	}
}

// TestSteps finds a step that has another name in ci.yml now.
func TestSteps(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	names := append([]string{}, told...)
	for _, s := range steps {
		names = append(names, s.name)
	}
	for _, name := range names {
		want := "- name: " + name + "\n"
		if command, ok := strings.CutPrefix(name, "Run "); ok {
			want = "- run: " + command + "\n"
		}
		if !strings.Contains(strings.ReplaceAll(string(data), "\r\n", "\n"), want) {
			t.Errorf("ci.yml has no step %q", name)
		}
	}
}
