package follow

import (
	"strings"
	"testing"
)

// guarded reads a function in which QUERY puts the value sort of a visitor into a query, and reports
// whether every QUERY is safe.
func guarded(t *testing.T, code string) (safe, found bool) {
	t.Helper()
	const head = "const ALLOWED = ['name', 'age'];\nfunction a(req, res) { let sort = req.query.sort;\n"
	code = head + strings.ReplaceAll(code, "QUERY", "\ndb.query('SELECT a ORDER BY ' + sort);\n") + "\n}"
	r, ok := JavaScript([]byte(code), sql)
	if !ok {
		t.Errorf("it can't read this:\n%s", code)
	}
	safe = true
	for i, line := range strings.Split(code, "\n") {
		if strings.Contains(line, "db.query(") && !r.Safe[i+1] {
			safe = false
		}
	}
	return safe, len(r.Found) > 0
}

func TestGuards(t *testing.T) {
	for _, code := range []string{
		"if (!ALLOWED.includes(sort)) return res.sendStatus(400); QUERY",
		"if (!ALLOWED.includes(sort)) throw new Error('no'); QUERY",
		"if (!ALLOWED.includes(sort)) { log(sort); return } QUERY",
		"if (!ALLOWED.includes(sort)) { if (b) { return 1 } else { throw 2 } } QUERY",
		"if (ALLOWED.includes(sort)) { QUERY }",
		"if (ALLOWED.includes(sort)) QUERY else return",
		"if (!ALLOWED.includes(sort)) log(); else { QUERY }",
		"if (ALLOWED.includes(sort)) log(); else return; QUERY",
		"if (!['name', 'age', 'a' ].includes(sort)) return; QUERY",
		"const NAME = 'name'; const all = [NAME, 1, ...ALLOWED]; if (!all.includes(sort)) return; QUERY",
		"if (!(ALLOWED as string[]).includes(sort as Column)) return; QUERY",
		"const all: readonly string[] = ['name', 'age'] as const; if (!all.includes(sort)) return; QUERY",
		"const all = Object.freeze(['name']); use(all); if (!all.includes(sort)) return; QUERY",
		"const all = new Set(['name', 'age']); if (!all.has(sort)) return; QUERY",
		"const all = new Set(ALLOWED); if (!all.has(sort)) return; QUERY",
		"const all = new Set<string>(['name']); if (!all.has(sort)) return; QUERY",
		"if (!new Set(['name', 'age']).has(sort)) return; QUERY",
		"if (ALLOWED.indexOf(sort) === -1) return; QUERY", "if (ALLOWED.indexOf(sort) < 0) return; QUERY", "if (ALLOWED.indexOf(sort) !== -1) { QUERY }",
		"if (sort && ['name', 'age'].indexOf(sort) > -1) { QUERY }", "if (!(ALLOWED.indexOf(sort) >= 0)) return; QUERY",
		// Compared with a text or a number.
		"if (sort === 'name' || sort === 'age') { QUERY }",
		"if (sort !== 'name' && 'age' !== sort) return; QUERY",
		"if (!(sort == 'name' || sort == 1)) return; QUERY",
		"if (sort !== 'name') { if (sort !== 'age') return; QUERY }",
		// Numbers.
		"if (typeof sort !== 'number') return; QUERY", "if (typeof sort === 'number') { QUERY }",
		"if (!Number.isInteger(sort)) return; QUERY", "if (Number.isSafeInteger(sort) && sort > 0) { QUERY }",
		"if (isNaN(sort)) return; QUERY", "if (!isFinite(sort) || sort < 1) return; QUERY",
		// Together with other checks.
		"if (!sort || !ALLOWED.includes(sort)) return; QUERY",
		"if (b && ALLOWED.includes(sort)) { QUERY }",
		"if (ALLOWED.includes(sort) || typeof sort === 'number') { QUERY }",
		// In one expression.
		"sort = ALLOWED.includes(sort) ? sort : 'name'; QUERY",
		"sort = !ALLOWED.includes(sort) ? 'name' : sort; QUERY",
		"sort = sort === 'a' ? 'b' : ALLOWED.includes(sort) ? sort : 'name'; QUERY",
		"let by = 'name'; ALLOWED.includes(sort) && (by = sort); sort = by; QUERY",
		"let by = 'name'; if (ALLOWED.includes(sort)) by = sort; sort = by; QUERY",
		// Or it gets a fixed value.
		"if (!ALLOWED.includes(sort)) sort = 'name'; QUERY", "if (!ALLOWED.includes(sort)) { sort = 'name'; log() } QUERY",
		"if (sort !== 'name' && sort !== 'age') sort = 'name'; QUERY", "if (ALLOWED.includes(sort)) log(); else sort = 'name'; QUERY",
		// An object with fixed values.
		"sort = { name: 'users.name', age: 'users.age' }[sort]; QUERY",
		"const by = { name: 'users.name' }; sort = by[sort] ?? 'name'; QUERY",
		// It still holds later.
		"if (!ALLOWED.includes(sort)) return; if (b) { QUERY } for (const c of d) { QUERY }",
		"if (!ALLOWED.includes(sort)) return; sort += ' DESC'; QUERY", "if (!ALLOWED.includes(sort)) return; if (b) sort = 'name'; QUERY",
		"for (const s of req.body.list) { sort = s; if (!ALLOWED.includes(sort)) continue; QUERY }",
		"const by = req.query.sort; if (!ALLOWED.includes(by)) return; use(() => { db.query('SELECT a ORDER BY ' + by) })",
		"switch (b) { case 1: if (!ALLOWED.includes(sort)) break; QUERY }",
		"try { if (!ALLOWED.includes(sort)) throw 1; QUERY } catch {}",
		// Without a name.
		"if (!ALLOWED.includes(req.query.sort)) return; db.query('SELECT a ORDER BY ' + req.query.sort)",
		"if (!ALLOWED.includes(req.query?.sort)) return; const { sort: by } = req.query; db.query('SELECT a ORDER BY ' + by)",
	} {
		if safe, found := guarded(t, code); !safe || found {
			t.Errorf("safe is %v, found is %v:\n%s", safe, found, code)
		}
	}
}

