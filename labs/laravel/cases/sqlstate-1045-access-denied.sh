entry=php/laravel/sqlstate-1045-access-denied

cause() {
  # MariaDB, or MySQL if this computer has no MariaDB
  start_mysql
  change_password 'my#pass'
  use_mysql other-password
  php artisan config:cache
}

try() {
  php artisan migrate --force --no-ansi
}

fix_1_2() {
  # Without the quotes, the password would end before the #.
  sed -i 's/^DB_PASSWORD=.*/DB_PASSWORD="my#pass"/' .env
  php artisan config:clear
}

fix_3_4() {
  # The same login fails without Laravel too. So the user needs the password that is in .env.
  if mysql --no-defaults -h 127.0.0.1 -P $((PORT + 1)) -u shop -pother-password shop -e 'SELECT 1'; then return 1; fi
  change_password other-password
}

# change_password <password> gives the user of the database a new password.
change_password() {
  mysql --no-defaults -u root --socket="/tmp/oopsdex-$((PORT + 1)).sock" \
    -e "ALTER USER 'shop'@'%' IDENTIFIED BY '$1'; ALTER USER 'shop'@'localhost' IDENTIFIED BY '$1'"
}
