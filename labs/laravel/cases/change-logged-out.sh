entry=updates/php/laravel-13/logged-out

# Ada logs in before the update. Her browser keeps the cookie.
code() {
  php artisan tinker --execute 'App\Models\User::factory()->create(["name" => "Ada"]);'
  write routes/web.php <<'PHP'
  <?php

  use App\Models\User;
  use Illuminate\Support\Facades\Auth;
  use Illuminate\Support\Facades\Route;

  Route::get('/login', function () {
      Auth::login(User::first());
      return 'Welcome';
  });
  Route::get('/me', fn () => Auth::user()?->name ?? 'Nobody is logged in');
PHP
  start_laravel
  page /login -c browser-cookies.txt
}

measure() {
  start_laravel
  page /me -b browser-cookies.txt -w ' (HTTP %{http_code})\n'
}

fix_1_2() {
  sed -i "s/Str::slug((string) env('APP_NAME', 'laravel')).'-session'/Str::slug(env('APP_NAME', 'laravel'), '_').'_session'/" config/session.php
  sed -i "s/'serialization' => 'json'/'serialization' => 'php'/" config/session.php
}
