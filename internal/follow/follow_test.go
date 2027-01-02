package follow

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

var sql = Rules{
	From: regexp.MustCompile(`^(?:req|request|ctx\.request|ctx)\.(?:query|body|params|headers|cookies)$|^req\.(?:get|param)\(\)$`),
	Safe: regexp.MustCompile(`^(?:parseInt|Number)$|(?i:escape|quote|sanitize)`),
	Into: regexp.MustCompile(`(?:^|\.)(?:query|execute|raw)$`),
	Text: regexp.MustCompile(`(?i)\b(?:select|insert into|update|delete from|where|order by|and|limit)\b`),
}

func TestFound(t *testing.T) {
	// "<" marks the lines that must be found.
	for name, code := range map[string]string{
		"three lines": `
			app.get("/", async (req, res) => {
				const id = req.query.id;
				const where = " WHERE id = " + id;
				await db.query("SELECT * FROM users" + where); // <
			});`,
		"after +=": `
			function find(req) {
				let sql = "SELECT * FROM users";
				if (req.query.name) sql += " WHERE name = '" + req.query.name + "'";
				return db.query(sql); // <
			}`,
		"one name of an object": `
			const find = async (req, res) => {
				const { id, page = 1 } = req.query
				const sql = ` + "`SELECT * FROM users WHERE id = ${id}`" + `
				const rows = await pool.query(sql) // <
			}`,
		"two levels": `function a(req) { const { query: { id }, body } = req; db.query("SELECT " + id); // <
			db.query("SELECT " + body.name); } // <`,
		"the request itself": `const q = (req) => { const input = req.body; db.execute("DELETE FROM a WHERE b = " + input.b); } // <`,
		"a list": `
			function find(req) {
				const parts = ["SELECT * FROM users"];
				parts.push("WHERE name = '" + req.body.name.trim() + "'");
				db.query(parts.join(" ")); // <
			}`,
		"a loop": `
			function find(req) {
				let sql = "SELECT * FROM users WHERE 1 = 1";
				for (const key of Object.keys(req.query)) {
					sql += " AND " + key + " = 1";
				}
				db.query(sql); // <
			}`,
		"an object with the text": `function a(req) { const sql = "SELECT " + req.query.a; db.query({ text: sql, values: [] }); } // <`,
		"an object with quotes": `function a(req) { const sql = "SELECT " + req.query.a; db.query({ "text": sql, "values": [] }); // <
			db.query({ 'timeout': 1, 'sql': sql }); // <
			db.query({ "query": sql }); } // <`,
		"TypeScript": `
			export class Users {
				constructor(private readonly db: Pool) {}
				async find(req: Request<{ id: string }>): Promise<User[]> {
					const id: string = req.params.id as string;
					const sql: string = "SELECT * FROM users WHERE id = " + id;
					return this.db.query<User[]>(sql); // <
				}
			}`,
		"either":              `function a(req) { const sort = req.query.sort ? req.query.sort : "id"; db.query("SELECT a ORDER BY " + sort); } // <`,
		"with ||":             `function a(req) { const sort = req.query.sort || "id"; db.raw("SELECT a ORDER BY " + sort); } // <`,
		"after a calculation": `function a(req) { const s = 2 * 3 + "SELECT " + 4 / 2 + req.query.a; for (let i = 0; i + 1 / 2 < 3 - 1; i++) db.query(s) } // <`,
		"a header":            `function a(req) { const id = req.get("x-id"); db.query("SELECT " + id); } // <`,
		"a header in quotes": `function a(req) { const { "x-tenant-id": id, host } = req.headers; db.query("SELECT " + id); // <
			db.query("SELECT " + host); } // <`,
		"a name in quotes with a standard value": `function a(req) { const { 'x-id': id = "a" } = req.headers; db.query("SELECT " + id); } // <`,
		"two levels in quotes":                   `function a(req) { const { "headers": { "x-id": id } } = req; db.query("SELECT " + id); } // <`,
		"a name in a variable": `function a(req) { const { [NAME + "-id"]: id, [NAME]: { b } } = req.headers; db.query("SELECT " + id); // <
			db.query("SELECT " + b); } // <`,
		"the number of an element": `function a(req) { const { 0: id } = req.query.ids; db.query("SELECT " + id); } // <`,
		"no semicolons": `
			function a(req) {
				const id = req.query.id
				let sql = "SELECT * FROM a"
				sql = sql + " WHERE id = " + id
				db.query(sql) // <
			}`,
		"in a promise": `function a(req) { const s = "SELECT " + req.query.a; return new Promise((ok) => { db.query(s, (e, rows) => ok(rows)) }) } // <`,
		"in a switch":  `function a(req) { let s; switch (req.query.b) { case "x": s = "SELECT " + req.query.c; break; default: s = "" } db.query(s) } // <`,
	} {
		check(t, name, code, sql)
	}
}

