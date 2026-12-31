package main

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

func TestChanges(t *testing.T) {
	const id = "updates/go/tool-2/colors"
	entry := func(hits, fix string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte("---\ntitle: No colors\nold: Tool 1\nnew: Tool 2\nhits: " + hits + "\nlinks: https://example.com\n---\n" +
			"## What happens\nIt is gray.\n## Example\n```\nrun\n```\n## Fix\n1. " + fix + "\n## Why it changed\nNobody knows.\n")}
	}
	part := func(heading, version, shows string) string {
		return "\n## 3. " + heading + "\n\n> 1. Run `color`\n\n````sh\nmeasure\n````\n\nRan with " + version + ", Go 1.27.5.\n````text\n" + shows + "\n````\n"
	}
	page := func(updated, fresh, fixed string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte(strings.ReplaceAll("# No colors\n\nTested on 2026-12-30 with Tool 1.4, Tool 2.0.\n"+
			part("The old version", "Tool 1.4", "red")+
			part("The new version in an updated app", "Tool 2.0", updated)+
			part("The new version in a new app", "Tool 2.0", fresh)+
			part("Step 1 of the fix in a new app", "Tool 2.0", fixed), "\n", "\r\n"))}
	}
	files := fstest.MapFS{"handbook/" + id + ".md": entry("a new app", "Run `color`"), pages + "/" + id + ".md": page("red", "gray", "red")}
	load := func() handbook.Change {
		t.Helper()
		data, err := indexChanges(files)
		if err != nil {
			t.Fatal(err)
		}
		files[handbook.ProofsFile] = &fstest.MapFile{Data: data}
		list, err := handbook.LoadChanges(files)
		if err != nil || len(list) != 1 {
			t.Fatal(list, err)
		}
		return list[0]
	}
	c := load()
	if c.Proof == nil || c.Proof.Old().Shows != "red" || c.Proof.Hit().Shows != "gray" || c.Proof.Fixed().Shows != "red" || c.Proof.Hit().With[0] != "Tool 2.0" {
		t.Errorf("the proof is %+v", c.Proof)
	}
	if got := handbook.WithLabels(c.Fix, c.Tests); !strings.Contains(got, "✓ Fixed it on Linux on 30 Dec 2026, with Tool 2.0, Go 1.27.5") {
		t.Errorf("the fix has no label: %s", got)
	}

	// With another command, the test doesn't count anymore.
	files["handbook/"+id+".md"] = entry("a new app", "Run `paint`")
	if c := load(); c.Proof != nil || len(c.Tests) != 0 {
		t.Errorf("the old test still counts: %+v", c)
	}

	for _, bad := range []struct {
		hits  string
		page  *fstest.MapFile
		error string
	}{
		{"an updated app", page("red", "gray", "red"), "happens in an updated app, but in the test it was a new app"},
		{"a new app", page("red", "red", "red"), "the new one with another result"},
		{"a new app", page("red", "gray", "gray"), "doesn't bring back the old result in a new app"},
		{"a new app", &fstest.MapFile{Data: []byte("# By hand\n")}, "labs/run.sh --save"},
	} {
		files["handbook/"+id+".md"], files[pages+"/"+id+".md"] = entry(bad.hits, "Run `color`"), bad.page
		if _, err := indexChanges(files); err == nil || !strings.Contains(err.Error(), bad.error) {
			t.Errorf("got the error %v, want %q", err, bad.error)
		}
	}
}
