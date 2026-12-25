# An earlier command in this PostgreSQL transaction failed

Tested on 2026-12-25 with PostgreSQL 19.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
start_postgres
psql -c 'CREATE TABLE customers (email text UNIQUE)' -c 'CREATE TABLE orders (email text)' \
  -c "INSERT INTO customers VALUES ('ana@example.com')"
write order.sql <<'E'
BEGIN;
INSERT INTO customers VALUES ('ana@example.com');
INSERT INTO orders VALUES ('ana@example.com');
COMMIT;
SELECT 'Orders: ' || count(*) FROM orders;
E
````

## 2. Run the app
````sh
psql -f order.sql 2>&1 | shows 'Orders: 1'
````

It fails with the real error:
````text
BEGIN
psql:order.sql:2: ERROR:  duplicate key value violates unique constraint "customers_email_key"
DETAIL:  Key (email)=(ana@example.com) already exists.
psql:order.sql:3: ERROR:  current transaction is aborted, commands ignored until end of transaction block
ROLLBACK
 ?column?  
-----------
 Orders: 0
(1 row)
````

## 3. What Oopsdex says
````text
❌ This value is already in the PostgreSQL table
   duplicate key value violates unique constraint "customers_email_key"
❌ An earlier command in this PostgreSQL transaction failed
   current transaction is aborted, commands ignored until end of transaction block
````

## 4. Apply the fix
````sh
# Ana may already be a customer. Then go back to this point, and save the order.
write order.sql <<'E'
BEGIN;
SAVEPOINT before_insert;
INSERT INTO customers VALUES ('ana@example.com');
\if :ERROR
  ROLLBACK TO before_insert;
  \echo Ana is already a customer. That is fine.
\endif
INSERT INTO orders VALUES ('ana@example.com');
COMMIT;
SELECT 'Orders: ' || count(*) FROM orders;
E
````

## 5. Run it again
The error is gone:
````text
BEGIN
SAVEPOINT
psql:order.sql:3: ERROR:  duplicate key value violates unique constraint "customers_email_key"
DETAIL:  Key (email)=(ana@example.com) already exists.
ROLLBACK
Ana is already a customer. That is fine.
INSERT 0 1
COMMIT
 ?column?  
-----------
 Orders: 1
(1 row)
````