func TestNotFound(t *testing.T) {
	for name, code := range map[string]string{
		"a list of values":                    `function a(req) { const sql = "SELECT * FROM a WHERE id = ?"; db.query(sql, [req.query.id]); }`,
		"an object with values":               `function a(req) { const q = { text: "SELECT $1", values: [req.query.id] }; db.query(q); db.query({ text: "SELECT $1", values: [req.query.id] }); }`,
		"an object with quotes":               `function a(req) { const a = "SELECT " + req.query.a; db.query({ "text": "SELECT $1", "values": [req.query.id], "name": a }); }`,
		"a number":                            `function a(req) { const id = parseInt(req.query.id, 10); const s = "SELECT " + id; db.query(s); }`,
		"a calculation":                       `function a(req) { const from = (req.query.page - 1) * 20; let s = "SELECT a LIMIT 20, "; s += from; db.query(s); }`,
		"a plus in front":                     `function a(req) { const id = +req.query.id; const s = "SELECT " + id; db.query(s); }`,
		"made safe later":                     `function a(req) { let id = req.query.id; id = Number(id); const s = "SELECT " + id; db.query(s); }`,
		"escaped":                             `function a(req) { const s = "SELECT " + mysql.escape(req.query.id); db.query(s); }`,
		"only the known ones":                 `function a(req) { const sort = req.query.sort; if (!COLUMNS.includes(sort)) return; const s = "SELECT a ORDER BY " + sort; db.query(s); }`,
		"only the known ones, without a name": `function a(req) { if (!COLUMNS.has(req.query.sort)) throw 1; const s = "SELECT a ORDER BY " + req.query.sort; db.query(s); }`,
		"with ?":                              `function a(req) { const { sort } = req.query; const by = ["a", "b"].includes(sort) ? sort : "a"; const s = "SELECT a ORDER BY " + by; db.query(s); }`,
		"compared":                            `function a(req) { let dir = req.query.dir; if (dir !== "asc" && dir !== "desc") dir = "asc"; const s = "SELECT a ORDER BY b " + dir; db.query(s); }`,
		"one of a fixed list":                 `const BY = { name: "name", age: "age" }; function a(req) { const by = BY[req.query.sort]; const s = "SELECT a ORDER BY " + by; db.query(s); }`,
		"signs for the values":                `function a(req) { const ids = req.body.ids; const s = "SELECT a WHERE id IN (" + ids.map(() => "?").join(",") + ")"; db.query(s, ids); }`,
		"numbers for the values":              `function a(req) { const ids = req.body.ids; const s = "SELECT a WHERE id IN (" + ids.map((_, i) => "$" + (i + 1)).join(",") + ")"; db.query(s, ids); }`,
		"the length":                          `function a(req) { const v = [req.query.a]; let s = "SELECT a WHERE b = $" + v.length; db.query(s, v); }`,
		"the argument of a function":          `function find(id) { const s = "SELECT " + id; db.query(s); }`,
		"another function":                    `function a(req) { const s = "SELECT " + clean(req.query.id); db.query(s); }`,
		"one calculation":                     `function a(req) { const s = "SELECT " + (req.query.a + 1 - 1) + req.query.b * 2 + -req.query.c; db.query(s); }`,
		"no SQL":                              `function a(req) { const term = req.query.q; cache.query("users:" + term); client.query(term); }`,
		"another variable with this name":     `function a(req) { const id = req.query.id; use(id); } function b(id) { const s = "SELECT " + id; db.query(s); }`,
		"a template with a function":          "function a(req) { const s = sql`SELECT ${req.query.id}`; db.query(s); }",
	} {
		check(t, name, code, sql)
	}
}

