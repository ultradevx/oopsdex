package logs

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
)

// maxFailures is how many times in a row a log may be unreadable. On Windows, another
// program can lock a file for a moment.
const maxFailures = 10

// markSize is how much of the start and of the end of a log Tail remembers, to notice that it
// was written again.
const markSize = 512

// Follow calls fn for every line that a program adds to a log. It starts at the end of
// the log, or waits for it if it isn't there yet. If the log is emptied, written again or
// replaced by a new one, it goes on with the new text.
//
// It calls wait when there is nothing new, and ends when wait returns false. As in
// EachLine, pieces of one very long line share a number. The first new line is number 1.
func Follow(path string, wait func() bool, fn func(number int, line []byte)) error {
	t, err := NewTail(path)
	if err != nil {
		return err
	}
	return t.Follow(wait, fn)
}

// NewTail remembers where a log ends now. So the caller can start a program that writes
// to it, and be sure that Follow gets everything that the program adds.
func NewTail(path string) (*Tail, error) {
	t := &Tail{path: path}
	return t, t.skipOld()
}

// Follow is like the function Follow, but starts where the log ended at NewTail.
func (t *Tail) Follow(wait func() bool, fn func(number int, line []byte)) error {
	t.wait = wait
	last := 0
	for !t.stopped {
		t.ended = false
		before := last
		err := EachLine(t, func(number int, line []byte) {
			last = before + number
			fn(last, line)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// Tail reads what is added to a log. At the end of the log, it waits for more. It ends when
// the log starts again or is replaced, because the new text can have another encoding.
//
// The log is only open for a moment each time. On Windows, an app can't rename or delete
// its log while somebody has it open.
type Tail struct {
	// SameAgain says that a log which was written again with exactly the same text counts as
	// new, like the one of a command that fails twice in the same way. Only the time of the
	// file shows that, so this is for a program that starts and ends while Tail reads.
	SameAgain bool

	path    string
	wait    func() bool
	mark    []byte      // says that the log is UTF-16; it comes before the new text
	file    os.FileInfo // the log that is being read, or nil if there was none yet
	offset  int64       // everything before it was read
	start   []byte      // the first bytes of the log, at most markSize
	end     []byte      // the last ones before offset, at most markSize
	added   bool        // there was new text since NewTail
	touched bool        // the log has a new time, but the same text
	failed  int         // how many times in a row the log couldn't be read
	ended   bool
	stopped bool // wait returned false
}

// skipOld goes to the end of the log.
func (t *Tail) skipOld() error {
	info, err := t.stat()
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	f, err := os.Open(t.path)
	if err != nil {
		return err
	}
	defer f.Close()
	t.file, t.offset = info, info.Size()

	start := make([]byte, 2)
	if n, _ := f.ReadAt(start, 0); n == 2 && (bytes.Equal(start, []byte{0xFF, 0xFE}) || bytes.Equal(start, []byte{0xFE, 0xFF})) {
		t.mark = start
		t.offset -= t.offset % 2 // not in the middle of a character
	}
	t.start = make([]byte, min(t.offset, markSize))
	t.end = make([]byte, len(t.start))
	if _, err := f.ReadAt(t.start, 0); err != nil && err != io.EOF {
		return err
	}
	if _, err := f.ReadAt(t.end, t.offset-int64(len(t.end))); err != nil && err != io.EOF {
		return err
	}
	return nil
}

// remember keeps the first and the last bytes of what was read, before offset changes.
func (t *Tail) remember(text []byte) {
	if missing := markSize - len(t.start); missing > 0 && int64(len(t.start)) == t.offset {
		t.start = append(t.start, text[:min(len(text), missing)]...)
	}
	t.end = append(t.end, text[max(0, len(text)-markSize):]...)
	t.end = append(t.end[:0], t.end[max(0, len(t.end)-markSize):]...)
}

// startsAgain reports whether the log has other text now where Tail has read already. Some
// programs empty their log and write it again, and the new one can be longer than the old.
func (t *Tail) startsAgain(f io.ReaderAt) (bool, error) {
	for _, mark := range []struct {
		text []byte
		at   int64
	}{{t.start, 0}, {t.end, t.offset - int64(len(t.end))}} {
		now := make([]byte, len(mark.text))
		if n, err := f.ReadAt(now, mark.at); err != nil && err != io.EOF {
			return false, err
		} else if !bytes.Equal(now[:n], mark.text) {
			return true, nil
		}
	}
	return false, nil
}

func (t *Tail) Read(p []byte) (int, error) {
	if len(t.mark) > 0 {
		n := copy(p, t.mark)
		t.mark = t.mark[n:]
		return n, nil
	}
	for !t.ended {
		n, err := t.next(p)
		if n > 0 || err != nil {
			return n, err
		}
		if !t.ended && !t.wait() {
			t.ended, t.stopped = true, true
		}
	}
	return 0, io.EOF
}

// next reads new text, if there is any.
func (t *Tail) next(p []byte) (int, error) {
	n, err := t.readNew(p)
	switch {
	case err == nil:
		t.failed = 0
	case errors.Is(err, fs.ErrNotExist): // it isn't there yet, or the app is replacing it
		return 0, nil
	default:
		if t.failed++; t.failed < maxFailures {
			return 0, nil
		}
	}
	return n, err
}

// stat returns the size of the log, and which file it is.
func (t *Tail) stat() (os.FileInfo, error) {
	info, err := os.Stat(t.path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s isn't a normal file", t.path)
	}
	// On Windows, Go looks up which file it is only when it's compared. Do that now,
	// because later there can be another one with this name.
	os.SameFile(info, info)
	return info, nil
}

func (t *Tail) readNew(p []byte) (int, error) {
	info, err := t.stat()
	if err != nil {
		return 0, err
	}
	replaced := t.file != nil && !os.SameFile(t.file, info)
	written := t.file == nil || !info.ModTime().Equal(t.file.ModTime()) || info.Size() != t.file.Size()
	if replaced || info.Size() < t.offset {
		t.file = info
		t.restart()
		return 0, nil
	}
	if info.Size() == t.offset && !written && !t.touched {
		return 0, nil
	}
	f, err := os.Open(t.path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	again, err := t.startsAgain(f)
	if err != nil {
		return 0, err
	}
	t.file = info
	if again || t.touched && !written {
		t.restart()
		return 0, nil
	}
	// Wait for the next look: while a program adds text, a file can get its new time a moment
	// before its new size.
	t.touched = t.SameAgain && written && !t.added && t.offset > 0 && info.Size() == t.offset
	n, err := f.ReadAt(p[:min(int64(len(p)), info.Size()-t.offset)], t.offset)
	t.remember(p[:n])
	t.offset += int64(n)
	t.added = t.added || n > 0
	if err == io.EOF {
		err = nil
	}
	return n, err
}

// restart goes back to the start of the log, which has new text.
func (t *Tail) restart() {
	t.offset, t.start, t.end = 0, nil, nil
	t.added, t.touched, t.ended = true, false, true
}
