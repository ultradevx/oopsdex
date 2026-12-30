---
title: A Python variable is put directly into an SQL query
files: '*.py'
match:
  - '\.(raw|execute|executemany)\(\s*([rR]?[fF][rR]?[''"].*\{|("[^"]*"|''[^'']*'')\s*(%|\+|\.format\())'
  - '(^|\W)[rR]?[fF][rR]?["'']+\s*(SELECT\s.*\sFROM|INSERT INTO|UPDATE\s.*\sSET|DELETE FROM)\s.*\{'
  - '"\s*(SELECT\s[^"]*\sFROM|INSERT INTO|UPDATE\s[^"]*\sSET|DELETE FROM)\s[^"]*"\s*(%|\+|\.format\()\s*\w'
  - '''\s*(SELECT\s[^'']*\sFROM|INSERT INTO|UPDATE\s[^'']*\sSET|DELETE FROM)\s[^'']*''\s*(%|\+|\.format\()\s*\w'
from:
  - '(?:^|\.)request\.(?:args|form|values|json|data|files|cookies|headers|query_string|full_path)$'
  - '(?:^|\.)request\.(?:GET|POST|COOKIES|FILES|body|query_params|path_params)$'
  - '(?:^|\.)request\.(?:get_json|get_data|json|form|body)\(\)$'
  - '^@(?:\w+\.)*(?:route|get|post|put|patch|delete|head|options|api_route|websocket)\(\)$'
clean:
  - '^(?:int|float|bool)$'
  - '(?:^|\.)(?:UUID|Decimal|date|datetime|strptime|fromisoformat|fromtimestamp)$'
  - '(?:^|\.)(?:quote_name|quote_ident|quote_identifier|quote_literal|escape_identifier|escape_literal|mogrify)$'
into:
  - '(?:^|\.)(?:execute|executemany|executescript|exec_driver_sql|raw|RawSQL|fetchrow|fetchval|fetch_all|fetch_one|fetch_val|read_sql|read_sql_query)$'
  - '^(?:(?:sa|sqlalchemy|db)\.)?text$'
  - '(?:^|\.)\w*(?:conn|connection|pool|db|database|tx)\.fetch$'
text: '(?i)\b(?:select|insert into|update|delete from|where|order by|set)\b'
except:
  - '\bschema_editor\.execute\('
  - '^[^{+%]*(?:\{(?:[A-Z][A-Z0-9_]*|[\w.]*quote_name\([^{}]*\))\}[^{+%]*)+$'
unsafe:
  - 'query = ''DELETE FROM users WHERE id = '' + user_id'
  - 'User.objects.raw(f"SELECT * FROM users WHERE name = ''{name}''")'
  - 'cursor.execute("SELECT * FROM users WHERE id = %s" % user_id)'
  - 'cursor.execute("SELECT * FROM users WHERE id = " + user_id)'
  - 'cursor.execute("SELECT * FROM users WHERE id = {}".format(user_id))'
  - 'query = f"SELECT * FROM users WHERE name = ''{name}''"'
  - 'query = "DELETE FROM users WHERE id = " + user_id'
  - |
    def user():
        id = request.args.get("id")
        parts = ["SELECT * FROM users"]
        parts.append("WHERE id = " + id)
        return db.execute(" ".join(parts))
  - |
    def user(request):
        order = request.GET["order"]
        by = f"ORDER BY {order}"
        return User.objects.raw(" ".join(["SELECT * FROM users", by]))
  - |
    @app.get("/users/{id}")
    async def user(id: str, db: Session = Depends(get_db)):
        where = "WHERE id = " + id
        return db.execute(text(" ".join(["SELECT * FROM users", where])))
safe:
  - 'schema_editor.execute(f"DROP TRIGGER {self.name} ON {self.table};")'
  - 'cursor.executemany(''INSERT INTO posts (id, title) VALUES (%s, %s);'', [(i, ''Post #%d'' % i) for i in range(5)])'
  - 'cursor.execute(f"SELECT COUNT(*) FROM {USERS_TABLE}")'
  - 'cursor.execute(f"ALTER TABLE {connection.ops.quote_name(table)} ADD COLUMN age int")'
  - 'cursor.execute("SELECT * FROM users WHERE id = %s", [user_id])'
  - 'User.objects.filter(name=name)'
  - |
    table = "users"
    db.execute("SELECT count(*) FROM " + table)
  - |
    id = int(request.args["id"])
    db.execute(f"SELECT * FROM users WHERE id = {id}")
  - |
    @app.get("/users/{id}")
    async def user(id: int):
        return await db.execute(f"SELECT * FROM users WHERE id = {id}")
  - |
    marks = ", ".join(["%s"] * len(ids))
    cursor.execute(f"SELECT * FROM users WHERE id IN ({marks})", ids)
links: https://docs.djangoproject.com/en/stable/topics/security/
---

## Risk
If the variable comes from a visitor, they can change the query. They could
read other people's data, log in as someone else or delete tables.

## Fix
1. Use the ORM: `User.objects.filter(name=name)`
2. In raw SQL, write `%s` and pass the values as a list, after a comma:
   `cursor.execute("... WHERE id = %s", [user_id])`

Don't put quotes around `%s`. The database driver adds them.
