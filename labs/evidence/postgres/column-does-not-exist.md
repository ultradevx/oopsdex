# PostgreSQL can't find a column

Tested on 2026-12-25 with PostgreSQL 19.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
start_postgres
psql -c 'CREATE TABLE users ("userId" int, name text)' -c "INSERT INTO users VALUES (1, 'Ana')"
echo "SELECT userId, name FROM users WHERE name = 'Ana';" > page.sql
````

## 2. Run the app
````sh
psql -v ON_ERROR_STOP=1 -f page.sql
````

It fails with the real error:
````text
psql:page.sql:1: ERROR:  column "userid" does not exist
LINE 1: SELECT userId, name FROM users WHERE name = 'Ana';
               ^
HINT:  Perhaps you meant to reference the column "users.userId".
````

## 3. What Oopsdex says
````text
❌ PostgreSQL can't find a column
   column "userid" does not exist
````

## 4. Apply the fix
````sh
psql -c '\d users'
sed -i 's/userId/"userId"/' page.sql
````

## 5. Run it again
The error is gone:
````text
 userId | name 
--------+------
      1 | Ana
(1 row)
````
