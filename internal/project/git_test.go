package project

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// repository makes a Git project with the file app/a.py. run starts Git in it.
func repository(t *testing.T, options ...string) (folder string, run func(args ...string)) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git isn't installed")
	}
	folder = t.TempDir()
	run = func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", folder, "-c", "user.name=Test", "-c", "user.email=test@example.com",
			"-c", "commit.gpgsign=false", "-c", "protocol.file.allow=always"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run(append([]string{"init", "-q"}, options...)...)
	put(t, folder, "app/a.py", "print(1)\n")
	run("add", ".")
	run("commit", "-q", "-m", "first")
	return folder, run
}

func put(t *testing.T, folder, name, text string) {
	t.Helper()
	file := filepath.Join(folder, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCommitted(t *testing.T) {
	folder, run := repository(t)
	put(t, folder, ".gitignore", "*.log\n")
	put(t, folder, "same [1].py", "print(1)\n")
	put(t, folder, "staged.py", "print(1)\n")
	put(t, folder, "windows.py", "print(1)\r\nprint(2)\r\n")
	run("config", "core.autocrlf", "true")
	run("add", ".")
	run("commit", "-q", "-m", "second")
	put(t, folder, "windows.py", "print(1)\r\nprint(2)\r\n") // now Git has to read it again
	put(t, folder, "new.py", "print(1)\n")
	put(t, folder, "a.log", "print(1)\n")
	put(t, folder, "staged.py", "print(2)\n")
	run("add", "staged.py")
	// Another repository inside, which the one around it doesn't know.
	put(t, folder, "inner/b.py", "print(1)\n")
	run("init", "-q", "inner")

	is := func(root, name string, want bool) {
		t.Helper()
		if got := Committed(root, name); got != want {
			t.Errorf("Committed(%s) = %v", name, got)
		}
	}
	is(folder, "app/a.py", true)
	is(filepath.Join(folder, "app"), "a.py", true)
	is(folder, "same [1].py", true)
	is(folder, "windows.py", true)
	is(folder, "new.py", false)
	is(folder, "a.log", false)
	is(folder, "staged.py", false)
	is(folder, "inner/b.py", false)
	is(t.TempDir(), "a.py", false)
	put(t, folder, "app/a.py", "print(2)\n")
	is(folder, "app/a.py", false)
	run("-c", "advice.detachedHead=false", "checkout", "-q", "--detach", "-f")
	is(folder, "app/a.py", true)

	// In a hook, Git says where the repository of the commit is.
	other, _ := repository(t)
	t.Setenv("GIT_DIR", filepath.Join(other, ".git"))
	t.Setenv("GIT_INDEX_FILE", ".git/index")
	is(folder, "app/a.py", true)
	is(folder, "new.py", false)
}

func TestCommittedOtherRepositories(t *testing.T) {
	folder, run := repository(t)
	tree := filepath.Join(t.TempDir(), "tree")
	run("worktree", "add", "-q", tree)
	lib, _ := repository(t)
	run("submodule", "--quiet", "add", lib, "lib")
	for _, root := range []string{tree, filepath.Join(folder, "lib"), folder} {
		name := "app/a.py"
		if root == folder {
			name = "lib/app/a.py"
		}
		if !Committed(root, name) {
			t.Errorf("%s in %s is committed", name, root)
		}
		before := readText(t, filepath.Join(root, filepath.FromSlash(name))) // on Windows, it can have CRLF
		put(t, root, name, "print(2)\n")
		if Committed(root, name) {
			t.Errorf("%s in %s has a change", name, root)
		}
		put(t, root, name, before)
	}

	sha256, _ := repository(t, "--object-format=sha256")
	if !Committed(sha256, "app/a.py") {
		t.Error("a repository with SHA-256: the file is committed")
	}
}

// TestCommittedStartsNoProgram gives a project each setting that can make Git start a
// program. The project can be a download, so none of them may run.
func TestCommittedStartsNoProgram(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the program is a shell script")
	}
	ran := filepath.Join(t.TempDir(), "ran")
	program := filepath.Join(t.TempDir(), "program.sh")
	put(t, filepath.Dir(program), filepath.Base(program), "#!/bin/sh\necho \"$0 $*\" >>'"+ran+"'\nexit 1\n")
	if err := os.Chmod(program, 0o755); err != nil {
		t.Fatal(err)
	}
	set := func(settings ...string) func(*testing.T, string, func(...string)) {
		return func(t *testing.T, folder string, run func(...string)) {
			for i := 0; i < len(settings); i += 2 {
				run("config", settings[i], settings[i+1])
			}
		}
	}
	// lose deletes what the last commit points to, so that Git wants to get it again.
	lose := func(settings ...string) func(*testing.T, string, func(...string)) {
		return func(t *testing.T, folder string, run func(...string)) {
			out, err := exec.Command("git", "-C", folder, "rev-parse", "HEAD^{tree}").Output()
			if err != nil {
				t.Fatal(err)
			}
			id := strings.TrimSpace(string(out))
			set(append(settings, "core.repositoryformatversion", "1", "extensions.partialClone", "origin", "remote.origin.promisor", "true")...)(t, folder, run)
			if err := os.Remove(filepath.Join(folder, ".git", "objects", id[:2], id[2:])); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, tt := range []struct {
		name    string
		prepare func(t *testing.T, folder string, run func(...string))
		want    bool
	}{
		{"fsmonitor", set("core.fsmonitor", program), true},
		{"filter in .gitattributes", func(t *testing.T, folder string, run func(...string)) {
			put(t, folder, ".gitattributes", "* filter=bad\n")
			set("filter.bad.clean", program, "filter.bad.smudge", program)(t, folder, run)
		}, true},
		{"filter process", func(t *testing.T, folder string, run func(...string)) {
			put(t, folder, ".gitattributes", "* filter=bad\n")
			set("filter.bad.process", program, "filter.bad.required", "true")(t, folder, run)
		}, true},
		{"filter in .git/info/attributes", func(t *testing.T, folder string, run func(...string)) {
			put(t, folder, ".git/info/attributes", "* filter=a=b\n")
			put(t, folder, ".git/config", "[core]\n\tbare = false\n[filter \"a=b\"]\n\tclean = "+program+"\n")
		}, true},
		{"hook", func(t *testing.T, folder string, run func(...string)) {
			for _, name := range []string{"post-index-change", "fsmonitor-watchman"} {
				put(t, folder, ".git/hooks/"+name, readText(t, program))
				os.Chmod(filepath.Join(folder, ".git", "hooks", name), 0o755)
			}
		}, true},
		{"hooks path", func(t *testing.T, folder string, run func(...string)) {
			put(t, folder, "hooks/post-index-change", readText(t, program))
			os.Chmod(filepath.Join(folder, "hooks", "post-index-change"), 0o755)
			set("core.hooksPath", "hooks")(t, folder, run)
		}, true},
		{"pager and diff", func(t *testing.T, folder string, run func(...string)) {
			put(t, folder, ".gitattributes", "* diff=bad\n")
			set("core.pager", program, "pager.status", "true", "pager.config", "true", "diff.external", program,
				"diff.bad.command", program, "diff.bad.textconv", program)(t, folder, run)
		}, true},
		{"alias", set("alias.status", "!"+program, "alias.rev-parse", "!"+program), true},
		{"included settings", func(t *testing.T, folder string, run func(...string)) {
			put(t, folder, "more", "[core]\n\tfsmonitor = "+program+"\n")
			set("include.path", "../more")(t, folder, run)
		}, true},
		{"settings of a worktree", func(t *testing.T, folder string, run func(...string)) {
			set("extensions.worktreeConfig", "true")(t, folder, run)
			put(t, folder, ".git/config.worktree", "[core]\n\tfsmonitor = "+program+"\n")
		}, true},
		// The project says that its files are in a folder that isn't there.
		{"another worktree", set("core.worktree", "/nowhere", "core.fsmonitor", program), false},
		{"missing objects from a program", lose("remote.origin.url", "/nowhere", "remote.origin.uploadpack", program), false},
		{"missing objects over SSH", lose("remote.origin.url", "ssh://git@example.invalid/x", "core.sshCommand", program), false},
		{"missing objects over ext", lose("remote.origin.url", "ext::"+program, "protocol.ext.allow", "always"), false},
		{"submodule", func(t *testing.T, folder string, run func(...string)) {
			lib, _ := repository(t)
			run("submodule", "--quiet", "add", lib, "lib")
			run("-C", "lib", "config", "core.fsmonitor", program)
		}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			folder, run := repository(t)
			tt.prepare(t, folder, run)
			// Another time than in the index, so Git has to read the file again.
			later := time.Now().Add(time.Hour)
			if err := os.Chtimes(filepath.Join(folder, "app", "a.py"), later, later); err != nil {
				t.Fatal(err)
			}
			os.Remove(ran) // preparing can start the program too
			got := Committed(folder, "app/a.py")
			if tt.name == "submodule" {
				got = got && Committed(folder, "lib/app/a.py")
			}
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
			// Without its tree, Git can't compare the commit, and has to say so.
			if _, err := Since(folder, "HEAD"); (err == nil) != tt.want {
				t.Errorf("Since: %v", err)
			}
			if data, err := os.ReadFile(ran); err == nil {
				t.Errorf("Git has started the program:\n%s", data)
			}
		})
	}
}

// TestGitReadsNothingEndless has a link to /dev/zero as one of Git's own files. Git has to
// give up by itself, before the memory is full or the time is over.
func TestGitReadsNothingEndless(t *testing.T) {
	if _, err := os.Stat("/dev/zero"); err != nil {
		t.Skip("this system has no /dev/zero")
	}
	folder, _ := repository(t)
	if err := os.Symlink("/dev/zero", filepath.Join(folder, ".git", "commondir")); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithTimeout(context.Background(), gitTime)
	defer stop()
	_, err := git(ctx, folder, nil, "rev-parse", "HEAD")
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() < 0 { // -1 if something had to stop it
		t.Errorf("got %v", err)
	}
	if Committed(folder, "app/a.py") {
		t.Error("Git can't know the file")
	}
}

func readText(t *testing.T, file string) string {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
