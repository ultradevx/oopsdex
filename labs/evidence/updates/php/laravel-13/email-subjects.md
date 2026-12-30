# Two emails have an English subject again

Tested on 2026-12-30 with Laravel 12.78.0, Laravel 13.50.0, PHP 8.3.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The code of the project
````sh
sed -i 's/^APP_LOCALE=.*/APP_LOCALE=de/; s/^MAIL_MAILER=.*/MAIL_MAILER=array/' .env
write lang/de.json <<'JSON'
{
    "Reset Password Notification": "Passwort zurücksetzen",
    "Reset Password": "Passwort zurücksetzen",
    "Verify Email Address": "E-Mail-Adresse bestätigen"
}
JSON
# The links in the emails need these two pages.
cat >>routes/web.php <<'PHP'
Route::get('/reset/{token}', fn () => 'A new password')->name('password.reset');
Route::get('/verify/{id}/{hash}', fn () => 'Thank you')->name('verification.verify');
PHP
php artisan tinker --execute 'App\Models\User::factory()->create(["email" => "ada@example.com"]);'
````

## 2. Measure what it does
````sh
php artisan tinker --execute '
  Password::sendResetLink(["email" => "ada@example.com"]);
  App\Models\User::first()->sendEmailVerificationNotification();
  foreach (app("mailer")->getSymfonyTransport()->messages() as $message) {
    $email = $message->getOriginalMessage();
    preg_match("/class=.button[^>]*>([^<]+)/", $email->getHtmlBody(), $button);
    echo "Subject: ", $email->getSubject(), " (button: ", trim($button[1]), ")\n";
  }'
````

## 3. The old version

Ran with Laravel 12.78.0, PHP 8.3.6.
````text
Subject: Passwort zurücksetzen (button: Passwort zurücksetzen)
Subject: E-Mail-Adresse bestätigen (button: E-Mail-Adresse bestätigen)
````

## 4. The new version in an updated app

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is different, and there is no error:
````text
Subject: Reset your password (button: Passwort zurücksetzen)
Subject: Verify your email address (button: E-Mail-Adresse bestätigen)
````

## 5. The new version in an updated app with the new config files

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is different, and there is no error:
````text
Subject: Reset your password (button: Passwort zurücksetzen)
Subject: Verify your email address (button: E-Mail-Adresse bestätigen)
````

## 6. The new version in a new app

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is different, and there is no error:
````text
Subject: Reset your password (button: Passwort zurücksetzen)
Subject: Verify your email address (button: E-Mail-Adresse bestätigen)
````

## 7. Step 1 of the fix in an updated app

> 1. Add the new English texts to your file, with your translation. Keep the old lines, because the
>    button in the email still uses `Verify Email Address`:
>
>    ```json
>    {
>        "Reset your password": "Passwort zurücksetzen",
>        "Verify your email address": "E-Mail-Adresse bestätigen",
>        "Reset Password Notification": "Passwort zurücksetzen",
>        "Verify Email Address": "E-Mail-Adresse bestätigen"
>    }
>    ```

````sh
sed -i 's/^{$/{\n    "Reset your password": "Passwort zurücksetzen",\n    "Verify your email address": "E-Mail-Adresse bestätigen",/' lang/de.json
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is the one of the old version again:
````text
Subject: Passwort zurücksetzen (button: Passwort zurücksetzen)
Subject: E-Mail-Adresse bestätigen (button: E-Mail-Adresse bestätigen)
````

## 8. Step 1 of the fix in an updated app with the new config files

> 1. Add the new English texts to your file, with your translation. Keep the old lines, because the
>    button in the email still uses `Verify Email Address`:
>
>    ```json
>    {
>        "Reset your password": "Passwort zurücksetzen",
>        "Verify your email address": "E-Mail-Adresse bestätigen",
>        "Reset Password Notification": "Passwort zurücksetzen",
>        "Verify Email Address": "E-Mail-Adresse bestätigen"
>    }
>    ```

````sh
sed -i 's/^{$/{\n    "Reset your password": "Passwort zurücksetzen",\n    "Verify your email address": "E-Mail-Adresse bestätigen",/' lang/de.json
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is the one of the old version again:
````text
Subject: Passwort zurücksetzen (button: Passwort zurücksetzen)
Subject: E-Mail-Adresse bestätigen (button: E-Mail-Adresse bestätigen)
````

## 9. Step 1 of the fix in a new app

> 1. Add the new English texts to your file, with your translation. Keep the old lines, because the
>    button in the email still uses `Verify Email Address`:
>
>    ```json
>    {
>        "Reset your password": "Passwort zurücksetzen",
>        "Verify your email address": "E-Mail-Adresse bestätigen",
>        "Reset Password Notification": "Passwort zurücksetzen",
>        "Verify Email Address": "E-Mail-Adresse bestätigen"
>    }
>    ```

````sh
sed -i 's/^{$/{\n    "Reset your password": "Passwort zurücksetzen",\n    "Verify your email address": "E-Mail-Adresse bestätigen",/' lang/de.json
````

Ran with Laravel 13.50.0, PHP 8.3.6.
The result is the one of the old version again:
````text
Subject: Passwort zurücksetzen (button: Passwort zurücksetzen)
Subject: E-Mail-Adresse bestätigen (button: E-Mail-Adresse bestätigen)
````
