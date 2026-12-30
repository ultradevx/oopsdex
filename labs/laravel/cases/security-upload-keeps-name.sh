entry=security/php/upload-keeps-name

unsafe() {
  write routes/api.php <<'E'
  <?php
  Route::post('/photo', function () {
      $file = request()->file('photo');
      $file->move(public_path('photos'), $file->getClientOriginalName());
      return 'Saved: /photos/'.$file->getClientOriginalName();
  });
E
  sed -i "s#commands: #api: __DIR__.'/../routes/api.php',\n        commands: #" bootstrap/app.php
  # A real picture (one pixel), and a text that is PHP code.
  echo 'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=' | base64 -d >logo.png
  echo '<?php echo "The key is: ", file_get_contents(dirname(__DIR__, 2)."/.env");' >shell.php
}

works() {
  start_laravel
  page /api/photo -F photo=@logo.png | shows 'Saved: '
}

attack() {
  start_laravel
  page /api/photo -F photo=@shell.php >answer.txt
  head -c 200 answer.txt; echo
  # Open the uploaded file. The server runs it.
  page "$(sed -n 's/^Saved: //p' answer.txt)" | grep -m1 APP_KEY | sed 's/base64:.*/(the secret key)/' | shows APP_KEY
}

safe_1_2() {
  # The folder is still public, so the check of the content matters too.
  sed -i "s/  \$file = .*/  request()->validate(['photo' => ['required', 'image', 'max:2048']]);/" routes/api.php
  sed -i "s/  \$file->move(.*/  \$path = request()->file('photo')->store('photos', 'public');/" routes/api.php
  sed -i "s/return .*/return 'Saved: '.Storage::url(\$path);/" routes/api.php
  php artisan storage:link
}

safe_1_4() {
  # Without 'public', it's in storage/app/private.
  sed -i "s/  \$file->move(.*/  \$path = \$file->store('photos');/; s/return .*/return 'Saved: '.Storage::url(\$path);/" routes/api.php
}

safe_3() {
  write routes/api.php <<'E'
  <?php
  Route::post('/photo', function () {
      $type = (new finfo(FILEINFO_MIME_TYPE))->file($_FILES['photo']['tmp_name']);
      $ending = ['image/jpeg' => 'jpg', 'image/png' => 'png'][$type] ?? exit('Only images');
      $name = bin2hex(random_bytes(16)) . '.' . $ending;
      move_uploaded_file($_FILES['photo']['tmp_name'], public_path("photos/$name"));
      return "Saved: /photos/$name";
  });
E
}
