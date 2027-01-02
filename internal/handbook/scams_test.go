package handbook

import (
	"os"
	"strings"
	"testing"
)

// TestScams checks each sign with its own messages.
func TestScams(t *testing.T) {
	scams, err := LoadScams(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	if len(scams) < 15 {
		t.Errorf("only %d signs", len(scams))
	}
	for _, s := range scams {
		for _, text := range s.Scam {
			if len(s.Find(text)) == 0 {
				t.Errorf("%s doesn't find: %s", s.ID, text)
			}
		}
		for _, text := range s.Fine {
			for _, at := range s.Find(text) {
				t.Errorf("%s finds %q in: %s", s.ID, text[at[0]:at[1]], text)
			}
		}
		for i, re := range s.Match {
			used := false
			for _, text := range s.Scam {
				used = used || re.MatchString(decimal.ReplaceAllString(text, ",$1"))
			}
			if !used {
				t.Errorf("%s has no message for match %d", s.ID, i+1)
			}
		}
	}
}

func TestParseScamProblems(t *testing.T) {
	good, err := os.ReadFile("../../handbook/scam/_template.md")
	if err != nil {
		t.Fatal(err)
	}
	if s, err := ParseScam("scam/x", string(good)); err != nil || !s.Strong || s.Check == "" {
		t.Fatalf("the template doesn't work: %+v, %v", s, err)
	}
	for want, change := range map[string][2]string{
		"strong can only be yes": {"strong: yes", "strong: no"},
		"finds every text":       {`'\bnever\b'`, `'x*'`},
		"not a valid":            {`'\bnever\b'`, `'('`},
		"fine is missing":        {"fine:\n  - 'Never send the code to anybody.'\n", ""},
	} {
		text := strings.Replace(strings.ReplaceAll(string(good), "\r\n", "\n"), change[0], change[1], 1)
		if _, err := ParseScam("scam/x", text); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want %q, got %v", want, err)
		}
	}
	if _, err := ParseScam("scam/sub/x", string(good)); err == nil {
		t.Error("it takes a folder in the folder")
	}
}
