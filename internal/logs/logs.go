// Package logs reads log files of any size and encoding, line by line.
package logs

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"regexp"
	"unicode/utf16"
	"unicode/utf8"
)

// MaxPiece is the most text handled at once. A longer line (some logs put
// megabytes on one line) is read in pieces, so memory use stays small.
const MaxPiece = 64 * 1024

// ErrDamaged means that a compressed log can't be read to its end.
var ErrDamaged = errors.New("this compressed log (.gz) is damaged or incomplete")

// EachLine calls fn for every line of a log, without loading the whole log
// into memory. Pieces of one very long line share a line number. The slice is
// only valid during the call.
func EachLine(r io.Reader, fn func(number int, line []byte)) error {
	return eachLine(decoded(r), func(number int, line []byte) { fn(number, clean(line)) })
}

// RawLines is like EachLine, but gives each line as it is, with the control characters in it. It also
// doesn't unpack a compressed file: a script runs as it is.
func RawLines(r io.Reader, fn func(number int, line []byte)) error {
	return eachLine(asUTF8(bufio.NewReaderSize(r, MaxPiece)), fn)
}

// Text reads a text as UTF-8, also if it is UTF-16.
func Text(r io.Reader) io.Reader { return asUTF8(bufio.NewReaderSize(r, MaxPiece)) }

func eachLine(br *bufio.Reader, fn func(number int, line []byte)) error {
	number := 1
	for {
		line, err := br.ReadSlice('\n')
		if len(line) > 0 {
			fn(number, bytes.TrimRight(line, "\r\n"))
		}
		switch {
		case err == nil:
			number++
		case errors.Is(err, bufio.ErrBufferFull):
			// The rest of this line comes next, with the same number.
		case errors.Is(err, io.EOF):
			return nil
		default:
			return err
		}
	}
}

// decoded reads a log as UTF-8, also if it is compressed or has another encoding.
func decoded(r io.Reader) *bufio.Reader {
	br := bufio.NewReaderSize(r, MaxPiece)
	if start, _ := br.Peek(2); bytes.Equal(start, []byte{0x1F, 0x8B}) { // what every .gz file starts with
		br = bufio.NewReaderSize(&gzipReader{src: br}, MaxPiece)
	}
	return asUTF8(br)
}

func asUTF8(br *bufio.Reader) *bufio.Reader {
	bom, _ := br.Peek(3)
	switch {
	case bytes.HasPrefix(bom, []byte{0xEF, 0xBB, 0xBF}):
		br.Discard(3)
	case bytes.HasPrefix(bom, []byte{0xFF, 0xFE}): // what ">" writes in Windows PowerShell
		br.Discard(2)
		br = bufio.NewReaderSize(&utf16Reader{src: br}, MaxPiece)
	case bytes.HasPrefix(bom, []byte{0xFE, 0xFF}):
		br.Discard(2)
		br = bufio.NewReaderSize(&utf16Reader{src: br, bigEndian: true}, MaxPiece)
	}
	return br
}

// gzipReader unpacks a compressed log while reading.
type gzipReader struct {
	src *bufio.Reader
	gz  *gzip.Reader // nil until the first read
}

func (g *gzipReader) Read(p []byte) (n int, err error) {
	if g.gz == nil {
		if g.gz, err = gzip.NewReader(g.src); err != nil {
			return 0, ErrDamaged
		}
	}
	n, err = g.gz.Read(p)
	if err != nil && err != io.EOF {
		err = ErrDamaged
	}
	return n, err
}

// utf16Reader converts UTF-16 text to UTF-8 while reading.
type utf16Reader struct {
	src       *bufio.Reader
	bigEndian bool
	pending   []byte
}

func (u *utf16Reader) Read(p []byte) (int, error) {
	for len(u.pending) < len(p) {
		unit, err := u.unit()
		if err != nil {
			if len(u.pending) > 0 {
				break
			}
			return 0, err
		}
		r := rune(unit)
		if utf16.IsSurrogate(r) {
			second, err := u.unit()
			if err != nil {
				second = 0
			}
			r = utf16.DecodeRune(r, rune(second))
		}
		u.pending = utf8.AppendRune(u.pending, r)
		// Don't wait for more while a log is followed: give what is here.
		if u.src.Buffered() < 2 {
			break
		}
	}
	n := copy(p, u.pending)
	u.pending = append(u.pending[:0], u.pending[n:]...)
	return n, nil
}

