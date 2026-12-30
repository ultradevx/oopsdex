package follow

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

var pythonSQL = Rules{
	From: regexp.MustCompile(`(?:^|\.)request\.(?:args|form|values|cookies|headers|GET|POST|body|data|query_params|path_params)$|` +
		`(?:^|\.)request\.(?:get_json|json|form|body)\(\)$|^@(?:\w+\.)*(?:route|get|post|put|patch|delete)\(\)$`),
	Safe: regexp.MustCompile(`^(?:int|float|bool)$|(?:^|\.)(?:UUID|date|datetime)$|(?:^|\.)quote_name$`),
	Into: regexp.MustCompile(`(?:^|\.)(?:execute|executemany|raw|text)$`),
	Text: regexp.MustCompile(`(?i)\b(?:select|insert into|update|delete from|where|order by|and|limit)\b`),
}

func TestPythonFound(t *testing.T) {
	// "# <" and the number of a line mark the lines that must be found, and where the value comes from.
	for name, code := range map[string]string{
		"Flask": `
def user():
    id = request.args.get("id")
    parts = ["SELECT * FROM users"]
    parts.append("WHERE id = " + id)
    return db.execute(" ".join(parts))  # < 3
`,
		"Flask, in the address": `
@app.route("/users/<id>/<int:page>")
def user(id, page):
    where = "WHERE id = " + id
    return db.execute("SELECT * FROM users " + where + f" LIMIT {page}")  # < 3
`,
		"Flask, where a type does nothing": `
@app.get("/users/<id>")
def user(id: int):
    return db.execute(f"SELECT * FROM users WHERE id = {id}")  # < 3
`,
		"Flask, two addresses": `
@app.route("/users/<id>")
@app.route("/users/number/<int:id>")
def user(id):
    return db.execute(f"SELECT * FROM users WHERE id = {id}")  # < 4
`,
		"Flask, JSON": `
def user():
    data = request.get_json()
    where = "WHERE name = '{}'".format(data["name"].strip())
    return db.session.execute(text("SELECT * FROM users " + where))  # < 3
`,
		"Django": `
def user(request):
    name = request.GET.get("name", "")
    sql = "SELECT * FROM users WHERE name = '%s'" % name
    with connection.cursor() as cursor:
        cursor.execute(sql)  # < 3
        return JsonResponse(cursor.fetchone())
`,
		"Django, a class": `
class Users(View):
    def get(self, request, *args, **kwargs):
        order = self.request.GET["order"]
        query = f"""
            SELECT * FROM users
            ORDER BY {order}
        """
        return User.objects.raw(query)  # < 4
`,
		"FastAPI": `
@app.get("/users/{id}")
async def user(
    id: str,
    page: int = 1,
    order: str | None = None,
    db: Session = Depends(get_db),
):
    sql = "SELECT * FROM users WHERE id = " + id
    rows = await db.execute(sql)  # < 4
    query = "SELECT * FROM users LIMIT " + str(page)
    if order:
        query += " ORDER BY " + order
    return await db.execute(query)  # < 6
`,
		"FastAPI, with more about the type": `
@router.post("/users")
def user(names: Annotated[list[str], Query()], a: Optional[str] = Query(None), b: Union[int, str] = 1):
    sql = "SELECT * FROM users WHERE name IN ('" + "','".join(names) + "')"
    db.execute(sql)  # < 3
    sql = "SELECT * FROM users WHERE a = " + a
    db.execute(sql)  # < 3
    sql = "SELECT * FROM users WHERE b = %s" % b
    db.execute(sql)  # < 3
`,
		"FastAPI, without a type": `
@app.get("/users/{id}")
def user(id, db):
    db.execute("SELECT * FROM users WHERE id = " + id)  # < 3
`,
		"a loop": `
def find():
    sql = "SELECT * FROM users WHERE 1 = 1"
    for key, value in request.args.items():
        sql += f" AND {key} = '{value}'"
    db.execute(sql)  # < 4
`,
		"what a loop does later": `
def find():
    names = ["a"]
    while True:
        sql = "SELECT * FROM users WHERE name = " + names[0]
        db.execute(sql)
        names = request.args.getlist("names")
        db.execute("SELECT * FROM users WHERE name = " + names[0])  # < 7
`,
		"a list in one line": `
def find():
    names = ["'" + name + "'" for name in request.form.getlist("names")]
    db.execute("SELECT * FROM users WHERE name IN (" + ",".join(names) + ")")  # < 3
    ids = request.form.getlist("ids")
    db.execute("SELECT * FROM users WHERE id IN (" + ",".join(f"'{id}'" for id in ids if id) + ")")  # < 5
    db.execute("SELECT * FROM users WHERE id IN (" + ",".join(map(lambda id: "'" + id + "'", ids)) + ")")  # < 5
    db.execute("SELECT * FROM users WHERE id IN (" + ",".join(map(str, ids)) + ")")  # < 5
`,
		"if and else": `
def find():
    if request.args.get("all"):
        where = ""
    elif request.args.get("name"):
        where = " WHERE name = '" + request.args["name"] + "'"
    else:
        where = " WHERE id = 1"
    db.execute("SELECT * FROM users" + where)  # < 6
`,
		"or, and one of two": `
def find():
    order = request.args.get("order") or "id"
    db.execute("SELECT * FROM users ORDER BY " + order)  # < 3
    by = request.args["by"] if "by" in request.args else "id"
    db.execute("SELECT * FROM users ORDER BY " + by)  # < 5
    if (name := request.args.get("name")) is not None:
        db.execute("SELECT * FROM users WHERE name = " + name)  # < 7
`,
		"try without a real answer": `
def find():
    id = request.args["id"]
    try:
        id = int(id)
    except ValueError:
        pass
    sql = f"SELECT * FROM users WHERE id = {id}"
    db.execute(sql)  # < 3
    with suppress(ValueError):
        id = int(id)
    db.execute("SELECT * FROM users WHERE id = %s" % id)  # < 3
`,
		"two at once": `
def find():
    a, (b, *c) = request.args["a"], request.args.getlist("b")
    db.execute("SELECT * FROM users WHERE a = " + a)  # < 3
    db.execute("SELECT * FROM users WHERE a = " + b)  # < 3
    db.execute("SELECT * FROM users WHERE a = " + c[0])  # < 3
`,
		"a function in a function": `
def find():
    id = request.args["id"]
    sql = "SELECT * FROM users WHERE id = " + id
    @retry
    def run():
        return db.execute(sql)  # < 3
    transaction.on_commit(lambda: db.execute(sql))  # < 3
    return run()
`,
		"the query as an argument with a name": `
def find():
    sql = "SELECT * FROM users WHERE id = " + request.args["id"]
    db.execute(statement=sql)  # < 3
    db.execute(params={"id": 1}, statement=sql)  # < 3
`,
		"% with many values": `
def find():
    order = request.args["order"]
    db.execute("SELECT * FROM %s ORDER BY %s LIMIT %d" % ("users", order, request.args["a"]))  # < 3
    db.execute("SELECT * FROM users ORDER BY %(order)s" % {"order": order})  # < 3
    db.execute("SELECT * FROM users ORDER BY {0:>10} LIMIT {1:d}".format(order, request.args["a"]))  # < 3
    db.execute("SELECT * FROM users ORDER BY {order!s}".format(order=order))  # < 3
`,
		"texts next to each other": `
def find():
    name = request.args["name"]
    db.execute(  # < 3
        "SELECT * FROM users "
        f"WHERE name = '{name}' "
        "LIMIT 1"
    )
    sql = "SELECT * FROM users " \
        "WHERE name = '%s'" \
        % name
    db.execute(sql)  # < 3
`,
		"a match": `
def find():
    data = request.args
    match data:
        case {"id": id}:
            sql = "SELECT 1"
        case _:
            sql = "SELECT * FROM users WHERE id = " + request.args["id"]
    db.execute(sql)  # < 8
`,
		"in the class and in the file": `
class A:
    id = request.args["id"]
    db.execute("SELECT * FROM users WHERE id = " + id)  # < 3
name = request.args["name"]
db.execute("SELECT * FROM users WHERE name = " + name)  # < 5
`,
		"f-string in an f-string": `
def find():
    name = request.args["name"]
    db.execute(f"SELECT * FROM users WHERE name = {f'"{name}"'} AND {'a'} = {"b"}")  # < 3
    db.execute(rf'''SELECT * FROM users WHERE name = '{name:{10}}' ''')  # < 3
`,
	} {
		checkPython(t, name, code)
	}
}

