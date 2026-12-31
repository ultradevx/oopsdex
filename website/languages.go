package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// The pages are written in English. A file in languages/ has the same texts in another language,
// and the website then has these pages once more, for example in es/. The handbook itself is only
// in English for now. To add a language, see CONTRIBUTING.md.
//
//go:embed languages/*.json
var languageFiles embed.FS

// locale is one language of the website.
type locale struct {
	ID    string            `json:"-"`    // like "es". English has "en"
	Name  string            `json:"name"` // as its speakers write it, like "Español"
	Right bool              `json:"rightToLeft,omitempty"`
	Texts map[string]string `json:"texts"` // English → this language. An empty text isn't translated yet

	used []string // every text that a page asked for, in the order of the pages
	seen map[string]bool
}

func newEnglish() *locale { return &locale{ID: "en", Name: "English"} }

// loadLanguages reads all languages. English is the first one.
func loadLanguages(files fs.FS) ([]*locale, error) {
	list := []*locale{newEnglish()}
	names, err := fs.Glob(files, "languages/*.json")
	if err != nil {
		return nil, err
	}
	for _, name := range names {
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return nil, err
		}
		l := &locale{ID: strings.TrimSuffix(path.Base(name), ".json")}
		if err := json.Unmarshal(data, l); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if !regexp.MustCompile(`^[a-z]{2,3}(-[a-z]+)?$`).MatchString(l.ID) || l.ID == "en" {
			return nil, fmt.Errorf("%s: the name of the file must be the code of a language, like es.json or pt-br.json", name)
		}
		if l.Name == "" {
			return nil, fmt.Errorf("%s: it has no name, like \"Español\"", name)
		}
		for english, text := range l.Texts {
			if err := sameParts(english, text); err != nil {
				return nil, fmt.Errorf("%s: the translation of %q %w", name, english, err)
			}
		}
		list = append(list, l)
	}
	return list, nil
}

// markup are the parts of a text that a translation must have too: <1> and </1> around a link,
// {1} for a value that comes later, and tags like <code> with everything in them.
var markup = regexp.MustCompile(`<code>.*?</code>|<[^>]*>?|\{[^}]*\}?|&\w+;`)

func sameParts(english, text string) error {
	if text == "" {
		return nil // not translated yet
	}
	want, got := markup.FindAllString(english, -1), markup.FindAllString(text, -1)
	slices.Sort(want)
	slices.Sort(got)
	// An &amp; can be a word in another language.
	entity := func(s string) bool { return strings.HasPrefix(s, "&") }
	want, got = slices.DeleteFunc(want, entity), slices.DeleteFunc(got, entity)
	if !slices.Equal(want, got) {
		return fmt.Errorf("must have the same parts %s, but it has %s", strings.Join(want, " "), strings.Join(got, " "))
	}
	return nil
}

// text translates a text, or gives it back in English if there is no translation. {1} is the
// first of the values, and so on.
func (l *locale) text(english string, values ...any) string {
	if l.ID != "en" && !l.seen[english] {
		if l.seen == nil {
			l.seen = map[string]bool{}
		}
		l.seen[english] = true
		l.used = append(l.used, english)
	}
	text := l.Texts[english]
	if text == "" {
		text = english
	}
	for i, v := range values {
		text = strings.ReplaceAll(text, "{"+strconv.Itoa(i+1)+"}", fmt.Sprint(v))
	}
	return text
}

// Attributes are those of the whole page, like lang="ar" dir="rtl".
func (l *locale) Attributes() template.HTMLAttr {
	if l.Right {
		return template.HTMLAttr(`lang="` + l.ID + `" dir="rtl"`)
	}
	return template.HTMLAttr(`lang="` + l.ID + `"`)
}

// Folder is where its pages are, like "es/". English pages have no folder.
func (l *locale) Folder() string {
	if l.ID == "en" {
		return ""
	}
	return l.ID + "/"
}

// functions are those of the templates that write a text.
func (l *locale) functions() template.FuncMap {
	return template.FuncMap{
		"text": func(english string) string { return l.text(english) },
		// english is for a part of the page that is never translated, like the titles of the errors.
		"english": func() template.HTMLAttr {
			if l.ID == "en" {
				return ""
			}
			return ` lang="en" dir="ltr"`
		},
		// count writes a number with its word: "1 error", "134 errors".
		"count": func(n int, one, many string) string {
			if n == 1 {
				return l.text("1 " + one)
			}
			return l.text("{1} "+many, n)
		},
		"day": func(t time.Time) string {
			return l.date(t.UTC().Format(time.DateOnly), time.Now().UTC().Format(time.DateOnly))
		},
		"kind": func(k string) string {
			if name := kindNames[k]; name != "" {
				return l.text(name)
			}
			return ""
		},
		"level": func(name string) string { return l.text(levelNames[name]) },
		"skill": func(name string) string { return l.text(skillNames[name]) },
	}
}

