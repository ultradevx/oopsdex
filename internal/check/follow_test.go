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
		"header.js": `const table = "users";
app.get("/", (req, res) => {
	const { "x-tenant-id": tenant } = req.headers;
	const where = " WHERE tenant = " + tenant;
	db.query("SELECT a FROM b".concat(where));
});
function find({ "table-name": table }) {
	return db.query("SELECT a FROM " + table);
}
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
		{File: "header.js", Line: 5, Text: `db.query("SELECT a FROM b".concat(where));`, From: 3},
		{File: "header.js", Line: 8, Text: `return db.query("SELECT a FROM " + table);`},
		{File: "lines.js", Line: 4, Text: `res.json(await db.query("SELECT a FROM b".concat(where)));`, From: 2},
		{File: "pattern.js", Line: 2, Text: `const sql = "SELECT a FROM b WHERE id = " + req.query.id;`},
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