// Nothing must be found here.
func TestPythonNotFound(t *testing.T) {
	for name, code := range map[string]string{
		"values":                      `db.execute("SELECT * FROM a WHERE id = %s", [request.args["id"]])`,
		"values with names":           `db.execute("SELECT * FROM a WHERE id = :id", {"id": "a" + request.args["id"]})`,
		"a number":                    "id = int(request.args['id'])\ndb.execute('SELECT ' + str(id))",
		"made safe later":             "id = request.args['id']\nid = int(id)\ndb.execute(f'SELECT {id}')",
		"a number, or another one":    "id = request.args['id']\ntry:\n  id = int(id)\nexcept ValueError:\n  id = '1'\ndb.execute(f'SELECT {id}')",
		"a type of Flask":             "a = request.args.get('a', 1, type=int)\nb = request.args.get('b', 1, int)\ndb.execute(f'SELECT {a} {b}')",
		"a type that nobody knows":    "a = request.args.get('a', type=column)\ndb.execute(f'SELECT {a}')",
		"a number in Flask":           "@app.route('/<int:id>/<uuid:b>/<any(c, d):c>/<own:d>')\ndef a(id, b, c, d):\n  db.execute(f'SELECT {id} {b} {c} {d}')",
		"not in the address of Flask": "@app.route('/a')\n@login\ndef a(user: str):\n  db.execute(f'SELECT {user}')",
		"a number in FastAPI": "@app.get('/{id}')\ndef a(id: int, b: float | None = None, c: Annotated[int, Query()] = 1, d: list[int] = Query(), e: Literal['a', 'b'] = 'a', f: uuid.UUID = None):\n" +
			"  db.execute(f'SELECT {id} {b} {c} {d} {e} {f}')",
		"another value in FastAPI": "@app.get('/')\ndef a(user: User, c: Column, b: str = Depends(user), d: Annotated[str, Depends(user)] = 1, e=1, *f: str):\n" +
			"  db.execute(f'SELECT {user} {b} {c} {d} {e} {f}')",
		"checked by FastAPI":                               "@app.get('/')\ndef a(b: str = Query('a', pattern='^(a|b)$'), c: Annotated[str, Query(regex='^a$')] = 'a'):\n  db.execute(f'SELECT {b} {c}')",
		"a test":                                           "@mock.patch('a.b')\ndef a(b: str):\n  db.execute(f'SELECT {b}')",
		"an address that is a name":                        "@app.get(ADDRESS + '/<int:id>')\ndef a(id):\n  db.execute(f'SELECT {id}')",
		"a calculation":                                    "page = request.args['page']\nfirst = (int(page) - 1) * 20\ndb.execute(f'SELECT a LIMIT {first}')",
		"escaped":                                          "name = connection.ops.quote_name(request.GET['name'])\ndb.execute('SELECT ' + name)",
		"%d":                                               "id = request.args['id']\ndb.execute('SELECT %d' % id)\ndb.execute('SELECT %(a)d %%' % {'a': id})\ndb.execute(f'SELECT {id:d} {id:.2f}')\ndb.execute('SELECT {:d} {a:,d}'.format(id, a=id))",
		"only the known ones":                              "sort = request.args['sort']\nif sort not in COLUMNS:\n  abort(400)\ndb.execute('SELECT a ORDER BY ' + sort)",
		"only the known ones, without a name":              "if request.args['a'].lower() in COLUMNS:\n  db.execute('SELECT ' + request.args['a'])",
		"only the known ones, with if":                     "a = request.args['a']\nb = a if a in ('a', 'b') else 'a'\ndb.execute('SELECT ' + b)",
		"only the known ones of a list":                    "a = request.args.getlist('a')\nif not all(b in COLUMNS for b in a):\n  raise ValueError(a)\ndb.execute('SELECT ' + ','.join(a))",
		"only the known ones in a list":                    "a = [b for b in request.args.getlist('a') if b in COLUMNS]\ndb.execute('SELECT ' + ','.join(a))",
		"only the known ones, with filter":                 "a = filter(lambda b: b in COLUMNS, request.args.getlist('a'))\ndb.execute('SELECT ' + ','.join(a))",
		"only the known ones, in a function in it":         "def a():\n  b = request.args['b']\n  def c():\n    db.execute('SELECT ' + b)\n  if b not in COLUMNS:\n    abort(400)\n  c()",
		"only the known ones, checked in a function in it": "def a():\n  b = request.args['b']\n  def c():\n    if b in COLUMNS:\n      db.execute('SELECT ' + b)",
		"compared":                                         "a = request.args['a']\nif a != 'asc' and a != 'desc':\n  a = 'asc'\ndb.execute('SELECT a ORDER BY b ' + a)",
		"a pattern":                                        "a = request.args['a']\nif not re.fullmatch(r'\\w+', a):\n  abort(400)\ndb.execute('SELECT ' + a)",
		"a function that checks it":                        "a = request.args['a']\nvalidate_name(a)\ndb.execute('SELECT ' + a)",
		"assert":                                           "a = request.args['a']\nassert a.isalnum()\ndb.execute('SELECT ' + a)",
		"int as a check":                                   "a = request.args['a']\ntry:\n  int(a)\nexcept ValueError:\n  abort(400)\ndb.execute('SELECT ' + a)",
		"try":                                              "try:\n  a = int(request.args['a'])\nexcept ValueError:\n  a = 1\ndb.execute(f'SELECT {a}')",
		"try and return":                                   "def a():\n  a = request.args['a']\n  try:\n    a = int(a)\n  except ValueError:\n    return 1\n  db.execute(f'SELECT {a}')",
		"a match":                                          "a = request.args['a']\nmatch a:\n  case 'a' | 'b':\n    db.execute('SELECT ' + a)\n  case b:\n    db.execute('SELECT ' + b)",
		"one of a fixed list":                              "BY = {'name': 'name', 'age': 'age'}\ndef a():\n  db.execute('SELECT a ORDER BY ' + BY[request.args['sort']])\n  db.execute('SELECT a ORDER BY ' + BY.get(request.args['sort'], 'name'))",
		"signs for the values":                             "ids = request.args.getlist('ids')\ndb.execute('SELECT a WHERE id IN (' + ','.join(['?'] * len(ids)) + ')', ids)\ndb.execute('SELECT a WHERE id IN (' + ','.join('%s' for _ in ids) + ')', ids)",
		"numbers":                                          "ids = request.args.getlist('ids')\ndb.execute('SELECT a WHERE id IN (' + ','.join(map(int, ids)) + ')')\ndb.execute('SELECT ' + ','.join(str(int(a)) for a in ids))",
		"the argument of a function":                       "def find(id):\n  db.execute('SELECT ' + id)",
		"another function":                                 "db.execute('SELECT ' + clean(request.args['a']))",
		"another variable with this name":                  "def a():\n  id = request.args['id']\ndef b(id):\n  db.execute('SELECT ' + id)",
		"no SQL":                                           "a = request.args['a']\ncache.execute('users:' + a)\nchannel.text('Hello ' + a)",
		"another key":                                      "a = {'table': 'users', 'id': request.args['id']}\ndb.execute('SELECT * FROM ' + a['table'], a)\na = {}\na['id'] = request.args['id']\na['table'] = 'users'\ndb.execute('SELECT * FROM ' + a['table'])",
		"a template":                                       "db.execute(t'SELECT {request.args['id']}')",
		"many values for the variable":                     "def a():\n  b = request.args['b']\n  b = 'a'\n  def c():\n    db.execute('SELECT ' + b)",
		"fixed keys in a variable":                         "a = {}\nfor b in ('x', 'y'):\n  a[b] = request.args[b]\ndb.execute('SELECT a WHERE ' + ' AND '.join(b + ' = ?' for b in a))",
		"pairs":                                            "a = [('x = ?', request.args['x'])]\ndb.execute('SELECT a WHERE ' + ' AND '.join(b for b, c in a))",
		"the number of enumerate":                          "a = request.args['a'].split()\ndb.execute('SELECT a WHERE ' + ' OR '.join(f'b LIKE :a{i}' for i, b in enumerate(a)))",
		"only the known ones, checked in a loop":           "a = request.args.getlist('a')\nfor b in a:\n  if b not in COLUMNS: abort(400)\ndb.execute('SELECT ' + ','.join(a))",
		"a loop with numbers":                              "for a in request.args.getlist('a'):\n  a = int(a)\n  db.execute(f'SELECT {a}')\nwhile a:\n  db.execute(f'SELECT {a}')\n  a = a - 1",
	} {
		checkPython(t, name, code)
	}
}