// date is like the function date, but in this language.
func (l *locale) date(day, from string) string {
	t, err := time.Parse(time.DateOnly, day)
	if l.ID == "en" || err != nil {
		return date(day, from)
	}
	text := l.text("{1} "+t.Month().String(), t.Day())
	if len(from) >= 4 && day[:4] == from[:4] {
		return text
	}
	return text + " " + strconv.Itoa(t.Year())
}

// token is a small part of a template: a tag, an action like {{.Title}}, a comment or a text.
type token struct {
	text string
	kind byte
}

const (
	words  = iota // a text
	value         // an action that writes something
	opens         // a tag that can be in the middle of a sentence, like <a>
	closes        // its end
	border        // everything else. A sentence never goes over it
)

var (
	tokens  = regexp.MustCompile(`(?s)<!--.*?-->|<![^>]*>|\{\{.*?\}\}|</?[a-zA-Z](?:\{\{.*?\}\}|"(?:\{\{.*?\}\}|[^"])*"|[^>"])*>|[^<{]+|.`)
	inside  = regexp.MustCompile(`^</?(a|b|bdi|code|em|small|span|strong)[\s>]`)
	control = regexp.MustCompile(`^\{\{-?\s*(?:(?:if|else|end|range|with|define|template|block)\b|/\*|\$\w+\s*:?=)`)
	// Nobody translates code, drawings or data.
	untouched = regexp.MustCompile(`^<(/?)(pre|script|style|svg)[\s>]`)
	counted   = regexp.MustCompile(`\{\{count (?:\([^)]*\)|\S+) "([^"]+)" "([^"]+)"\}\}`)
	attribute = regexp.MustCompile(`(\s(?:alt|aria-label|placeholder|data-one|data-many)=")((?:\{\{.*?\}\}|[^"])+)"`)
)

// template translates the texts in the source of a template. Everything else stays as it is.
func (l *locale) template(source string) string {
	if l.ID == "en" {
		return source
	}
	for _, m := range counted.FindAllStringSubmatch(source, -1) {
		l.text("1 " + m[1])
		l.text("{1} " + m[2])
	}
	var out strings.Builder
	var sentence []token
	skip := ""
	finish := func() {
		l.sentence(&out, sentence)
		sentence = sentence[:0]
	}
	for _, text := range tokens.FindAllString(source, -1) {
		if m := untouched.FindStringSubmatch(text); m != nil && (skip == "" || skip == m[2]) {
			finish()
			if skip = m[2]; m[1] != "" || strings.HasSuffix(text, "/>") {
				skip = ""
			}
			out.WriteString(text)
			continue
		}
		if skip != "" {
			out.WriteString(text)
			continue
		}
		t := token{l.attributes(text), border}
		switch {
		case strings.HasPrefix(text, "<!"), control.MatchString(text):
		case strings.HasPrefix(text, "{{"):
			t.kind = value
		case inside.MatchString(text):
			if t.kind = opens; text[1] == '/' {
				t.kind = closes
			}
		case !strings.HasPrefix(text, "<") || len(text) == 1:
			t.kind = words
		}
		if t.kind == border {
			finish()
			out.WriteString(t.text)
			continue
		}
		sentence = append(sentence, t)
	}
	finish()
	return out.String()
}

// attributes translates the texts in a tag that people hear or see, like its placeholder.
func (l *locale) attributes(tag string) string {
	if !strings.HasPrefix(tag, "<") || strings.HasPrefix(tag, "<!") {
		return tag
	}
	return attribute.ReplaceAllStringFunc(tag, func(all string) string {
		m := attribute.FindStringSubmatch(all)
		var parts []token
		for _, text := range tokens.FindAllString(m[2], -1) {
			if strings.HasPrefix(text, "{{") {
				parts = append(parts, token{text, value})
			} else {
				parts = append(parts, token{text, words})
			}
		}
		var out strings.Builder
		l.sentence(&out, parts)
		return m[1] + tokens.ReplaceAllStringFunc(out.String(), func(part string) string {
			if strings.HasPrefix(part, "{{") {
				return part
			}
			return strings.ReplaceAll(part, `"`, "&quot;")
		}) + `"`
	})
}

