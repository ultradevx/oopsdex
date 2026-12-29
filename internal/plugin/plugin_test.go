package plugin

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

// built has the example and a plugin that does what it must not do. They are compiled only once.
var built = sync.OnceValues(func() (map[string][]byte, error) {
	dir, err := os.MkdirTemp("", "oopsdex-plugins")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	files := map[string][]byte{}
	for name, folder := range map[string]string{"empty-catch": "../../examples/plugins/empty-catch", "strange": "./testdata/strange"} {
		cmd := exec.Command("go", "build", "-buildmode=c-shared", "-o", filepath.Join(dir, name+".wasm"), folder)
		cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm")
		if out, err := cmd.CombinedOutput(); err != nil {
			return nil, fmt.Errorf("%w: %s", err, out)
		}
		if files[name], err = os.ReadFile(filepath.Join(dir, name+".wasm")); err != nil {
			return nil, err
		}
	}
	return files, nil
})

func open(t *testing.T, name string) *Plugin {
	t.Helper()
	files, err := built()
	if err != nil {
		t.Fatal(err)
	}
	p, err := load("plugins/"+name+".wasm", files[name])
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestEmptyCatch(t *testing.T) {
	p := open(t, "empty-catch")
	if p.Check.ID != "plugin/empty-catch" || p.Check.Title != "An error is caught and thrown away" || !p.Check.Reads("src/a.tsx") || p.Check.Reads("a.go") {
		t.Errorf("the check is %+v", p.Check)
	}
	for text, want := range map[string][]int{
		"":                                nil,
		"try { a() } catch (e) {}":        {1},
		"a\ntry {\n} catch (e)\n{\n\n}\n": {3},
		"try { a() } catch {}\r\ntry { a() } catch (e) { log(e) }\r\ntry { a() } catch (e) { }":          {1, 3},
		"catch (e) { /* the file can be missing */ }":                                                    nil,
		"// catch (e) {}\n/* catch (e) {}\n*/ 'catch (e) {}' + \"\\\" catch (e) {}\" + `\ncatch (e) {}`": nil,
		"// it's\ncatch (e) {}":        {2},
		"promise.catch(() => {})":      nil,
		"catching {} mycatch {} catch": nil,
	} {
		if got, err := p.Lines("a.js", []byte(text)); err != nil || !slices.Equal(got, want) {
			t.Errorf("%q: found %v (%v), not %v", text, got, err, want)
		}
	}
	// A file with 1 MB is the largest that Oopsdex reads.
	large := strings.Repeat("function a() { return \"text\" } // comment\n", 1<<20/43) + "catch {}"
	if got, err := p.Lines("large.js", []byte(large)); err != nil || len(got) != 1 {
		t.Errorf("a large file: %v (%v)", got, err)
	}
	t.Logf("%d million steps for 1 MB", p.program.Used()/1_000_000)
}

func TestSandbox(t *testing.T) {
	text := []byte("a\nb\nc\nd\ne\nf\ng\n")
	if got, err := open(t, "strange").Lines("world.txt", text); err != nil || len(got) > 0 {
		t.Errorf("a plugin came out of its sandbox. This worked: %v (%v)", got, err)
	}
	if _, err := os.Stat("strange.out"); err == nil {
		t.Error("a plugin wrote a file")
	}
	// Two runs give the same, also with random numbers and the time.
	long := []byte(strings.Repeat("a\n", 1000))
	one, err := open(t, "strange").Lines("random.txt", long)
	two, err2 := open(t, "strange").Lines("random.txt", long)
	if err != nil || err2 != nil || !slices.Equal(one, two) {
		t.Errorf("two runs gave %v and %v (%v, %v)", one, two, err, err2)
	}
}

func TestBrokenPlugins(t *testing.T) {
	for name, want := range map[string]string{
		"forever.txt": "it ran for too long",
		"memory.txt":  "out of memory",
		"crash.txt":   "It said: panic: assignment to entry in nil map",
		"exit.txt":    "it ended itself with the code 3",
		"deep.txt":    "its functions call each other too often",
		"json.txt":    `must give the numbers of lines, like [3, 17], but gave "nothing [2J"`,
		"line.txt":    "it found a problem in line 99, but the file has 2 lines",
		"outside.txt": `its function "check" gives a text outside of its memory`,
		"huge.txt":    `its function "check" gives a text with more than 1 MB`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := open(t, "strange")
			if got, err := p.Lines("good.txt", []byte("a\nb")); err != nil || !slices.Equal(got, []int{1, 2}) {
				t.Errorf("before: %v, %v", got, err)
			}
			_, err := p.Lines(name, []byte("a\nb\n"))
			if err == nil || !strings.Contains(err.Error(), want) || !strings.HasSuffix(err.Error(), "That was in "+name) {
				t.Errorf("the error is %v", err)
			}
			if strings.ContainsAny(fmt.Sprint(err), "\x1b\n") {
				t.Errorf("%q could change the terminal", err)
			}
			if _, again := p.Lines("good.txt", nil); again == nil || again.Error() != err.Error() {
				t.Errorf("it ran again: %v", again)
			}
		})
	}
	p := open(t, "strange")
	if p.Check.Title != "Strange[2J" {
		t.Errorf("the title is %q", p.Check.Title)
	}
	for _, line := range strings.Split(p.Check.Risk, "\n") {
		if len(line) > 90 {
			t.Errorf("a line with %d letters: %s", len(line), line)
		}
	}
	p.steps = maxTotal
	if _, err := p.Lines("good.txt", nil); err == nil || !strings.Contains(err.Error(), "too long for all files together") {
		t.Errorf("too much work gave %v", err)
	}
}

func TestAbout(t *testing.T) {
	good := about{Title: "T", Files: []string{"*.js"}, Risk: "R", Fix: "F", Links: []string{"https://example.com/a"}}
	if c, err := good.check("a/My Check_2.wasm"); err != nil || c.ID != "plugin/my-check-2" {
		t.Errorf("%+v, %v", c, err)
	}
	for want, change := range map[string]func(a *about){
		`gives no "title"`:      func(a *about) { a.Title = " \x1b" },
		`gives no "risk"`:       func(a *about) { a.Risk = "" },
		`gives no "fix"`:        func(a *about) { a.Fix = "\n" },
		`has 91 letters`:        func(a *about) { a.Title = strings.Repeat("ü", 91) },
		`gives no "files"`:      func(a *about) { a.Files = nil },
		`has the pattern "[a"`:  func(a *about) { a.Files = []string{"[a"} },
		`must start with https`: func(a *about) { a.Links = []string{"javascript:alert(1)"} },
	} {
		a := good
		change(&a)
		if _, err := a.check("a.wasm"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
}

func TestNotPlugins(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.wasm")
	for content, want := range map[string]string{
		"":                                  "this isn't a WebAssembly file",
		"#!/bin/sh\necho hello":             "this isn't a WebAssembly file",
		"\x00asm\x01\x00\x00\x00":           "it isn't a plugin for Oopsdex",
		"\x00asm\x0d\x00\x01\x00":           "another kind of WebAssembly",
		"\x00asm\x01\x00\x00\x00\x01\xff":   "the file ends too early",
		strings.Repeat("\x00", 8<<20) + "a": "larger than 8 MB",
	} {
		if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Open(file); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%.20q: %v", content, err)
		}
	}
	if _, err := Open(dir); err == nil {
		t.Error("a folder is a plugin")
	}
}