func checkPython(t *testing.T, name, code string) {
	t.Helper()
	r, ok := Python([]byte(code), pythonSQL)
	if !ok {
		t.Errorf("%s: it can't read this:\n%s", name, code)
		return
	}
	var want, got []string
	for i, line := range strings.Split(code, "\n") {
		if _, from, ok := strings.Cut(line, "# < "); ok {
			want = append(want, fmt.Sprintf("%d from %s", i+1, from))
		}
	}
	for _, f := range r.Found {
		got = append(got, fmt.Sprintf("%d from %d", f.Line, f.From))
	}
	if !slices.Equal(got, want) {
		t.Errorf("%s: found lines %q, want %q:\n%s", name, got, want, code)
	}
}

func TestPythonSafe(t *testing.T) {
	// "=" marks the lines where only safe values are put into a text.
	const code = `
TABLE = "users"
limit = 10
COLUMNS = ["id", "name"]
def a(id, *more):
    db.execute(f"SELECT * FROM {TABLE}")  # =
    db.execute("SELECT * FROM " + TABLE + " WHERE id = " + id)
    db.execute("SELECT * FROM " + TABLE + " WHERE id = " + str(int(id)))  # =
    db.execute(f"SELECT {', '.join(COLUMNS)} FROM {TABLE}")  # =
    db.execute(f"SELECT a LIMIT {limit}")
    n = int(request.args["n"])
    db.execute(f"SELECT a LIMIT {n}, {(n - 1) * 20}")  # =
    db.execute("SELECT a WHERE b IN (%s)" % ",".join("?" for _ in more))  # =
    db.execute("SELECT a WHERE b IN (" + ",".join(["?"] * id) + ")")  # =
    db.execute("SELECT a WHERE b IN ({})".format(", ".join(["%s"] * len(more))), more)  # =
    order = "DESC" if request.args["dir"] == "desc" else "ASC"
    db.execute("SELECT a ORDER BY b " + order)  # =
    sort = "a"
    if request.args["b"]:
        sort = "b"
    db.execute("SELECT a ORDER BY " + sort)  # =
    if request.args["c"]:
        sort = request.args["c"]
    db.execute("SELECT a ORDER BY " + sort)
    db.execute("SELECT " + TABLE); db.execute("SELECT " + id)
    db.execute("SELECT " + get_name(TABLE))
    id = int(id)
    db.execute("SELECT %s" % id)  # =
    for i, table in enumerate(["a", "b"]):
        db.execute("SELECT * FROM %s LIMIT %s" % (table, i))  # =
        db.execute("SELECT " + sort)
    later = lambda: db.execute("SELECT " + sort)
    db.execute("SELECT a" + " WHERE b")  # =
    db.execute("SELECT a WHERE b")
    db.execute("SELECT * FROM {table} LIMIT {n:d}".format(table=TABLE, n=more[0]))  # =
    return "a" % id
def changes():
    global limit
    limit = load()
`
	r, ok := Python([]byte(code), pythonSQL)
	if !ok {
		t.Fatal("it can't read this")
	}
	for i, line := range strings.Split(code, "\n") {
		if want := strings.HasSuffix(line, "# =") || strings.Contains(line, "return"); r.Safe[i+1] != want {
			t.Errorf("line %d: safe is %v, want %v: %s", i+1, r.Safe[i+1], want, line)
		}
	}
}

