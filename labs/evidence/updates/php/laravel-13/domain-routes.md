# A route for a subdomain takes the place of another page

Tested on 2026-12-30 with Laravel 12.78.0, Laravel 13.50.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The code of the project
````sh
write routes/web.php <<'PHP'
<?php

use Illuminate\Support\Facades\Route;

Route::get('/login', fn () => 'The login page');

Route::domain('{shop}.example.com')
    ->get('/{page}', fn ($shop, $page) => "The page $page of the shop $shop");
PHP
````

## 2. Measure what it does
````sh
start_laravel
for path in login about; do
  echo "www.example.com/$path: $(page "/$path" -H 'Host: www.example.com' -w ' (HTTP %{http_code})')"
done
````

## 3. The old version

Ran with Laravel 12.78.0, PHP 8.3.6.
````text
www.example.com/login: The login page (HTTP 200)
www.example.com/about: The page about of the shop www (HTTP 200)
````

## 4. The new version in an updated app

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is different, and there is no error:
````text
www.example.com/login: The page login of the shop www (HTTP 200)
www.example.com/about: The page about of the shop www (HTTP 200)
````

## 5. The new version in an updated app with the new config files

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is different, and there is no error:
````text
www.example.com/login: The page login of the shop www (HTTP 200)
www.example.com/about: The page about of the shop www (HTTP 200)
````

## 6. The new version in a new app

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is different, and there is no error:
````text
www.example.com/login: The page login of the shop www (HTTP 200)
www.example.com/about: The page about of the shop www (HTTP 200)
````

## 7. Step 1 of the fix in an updated app

> 1. Tell Laravel to try the route that fits everything last, with `->fallback()`:
>
>    ```php
>    Route::domain('{shop}.example.com')
>        ->get('/{page}', fn ($shop, $page) => "The page $page of the shop $shop")
>        ->fallback();
>    ```

````sh
sed -i 's/of the shop $shop");/of the shop $shop")\n    ->fallback();/' routes/web.php
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is the one of the old version again:
````text
www.example.com/login: The login page (HTTP 200)
www.example.com/about: The page about of the shop www (HTTP 200)
````

## 8. Step 1 of the fix in an updated app with the new config files

> 1. Tell Laravel to try the route that fits everything last, with `->fallback()`:
>
>    ```php
>    Route::domain('{shop}.example.com')
>        ->get('/{page}', fn ($shop, $page) => "The page $page of the shop $shop")
>        ->fallback();
>    ```

````sh
sed -i 's/of the shop $shop");/of the shop $shop")\n    ->fallback();/' routes/web.php
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is the one of the old version again:
````text
www.example.com/login: The login page (HTTP 200)
www.example.com/about: The page about of the shop www (HTTP 200)
````

## 9. Step 1 of the fix in a new app

> 1. Tell Laravel to try the route that fits everything last, with `->fallback()`:
>
>    ```php
>    Route::domain('{shop}.example.com')
>        ->get('/{page}', fn ($shop, $page) => "The page $page of the shop $shop")
>        ->fallback();
>    ```

````sh
sed -i 's/of the shop $shop");/of the shop $shop")\n    ->fallback();/' routes/web.php
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is the one of the old version again:
````text
www.example.com/login: The login page (HTTP 200)
www.example.com/about: The page about of the shop www (HTTP 200)
````
