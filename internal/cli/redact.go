package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
	"github.com/ultradevx/oopsdex/internal/redact"
)

// maxJoined is how much of one very long line is put together again before it is
// redacted. The log reader gives it in pieces, and a secret can be cut in two at the end
// of a piece. Longer lines are redacted piece by piece.
const maxJoined = 4 << 20

// runRedact writes a log with its secrets and personal data hidden, so it can be shared.
// It never changes the log itself.
func runRedact(args []string, checks []handbook.Check, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	var inputs []string
	output := ""
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--output" || a == "-o":
			if i+1 == len(args) || args[i+1] == "" || strings.HasPrefix(args[i+1], "-") {
				return 0, errors.New("--output needs a file, like: oopsdex redact app.log --output safe.log")
			}
			i++
			output = args[i]
		case strings.HasPrefix(a, "--output="):
			output = strings.TrimPrefix(a, "--output=")
		case strings.HasPrefix(a, "-") && a != "-":
			return 0, fmt.Errorf("unknown option %s", a)
		default:
			inputs = append(inputs, a)
		}
	}
	if len(inputs) > 1 {
		return 0, errors.New("redact reads one log at a time. Give one file, or - for what you pipe in")
	}

	in, name := stdin, ""
	if len(inputs) == 1 && inputs[0] != "-" {
		name = inputs[0]
		f, err := os.Open(name)
		if errors.Is(err, os.ErrNotExist) {
			return 0, fmt.Errorf("there is no file called %q", name)
		}
		if err != nil {
			return 0, err
		}
		defer f.Close()
		if info, err := f.Stat(); err == nil && info.IsDir() {
			return 0, isFolder(name)
		}
		in = f
	} else if f, ok := stdin.(*os.File); ok && isTerminal(f) {
		fmt.Fprintln(stderr, "Paste the log, then press Ctrl+D (on Windows: Ctrl+Z, then Enter). Or give a file: oopsdex redact app.log")
	}

	out := stdout
	if output != "" {
		if name != "" && sameFile(name, output) {
			return 0, errors.New("--output is the log itself. Give another file, so that the log stays as it is")
		}
		f, err := os.Create(output)
		if err != nil {
			return 0, err
		}
		defer f.Close()
		out = f
	}

	r := redact.New(checks)
	if err := redactLines(in, out, r); err != nil {
		if errors.Is(err, logs.ErrDamaged) && name != "" {
			err = fmt.Errorf("%s: %w", name, err)
		}
		return 0, err
	}
	if f, ok := out.(*os.File); ok && output != "" {
		if err := f.Close(); err != nil {
			return 0, err
		}
	}
	fmt.Fprintln(stderr, summary(r.Counts))
	return exitOK, nil
}

// redactLines copies the lines of a log, redacted. A line ends with \n, also if it ended
// with \r\n, and terminal colors are gone, as everywhere in Oopsdex.
func redactLines(in io.Reader, out io.Writer, r *redact.Redactor) error {
	w := bufio.NewWriter(out)
	var line []byte
	current := 0
	flush := func(end bool) {
		w.WriteString(r.Line(string(line)))
		if end {
			w.WriteByte('\n')
		}
		line = line[:0]
	}
	err := logs.EachLine(in, func(number int, piece []byte) {
		if number != current {
			if current != 0 {
				flush(true)
			}
			current = number
		} else if len(line) >= maxJoined {
			flush(false)
		}
		line = append(line, piece...)
	})
	if current != 0 {
		flush(true)
	}
	if err != nil {
		return err
	}
	return w.Flush()
}

func sameFile(a, b string) bool {
	x, errA := os.Stat(a)
	y, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(x, y)
}

// summary says what was hidden, and that a person must still look.
func summary(c redact.Counts) string {
	var parts []string
	for _, p := range []struct {
		n           int
		one, plural string
	}{
		{c.Secrets, "secret", "secrets"},
		{c.Emails, "email address", "email addresses"},
		{c.IPs, "public IP address", "public IP addresses"},
		{c.Users, "user name in a path", "user names in paths"},
	} {
		switch p.n {
		case 0:
		case 1:
			parts = append(parts, "1 "+p.one)
		default:
			parts = append(parts, fmt.Sprintf("%d %s", p.n, p.plural))
		}
	}
	const look = "Read it before you share it: Oopsdex can miss secrets that it doesn't know."
	switch len(parts) {
	case 0:
		return "oopsdex: found no secrets, email addresses or public IP addresses. " + look
	case 1:
		return "oopsdex: hid " + parts[0] + ". " + look
	}
	return "oopsdex: hid " + strings.Join(parts[:len(parts)-1], ", ") + " and " + parts[len(parts)-1] + ". " + look
}
