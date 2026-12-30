entry=updates/php/laravel-13/email-subjects

code() {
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
}

# Laravel really sends the two emails, but they stay in the memory. The button is there because its
# text is still the old one, so the fix must not break it.
measure() {
  php artisan tinker --execute '
    Password::sendResetLink(["email" => "ada@example.com"]);
    App\Models\User::first()->sendEmailVerificationNotification();
    foreach (app("mailer")->getSymfonyTransport()->messages() as $message) {
      $email = $message->getOriginalMessage();
      preg_match("/class=.button[^>]*>([^<]+)/", $email->getHtmlBody(), $button);
      echo "Subject: ", $email->getSubject(), " (button: ", trim($button[1]), ")\n";
    }'
}

fix_1() {
  sed -i 's/^{$/{\n    "Reset your password": "Passwort zurücksetzen",\n    "Verify your email address": "E-Mail-Adresse bestätigen",/' lang/de.json
}