// sentence writes tokens without a border. If all their texts are in tags, like in a list of
// links, each one is a sentence of its own.
func (l *locale) sentence(out *strings.Builder, list []token) {
	// Find the end of each tag. One without an end is a border too.
	end := map[int]int{}
	var open []int
	for i, t := range list {
		switch {
		case t.kind == opens:
			open = append(open, i)
		case t.kind == closes && len(open) > 0:
			end[open[len(open)-1]] = i
			open = open[:len(open)-1]
		case t.kind == closes:
			l.sentence(out, list[:i])
			out.WriteString(t.text)
			l.sentence(out, list[i+1:])
			return
		}
	}
	if len(open) > 0 {
		l.sentence(out, list[:open[0]])
		out.WriteString(list[open[0]].text)
		l.sentence(out, list[open[0]+1:])
		return
	}

	hasWords := false
	for i := 0; i < len(list); i++ {
		if list[i].kind == opens {
			i = end[i]
		} else if list[i].kind == words && strings.ContainsFunc(list[i].text, unicode.IsLetter) {
			hasWords = true
		}
	}
	if !hasWords {
		for i := 0; i < len(list); i++ {
			out.WriteString(list[i].text)
			if list[i].kind == opens {
				if list[i].text != "<code>" {
					l.sentence(out, list[i+1:end[i]])
				} else {
					write(out, list[i+1:end[i]])
				}
				i = end[i] - 1
			}
		}
		return
	}

	// This is a sentence. Its links and values get numbers, so that a translator doesn't need to
	// know them.
	var key strings.Builder
	parts := map[string]string{} // "<1>" → `<a href="install/">`
	links, values := 0, 0
	names := map[int]string{}
	for i, t := range list {
		name := t.text
		switch {
		case t.kind == value:
			values++
			name = "{" + strconv.Itoa(values) + "}"
		case t.kind == opens && strings.Contains(t.text, " "):
			links++
			name = "<" + strconv.Itoa(links) + ">"
			names[end[i]] = "</" + strconv.Itoa(links) + ">"
		case names[i] != "":
			name = names[i]
		}
		if name != t.text {
			parts[name] = t.text
		}
		key.WriteString(name)
	}
	all := key.String()
	english := strings.Join(strings.Fields(all), " ")
	text := l.text(english)
	if text == english {
		write(out, list) // with its line breaks
		return
	}
	before, after := all[:len(all)-len(strings.TrimLeftFunc(all, unicode.IsSpace))], all[len(strings.TrimRightFunc(all, unicode.IsSpace)):]
	out.WriteString(before)
	out.WriteString(markup.ReplaceAllStringFunc(text, func(part string) string {
		if original, ok := parts[part]; ok {
			return original
		}
		return part
	}))
	out.WriteString(after)
}

func write(out *strings.Builder, list []token) {
	for _, t := range list {
		out.WriteString(t.text)
	}
}

var scriptText = regexp.MustCompile(`\bt\(\s*"((?:[^"\\]|\\.)+)"`)

// scriptTexts gives the translations that the scripts need: page.js with pages.js on every page, and
// one more on some pages. They ask for them with t("a text in English").
func (l *locale) scriptTexts(sources ...[]byte) (template.JS, error) {
	texts := map[string]string{}
	for _, source := range sources {
		for _, m := range scriptText.FindAllSubmatch(source, -1) {
			var english string
			if err := json.Unmarshal(slices.Concat([]byte{'"'}, m[1], []byte{'"'}), &english); err != nil {
				return "", fmt.Errorf("the text %s in a script: %w", m[1], err)
			}
			if text := l.text(english); text != english {
				texts[english] = text
			}
		}
	}
	if len(texts) == 0 {
		return "", nil
	}
	data, err := json.Marshal(texts) // it writes < as \u003c, so nothing can end the script
	return template.JS(data), err
}

// file writes the language again, with every text that the website has now, in the order of the
// pages. A translator only has to fill in the empty ones. The website must be built before.
func (l *locale) file() []byte {
	// These are only on a page if GitHub has such a task.
	for _, names := range []map[string]string{levelNames, kindNames, skillNames} {
		for _, key := range slices.Sorted(maps.Keys(names)) {
			l.text(names[key])
		}
	}
	for month := time.January; month <= time.December; month++ {
		l.text("{1} " + month.String())
	}
	var out strings.Builder
	quoted := func(s string) string {
		var b strings.Builder
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		_ = enc.Encode(s) // a string has no errors
		return strings.TrimSpace(b.String())
	}
	fmt.Fprintf(&out, "{\n  \"name\": %s,\n", quoted(l.Name))
	if l.Right {
		out.WriteString("  \"rightToLeft\": true,\n")
	}
	out.WriteString("  \"texts\": {")
	for i, english := range l.used {
		if i > 0 {
			out.WriteString(",")
		}
		fmt.Fprintf(&out, "\n    %s:\n      %s", quoted(english), quoted(l.Texts[english]))
	}
	out.WriteString("\n  }\n}\n")
	return []byte(out.String())
}

// missing counts the texts that stay in English.
func (l *locale) missing() int {
	n := 0
	for _, english := range l.used {
		if l.Texts[english] == "" {
			n++
		}
	}
	return n
}
