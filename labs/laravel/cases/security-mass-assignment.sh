entry=security/php/laravel/mass-assignment

unsafe() {
  php artisan make:model Member --migration
  sed -i "s/^ *\$table->id();/&\n            \$table->string('name');\n            \$table->boolean('is_admin')->default(false);/" database/migrations/*_create_members_table.php
  php artisan migrate --force
  sed -i 's/^{$/{\n    protected $guarded = [];\n/' app/Models/Member.php
  write routes/web.php <<'E'
  <?php
  use App\Models\Member;
  use Illuminate\Http\Request;
  use Illuminate\Support\Facades\Route;

  Route::get('/join', function (Request $request) {
      $input = $request->all();
      return Member::create($input);
  });
E
}

works() {
  start_laravel
  page '/join?name=Eve' | shows '"name":"Eve"'
}

attack() {
  start_laravel
  page '/join?name=Eve&is_admin=1' | shows '"is_admin":"1"'
}

safe_1_2() {
  # A form request has the rules, and validated() gives only the fields that have one.
  php artisan make:request JoinRequest
  sed -i "s/return false;/return true;/; s#^ *//\$#            'name' => ['required', 'max:50'],#" app/Http/Requests/JoinRequest.php
  sed -i 's/Illuminate\\Http\\Request;/App\\Http\\Requests\\JoinRequest;/; s/(Request /(JoinRequest /; s/->all()/->validated()/' routes/web.php
  sed -i "s/\$guarded = \[\]/\$fillable = ['name']/" app/Models/Member.php
}

safe_2() {
  sed -i "s/\$guarded = \[\]/\$fillable = ['name']/" app/Models/Member.php
}
