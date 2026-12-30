package project

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func everything(string) bool { return true }

// versions gives each version of a file like "first app/a.py print(1)".
func versions(t *testing.T, folder string, exclude Exclude) []string {
	t.Helper()
	h, err := ReadHistory(folder, exclude, everything)
	if err != nil {
		t.Fatal(err)
	}
	list := make([]string, len(h.Versions))
	ids := make([]string, len(h.Versions))
	for i, v := range h.Versions {
		out, err := exec.Command("git", "-C", folder, "log", "-1", "--format=%s", v.Commit).Output()
		if err != nil {
			t.Fatal(err)
		}
		list[i] = strings.TrimSpace(string(out)) + " " + v.Name + " "
		ids[i] = v.ID
	}
	missing, err := h.Read(ids, func(i int, text []byte) { list[i] += strings.TrimSpace(string(text)) })
	if err != nil || len(missing) > 0 {
		t.Fatalf("missing %v, error %v", missing, err)
	}
	return list
}

func TestReadHistory(t *testing.T) {
	folder, run := repository(t, "-b", "main")
	commit := func(message string) {
		t.Helper()
		run("add", "-A")
		run("commit", "-q", "-m", message)
	}
	run("switch", "-q", "-c", "side")
	put(t, folder, "app/side.py", "print('side')\n")
	commit("side")
	put(t, folder, "b.py", "print('b of side')\n")
	commit("side b")
	run("switch", "-q", "main")
	put(t, folder, "app/a.py", "print(2)\n")
	put(t, folder, "b.py", "print('b of main')\n")
	commit("second")
	// What only the merge itself brings in is in none of the two sides.
	run("merge", "-q", "--no-commit", "-s", "ours", "side")
	put(t, folder, "b.py", "print('b of the merge')\n")
	put(t, folder, "only merge.py", "print('merge')\n")
	commit("merge")

	put(t, folder, "tests/x.py", "print('test')\n")
	put(t, folder, "node_modules/x.js", "test()\n")
	put(t, folder, "big.py", strings.Repeat("# long\n", MaxFile/7+1))
	put(t, folder, "app/a.py", "print(1)\n") // as it was in the first commit
	put(t, folder, "app/größe.py", "print('same')\n")
	put(t, folder, "copy.py", "print('same')\n")
	commit("third")
	run("rm", "-q", "app/größe.py")
	run("commit", "-q", "-m", "fourth")

	// Commits that only a tag, a branch from a server or nothing but HEAD has.
	run("switch", "-q", "--detach", "main")
	put(t, folder, "tag.py", "print('tag')\n")
	commit("tag")
	run("tag", "v1")
	run("switch", "-q", "--detach", "main")
	put(t, folder, "remote.py", "print('remote')\n")
	commit("remote")
	run("update-ref", "refs/remotes/origin/x", "HEAD")
	run("switch", "-q", "--detach", "main")
	put(t, folder, "head.py", "print('head')\n")
	commit("head")

	// Settings of a project that change what Git prints.
	for name, value := range map[string]string{"log.showRoot": "false", "color.ui": "always", "diff.renames": "copies", "diff.relative": "true",
		"diff.orderFile": "missing", "log.date": "raw", "format.pretty": "oneline", "log.showSignature": "true", "core.abbrev": "5"} {
		run("config", name, value)
	}

	want := []string{
		"first app/a.py print(1)",
		"side app/side.py print('side')",
		"side b b.py print('b of side')",
		"second app/a.py print(2)",
		"second b.py print('b of main')",
		"merge b.py print('b of the merge')",
		"merge only merge.py print('merge')",
		"third app/größe.py print('same')",
		"third big.py ", // too big, like for ReadCode
		"third copy.py print('same')",
		"tag tag.py print('tag')",
		"remote remote.py print('remote')",
		"head head.py print('head')",
	}
	got := versions(t, folder, nil)
	if got[0] != want[0] {
		t.Errorf("the oldest one isn't the first one: %q", got)
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	h, err := ReadHistory(folder, nil, everything)
	if err != nil || h.Commits != 10 || h.Shallow {
		t.Errorf("%d commits, shallow %v, error %v", h.Commits, h.Shallow, err)
	}
	exclude, err := ParseExclude([]string{"app/side.py"})
	if err != nil {
		t.Fatal(err)
	}
	got = versions(t, filepath.Join(folder, "app"), exclude)
	slices.Sort(got)
	if want := []string{"first a.py print(1)", "second a.py print(2)", "side side.py print('side')", "third größe.py print('same')"}; !slices.Equal(got, want) {
		t.Errorf("a pattern is for names in the folder: %q", got)
	}
	exclude, _ = ParseExclude([]string{"side.py"})
	if got := versions(t, filepath.Join(folder, "app"), exclude); len(got) != 3 {
		t.Errorf("one folder without a file: %q", got)
	}
}

func TestReadHistoryNames(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows doesn't have such names")
	}
	folder, run := repository(t)
	put(t, folder, "\n:100644 a\x02\n.py", "print(2)\n")
	if err := os.Symlink("app/a.py", filepath.Join(folder, "link.py")); err != nil {
		t.Fatal(err)
	}
	run("add", "-A")
	run("commit", "-q", "-m", "second")
	if got := versions(t, folder, nil); !slices.Equal(got, []string{"first app/a.py print(1)", "second \n:100644 a\x02\n.py print(2)"}) {
		t.Errorf("got %q", got)
	}
}

