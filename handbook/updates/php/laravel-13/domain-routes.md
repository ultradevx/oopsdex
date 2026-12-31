---
title: A route for a subdomain takes the place of another page
old: Laravel 12
new: Laravel 13
hits:
  - an updated app
  - an updated app with the new config files
  - a new app
files:
  - '*.php'
match:
  - 'Route::(.*->)?domain\('
except:
  - '->fallback\('
unsafe:
  - 'Route::domain(''{shop}.example.com'')'
  - 'Route::middleware(''web'')->domain(''{shop}.example.com'')->group(function () {'
safe:
  - 'Route::domain(''{shop}.example.com'')->get(''/{page}'', ShopController::class)->fallback();'
  - '$url->domain(''example.com'');'
links: https://laravel.com/docs/13.x/upgrade#domain-route-registration-precedence
---

## What happens
Your app has a normal route, and below it a route with `Route::domain()` that fits the same address.
Laravel 12 used the one that came first in the file. Laravel 13 always tries the routes with a
domain first. In the example, `www.example.com/login` was the login page. Now it is a page of a shop
with the name "www".

Nothing changes if your routes with a domain are already at the top of the file, or if no address
fits both routes.

## Example
```php
Route::get('/login', fn () => 'The login page');

Route::domain('{shop}.example.com')
    ->get('/{page}', fn ($shop, $page) => "The page $page of the shop $shop");
```

## Fix
1. Tell Laravel to try the route that fits everything last, with `->fallback()`:

   ```php
   Route::domain('{shop}.example.com')
       ->get('/{page}', fn ($shop, $page) => "The page $page of the shop $shop")
       ->fallback();
   ```

You can see all your routes with their domains with `php artisan route:list`.

## Why it changed
A route for all subdomains should work the same, no matter where it is in the file.