// All of these can put something else than the fixed text into the query. So the line isn't safe.
func TestPythonNotSafe(t *testing.T) {
	const query = `db.execute("SELECT " + t)`
	for _, code := range []string{
		// Another function changes the variable.
		"t = 'a'\ndef c():\n  QUERY\ndef set(v):\n  global t\n  t = v",
		"t = 'a'\ndef set(v):\n  global t\n  t = v\nset(b)\nQUERY",
		"def a(b):\n  t = 'a'\n  def set():\n    nonlocal t\n    t = b\n  set()\n  QUERY",
		"def a(b):\n  l = []\n  def fill():\n    l.append(b)\n  fill()\n  t = l[0]\n  QUERY",
		"def a(b):\n  l = {}\n  def fill():\n    l['a'] = b\n  fill()\n  t = l['a']\n  QUERY",
		"t = 'a'\ndef c():\n  QUERY\nt = load()", "t = 'a'\ndef c():\n  QUERY\nfor t in b: pass", "t = 'a'\ndef c():\n  QUERY\nimport t",
		"def a(b):\n  global t\n  t = 'a'\n  QUERY\ndef c(b):\n  global t\n  t = b",
		"a = b = c = d = 'a'\ndef f1():\n  global a\n  a = b\ndef f2():\n  global b\n  b = c\ndef f3():\n  global c\n  c = d\ndef f4(e):\n  global d\n  d = e\ndef f5():\n  t = a\n  QUERY",
		"a1 = a2 = a3 = a4 = a5 = a6 = a7 = a8 = a9 = 'a'\ndef f(e):\n  global a1, a2, a3, a4, a5, a6, a7, a8, a9\n  a1 = a2; a2 = a3; a3 = a4; a4 = a5; a5 = a6; a6 = a7; a7 = a8; a8 = a9; a9 = e\ndef g():\n  t = a1\n  QUERY",
		// A loop changes it after the line.
		"def a(b):\n  l = ['a']\n  for c in b:\n    t = l[0]\n    QUERY\n    l[0] = c",
		"def a(b):\n  l = {'a': 'a'}\n  while b:\n    t = l['a']\n    QUERY\n    l['a'] = b.pop()",
		// Another way to give it a value.
		"t = 'a'\nt, c = b\nQUERY", "t = 'a'\n[c, *t] = b\nQUERY", "t = 'a'\nfor c, t in b:\n  QUERY", "t = 'a'\nwith b as t:\n  QUERY",
		"t = 'a'\nwith (a as c, b as (t, d)):\n  QUERY", "t = 'a'\nif (t := b):\n  QUERY", "t = 'a'\n[(t := c) for c in b]\nQUERY", "t = 'a'\ntry:\n  a()\nexcept A as t:\n  QUERY",
		"t = 'a'\nfrom b import (c, d as t)\nQUERY", "t = 'a'\nimport t.b\nQUERY", "t = 'a'\nfrom b import *\nQUERY", "t = 'a'\nfrom b import *\ndef c():\n  QUERY", "t = 'a'\ndef t(): pass\nQUERY", "t = 'a'\nclass t: pass\nQUERY",
		"t = 'a'\nmatch b:\n  case {'c': [t, *_]}:\n    QUERY", "t = 'a'\nt: str\nQUERY", "t: str = b\nQUERY", "t = 'a'\nt += b\nQUERY", "t = '%s'\nt %= b\nQUERY",
		"t = c = b\nQUERY", "t = (yield)\nQUERY", "t = await b\nQUERY",
		// The list changes.
		"l = ['a']\nl[0] = b\nt = l[0]\nQUERY", "l = ['a']\nl += b\nt = l[0]\nQUERY", "l = ['a']\nl.insert(0, b)\nt = l[0]\nQUERY", "l = ['a']\nl.extend(b)\nt = ','.join(l)\nQUERY",
		"l = {'a': 'a'}\nl.update(b)\nt = l['a']\nQUERY", "l = {'a': 'a'}\nl.update(a=b)\nt = l['a']\nQUERY", "l = {}\nt = l.setdefault('a', b)\nQUERY", "l = ['a']\nfill(l)\nt = l[0]\nQUERY",
		"l = ['a']\nc = l\nc.append(b)\nt = l[1]\nQUERY", "l = c = ['a']\nc.append(b)\nt = l[1]\nQUERY", "l = ['a']\nc = [l]\nc[0].append(b)\nt = l[1]\nQUERY", "l = {'a': ['a']}\nl['a'].append(b)\nt = l['a'][0]\nQUERY",
		"l = [{'t': 'a'}]\nfor c in l:\n  c['t'] = b\nt = l[0]['t']\nQUERY", "l = ['a']\nc = l or d\nc.append(b)\nt = l[0]\nQUERY", "l = ['a'].copy()\nfill(l)\nt = l[0]\nQUERY",
		"class A: l = ['a']\nA.l = b\nt = A.l\nQUERY",
		// A loop does it later.
		"t = 'a'\nfor c in b:\n  QUERY\n  t = c", "l = []\nfor c in b:\n  t = ','.join(l)\n  QUERY\n  l.append(c)", "t = c = d = 'a'\nwhile a:\n  while a:\n    QUERY\n    t = c\n    c = d\n  d = b",
		// The end of the loop doesn't always run.
		"t = 'a'\nfor c in b:\n  t = c\n  if d: break\n  t = 'a'\nQUERY", "t = 'a'\nwhile d:\n  t = b\n  if c: continue\n  t = 'a'\nQUERY",
		// The keys of a dictionary, and a set without some of its values.
		"l = {}\nfor c in b:\n  l[c] = 1\nt = ','.join(l)\nQUERY", "l = {c: 1 for c in b}\nt = ','.join(l)\nQUERY", "l = {b: 1}\nt = ','.join(l)\nQUERY", "l = b - {'a'}\nt = ','.join(l)\nQUERY",
		// It perhaps keeps the old value.
		"t = b\nif c: t = 'a'\nQUERY", "t = b\nfor c in d: t = 'a'\nQUERY", "t = b\ntry:\n  c()\n  t = 'a'\nexcept A: pass\nQUERY", "t = 'a'\ntry:\n  t = b\n  t = int(t)\nexcept A: pass\nQUERY",
		"t = b\nmatch c:\n  case 1: t = 'a'\nQUERY", "t = b\nwith suppress(A):\n  c()\n  t = 'a'\nQUERY", "t = b\nif c: t = 'a'\nelif d: pass\nelse: t = 'a'\nQUERY",
		// An argument, or another variable with the same name.
		"t = 'a'\ndef c(t):\n  QUERY", "t = 'a'\ndef c(*t):\n  QUERY", "t = 'a'\ndef c(d, /, *, t='a'):\n  QUERY", "t = 'a'\nc = lambda t: QUERY", "t = 'a'\ndef c():\n  QUERY\n  t = b",
		"t = 'a'\n[QUERY for t in b]", "t = 'a'\nclass A:\n  t = b\n  QUERY", "class A:\n  t = 'a'\n  def c():\n    QUERY",
		// Not a number, and not a fixed text.
		"t = b * 2\nQUERY", "t = b % 2\nQUERY", "t = b / 2\nQUERY", "t = str(b)\nQUERY", "t = b.find('a')\nQUERY", "t = b[0]\nQUERY", "t = '%s' % b\nQUERY", "t = '%5.2f %s' % (1, b)\nQUERY", "t = '{:d}{}'.format(1, b)\nQUERY",
		"t = f'{b:>10}'\nQUERY", "t = request.args.get('t', b, type=int)\nQUERY", "t = f'{b:%Y-%m-%d}'\nQUERY", "t = f'{b!r}'\nQUERY", "t = max(1, b)\nQUERY", "t = chr(b)\nQUERY", "def str(a): return b\nt = str(1)\nQUERY", "t = b if c else 'a'\nQUERY", "t = b and 'a'\nQUERY",
	} {
		text := strings.Replace(code, "QUERY", query, 1)
		r, ok := Python([]byte(text), pythonSQL)
		line := 1 + strings.Count(code[:strings.Index(code, "QUERY")], "\n")
		if !ok || r.Safe[line] {
			t.Errorf("safe is %v (%v), want false:\n%s", r.Safe[line], ok, text)
		}
	}
}

