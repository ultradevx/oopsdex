# PHP can't find a class that the code uses

Tested on 2026-12-30 with Laravel 13.50.0, PHP 8.5.4.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
php artisan make:model Post --migration
php artisan migrate --force
write app/Http/Controllers/PostController.php <<'E'
<?php
namespace App\Http\Controllers;

class PostController extends Controller
{
    public function index() { return 'Posts: '.Post::count(); }
}
E
write routes/web.php <<'E'
<?php
use App\Http\Controllers\PostController;
use Illuminate\Support\Facades\Route;

Route::get('/', [PostController::class, 'index']);
E
````

## 2. Run the app
````sh
visit /
````

It fails with the real error:
````text
GET /: HTTP 500
[2026-12-30 22:22:10] local.ERROR: Class "App\Http\Controllers\Post" not found {"exception":"[object] (Error(code: 0): Class \"App\\Http\\Controllers\\Post\" not found at /app/app/Http/Controllers/PostController.php:6)
[stacktrace]
#0 /app/vendor/laravel/framework/src/Illuminate/Routing/ControllerDispatcher.php(43): App\\Http\\Controllers\\PostController->index()
#1 /app/vendor/laravel/framework/src/Illuminate/Routing/Route.php(283): Illuminate\\Routing\\ControllerDispatcher->dispatch()
#2 /app/vendor/laravel/framework/src/Illuminate/Routing/Route.php(223): Illuminate\\Routing\\Route->runController()
````

## 3. What Oopsdex says
````text
❌ PHP can't find a class that the code uses
   Class "App\Http\Controllers\Post" not found {"exception":"[object] (Error(code: 0): Class \"App\\Http\\Controllers\\Post\" not found at /app/app/Http/Controller…
````

## 4. Step 1 of the fix

> 1. If the error shows the wrong namespace, like `App\Http\Controllers\Post` for a
>    model, import the class at the top of the file that uses it:
>    ```php
>    use App\Models\Post;
>    ```

````sh
sed -i 's/^namespace .*;$/&\n\nuse App\\Models\\Post;/' app/Http/Controllers/PostController.php
````

Ran with Laravel 13.50.0, PHP 8.5.4.
The error is gone:
````text
GET /: HTTP 200
````
