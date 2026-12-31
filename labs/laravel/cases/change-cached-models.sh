entry=updates/php/laravel-13/cached-models

code() {
  php artisan make:model Product --migration
  sed -i "s/\$table->timestamps();/\$table->string('name');/" database/migrations/*_create_products_table.php
  php artisan migrate --force
  write routes/web.php <<'PHP'
  <?php

  use App\Models\Product;
  use Illuminate\Support\Facades\Cache;
  use Illuminate\Support\Facades\DB;
  use Illuminate\Support\Facades\Route;

  DB::table('products')->insertOrIgnore(['id' => 1, 'name' => 'Shirt']);

  Route::get('/products', function () {
      $products = Cache::remember('products', 600, fn () => Product::all());

      return response()->json($products);
  });
PHP
}

measure() {
  start_laravel
  echo "First request:  $(page /products -w ' (HTTP %{http_code})')"
  echo "Second request: $(page /products -w ' (HTTP %{http_code})')"
}

fix_1_2() {
  # As on a real site: the list that Laravel can't read anymore is already in the cache.
  measure
  sed -i 's/Product::all()/Product::all()->toArray()/' routes/web.php
  php artisan cache:clear
}
