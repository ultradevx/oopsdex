entry=php/composer/requirements-could-not-be-resolved

cause() {
  # The package needs Guzzle 7, but a new project has Guzzle 8.
  composer show guzzlehttp/guzzle --no-ansi | grep '^versions.* 8\.'
}

try() {
  if [ ! -d vendor/php-http/guzzle7-adapter ]; then
    composer require php-http/guzzle7-adapter --no-ansi
  fi
  php artisan tinker --execute='echo "Ready: ", get_class(new Http\Adapter\Guzzle7\Client);'
}

fix_2_3() {
  # It names what has to move too. It ends with 1 when it finds something.
  composer why-not guzzlehttp/guzzle 7.10 --no-ansi | tee why-not.txt || true
  grep 'guzzlehttp/promises' why-not.txt
  composer require php-http/guzzle7-adapter --with-all-dependencies
}