func (u *utf16Reader) unit() (uint16, error) {
	var b [2]byte
	if _, err := io.ReadFull(u.src, b[:]); err != nil {
		if errors.Is(err, io.ErrUnexpectedEOF) {
			err = io.EOF // half a character at the end of a cut-off file
		}
		return 0, err
	}
	if u.bigEndian {
		b[0], b[1] = b[1], b[0]
	}
	return uint16(b[0]) | uint16(b[1])<<8, nil
}

// clean removes terminal color codes, which would otherwise sit in the middle
// of an error message, and other control characters, so that printing a line
// from a log can't control the user's terminal.
func clean(line []byte) []byte {
	line = withoutWrittenColors(line)
	if !hasControl(line) {
		return line
	}
	out := make([]byte, 0, len(line))
	for i := 0; i < len(line); {
		if line[i] == 0x1b && i+1 < len(line) {
			switch line[i+1] {
			case '[': // a color or cursor code, ending in a letter
				i += 2
				for i < len(line) && (line[i] < '@' || line[i] > '~') {
					i++
				}
				i++ // the letter that ends the code
				continue
			case '(', ')': // which character set to use, like the (B of tput sgr0
				i += 3 // ESC, the bracket and one letter
				continue
			case ']': // a title or a link, ending at BEL or ESC \
				i += 2
				for i < len(line) && line[i] != 0x07 &&
					!(line[i] == 0x1b && i+1 < len(line) && line[i+1] == '\\') {
					i++
				}
				if i < len(line) && line[i] == 0x1b {
					i++ // the backslash after ESC
				}
				i++ // BEL, or past the end of a cut-off code
				continue
			}
		}
		r, size := utf8.DecodeRune(line[i:])
		if !isControl(r) {
			// Byte by byte, because bytes that were apart can now be next to each other
			// and be a control character together, like \xc2 and \x80.
			for _, b := range line[i : i+size] {
				out = append(out, b)
				if last, n := utf8.DecodeLastRune(out); isControl(last) {
					out = out[:len(out)-n]
				}
			}
		}
		i += size
	}
	return out
}

// writtenColor finds a color code that is written out with the letters ^ and [. Some tools of CI
// systems write the control character like this.
var writtenColor = regexp.MustCompile(`\^\[\[[\d;]*[mK]`)

func withoutWrittenColors(line []byte) []byte {
	if !bytes.Contains(line, []byte("^[[")) {
		return line
	}
	return writtenColor.ReplaceAll(line, nil)
}

func isControl(r rune) bool {
	return r < 0x20 && r != '\t' || r >= 0x7f && r < 0xa0
}

// hasControl looks for a character with isControl. It reads bytes instead of characters, because
// it runs for every line of a log. From 0x80 on, these characters are two bytes in UTF-8.
func hasControl(line []byte) bool {
	for i, b := range line {
		if b < 0x20 && b != '\t' || b == 0x7f || b == 0xc2 && i+1 < len(line) && line[i+1] >= 0x80 && line[i+1] < 0xa0 {
			return true
		}
	}
	return false
}

// MaxExcerpt is how many characters of a line are shown to the user.
const MaxExcerpt = 160

// Excerpt shortens a line so that it can be shown.
func Excerpt(line []byte) string { return Shorten(line, MaxExcerpt) }

// Shorten cuts a line that has more characters than that, and adds a … as a sign.
func Shorten(line []byte, most int) string {
	count := 0
	for i := range string(line) {
		if count == most {
			return string(line[:i]) + "…"
		}
		count++
	}
	return string(line)
}

// Clean makes a text from inside a line, like one in JSON, as clean as the lines of EachLine.
func Clean(text []byte) []byte { return clean(text) }
