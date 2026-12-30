# Laravel can't find a class it needs to create

Tested on 2026-12-30 with Laravel 13.50.0, PHP 8.5.4.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
php artisan make:controller PostController
sed -i 's/^}$/    public function index() { return "All posts"; }\n}/' app/Http/Controllers/PostController.php
write routes/web.php <<'E'
<?php
use Illuminate\Support\Facades\Route;

Route::get('/', 'PostController@index');
E
````

## 2. Run the app
````sh
visit /
````

It fails with the real error:
````text
GET /: HTTP 500
[2026-12-30 22:25:00] local.ERROR: Target class [PostController] does not exist. {"exception":"[object] (Illuminate\\Contracts\\Container\\BindingResolutionException(code: 0): Target class [PostController] does not exist
[stacktrace]
#0 /app/vendor/laravel/framework/src/Illuminate/Container/Container.php(1196): Illuminate\\Container\\Container->reflectBuildable()
#1 /app/vendor/laravel/framework/src/Illuminate/Container/Container.php(975): Illuminate\\Container\\Container->build()
#2 /app/vendor/laravel/framework/src/Illuminate/Foundation/Application.php(1085): Illuminate\\Container\\Container->resolve()
````

## 3. What Oopsdex says
````text
❌ Laravel can't find a class it needs to create
   Target class [PostController] does not exist. {"exception":"[object] (Illuminate\\Contracts\\Container\\BindingResolutionException(code: 0): Target class [PostC…
````

## 4. Step 1 of the fix

> 1. In route files, import the controller and use its class name, not a string:
>    ```php
>    use App\Http\Controllers\PostController;
>
>    Route::get('/posts', [PostController::class, 'index']);
>    ```

````sh
write routes/web.php <<'E'
<?php
use App\Http\Controllers\PostController;
use Illuminate\Support\Facades\Route;

Route::get('/', [PostController::class, 'index']);
E
````

Ran with Laravel 13.50.0, PHP 8.5.4.
The error is gone:
````text
GET /: HTTP 200
````
