---
title: The Twig template uses a variable that it didn't get
match: 'Variable "\w+" does not exist in "[^"]+" at line \d+'
example: 'Variable "name" does not exist in "home/index.html.twig" at line 3.'
links:
  - https://symfony.com/doc/current/templates.html
  - https://twig.symfony.com/doc/3.x/filters/default.html
---

## Cause
The template in the message shows a variable, but the controller didn't pass it on.

## Fix
1. Pass it on in the controller. The name on the left is the name in the template:
   ```php
   return $this->render('home/index.html.twig', [
       'name' => $user->getName(),
   ]);
   ```
2. Check the spelling. `Name` and `name` are different.
3. If several controllers use this template, each of them must pass the variable on. The
   same is true for `include()` with `with_context = false`, and inside a `macro`.
4. If it may be missing, say what to show then:
   `{{ name|default('') }}`
   Or ask first: `{% if name is defined %}`
5. A variable from `{% set %}` inside a `for` loop is gone after the loop. Set it before.

Don't switch off `strict_variables` to make the message go away. The page then just shows
an empty place. This is also why you may not see the error on the server.
