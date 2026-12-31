entry=updates/php/laravel-13/domain-routes

code() {
  write routes/web.php <<'PHP'
  <?php

  use Illuminate\Support\Facades\Route;

  Route::get('/login', fn () => 'The login page');

  Route::domain('{shop}.example.com')
      ->get('/{page}', fn ($shop, $page) => "The page $page of the shop $shop");
PHP
}

measure() {
  start_laravel
  for path in login about; do
    echo "www.example.com/$path: $(page "/$path" -H 'Host: www.example.com' -w ' (HTTP %{http_code})')"
  done
}

fix_1() {
  sed -i 's/of the shop $shop");/of the shop $shop")\n    ->fallback();/' routes/web.php
}
