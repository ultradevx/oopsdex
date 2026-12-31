# PHP saves an uploaded file under the name from the visitor

Tested on 2026-12-30 with Laravel 13.50.0, PHP 8.5.4.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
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
````

## 2. Attack it
````sh
start_laravel
page /api/photo -F photo=@shell.php >answer.txt
head -c 200 answer.txt; echo
# Open the uploaded file. The server runs it.
page "$(sed -n 's/^Saved: //p' answer.txt)" | grep -m1 APP_KEY | sed 's/base64:.*/(the secret key)/' | shows APP_KEY
````

The attack works:
````text
Saved: /photos/shell.php
APP_KEY=(the secret key)
````

## 3. What Oopsdex finds
````text
routes/api.php:4
  $file->move(public_path('photos'), $file->getClientOriginalName());
````

## 4. Steps 1 and 2 of the fix

> 1. Make a new name yourself, and never take the name or the ending from the visitor.
>    Laravel does both, from what is really in the file:
>    `$path = $request->file('photo')->store('photos');`

> 2. Check what is in the file. In Laravel: `'photo' => ['required', 'image', 'max:2048']`

````sh
# The folder is still public, so the check of the content matters too.
sed -i "s/  \$file = .*/  request()->validate(['photo' => ['required', 'image', 'max:2048']]);/" routes/api.php
sed -i "s/  \$file->move(.*/  \$path = request()->file('photo')->store('photos', 'public');/" routes/api.php
sed -i "s/return .*/return 'Saved: '.Storage::url(\$path);/" routes/api.php
php artisan storage:link
````

Ran with Laravel 13.50.0, PHP 8.5.4.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
{"message":"The photo field must be an image.","errors":{"photo":["The photo field must be an image."]}}
````

## 5. Steps 1 and 4 of the fix

> 1. Make a new name yourself, and never take the name or the ending from the visitor.
>    Laravel does both, from what is really in the file:
>    `$path = $request->file('photo')->store('photos');`

> 4. Save uploads outside the public folder if you can.

````sh
# Without 'public', it's in storage/app/private.
sed -i "s/  \$file->move(.*/  \$path = \$file->store('photos');/; s/return .*/return 'Saved: '.Storage::url(\$path);/" routes/api.php
````

Ran with Laravel 13.50.0, PHP 8.5.4.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
Saved: /storage/photos/RVSq8MZOuU7bitAvXbKnc94fqo9MpyuzX6osszXo
````

## 6. Step 3 of the fix

> 3. In plain PHP, look inside with `finfo` and allow only what you need:
>    ```php
>    $type = (new finfo(FILEINFO_MIME_TYPE))->file($_FILES['photo']['tmp_name']);
>    $ending = ['image/jpeg' => 'jpg', 'image/png' => 'png'][$type] ?? exit('Only images');
>    $name = bin2hex(random_bytes(16)) . '.' . $ending;
>    ```

````sh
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
````

Ran with Laravel 13.50.0, PHP 8.5.4.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
Only images
````
