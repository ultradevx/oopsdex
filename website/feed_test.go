package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestHandbookFeed gives a few entries a time, and expects a feed with these, the newest first.
func TestHandbookFeed(t *testing.T) {
	s, files := buildSite(t)
	if files["feed.xml"] != nil || strings.Contains(string(files["index.html"]), "atom+xml") {
		t.Error("without the times of the entries, there must be no feed and no link to it")
	}

	day := time.Date(2026, 12, 20, 23, 30, 0, 0, time.FixedZone("", 3*60*60))
	added := map[string]commit{
		"handbook/" + s.Errors[4].Path + ".md": {Time: day.AddDate(0, 0, -2)},
		"handbook/" + s.Checks[1].Path + ".md": {Time: day},
		"handbook/" + s.Errors[2].Path + ".md": {Time: day.AddDate(0, 0, -1)},
		"handbook/errors/gone.md":              {Time: day.AddDate(0, 0, 1)}, // somebody deleted it
	}
	s.addTimes(added)
	files, err := s.build()
	if err != nil {
		t.Fatal(err)
	}
	feed := readFeed(t, files["feed.xml"])
	checkFeed(t, feed)
	var ids, titles []string
	for _, e := range feed.Entries {
		ids, titles = append(ids, e.ID), append(titles, e.Title)
	}
	if want := []string{testURL + s.Checks[1].Path + "/", testURL + s.Errors[2].Path + "/", testURL + s.Errors[4].Path + "/"}; !slices.Equal(ids, want) {
		t.Errorf("got %q, want %q", ids, want)
	}
	if titles[0] != "Security check: "+s.Checks[1].Title || titles[1] != "Error: "+s.Errors[2].Title {
		t.Errorf("the titles are %q", titles)
	}
	if feed.Updated != "2026-12-20T20:30:00Z" || feed.Entries[0].Updated != feed.Updated {
		t.Errorf("the feed should be as new as its newest entry, got %s", feed.Updated)
	}
	for name, root := range map[string]string{"index.html": "./", "errors/index.html": "../", s.Errors[0].Path + "/index.html": "../",
		"404.html": testURL} {
		if page := string(files[name]); !strings.Contains(page, `<link rel="alternate" type="application/atom+xml"`) || !strings.Contains(page, root+`feed.xml">`) {
			t.Errorf("%s doesn't link to the feed", name)
		}
	}

	// With many entries, it has only the newest ones.
	for i, e := range s.Errors {
		added["handbook/"+e.Path+".md"] = commit{Time: day.AddDate(0, 0, -i)}
	}
	s.addTimes(added)
	if files, err = s.build(); err != nil {
		t.Fatal(err)
	}
	long := readFeed(t, files["feed.xml"])
	checkFeed(t, long)
	if len(long.Entries) != feedLength {
		t.Errorf("the feed has %d entries, want %d", len(long.Entries), feedLength)
	}
}

// TestAddedBy makes a small project with Git. A file with a new name isn't a new entry.
func TestAddedBy(t *testing.T) {
	t.Chdir(t.TempDir())
	git := func(day string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=a", "-c", "user.email=a@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Env = append(cmd.Environ(), "GIT_COMMITTER_DATE="+day+"T10:00:00Z", "GIT_AUTHOR_DATE=2020-01-01T10:00:00Z")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %q: %v\n%s", args, err, out)
		}
	}
	add := func(day, name, text string) {
		writeFile(t, name, text)
		git(day, "add", "-A")
		git(day, "commit", "-q", "-m", name)
	}
	git("2026-12-01", "init", "-q")
	add("2026-12-01", "handbook/errors/a.md", "a long text about the first error\n")
	add("2026-12-02", "handbook/errors/b.md", "another text about the second error\n")
	add("2026-12-03", "handbook/errors/a.md", "a long text about the first error, and more\n")
	git("2026-12-04", "mv", "handbook/errors/b.md", "handbook/errors/c.md")
	git("2026-12-04", "commit", "-q", "-m", "a better name")

	added, err := addedBy()
	if err != nil {
		t.Fatal(err)
	}
	if got := added["handbook/errors/a.md"]; got.Time.Format(time.DateOnly) != "2026-12-01" || len(got.ID) < 40 {
		t.Errorf("a.md: got %+v", got)
	}
	if got, ok := added["handbook/errors/c.md"]; ok {
		t.Errorf("c.md only has a new name, but got %+v", got)
	}
}

func writeFile(t *testing.T, name, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}
