---
title: Symfony has no route for this address
match: 'No route found for "[A-Z]+ '
example:
  - 'Symfony\Component\HttpKernel\Exception\NotFoundHttpException: No route found for "GET /posts"'
  - 'No route found for "GET http://127.0.0.1:8000/posts": Method Not Allowed (Allow: POST)'
links:
  - https://symfony.com/doc/current/routing.html#debugging-routes
  - https://symfony.com/doc/current/routing.html#matching-http-methods
---

## Cause
Somebody asked for the address in the message, and no route in your project fits. The word
before the address counts too: a route for `POST` doesn't answer `GET`.

## Fix
1. See which routes you have: `php bin/console debug:router`
   To ask about one address: `php bin/console router:match /posts`
   It also says which route almost fits, and why.
2. If it's missing, add it above a method in a controller:
   `#[Route('/posts', name: 'posts')]`
   The line `use Symfony\Component\Routing\Attribute\Route;` must be at the top.
3. If the message ends with `Method Not Allowed (Allow: POST)`, the address is right, but
   it was opened in the wrong way. Send the form with `method="post"`, or add the other
   method: `methods: ['GET', 'POST']`
4. If it only happens on the server, the list of routes there is old:
   `php bin/console cache:clear --env=prod`

If the address is strange, like `/wp-login.php` or `/favicon.ico`, a bot or the browser
asked for it. Nothing is broken, and it just gets a 404 page.
