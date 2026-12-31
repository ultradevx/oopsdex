---
title: A JavaScript variable is put directly into an SQL query
files:
  - '*.js'
  - '*.ts'
  - '*.mjs'
  - '*.cjs'
match:
  - '\.(query|execute|raw|\$queryRawUnsafe|\$executeRawUnsafe)\(\s*(`[^`]*\$\{|"[^"]*"\s*\+|''[^'']*''\s*\+)'
  - '"\s*(SELECT\s.*\sFROM|INSERT INTO|UPDATE\s.*\sSET|DELETE FROM)\s(?:[^"\\]|\\.|"\s*\+\s*")*"\s*\+\s*[\w(]'
  - '''\s*(SELECT\s.*\sFROM|INSERT INTO|UPDATE\s.*\sSET|DELETE FROM)\s(?:[^''\\]|\\.|''\s*\+\s*'')*''\s*\+\s*[\w(]'
  - '(^|[\s=(:,+])`\s*(SELECT\s.*\sFROM|INSERT INTO|UPDATE\s.*\sSET|DELETE FROM)\s(?:[^`\\]|\\.|`\s*\+\s*`)*\$\{'
from:
  - '^(?:req|request|ctx|ctx\.request|c\.req|event)\.(?:query|body|params|headers|cookies|rawBody|queryStringParameters|pathParameters)$'
  - '^(?:req|request|ctx|c\.req)\.(?:get|header|param|query|json|text|formData|parseBody)\(\)$'
  - '(?:^|\.)searchParams\.(?:get|getAll)\(\)$'
clean:
  - '^(?:parseInt|parseFloat|Number|BigInt|Boolean|Number\.parseInt|Number\.parseFloat)$'
  - '(?:^|\.)(?:escape|quote)(?:Id|Identifier|Literal|Name|Sql|SQL|String|Value)?$'
into: '(?:^|\.)(?:query|execute|raw|\$queryRawUnsafe|\$executeRawUnsafe)$'
text: '(?i)\b(?:select|insert into|update|delete from|where|order by|set)\b'
except:
  - '^[^$+]*(?:\$\{(?:[A-Z][A-Z0-9_]*|[\w.]*(?:[Ss]anitize|[Ee]scape|[Qq]uote)\w*\([^{}]*\))\}[^$+]*)+$'
unsafe:
  - 'db.query(`SELECT * FROM ${USERS} WHERE id = ${id}`);'
  - 'const rows = await db.query(`SELECT * FROM users WHERE id = ${id}`);'
  - 'db.query("SELECT * FROM users WHERE name = ''" + name + "''");'
  - 'await db.execute(''DELETE FROM users WHERE id = '' + id);'
  - 'knex.raw(`SELECT * FROM users WHERE id = ${id}`);'
  - 'await prisma.$queryRawUnsafe(`SELECT * FROM users WHERE id = ${id}`);'
  - 'const query = "SELECT id FROM users WHERE login = ''" + req.body.login + "''";'
  - 'const query = `DELETE FROM users WHERE id = ${id}`;'
  - 'const query = ''SELECT * FROM users '' + ''WHERE id = '' + id;'
  - |
    const id = req.query.id;
    const where = " WHERE id = " + id;
    const rows = await db.query("SELECT * FROM users".concat(where));
safe:
  - 'await db.query(`SELECT COUNT(*) FROM ${USERS_TABLE}`);'
  - 'const sql = `SELECT id FROM users WHERE name = ''${escapeSql(name)}''`;'
  - 'const rows = await db.query("SELECT * FROM users WHERE id = $1", [id]);'
  - 'await prisma.$queryRaw`SELECT * FROM users WHERE id = ${id}`;'
  - 'const rows = await sql`SELECT * FROM users WHERE id = ${id}`;'
  - 'const [rows] = await db.query("SELECT * FROM users WHERE name LIKE ?", ["%" + name + "%"]);'
  - 'const rows = await pool.query(''SELECT * FROM users WHERE name LIKE $1'', [''%'' + name + ''%'']);'
  - 'const rows = await db.query(`SELECT * FROM users WHERE name LIKE $1`, [`%${name}%`]);'
  - |
    const name = mysql.escape(req.query.name);
    const rows = await db.query("SELECT id FROM users WHERE name = " + name);
  - |
    const id = parseInt(req.query.id, 10);
    const rows = await db.query("SELECT * FROM users WHERE id = " + id);
  - |
    const allowed = ["name", "created_at"];
    const sort = req.query.sort;
    if (!allowed.includes(sort)) throw new Error("Unknown column");
    const rows = await db.query("SELECT * FROM users ORDER BY " + sort);
  - |
    const direction = req.query.sort === "new" ? "DESC" : "ASC";
    const rows = await db.query(`SELECT * FROM users ORDER BY created_at ${direction}`);
links: https://cheatsheetseries.owasp.org/cheatsheets/Query_Parameterization_Cheat_Sheet.html
---

## Risk
If the variable comes from a visitor, they can change the query. They could
read other people's data, log in as someone else or delete tables.

## Fix
1. Write a placeholder and pass the value separately:
   - PostgreSQL (`pg`): `db.query("... WHERE id = $1", [id])`
   - MySQL (`mysql2`): `db.execute("... WHERE id = ?", [id])`
2. With Prisma, use `$queryRaw` with a template, not `$queryRawUnsafe`.