// A text can go over several lines, and then one bad value counts for all of them. The patterns
// mostly see only its first line.
func TestPythonSafeOverSeveralLines(t *testing.T) {
	// "=" marks the lines that are safe.
	for _, code := range []string{
		"T = 'a'\ndef a(id):\n  db.execute('SELECT * FROM ' + T +\n    ' WHERE id = ' + id)",
		"T = 'a'\ndef a(id):\n  db.execute(f'''SELECT * FROM {T}\n    WHERE id = {id}\n    LIMIT {T}''')",
		"T = 'a'\ndef a(id):\n  db.execute(f'SELECT * FROM {T} '\n    f'WHERE id = {id}')",
		"T = 'a'\ndef a(id):\n  db.execute(('SELECT * FROM ' + T +\n    ' WHERE id = %s') % id)",
		"T = 'a'\ndef a(id):\n  db.execute((f'SELECT * FROM {T}'\n    ' WHERE id = {}').format(id))",
		"T = 'a'\ndef a(id):\n  db.execute(' '.join(['SELECT * FROM ' + T,\n    'WHERE id = ' + id]))",
		"T = 'a'\ndef a(id):\n  db.execute('SELECT * FROM ' + T +  # =\n    ' WHERE id = ' + str(int(id)))  # =",
		"T = 'a'\ndef a(id):\n  db.execute(f'''SELECT * FROM {T  # =\n    } WHERE id = {int(id)  # =\n    }''')",
		"T = 'a'\ndef a(id):\n  db.execute('SELECT * FROM ' + T + ' WHERE id = %s',  # =\n    [id, 'b' + id])",
		"T = 'a'\ndef a(id):\n  b = 'SELECT * FROM ' + T  # =\n  c = 'SELECT * FROM ' + id\n  db.execute(b); db.execute(c)",
	} {
		r, ok := Python([]byte(code), pythonSQL)
		if !ok {
			t.Errorf("it can't read this:\n%s", code)
			continue
		}
		for i, line := range strings.Split(code, "\n") {
			if want := strings.HasSuffix(line, "# ="); r.Safe[i+1] != want {
				t.Errorf("line %d: safe is %v, want %v:\n%s", i+1, r.Safe[i+1], want, code)
			}
		}
	}
}

