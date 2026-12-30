entry=php/laravel/table-not-found

cause() {
  # MariaDB, or MySQL if this computer has no MariaDB
  start_mysql
  use_mysql right-password
  # The database of an older website. It has one post, in a table with another name.
  mysql --no-defaults -h 127.0.0.1 -P $((PORT + 1)) -u shop -pright-password shop \
    -e "CREATE TABLE blog_posts (id INT PRIMARY KEY); INSERT INTO blog_posts VALUES (1)"
  php artisan make:model Post --migration
  write routes/web.php <<'E'
  <?php
  use App\Models\Post;
  use Illuminate\Support\Facades\Route;

  Route::get('/', fn () => 'Posts: '.Post::count());
E
}

try() {
  visit /
  cat page.html
}

fix_1() {
  php artisan migrate --no-interaction
}

fix_3() {
  sed -i "s/^{\$/{\n    protected \$table = 'blog_posts';\n/" app/Models/Post.php
}
