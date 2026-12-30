package project

import (
	"strings"
	"testing"
)

func TestAddIgnore(t *testing.T) {
	// "@" is the line with the problem, and "" means that there is no safe place.
	for _, tt := range []struct{ name, text, want string }{
		{"a.js", "@run(x)\n", "run(x) // oopsdex:ignore\n"},
		{"a.js", "@run(x) // hello\n", "run(x) // hello // oopsdex:ignore\n"},
		{"a.js", "a = `\n  @x\n`\n", ""},
		{"a.js", "\t@a = `x\ny`\n", "\t// oopsdex:ignore\n\ta = `x\ny`\n"},
		{"a.js", "a('it`s')\n@run(x)\n", "a('it`s')\nrun(x) // oopsdex:ignore\n"},
		{"a.js", "/*\n@run(x)\n*/", ""},
		{"a.ts", "a = `x`\r\n@b = `${c\r\n}`\r\n", "a = `x`\r\n// oopsdex:ignore\r\nb = `${c\r\n}`\r\n"},
		{"a.tsx", "return <div\n  @dangerouslySetInnerHTML={{ __html: x }}\n/>", "return <div\n  dangerouslySetInnerHTML={{ __html: x }} // oopsdex:ignore\n/>"},
		{"a.jsx", "@<div dangerouslySetInnerHTML={{ __html: x }} />\n", "<div /* oopsdex:ignore */ dangerouslySetInnerHTML={{ __html: x }} />\n"},
		{"a.jsx", "<p>\n  @{x}\n</p>\n", ""},
		{"a.jsx", "@items.map((i) =>\n", "items.map((i) => // oopsdex:ignore\n"},
		{"a.go", "q := `\n@x`\n", "q := `\nx` // oopsdex:ignore\n"},
		{"a.go", "@q := `x\n`\n", "// oopsdex:ignore\nq := `x\n`\n"},
		{"a.rs", "let q = \"a\n@b\n\";\n", ""},
		{"a.rs", "let q = r#\"a\"#;\n@run(x);\n", ""},
		{"a.cs", "var q = @\"a\n@b\";\n", ""},
		{"a.php", "<?php\n@run($x);\n", "<?php\nrun($x); // oopsdex:ignore\n"},
		{"a.php", "<?php\n$q = 'a\n@b\n';\n", ""},
		{"a.php", "<?php\n@?><p><?= $x ?>\n", ""},
		{"a.php", "<?php\n$q = <<<SQL\n@a\nSQL;\n", ""},
		{"a.blade.php", "@<p>{!! $x !!}</p>\n", "<p>{!! $x !!}</p> {{-- oopsdex:ignore --}}\n"},
		{"a.blade.php", "@@php\n$x = [\n@y(function () { }\n@endphp", ""},
		{"a.py", "@run(x)\n", "run(x)  # oopsdex:ignore\n"},
		{"a.py", "q = \"\"\"\n@x\n\"\"\"\n", ""},
		{"a.py", "@run(x, \\\n  y)\n", "# oopsdex:ignore\nrun(x, \\\n  y)\n"},
		{"a.py", "run(x, \\\n  @y)\n", "run(x, \\\n  y)  # oopsdex:ignore\n"},
		{"a.rb", "# don't\n@run(x)\n", "# don't\nrun(x) # oopsdex:ignore\n"},
		{"a.rb", "q = <<~SQL\n  @x\nSQL\n", ""},
		{"a.sh", "a='\n@x\n'\n", ""},
		{"a.yml", "a:\n  @b: c\n", "a:\n  b: c # oopsdex:ignore\n"},
		{"a.yml", "a: |\n  b\n\n  @c\n", ""},
		{"a.yml", "@a: >-\n  b\n", ""},
		{".env", "A=1\n@B=2\n", "A=1\n# oopsdex:ignore\nB=2\n"},
		{"Dockerfile", "RUN a \\\n  @b\n", "RUN a \\\n  # oopsdex:ignore\n  b\n"},
		{"a.json", "@{}\n", ""},
		{"a.html", "@<p>\n", ""},
	} {
		at := strings.LastIndex(tt.text, "@")
		if tt.name == "a.blade.php" && strings.HasPrefix(tt.text, "@@php") {
			at = strings.Index(tt.text, "@y")
		}
		if tt.name == "a.blade.php" && strings.HasPrefix(tt.text, "@<") {
			at = 0
		}
		text := tt.text[:at] + tt.text[at+1:]
		line := strings.Count(text[:at], "\n") + 1
		got := ""
		if in, ok := AddIgnore(tt.name, []byte(text), line); ok {
			lines := strings.SplitAfter(text, "\n")
			l := lines[in.Line-1]
			lines[in.Line-1] = l[:in.Column] + in.Text + l[in.Column:]
			got = strings.Join(lines, "")
		}
		if got != tt.want {
			t.Errorf("%s: %q\n got %q\nwant %q", tt.name, tt.text, got, tt.want)
		}
	}
	for _, line := range []int{-1, 0, 3} {
		if _, ok := AddIgnore("a.js", []byte("a\n"), line); ok {
			t.Errorf("there is no line %d", line)
		}
	}
}