// It must never say something about a file that it can't read.
func TestPythonCantRead(t *testing.T) {
	for _, code := range []string{
		"a = (", "a = )", "a = (]", "a = 'b", "a = 'b\nc'", "a = '''b", "a = f'{b'", "a = f'{b:'", "a = f'{b!'", "a = f'{b", "a = f'{'", "a = f'{}'", "a = b c", "a = $b", "a = b?", "a = `b`", "a \\ b", "a = \\",
		"  a = b\nc", "if a:\n    b\n  c", "if a\n  b", "def (a): b", "def a(b: c", "def a(b c): d", "class: a", "for a: b", "for a in b c", "a = b if c", "a = lambda", "a() = b", "'a' = b", "1 += a", "with a as b(): c",
		"import", "from a import b c", "a = [b for]", "a = {b: c, d}", "a = {b, c: d}", "@a\nb = c", "async a", "del", "else: a", "a = not", "a = b not c", "a[b c]", "a(b c)", "return = a", "global 1", "a = b.", "a = b.1", "match a:\n  b", "if = a",
		"a = " + strings.Repeat("(", 1000) + strings.Repeat(")", 1000), "a = " + strings.Repeat("[", 1000) + strings.Repeat("]", 1000), "a = " + strings.Repeat("not ", 1000) + "b", "a = " + strings.Repeat("-", 1000) + "b",
		"a = " + strings.Repeat("b if c else ", 1000) + "d", "a = " + strings.Repeat("lambda: ", 1000) + "b", "a = " + strings.Repeat("b ** ", 1000) + "c", "a = " + strings.Repeat("f'{", 1000) + strings.Repeat("}'", 1000), nested("if a:", 1000),
	} {
		if _, ok := Python([]byte(code), pythonSQL); ok {
			t.Errorf("it says it can read %.60q", code)
		}
	}
}

