package check

import (
	"slices"
	"strings"
	"testing"
)

// withoutNear is for tests that are about something else.
func withoutNear(places []Place) []Place {
	out := slices.Clone(places)
	for i := range out {
		out[i].Near = Near{}
	}
	return out
}

func TestNear(t *testing.T) {
	// A key is put together here, so that nobody looks for it in this file.
	key := "ghp_" + "Zk3vQ8xLr2TnW7cYb5HdJf9sPa4MgE6uKo1X"
	type want struct{ before, after, indent, found string }
	for name, tt := range map[string]struct {
		file, text string
		line       int // of the problem, if there are several
		want
	}{
		"in the middle": {"a.js", "app.get('/', (req, res) => {\n\tconst rows = db.query(\"SELECT a FROM b WHERE id=\" + req.query.id);\n\tres.end();\n});\n", 2,
			want{"app.get('/', (req, res) => {", "\tres.end();", "\t", `db.query("SELECT a FROM b WHERE id=" + req.query.id`}},
		"the only line":                {"a.js", "x = db.query(\"SELECT a FROM b WHERE id=\" + id);", 1, want{"", "", "", `db.query("SELECT a FROM b WHERE id=" + id`}},
		"empty lines around it":        {"a.js", "a()\n\ndb.query(\"SELECT a FROM b WHERE id=\" + id);\n  \nb()\n", 3, want{}},
		"a template":                   {"a.js", "const sql = `SELECT a FROM b WHERE id = ${req.params.id} LIMIT 1`;\n", 1, want{"", "", "", "`SELECT a FROM b WHERE id = ${req.params.id"}},
		"all of the line says nothing": {"main.go", "x := 1\nc.InsecureSkipVerify = true\n", 2, want{"x := 1", "", "", ""}},
		"wide characters":              {"a.js", "支付()\n支付(); db.query(\"SELECT a FROM b WHERE id=\" + id);\n", 2, want{"支付()", "", "", `db.query("SELECT a FROM b WHERE id=" + id`}},
		"secrets in the lines around it": {"a.js", "const password = 'Hunter2-and-more';\nnew https.Agent({ rejectUnauthorized: false });\nlogin('" + key + "');\n", 2,
			want{"const password = [hidden];", "login('[hidden]');", "", "rejectUnauthorized: false"}},
		"a weak password of a service": {"compose.yml", "services:\n  db:\n    environment:\n      POSTGRES_PASSWORD: abc\n    privileged: true\n", 5,
			want{"      POSTGRES_PASSWORD: [hidden]", "", "    ", ""}},
		"inside of a private key": {"a.js", "const key = `-----BEGIN PRIVATE KEY-----\nMIIEvQIBADANBgkq\nhkiG9w0BAQEFAASC\n-----END PRIVATE KEY-----`;\n", 1,
			want{"", "[hidden]", "", ""}},
		"a secret on the line itself": {"a.js", "a()\nsend('" + key + "')\n", 2, want{"a()", "", "", ""}},
	} {
		report, _ := find(t, writeProject(t, map[string]string{tt.file: tt.text}))
		at := -1
		var places []Place
		for _, f := range report.Findings {
			places = append(places, f.Places...)
		}
		for i, p := range places {
			if p.Line == tt.line {
				at = i
			}
		}
		if at < 0 {
			t.Errorf("%s: no problem in line %d: %+v", name, tt.line, places)
			continue
		}
		p := places[at]
		if got := (want{p.Near.Before, p.Near.After, p.Near.Indent, p.Text[p.Near.Start:p.Near.End]}); got != tt.want {
			t.Errorf("%s:\ngot  %+v\nwant %+v", name, got, tt.want)
		}
		if strings.Contains(p.Near.Before+p.Near.After+p.Text, key) {
			t.Errorf("%s: a key is shown: %+v", name, p)
		}
	}
}
