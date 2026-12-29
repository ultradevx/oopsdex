---
title: Artisan doesn't know this command
match:
  - 'Command "[^"]+" is not defined'
  - 'There are no commands defined in the "[^"]+" namespace'
example:
  - 'Command "make:modl" is not defined.'
  - 'There are no commands defined in the "shop" namespace.'
links:
  - https://laravel.com/docs/artisan#registering-commands
  - https://symfony.com/doc/current/console.html
---

## Cause
There is no command with this name in your project. It's a typo, or the package or the
class with the command isn't there.

## Fix
1. Look at the names below the message, if there are any. Yours is probably one of them.
   All commands: `php artisan list`
2. If the command comes from a package, install it. `php artisan passport:install` for
   example needs `laravel/passport`. After `git pull`, run `composer install`
3. A package in `require-dev` isn't on the server when you install with `--no-dev`.
4. If it's your own command, its class must be in `app/Console/Commands`, and the name in
   `$signature` counts, not the name of the file.
5. If it's there and still isn't found, delete the saved lists:
   `php artisan optimize:clear`

Symfony and Composer use the same message. There, run `php bin/console list` or
`composer list`.

Careful with short names. Laravel runs a command if the beginning fits only one:
`php artisan migrate:fres` runs `migrate:fresh`, and that deletes all your tables.
