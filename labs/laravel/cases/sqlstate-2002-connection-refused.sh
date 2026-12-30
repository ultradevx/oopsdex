entry=php/laravel/sqlstate-2002-connection-refused

cause() {
  # The settings are right, but the database isn't running.
  use_mysql right-password
}

try() {
  php artisan migrate --force --no-ansi
}

fix_1() {
  # MariaDB, or MySQL if this computer has no MariaDB
  start_mysql
}
