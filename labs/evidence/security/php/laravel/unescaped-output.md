# A Blade page prints a variable without escaping it (XSS)

Tested on 2026-12-30 with Laravel 13.50.0, PHP 8.5.4.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
echo "<?php Route::view('/search', 'search');" > routes/web.php
echo "<h1>You searched for:</h1> {!! request('q') !!}" > resources/views/search.blade.php
````

## 2. Attack it
````sh
start_laravel
page '/search?q=<script>steal()</script>' --globoff | shows '<script>steal()</script>'
````

The attack works:
````text
<h1>You searched for:</h1> <script>steal()</script>
````

## 3. What Oopsdex finds
````text
resources/views/search.blade.php:1
  <h1>You searched for:</h1> {!! request('q') !!}
````

## 4. Step 1 of the fix

> 1. Use `{{ $text }}`. Blade then shows the text and never runs it.

````sh
echo "<h1>You searched for:</h1> {{ request('q') }}" > resources/views/search.blade.php
# Laravel can miss a change that comes less than a second after the last one.
php artisan view:clear
````

Ran with Laravel 13.50.0, PHP 8.5.4.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
<h1>You searched for:</h1> &lt;script&gt;steal()&lt;/script&gt;
````

## 5. Step 2 of the fix

> 2. If the text must contain HTML, for example from an editor, clean it with an
>    HTML purifier package before you save or print it.

````sh
composer require mews/purifier
echo "<h1>You searched for:</h1> {!! clean(request('q')) !!}" > resources/views/search.blade.php
php artisan view:clear
````

Ran with Laravel 13.50.0, PHP 8.5.4, mews/purifier 3.4.4.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
<h1>You searched for:</h1> 
````
