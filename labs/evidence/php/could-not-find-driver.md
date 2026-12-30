# PHP is missing the database extension

Tested on 2026-12-30 with Laravel 13.50.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# An Ubuntu server without PHP's driver for SQLite. The file has the commands that its owner ran.
echo 'apt-get remove -y "php[0-9.]*-sqlite3"' > server.sh
````

## 2. Run the app
````sh
echo 'php -r '\''new PDO("sqlite::memory:"); echo "Connected\n";'\' > app.sh
in_copy sh -ec "$(cat server.sh app.sh)" >all.log 2>&1 || { tail -5 all.log; return 1; }
tail -3 all.log | shows Connected
````

It fails with the real error:
````text
PHP Fatal error:  Uncaught PDOException: could not find driver in Command line code:1
Stack trace:
#0 Command line code(1): PDO->__construct()
#1 {main}
  thrown in Command line code on line 1
````

## 3. What Oopsdex says
````text
❌ PHP is missing the database extension
   could not find driver in Command line code:1
````

## 4. Step 2 of the fix

> 2. Install it:
>    - Ubuntu and Debian: `sudo apt install php-mysql` (or `php-pgsql`,
>      `php-sqlite3`)
>    - Official PHP Docker image: `docker-php-ext-install pdo_mysql`
>    - Windows: remove the `;` before `extension=pdo_mysql` in `php.ini`

````sh
echo 'apt-get update; apt-get install -y php-sqlite3' >> server.sh
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The error is gone:
````text
Processing triggers for man-db (2.12.0-4build2) ...
Processing triggers for php8.3-cli (8.3.6-0ubuntu0.24.04.15) ...
Connected
````
