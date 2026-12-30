# MySQL refused the user name or password (1045)

Tested on 2026-12-30 with MySQL 26.10.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
start_mysql
db --user=root -e "CREATE USER 'shop'@'localhost' IDENTIFIED BY 'right-password'"
db --user=root -e "GRANT ALL ON shop.* TO 'shop'@'localhost'"
echo "DB_PASSWORD=forgotten" > .env
````

## 2. Run the app
````sh
source .env
MYSQL_PWD=$DB_PASSWORD db --user=shop shop -e "SELECT 'Welcome' AS page"
````

It fails with the real error:
````text
ERROR 1045 (28000): Access denied for user 'shop'@'localhost' (using password: YES)
````

## 3. What Oopsdex says
````text
❌ MySQL refused the user name or password (1045)
   ERROR 1045 (28000): Access denied for user 'shop'@'localhost' (using password: YES)
````

## 4. Step 2 of the fix

> 2. `using password: YES` means the password or the user is wrong. Check both.

````sh
# "using password: YES" means that the password or the user is wrong.
echo "DB_PASSWORD=right-password" > .env
````

Ran with MySQL 26.10.0.
The error is gone:
````text
page
Welcome
````
