# Laravel can't find a database table

Tested on 2026-12-30 with Laravel 13.50.0, PHP 8.5.4, MySQL 8.4.13.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# MariaDB, or MySQL if this computer has no MariaDB
start_mysql
use_mysql right-password
# The database of an older website. It has one post, in a table with another name.
mysql --no-defaults -h 127.0.0.1 -P $((PORT + 1)) -u shop -pright-password shop \
  -e "CREATE TABLE blog_posts (id INT PRIMARY KEY); INSERT INTO blog_posts VALUES (1)"
php artisan make:model Post --migration
write routes/web.php <<'E'
<?php
use App\Models\Post;
use Illuminate\Support\Facades\Route;

Route::get('/', fn () => 'Posts: '.Post::count());
E
````

## 2. Run the app
````sh
visit /
cat page.html
````

It fails with the real error:
````text
GET /: HTTP 500
[2026-12-30 22:24:56] local.ERROR: SQLSTATE[42S02]: Base table or view not found: 1146 Table 'shop.posts' doesn't exist (Connection: mysql, Host: 127.0.0.1, Port: 25645, Database: shop, SQL: select count(*) as `aggregate
[stacktrace]
#0 /app/vendor/laravel/framework/src/Illuminate/Database/Connection.php(819): Illuminate\\Database\\Connection->runQueryCallback()
#1 /app/vendor/laravel/framework/src/Illuminate/Database/Connection.php(441): Illuminate\\Database\\Connection->run()
#2 /app/vendor/laravel/framework/src/Illuminate/Database/Query/Builder.php(3687): Illuminate\\Database\\Connection->select()
````

## 3. What Oopsdex says
````text
❌ Laravel can't find a database table
   SQLSTATE[42S02]: Base table or view not found: 1146 Table 'shop.posts' doesn't exist (Connection: mysql, Host: 127.0.0.1, Port: 25645, Database: shop, SQL: sele…
````

## 4. Step 1 of the fix

> 1. Create the missing tables: `php artisan migrate`
>    Don't use `migrate:fresh` on data that you need: it deletes all tables first.

````sh
php artisan migrate --no-interaction
````

Ran with Laravel 13.50.0, PHP 8.5.4, MySQL 8.4.13.
The error is gone:
````text
GET /: HTTP 200
Posts: 0
````

## 5. Step 3 of the fix

> 3. If the table has another name, tell the model. Laravel expects the plural, so
>    `Post` uses `posts`:
>    ```php
>    protected $table = 'blog_posts';
>    ```

````sh
sed -i "s/^{\$/{\n    protected \$table = 'blog_posts';\n/" app/Models/Post.php
````

Ran with Laravel 13.50.0, PHP 8.5.4, MySQL 8.4.13.
The error is gone:
````text
GET /: HTTP 200
Posts: 1
````
