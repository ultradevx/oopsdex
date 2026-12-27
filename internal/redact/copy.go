package redact

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/ultradevx/oopsdex/internal/logs"
)

// maxJoined is how much of one very long line is put together again before it is
// redacted. The log reader gives it in pieces, and a secret can be cut in two at the end
// of a piece. Longer lines are redacted piece by piece.
const maxJoined = 4 << 20

// Copy writes the lines of a log, redacted. A line ends with \n, also if it ended
// with \r\n, and terminal colors are gone, as everywhere in Oopsdex.
func Copy(in io.Reader, out io.Writer, r *Redactor) error {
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

// Summary says what was hidden, and that a person must still look.
func Summary(c Counts) string {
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
		return "Found no secrets, email addresses or public IP addresses. " + look
	case 1:
		return "Hid " + parts[0] + ". " + look
	}
	return "Hid " + strings.Join(parts[:len(parts)-1], ", ") + " and " + parts[len(parts)-1] + ". " + look
}
