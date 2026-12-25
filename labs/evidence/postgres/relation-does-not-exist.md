# PostgreSQL can't find a table

Tested on 2026-12-25 with PostgreSQL 19.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
start_postgres
psql -c 'CREATE DATABASE shop'
echo 'CREATE TABLE orders (id int, product text);' > migration.sql
# This creates the table in the database "postgres", and the app uses "shop".
psql -f migration.sql
````

## 2. Run the app
````sh
psql shop -c 'SELECT count(*) FROM orders'
````

It fails with the real error:
````text
ERROR:  relation "orders" does not exist
LINE 1: SELECT count(*) FROM orders
                             ^
````

## 3. What Oopsdex says
````text
❌ PostgreSQL can't find a table
   :  relation "orders" does not exist
````

## 4. Apply the fix
````sh
psql shop -c '\conninfo' -c '\dt *.*'
psql shop -f migration.sql
````

## 5. Run it again
The error is gone:
````text
 count 
-------
     0
(1 row)
````