func check(t *testing.T, name, code string, rules Rules) {
	t.Helper()
	r, ok := JavaScript([]byte(code), rules)
	if !ok {
		t.Errorf("%s: it can't read this", name)
		return
	}
	var want, got []int
	for i, line := range strings.Split(code, "\n") {
		if strings.Contains(line, "// <") {
			want = append(want, i+1)
		}
	}
	for _, f := range r.Found {
		got = append(got, f.Line)
		if from := strings.Split(code, "\n")[f.From-1]; f.From > f.Line || !strings.Contains(from, "req") {
			t.Errorf("%s: the value doesn't come from line %d: %s", name, f.From, from)
		}
	}
	slices.Sort(got)
	if !slices.Equal(slices.Compact(got), want) {
		t.Errorf("%s: found lines %v, want %v:\n%s", name, got, want, code)
	}
}

func TestSafe(t *testing.T) {
	// "=" marks the lines where only safe values are put into a text.
	const code = `
const TABLE = "users";
let limit = 10;
const COLUMNS = ["id", "name"];
function a(req, id) {
	db.query(` + "`SELECT * FROM ${TABLE}`" + `); // =
	db.query("SELECT * FROM " + TABLE + " WHERE id = " + id);
	db.query("SELECT * FROM " + TABLE + " WHERE id = " + parseInt(id)); // =
	db.query(` + "`SELECT ${COLUMNS.join(\", \")} FROM ${TABLE}`" + `); // =
	db.query(` + "`SELECT a LIMIT ${limit}`" + `);
	const n = Number(req.query.n);
	db.query(` + "`SELECT a LIMIT ${n}, ${(n - 1) * 20}`" + `); // =
	db.query(` + "`SELECT a WHERE b IN (${req.body.ids.map(() => \"?\").join()})`" + `); // =
	const dir = req.query.dir === "desc" ? "DESC" : "ASC";
	db.query("SELECT a ORDER BY b " + dir); // =
	let sort = "a";
	if (req.query.b) { sort = "b"; }
	db.query("SELECT a ORDER BY " + sort); // =
	if (req.query.c) { sort = req.query.c; }
	db.query("SELECT a ORDER BY " + sort);
	db.query("SELECT " + TABLE); db.query("SELECT " + id);
	db.query("SELECT " + getName(TABLE));
	id = Number(id);
	db.query("SELECT " + id); // =
	for (let i = 0; i < 3; i++) {
		db.query("SELECT " + i); // =
		db.query("SELECT " + sort);
	}
	const later = () => db.query("SELECT " + sort);
	db.query("SELECT a" + " WHERE b"); // no value at all
}
function changes() { limit = window.limit; }
`
	r, ok := JavaScript([]byte(code), sql)
	if !ok {
		t.Fatal("it can't read this")
	}
	for i, line := range strings.Split(code, "\n") {
		if want := strings.HasSuffix(line, "// ="); r.Safe[i+1] != want {
			t.Errorf("line %d: safe is %v, want %v: %s", i+1, r.Safe[i+1], want, line)
		}
	}
}

