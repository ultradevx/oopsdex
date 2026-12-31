entry=php/laravel/sqlstate-1062-duplicate-entry

cause() {
  # MariaDB, or MySQL if this computer has no MariaDB
  start_mysql
  use_mysql right-password
  php artisan migrate --force
  write routes/web.php <<'E'
  <?php
  use App\Models\User;
  use Illuminate\Http\Request;
  use Illuminate\Support\Facades\Route;

  Route::get('/join', function (Request $request) {
      return User::create(['email' => $request->email, 'name' => 'Ana', 'password' => 'secret']);
  });
E
  # Ana joins. Then she sends the form again.
  start_laravel
  page '/join?email=ana@example.com' | shows '"id":1'
}

try() {
  rm -f storage/logs/laravel.log
  start_laravel
  code=$(page '/join?email=ana@example.com' -H 'Accept: application/json' -o page.html -w '%{http_code}')
  echo "GET /join: HTTP $code"
  if [ "$code" -ge 500 ]; then head -5 storage/logs/laravel.log; return 1; fi
  # She gets a message, or the user that she has already.
  grep -E 'already been taken|"id":1[,}]' page.html
}

works() {
  start_laravel
  page '/join?email=ben@example.com' | shows '"email":"ben@example.com"'
}

fix_1() {
  sed -i "s/^ *return User::create/      \$request->validate(['email' => ['required', 'email', 'unique:users']]);\n&/" routes/web.php
}

fix_2() {
  sed -i "s/User::create(\['email' => \$request->email, /User::firstOrCreate(['email' => \$request->email], [/" routes/web.php
}

fix_3() {
  sed -i 's/^ *return User::create.*/      try {\n    &\n      } catch (Illuminate\\Database\\UniqueConstraintViolationException) {\n          abort(409, "This email has already been taken.");\n      }/' routes/web.php
}
