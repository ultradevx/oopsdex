entry=php/laravel/missing-app-key

cause() {
  # As after "git clone": .env isn't in Git. And the settings were cached before there was a key.
  rm .env
  php artisan config:cache
}

try() {
  visit /
}

fix_1_2_3() {
  cp .env.example .env
  php artisan key:generate
  php artisan config:clear
}
