---
title: PHP reads a property, but there is no object
match:
  - 'Attempt to read property "[^"]*" on \w+'
  - 'Trying to get property (?:''[^'']*'' )?of non-object'
example:
  - 'PHP Warning:  Attempt to read property "name" on null in /var/www/shop/index.php on line 14'
  - 'PHP Notice:  Trying to get property ''name'' of non-object in /var/www/shop/index.php on line 14'
links:
  - https://www.php.net/manual/en/language.oop5.basic.php#language.oop5.basic.nullsafe
  - https://www.php.net/manual/en/language.types.null.php
---

## Cause
Your code has something like `$user->name`, but `$user` isn't an object. With `on null`,
it is empty. Mostly a search in the database found nothing.

## Fix
1. Go to the line in the message. With `$post->author->name`, find out which part is
   empty:
   `var_dump($post->author);`
2. Think about why. Does this row exist? Is somebody signed in? Was the author deleted?
3. If it can really be empty, say what happens then:
   ```php
   if ($user === null) {
       http_response_code(404);
       exit('This user does not exist.');
   }
   ```
   In Laravel, `User::findOrFail($id)` does this for you.
4. If you only want to show something else, use `?->` and `??`:
   `echo $post->author?->name ?? 'Unknown';`
5. If it says `on array`, use `$user['name']`. For `json_decode($text, true)`, you get
   arrays too.

Don't hide the warning with `@`. The page then just shows an empty place, and nobody knows
why.
