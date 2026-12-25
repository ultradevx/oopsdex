---
title: PostgreSQL can't find a column
match: 'column ("[^"]+"( of relation "[^"]+")?|[^\s"]+) does not exist'
example:
  - 'ERROR:  column "userid" does not exist'
  - 'ERROR:  column p.userid does not exist'
  - 'ERROR:  column "total" of relation "orders" does not exist'
links: https://www.postgresql.org/docs/current/sql-syntax-lexical.html#SQL-SYNTAX-IDENTIFIERS
---

## Cause
The table has no column with this name. Often the name has a capital letter, or a text is
in double quotes. For PostgreSQL, double quotes mean a name, and not a text.

## Fix
1. See the real names of the columns. In `psql`, for the table `users`: `\d users`
2. If the column has a capital letter, write it in double quotes:
   `SELECT "userId" FROM users;`
   Without them, PostgreSQL reads `userId` as `userid`.
3. If the name in the message is really a text, use single quotes:
   `WHERE name = 'Ana'` and not `WHERE name = "Ana"`
4. If the column isn't there, run the migrations of your app on **this** database, for
   example `php artisan migrate` or `python manage.py migrate`.
