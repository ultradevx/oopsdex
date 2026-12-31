# MySQL could not read your SQL (1064)

Tested on 2026-12-30 with MySQL 26.10.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
start_mysql
db --user=root shop -e 'CREATE TABLE list (id INT, `order` INT); INSERT INTO list VALUES (1, 5)'
write query.sql <<'SQL'
SELECT order FROM list;
SQL
````

## 2. Run the app
````sh
db --user=root shop < query.sql
````

It fails with the real error:
````text
ERROR 1064 (42000) at line 1: You have an error in your SQL syntax; check the manual that corresponds to your MySQL server version for the right syntax to use near 'order FROM list' at line 1
````

## 3. What Oopsdex says
````text
❌ MySQL could not read your SQL (1064)
   You have an error in your SQL syntax; check the manual that corresponds to your MySQL server version for the right syntax to use near 'order FROM list' at line …
````

## 4. Step 3 of the fix

> 3. A column named like a reserved word, such as `order`, needs a
>    backtick right before and right after it.

````sh
# "order" is a reserved word, so it needs a backtick before and after it.
sed -i 's/SELECT order /SELECT `order` /' query.sql
````

Ran with MySQL 26.10.0.
The error is gone:
````text
order
5
````
