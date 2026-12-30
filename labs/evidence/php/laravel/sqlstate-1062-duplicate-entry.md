# The database already has a row with this value

Tested on 2026-12-30 with Laravel 13.50.0, PHP 8.5.4, MySQL 8.4.13.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# MariaDB, or MySQL if this computer has no MariaDB
start_mysql
use_mysql right-password
php artisan migrate --force
write routes/web.php <<'E'
<?php
use App\Models\User;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Route;

Route::get('/join', function (Request $request) {
    return User::create(['email' => $request->email, 'name' => 'Ana', 'password' => 'secret']);
});
E
# Ana joins. Then she sends the form again.
start_laravel
page '/join?email=ana@example.com' | shows '"id":1'
````

## 2. Run the app
````sh
rm -f storage/logs/laravel.log
start_laravel
code=$(page '/join?email=ana@example.com' -H 'Accept: application/json' -o page.html -w '%{http_code}')
echo "GET /join: HTTP $code"
if [ "$code" -ge 500 ]; then head -5 storage/logs/laravel.log; return 1; fi
# She gets a message, or the user that she has already.
grep -E 'already been taken|"id":1[,}]' page.html
````

It fails with the real error:
````text
GET /join: HTTP 500
[2026-12-30 22:24:40] local.ERROR: SQLSTATE[23000]: Integrity constraint violation: 1062 Duplicate entry 'ana@example.com' for key 'users.users_email_unique' (Connection: mysql, Host: 127.0.0.1, Port: 25639, Database: sh
[stacktrace]
#0 /app/vendor/laravel/framework/src/Illuminate/Database/Connection.php(819): Illuminate\\Database\\Connection->runQueryCallback()
#1 /app/vendor/laravel/framework/src/Illuminate/Database/MySqlConnection.php(47): Illuminate\\Database\\Connection->run()
#2 /app/vendor/laravel/framework/src/Illuminate/Database/Query/Processors/MySqlProcessor.php(34): Illuminate\\Database\\MySqlConnection->insert()
````

## 3. What Oopsdex says
````text
❌ The database already has a row with this value
   SQLSTATE[23000]: Integrity constraint violation: 1062 Duplicate entry 'ana@example.com' for key 'users.users_email_unique' (Connection: mysql, Host: 127.0.0.1, …
````

## 4. Step 1 of the fix

> 1. For a form, check it first. Then the user gets a message instead of an error:
>    ```php
>    $request->validate(['email' => ['required', 'email', 'unique:users']]);
>    ```
>    When you change an existing user, leave out their own row:
>    `Rule::unique('users')->ignore($user)`

````sh
sed -i "s/^ *return User::create/      \$request->validate(['email' => ['required', 'email', 'unique:users']]);\n&/" routes/web.php
````

Ran with Laravel 13.50.0, PHP 8.5.4, MySQL 8.4.13.
The error is gone:
````text
GET /join: HTTP 422
{"message":"The email has already been taken.","errors":{"email":["The email has already been taken."]}}
````

## 5. Step 2 of the fix

> 2. If the row may exist already, for example in a seeder, use it instead of making a
>    new one:
>    ```php
>    User::firstOrCreate(['email' => $email], ['name' => $name, 'password' => $password]);
>    ```
>    `updateOrCreate` also changes the row that exists.

````sh
sed -i "s/User::create(\['email' => \$request->email, /User::firstOrCreate(['email' => \$request->email], [/" routes/web.php
````

Ran with Laravel 13.50.0, PHP 8.5.4, MySQL 8.4.13.
The error is gone:
````text
GET /join: HTTP 200
{"id":1,"name":"Ana","email":"ana@example.com","email_verified_at":null,"created_at":"2026-12-30T22:24:35.000000Z","updated_at":"2026-12-30T22:24:35.000000Z"}
````

## 6. Step 3 of the fix

> 3. Two requests at the same moment can both pass the check. If that matters, catch
>    `Illuminate\Database\UniqueConstraintViolationException`.

````sh
sed -i 's/^ *return User::create.*/      try {\n    &\n      } catch (Illuminate\\Database\\UniqueConstraintViolationException) {\n          abort(409, "This email has already been taken.");\n      }/' routes/web.php
````

Ran with Laravel 13.50.0, PHP 8.5.4, MySQL 8.4.13.
The error is gone:
````text
GET /join: HTTP 409
    "message": "This email has already been taken.",
````
