# An earlier command in this PostgreSQL transaction failed

Tested on 2026-12-30 with PostgreSQL 19.0.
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

## 4. Step 1 of the fix

> 1. Look further up in the log for the **first** error, and fix that one.

````sh
# The first error comes from the customer: Ana already is one.
sed -i "s/^INSERT INTO customers .*)/& ON CONFLICT DO NOTHING/" order.sql
````

Ran with PostgreSQL 19.0.
The error is gone:
````text
BEGIN
INSERT 0 0
INSERT 0 1
COMMIT
 ?column?  
-----------
 Orders: 1
(1 row)
````

## 5. Step 2 of the fix

> 2. End the broken transaction: `ROLLBACK;`
>    In code, do it when an error is caught, like `conn.rollback()` in Python. Otherwise the
>    next query on this connection fails too.

````sh
# Go on with a new transaction.
write order.sql <<'E'
BEGIN;
INSERT INTO customers VALUES ('ana@example.com');
\if :ERROR
  ROLLBACK;
  BEGIN;
\endif
INSERT INTO orders VALUES ('ana@example.com');
COMMIT;
SELECT 'Orders: ' || count(*) FROM orders;
E
````

Ran with PostgreSQL 19.0.
The error is gone:
````text
BEGIN
psql:order.sql:2: ERROR:  duplicate key value violates unique constraint "customers_email_key"
DETAIL:  Key (email)=(ana@example.com) already exists.
ROLLBACK
BEGIN
INSERT 0 1
COMMIT
 ?column?  
-----------
 Orders: 1
(1 row)
````

## 6. Step 3 of the fix

> 3. If one command may fail and the rest should go on, set a point to go back to:
>    ```sql
>    SAVEPOINT before_insert;
>    -- the command that may fail
>    ROLLBACK TO before_insert; -- only if it failed
>    ```
>    In Django, `with transaction.atomic():` around that command does the same.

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

Ran with PostgreSQL 19.0.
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
