---
title: A Go variable is put directly into an SQL query
files: '*.go'
match:
  - '\.(Query|QueryRow|Exec|Raw)(Context)?\(\s*((ctx|[\w.]+Context\(\)),\s*)?fmt\.Sprintf\('
  - '\.(Query|QueryRow|Exec|Raw)(Context)?\(([^"`]*,\s*)?("[^"]*"|`[^`]*`)\s*\+\s*[a-zA-Z]'
  - 'fmt\.Sprintf\(\s*["`]\s*(SELECT\s|INSERT INTO\s|UPDATE\s(?:.*\sSET\b|\s*\S+\s*$)|DELETE FROM\s)'
  - '"\s*(SELECT\s.*\sFROM|INSERT INTO|UPDATE\s.*\sSET|DELETE FROM)\s(?:[^"\\]|\\.|"\s*\+\s*")*"\s*\+\s*[a-zA-Z]'
  - '`\s*(SELECT\s.*\sFROM|INSERT INTO|UPDATE\s.*\sSET|DELETE FROM)\s[^`]*`\s*\+\s*[a-zA-Z]'
except:
  - 'QuoteIdentifier\('
  - '^[^"`]*(?:"[^"]*"|`[^`]*`)(?:\s*\+\s*(?:(?:"[^"]*"|`[^`]*`)|strings\.Join\((?:[\w.]+,\s*" (?:AND|OR) "|\w*(?:[Pp]laceholder|[Ff]ield|[Cc]ol|[Ss]et|[Ww]here|[Cc]ond|[Cc]lause|[Aa]ssign)\w*,\s*"[^"]*")\)|[Pp]laceholders?\((?:[^()]|\([^()]*\))*\)))+\s*(?:[,);]|$)'
unsafe:
  - 'rows, err := db.Query("SELECT * FROM users WHERE id IN (" + strings.Join(ids, ",") + ")")'
  - 'rows, err := db.Query("SELECT * FROM users WHERE "+strings.Join(where, " AND ")+order, args...)'
  - 'rows, err := db.Query(fmt.Sprintf("SELECT * FROM users WHERE name = ''%s''", name))'
  - 'row := db.QueryRowContext(ctx, "SELECT * FROM users WHERE id = "+id)'
  - '_, err := db.Exec("DELETE FROM users WHERE id = " + id)'
  - 'query := fmt.Sprintf("SELECT * FROM users WHERE id = %s", id)'
  - 'query := "DELETE FROM users WHERE id = " + id'
  - 'query := fmt.Sprintf("UPDATE users SET name = ''%s''", name)'
  - 'query := "SELECT * FROM users " + "WHERE id = " + id'
  - 'query := `SELECT * FROM users WHERE id = ` + id'
safe:
  - '_, err := db.Exec("UPDATE users SET "+strings.Join(set, ", ")+" WHERE id = ?", args...)'
  - 'query := "SELECT id FROM users WHERE " + strings.Join(where, " AND ") + " ORDER BY id"'
  - 'stmt := "INSERT INTO users (" + strings.Join(fields, ", ") + ") VALUES (" + placeholders(len(args)) + ")"'
  - 'rows, err := db.Query("SELECT * FROM users WHERE name = ?", name)'
  - 'row := db.QueryRowContext(ctx, "SELECT * FROM users WHERE id = $1", id)'
  - '_, err := db.Exec(query, status, fmt.Sprintf("%d days", days))'
  - 'query := `SELECT true FROM users WHERE ` + pq.QuoteIdentifier(field) + ` = $1`'
  - 'rows, err := db.Query("SELECT * FROM users WHERE name LIKE ?", "%"+name+"%")'
  - 'message := fmt.Sprintf("UPDATE available: %s", version)'
links: https://go.dev/doc/database/sql-injection
---

## Risk
If the variable comes from a visitor, they can change the query. They could
read other people's data, log in as someone else or delete tables.

## Fix
1. Write a placeholder and pass the value as an argument:
   - MySQL and SQLite: `db.Query("... WHERE name = ?", name)`
   - PostgreSQL: `db.Query("... WHERE name = $1", name)`
2. Table and column names can't be passed that way. Only accept names from a
   fixed list.
