# A model from the cache is broken on the second request

Tested on 2026-12-30 with Laravel 12.78.0, Laravel 13.50.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The code of the project
````sh
php artisan make:model Product --migration
sed -i "s/\$table->timestamps();/\$table->string('name');/" database/migrations/*_create_products_table.php
php artisan migrate --force
write routes/web.php <<'PHP'
<?php

use App\Models\Product;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Route;

DB::table('products')->insertOrIgnore(['id' => 1, 'name' => 'Shirt']);

Route::get('/products', function () {
    $products = Cache::remember('products', 600, fn () => Product::all());

    return response()->json($products);
});
PHP
````

## 2. Measure what it does
````sh
start_laravel
echo "First request:  $(page /products -w ' (HTTP %{http_code})')"
echo "Second request: $(page /products -w ' (HTTP %{http_code})')"
````

## 3. The old version

Ran with Laravel 12.78.0, PHP 8.3.6.
````text
First request:  [{"id":1,"name":"Shirt"}] (HTTP 200)
Second request: [{"id":1,"name":"Shirt"}] (HTTP 200)
````

## 4. The new version in an updated app

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is the same:
````text
First request:  [{"id":1,"name":"Shirt"}] (HTTP 200)
Second request: [{"id":1,"name":"Shirt"}] (HTTP 200)
````

## 5. The new version in an updated app with the new config files

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is different, and there is no error:
````text
First request:  [{"id":1,"name":"Shirt"}] (HTTP 200)
Second request: {"__PHP_Incomplete_Class_Name":"Illuminate\\Database\\Eloquent\\Collection"} (HTTP 200)
````

## 6. The new version in a new app

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is different, and there is no error:
````text
First request:  [{"id":1,"name":"Shirt"}] (HTTP 200)
Second request: {"__PHP_Incomplete_Class_Name":"Illuminate\\Database\\Eloquent\\Collection"} (HTTP 200)
````

## 7. Steps 1 and 2 of the fix in an updated app with the new config files

> 1. Put a simple array in the cache, not the models:
>
>    ```php
>    $products = Cache::remember('products', 600, fn () => Product::all()->toArray());
>    ```

> 2. The broken entry is still in the cache. Empty the cache once: `php artisan cache:clear`

````sh
# As on a real site: the list that Laravel can't read anymore is already in the cache.
measure
sed -i 's/Product::all()/Product::all()->toArray()/' routes/web.php
php artisan cache:clear
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is the one of the old version again:
````text
First request:  [{"id":1,"name":"Shirt"}] (HTTP 200)
Second request: [{"id":1,"name":"Shirt"}] (HTTP 200)
````

## 8. Steps 1 and 2 of the fix in a new app

> 1. Put a simple array in the cache, not the models:
>
>    ```php
>    $products = Cache::remember('products', 600, fn () => Product::all()->toArray());
>    ```

> 2. The broken entry is still in the cache. Empty the cache once: `php artisan cache:clear`

````sh
# As on a real site: the list that Laravel can't read anymore is already in the cache.
measure
sed -i 's/Product::all()/Product::all()->toArray()/' routes/web.php
php artisan cache:clear
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is the one of the old version again:
````text
First request:  [{"id":1,"name":"Shirt"}] (HTTP 200)
Second request: [{"id":1,"name":"Shirt"}] (HTTP 200)
````
