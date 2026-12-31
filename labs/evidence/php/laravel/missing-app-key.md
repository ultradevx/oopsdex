# Laravel has no application key

Tested on 2026-12-30 with Laravel 13.50.0, PHP 8.5.4.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# As after "git clone": .env isn't in Git. And the settings were cached before there was a key.
rm .env
php artisan config:cache
````

## 2. Run the app
````sh
visit /
````

It fails with the real error:
````text
GET /: HTTP 500
[2026-12-30 22:23:27] production.ERROR: No application encryption key has been specified. {"exception":"[object] (Illuminate\\Encryption\\MissingAppKeyException(code: 0): No application encryption key has been specified.
[stacktrace]
#0 /app/vendor/laravel/framework/src/Illuminate/Support/helpers.php(391): Illuminate\\Encryption\\EncryptionServiceProvider->{closure:Illuminate\\Encryption\\EncryptionServiceProvider::key():79}()
#1 /app/vendor/laravel/framework/src/Illuminate/Encryption/EncryptionServiceProvider.php(79): tap()
#2 /app/vendor/laravel/framework/src/Illuminate/Encryption/EncryptionServiceProvider.php(63): Illuminate\\Encryption\\EncryptionServiceProvider->key()
````

## 3. What Oopsdex says
````text
❌ Laravel has no application key
   No application encryption key has been specified. {"exception":"[object] (Illuminate\\Encryption\\MissingAppKeyException(code: 0): No application encryption key…
````

## 4. Steps 1, 2 and 3 of the fix

> 1. If there is no `.env` file yet, create it: `cp .env.example .env`

> 2. Create a key: `php artisan key:generate`

> 3. If the error stays, the old settings are cached: `php artisan config:clear`

````sh
cp .env.example .env
php artisan key:generate
php artisan config:clear
````

Ran with Laravel 13.50.0, PHP 8.5.4.
The error is gone:
````text
GET /: HTTP 200
````
