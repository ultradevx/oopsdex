package dashboard

import (
	"bytes"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// With these a terminal says that text was pasted. Without them, the first line of a
	// pasted error would look like typed text and the Enter key.
	pasteOn, pasteOff     = "\x1b[?2004h", "\x1b[?2004l"
	pasteStart, pasteStop = "\x1b[200~", "\x1b[201~"

	maxPaste = 1 << 20 // more than that isn't an error message
)

// stroke is a key, or text that the user typed or pasted.
type stroke struct {
	key  Key
	text string
}

var editKeys = map[rune]Key{
	'\r': KeyEnter, '\n': KeyEnter, '\t': KeyTab, 0x7f: KeyErase, 0x08: KeyErase,
	0x01: KeyHome, 0x05: KeyEnd, // Ctrl+A and Ctrl+E, as in a shell
	0x15: KeyEraseAll, 0x17: KeyEraseWord, // Ctrl+U and Ctrl+W
	0x03: KeyQuit, 0x04: KeyQuit, // Ctrl+C and Ctrl+D
	0x16: KeyPaste, // Ctrl+V, if the terminal doesn't paste by itself
}

// typing turns the bytes of a terminal into keys and text.
type typing struct {
	keyReader
	pasting bool
}

func (t *typing) read(input []byte) []stroke {
	// Older Windows terminals don't tell what was pasted. But nobody types two lines at once.
	lines := bytes.Count(bytes.TrimRight(input, "\r\n"), []byte("\r")) + bytes.Count(bytes.TrimRight(input, "\r\n"), []byte("\n"))
	pasted := lines > 0 && !bytes.Contains(input, []byte{esc})

	t.pending = append(t.pending, input...)
	var out []stroke
	text := func(s string) {
		if n := len(out); n > 0 && out[n-1].key == KeyNone {
			out[n-1].text += s
		} else {
			out = append(out, stroke{text: s})
		}
	}
	if pasted && !t.pasting {
		text(pastedText(t.pending))
		t.pending = nil
		return out
	}
	for len(t.pending) > 0 {
		if t.pasting {
			end := bytes.Index(t.pending, []byte(pasteStop))
			if end < 0 {
				if len(t.pending) > maxPaste {
					t.pending = t.pending[:0]
				}
				break
			}
			text(pastedText(t.pending[:end]))
			t.pending, t.pasting = t.pending[end+len(pasteStop):], false
			continue
		}
		if bytes.HasPrefix(t.pending, []byte(pasteStart)) {
			t.pending, t.pasting = t.pending[len(pasteStart):], true
			continue
		}
		if t.pending[0] == esc {
			key, size := nextKey(t.pending)
			if size == 0 {
				break
			}
			t.pending = t.pending[size:]
			if key != KeyNone {
				out = append(out, stroke{key: key})
			}
			continue
		}
		if !utf8.FullRune(t.pending) {
			break
		}
		r, size := utf8.DecodeRune(t.pending)
		t.pending = t.pending[size:]
		if key, ok := editKeys[r]; ok {
			out = append(out, stroke{key: key})
		} else if !unicode.IsControl(r) {
			text(string(r))
		}
	}
	return out
}

// pastedText keeps the lines of a text, and leaves out what isn't text.
func pastedText(b []byte) string {
	s := strings.NewReplacer("\r\n", "\n", "\r", "\n", "\t", "    ").Replace(string(b))
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' {
			return -1
		}
		return r
	}, s)
}
