---
title: Two emails have an English subject again
old: Laravel 12
new: Laravel 13
hits:
  - an updated app
  - an updated app with the new config files
  - a new app
files:
  - '*.json'
match:
  - '"(Reset Password Notification|Verify Email Address)"\s*:'
unsafe:
  - '"Reset Password Notification": "Passwort zurücksetzen",'
  - '"Verify Email Address": "E-Mail-Adresse bestätigen"'
safe:
  - '"Reset your password": "Passwort zurücksetzen",'
  - '"Verify your email address": "E-Mail-Adresse bestätigen",'
fixed-in:
  - '*.json'
fixed:
  - '"Verify your email address"\s*:'
fixed-line: '"Verify your email address": "E-Mail-Adresse bestätigen",'
links:
  - https://laravel.com/docs/13.x/upgrade#default-password-reset-subject
  - https://laravel.com/docs/13.x/localization#using-translation-strings-as-keys
---

## What happens
Your app isn't in English, and you translated Laravel's emails in a file like `lang/de.json`. The
subjects for "reset your password" and "verify your email address" have new English texts. Your file
only has the old ones, so these two subjects are in English again.

An app in English also gets the new subjects. Emails that you wrote yourself don't change. A new app
is hit if it has a translation file from an older app.

## Example
```json
{
    "Reset Password Notification": "Passwort zurücksetzen",
    "Verify Email Address": "E-Mail-Adresse bestätigen"
}
```

## Fix
1. Add the new English texts to your file, with your translation. Keep the old lines, because the
   button in the email still uses `Verify Email Address`:

   ```json
   {
       "Reset your password": "Passwort zurücksetzen",
       "Verify your email address": "E-Mail-Adresse bestätigen",
       "Reset Password Notification": "Passwort zurücksetzen",
       "Verify Email Address": "E-Mail-Adresse bestätigen"
   }
   ```

## Why it changed
The upgrade guide gives no reason. It names the new subject for the password, but not the one for the
email address. We found that one by running both versions.