// An object can change after it was made.
func TestSafeObjects(t *testing.T) {
	for code, want := range map[string]bool{
		"const T = { a: 'a' };\nfunction a() { db.query('SELECT ' + T.a) }":                               true,
		"const T = { a: 'a' };\nfunction a() { db.query('SELECT ' + T.a) }\nfunction b(x) { T.a = x }":    false,
		"const T = { a: 'a' };\nfunction a() { db.query('SELECT ' + T.a) }\nfunction b(x) { T['a'] = x }": false,
		"const T = ['a'];\nfunction a() { db.query('SELECT ' + T.join()) }\nfunction b(x) { T.push(x) }":  false,
		"const T = { a: 'a' };\nfunction a() { db.query('SELECT ' + T.a) }\nObject.assign(T, load())":     false,
		"let T = 'a';\nfunction a() { db.query('SELECT ' + T) }\nfunction b(x) { [T] = x }":               false,
		"let T = 'a';\nfunction a() { db.query('SELECT ' + T) }\nfunction b(x) { ({ T } = x) }":           false,
		"const T = load();\nfunction a() { db.query('SELECT ' + T) }":                                     false,
		"import { T } from './t';\nfunction a() { db.query('SELECT ' + T) }":                              false,
		"const T = 'a';\nfunction a(b) { const { [T]: c } = b; db.query('SELECT ' + T) }":                 true,
		"const T = 'a';\nfunction a(T) { db.query('SELECT ' + T) }":                                       false,
		"const T = 'a';\nfunction a() { const { T } = load(); db.query('SELECT ' + T) }":                  false,
		"const T = ['a'];\nfunction a() { db.query('SELECT ' + T.join()) }\nfill(T);":                     false,
		"const T = ['a'];\nfunction a() { db.query('SELECT ' + T.join()) }\nfor (const b of T) c(b);":     true,
		"const T = Object.freeze({ a: 'a' });\nfunction a() { db.query('SELECT ' + T.a) }\nfill(T);":      true,
		"const T = { a: 'a' };\nfunction a() { db.query('SELECT ' + T.a) }\nconst b = T\nb.a = c":         false,
		"const T = 'a';\nfunction a() { db.query('SELECT ' + T) }\nfill(T);":                              true,
		"const f = <A,>(a: A) => a;\nfunction a(b) { db.query('SELECT ' + b.map(Number).join()) }":        true,
	} {
		r, ok := JavaScript([]byte(code), sql)
		if line := 2; !ok || r.Safe[line] != want {
			t.Errorf("safe is %v (%v), want %v:\n%s", r.Safe[line], ok, want, code)
		}
	}
}

