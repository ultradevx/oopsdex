package yaml

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// show writes a value like JSON, with the line of each value behind it.
func show(n *Node) string {
	var parts []string
	switch n.Kind {
	case Map:
		for _, p := range n.Pairs {
			parts = append(parts, fmt.Sprintf("%s:%s", p.Key, show(p.Value)))
		}
		return "{" + strings.Join(parts, " ") + "}"
	case List:
		for _, item := range n.Items {
			parts = append(parts, show(item))
		}
		return "[" + strings.Join(parts, " ") + "]"
	}
	return fmt.Sprintf("%q@%d", n.Text, n.Line)
}

func TestParse(t *testing.T) {
	for _, tt := range []struct{ text, want string }{
		{"a: 1\nb: two words # comment\n# c\nc:\nd: ''\n", `{a:"1"@1 b:"two words"@2 c:""@4 d:""@5}`},
		{"a:\n  b:\n    c: 1\n  d: 2\n", `{a:{b:{c:"1"@3} d:"2"@4}}`},
		{"a:\n- 1\n- b: 2\n  c: 3\n-\n  d: 4\ne: 5\n", `{a:["1"@2 {b:"2"@3 c:"3"@4} {d:"4"@6}] e:"5"@7}`},
		{"a:\n    - - 1\n      - 2\n    - []\n", `{a:[["1"@2 "2"@3] []]}`},
		{"- a: 1\n\n  b:\n    - c\n- 2", `[{a:"1"@1 b:["c"@4]} "2"@5]`},
		{"a: {b: 1, 'c': [x, \"y z\"], d: }\n", `{a:{b:"1"@1 c:["x"@1 "y z"@1] d:""@1}}`},
		{"a: [1, 2, # two\n  3,\n]\nb: [\n  x: 1\n]\n", `{a:["1"@1 "2"@1 "3"@2] b:[{x:"1"@5}]}`},
		{`a: {"b":1, c: http://x.y/z?a=b}`, `{a:{b:"1"@1 c:"http://x.y/z?a=b"@1}}`},
		{"a: 'it''s'\nb: \"a\\tb \\u00e9 \\\"x\\\"\"\n\"c d\": 1\n'e:f': 2\n", `{a:"it's"@1 b:"a\tb é \"x\""@2 c d:"1"@3 e:f:"2"@4}`},
		{"a: one\n  two\n\n  three\nb: \"one\n  two\"\n", `{a:"one two\nthree"@1 b:"one two"@5}`},
		{"a: |\n  one\n    two # no comment\n\n  three: x\n\nb: >-\n  one\n  two\n", `{a:"one\n  two # no comment\n\nthree: x"@1 b:"one two"@7}`},
		{"a: |2\n    x\nb: |+\nc: 1\n", `{a:"  x"@1 b:""@3 c:"1"@4}`},
		{"- |\n  a\n- >\n  b\n", `["a"@1 "b"@3]`},
		{"a: http://x:80/y#z\nb: a:b\nc: 12:30\n", `{a:"http://x:80/y#z"@1 b:"a:b"@2 c:"12:30"@3}`},
		{"x: &x\n  a: 1\n  b: 2\ny:\n  <<: *x\n  b: 3\nz: *x\nl: [*x]\n", `{x:{a:"1"@2 b:"2"@3} y:{a:"1"@2 b:"3"@6} z:{a:"1"@2 b:"2"@3} l:[{a:"1"@2 b:"2"@3}]}`},
		{"a: !Ref b\nc: !!str 1\nd: !Sub\n  - x\ne: &e !t v\nf: *e\n", `{a:"b"@1 c:"1"@2 d:["x"@4] e:"v"@5 f:"v"@5}`},
		{"on: push\r\njobs:\r\n  a: 1\r\n", `{on:"push"@1 jobs:{a:"1"@3}}`},
		{"%YAML 1.2\n---\na: 1\n---\n# nothing\n---\nb: 2\n...\n", `{a:"1"@3} {b:"2"@7}`},
		{"--- # first\na: 1\n--- hello\n", `{a:"1"@2} "hello"@3`},
		{"---\n- 1\n", `["1"@2]`},
		{"", ""},
		{"# only this\n", ""},
		{"hello", `"hello"@1`},
		{"\"a: b\"", `"a: b"@1`},
		{"a: \"x \\\n  y\"\n", `{a:"x y"@1}`},
		{"a: \"x\\\\\n  a\"\n", `{a:"x\\ a"@1}`},
		{"a:\n  - 'x\n\n  y'\nb: 1\n", `{a:["x\ny"@2] b:"1"@5}`},
		{"a: 1\na: 2\nb: {c: 1, c: 2}\n", `{a:"1"@1 a:"2"@2 b:{c:"1"@3 c:"2"@3}}`},
		{"a: # why\n  b: 1\nc: -1\nd: - x\n", `{a:{b:"1"@2} c:"-1"@3 d:"- x"@4}`},
	} {
		docs, err := Parse([]byte(tt.text))
		var got []string
		for _, d := range docs {
			got = append(got, show(d))
		}
		if err != nil || strings.Join(got, " ") != tt.want {
			t.Errorf("%q\n got %s (%v)\nwant %s", tt.text, strings.Join(got, " "), err, tt.want)
		}
	}
}

