# This value is already in the PostgreSQL table

Tested on 2026-12-25 with PostgreSQL 19.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
start_postgres
psql -c 'CREATE TABLE orders (id serial PRIMARY KEY, product text)'
# An import that brings its own IDs. The counter for new IDs doesn't notice it.
printf '%s\n' 1,Shoes 2,Shirt 3,Hat > orders.csv
psql -c '\copy orders FROM orders.csv CSV'
````

## 2. Run the app
````sh
psql -c "INSERT INTO orders (product) VALUES ('Jacket') RETURNING id"
````

It fails with the real error:
````text
ERROR:  duplicate key value violates unique constraint "orders_pkey"
DETAIL:  Key (id)=(1) already exists.
````

## 3. What Oopsdex says
````text
❌ This value is already in the PostgreSQL table
   duplicate key value violates unique constraint "orders_pkey"
````

## 4. Apply the fix
````sh
psql -c "SELECT setval(pg_get_serial_sequence('orders', 'id'), (SELECT max(id) FROM orders))"
````

## 5. Run it again
The error is gone:
````text
 id 
----
  4
(1 row)
INSERT 0 1
````