// All of these only look like a check. So the patterns still have to report the line.
func TestNotGuarded(t *testing.T) {
	for _, code := range []string{
		"QUERY",
		// It goes on.
		"if (!ALLOWED.includes(sort)) console.log('bad'); QUERY",
		"if (!ALLOWED.includes(sort)) { res.sendStatus(400) } QUERY",
		"if (!ALLOWED.includes(sort)) { if (b) return; } QUERY",
		"if (!ALLOWED.includes(sort)) { use(() => { return }) } QUERY",
		"if (!ALLOWED.includes(sort)) { try { return f() } catch {} } QUERY",
		"if (!ALLOWED.includes(sort)) { try { f() } catch { return } } QUERY",
		"if (!ALLOWED.includes(sort)) { for (const b of c) { return } } QUERY",
		"if (!ALLOWED.includes(sort)) { switch (b) { case 1: return } } QUERY",
		"if (!ALLOWED.includes(sort)) { d: { if (b) break d; return } } QUERY",
		"d: { if (!ALLOWED.includes(sort)) break d; } QUERY", "d: if (!ALLOWED.includes(sort)) break d; QUERY",
		"try { if (!ALLOWED.includes(sort)) throw 1 } catch {} QUERY",
		"for (const b of c) { if (!ALLOWED.includes(sort)) break } QUERY",
		// The wrong way around, or not in this block.
		"if (ALLOWED.includes(sort)) return; QUERY", "if (!ALLOWED.includes(sort)) { QUERY }", "if (ALLOWED.includes(sort)) log(); else { QUERY }",
		"if (ALLOWED.includes(sort)) { log() } QUERY", "if (b) { if (!ALLOWED.includes(sort)) return } QUERY",
		"sort = ALLOWED.includes(sort) ? 'name' : sort; QUERY", "sort = ALLOWED.includes(sort) || sort; QUERY",
		"let by = 'name'; ALLOWED.includes(sort) || (by = sort); sort = by; QUERY",
		"sort = (ALLOWED.includes(sort) ? 'name' : 'age') + sort; QUERY",
		"switch (b) { case 1: if (!ALLOWED.includes(sort)) return; break; case 2: QUERY }",
		"switch (b) { case 1: if (!ALLOWED.includes(sort)) return; break; default: QUERY }",
		// Only one part of the condition says it.
		"if (b || ALLOWED.includes(sort)) { QUERY }", "if (b && !ALLOWED.includes(sort)) return; QUERY", "if (!(b || ALLOWED.includes(sort))) return; QUERY",
		"if (ALLOWED.includes(sort) || typeof b === 'number') { QUERY }", "if (sort === 'a' || b) { QUERY }",
		"if (b ? ALLOWED.includes(sort) : c) { QUERY }", "if (b ? c : d && ALLOWED.includes(sort)) { QUERY }", "if (ALLOWED.includes(sort) ?? b) { QUERY }",
		// Another value is checked.
		"if (!ALLOWED.includes(sort.trim())) return; QUERY", "if (!ALLOWED.includes(sort + '')) return; QUERY", "if (!ALLOWED.includes(req.body.sort)) return; QUERY",
		"if (!ALLOWED.includes(sort.name)) return; QUERY", "if (!ALLOWED.includes(sort[0])) return; QUERY", "if (sort.length !== 4) return; QUERY",
		"if (sort.toLowerCase() !== 'name') return; QUERY", "if (isNaN(parseInt(sort))) return; QUERY", "if (!sort === 'name') { QUERY }",
		"if (sort + b === 'name') { QUERY }", "if (typeof sort + b === 'number') { QUERY }",
		// A part of it is enough, or another type of value.
		"if (!'name,age'.includes(sort)) return; QUERY", "const all = 'name,age'; if (!all.includes(sort)) return; QUERY",
		"if (!sort.includes('name')) return; QUERY", "if (!sort.startsWith('name')) return; QUERY", "for (const b of ALLOWED) if (b.includes(sort)) { QUERY }",
		"if (!ALLOWED[0].includes(sort)) return; QUERY", "const [all] = ALLOWED; if (!all.includes(sort)) return; QUERY",
		"if (typeof sort !== 'string') return; QUERY", "if (typeof sort === 'undefined') return; QUERY", "if (Number.isNaN(sort)) return; QUERY",
		"if (!/^[a-z]/.test(sort)) return; QUERY", "if (!isAllowed(sort)) return; QUERY", "if (sort !== b) return; QUERY", "if (sort < 'name') return; QUERY",
		"const isNaN = b; if (isNaN(sort)) return; QUERY",
		"if (!ALLOWED.has(sort)) return; QUERY", "const all = new Set(['name']); if (!all.includes(sort)) return; QUERY",
		"if (ALLOWED.indexOf(sort) === 0) return; QUERY", "if (ALLOWED.indexOf(sort) > 0) return; QUERY", "if (ALLOWED.indexOf(sort) !== -1) return; QUERY",
		"if (ALLOWED.indexOf(sort) >= -1) { QUERY }", "if (ALLOWED.indexOf(sort) !== -2) { QUERY }", "if (ALLOWED.indexOf(sort)) { QUERY }", "if ('name,age'.indexOf(sort) < 0) return; QUERY",
		"if (sort.indexOf('name') < 0) return; QUERY", "if (b + ALLOWED.indexOf(sort) < 0) return; QUERY", "if (ALLOWED.indexOf(sort.trim()) < 0) return; QUERY",
		"if (find(sort) < 0) return; QUERY", "if (ALLOWED.indexOf(sort, 9) - 1 === -1) { QUERY }",
		// A visitor or somebody unknown can change the list.
		"const all = ['name', req.query.b]; if (!all.includes(sort)) return; QUERY", "const all = ['name']; all.push(req.query.b); if (!all.includes(sort)) return; QUERY",
		"const all = new Set(['name']); all.add(req.query.b); if (!all.has(sort)) return; QUERY", "const all = ['name']; all[1] = req.query.b; if (!all.includes(sort)) return; QUERY",
		"let all = ['name']; all = req.query.b; if (!all.includes(sort)) return; QUERY", "const all = ['name']; fill(all); if (!all.includes(sort)) return; QUERY",
		"const all = Object.freeze(new Set(['name'])); fill(all); if (!all.has(sort)) return; QUERY", "const all = ['name', ...b]; if (!all.includes(sort)) return; QUERY",
		"const c = req.query.b; const all = ['name', c]; if (!all.includes(sort)) return; QUERY", "const all = ['name', b]; if (!all.includes(sort)) return; QUERY",
		"const all = ['name', b.c]; if (!all.includes(sort)) return; QUERY", "const all = ['name', b + 'c']; if (!all.includes(sort)) return; QUERY",
		"const all = load(); if (!all.includes(sort)) return; QUERY", "if (!OTHER.includes(sort)) return; QUERY", "{ const ALLOWED = req.query.b; if (!ALLOWED.includes(sort)) return; QUERY }",
		"const Set = b; if (!new Set(['name']).has(sort)) return; QUERY",
		// The value changes after the check.
		"if (!ALLOWED.includes(sort)) return; sort = req.query.b; QUERY", "if (!ALLOWED.includes(sort)) return; if (b) sort = req.query.b; QUERY",
		"if (!ALLOWED.includes(sort)) return; sort += req.query.b; QUERY", "if (!ALLOWED.includes(sort)) return; [sort] = b; QUERY",
		"if (!ALLOWED.includes(sort)) return; for (const b of c) { QUERY sort = b }", "if (!ALLOWED.includes(sort)) return; while (b) { QUERY sort = req.query.b }",
		"if (!ALLOWED.includes(sort)) return; set(); QUERY function set() { sort = req.query.b }", "if (!ALLOWED.includes(sort)) return; use(() => { QUERY }); sort = req.query.b",
		"if (ALLOWED.includes(sort) && (sort = req.query.b)) { QUERY }", "if (!ALLOWED.includes(sort)) return; else sort = req.query.b; QUERY",
		"if (!ALLOWED.includes(sort)) sort = req.query.b; QUERY", "if (!ALLOWED.includes(sort)) { sort = 'name'; sort = req.query.b } QUERY",
		"if (!ALLOWED.includes(sort)) { log(); if (b) sort = 'name' } QUERY", "if (!ALLOWED.includes(sort)) by = 'name'; QUERY",
		"if (!ALLOWED.includes(req.query.sort)) return; req.query = b; db.query('SELECT a ORDER BY ' + req.query.sort)",
		"if (!ALLOWED.includes(req.query.sort)) return; req.query.sort = b; db.query('SELECT a ORDER BY ' + req.query.sort)",
		"if (!ALLOWED.includes(req.query.sort)) return; Object.assign(req.query, b); db.query('SELECT a ORDER BY ' + req.query.sort)",
		// Another variable with the same name, and a function that runs before the check.
		"if (!ALLOWED.includes(sort)) return; use((sort) => { QUERY })", "if (!ALLOWED.includes(sort)) return; { const sort = req.query.b; QUERY }",
		"run(); if (!ALLOWED.includes(sort)) return; function run() { QUERY }", "const run = () => { QUERY }; run(); if (!ALLOWED.includes(sort)) return;",
	} {
		if safe, _ := guarded(t, code); safe {
			t.Errorf("it isn't safe:\n%s", code)
		}
	}
}

