package check

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
	"github.com/ultradevx/oopsdex/internal/project"
	"github.com/ultradevx/oopsdex/internal/redact"
)

// around gives the lines before and after a line of the file. Nobody checked them, so they lose more than the line
// itself: every secret that "oopsdex redact" hides in a log, also the lines inside of a private key.
func (w *whole) around(line project.Line, checks []handbook.Check) Near {
	if !w.near {
		return Near{}
	}
	if w.hide == nil {
		w.hide = redact.New(checks)
		w.hide.Keep = redact.Keep{IPs: true, Emails: true, Users: true} // they are in the code anyway, and looking for them is slow
		w.rest = strings.Split(string(line.Whole), "\n")
	}
	// It reads the lines in their order, because a secret can come back later, and a private key has many lines.
	for len(w.safe) <= line.Number && len(w.rest) > 0 {
		w.safe = append(w.safe, w.hide.Line(strings.TrimRight(w.rest[0], " \t\r")))
		w.rest = w.rest[1:]
	}
	show := func(number int) string {
		if number < 1 || number > len(w.safe) || strings.TrimSpace(w.safe[number-1]) == "" {
			return ""
		}
		return logs.Excerpt([]byte(hideSecrets(w.safe[number-1], checks)))
	}
	text := string(line.Text)
	return Near{Before: show(line.Number - 1), After: show(line.Number + 1), Indent: text[:len(text)-len(strings.TrimLeft(text, " \t"))]}
}

var (
	// Many patterns end where a text and a variable come together, like in "… WHERE id=" + id. The variable belongs to it.
	joins    = regexp.MustCompile(`(?:\+|[$#]\{)\s*$`)
	nextName = regexp.MustCompile(`^\s*[\pL_$][\pL\pN_$]*`)
	// A check can stop at "req", and the name is "req.query.user".
	restOfName = regexp.MustCompile(`^(?:\.[\pL_$][\pL\pN_$]*)+`)
)

// found gives the part of shown that a check found. It is only certain if shown is all of the line, without a secret
// that was hidden. If the check found the whole line, that says nothing new.
func found(line project.Line, shown string, c *handbook.Check) (start, end int) {
	text := string(bytes.TrimSpace(line.Text))
	start, end = wholeWords(line.Code, c)
	if start < 0 || shown != text {
		return 0, 0
	}
	if joins.Match(line.Code[start:end]) {
		end += len(nextName.Find(line.Code[end:]))
	}
	end += len(restOfName.Find(line.Code[end:]))

	before := len(line.Text) - len(bytes.TrimLeft(line.Text, " \t"))
	start, end = max(start-before, 0), min(end-before, len(text))
	if start >= end {
		return 0, 0
	}
	part := text[start:end]
	start += len(part) - len(strings.TrimLeft(part, " \t"))
	end -= len(part) - len(strings.TrimRight(part, " \t"))
	if start >= end || strings.Trim(text[:start]+text[end:], " \t;,(){}") == "" {
		return 0, 0
	}
	return start, end
}
