package deps

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/clean"
	"github.com/ultradevx/oopsdex/app/internal/notice"
	"github.com/ultradevx/oopsdex/internal/packages"
)

// tester is a Checker with a project, and with an answer instead of the internet.
type tester struct {
	*Checker
	folder  string
	asked   atomic.Int32
	sent    []packages.Package
	answer  func([]packages.Package) ([]packages.Result, error)
	notices []string
	visible bool
}

func newTester(t *testing.T, files map[string]string) *tester {
	t.Helper()
	c := &tester{folder: filepath.Join(t.TempDir(), "shop"), visible: true}
	if err := os.Mkdir(c.folder, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(c.folder, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	c.Checker = New(Options{Clean: clean.New(nil), Changed: func() {}, Visible: func() bool { return c.visible },
		Ask: func(list []packages.Package) ([]packages.Result, error) {
			c.asked.Add(1)
			c.sent = list
			return c.answer(list)
		},
		Notify: func(list ...notice.Notice) { c.notices = append(c.notices, list[0].Title) }})
	return c
}

func (c *tester) wait(t *testing.T) View {
	t.Helper()
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if v := c.View(); v.State != StateReading && v.State != StateAsking {
			data, _ := json.Marshal(v)
			if strings.Contains(string(data), "null") {
				t.Errorf("the page gets null: %s", data)
			}
			for _, word := range []string{" safe", "clean"} {
				if strings.Contains(strings.ToLower(v.Title+v.Text), word) {
					t.Errorf("nobody can know that it is%s: %s %s", word, v.Title, v.Text)
				}
			}
			return v
		}
	}
	t.Fatal("it doesn't end")
	return View{}
}

const lock = `{"name":"shop","lockfileVersion":3,"packages":{"":{"name":"shop"},
"node_modules/lodash":{"version":"4.17.20","resolved":"https://registry.npmjs.org/lodash/-/lodash-4.17.20.tgz"},
"node_modules/left":{"version":"1.0.0","resolved":"https://registry.npmjs.org/left/-/left-1.0.0.tgz"},
"node_modules/@bank/secret-project":{"version":"1.0.0","resolved":"https://npm.bank.example/secret.tgz"}}}`

func TestPackages(t *testing.T) {
	c := newTester(t, map[string]string{"package-lock.json": lock})
	if c.Ask() == nil {
		t.Error("it asks without a project")
	}
	if err := c.Read(c.folder); err != nil {
		t.Fatal(err)
	}
	v := c.wait(t)
	if v.State != StateFound || v.Title != "shop has 2 packages" || v.Count != 2 || len(v.Sends) != 2 || v.Who != "OSV.dev" || !strings.Contains(v.Text, "Nothing is sent yet") {
		t.Errorf("got %+v", v)
	}
	if data, _ := json.Marshal(v); strings.Contains(string(data), "secret-project") || !strings.Contains(strings.Join(v.Notes, " "), "1 package comes from another place") {
		t.Errorf("a private package: %s", data)
	}
	if c.asked.Load() != 0 {
		t.Fatal("it asked before the click")
	}

	c.answer = func(list []packages.Package) ([]packages.Result, error) {
		return []packages.Result{{Package: packages.Package{Ecosystem: "npm", Name: "lodash", Version: "4.17.20", Files: []string{"package-lock.json"}}, UpdateTo: "4.17.21",
			Problems: []packages.Problem{{ID: "GHSA-1", Aliases: []string{"CVE-2021-23337"}, Title: "Command <b>Injection\u202e", Severity: packages.High, Fixed: "4.17.21", Link: "https://osv.dev/GHSA-1"}, {ID: "GHSA-2", Severity: packages.Unknown, Link: "javascript:alert(1)"}}}}, nil
	}
	if err := c.Ask(); err != nil {
		t.Fatal(err)
	}
	v = c.wait(t)
	if v.State != StateDone || v.Title != "2 known security problems in 1 package" || len(v.Packages) != 1 || len(c.sent) != 2 {
		t.Fatalf("got %+v", v)
	}
	p := v.Packages[0]
	if p.Name != "lodash 4.17.20" || p.How != "High" || p.Fixed != "4.17.21" || p.Problems[0].Name != "CVE-2021-23337" || p.Problems[0].Title != "Command <b>Injection?" || p.Problems[1].Title != "GHSA-2" || p.Problems[1].ID != 0 || len(p.Updates) != 1 || !strings.Contains(p.Updates[0], "lodash") {
		t.Errorf("got %+v", p)
	}
	if link, err := c.Link(p.Problems[0].ID); err != nil || link != "https://osv.dev/GHSA-1" {
		t.Errorf("got %s, %v", link, err)
	}
	for _, id := range []int{0, 99} {
		if _, err := c.Link(id); err == nil {
			t.Errorf("there is a link %d", id)
		}
	}

	c.visible = false
	c.answer = func([]packages.Package) ([]packages.Result, error) { return nil, nil }
	if err := c.Ask(); err != nil {
		t.Fatal(err)
	}
	if v = c.wait(t); v.Title != "No known security problem in 2 packages" || v.Mark != "ok" || !strings.Contains(v.Text, "doesn't prove") {
		t.Errorf("got %+v", v)
	}
	c.answer = func([]packages.Package) ([]packages.Result, error) { return nil, errors.New("no internet") }
	c.Ask()
	if v = c.wait(t); v.State != StateFailed || v.Title != "Nobody knows yet" || v.Mark != "ask" || len(v.Packages) > 0 {
		t.Errorf("an old answer must not stay: %+v", v)
	}
	if len(c.notices) == 0 {
		t.Error("nobody hears that it is finished")
	}
}

func TestMalware(t *testing.T) {
	c := newTester(t, map[string]string{"package-lock.json": lock})
	c.answer = func([]packages.Package) ([]packages.Result, error) {
		return []packages.Result{{Package: packages.Package{Name: "left", Version: "1.0.0"}, Problems: []packages.Problem{{ID: "MAL-1", Malicious: true, Title: "Steals keys"}}}}, nil
	}
	c.Read(c.folder)
	c.wait(t)
	c.Ask()
	if p := c.wait(t).Packages[0]; !p.Bad || p.How != "Malware" || !strings.Contains(strings.Join(p.Todo, " "), "Remove it now") || len(p.Updates) > 0 {
		t.Errorf("got %+v", p)
	}
}

// What nobody could read is never the same as nothing found.
func TestNothingToAsk(t *testing.T) {
	for title, files := range map[string]map[string]string{
		"Oopsdex found no list of packages in shop": {"main.js": ""}, "Oopsdex couldn't read the packages of shop": {"package-lock.json": "{broken"}, "There is nothing to ask about shop": {"requirements.txt": "flask\n"},
	} {
		c := newTester(t, files)
		c.Read(c.folder)
		if v := c.wait(t); v.Title != title || v.Mark != "ask" || v.Count != 0 {
			t.Errorf("want %q, got %+v", title, v)
		}
		if c.Ask() == nil || c.asked.Load() != 0 {
			t.Errorf("%s: it asks about nothing", title)
		}
	}
	c := newTester(t, map[string]string{"package-lock.json": lock, "yarn.lock": "\x00broken"})
	c.answer = func([]packages.Package) ([]packages.Result, error) { return nil, nil }
	c.Read(c.folder)
	if v := c.wait(t); len(v.Notes) > 0 && strings.Contains(v.Notes[0], "yarn.lock") {
		c.Ask()
		if v := c.wait(t); v.Mark != "ask" || v.Title != "No known problem in what Oopsdex could read" {
			t.Errorf("one list is broken: %+v", v)
		}
	}
	if err := c.Read(filepath.Join(c.folder, "gone")); err == nil {
		t.Error("this folder isn't there")
	}
}

func TestStop(t *testing.T) {
	c := newTester(t, map[string]string{"package-lock.json": lock})
	wait := make(chan struct{})
	c.answer = func([]packages.Package) ([]packages.Result, error) { <-wait; return nil, errors.New("late") }
	c.Read(c.folder)
	c.wait(t)
	c.Ask()
	if v := c.View(); v.State != StateAsking {
		t.Errorf("got %+v", v)
	}
	c.Stop()
	close(wait)
	time.Sleep(50 * time.Millisecond)
	if v := c.View(); v.State != StateFound {
		t.Errorf("a late answer counts: %+v", v)
	}
}
