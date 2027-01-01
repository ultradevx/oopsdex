package main

import (
	"html"
	"os"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

// TestTemplate checks how the texts in a template are found and translated.
func TestTemplate(t *testing.T) {
	l := &locale{ID: "xx", Texts: map[string]string{
		"Hello":                              "HOLA",
		"See <1>the list</1> of {1}.":        "{1}: <1>LISTA</1>.",
		"Run <code>oopsdex --all</code> now": "AHORA <code>oopsdex --all</code>",
		"<1>One</1> or <2>two</2>":           "<2>DOS</2>, <1>UNO</1>",
		"Say \"hi\", {1}":                    "DI \"hola\", {1}",
		"Empty":                              "",
		"1 task":                             "UNA",
		"{1} tasks":                          "TAREAS: {1}",
	}}
	for in, want := range map[string]string{
		`<h1>Hello</h1>`:   `<h1>HOLA</h1>`,
		"<p>\nHello\n</p>": "<p>\nHOLA\n</p>",
		`<p>See <a href="x/{{.A}}" class="b">the
list</a> of {{.Name}}.</p>`: `<p>{{.Name}}: <a href="x/{{.A}}" class="b">LISTA</a>.</p>`,
		`<p>Run <code>oopsdex --all</code> now</p>`:     `<p>AHORA <code>oopsdex --all</code></p>`,
		`<a href="1">One</a> or <a href="2">two</a>`:    `<a href="2">DOS</a>, <a href="1">UNO</a>`,
		`<b>Hello</b> <span class="x">Hello</span>`:     `<b>HOLA</b> <span class="x">HOLA</span>`, // each one alone
		`{{if .A}}Hello{{else}}Hello{{end}}`:            `{{if .A}}HOLA{{else}}HOLA{{end}}`,
		`<input placeholder="Hello" name="Hello">`:      `<input placeholder="HOLA" name="Hello">`,
		`<img alt="Say &quot;hi&quot;" title="Hello">`:  `<img alt="Say &quot;hi&quot;" title="Hello">`,
		`<img alt="Hello" src="{{if .A}}a{{end}}.png">`: `<img alt="HOLA" src="{{if .A}}a{{end}}.png">`,
		// These stay as they are: no translation, code, a drawing, a comment and a value alone.
		`<p>Empty</p><p>Unknown  text</p>`:                     `<p>Empty</p><p>Unknown  text</p>`,
		`<pre><code>Hello</code></pre>`:                        `<pre><code>Hello</code></pre>`,
		`<svg><path d="M1"/><text>Hello</text></svg>Hello`:     `<svg><path d="M1"/><text>Hello</text></svg>HOLA`,
		`<!-- Hello -->{{/* Hello */}}<p>{{.Hello}}</p>`:       `<!-- Hello -->{{/* Hello */}}<p>{{.Hello}}</p>`,
		`<code>Hello</code>`:                                   `<code>Hello</code>`,
		`</b>Hello<a href="x">`:                                `</b>HOLA<a href="x">`, // a part of a tag that ends elsewhere
		`<b class="{{if gt .A 1}}x{{end}}" id="a>b">Hello</b>`: `<b class="{{if gt .A 1}}x{{end}}" id="a>b">HOLA</b>`,
	} {
		if got := l.template(in); got != want {
			t.Errorf("%s\ngot  %s\nwant %s", in, got, want)
		}
	}
	count := l.functions()["count"].(func(int, string, string) string)
	if got := count(1, "task", "tasks") + " " + count(5, "task", "tasks") + " " + count(2, "error", "errors"); got != "UNA TAREAS: 5 2 errors" {
		t.Error(got)
	}
	l.Texts["{1} March"] = "{1} de marzo"
	if got := l.date("2026-03-04", "2026-12-01") + ", " + l.date("2025-03-04", "2026-12-01") + ", " + l.date("2026-05-04", "2026-12-01"); got != "4 de marzo, 4 de marzo 2025, 4 May" {
		t.Error(got)
	}
}

// TestLanguageFiles checks that a mistake in a file of a language stops the build, and says where it is.
func TestLanguageFiles(t *testing.T) {
	load := func(name, text string) ([]*locale, error) {
		return loadLanguages(fstest.MapFS{"languages/" + name: {Data: []byte(text)}})
	}
	list, err := load("pt-br.json", `{"name": "Português", "texts": {"See <1>it</1> &amp; go": "<1>VEJA</1> e VÁ", "Later": ""}}`)
	if err != nil || len(list) != 2 || list[0].ID != "en" || list[1].ID != "pt-br" || list[1].Folder() != "pt-br/" {
		t.Fatal(list, err)
	}
	for _, c := range [][3]string{
		{"es.json", `{"name": "Español", "texts": {"See <1>it</1>": "Mira"}}`, `"See <1>it</1>" must have the same parts </1> <1>`},
		{"es.json", `{"name": "Español", "texts": {"All {1}": "Todos <b>{1}</b>"}}`, "same parts"},
		{"es.json", `{"name": "Español", "texts": {"Hello": "Hola <script>alert(1)</script>"}}`, "same parts"},
		{"es.json", `{"name": "Español", "texts": {"Hello": "{{.Site}}"}}`, "same parts"},
		{"es.json", `{"name": "Español", "texts": {"Hello": "Hola <"}}`, "same parts"},
		{"es.json", `{"texts": {}}`, "no name"},
		{"es.json", `{`, "es.json"},
		{"spanish.json", `{"name": "Español"}`, "code of a language"},
		{"en.json", `{"name": "English"}`, "code of a language"},
	} {
		if _, err := load(c[0], c[1]); err == nil || !strings.Contains(err.Error(), c[2]) {
			t.Errorf("%s: got %v, want %q", c[1], err, c[2])
		}
	}
}

var (
	anyTag   = regexp.MustCompile(`(?s)<script.*?</script>|<[^>]+>`)
	sameHref = regexp.MustCompile(`hreflang="([^"]+)" href="([^"]+)"`)
)

// visible is the text that people see on a page.
func visible(page string) string {
	return strings.Join(strings.Fields(html.UnescapeString(anyTag.ReplaceAllString(page, " "))), " ")
}

// TestLanguages builds the website with its languages, and with one that nobody has translated yet:
// its pages must have the English texts, and nothing may be missing.
func TestLanguages(t *testing.T) {
	s, err := load(os.DirFS(".."), testURL)
	if err != nil {
		t.Fatal(err)
	}
	if s.Tasks, err = fakeGitHub(t).tasks(); err != nil {
		t.Fatal(err)
	}
	empty := &locale{ID: "xx", Name: "Nobody's", Texts: map[string]string{"All errors": "TODOS"}}
	s.languages = append(s.languages, empty)
	files, err := s.build()
	if err != nil {
		t.Fatal(err)
	}
	pages := []string{"", "errors/", "security/", "install/", "contribute/", "support/", "share/", "check/"}
	for _, p := range pages {
		english := string(files[p+"index.html"])
		got := string(files["xx/"+p+"index.html"])
		// A list of names has no "and" in another language, see names. And the menu of a phone says which language this is.
		same := strings.NewReplacer("All errors", "TODOS", " and ", ", ", "Language Nobody's", "Language English")
		if want := same.Replace(visible(english)); same.Replace(visible(got)) != want {
			t.Errorf("xx/%s has other texts than the English page:\n%s\n%s", p, visible(got), want)
		}
		for _, l := range s.languages {
			page := string(files[l.Folder()+p+"index.html"])
			if !strings.Contains(page, "<html "+string(l.Attributes())+">") {
				t.Errorf("%s%s doesn't say its language", l.Folder(), p)
			}
			// Search engines and the menu get every language of this page.
			links := map[string]string{}
			for _, m := range sameHref.FindAllStringSubmatch(page, -1) {
				links[m[1]] = m[2]
			}
			for _, other := range s.languages {
				if links[other.ID] != testURL+other.Folder()+p {
					t.Errorf("%s%s: %q is the address in %s", l.Folder(), p, links[other.ID], other.ID)
				}
				if !strings.Contains(page, ">"+html.EscapeString(other.Name)+"</bdi></a></li>") {
					t.Errorf("%s%s: the menu has no %s", l.Folder(), p, other.Name)
				}
			}
			// Once in the row at the top, and once in the menu of a phone.
			if strings.Count(page, `aria-current="true"`) != 2 || !strings.Contains(page, `<bdi lang="`+l.ID+`">`+html.EscapeString(l.Name)+"</bdi></summary>") {
				t.Errorf("%s%s: the menu doesn't show the language of this page", l.Folder(), p)
			}
		}
	}
	for page, want := range map[string][]string{
		"ku/index.html":            {`<html lang="ku">`, "<h1>Komputera te tiştekî vedişêre?</h1>", `<a href="./contribute/">Beşdarî</a>`, `"Copied":"Hat kopîkirin"`, `placeholder="SQLSTATE`},
		"ar/index.html":            {`<html lang="ar" dir="rtl">`, "<h1>هل يخفي حاسوبك شيئًا؟</h1>", `href="../errors/js/npm/eresolve/"`},
		"ku/errors/index.html":     {`<ul class="entries" lang="en" dir="ltr">`, `<a href="../../errors/`},
		"ku/contribute/index.html": {"4 Adar 2025</time> ji aliyê ana", "2 şîrove", `data-many="{1} karên vekirî"`, `<strong lang="en" dir="ltr">A Docker image</strong>`},
		"news/index.html":          {`<html lang="en">`},
	} {
		for _, text := range want {
			if !strings.Contains(string(files[page]), text) {
				t.Errorf("%s has no %s", page, text)
			}
		}
	}
	// On a page that is only in English, the menu says so, and leads to the first page of the other languages.
	for _, page := range []string{"privacy/index.html", "errors/php/laravel/missing-app-key/index.html", "404.html"} {
		if text := string(files[page]); !strings.Contains(text, "only in English") || !strings.Contains(text, `ku/" lang="ku"`) || strings.Contains(text, `rel="alternate" hreflang`) {
			t.Errorf("%s doesn't lead to the other languages", page)
		}
	}

	// The file for a translator has all texts, also those of the scripts and of tasks.
	list, err := loadLanguages(fstest.MapFS{"languages/xx.json": {Data: empty.file()}})
	if err != nil {
		t.Fatal(err)
	}
	texts := list[1].Texts
	for _, english := range []string{"Is your computer hiding something?", "Copied", "Add an error", "{1} " + time.March.String(), "The check stopped. Load this page again, or try another browser.", "1 comment"} {
		if text, ok := texts[english]; !ok || text != "" {
			t.Errorf("the file for a translator has no empty text for %q", english)
		}
	}
	if texts["All errors"] != "TODOS" || empty.missing() != len(texts)-1 {
		t.Errorf("%q, and %d of %d texts are missing", texts["All errors"], empty.missing(), len(texts))
	}
}
