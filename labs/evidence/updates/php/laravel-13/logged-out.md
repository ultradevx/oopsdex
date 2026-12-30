# Everybody is logged out after the update

Tested on 2026-12-30 with Laravel 12.78.0, Laravel 13.50.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The code of the project
````sh
php artisan tinker --execute 'App\Models\User::factory()->create(["name" => "Ada"]);'
write routes/web.php <<'PHP'
<?php

use App\Models\User;
use Illuminate\Support\Facades\Auth;
use Illuminate\Support\Facades\Route;

Route::get('/login', function () {
    Auth::login(User::first());
    return 'Welcome';
});
Route::get('/me', fn () => Auth::user()?->name ?? 'Nobody is logged in');
PHP
start_laravel
page /login -c browser-cookies.txt
````

## 2. Measure what it does
````sh
start_laravel
page /me -b browser-cookies.txt -w ' (HTTP %{http_code})\n'
````

## 3. The old version

Ran with Laravel 12.78.0, PHP 8.3.6.
````text
Ada (HTTP 200)
````

## 4. The new version in an updated app

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is the same:
````text
Ada (HTTP 200)
````

## 5. The new version in an updated app with the new config files

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is different, and there is no error:
````text
Nobody is logged in (HTTP 200)
````

## 6. The new version in a new app

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is the same:
````text
Ada (HTTP 200)
````

## 7. Steps 1 and 2 of the fix in an updated app with the new config files

> 1. Keep the line with `cookie` from your old file:
>
>    ```php
>    'cookie' => env('SESSION_COOKIE', Str::slug(env('APP_NAME', 'laravel'), '_').'_session'),
>    ```

> 2. Keep the old format for now: `'serialization' => 'php'`

````sh
sed -i "s/Str::slug((string) env('APP_NAME', 'laravel')).'-session'/Str::slug(env('APP_NAME', 'laravel'), '_').'_session'/" config/session.php
sed -i "s/'serialization' => 'json'/'serialization' => 'php'/" config/session.php
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is the one of the old version again:
````text
Ada (HTTP 200)
````
