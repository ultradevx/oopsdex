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
		"object.js": `function a(req) {
	const where = " WHERE id = " + req.query.id;
	db.query({ "text": "SELECT a FROM b".concat(where), "values": [] });
	db.query({ "text": "SELECT a FROM b WHERE id = $1", "values": [req.query.id, where] });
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
		"sort.js": `const COLUMNS = ["name", "age"];
app.get("/a", (req, res) => {
	const { sort } = req.query;
	if (!COLUMNS.includes(sort)) return res.sendStatus(400);
	db.query("SELECT a FROM b ORDER BY " + sort);
	db.query("SELECT a FROM b ORDER BY ".concat(sort));
});
app.get("/b", (req, res) => {
	const { sort } = req.query;
	if (!COLUMNS.includes(sort)) console.log("unknown column");
	db.query("SELECT a FROM b ORDER BY " + sort);
});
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
		{File: "object.js", Line: 3, Text: `db.query({ "text": "SELECT a FROM b".concat(where), "values": [] });`, From: 2},
		{File: "pattern.js", Line: 2, Text: `const sql = "SELECT a FROM b WHERE id = " + req.query.id;`},
		{File: "rows.js", Line: 3, Text: `return db.query("SELECT a FROM " + table +`},
		{File: "rows.js", Line: 11, Text: `db.query("SELECT a FROM " + table +`, From: 12},
		{File: "sort.js", Line: 11, Text: `db.query("SELECT a FROM b ORDER BY " + sort);`},
		{File: "template.js", Line: 3, Text: "db.query(`SELECT a FROM ${TABLE}", From: 4},
		{File: "template.js", Line: 8, Text: "db.query(`SELECT ${ID} FROM a", From: 7},
	}
	cache := t.TempDir()
	for _, what := range []string{"empty cache", "full cache"} {
		r, err := ProjectCached(root, nil, checks, cache)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Findings) != 1 || r.Findings[0].Check.ID != "security/js/node/sql-injection" || !slices.Equal(withoutNear(r.Findings[0].Places), want) {
			t.Errorf("%s: got %+v", what, r.Findings)
		}
	}

	// In an editor, the whole line is marked.
	marks := Text("a.js", []byte("function a(req) {\n  const s = 'SELECT '.concat(req.query.a);\n  db.query(s);\n}"), checks)
	if len(marks) != 1 || marks[0].Line != 3 || marks[0].Start != 2 || marks[0].End != 14 {
		t.Errorf("in an editor: got %+v", marks)
	}
}

// TestFollowPython is the same for Python, with the three ways to get a value from a visitor.
func TestFollowPython(t *testing.T) {
	checks, err := handbook.LoadChecks(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	for name, text := range map[string]string{
		"flask_app.py": `from flask import request

def user():
    id = request.args.get("id")
    parts = ["SELECT * FROM users"]
    parts.append("WHERE id = " + id)
    return db.execute(" ".join(parts))
`,
		"django_app.py": `class Users(View):
    """All users."""

    def get(self, request):
        """Shows them."""
        order = self.request.GET["order"]
        with connection.cursor() as cursor:
            cursor.execute(f"""
                SELECT * FROM users
                ORDER BY {order}
            """)
`,
		"fastapi_app.py": `@app.get("/users/{id}")
async def user(
    id: str,
    page: int = 1,
):
    where = "WHERE id = " + id
    rows = await db.execute(text(" ".join(["SELECT * FROM users", where])))
    return rows, await db.execute(f"SELECT * FROM users LIMIT {page}")
`,
		"fine.py": `table = "users"
db.execute("SELECT count(*) FROM " + table)

id = int(request.args["id"])
db.execute(f"SELECT * FROM users WHERE id = {id}")
`,
		"ignored.py": `def user():
    parts = ["SELECT * FROM users", "WHERE id = " + request.args["id"]]
    db.execute(" ".join(parts))  # oopsdex:ignore only for admins
`,
		// The value isn't on the first line of the query, and only that one fits to a pattern.
		"rows.py": `TABLE = "users"
def find(id):
    db.execute("SELECT * FROM " + TABLE +
               " WHERE id = " + id)
    db.execute("SELECT * FROM " + TABLE +
               " WHERE id = " + str(int(id)))
def page():
    db.execute("SELECT * FROM " + TABLE +
               " LIMIT " + request.args["page"])
`,
		// It can't read this, so the patterns decide alone.
		"broken.py": `table = "users"
db.execute("SELECT count(*) FROM " + table
def user(:
    where = "WHERE id = " + request.args["id"]
    db.execute(" ".join(["SELECT * FROM users", where]))
`,
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want := []Place{
		{File: "broken.py", Line: 2, Text: `db.execute("SELECT count(*) FROM " + table`},
		{File: "django_app.py", Line: 8, Text: `cursor.execute(f"""`, From: 6},
		{File: "fastapi_app.py", Line: 7, Text: `rows = await db.execute(text(" ".join(["SELECT * FROM users", where])))`, From: 3},
		{File: "flask_app.py", Line: 7, Text: `return db.execute(" ".join(parts))`, From: 4},
		{File: "rows.py", Line: 3, Text: `db.execute("SELECT * FROM " + TABLE +`},
		{File: "rows.py", Line: 8, Text: `db.execute("SELECT * FROM " + TABLE +`, From: 9},
	}
	r, err := Project(root, checks)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Findings) != 1 || r.Findings[0].Check.ID != "security/python/sql-injection" || !slices.Equal(withoutNear(r.Findings[0].Places), want) {
		t.Errorf("got %+v", r.Findings)
	}
}