// All of these can put something else than the fixed text into the query. So the line isn't safe.
func TestNotSafe(t *testing.T) {
	const query = `db.query("SELECT " + t)`
	for _, code := range []string{
		// Another function changes the variable.
		"let t = 'a'; set(b); QUERY; function set(v) { t = v }",
		"function a(req) { let t = 'a'; set(); QUERY; function set() { t = req.query.t } }",
		"function a(req) { let t = 'a', u = 'a', v = 'a', w = 'a'; QUERY; function b() { t = u } function c() { u = v } function d() { v = w } function e() { w = req.query.t } }",
		"function a() { const l = []; fill(); const t = l.join(); QUERY; function fill() { l.push(b) } }",
		"function a() { const o = { t: 'a' }; set(); const t = o.t; QUERY; function set() { o.t = b } }",
		// Another way to give it a value.
		"let t = 'a'; [t] = b; QUERY", "let t = 'a'; ({ t } = b); QUERY", "let t = 'a'; ({ x: t = 'b' } = b); QUERY",
		"let t = 'a'\n;[t] = b\nQUERY", "let t = 'a'; for ([t] of b) QUERY", "let t = 'a'; for ({ t } of b) {} QUERY",
		"const l = []; l['push'](b); const t = l.join(); QUERY", "const o = { l: [] }; o.l.push(b); const t = o.l.join(); QUERY",
		"const l = [{ t: 'a' }]; for (const x of l) x.t = b; const t = l[0].t; QUERY", "const o = { a: { t: 'a' } }; fill(o.a); const t = o.a.t; QUERY",
		"const o = { get t() { return b } }; const t = o.t; QUERY", "function* a() { const t = yield 'a'; QUERY }",
		// var belongs to the whole function.
		"var t = 'a'; if (a) { var t = b } QUERY", "const t = 'a'; function c() { for (var t of b) {} QUERY }",
		"const t = 'a'; function c() { try { var { t } = b } catch {} QUERY }",
		// It perhaps keeps the old value.
		"let t = b; c && (t = 'a'); QUERY", "let t = b; c ? (t = 'a') : d; QUERY", "let t = b; c?.(t = 'a'); QUERY",
		// An argument with the same name.
		"const t = 'a'; class A { b(@Query('t') t: string) { QUERY } }", "const t = 'a'; class A { b(@Body() { t }: C, @User d: string) { QUERY } }",
		"const t = 'a'; const c = (t: string): A & B => { QUERY }", "const t = 'a'; const c = (t: string): 'a' | 'b' => { QUERY }",
		"const t = 'a'; const c = async (t: string): Promise<Array<{ a: string }>> => { QUERY }",
		// A field with this name can be a text.
		// A new variable with the same name, from a field with a name that isn't a word.
		"const t = 'a'; function a(b) { const { 'x-t': t } = b; QUERY }", "const t = 'a'; function a({ 'x-t': t }) { QUERY }",
		"const t = 'a'; function a(b) { const { [c]: t } = b; QUERY }", "const t = 'a'; function a(b) { const { 0: t } = b; QUERY }",
		"const t = 'a'; function a(b) { const { 'x-t': { t } } = b; QUERY }", "const t = 'a'; function a(b) { const { [c]: [t] } = b; QUERY }",
		"function a(b) { const { 'length': t } = b; QUERY }",
		"function a(b) { const { length: t } = b; QUERY }", "function a(b) { const t = b.size; QUERY }",
		"function a(req) { const b = req.body.b; const t = b.length; QUERY }",
	} {
		r, ok := JavaScript([]byte(strings.Replace(code, "QUERY", "\n"+query+"\n", 1)), sql)
		line := 2 + strings.Count(code[:strings.Index(code, "QUERY")], "\n")
		if !ok || r.Safe[line] {
			t.Errorf("safe is %v (%v), want false:\n%s", r.Safe[line], ok, code)
		}
	}
}

// A text can go over several lines, and then one bad value counts for all of them. The patterns
// mostly see only its first line.
func TestSafeOverSeveralLines(t *testing.T) {
	// "=" marks the lines that are safe.
	for name, code := range map[string]string{
		"with +": `const T = "a"; function a(id) {
			db.query("SELECT * FROM " + T +
				" WHERE id = " + id) }`,
		"a template": "const T = 'a'; function a(id) {\n db.query(`SELECT * FROM ${T}\n WHERE id = ${id}\n LIMIT ${T}`) }",
		"the bad one is first": `const T = "a"; function a(id) {
			db.query("SELECT " + id +
				" FROM " + T) }`,
		"a template in a sum": "const T = 'a'; function a(id) {\n db.query(`SELECT * FROM ${T}\n` +\n ' WHERE id = ' + id) }",
		"a sum in a template": "const T = 'a'; function a(id) {\n db.query(`SELECT * FROM ${'b' + T}\n WHERE id = ${id}`) }",
		"join": `const T = "a"; function a(id) {
			db.query(["SELECT * FROM " + T,
				"WHERE id = " + id].join(" ")) }`,
		"concat": `const T = "a"; function a(id) {
			db.query(("SELECT * FROM " + T).concat(
				" WHERE id = " + id)) }`,
		"replace": `const T = "a"; function a(id) {
			db.query(("SELECT * FROM " + T + " WHERE id = ?")
				.replace("?", id)) }`,
		"in one of two ways": `const T = "a"; function a(id) {
			db.query((id ? "SELECT * FROM " + T : "SELECT b FROM " + T) +
				" WHERE id = " + id) }`,

		"all are safe": `const T = "a"; function a(id) {
			db.query("SELECT * FROM " + T + // =
				" WHERE id = " + Number(id)) } // =`,
		"a template with safe values": "const T = 'a'; function a(id) {\n db.query(`SELECT * FROM ${T // =\n}\n WHERE id = ${Number(id) // =\n}`) }",
		"the value isn't in the text": `const T = "a"; function a(id) {
			db.query("SELECT * FROM " + T + " WHERE id = ?", // =
				[id, "b" + id]) }`,
		"two texts": `const T = "a"; function a(id) {
			const b = "SELECT * FROM " + T; // =
			const c = "SELECT * FROM " + id;
			db.query(b); db.query(c) }`,
		"a text for each way": `const T = "a"; function a(id) {
			db.query(id
				? "SELECT * FROM " + T // =
				: "SELECT * FROM a WHERE id = " + id) }`,
		"a list of two texts": `const T = "a"; function a(id) {
			for (const b of ["SELECT * FROM " + T, // =
				"SELECT * FROM a WHERE id = " + id]) db.query(b) }`,
	} {
		r, ok := JavaScript([]byte(code), sql)
		if !ok {
			t.Errorf("%s: it can't read this", name)
			continue
		}
		for i, line := range strings.Split(code, "\n") {
			if want := strings.HasSuffix(line, "// ="); r.Safe[i+1] != want {
				t.Errorf("%s: line %d: safe is %v, want %v:\n%s", name, i+1, r.Safe[i+1], want, code)
			}
		}
	}
}

