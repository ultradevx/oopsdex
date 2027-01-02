package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"unicode"

	"github.com/ultradevx/oopsdex/internal/clipboard"
	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/scam"
)

// runScam looks for the signs of a scam in a message. It opens no link and sends nothing.
func runScam(args []string, known []handbook.Scam, copied func() (string, error), stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	asJSON, fromClipboard := false, false
	var inputs []string
	for _, a := range args {
		switch {
		case a == "--json":
			asJSON = true
		case a == "--clipboard":
			fromClipboard = true
		case strings.HasPrefix(a, "--") && !strings.ContainsFunc(a, unicode.IsSpace):
			return 0, fmt.Errorf("unknown option %s", a)
		default:
			inputs = append(inputs, a)
		}
	}
	text, err := messageFrom(inputs, fromClipboard, copied, stdin, stderr)
	if err != nil {
		return 0, err
	}
	text = strings.TrimSpace(text)
	switch {
	case text == "":
		return 0, errors.New(`give the message, like: oopsdex scam "Your parcel is waiting: https://…", or copy it and run: oopsdex scam --clipboard`)
	case len(text) > scam.Most:
		return 0, fmt.Errorf("this is too long for a message: more than %s bytes. Give only the important part, with its links", thousands(scam.Most))
	}
	m := lookAtMessage(text, known)
	code := exitProblem
	if m.Level == scam.LevelNone {
		code = exitOK
	}
	if asJSON {
		return code, writeJSON(stdout, m)
	}
	printScam(stdout, m)
	return code, nil
}

