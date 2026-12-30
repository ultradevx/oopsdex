package project

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"

	"github.com/ultradevx/oopsdex/internal/logs"
)

// MaxFile is the largest file that is read. Code written by people is smaller;
// bigger files are generated.
const MaxFile = 1 << 20

// ignoreMark in a comment says that somebody looked at the code and it is fine.
var ignoreMark = []byte("oopsdex:ignore")

// markAlone finds more comments than isComment, but only for the mark. In other languages,
// these signs can also start code.
var markAlone = regexp.MustCompile(`(?i)^\s*(?:(?:--|;+|%+|rem) |<%#|` +
	`(?:#+|--|;+|%+|-#|<%--|@\*|\{[#-]-?|\{\{!(?:--)?|<\?php\s+(?:#|//|/\*))?\s*oopsdex:ignore)`)

// Ignores reports which lines the mark in a line is for. At the end of a line with code, it
// counts only for this line. In a comment alone on its line, it counts for the next line too.
func Ignores(file string, line []byte) (this, next bool) {
	this = bytes.Contains(line, ignoreMark)
	return this, this && (isComment(file, line) || markAlone.Match(line))
}

// Code says what ReadCode has read.
type Code struct {
	Files  int      // files that were read
	Unread []string // files that should have been read but couldn't be

	ignored func(Line) // gets the lines with an ignoreMark, or nil
}

// Line is one line of a project's code.
type Line struct {
	File    string // relative to the project, with "/"
	Number  int
	Text    []byte // only valid during the call
	Code    []byte // the same, but with spaces in place of comments like /* */
	Comment bool   // the whole line is a comment
	Whole   []byte // the text of the whole file, also only valid during the call
}

// ReadCode calls line for each line of a project's own code. Installed packages,
// build results, tests, files that aren't text, what is excluded and ignored lines are left
// out. First, it asks reads about each file. Names are relative to the project and use "/".
func ReadCode(root string, exclude Exclude, reads func(name string) bool, line func(Line)) (Code, error) {
	var code Code
	err := exclude.walkCode(root, reads, func(name string) {
		code.Unread = append(code.Unread, name)
	}, func(name, file string) {
		f, err := os.Open(file)
		if err != nil {
			code.Unread = append(code.Unread, name)
			return
		}
		defer f.Close()
		if isText(f) {
			code.read(name, f, line)
		}
	})
	return code, err
}

// List gives the names of the files that ReadCode would open, in the order in which it
// reads them, and the files and folders that it couldn't look at.
func List(root string, exclude Exclude, reads func(name string) bool) (names, unread []string, err error) {
	err = exclude.walkCode(root, reads, func(name string) {
		unread = append(unread, name)
	}, func(name, _ string) {
		names = append(names, name)
	})
	return names, unread, err
}

func (exclude Exclude) walkCode(root string, reads func(name string) bool, unread func(name string), found func(name, file string)) error {
	return exclude.WalkDir(root, func(file string, d fs.DirEntry, err error) error {
		name, _ := filepath.Rel(root, file)
		name = filepath.ToSlash(name)
		if err != nil {
			if file == root {
				return err // the folder itself is missing or unreadable
			}
			unread(name)
			return nil
		}
		if d.IsDir() {
			if file != root && (SkipDir(d.Name()) || IsTestDir(d.Name())) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || IsTestFile(d.Name()) || IsGenerated(name) || !reads(name) {
			return nil
		}
		if info, err := d.Info(); err == nil && info.Size() > MaxFile {
			return nil
		}
		found(name, file)
		return nil
	})
}

// Lines calls line for each line of one file of a project, except for ignored lines. It
// reports whether the file is text. Other files have no lines.
func Lines(name string, content []byte, line func(Line)) (text bool, err error) {
	return LinesWithIgnored(name, content, line, nil)
}

// LinesWithIgnored is like Lines, but calls ignored for each ignored line.
func LinesWithIgnored(name string, content []byte, line, ignored func(Line)) (text bool, err error) {
	f := bytes.NewReader(content)
	if !isText(f) {
		return false, nil
	}
	code := Code{ignored: ignored}
	code.read(name, f, line)
	if len(code.Unread) > 0 {
		err = fmt.Errorf("can't read all of %s", name)
	}
	return true, err
}

// piece is a line in the text of a file, or a part of a very long one.
type piece struct{ number, start, end int }

// read calls line for each line of one file.
func (code *Code) read(name string, f io.Reader, line func(Line)) {
	code.Files++
	// A comment can end many lines later, so this needs the whole file first.
	var text []byte
	var pieces []piece
	err := logs.EachLine(f, func(number int, part []byte) {
		if last := len(pieces) - 1; last >= 0 && pieces[last].number == number {
			text = text[:len(text)-1] // more of the same line
		}
		pieces = append(pieces, piece{number, len(text), len(text) + len(part)})
		text = append(append(text, part...), '\n')
	})
	if err != nil {
		code.Unread = append(code.Unread, name)
	}
	clean := withoutComments(name, text)
	ignoreNext := false
	for _, p := range pieces {
		full, rest := text[p.start:p.end:p.end], clean[p.start:p.end:p.end]
		ignore := ignoreNext
		ignoreThis, next := Ignores(name, full)
		ignoreNext = next
		l := Line{name, p.number, full, rest, isComment(name, rest), text}
		if !ignore && !ignoreThis {
			line(l)
		} else if code.ignored != nil {
			code.ignored(l)
		}
	}
}

// isText looks for a zero byte at the start, like Git does. Text has none, except in UTF-16,
// which begins with a mark. A file that can't be read fails later, with a message.
func isText(f io.ReadSeeker) bool {
	start := make([]byte, 8000)
	n, _ := io.ReadFull(f, start)
	start = start[:n]
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return true
	}
	return bytes.HasPrefix(start, []byte("\xff\xfe")) || bytes.HasPrefix(start, []byte("\xfe\xff")) ||
		bytes.IndexByte(start, 0) < 0
}

// comments are the signs around a comment. Without an end, it goes to the end of the line.
var comments = []struct{ start, end string }{
	{"//", ""}, {"/*", "*/"}, {"* ", ""}, {"# ", ""}, {"<!--", "-->"}, {"{{--", "--}}"}, {"{/*", "*/}"},
}

// hashFile finds files where every "#" at the start of a line is a comment. In others, it can
// be code, like "#[Route]" in PHP.
var hashFile = regexp.MustCompile(`\.(?:py|rb|rake|sh|ya?ml|conf)$|(?:^|/)\.env[^/]*$`)

// isComment reports whether the whole line is a comment, so that code which is
// switched off isn't reported. Code can also come after a comment, like after "/* a */". An
// empty line has nothing to report either.
func isComment(file string, line []byte) bool {
	line = bytes.TrimSpace(line)
	if len(line) == 0 {
		return true
	}
	if bytes.HasPrefix(line, []byte("#")) && hashFile.MatchString(file) {
		return true
	}
	for _, c := range comments {
		rest, ok := bytes.CutPrefix(line, []byte(c.start))
		if !ok {
			continue
		}
		if c.end == "" {
			return true
		}
		_, rest, closed := bytes.Cut(rest, []byte(c.end))
		return !closed || len(bytes.TrimSpace(rest)) == 0 || isComment(file, rest)
	}
	return false
}