// It says the line and the reason, and gives no result.
func TestParseMistakes(t *testing.T) {
	for text, want := range map[string]string{
		"a: 1\n\tb: 2\n":                         "line 2: it starts with a tab",
		"a:\n  b: 1\n c: 2\n":                    `line 3: it has more spaces`,
		"a: 1\n  b: 2\n":                         `line 2: the value has a ":"`,
		"a: 1\nb\n":                              `line 2: there is no ":" after the key`,
		"a: 1\n- b\n":                            "line 2",
		"a: b: c\n":                              `line 1: the value has a ":"`,
		"a: [1, 2\nb: 3\n":                       "line",
		"a: \"x\nb: 1\n":                         "line 1: the quote \" is never closed",
		"a: 'x' y\n":                             `line 1: there is something behind the end of a text`,
		"a: [1] y\n":                             `line 1: there is something behind the end of the [`,
		"a: *b\n":                                "line 1: it uses a *name",
		"? a\n: b\n":                             `line 1: keys with "?"`,
		"a: {{ .Values.a }}\n":                   "line 1: it is a template with {{",
		"{{- if .Values.a }}\na: 1\n":            "line 1: it is a template with {{",
		"a: 1\n{{- end }}\n":                     "line 2: it is a template with {{",
		"a: @b\n":                                "line 1: a value can't start with \"@\"",
		"a: %b\n":                                "line 1: a value can't start with \"%\"",
		"a: \"\\q\"\n":                           `line 1: YAML doesn't know \q`,
		"a: \"\\u12\"\n":                         "line 1: ",
		"a: |x\n":                                "line 1: only signs like |",
		"a\xff":                                  "it isn't UTF-8 text",
		": 1\n":                                  `line 1: there is no key`,
		"[a]: 1\n":                               "line 1",
		strings.Repeat("[", 200):                 "too many levels",
		strings.Repeat("- ", 200) + "a":          "too many levels",
		"a: &a [x,x,x,x,x,x,x,x,x,x]\n" + bomb(): "the file is too big",
	} {
		docs, err := Parse([]byte(text))
		if err == nil || !strings.Contains(err.Error(), want) || docs != nil {
			t.Errorf("%.60q: got %v, want %q", text, err, want)
		}
	}
}

// bomb is a small file that would become a billion values.
func bomb() string {
	var out strings.Builder
	last := "a"
	for _, name := range strings.Split("b c d e f g h i", " ") {
		fmt.Fprintf(&out, "%s: &%s [%s]\n", name, name, strings.TrimSuffix(strings.Repeat("*"+last+",", 10), ","))
		last = name
	}
	return out.String()
}

