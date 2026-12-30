entry=updates/php/laravel-13/nested-scope

code() {
  php artisan make:model Post --migration
  sed -i "s/\$table->timestamps();/\$table->string('title'); \$table->softDeletes();/" database/migrations/*_create_posts_table.php
  php artisan migrate --force
  write app/Models/Post.php <<'PHP'
  <?php

  namespace App\Models;

  use Illuminate\Database\Eloquent\Model;
  use Illuminate\Database\Eloquent\SoftDeletes;

  class Post extends Model
  {
      use SoftDeletes;
  }
PHP
  write routes/web.php <<'PHP'
  <?php

  use App\Models\Post;
  use Illuminate\Support\Facades\Route;

  Route::get('/posts', function () {
      return Post::where(function ($query) {
          $query->withTrashed()->where('title', 'like', '%Laravel%');
      })->pluck('title');
  });
PHP
  php artisan tinker --execute 'DB::table("posts")->insert([
    ["title" => "Laravel tips", "deleted_at" => null], ["title" => "Laravel secrets", "deleted_at" => now()]]);'
}

measure() {
  start_laravel
  page /posts -w ' (HTTP %{http_code})\n'
}

fix_1() {
  sed -i 's/->withTrashed()//' routes/web.php
}
