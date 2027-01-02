---
title: Everybody is logged out after the update
old: Laravel 12
new: Laravel 13
hits: an updated app with the new config files
files:
  - 'config/session.php'
match:
  - '[''"]cookie[''"]\s*=>.*[_-]session[''"]'
unsafe:
  - '''cookie'' => env(''SESSION_COOKIE'', Str::slug(env(''APP_NAME'', ''laravel''), ''_'').''_session''),'
  - '''cookie'' => env(''SESSION_COOKIE'', Str::slug((string) env(''APP_NAME'', ''laravel'')).''-session''),'
safe:
  - '''driver'' => env(''SESSION_DRIVER'', ''database''),'
  - '''cookie'' => ''my_shop'','
links:
  - https://laravel.com/docs/13.x/upgrade#session-serialization-configuration
  - https://laravel.com/docs/13.x/upgrade#cache-prefixes-and-session-cookie-names
---

## What happens
You copy the new `config/session.php` into your old project. Then every visitor is logged out, and
loses what was in the session, like a shopping cart. They can log in again.

The new file has two differences, and each one alone is enough:

- The cookie has another name. Projects that began with Laravel 12.0 have `laravel_session`, and
  the new name is `laravel-session`. The first part is your `APP_NAME`.
- Laravel saves the session as JSON now, so it can't read the old sessions.

With your old `config/session.php`, everybody stays logged in.

## Example
```php
// config/session.php of a project that began with Laravel 12.0
'cookie' => env('SESSION_COOKIE', Str::slug(env('APP_NAME', 'laravel'), '_').'_session'),

// the new file
'cookie' => env('SESSION_COOKIE', Str::slug((string) env('APP_NAME', 'laravel')).'-session'),
'serialization' => 'json',
```

## Fix
1. Keep the line with `cookie` from your old file:

   ```php
   'cookie' => env('SESSION_COOKIE', Str::slug(env('APP_NAME', 'laravel'), '_').'_session'),
   ```

2. Keep the old format for now: `'serialization' => 'php'`

JSON is safer. If your app keeps no PHP objects in the session, change to `json` at a quiet time,
and tell your users that they have to log in again.

## Why it changed
Somebody who knows your `APP_KEY` could put a dangerous PHP object into a session. When Laravel reads
it, this object can run code. JSON can't have PHP objects in it.
