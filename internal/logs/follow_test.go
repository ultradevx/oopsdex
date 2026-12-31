package logs

import (
	"bufio"
	"encoding/binary"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// follow reads a log and does the next step each time when there is nothing new. So the
// steps are the app, and no test has to wait.
func follow(t *testing.T, path string, steps ...func()) (lines []string, numbers []int, waits int, err error) {
	t.Helper()
	err = Follow(path, func() bool {
		if waits == len(steps) {
			return false
		}
		steps[waits]()
		waits++
		return true
	}, func(number int, line []byte) {
		lines = append(lines, string(line))
		numbers = append(numbers, number)
	})
	return lines, numbers, waits, err
}

// app writes to a log like a real one: it keeps the file open.
type app struct {
	t    *testing.T
	path string
	file *os.File
}

func newApp(t *testing.T, old string) *app {
	a := &app{t: t, path: filepath.Join(t.TempDir(), "app.log")}
	a.open()
	a.write(old)
	t.Cleanup(func() { a.file.Close() })
	return a
}

func (a *app) must(err error) {
	a.t.Helper()
	if err != nil {
		a.t.Fatal(err)
	}
}

func (a *app) open() {
	var err error
	a.file, err = os.OpenFile(a.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	a.must(err)
}

func (a *app) write(text string) {
	_, err := a.file.WriteString(text)
	a.must(err)
}

func (a *app) writes(text string) func() { return func() { a.write(text) } }

// rewrites empties the log and writes it again, like "command > app.log" does.
func (a *app) rewrites(text string) func() {
	return func() {
		a.must(os.Truncate(a.path, 0))
		a.write(text)
	}
}

func nothing() {}

// same is longer than what Tail remembers of the start of a log.
var same = strings.Repeat("the same line in each run\n", 2*markSize/20)

func TestFollow(t *testing.T) {
	for name, tt := range map[string]struct {
		old   string
		steps func(a *app) []func()
		want  []string
	}{
		"starts at the end": {"old\n", func(a *app) []func() {
			return []func(){nothing, a.writes("new\n"), nothing, a.writes("newer\nnewest\n")}
		}, []string{"new", "newer", "newest"}},
		"line in two parts": {"old\n", func(a *app) []func() {
			return []func(){a.writes("first ha"), nothing, a.writes("lf\r"), a.writes("\nnext\n")}
		}, []string{"first half", "next"}},
		"emptied": {"old and long\n", func(a *app) []func() {
			return []func(){a.writes("one\n"), func() { a.must(os.Truncate(a.path, 0)) }, a.writes("two\n")}
		}, []string{"one", "two"}},
		"emptied and written before we look": {"old and long\n", func(a *app) []func() {
			return []func(){func() { a.must(os.Truncate(a.path, 0)); a.write("two\n") }}
		}, []string{"two"}},
		"written again with the same length": {"old one\nold two\n", func(a *app) []func() {
			return []func(){a.rewrites("new one\nnew two\n"), a.writes("new three\n")}
		}, []string{"new one", "new two", "new three"}},
		"written again and longer": {"old\n", func(a *app) []func() {
			return []func(){a.writes("one\n"), a.rewrites("this is longer than all of the old one\n")}
		}, []string{"one", "this is longer than all of the old one"}},
		"written again with the same start": {same + "old end\n", func(a *app) []func() {
			return []func(){a.rewrites(same + "new end\nand more\n")}
		}, append(strings.Split(strings.TrimSpace(same), "\n"), "new end", "and more")},
		"written again after a lot of new text": {"old\n", func(a *app) []func() {
			return []func(){a.writes(same + "one\n"), a.rewrites("old\n" + same + "two\nthree\n")}
		}, slices.Concat(strings.Split(same+"one", "\n"), []string{"old"}, strings.Split(same+"two\nthree", "\n"))},
		"only a new time": {"old\n", func(a *app) []func() {
			return []func(){func() { a.must(os.Chtimes(a.path, time.Time{}, time.Now().Add(time.Hour))) }, nothing, a.writes("new\n")}
		}, []string{"new"}},
		"replaced by a longer one": {"old\n", func(a *app) []func() {
			// On Windows, this also proves that the log isn't kept open: renaming it would fail.
			return []func(){a.writes("one\nno end"), func() {
				a.file.Close()
				a.must(os.Rename(a.path, a.path+".1"))
				a.open()
				a.write("this is longer than the old one\n")
			}, a.writes("two\n")}
		}, []string{"one", "no end", "this is longer than the old one", "two"}},
		"replaced slowly": {"old\n", func(a *app) []func() {
			return []func(){func() {
				a.file.Close()
				a.must(os.Rename(a.path, a.path+".1"))
			}, nothing, func() { a.open(); a.write("new\n") }}
		}, []string{"new"}},
		"replaced by another encoding": {"old\n", func(a *app) []func() {
			return []func(){func() {
				a.file.Close()
				a.must(os.Rename(a.path, a.path+".1"))
				a.open()
				a.write(string(toUTF16("سێیەم\n", binary.LittleEndian)))
			}}
		}, []string{"سێیەم"}},
		"utf-16": {string(toUTF16("old\n", binary.LittleEndian)), func(a *app) []func() {
			text := string(toUTF16("سێیەم 🚧\nnext\n", binary.LittleEndian)[2:])
			return []func(){a.writes(text[:5]), a.writes(text[5:])} // cut in the middle of a letter
		}, []string{"سێیەم 🚧", "next"}},
	} {
		t.Run(name, func(t *testing.T) {
			a := newApp(t, tt.old)
			lines, numbers, _, err := follow(t, a.path, tt.steps(a)...)
			if err != nil || !reflect.DeepEqual(lines, tt.want) {
				t.Errorf("got %q, want %q, error %v", lines, tt.want, err)
			}
			for i, n := range numbers {
				if n != i+1 {
					t.Errorf("the numbers should go on after a change of the log, got %v", numbers)
				}
			}
		})
	}
}

// A command that fails twice in the same way writes the same log again. Its time is the only
// difference, and "run --log" must notice it.
func TestSameAgain(t *testing.T) {
	later := func(a *app) { a.must(os.Chtimes(a.path, time.Time{}, time.Now().Add(time.Hour))) }
	for name, tt := range map[string]struct {
		steps func(a *app) []func()
		want  []string
	}{
		"same text": {func(a *app) []func() {
			return []func(){nothing, func() { a.rewrites("one\ntwo\n")(); later(a) }, nothing}
		}, []string{"one", "two"}},
		"nothing happened": {func(a *app) []func() { return []func(){nothing, nothing, nothing} }, nil},
		"the new time comes before the new text": {func(a *app) []func() {
			return []func(){func() { later(a) }, a.writes("three\n"), nothing, nothing}
		}, []string{"three"}},
		"a new time after new text": {func(a *app) []func() {
			return []func(){a.writes("three\n"), func() { later(a) }, nothing, nothing}
		}, []string{"three"}},
	} {
		t.Run(name, func(t *testing.T) {
			a := newApp(t, "one\ntwo\n")
			tail, err := NewTail(a.path)
			if err != nil {
				t.Fatal(err)
			}
			tail.SameAgain = true
			steps := tt.steps(a)
			var lines []string
			err = tail.Follow(func() bool {
				if len(steps) == 0 {
					return false
				}
				steps[0]()
				steps = steps[1:]
				return true
			}, func(_ int, line []byte) { lines = append(lines, string(line)) })
			if err != nil || !reflect.DeepEqual(lines, tt.want) {
				t.Errorf("got %q, want %q, error %v", lines, tt.want, err)
			}
		})
	}
}

func TestFollowWaitsForTheLog(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logs", "app.log")
	lines, _, _, err := follow(t, path, nothing,
		func() { os.Mkdir(filepath.Dir(path), 0o755) },
		func() { os.WriteFile(path, []byte("first\n"), 0o644) })
	if err != nil || !reflect.DeepEqual(lines, []string{"first"}) {
		t.Errorf("got %q, error %v", lines, err)
	}
}

func TestFollowLongLine(t *testing.T) {
	a := newApp(t, "")
	lines, numbers, _, err := follow(t, a.path, a.writes(strings.Repeat("x", MaxPiece+1)), a.writes("\nnext\n"))
	if err != nil || !reflect.DeepEqual(numbers, []int{1, 1, 2}) || lines[2] != "next" {
		t.Errorf("pieces of a long line should share a number, got %v, error %v", numbers, err)
	}
}

func TestFollowUnreadableLog(t *testing.T) {
	folder := t.TempDir()
	if _, _, _, err := follow(t, folder); err == nil {
		t.Error("a folder should give an error at once")
	}

	path := filepath.Join(folder, "app.log")
	block := func() { os.Mkdir(path, 0o755) } // can't be read, on every system
	lines, _, _, err := follow(t, path, block, nothing, nothing, func() {
		os.Remove(path)
		os.WriteFile(path, []byte("first\n"), 0o644)
	})
	if err != nil || !reflect.DeepEqual(lines, []string{"first"}) {
		t.Errorf("a short problem shouldn't end it, got %q, error %v", lines, err)
	}

	os.Remove(path)
	steps := []func(){block}
	for range 5 * maxFailures {
		steps = append(steps, nothing)
	}
	if _, _, waits, err := follow(t, path, steps...); err == nil || waits != maxFailures {
		t.Errorf("a problem that stays should end it after %d times, got %d, error %v", maxFailures, waits, err)
	}
}

// onePiece gives its text once. Another read would wait forever on a log that is followed.
type onePiece struct {
	t    *testing.T
	text []byte
}

func (o *onePiece) Read(p []byte) (int, error) {
	if len(o.text) == 0 {
		o.t.Fatal("it waits for more text although it has some")
	}
	n := copy(p, o.text)
	o.text = o.text[n:]
	return n, nil
}

func TestUTF16GivesWhatIsThere(t *testing.T) {
	var text []byte
	for _, r := range "boom\n" {
		text = binary.LittleEndian.AppendUint16(text, uint16(r))
	}
	u := &utf16Reader{src: bufio.NewReader(&onePiece{t, text})}
	p := make([]byte, 1024)
	n, err := u.Read(p)
	if err != nil || string(p[:n]) != "boom\n" {
		t.Errorf("got %q, %v", p[:n], err)
	}
}
