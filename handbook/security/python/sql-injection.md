---
title: A Python variable is put directly into an SQL query
files: '*.py'
match:
  - '\.(raw|execute|executemany)\(\s*([rR]?[fF][rR]?[''"].*\{|("[^"]*"|''[^'']*'')\s*(%|\+|\.format\())'
  - '(^|\W)[rR]?[fF][rR]?["'']+\s*(SELECT\s.*\sFROM|INSERT INTO|UPDATE\s.*\sSET|DELETE FROM)\s.*\{'
  - '"\s*(SELECT\s[^"]*\sFROM|INSERT INTO|UPDATE\s[^"]*\sSET|DELETE FROM)\s[^"]*"\s*(%|\+|\.format\()\s*\w'
  - '''\s*(SELECT\s[^'']*\sFROM|INSERT INTO|UPDATE\s[^'']*\sSET|DELETE FROM)\s[^'']*''\s*(%|\+|\.format\()\s*\w'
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
safe:
  - 'schema_editor.execute(f"DROP TRIGGER {self.name} ON {self.table};")'
  - 'cursor.executemany(''INSERT INTO posts (id, title) VALUES (%s, %s);'', [(i, ''Post #%d'' % i) for i in range(5)])'
  - 'cursor.execute(f"SELECT COUNT(*) FROM {USERS_TABLE}")'
  - 'cursor.execute(f"ALTER TABLE {connection.ops.quote_name(table)} ADD COLUMN age int")'
  - 'cursor.execute("SELECT * FROM users WHERE id = %s", [user_id])'
  - 'User.objects.filter(name=name)'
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
