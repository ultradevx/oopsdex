# PostgreSQL can't find a table

Tested on 2026-12-30 with PostgreSQL 19.0.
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

## 4. Step 2 of the fix

> 2. If the table isn't there, run the migrations of your app on **this** database, for
>    example `php artisan migrate` or `python manage.py migrate`.

````sh
psql shop -f migration.sql
````

Ran with PostgreSQL 19.0.
The error is gone:
````text
 count 
-------
     0
(1 row)
````
