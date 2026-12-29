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
func (r *Redactor) Summary() string {
	return summary(r.Counts, r.Keep)
}

// summary doesn't say that it found no emails or IP addresses if it was told to keep them.
func summary(c Counts, keep Keep) string {
	var parts []string
	for _, p := range []struct {
		n           int
		one, plural string
	}{
		{c.Secrets, "secret", "secrets"},
		{c.Emails, "email address", "email addresses"},
		{c.IPs, "public IP address", "public IP addresses"},
		{c.Users, "user name in a path", "user names in paths"},
		{c.Cards, "card number", "card numbers"},
		{c.IBANs, "IBAN", "IBANs"},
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
		looked := []string{"secrets"}
		if !keep.Emails {
			looked = append(looked, "email addresses")
		}
		if !keep.IPs {
			looked = append(looked, "public IP addresses")
		}
		return "Found no " + list(looked, "or") + ". " + look
	}
	return "Hid " + list(parts, "and") + ". " + look
}

// list joins words like "a, b and c".
func list(words []string, last string) string {
	if len(words) == 1 {
		return words[0]
	}
	return strings.Join(words[:len(words)-1], ", ") + " " + last + " " + words[len(words)-1]
}
