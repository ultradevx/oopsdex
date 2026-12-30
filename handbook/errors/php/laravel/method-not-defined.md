---
title: Your Laravel model doesn't have this method
match: 'Call to undefined method (?:App\\Models\\[\w\\]+|Illuminate\\Database\\\w+\\Builder)::\w+\(\)'
example:
  - 'Call to undefined method App\Models\User::createToken()'
  - 'BadMethodCallException: Call to undefined method Illuminate\Database\Eloquent\Builder::serch()'
links:
  - https://laravel.com/docs/sanctum#issuing-api-tokens
  - https://laravel.com/docs/eloquent-relationships#defining-relationships
---

## Cause
Your code calls the method in the message, but neither the model nor Laravel's query
builder has one with this name.

## Fix
1. Check the spelling. For a relation like `$user->posts()`, there must be a method
   `posts()` in the model.
2. Some methods come from a trait, and the model must use it. `createToken()` comes from
   Laravel Sanctum. Install it with `php artisan install:api`, and then write in
   `app/Models/User.php`:
   ```php
   use Laravel\Sanctum\HasApiTokens;

   class User extends Authenticatable
   {
       use HasApiTokens;
   }
   ```
   Both lines with `use` are needed. The others, like `Notifiable`, stay there.
3. `assignRole()` works the same way, with `HasRoles` from `spatie/laravel-permission`.
4. For a scope, the method in the model is called `scopeActive()`, and you call it as
   `active()`.
5. If the method is new in Laravel, compare your version with the docs:
   `php artisan --version`
