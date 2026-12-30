# A PHP variable is put into a system command

Tested on 2026-12-30 with Laravel 13.50.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
write routes/web.php <<'E'
<?php
use Illuminate\Support\Facades\Process;

Route::get('/size', function () {
    $file = request('file');
    return shell_exec("wc -c $file");
});
E
````

## 2. Attack it
````sh
start_laravel
# Ask for: robots.txt; cat ../.env
page '/size?file=robots.txt;+cat+../.env' | grep -m1 APP_KEY | sed 's/base64:.*/(the secret key)/' | shows APP_KEY
````

The attack works:
````text
APP_KEY=(the secret key)
````

## 3. What Oopsdex finds
````text
routes/web.php:6
  return shell_exec("wc -c $file");
````

## 4. Step 1 of the fix

> 1. Look for a PHP function or package that does the job without a command.

````sh
# PHP can tell the size without a command.
sed -i 's/return shell_exec(.*/return filesize($file)." $file";/' routes/web.php
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
````

## 5. Step 2 of the fix

> 2. In Laravel, pass the parts as a list. No shell reads them then:
>    `Process::run(['convert', $file, 'out.png']);`

````sh
sed -i "s/shell_exec(.*/Process::run(['wc', '-c', \$file])->output();/" routes/web.php
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
````

## 6. Step 3 of the fix

> 3. Otherwise, wrap every variable: `escapeshellarg($file)`

````sh
sed -i 's/shell_exec(.*/shell_exec("wc -c ".escapeshellarg($file));/' routes/web.php
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
````
