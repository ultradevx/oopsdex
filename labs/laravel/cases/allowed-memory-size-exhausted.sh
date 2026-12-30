entry=php/allowed-memory-size-exhausted

cause() {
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
}

try() {
  # PHPRC says where php.ini is.
  PHPRC=$PWD sh count.sh | shows '50000 orders'
}

fix_1() {
  sed -i 's/Order::all()/Order::lazy()/' routes/console.php
}

fix_2() {
  echo 'php -d memory_limit=512M artisan orders:count' > count.sh
}

fix_3() {
  # Each command starts PHP again, so the new limit counts at once.
  sed -i 's/memory_limit = .*/memory_limit = 512M/' php.ini
}
