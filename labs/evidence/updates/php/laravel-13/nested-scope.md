# Deleted or hidden rows show up in a list

Tested on 2026-12-30 with Laravel 12.78.0, Laravel 13.50.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The code of the project
````sh
php artisan make:model Post --migration
sed -i "s/\$table->timestamps();/\$table->string('title'); \$table->softDeletes();/" database/migrations/*_create_posts_table.php
php artisan migrate --force
write app/Models/Post.php <<'PHP'
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\SoftDeletes;

class Post extends Model
{
    use SoftDeletes;
}
PHP
write routes/web.php <<'PHP'
<?php

use App\Models\Post;
use Illuminate\Support\Facades\Route;

Route::get('/posts', function () {
    return Post::where(function ($query) {
        $query->withTrashed()->where('title', 'like', '%Laravel%');
    })->pluck('title');
});
PHP
php artisan tinker --execute 'DB::table("posts")->insert([
  ["title" => "Laravel tips", "deleted_at" => null], ["title" => "Laravel secrets", "deleted_at" => now()]]);'
````

## 2. Measure what it does
````sh
start_laravel
page /posts -w ' (HTTP %{http_code})\n'
````

## 3. The old version

Ran with Laravel 12.78.0, PHP 8.3.6.
````text
["Laravel tips"] (HTTP 200)
````

## 4. The new version in an updated app

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is different, and there is no error:
````text
["Laravel tips","Laravel secrets"] (HTTP 200)
````

## 5. The new version in an updated app with the new config files

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is different, and there is no error:
````text
["Laravel tips","Laravel secrets"] (HTTP 200)
````

## 6. The new version in a new app

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is different, and there is no error:
````text
["Laravel tips","Laravel secrets"] (HTTP 200)
````

## 7. Step 1 of the fix in an updated app

> 1. Remove `withTrashed()` or `withoutGlobalScope()` from the inner function:
>
>    ```php
>    Post::where(function ($query) {
>        $query->where('title', 'like', '%Laravel%');
>    })->pluck('title');
>    ```

````sh
sed -i 's/->withTrashed()//' routes/web.php
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is the one of the old version again:
````text
["Laravel tips"] (HTTP 200)
````

## 8. Step 1 of the fix in an updated app with the new config files

> 1. Remove `withTrashed()` or `withoutGlobalScope()` from the inner function:
>
>    ```php
>    Post::where(function ($query) {
>        $query->where('title', 'like', '%Laravel%');
>    })->pluck('title');
>    ```

````sh
sed -i 's/->withTrashed()//' routes/web.php
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is the one of the old version again:
````text
["Laravel tips"] (HTTP 200)
````

## 9. Step 1 of the fix in a new app

> 1. Remove `withTrashed()` or `withoutGlobalScope()` from the inner function:
>
>    ```php
>    Post::where(function ($query) {
>        $query->where('title', 'like', '%Laravel%');
>    })->pluck('title');
>    ```

````sh
sed -i 's/->withTrashed()//' routes/web.php
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is the one of the old version again:
````text
["Laravel tips"] (HTTP 200)
````
