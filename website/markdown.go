package main

import (
	"html"
	"html/template"
	"regexp"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

var (
	listMark = regexp.MustCompile(`^( *)([0-9]+\.|-) `)
	// A command at the end of a sentence, like "Create a key: `php artisan key:generate`".
	lastCommand = regexp.MustCompile("^(.*[^`]:) `([^`]+)`$")
)

var textLink = regexp.MustCompile(`\[([^\]<]+)\]\((https://[^\s()<"]+)\)`)

// linked is markdown, with links to other websites. Only the long pages about malware have them in the text.
func linked(text string) template.HTML {
	// oopsdex:ignore: markdown escaped everything already, and the pattern has no quotes
	return template.HTML(textLink.ReplaceAllString(string(markdown(text)), `<a href="$2">$1</a>`))
}

// markdown turns the small part of Markdown that the handbook uses into HTML:
// paragraphs, lists, `code` and ``` blocks. Everything else stays plain text, so an
// entry can't bring its own HTML.
func markdown(text string) template.HTML {
	var out strings.Builder
	type list struct {
		indent int
		tag    string
	}
	var open []list // the lists we are in, the outer one first
	var para []string
	flush := func() {
		if len(para) > 0 {
			out.WriteString(paragraph(strings.Join(para, " ")))
			para = nil
		}
	}
	// leave closes the lists that text with this indent isn't part of.
	leave := func(indent int) {
		for len(open) > 0 && open[len(open)-1].indent >= indent {
			out.WriteString("</li></" + open[len(open)-1].tag + ">\n")
			open = open[:len(open)-1]
		}
	}

	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], " ")
		body := strings.TrimLeft(line, " ")
		indent := len(line) - len(body)
		mark := listMark.FindStringSubmatch(line)
		switch {
		case strings.HasPrefix(body, "```"):
			flush()
			leave(indent)
			var code []string
			for i++; i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), "```"); i++ {
				code = append(code, cutIndent(lines[i], indent))
			}
			out.WriteString(codeBlock(strings.Join(code, "\n")))
		case body == "":
			flush()
		case strings.HasPrefix(body, handbook.Ran), strings.HasPrefix(body, handbook.NotRan):
			flush()
			leave(indent)
			out.WriteString(label(body))
		case mark != nil:
			flush()
			tag := "ol"
			if mark[2] == "-" {
				tag = "ul"
			}
			leave(indent + 1)
			if n := len(open); n > 0 && open[n-1].indent == indent {
				out.WriteString("</li>\n<li>")
			} else {
				out.WriteString("<" + tag + "><li>")
				open = append(open, list{indent, tag})
			}
			para = []string{body[len(mark[2])+1:]}
		default:
			if len(para) == 0 {
				leave(indent)
			}
			para = append(para, body)
		}
	}
	flush()
	leave(0)
	// oopsdex:ignore: paragraph, inline, label and codeBlock escape every piece of text, and only add our own tags
	return template.HTML(out.String())
}

func cutIndent(line string, n int) string {
	for ; n > 0 && strings.HasPrefix(line, " "); n-- {
		line = line[1:]
	}
	return line
}

// paragraph gives a command at the end its own box, with a button to copy it.
func paragraph(text string) string {
	if m := lastCommand.FindStringSubmatch(text); m != nil && strings.Count(m[1], "`")%2 == 0 {
		return "<p>" + inline(m[1]) + "</p>\n" + codeBlock(m[2])
	}
	if code := strings.Trim(text, "`"); len(code) == len(text)-2 && !strings.Contains(code, "`") {
		return codeBlock(code)
	}
	return "<p>" + inline(text) + "</p>\n"
}

// label is the line that says whether a step ran on a real app, see handbook.WithLabels. A drawing
// takes the place of its sign, because not every font has it.
func label(text string) string {
	if words, ok := strings.CutPrefix(text, handbook.Ran); ok {
		return `<p class="ran"><svg viewBox="0 0 20 20" aria-hidden="true"><path d="M3.5 10.6l4.3 4.3 8.7-9.6"/></svg>` + ranWords(words) + "</p>\n"
	}
	return `<p class="not-ran"><svg viewBox="0 0 20 20" aria-hidden="true"><circle cx="10" cy="10" r="6.5"/></svg>` +
		html.EscapeString(strings.TrimPrefix(text, handbook.NotRan)) + "</p>\n"
}

// ranWords also draws the sign in the middle of a line about several versions, see handbook.Row.
func ranWords(text string) string {
	works, fails, ok := strings.Cut(text, " "+handbook.Fails)
	if !ok {
		return html.EscapeString(text)
	}
	return "<span>" + html.EscapeString(works) + ` <span class="fails"><svg viewBox="0 0 20 20" aria-hidden="true"><path d="M5 5l10 10M15 5L5 15"/></svg>&#160;` +
		html.EscapeString(fails) + "</span></span>"
}

// bold is **important** text, but not 2 ** 3 ** 4.
var bold = regexp.MustCompile(`\*\*([^\s*](?:[^*]*[^\s*])?)\*\*`)

func inline(text string) string {
	parts := strings.Split(text, "`")
	for i, p := range parts {
		parts[i] = html.EscapeString(p)
		if i%2 == 1 {
			parts[i] = "<code>" + parts[i] + "</code>"
		} else {
			parts[i] = bold.ReplaceAllString(parts[i], "<strong>$1</strong>")
		}
	}
	return strings.Join(parts, "")
}

func codeBlock(code string) string {
	return "<div class=\"code\"><pre><code>" + html.EscapeString(code) + "</code></pre></div>\n"
}