func messageFrom(inputs []string, fromClipboard bool, copied func() (string, error), stdin io.Reader, stderr io.Writer) (string, error) {
	switch {
	case fromClipboard && len(inputs) > 0:
		return "", errors.New("--clipboard looks at the text you copied, so it takes no file and no other text")
	case fromClipboard:
		if copied == nil {
			copied = clipboard.Read
		}
		return copied()
	case len(inputs) > 1:
		return "", errors.New(`put the message in quotes, like: oopsdex scam "Your parcel is waiting"`)
	case len(inputs) == 0 || inputs[0] == "-":
		if f, ok := stdin.(*os.File); ok && isTerminal(f) {
			fmt.Fprintln(stderr, "Paste the message, then press Ctrl+D (on Windows: Ctrl+Z, then Enter).")
		}
		data, err := io.ReadAll(io.LimitReader(stdin, scam.Most+1))
		return string(data), err
	}
	info, err := os.Stat(inputs[0])
	if err != nil { // a message, and not the name of a file
		return inputs[0], nil
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s isn't a file with a message", inputs[0])
	}
	f, err := os.Open(inputs[0])
	if err != nil {
		return "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, scam.Most+1))
	return string(data), err
}

// message is what Oopsdex says about a message. It is the --json format of scam, and what AI tools get: add fields freely, but
// don't rename or remove any.
type message struct {
	Level  string         `json:"level"` // "scam", "careful" or "none"
	Signs  []jsonScamSign `json:"signs"`
	Links  []jsonScamLink `json:"links"`
	Do     []string       `json:"what_to_do"`
	Limits string         `json:"limits"`

	allLinks int
}

func lookAtMessage(text string, known []handbook.Scam) message {
	r := scam.Look(text, known)
	m := message{Level: r.Level, Signs: []jsonScamSign{}, Links: []jsonScamLink{}, Do: scamSteps(r), Limits: onlyTricks, allLinks: len(r.Links)}
	for i, s := range r.Signs {
		sign := jsonScamSign{Title: s.Title, Why: s.Why, Strong: s.Strong, InMessage: []string{}}
		for _, p := range r.Text {
			if q := quoted(clickable.ReplaceAllString(p.Text, "")); slices.Contains(p.Signs, i) && !slices.Contains(sign.InMessage, q) {
				sign.InMessage = append(sign.InMessage, q)
			}
		}
		m.Signs = append(m.Signs, sign)
	}
	for _, l := range r.Links[:min(len(r.Links), maxScamLink)] {
		m.Links = append(m.Links, jsonScamLink{Address: quoted(l.Before + l.Site + l.After), GoesTo: quoted(l.Site), Strange: l.Strange, PretendsToBe: l.Not, Mail: l.Mail})
	}
	if r.Foreign {
		m.Limits = mostlyAbroad + " " + m.Limits
	}
	return m
}

func printScam(w io.Writer, m message) {
	switch m.Level {
	case scam.LevelScam:
		dashboard.Title(w, dashboard.Bad, "This looks like a scam. Oopsdex found "+plural(len(m.Signs), "sign")+".")
	case scam.LevelCareful:
		dashboard.Title(w, dashboard.Careful, "Be careful with this message. Oopsdex found 1 sign, and real messages can have it too.")
	default:
		dashboard.Title(w, dashboard.Calm, "Oopsdex found no sign of a scam. That doesn't prove that the message is real.")
	}
	for _, s := range m.Signs {
		dot := dashboard.Careful
		if s.Strong {
			dot = dashboard.Bad
		}
		fmt.Fprintln(w)
		dashboard.Title(w, dot, s.Title)
		for _, q := range s.InMessage[:min(len(s.InMessage), maxPlaces)] {
			dashboard.Quote(w, "  ", q)
		}
		fmt.Fprintln(w)
		dashboard.Part(w, "Why", s.Why)
	}
	strange := slices.DeleteFunc(slices.Clone(m.Links), func(l jsonScamLink) bool { return !l.Strange })
	for i, l := range strange {
		if i == 0 {
			fmt.Fprintln(w)
			dashboard.Title(w, dashboard.Calm, "Where it really goes")
		}
		goes := l.Address + " belongs to " + l.GoesTo
		if l.PretendsToBe != "" {
			goes += ", and not to " + l.PretendsToBe
		}
		dashboard.Quote(w, "  ", goes)
	}
	fmt.Fprintln(w)
	var steps []string
	for i, step := range m.Do {
		steps = append(steps, fmt.Sprintf("%d. %s", i+1, step))
	}
	dashboard.Part(w, "Do", strings.Join(steps, "\n"))
	fmt.Fprintln(w)
	dashboard.Note(w, m.Limits+" Oopsdex opened no link and sent nothing.")
}

// runMalware explains the name that an antivirus program shows.
func runMalware(args []string, families, names []handbook.Family, stdout io.Writer) (int, error) {
	asJSON := false
	var words []string
	for _, a := range args {
		switch {
		case a == "--json":
			asJSON = true
		case strings.HasPrefix(a, "--"):
			return 0, fmt.Errorf("unknown option %s", a)
		default:
			words = append(words, a)
		}
	}
	name := strings.TrimSpace(strings.Join(words, " "))
	switch {
	case name == "":
		return 0, errors.New(`give the name that your antivirus program shows, like: oopsdex malware "Trojan:Win32/Wacatac.B!ml"`)
	case len([]rune(name)) > mostName:
		return 0, errors.New("this is too long for a name. Give only the name that your antivirus program shows")
	}
	m := findMalware(families, names, name)
	code := exitOK
	if len(m.Families) == 0 {
		code = exitNothing
	}
	if asJSON {
		return code, writeJSON(stdout, m)
	}
	printMalware(stdout, m)
	return code, nil
}

func printMalware(w io.Writer, m malwareFound) {
	switch {
	case len(m.Families) == 0:
		dashboard.Title(w, dashboard.Calm, "Oopsdex doesn't know this name.")
		dashboard.Note(w, "Antivirus programs also use names that many kinds of malware share, like Agent. So do what your antivirus program says.")
		fmt.Fprintln(w)
	case !m.Sure:
		dashboard.Note(w, "The name can mean each of these:")
		fmt.Fprintln(w)
	}
	for _, f := range m.Families {
		about := f.Title
		if f.Shared {
			about += ": many different things have this name"
		}
		dashboard.Title(w, dashboard.Bad, about)
		var facts []dashboard.Fact
		if len(f.Names) > 0 {
			facts = append(facts, dashboard.Fact{Name: "Also called", Text: strings.Join(f.Names, ", ")})
		}
		facts = append(facts, dashboard.Fact{Name: "Runs on", Text: strings.Join(f.Systems, ", ")})
		if f.Since > 0 {
			facts = append(facts, dashboard.Fact{Name: "Known since", Text: fmt.Sprint(f.Since)})
		}
		dashboard.Facts(w, facts)
		fmt.Fprintln(w)
		dashboard.Part(w, "What", f.About)
		for _, p := range f.Parts {
			fmt.Fprintln(w)
			dashboard.Title(w, dashboard.Calm, p.Title)
			dashboard.Part(w, "", strings.ReplaceAll(p.Text, "**", ""))
		}
		fmt.Fprintln(w)
		dashboard.LinkPart(w, "More", []string{f.Page})
		fmt.Fprintln(w)
	}
	dashboard.Note(w, "An antivirus program can be wrong, but don't open the file to find out. Did somebody open it already? These are the steps: `oopsdex guard --opened`")
}

// advise runs scam and malware.
func (a App) advise(cmd string, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	if cmd == "scam" {
		known, err := handbook.LoadScams(a.Handbook)
		if err != nil {
			return 0, err
		}
		return runScam(args, known, a.Copied, stdin, stdout, stderr)
	}
	families, err := handbook.LoadFamilies(a.Handbook)
	if err != nil {
		return 0, err
	}
	names, err := handbook.LoadNames(a.Handbook)
	if err != nil {
		return 0, err
	}
	return runMalware(args, families, names, stdout)
}