// A command and a redirect have no text like SELECT, and a redirect gets the value directly.
func TestGuardsWithoutText(t *testing.T) {
	const check = "if (!ALLOWED.includes(a)) return; "
	for _, tt := range []struct {
		rules *Rules
		code  string
		safe  bool
	}{
		{&command, check + "exec('ls ' + a)", true}, {&command, check + "exec(`ls ${a}`)", true}, {&command, check + "exec(a)", true},
		{&command, "if (!ALLOWED.includes(a)) log(); exec('ls ' + a)", false}, {&command, check + "exec('ls ' + a + req.query.b)", false},
		{&command, check + "exec('ls ' + a); exec(req.query.b)", false}, {&command, check + "exec(b ? a : req.query.b)", false},
		{&address, check + "res.redirect(a)", true}, {&address, check + "res.redirect(302, a)", true}, {&address, check + "res.redirect(a || '/')", true},
		{&address, "if (!ALLOWED.includes(req.query.a)) return; res.redirect(req.query.a)", true}, {&address, "if (ALLOWED.includes(a)) res.redirect(a)", true},
		{&address, "res.redirect(ALLOWED.includes(req.query.a) ? req.query.a : '/')", true}, {&address, check + "fetch('https://' + a)", true},
		{&address, "if (!ALLOWED.includes(a)) log(); res.redirect(a)", false}, {&address, check + "a = req.query.b; res.redirect(a)", false},
		{&address, check + "res.redirect(302, req.query.b)", false}, {&address, check + "res.redirect(a); res.redirect(req.query.b)", false},
		{&address, check + "res.redirect(a); res.redirect(b)", false}, {&address, "if (!a.startsWith('/')) return; res.redirect(a)", false},
	} {
		code := "const ALLOWED = ['/home', '/shop'];\nfunction c(req, res, b) { let a = req.query.a;\n" + tt.code + "\n}"
		r, ok := JavaScript([]byte(code), *tt.rules)
		if !ok || r.Safe[3] != tt.safe || tt.safe && len(r.Found) > 0 {
			t.Errorf("safe is %v, found %v, want %v:\n%s", r.Safe[3], r.Found, tt.safe, tt.code)
		}
	}
}
