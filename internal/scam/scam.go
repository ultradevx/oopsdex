// Package scam looks for the signs of a scam in a message that somebody pasted. It only reads the text: it opens no link,
// asks nobody, and keeps nothing. No sign doesn't mean that a message is real, so nothing here ever says that.
//
// bot/scam.js does the same for our online server. If you change one, change both: bot/bot.test.js compares them. The lists
// with words and names are only here, see Data.
package scam

import (
	"cmp"
	"slices"
	"strings"
	"unicode"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// How sure Oopsdex is. There is no level for "it is real".
const (
	LevelNone    = "none"    // it found no sign
	LevelCareful = "careful" // one sign that real messages can have too
	LevelScam    = "scam"    // a sign that nobody good has, or more than one sign
)

// Most is how long a message can be, in bytes. A longer text is an article, or a log.
const Most = handbook.MostScam

// Report is what Look found.
type Report struct {
	Level string
	Signs []Sign // in the order of the text. A part of the text says which ones it has
	Text  []Part // the whole message
	Links []Link // where the links go, the strange ones first
	Check string // how somebody finds out if it is real
	// Foreign says that the message isn't in English. Then only its links were looked at, more or less.
	Foreign bool
}

// Sign is one thing that is strange.
type Sign struct {
	Title, Why string
	Strong     bool
}

// Part is a piece of the message.
type Part struct {
	Text  string
	Signs []int // numbers in Report.Signs, from 0
}

// Link is an address in the message. Only Site says who has it: anybody can write anything in front of it.
type Link struct {
	Before, Site, After string
	Strange             bool
	Not                 string // who it pretends to be, like "PayPal". "" if nobody
	Mail                bool   // an address for email
}

type mark struct {
	from, to int
	sign     Sign
	check    string
}

// These letters have no width. Criminals put them into words so that no program finds them.
var unseen = strings.NewReplacer("\u200b", "", "\u200c", "", "\u200d", "", "\u2060", "", "\ufeff", "", "\u00ad", "", "\u00a0", " ", "\u2019", "'", "\u2018", "'", "\r\n", "\n")

// Look looks for signs in a message.
func Look(text string, signs []handbook.Scam) Report {
	text = strings.ToValidUTF8(strings.TrimSpace(unseen.Replace(text)), "\ufffd")
	var marks []mark
	links := findLinks(text)
	for i := range signs {
		for _, at := range signs[i].Find(text) {
			if !insideLink(links, at[0], at[1]) { // the words in an address are no sentence
				marks = append(marks, mark{at[0], at[1], Sign{signs[i].Title, signs[i].Why, signs[i].Strong}, signs[i].Check})
			}
		}
	}
	marks = append(marks, linkMarks(text, links)...)
	r := Report{Level: LevelNone, Foreign: foreign(text)}
	r.Text, r.Signs = split(text, marks)
	r.Check = check(r.Signs, marks)
	strong := slices.ContainsFunc(r.Signs, func(s Sign) bool { return s.Strong })
	switch {
	case strong || len(r.Signs) > 1:
		r.Level = LevelScam
	case len(r.Signs) == 1:
		r.Level = LevelCareful
	}
	for _, l := range links {
		if !slices.ContainsFunc(r.Links, func(o Link) bool { return o == l.Link }) {
			r.Links = append(r.Links, l.Link)
		}
	}
	slices.SortStableFunc(r.Links, func(a, b Link) int { return cmp.Compare(order(a), order(b)) })
	return r
}

func order(l Link) int {
	switch {
	case l.Not != "":
		return 0
	case l.Strange:
		return 1
	case l.Mail:
		return 3
	}
	return 2
}

func insideLink(links []link, from, to int) bool {
	return slices.ContainsFunc(links, func(l link) bool { return from < l.to && to > l.from })
}

// split cuts the message into parts with and without signs, and gives each sign its number. Signs can be on the same words.
func split(text string, marks []mark) ([]Part, []Sign) {
	slices.SortStableFunc(marks, func(a, b mark) int { return cmp.Or(cmp.Compare(a.from, b.from), cmp.Compare(b.to, a.to)) })
	var signs []Sign
	number := func(s Sign) int {
		if i := slices.Index(signs, s); i >= 0 {
			return i
		}
		signs = append(signs, s)
		return len(signs) - 1
	}
	var parts []Part
	end := 0
	for i := 0; i < len(marks); {
		from, to := marks[i].from, marks[i].to
		var has []int
		for ; i < len(marks) && marks[i].from < to; i++ { // the ones that touch each other are one part
			to = max(to, marks[i].to)
			if n := number(marks[i].sign); !slices.Contains(has, n) {
				has = append(has, n)
			}
		}
		if from > end {
			parts = append(parts, Part{Text: text[end:from]})
		}
		parts = append(parts, Part{Text: text[from:to], Signs: has})
		end = to
	}
	if end < len(text) {
		parts = append(parts, Part{Text: text[end:]})
	}
	return parts, signs
}

// check takes the advice of the strongest sign that has one.
func check(signs []Sign, marks []mark) string {
	for _, strong := range []bool{true, false} {
		for _, s := range signs {
			for _, m := range marks {
				if m.sign == s && m.check != "" && s.Strong == strong {
					return m.check
				}
			}
		}
	}
	return ""
}

// The words that nearly every message in English has.
var english = []string{"the", "a", "is", "are", "you", "your", "to", "and", "for", "of", "in", "this", "we", "i", "it", "my", "me", "have", "has", "with", "on", "be", "was", "can", "please", "hi", "hello", "will", "not", "at"}

// foreign says that a text has enough words to know that it isn't in English.
func foreign(text string) bool {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsMark(r) && r != '\'' })
	if len(words) < 5 {
		// Letters of another alphabet say it with one word.
		return slices.ContainsFunc(words, func(w string) bool {
			return strings.ContainsFunc(w, func(r rune) bool { return unicode.IsLetter(r) && !unicode.Is(unicode.Latin, r) })
		})
	}
	known := 0
	for _, w := range words {
		if slices.Contains(english, w) {
			known++
		}
	}
	return known*12 < len(words)
}

// Lists are the words and names that bot/scam.js needs too.
type Lists struct {
	English  []string `json:"english"`
	Endings  []string `json:"endings"`
	Words    []string `json:"words"`
	Cheap    []string `json:"cheap"`
	Short    []string `json:"short"`
	Free     []string `json:"free"`
	Second   []string `json:"second"`
	Behind   []string `json:"behind"`
	Alike    []string `json:"alike"` // in pairs: a sign, and the letter that it looks like
	Everyone []name   `json:"names"`
}

// Data gives all lists of this package.
func Data() Lists {
	return Lists{english, endings, words, cheap, short, free, second, behind, alikeLetters, names}
}
