# Another transaction holds the row too long (MySQL 1205)

Tested on 2026-12-30 with MySQL 26.10.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
start_mysql
db --user=root shop -e "CREATE TABLE stock (id INT PRIMARY KEY, amount INT); INSERT INTO stock VALUES (1, 5)"
db --user=root -e "SET GLOBAL innodb_lock_wait_timeout = 3" # 50 seconds would only waste time
# Somebody changes the row and forgets to finish the transaction.
# The client reads what they write into this file.
echo "BEGIN; UPDATE stock SET amount = 4 WHERE id = 1;" > other.sql
(echo "$BASHPID" >"$APP/../holder.pid"; exec tail -n +1 -f other.sql) |
  db --user=root --unbuffered shop >/dev/null 2>&1 &
for _ in $(seq 100); do
  [ "$(db --user=root -N -e 'SELECT COUNT(*) FROM information_schema.innodb_trx')" = 0 ] || return 0
  sleep 0.1
done
echo "the other transaction didn't start"
return 1
````

## 2. Run the app
````sh
db --user=root shop -e "UPDATE stock SET amount = amount - 1 WHERE id = 1; SELECT amount FROM stock"
````

It fails with the real error:
````text
ERROR 1205 (HY000) at line 1: Lock wait timeout exceeded; try restarting transaction
````

## 3. What Oopsdex says
````text
❌ Another transaction holds the row too long (MySQL 1205)
   Lock wait timeout exceeded; try restarting transaction
````

## 4. Steps 1 and 2 of the fix

> 1. Run `SHOW PROCESSLIST;` to see who is connected. A long `Sleep` can be a forgotten
>    transaction.

> 2. Finish transactions quickly with `COMMIT` or `ROLLBACK`

````sh
# The connection that only sleeps is the forgotten transaction. It has to end it.
db --user=root -e "SHOW PROCESSLIST" | grep Sleep
echo "COMMIT;" >> other.sql
````

Ran with MySQL 26.10.0.
The error is gone:
````text
amount
3
````

## 5. Steps 1 and 3 of the fix

> 1. Run `SHOW PROCESSLIST;` to see who is connected. A long `Sleep` can be a forgotten
>    transaction.

> 3. If nobody can finish the forgotten transaction, close its connection. MySQL then takes
>    its changes back. Use the `Id` from the list: `KILL <id>;`

````sh
db --user=root -e "SHOW PROCESSLIST" | tee list.txt
id=$(awk '/Sleep/ { print $1 }' list.txt)
db --user=root -e "KILL $id;"
````

Ran with MySQL 26.10.0.
The error is gone:
````text
amount
4
````
