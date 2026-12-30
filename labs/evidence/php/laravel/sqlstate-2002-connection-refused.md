# Laravel can't reach the database server

Tested on 2026-12-30 with Laravel 13.50.0, PHP 8.5.4, MySQL 8.4.13.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# The settings are right, but the database isn't running.
use_mysql right-password
````

## 2. Run the app
````sh
php artisan migrate --force --no-ansi
````

It fails with the real error:
````text
   Illuminate\Database\QueryException 
  SQLSTATE[HY000] [2002] Connection refused (Connection: mysql, Host: 127.0.0.1, Port: 25641, Database: shop, SQL: select exists (select 1 from information_schema.tables where table_schema = schema() and table_name = 'mi
  at vendor/laravel/framework/src/Illuminate/Database/Connection.php:862
    858▕             $exceptionType = ($isUniqueConstraintError = $this->isUniqueConstraintError($e))
    859▕                 ? UniqueConstraintViolationException::class
    860▕                 : QueryException::class;
    861▕ 
  ➜ 862▕             $exception = new $exceptionType(
    863▕                 $this->getNameWithReadWriteType(),
    864▕                 $query,
    865▕                 $this->prepareBindings($bindings),
    866▕                 $e,
      +40 vendor frames
  41  artisan:16
      Illuminate\Foundation\Application::handleCommand()
````

## 3. What Oopsdex says
````text
❌ Laravel can't reach the database server
   SQLSTATE[HY000] [2002] Connection refused (Connection: mysql, Host: 127.0.0.1, Port: 25641, Database: shop, SQL: select exists (select 1 from information_schema…
````

## 4. Step 1 of the fix

> 1. Check that the database is running.

````sh
# MariaDB, or MySQL if this computer has no MariaDB
start_mysql
````

Ran with Laravel 13.50.0, PHP 8.5.4, MySQL 8.4.13.
The error is gone:
````text
   INFO  Preparing database.  
  Creating migration table ....................................... 7.16ms DONE
   INFO  Running migrations.  
  0001_01_01_000000_create_users_table .......................... 22.87ms DONE
  0001_01_01_000001_create_cache_table .......................... 12.01ms DONE
  0001_01_01_000002_create_jobs_table ........................... 21.77ms DONE
````
