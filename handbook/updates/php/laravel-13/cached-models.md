---
title: A model from the cache is broken on the second request
old: Laravel 12
new: Laravel 13
hits:
  - a new app
  - an updated app with the new config files
files:
  - '*.php'
match:
  - '(Cache::|cache\(\)->)(store\([^)]*\)->)?(remember|rememberForever|flexible|sear|put|forever|add)\(.*(::all\(|->all\(|->get\(|->first\(|::find\(|->paginate\(|::first\()'
  - '(Cache::|cache\(\)->)(store\([^)]*\)->)?(remember|rememberForever|flexible|sear)\(.*(function\s*\(.*\{|fn\s*\(\)\s*=>)\s*$'
except:
  - '->(toArray|toJson)\('
  - '\)\s*:\s*\??(string|int|bool|float|array)\b'
unsafe:
  - '$products = Cache::remember(''products'', 600, fn () => Product::all());'
  - 'return Cache::rememberForever(''menu'', function () {'
  - 'cache()->put(''user'', User::find(1), 60);'
safe:
  - 'return Cache::rememberForever($key, function () use ($ip): string {'
  - '$products = Cache::remember(''products'', 600, fn () => Product::all()->toArray());'
  - '$n = Cache::remember(''count'', 600, fn () => Product::count());'
  - 'Cache::put(''theme'', ''dark'');'
links:
  - https://laravel.com/docs/13.x/upgrade#cache-serializable_classes-configuration
  - https://laravel.com/docs/13.x/cache
---

## What happens
The first request is right, because the products come from the database. The next one reads them
from the cache, and gets a broken object. If your code only turns it into JSON, the status is still
200 and the log stays empty, but the list is gone. The same happens to one model, and to a date.

If your code does more with the object, you do get an error, like
`The script tried to call a method on an incomplete object`. The first request never shows it.

An updated app keeps its old `config/cache.php`. As long as this file doesn't have
`serializable_classes`, nothing changes.

## Example
```php
Route::get('/products', function () {
    $products = Cache::remember('products', 600, fn () => Product::all());

    return response()->json($products);
});
```

## Fix
1. Put a simple array in the cache, not the models:

   ```php
   $products = Cache::remember('products', 600, fn () => Product::all()->toArray());
   ```

2. The broken entry is still in the cache. Empty the cache once: `php artisan cache:clear`

Keep the setting as it is, because it protects your app. If you really need an object in the cache,
add only its class to `serializable_classes`.

## Why it changed
Somebody who can write into your cache could put a dangerous PHP object there. When Laravel reads
it, this object can run code. So the new `config/cache.php` has `'serializable_classes' => false`,
and Laravel no longer makes objects from the cache.
