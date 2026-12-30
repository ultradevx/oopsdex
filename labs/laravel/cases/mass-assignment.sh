entry=php/laravel/mass-assignment

cause() {
  php artisan make:model Post --migration
  sed -i "s/^ *\$table->id();/&\n            \$table->string('title');/" database/migrations/*_create_posts_table.php
  php artisan migrate --force
  write routes/web.php <<'E'
  <?php
  use App\Models\Post;
  use Illuminate\Http\Request;
  use Illuminate\Support\Facades\Route;

  Route::get('/new', fn (Request $request) => Post::create($request->all()));
E
}

try() {
  visit '/new?title=Hello'
  shows '"title":"Hello"' < page.html
}

fix_1_2() {
  sed -i "s/^{\$/{\n    protected \$fillable = ['title'];\n/" app/Models/Post.php
  # A form request has the rules, and validated() gives only the fields that have one.
  php artisan make:request PostRequest
  sed -i "s/return false;/return true;/; s#^ *//\$#            'title' => ['required', 'max:200'],#" app/Http/Requests/PostRequest.php
  sed -i 's/Illuminate\\Http\\Request;/App\\Http\\Requests\\PostRequest;/; s/fn (Request /fn (PostRequest /; s/->all()/->validated()/' routes/web.php
}

fix_1() {
  sed -i "s/^{\$/{\n    protected \$fillable = ['title'];\n/" app/Models/Post.php
}
