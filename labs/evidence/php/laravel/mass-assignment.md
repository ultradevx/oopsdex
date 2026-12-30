# Laravel blocked filling a model field

Tested on 2026-12-30 with Laravel 13.50.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
php artisan make:model Post --migration
sed -i "s/^ *\$table->id();/&\n            \$table->string('title');/" database/migrations/*_create_posts_table.php
php artisan migrate --force
write routes/web.php <<'E'
<?php
use App\Models\Post;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Route;

Route::get('/new', fn (Request $request) => Post::create($request->all()));
E
````

## 2. Run the app
````sh
visit '/new?title=Hello'
shows '"title":"Hello"' < page.html
````

It fails with the real error:
````text
GET /new?title=Hello: HTTP 500
[2026-12-30 18:35:10] local.ERROR: Add [title] to fillable property to allow mass assignment on [App\Models\Post]. {"exception":"[object] (Illuminate\\Database\\Eloquent\\MassAssignmentException(code: 0): Add [title] to 
[stacktrace]
#0 /app/vendor/laravel/framework/src/Illuminate/Database/Eloquent/Model.php(856): Illuminate\\Database\\Eloquent\\Model->fill()
#1 /app/vendor/laravel/framework/src/Illuminate/Database/Eloquent/Builder.php(1829): Illuminate\\Database\\Eloquent\\Model->newInstance()
#2 /app/vendor/laravel/framework/src/Illuminate/Database/Eloquent/Builder.php(1285): Illuminate\\Database\\Eloquent\\Builder->newModelInstance()
````

## 3. What Oopsdex says
````text
❌ Laravel blocked filling a model field
   to fillable property to allow mass assignment on [App\Models\Post]. {"exception":"[object] (Illuminate\\Database\\Eloquent\\MassAssignmentException(code: 0): Ad…
````

## 4. Steps 1 and 2 of the fix

> 1. Add the field to the model:
>    `protected $fillable = ['title', 'body'];`

> 2. Pass only checked input to it: `Post::create($request->validated());`

````sh
sed -i "s/^{\$/{\n    protected \$fillable = ['title'];\n/" app/Models/Post.php
# A form request has the rules, and validated() gives only the fields that have one.
php artisan make:request PostRequest
sed -i "s/return false;/return true;/; s#^ *//\$#            'title' => ['required', 'max:200'],#" app/Http/Requests/PostRequest.php
sed -i 's/Illuminate\\Http\\Request;/App\\Http\\Requests\\PostRequest;/; s/fn (Request /fn (PostRequest /; s/->all()/->validated()/' routes/web.php
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The error is gone:
````text
GET /new?title=Hello: HTTP 201
{"title":"Hello","updated_at":"2026-12-30T18:35:07.000000Z","created_at":"2026-12-30T18:35:07.000000Z","id":1}
````

## 5. Step 1 of the fix

> 1. Add the field to the model:
>    `protected $fillable = ['title', 'body'];`

````sh
sed -i "s/^{\$/{\n    protected \$fillable = ['title'];\n/" app/Models/Post.php
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The error is gone:
````text
GET /new?title=Hello: HTTP 201
{"title":"Hello","updated_at":"2026-12-30T18:35:10.000000Z","created_at":"2026-12-30T18:35:10.000000Z","id":1}
````
