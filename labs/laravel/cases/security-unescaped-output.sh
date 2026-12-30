entry=security/php/laravel/unescaped-output

unsafe() {
  echo "<?php Route::view('/search', 'search');" > routes/web.php
  echo "<h1>You searched for:</h1> {!! request('q') !!}" > resources/views/search.blade.php
}

works() {
  start_laravel
  page '/search?q=shoes' | shows shoes
}

attack() {
  start_laravel
  page '/search?q=<script>steal()</script>' --globoff | shows '<script>steal()</script>'
}

safe_1() {
  echo "<h1>You searched for:</h1> {{ request('q') }}" > resources/views/search.blade.php
  # Laravel can miss a change that comes less than a second after the last one.
  php artisan view:clear
}

safe_2() {
  composer require mews/purifier
  echo "<h1>You searched for:</h1> {!! clean(request('q')) !!}" > resources/views/search.blade.php
  php artisan view:clear
}