// It must never say something about a file that it can't read.
func TestCantRead(t *testing.T) {
	for _, code := range []string{
		"const a = <p>{b}</p>;", "function a( {", "a = 'b", "a = `b", "a = `${b`", "/* a", "(]", "a = /b", strings.Repeat("[", 1000) + strings.Repeat("]", 1000),
		strings.Repeat("(", 1000) + strings.Repeat(")", 1000), strings.Repeat("{", 1000) + strings.Repeat("}", 1000), strings.Repeat("if (a) ", 1000) + "b",
	} {
		if _, ok := JavaScript([]byte(code), sql); ok {
			t.Errorf("it says it can read %.40q", code)
		}
	}
}

func TestTokens(t *testing.T) {
	for code, want := range map[string]string{
		"a = b / c / d":               "a = b / c / d",
		"a = /b\\/[/]c/gi.test(d)":    "a = / . test ( d )",
		"return /a/":                  "return /",
		"`a${b}c${`d${e}`}f` + g":     "` ${ b } ${ ` ${ e } `end } `end + g",
		"a?.b ?? c ? .5 : 1":          "a ?. b ?? c ? 0 : 0",
		"a // b\n/* c\n */ d <!-- e":  "a d < ! -- e",
		"x => ({ 'a': \"b\\\"c\" })":  "x => ( { ' : \" } )",
		"#!/usr/bin/env node\na.#b++": "a . #b ++",
	} {
		tokens, ok := tokenize([]byte(code))
		var got []string
		for _, token := range tokens {
			got = append(got, token.text)
		}
		if !ok || strings.Join(got, " ") != want {
			t.Errorf("%q: got %q, want %q", code, strings.Join(got, " "), want)
		}
	}
}

func FuzzJavaScript(f *testing.F) {
	f.Add("function a(req) { const { id } = req.query; for (const x of id) db.query(`SELECT ${x}`) }")
	f.Add("class A { @B() c<T>(d: string): void { return d as unknown as T } }")
	f.Add("if (a) b; else { do { c?.[d]!(e) } while (f) } type G = 'h' | { i: j }")
	f.Fuzz(func(t *testing.T, code string) {
		start := time.Now()
		r, _ := JavaScript([]byte(code), sql)
		JavaScript([]byte(code), file)
		JavaScript([]byte(code), address)
		if took := time.Since(start); took > time.Second {
			t.Errorf("it took %v", took)
		}
		lines := strings.Count(code, "\n") + 1
		for _, f := range r.Found {
			if f.Line < 1 || f.Line > lines {
				t.Errorf("line %d of %d", f.Line, lines)
			}
		}
	})
}