// TestReadHistoryIncomplete looks at copies that don't have everything. Git must not download the
// rest by itself, and nobody may think that everything was read.
func TestReadHistoryIncomplete(t *testing.T) {
	from, run := repository(t, "-b", "main")
	put(t, from, "app/b.py", "print(2)\n")
	run("add", "-A")
	run("commit", "-q", "-m", "second")
	put(t, from, "app/a.py", "print(3)\n")
	run("commit", "-q", "-a", "-m", "third")
	run("config", "uploadpack.allowFilter", "true")
	address := "file://" + filepath.ToSlash(from)
	if runtime.GOOS == "windows" {
		address = "file:///" + filepath.ToSlash(from)
	}

	shallow := filepath.Join(t.TempDir(), "shallow")
	run("clone", "-q", "--depth", "2", address, shallow)
	h, err := ReadHistory(shallow, nil, everything)
	if err != nil || !h.Shallow || h.Commits != 2 {
		t.Fatalf("shallow %v, %d commits, error %v", h.Shallow, h.Commits, err)
	}
	var older []string
	for _, v := range h.Versions {
		older = append(older, fmt.Sprint(v.Name, " ", v.OrOlder))
	}
	if want := []string{"app/a.py true", "app/b.py true", "app/a.py false"}; !slices.Equal(older, want) {
		t.Errorf("got %q, want %q", older, want)
	}

	for _, filter := range []string{"blob:none", "tree:0"} {
		partial := filepath.Join(t.TempDir(), "partial")
		run("clone", "-q", "--filter="+filter, address, partial)
		h, err := ReadHistory(partial, nil, everything)
		if err == nil {
			var ids []string
			for _, v := range h.Versions {
				ids = append(ids, v.ID)
			}
			var missing []int
			if missing, err = h.Read(ids, func(int, []byte) {}); len(missing) > 0 { // some versions of Git
				continue
			}
		}
		if err == nil || !strings.Contains(err.Error(), "--filter") {
			t.Errorf("%s: error %v", filter, err)
		}
	}
}

func TestReadHistoryErrors(t *testing.T) {
	folder, _ := repository(t)
	empty := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", empty).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if h, err := ReadHistory(empty, nil, everything); err != nil || h.Commits != 0 {
		t.Errorf("no commits: %d commits, error %v", h.Commits, err)
	}

	nothing := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(nothing))
	for root, want := range map[string]string{
		nothing:                                "isn't in a Git repository",
		filepath.Join(folder, "missing"):       "missing",
		filepath.Join(folder, "app", "a.py"):   "isn't a folder",
		filepath.Join(folder, ".git", "hooks"): "no files of a project",
	} {
		if _, err := ReadHistory(root, nil, everything); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error %v", root, err)
		}
	}
	h := History{root: folder}
	if missing, err := h.Read([]string{strings.Repeat("1", 40)}, func(int, []byte) {}); err != nil || !slices.Equal(missing, []int{0}) {
		t.Errorf("a missing content: %v, error %v", missing, err)
	}
	t.Setenv("PATH", t.TempDir())
	if _, err := ReadHistory(folder, nil, everything); err == nil || !strings.Contains(err.Error(), "it isn't installed") {
		t.Errorf("without Git: error %v", err)
	}
}
