package check

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// TestFollow has a problem over several lines, and code that only looks like one.
func TestFollow(t *testing.T) {
	checks, err := handbook.LoadChecks(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	for name, text := range map[string]string{
		"lines.js": `app.get("/", async (req, res) => {
	const id = req.query.id;
	const where = " WHERE id = " + id;
	res.json(await db.query("SELECT a FROM b".concat(where)));
});
`,
		"fine.ts": `const TABLE = { users: "users" };
app.get("/", async (req: Request, res: Response) => {
	const page = Number(req.query.page);
	res.json(await db.query("SELECT a FROM " + TABLE.users + " LIMIT " + page * 20));
});
`,
		"ignored.js": `function a(req) {
	const where = " WHERE id = " + req.query.id;
	db.query("SELECT a FROM b".concat(where)); // oopsdex:ignore only for admins
}
`,
		"pattern.js": `function a(req) {
	const sql = "SELECT a FROM b WHERE id = " + req.query.id;
	db.query(sql);
}
`,
		// The value isn't on the first line of the query, and only that one fits to a pattern.
		"rows.js": `const table = "users";
function find(id) {
	return db.query("SELECT a FROM " + table +
		" WHERE id = " + id);
}
function page(number) {
	return db.query("SELECT a FROM " + table +
		" LIMIT " + Number(number));
}
app.get("/", (req, res) => {
	db.query("SELECT a FROM " + table +
		" WHERE id = " + req.query.id);
});
`,
		// The pattern for exceptions fits to the first line, but not to the one with the value.
		"template.js": "const TABLE = 'users';\nfunction a(req) {\n\tdb.query(`SELECT a FROM ${TABLE}\n\t\tWHERE id = ${req.query.id}`);\n" +
			"\tdb.query(`SELECT a FROM ${TABLE}\n\t\tWHERE id = ${Number(req.query.id)}`);\n" +
			"\tconst ID = req.query.id;\n\tdb.query(`SELECT ${ID} FROM a\n\t\tWHERE id = ${ID + req.query.id}`);\n}\n",
		"broken.js": `const page = 1;
db.query("SELECT a FROM b LIMIT " + page;
`,
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want := []Place{
		{File: "broken.js", Line: 2, Text: `db.query("SELECT a FROM b LIMIT " + page;`},
		{File: "lines.js", Line: 4, Text: `res.json(await db.query("SELECT a FROM b".concat(where)));`, From: 2},
		{File: "pattern.js", Line: 2, Text: `const sql = "SELECT a FROM b WHERE id = " + req.query.id;`},
		{File: "rows.js", Line: 3, Text: `return db.query("SELECT a FROM " + table +`},
		{File: "rows.js", Line: 11, Text: `db.query("SELECT a FROM " + table +`, From: 12},
		{File: "template.js", Line: 3, Text: "db.query(`SELECT a FROM ${TABLE}", From: 4},
		{File: "template.js", Line: 8, Text: "db.query(`SELECT ${ID} FROM a", From: 7},
	}
	cache := t.TempDir()
	for _, what := range []string{"empty cache", "full cache"} {
		r, err := ProjectCached(root, nil, checks, cache)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Findings) != 1 || r.Findings[0].Check.ID != "security/js/node/sql-injection" || !slices.Equal(r.Findings[0].Places, want) {
			t.Errorf("%s: got %+v", what, r.Findings)
		}
	}

	// In an editor, the whole line is marked.
	marks := Text("a.js", []byte("function a(req) {\n  const s = 'SELECT '.concat(req.query.a);\n  db.query(s);\n}"), checks)
	if len(marks) != 1 || marks[0].Line != 3 || marks[0].Start != 2 || marks[0].End != 14 {
		t.Errorf("in an editor: got %+v", marks)
	}
}