// TestFolder reads all code in a folder, to see how much it can read and how long it takes:
// OOPSDEX_JS=~/projects go test ./internal/follow -run TestFolder -v
func TestFolder(t *testing.T) {
	folder := os.Getenv("OOPSDEX_JS")
	if folder == "" {
		t.Skip("OOPSDEX_JS isn't set")
	}
	files, read, size := 0, 0, 0
	var took time.Duration
	filepath.WalkDir(folder, func(file string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !slices.Contains([]string{".js", ".ts", ".mjs", ".cjs"}, filepath.Ext(file)) || strings.HasSuffix(file, ".min.js") {
			return nil
		}
		code, err := os.ReadFile(file)
		if err != nil || len(code) > 1<<20 {
			return nil
		}
		start := time.Now()
		r, ok := JavaScript(code, sql)
		took += time.Since(start)
		files++
		size += len(code)
		if ok {
			read++
		} else {
			t.Logf("can't read %s", file)
		}
		for _, f := range r.Found {
			t.Logf("%s:%d from line %d", file, f.Line, f.From)
		}
		return nil
	})
	t.Logf("%d of %d files, %d KB in %v", read, files, size>>10, took)
}

// Nobody writes such code, but it must not stop the check of a project.
func TestFast(t *testing.T) {
	const size = 1 << 19
	for _, tt := range []struct{ start, again, end string }{
		{"const {", "'a': b, [c]: d, ", "} = e"},
		{"a", ".b", ""}, {"a", ".b()", ""}, {"a", ".push()", ""}, {"a", "[0]", " = 1"}, {"", "a?b:", "c"}, {"a", " + b", ""}, {"a = ", "'b' + ", "c"},
		{"", "interface a ", ""}, {"", "class a ", ""}, {"", "type a = b\n", ""}, {"", "a = b;", ""}, {"", "for (a of b) ", "c"}, {"", "function a(): b ", ""},
		{"let a = `", "${a}", "`"}, {"", "a<b, ", "c"}, {"[", "a,", "]"}, {"({", "a: b,", "})"}, {"", "a.includes(a) || ", "a"}, {"", "a => ", "a"},
		{"", "while (a) { a += b; }", ""}, {"", "const a = [b, a]; ", ""}, {"", "x.query(a, () => {", ""}, {"let a: ", "b | ", "c"}, {"", "a as b, ", "c"},
		{"function a(", "{b, c: [d]}, ", ") {}"}, {"", "if (a === 'b') ", "c"}, {"", "/", ""}, {"", "'", ""}, {"", "/*", ""}, {"", "a!", ""},
		{"", "if (a !== 'b') return; a = c; ", ""}, {"", "a === 'b' ? c : ", "d"}, {"", "a === 'b' && ", "c"}, {"", "a === 'b' ? ", strings.Repeat(": a", size/12)},
		{"if (", "a === 'b' || !(b === 'c' && d) && ", "c) { a }"}, {"const a = [", "'b', ", "]; if (a.includes(b)) b"}, {"", "if (a === 'b') { a } else ", "b"},
		{"if (", "a.b !== 'c' || ", "d) return; a.b"}, {"", "function a(b) { if (!['c'].includes(b)) return; b } ", ""},
		{"let a = `", "${a}\n", "`"}, {"a = ''", " + b\n", ""}, {"a = ''", ".concat(\n'b' + 1 + a)", ""}, {"a = [", "'b' + 1,\n", "a].join()"},
	} {
		code := tt.start + strings.Repeat(tt.again, size/len(tt.again)) + tt.end
		fast(t, tt.start+tt.again+tt.again, code, sql)
	}
}

func fast(t *testing.T, name, code string, rules Rules) {
	t.Helper()
	start := time.Now()
	JavaScript([]byte(code), rules)
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("%s… took %v", name, took)
	}
}
