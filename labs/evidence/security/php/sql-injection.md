# A variable is put directly into an SQL query

Tested on 2026-12-30 with Laravel 13.50.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
add_users
write routes/web.php <<'E'
<?php
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Route;

Route::get('/users', function () {
    $name = request('name');
    return DB::select("select name, email from users where name = '$name'");
});
E
````

## 2. Attack it
````sh
start_laravel
# Search for: x' or '1'='1
page "/users?name=x'+or+'1'='1" | shows secret-boss@example.com
````

The attack works:
````text
[{"name":"Ana","email":"ana@example.com"},{"name":"Boss","email":"secret-boss@example.com"}]
````

## 3. What Oopsdex finds
````text
routes/web.php:7
  return DB::select("select name, email from users where name = '$name'");
````

## 4. Step 1 of the fix

> 1. In Laravel, let the query builder add the value: `->where('name', $name)`

````sh
sed -i "s/DB::select(.*/DB::table('users')->where('name', \$name)->get(['name', 'email']);/" routes/web.php
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
[]
````

## 5. Step 2 of the fix

> 2. In raw SQL, write `?` and pass the value separately:
>    - Laravel: `->whereRaw('price > ?', [$price])`
>    - PDO: `$pdo->prepare('... WHERE name = ?')->execute([$name])`

````sh
sed -i "s/DB::select(.*/DB::table('users')->whereRaw('name = ?', [\$name])->get(['name', 'email']);/" routes/web.php
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
[]
````
