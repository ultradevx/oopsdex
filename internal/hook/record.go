package hook

import (
	"bytes"
	"io"
	"os"
	"path"
	"strconv"
	"strings"
	"time"
)

// recorder passes on what a shell and its commands write, without the marks of the hook, and
// saves the output of each command that fails.
type recorder struct {
	to   io.Writer // the real terminal
	mark []byte    // how each mark starts
	file string    // where to save a failed command
	now  func() time.Time
	// moved gets the folder of the shell after each command. Terminals open a new tab in the
	// folder of the program that they see, and that is Oopsdex now.
	moved func(folder string)

	held    []byte // the end of the last text, if a mark could start there
	running bool   // whether a command writes this text, and not the shell
	own     bool   // whether that command is Oopsdex itself
	command string
	output  []byte // the end of what it wrote
}

const (
	keepBytes   = 256 << 10 // of the output of a command
	longestMark = 8 << 10   // a folder can have a long name
)

func (r *recorder) Write(data []byte) (int, error) {
	text := data
	if len(r.held) > 0 {
		text = append(r.held, data...)
		r.held = nil
	}
	for {
		at := bytes.Index(text, r.mark)
		if at < 0 {
			// The rest can be the start of a mark, whose end comes in a moment.
			rest := startOf(text, r.mark)
			r.held = bytes.Clone(text[rest:])
			return len(data), r.pass(text[:rest])
		}
		if err := r.pass(text[:at]); err != nil {
			return 0, err
		}
		text = text[at:]
		end := bytes.IndexByte(text, '\a')
		switch {
		case end >= 0:
			r.read(string(text[len(r.mark):end]))
			text = text[end+1:]
		case len(text) < longestMark:
			r.held = bytes.Clone(text)
			return len(data), nil
		default: // it never ends, so it isn't one
			if err := r.pass(text[:len(r.mark)]); err != nil {
				return 0, err
			}
			text = text[len(r.mark):]
		}
	}
}

// startOf returns where the text could end with the first letters of mark, or its length.
func startOf(text, mark []byte) int {
	for n := min(len(text), len(mark)-1); n > 0; n-- {
		if bytes.HasPrefix(mark, text[len(text)-n:]) {
			return len(text) - n
		}
	}
	return len(text)
}

func (r *recorder) pass(text []byte) error {
	if r.running && !r.own {
		r.output = append(r.output, text...)
		if len(r.output) > 2*keepBytes { // not after each letter
			r.output = append([]byte(nil), r.output[len(r.output)-keepBytes:]...)
		}
	}
	if len(text) == 0 {
		return nil
	}
	_, err := r.to.Write(text)
	return err
}

// read handles a mark: "start;npm run build" or "end;1;/home/ana/shop".
func (r *recorder) read(mark string) {
	kind, rest, _ := strings.Cut(mark, ";")
	switch kind {
	case "start":
		r.running, r.command, r.output = true, strings.TrimSpace(rest), nil
		// Its answer must not take the place of the error.
		name, _, _ := strings.Cut(r.command, " ")
		r.own = path.Base(name) == "oopsdex"
	case "end":
		number, folder, _ := strings.Cut(rest, ";")
		code, err := strconv.Atoi(number)
		if r.running && !r.own && err == nil && code != 0 {
			if output := plain(r.output); strings.TrimSpace(output) != "" {
				f := Failed{Command: r.command, Code: code, Time: r.now(), Output: output}
				if err := f.save(r.file); err != nil {
					os.Remove(r.file) // an old error would be wrong now
				}
			}
		}
		r.running, r.output = false, nil
		if folder != "" && r.moved != nil {
			r.moved(folder)
		}
	}
}

// plain returns the text that somebody would read on the screen: without colors, and with a
// progress bar on lines of its own. What a program like vim shows on a screen of its own is
// left out.
func plain(output []byte) string {
	if len(output) > keepBytes {
		output = output[len(output)-keepBytes:]
	}
	if at := bytes.IndexByte(output, '\n'); len(output) == keepBytes && at >= 0 {
		output = output[at+1:] // the start of this line is missing
	}
	var out strings.Builder
	otherScreen := false
	for i := 0; i < len(output); i++ {
		c := output[i]
		switch {
		case c == '\x1b' && i+1 < len(output):
			n, code := escape(output[i:])
			i += n - 1
			switch code {
			case "?1049h", "?1047h", "?47h":
				otherScreen = true
			case "?1049l", "?1047l", "?47l":
				otherScreen = false
			}
		case otherScreen:
		case c == '\r':
			if i+1 < len(output) && output[i+1] != '\n' && output[i+1] != '\r' {
				out.WriteByte('\n')
			}
		case c == '\n', c == '\t', c >= ' ' && c != 0x7f:
			out.WriteByte(c)
		}
	}
	return strings.ToValidUTF8(out.String(), "\uFFFD")
}

// escape returns the length of the code of a terminal at the start of the text, and for one like
// "\x1b[?1049h" also what is behind the "[".
func escape(text []byte) (length int, code string) {
	switch text[1] {
	case '[':
		for i := 2; i < len(text); i++ {
			if text[i] >= 0x40 && text[i] <= 0x7e {
				return i + 1, string(text[2 : i+1])
			}
		}
		return len(text), ""
	case ']', 'P', '_', '^', 'X': // a text, like the title of the window
		for i := 2; i < len(text); i++ {
			if text[i] == '\a' {
				return i + 1, ""
			}
			if text[i] == '\x1b' && i+1 < len(text) && text[i+1] == '\\' {
				return i + 2, ""
			}
		}
		return len(text), ""
	case '(', ')', '*', '+', '#', '%': // one more letter, like the alphabet
		return min(3, len(text)), ""
	}
	return 2, ""
}
