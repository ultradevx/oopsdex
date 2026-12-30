---
title: This property isn't written down in the class
match: 'Creation of dynamic property [\w\\]+::\$\w+ is deprecated'
example: 'PHP Deprecated:  Creation of dynamic property Post::$author is deprecated in /var/www/shop/Post.php on line 47'
links:
  - https://www.php.net/manual/en/migration82.deprecated.php
  - https://www.php.net/manual/en/class.allowdynamicproperties.php
---

## Cause
Your code writes into a property, but the class doesn't have it. Until PHP 8.1 this was
fine. Since PHP 8.2 there is this message, and PHP 9 will stop with an error.

## Fix
1. Look at the name after `$`. If it's a typo, correct it. The old PHP never told you.
2. Otherwise, write the property into the class in the message:
   ```php
   class Post
   {
       public ?string $author = null;
   }
   ```
3. If the file is in `vendor` or in a WordPress plugin, don't change it there. The next
   update deletes your change. Update it instead: `composer update name/package`
4. If the names really aren't known before, keep them in an array, or put
   `#[AllowDynamicProperties]` above the class. This needs no other change.

Your program still works. But on a live site, the message shouldn't be on the page. Set
`display_errors = Off` and `log_errors = On` in `php.ini`, so that it goes into the log.