func TestRules(t *testing.T) {
	const text = `on:
  push:
  pull_request_target: {types: [opened]}
jobs:
  a:
    steps:
      - uses: actions/checkout@v4
        with: {ref: main}
      - name: hello
        run: |
          echo one

          echo two
          echo one
      - run: echo one
  b:
    steps: [{run: "echo two"}]
`
	docs, err := Parse([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	for rule, want := range map[string][]int{
		"on.pull_request_target":      {3},
		"on.push":                     {2},
		"on.workflow_dispatch":        nil,
		"on: push":                    nil,
		"jobs.*.steps[].run: one":     {11, 14, 15},
		"jobs.*.steps[].run: two$":    {13, 17},
		"jobs.b.steps[].run: two$":    {17},
		"**.run: two$":                {13, 17},
		"**.steps[].with.ref: ^main$": {8},
		"jobs.*.steps: x":             nil,
		"jobs.steps[].run":            nil,
		"on.*.types[]: ^opened$":      {3},
		"**.steps":                    {6, 17},
	} {
		r, err := ParseRule(rule)
		if err != nil {
			t.Errorf("%s: %v", rule, err)
			continue
		}
		if got := r.Find(docs); !slices.Equal(got, want) {
			t.Errorf("%s: got lines %v, want %v", rule, got, want)
		}
	}
	for rule, want := range map[string]string{
		"a.b: (":   "regular expression",
		"a..b":     `can't read ""`,
		"a.b[0].c": `can't read "b[0]"`,
		"*.*[]":    "at least one key",
		"a.**":     "can't end with **",
		"**[].a":   `can't read "**[]"`,
		"":         "can't read",
	} {
		if _, err := ParseRule(rule); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", rule, err, want)
		}
	}
	if r, _ := ParseRule("a.*.steps[]"); r.Word() != "steps" {
		t.Errorf("the word is %q", r.Word())
	}
}

// A broken line can have a password, and the reason is also shown in public logs.
func TestNoTextOfTheFileInMistakes(t *testing.T) {
	for _, text := range []string{
		"a: Winter: x", "a: 'b' Winter", "a: [b] Winter", "a: [b Winter: c} Winter", "a: 1\nWinter", "a:\n  b: 1\n Winter: 1",
		"a: *Winter", "a: *b Winter", "a: |Winter", "a: 1\n  Winter", "[Winter]: 1", "*Winter : 1", "a: {b: 'Winter} ", "a: \"\\uWinter\"",
		"a: {b: , Winter} ]", "- a\nWinter: 1", "a: 1\n- Winter", "a: @Winter", "a: [b, {Winter: c]]",
	} {
		if _, err := Parse([]byte(text)); err != nil && strings.Contains(err.Error(), "Winter") {
			t.Errorf("%q: %v", text, err)
		}
	}
}

// A sign with too few digits, or a number that no sign has, is a mistake in the file, and never
// a crash.
func TestWrongSigns(t *testing.T) {
	for _, text := range []string{`"\xa\\"`, `"\x"`, `"\xa"`, `"\u00e\\"`, `"\U0000004\n"`, `"\x+1"`, `"\UFFFFFFFF"`, `"\U00110000"`} {
		if docs, err := Parse([]byte("a: " + text)); err == nil {
			t.Errorf("%s: got %q, want an error", text, docs[0].Pairs[0].Value.Text)
		}
	}
	docs, err := Parse([]byte(`a: "\x41\u00e9\U0001F600"`))
	if err != nil || docs[0].Pairs[0].Value.Text != "Aé😀" {
		t.Errorf("got %v, %v", docs, err)
	}
}

func FuzzParse(f *testing.F) {
	f.Add("a:\n  - b: [1, {c: 'd'}]\n    e: |\n      f\n")
	f.Add("a: &x \"\\u00e9\"\nb: *x\n<<: {c: d}\n")
	f.Add("!a ': 1\n- !Sub \"b: c\"\n")
	f.Add("\v\":")
	f.Add(`"\xa\\"`)
	f.Fuzz(func(t *testing.T, text string) {
		docs, err := Parse([]byte(text))
		if err != nil && docs != nil {
			t.Error("an error and a result")
		}
		lines := strings.Count(text, "\n") + 1
		var walk func(n *Node)
		walk = func(n *Node) {
			if n.Line < 1 || n.Line > lines || n.First+len(n.Lines) > lines+1 {
				t.Errorf("line %d (%d+%d) of %d", n.Line, n.First, len(n.Lines), lines)
			}
			for _, p := range n.Pairs {
				walk(p.Value)
			}
			for _, item := range n.Items {
				walk(item)
			}
		}
		for _, d := range docs {
			if len(text) < 2000 {
				walk(d)
			}
		}
	})
}