func nested(line string, times int) string {
	var code strings.Builder
	for i := range times {
		code.WriteString(strings.Repeat(" ", i) + line + "\n")
	}
	return code.String() + strings.Repeat(" ", times) + "b"
}

func TestPythonCanRead(t *testing.T) {
	for _, code := range []string{
		"", "\n\n", "# a", "\ufeffa = b", "a = b\r\nif c:\r\n  d\r\n", "a = b; c = d;", "if a: b; c", "if a:\n\tb\n        c", "if a:\n  # b\n c\n", "if a:\n\n  b\n# c\n  d\ne", "a = \\\n  b", "a = (b,\nc\n)", "a = (\n# b\n)", "x = 'a\\\nb'",
		"def a():\n\nb = c", // where a text like """a""" was
		"def a(b, /, c: d = e, *f, g=1, **h) -> i: ...", "def a(*, b): pass", "def a[T: b](c: T): pass", "class A[T](B, c=d): pass", "@a.b(c)\n@d\nasync def e(): await f", "@a\nclass B:\n  c: int = 1\n  d: str",
		"a = 0xFF + 1_000.5e-3 + 1j + .5 + 1. + 0777 + 10L", "a = 1if b else 2", "a = [1for b in c]", "a = b if c else d if e else f", "a = lambda b, *c, d=1, **e: b", "a = lambda: (yield)", "a = b @ c", "a = not b in c is not d not in e",
		"a = {**b, 'c': d}", "a = {*b, c}", "a = {b: c for b, c in d if e if f}", "a = [b async for b in c]", "a = (b for b in c for d in b)", "a(b for b in c)", "a(*b, c=d, **e)", "a[b:c, ::2, ...]", "a[:]", "a[*b]", "a = *b, c", "a: b = c", "a.b[c] = d.e = f",
		"a, = b", "(a, [b, *c]), d.e, f[0] = g", "for a, in b: c", "for a.b, c[0] in d, e: f\nelse: g", "while a: b\nelse: c", "with a, b as c, (d) as e: f", "with (a, b): c", "with (a as b, c): d", "with (a): b", "with (a), b: c", "async with a as b: c",
		"try: a\nexcept: b\nelse: c\nfinally: d", "try: a\nexcept* (B, C) as d: e", "try: a\nexcept B, c: d", "try: a\nexcept B, C, D: e", "raise A from b", "raise", "raise A, 'b'", "return", "assert a, b", "del a, b[0], c.d", "global a, b", "nonlocal a",
		"from . import a", "from .. a import b", "from ...a.b import (c as d, e,)", "from a import *", "import a.b as c, d.e", "print 'a' % b, c", "print >>a, 'b'", "exec 'a'", "exec a in b", "print(a)", "match = 1\nmatch.a\nmatch(b)\nmatch[c]\nmatch", "type = 1\ntype(a)", "type A[B] = c | d",
		"match a, b:\n  case (1, -2.5) | [c, *_] if c: d\n  case {'a': 1, **e}: f\n  case A(b=c, d=E.f) as g: h\n  case 'a' 'b' | None: i\n  case _: j", "if (a := b) and [c := d, e]: f", "a = yield b, c", "a = yield from b", "a += yield",
		"a = 'b' f'{c}' rb'd' \"\"\"e\n\"\"\"", "a = f'{b!r:>{c}.{d}} {{e}} {f=} {g = !s} {h:%H:%M} {i[\"j\"]} {k != l} {(lambda: m)}'", "a = f'{b\n}'", "a = f'''{\nb # }\n}'''", "a = rf'\\{b}\\\\'", "a = f'\\N{DASH}\\{b}'", "a = f'{ {1: 2}[1] }'", "a = f'{b,}'",
		"a = f'{*b, c}'", "a = U'b' BR'c' t'{d}'", "a = r'\\'b'", "ä = 1", "a <> b", "a = b,\nc", "a.match = b", "async = 1" + "\n"[:0],
	} {
		if _, ok := Python([]byte(code), pythonSQL); ok == (code == "async = 1") {
			t.Errorf("it can read this: %v\n%s", ok, code)
		}
	}
}

func FuzzPython(f *testing.F) {
	f.Add("def a(request):\n  for b in request.GET.getlist('c'):\n    db.execute(f'SELECT {b!r:>{c}}')\n")
	f.Add("@app.get('/{a}')\nasync def b(a: Annotated[str, Query()], *c, d=1):\n\tasync with e as f, g: await h(*i, **j)")
	f.Add("class A(B):\n  try:\n    c = [d for d in e if d not in F]; c.append('%s' % g)\n  except H as i: raise\n  finally: del j")
	f.Add("match a:\n  case {'b': [c, *_]} if c: d = lambda e: e if f else (g := h)\n  case _: global i; i += 1")
	f.Fuzz(func(t *testing.T, code string) {
		start := time.Now()
		r, _ := Python([]byte(code), pythonSQL)
		if took := time.Since(start); took > time.Second {
			t.Errorf("it took %v", took)
		}
		lines := strings.Count(code, "\n") + 1
		for _, f := range r.Found {
			if f.Line < 1 || f.Line > lines || f.From < 1 || f.From > lines {
				t.Errorf("line %d and %d of %d", f.Line, f.From, lines)
			}
		}
		for line := range r.Safe {
			if line < 1 || line > lines {
				t.Errorf("line %d of %d is safe", line, lines)
			}
		}
	})
}

