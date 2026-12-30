# Visitors may be able to set every field of a model

Tested on 2026-12-30 with Laravel 13.50.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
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
````

## 2. Attack it
````sh
start_laravel
page '/join?name=Eve&is_admin=1' | shows '"is_admin":"1"'
````

The attack works:
````text
{"name":"Eve","is_admin":"1","updated_at":"2026-12-30T18:35:48.000000Z","created_at":"2026-12-30T18:35:48.000000Z","id":2}
````

## 3. What Oopsdex finds
````text
app/Models/Member.php:9
  protected $guarded = [];
````

## 4. Steps 1 and 2 of the fix

> 1. Only pass input that you checked: `User::create($request->validated())`

> 2. List the allowed fields in the model, instead of an empty `$guarded`:
>    `protected $fillable = ['name', 'email'];`

````sh
# A form request has the rules, and validated() gives only the fields that have one.
php artisan make:request JoinRequest
sed -i "s/return false;/return true;/; s#^ *//\$#            'name' => ['required', 'max:50'],#" app/Http/Requests/JoinRequest.php
sed -i 's/Illuminate\\Http\\Request;/App\\Http\\Requests\\JoinRequest;/; s/(Request /(JoinRequest /; s/->all()/->validated()/' routes/web.php
sed -i "s/\$guarded = \[\]/\$fillable = ['name']/" app/Models/Member.php
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
{"name":"Eve","updated_at":"2026-12-30T18:35:45.000000Z","created_at":"2026-12-30T18:35:45.000000Z","id":4}
````

## 5. Step 2 of the fix

> 2. List the allowed fields in the model, instead of an empty `$guarded`:
>    `protected $fillable = ['name', 'email'];`

````sh
sed -i "s/\$guarded = \[\]/\$fillable = ['name']/" app/Models/Member.php
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
{"name":"Eve","updated_at":"2026-12-30T18:35:50.000000Z","created_at":"2026-12-30T18:35:50.000000Z","id":4}
````
