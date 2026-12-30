# Laravel didn't get a valid CSRF token

Tested on 2026-12-30 with Laravel 13.50.0, PHP 8.5.4.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write resources/views/order.blade.php <<'E'
<form method="POST" action="/orders">
  <input name="shoes" value="2">
</form>
E
write routes/web.php <<'E'
<?php
use Illuminate\Support\Facades\Route;

Route::view('/', 'order');
Route::post('/orders', fn () => 'Order saved');
E
````

## 2. Run the app
````sh
start_laravel
# Open the form and send it, with the token if the form has one.
token=$(page / -c cookies.txt | sed -n 's/.*name="_token" value="\([^"]*\)".*/\1/p')
page /orders -b cookies.txt -H 'Accept: application/json' -d "_token=$token" -d shoes=2 | shows 'Order saved'
````

It fails with the real error:
````text
{
    "message": "CSRF token mismatch.",
    "exception": "Symfony\\Component\\HttpKernel\\Exception\\HttpException",
    "file": "/app/vendor/laravel/framework/src/Illuminate/Foundation/Exceptions/Handler.php",
    "line": 757,
    "trace": [
        {
            "file": "/app/vendor/laravel/framework/src/Illuminate/Foundation/Exceptions/Handler.php",
            "line": 701,
            "function": "prepareException",
            "class": "Illuminate\\Foundation\\Exceptions\\Handler",
            "type": "->"
        },
… (282 more lines) …
            "line": 20,
            "function": "handleRequest",
            "class": "Illuminate\\Foundation\\Application",
            "type": "->"
        },
        {
            "file": "/app/vendor/laravel/framework/src/Illuminate/Foundation/resources/server.php",
            "line": 23,
            "function": "require_once"
        }
    ]
}
````

## 3. What Oopsdex says
````text
❌ Laravel didn't get a valid CSRF token
   CSRF token mismatch.",
````

## 4. Step 1 of the fix

> 1. Put the token in every form that isn't `GET`:
>    ```blade
>    <form method="POST" action="/orders">
>        @csrf
>    ```
>    Laravel 13 also accepts a form without it if the browser says that it comes from
>    the same website. Browsers say so only with `https://` or on `localhost`.

````sh
sed -i 's/^<form.*/&\n  @csrf/' resources/views/order.blade.php
# Laravel can miss a change that comes less than a second after the last one.
php artisan view:clear
````

Ran with Laravel 13.50.0, PHP 8.5.4.
The error is gone:
````text
Order saved
````

## 5. Step 4 of the fix

> 4. If another program sends the request, like a payment service, it can't have a
>    token. Leave out only that address, in `bootstrap/app.php`:
>    ```php
>    $middleware->validateCsrfTokens(except: ['stripe/webhook']);
>    ```

````sh
# Here the program that sends the request is curl. It can't have a token.
sed -i "s#^ *->withMiddleware(function .*#&\n        \$middleware->validateCsrfTokens(except: ['orders']);#" bootstrap/app.php
````

Ran with Laravel 13.50.0, PHP 8.5.4.
The error is gone:
````text
Order saved
````