// Nobody writes such code, but it must not stop the check of a project.
func TestPythonFast(t *testing.T) {
	const size = 1 << 19
	for _, tt := range []struct{ start, again, end string }{
		{"a", ".b", ""}, {"a", ".b()", ""}, {"a", ".append(b)", ""}, {"a", "[0]", " = 1"}, {"a", " + b", ""}, {"a = ", "'b' + ", "c"}, {"a = ", "'b' ", "'c'"}, {"a = ", "f'{b}' ", "'c'"},
		{"a = '", "b", "'"}, {"a = f'", "{b}", "'"}, {"a = f'''", "{b}\n", "'''"}, {"a = '''", "b\n", "'''"}, {"a = f'", "{b:{c}}", "'"}, {"", "'", ""}, {"", "'''", ""}, {"", "f'{", ""}, {"", "(", ""}, {"", "#", ""}, {"", "\\\n", "a"},
		{"", "a = b;", ""}, {"", "a = b\n", ""}, {"", "a += b\n", ""}, {"", "a = ", "b"}, {"", "a, ", "= b"}, {"a = [", "b, ", "]"}, {"a = {", "b: c, ", "}"}, {"a = ", "b and ", "c"}, {"a = ", "b or c and ", "d"}, {"", "a < ", "b"}, {"a = b", " if c", " else d"},
		{"", "def a(): b\n", ""}, {"", "class a: b\n", ""}, {"def a(", "b, ", "c): d"}, {"def a(", "b: c = d, ", "e): f"}, {"", "@a\n", "def b(): c"}, {"", "@a.get('/{b}')\ndef b(c: str): c\n", ""}, {"@a.get('/", "{b}", "')\ndef b(b: str): c"},
		{"if a: b\n", "elif a: b = c\n", "else: d"}, {"", "for a in b: c = d\n", ""}, {"", "while a: a += b\n", ""}, {"", "try: a = b\nexcept c: d\n", ""}, {"try: a = b\n", "except c: a = d\n", ""}, {"", "with a as b: c\n", ""}, {"with ", "a as b, ", "c: d"},
		{"match a:\n", "  case b: c = d\n", ""}, {"", "import a\n", ""}, {"from a import ", "b, ", "c"}, {"global ", "a, ", "b"}, {"a = [b", " for b in a if b in a", "]"}, {"", "a.append(a);", ""}, {"", "a = [b for b in a]\n", ""}, {"", "lambda: a;", ""}, {"a(", "lambda b: b, ", ")"},
		{"a = ''", " + b\\\n", ""}, {"a = ''\n", "a += 'b' + c\n", ""}, {"a = ''.join([", "'b' + c,\n", "a])"}, {"a = '", "%s", "' % b"}, {"a = '", "{}", "'.format(b)"}, {"a = '%d' % (", "b, ", ")"}, {"a = b", " % c", ""}, {"a = request.args['a']\n", "if a in b: a = request.args['a']\n", ""},
		{"", "a = map(lambda b: b, a)\n", ""}, {"", "if a in b: request.args['a']\n", "db.execute(request.args['a'])"}, {"def f():\n a = b\n", " def g(): a\n", ""}, {"a = b\n", "def f():\n global a\n a = a + 'c'\n", ""},
	} {
		inTime(t, tt.start+tt.again, tt.start+strings.Repeat(tt.again, size/len(tt.again))+tt.end)
	}

	// Many variables, in many blocks.
	var ifs, functions, loops, tries strings.Builder
	for i := range 90 {
		loops.WriteString(strings.Repeat(" ", i) + "while a:\n")
	}
	tries.WriteString("try:\n")
	for i := range 1000 {
		fmt.Fprintf(&loops, "%sa%d = a%d\n", strings.Repeat(" ", 90), i, i+1)
	}
	for i := range 20000 {
		fmt.Fprintf(&ifs, "if a%d: b%d = a%d\n", i, i+1, i)
		fmt.Fprintf(&functions, "def f%d():\n global a%d\n a%d = a%d\n", i, i, i, i+1)
		fmt.Fprintf(&tries, " a%d = b\n", i)
	}
	for i := range 20000 {
		fmt.Fprintf(&tries, "except b: a%d = c\n", i)
	}
	inTime(t, "many variables", ifs.String())
	inTime(t, "many functions", functions.String()+"a20000 = request.args['a']\n")
	inTime(t, "variables in many loops", loops.String()+strings.Repeat(" ", 90)+"a1000 = b")
	inTime(t, "variables in try", tries.String())
}

func inTime(t *testing.T, name, code string) {
	t.Helper()
	start := time.Now()
	Python([]byte(code), pythonSQL)
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("%q… took %v", name, took)
	} else if took > time.Second/2 {
		t.Logf("%q… took %v", name, took)
	}
}
