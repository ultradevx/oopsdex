# A named route doesn't exist

Tested on 2026-12-30 with Laravel 13.50.0, PHP 8.5.4.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# Only members may open this page. The others go to a route called "login".
write routes/web.php <<'E'
<?php
use Illuminate\Support\Facades\Route;

Route::get('/orders', fn () => 'Your orders')->middleware('auth');
Route::get('/login', fn () => 'Login page');
E
echo 'User-Agent: shop-app' > headers.txt
````

## 2. Run the app
````sh
# We aren't logged in, so the right answer is the login page, or 401 for an app.
rm -f storage/logs/laravel.log
start_laravel
page /orders -H @headers.txt -L -o page.html -w '%{http_code} %{url_effective}\n' | tee answer.txt
if ! grep -qE '^200 .*/login$|^401 ' answer.txt; then head -5 storage/logs/laravel.log; return 1; fi
````

It fails with the real error:
````text
500 http://127.0.0.1:25618/orders
[2026-12-30 22:23:34] local.ERROR: Route [login] not defined. {"exception":"[object] (Symfony\\Component\\Routing\\Exception\\RouteNotFoundException(code: 0): Route [login] not defined. at /app/vendor/laravel/framework/s
[stacktrace]
#0 /app/vendor/laravel/framework/src/Illuminate/Foundation/helpers.php(870): Illuminate\\Routing\\UrlGenerator->route()
#1 /app/vendor/laravel/framework/src/Illuminate/Foundation/Configuration/ApplicationBuilder.php(242): route()
#2 /app/vendor/laravel/framework/src/Illuminate/Auth/Middleware/Authenticate.php(113): Illuminate\\Foundation\\Configuration\\ApplicationBuilder->{closure:{closure:Illuminate\\Foundation\\Configuration\\ApplicationBuilde
````

## 3. What Oopsdex says
````text
❌ A named route doesn't exist
   Route [login] not defined. {"exception":"[object] (Symfony\\Component\\Routing\\Exception\\RouteNotFoundException(code: 0): Route [login] not defined. at /app/v…
````

## 4. Step 2 of the fix

> 2. Add the name to the route:
>    `Route::get('/login', ...)->name('login');`

````sh
sed -i "s/'Login page');/'Login page')->name('login');/" routes/web.php
````

Ran with Laravel 13.50.0, PHP 8.5.4.
The error is gone:
````text
200 http://127.0.0.1:25618/login
````

## 5. Step 3 of the fix

> 3. For an API, send the header `Accept: application/json` with the request.
>    Laravel then answers 401 instead of redirecting.

````sh
echo 'Accept: application/json' >> headers.txt
````

Ran with Laravel 13.50.0, PHP 8.5.4.
The error is gone:
````text
401 http://127.0.0.1:25618/orders
````
