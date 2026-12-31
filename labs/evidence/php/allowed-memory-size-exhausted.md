# PHP used all the memory it is allowed

Tested on 2026-12-30 with Laravel 13.50.0, PHP 8.5.4.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
php artisan make:model Order --migration
php artisan migrate --force
php artisan tinker --execute='foreach (range(1, 100) as $i) DB::table("orders")->insert(array_fill(0, 500, ["created_at" => now()]));'
write routes/console.php <<'E'
<?php
use App\Models\Order;
use Illuminate\Support\Facades\Artisan;

Artisan::command('orders:count', function () {
    $count = 0;
    foreach (Order::all() as $order) $count++;
    $this->info("$count orders");
});
E
echo 'memory_limit = 64M' > php.ini
echo 'php artisan orders:count' > count.sh
````

## 2. Run the app
````sh
# PHPRC says where php.ini is.
PHPRC=$PWD sh count.sh | shows '50000 orders'
````

It fails with the real error:
````text
   Symfony\Component\ErrorHandler\Error\FatalError 
  Allowed memory size of 67108864 bytes exhausted (tried to allocate 2097152 bytes)
  at vendor/laravel/framework/src/Illuminate/Database/Eloquent/Model.php:844
    840▕     {
    841▕         // This method just provides a convenient way for us to generate fresh model
    842▕         // instances of this current model. It is particularly useful during the
    843▕         // hydration of new objects via the Eloquent query builder instances.
  ➜ 844▕         $model = new static;
    845▕ 
    846▕         $model->exists = $exists;
    847▕ 
    848▕         $model->setConnection(
   Whoops\Exception\ErrorException 
… (2 more lines) …
    840▕     {
    841▕         // This method just provides a convenient way for us to generate fresh model
    842▕         // instances of this current model. It is particularly useful during the
    843▕         // hydration of new objects via the Eloquent query builder instances.
  ➜ 844▕         $model = new static;
    845▕ 
    846▕         $model->exists = $exists;
    847▕ 
    848▕         $model->setConnection(
      +1 vendor frames
  2   [internal]:0
      Whoops\Run::handleShutdown()
````

## 3. What Oopsdex says
````text
❌ PHP used all the memory it is allowed
   Allowed memory size of 67108864 bytes exhausted (tried to allocate 2097152 bytes)
````

## 4. Step 1 of the fix

> 1. Look at the file and line in the error, and load less at a time. In
>    Laravel, use `Model::lazy()` or `chunk()` instead of `all()`.

````sh
sed -i 's/Order::all()/Order::lazy()/' routes/console.php
````

Ran with Laravel 13.50.0, PHP 8.5.4.
The error is gone:
````text
50000 orders
````

## 5. Step 2 of the fix

> 2. For a single command, raise the limit just for that run:
>    `php -d memory_limit=512M script.php`

````sh
echo 'php -d memory_limit=512M artisan orders:count' > count.sh
````

Ran with Laravel 13.50.0, PHP 8.5.4.
The error is gone:
````text
50000 orders
````

## 6. Step 3 of the fix

> 3. If the script really needs more, raise `memory_limit` in `php.ini` and
>    restart PHP.

````sh
# Each command starts PHP again, so the new limit counts at once.
sed -i 's/memory_limit = .*/memory_limit = 512M/' php.ini
````

Ran with Laravel 13.50.0, PHP 8.5.4.
The error is gone:
````text
50000 orders
````
