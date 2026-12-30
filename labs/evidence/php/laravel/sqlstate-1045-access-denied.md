# The database rejected the username or password

Tested on 2026-12-30 with Laravel 13.50.0, PHP 8.5.4, MySQL 8.4.13.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# MariaDB, or MySQL if this computer has no MariaDB
start_mysql
change_password 'my#pass'
use_mysql other-password
php artisan config:cache
````

## 2. Run the app
````sh
php artisan migrate --force --no-ansi
````

It fails with the real error:
````text
   Illuminate\Database\QueryException 
  SQLSTATE[HY000] [1045] Access denied for user 'shop'@'localhost' (using password: YES) (Connection: mysql, Host: 127.0.0.1, Port: 25637, Database: shop, SQL: select exists (select 1 from information_schema.tables where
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
❌ The database rejected the username or password
   SQLSTATE[HY000] [1045] Access denied for user 'shop'@'localhost' (using password: YES) (Connection: mysql, Host: 127.0.0.1, Port: 25637, Database: shop, SQL: se…
````

## 4. Steps 1 and 2 of the fix

> 1. Check `DB_USERNAME` and `DB_PASSWORD` in `.env`. Put the password in quotes
>    if it contains `#` or spaces: `DB_PASSWORD="my#pass"`

> 2. Clear cached settings: `php artisan config:clear`

````sh
# Without the quotes, the password would end before the #.
sed -i 's/^DB_PASSWORD=.*/DB_PASSWORD="my#pass"/' .env
php artisan config:clear
````

Ran with Laravel 13.50.0, PHP 8.5.4, MySQL 8.4.13.
The error is gone:
````text
   INFO  Preparing database.  
  Creating migration table ....................................... 7.52ms DONE
   INFO  Running migrations.  
  0001_01_01_000000_create_users_table .......................... 20.42ms DONE
  0001_01_01_000001_create_cache_table .......................... 12.02ms DONE
  0001_01_01_000002_create_jobs_table ........................... 21.87ms DONE
````

## 5. Steps 3 and 4 of the fix

> 3. Try the same login without Laravel: `mysql -h 127.0.0.1 -u USER -p`

> 4. If that fails too, the user doesn't exist, has another password, or may not
>    connect from the host after the `@` in the error. Fix the user in the
>    database.

````sh
# The same login fails without Laravel too. So the user needs the password that is in .env.
if mysql --no-defaults -h 127.0.0.1 -P $((PORT + 1)) -u shop -pother-password shop -e 'SELECT 1'; then return 1; fi
change_password other-password
````

Ran with Laravel 13.50.0, PHP 8.5.4, MySQL 8.4.13.
The error is gone:
````text
   INFO  Preparing database.  
  Creating migration table ....................................... 7.25ms DONE
   INFO  Running migrations.  
  0001_01_01_000000_create_users_table .......................... 20.62ms DONE
  0001_01_01_000001_create_cache_table .......................... 11.95ms DONE
  0001_01_01_000002_create_jobs_table ........................... 19.93ms DONE
````
