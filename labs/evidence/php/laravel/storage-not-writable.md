# Laravel isn't allowed to write its log file

Tested on 2026-12-30 with Laravel 13.50.0, PHP 8.5.4.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# Now another user owns the folder, like after running a command with sudo.
as_admin chown -R nobody storage/logs
as_admin chmod -R go-w storage/logs
````

## 2. Run the app
````sh
as_normal_user php artisan tinker --execute='Log::info("Order 1 was paid"); echo "The log works";'
````

It fails with the real error:
````text
   UnexpectedValueException  The stream or file "storage/logs/laravel.log" could not be opened in append mode: Failed to open stream: Permission denied
The exception occurred while attempting to log: Order 1 was paid.
````

## 3. What Oopsdex says
````text
❌ Laravel isn't allowed to write its log file
   could not be opened in append mode: Failed to open stream: Permission denied
````

## 4. Step 2 of the fix

> 2. Make that user the owner of the two folders Laravel writes to:
>    `sudo chown -R www-data:www-data storage bootstrap/cache`

````sh
as_admin chown -R "$(id -un):$(id -gn)" storage bootstrap/cache
````

Ran with Laravel 13.50.0, PHP 8.5.4.
The error is gone:
````text
The log works
````
