# PHP sends people to an address from the request

Tested on 2026-12-30 with Laravel 13.50.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
# Only members may open /orders. The others go to the login first, and then back.
write routes/web.php <<'E'
<?php
Route::get('/orders', fn () => 'Your orders')->middleware('auth');
Route::get('/login', function () {
    Auth::login(App\Models\User::first());
    return redirect(request('next'));
})->name('login');
E
sed -i "s#^ *->withMiddleware(function .*#&\n        \$middleware->redirectGuestsTo('/login?next=/orders');#" bootstrap/app.php
php artisan db:seed --force
````

## 2. Attack it
````sh
start_laravel
page '/login?next=https://evil.example/login' -o page.html -w '%{redirect_url}' | shows evil.example
````

The attack works:
````text
https://evil.example/login
````

## 3. What Oopsdex finds
````text
routes/web.php:5
  return redirect(request('next'));
````

## 4. Step 1 of the fix

> 1. After a login in Laravel, let Laravel remember the page:
>    `return redirect()->intended('/dashboard');`

````sh
sed -i "s#return redirect(.*#return redirect()->intended('/dashboard');#" routes/web.php
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
http://127.0.0.1:25602/dashboard
````

## 5. Step 2 of the fix

> 2. If the address must come from the request, allow only the pages you know:
>    ```php
>    $pages = ['orders' => '/orders', 'profile' => '/profile'];
>    return redirect($pages[$request->input('next')] ?? '/');
>    ```

````sh
# Only the pages that we know.
sed -i "s#return redirect(.*#\$pages = ['/orders' => '/orders', '/profile' => '/profile'];\n      return redirect(\$pages[request('next')] ?? '/');#" routes/web.php
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
http://127.0.0.1:25602/
````
