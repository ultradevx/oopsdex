---
title: Django blocked a form because of its CSRF check
match: 'Forbidden \((CSRF |Origin checking failed)'
example:
  - 'Forbidden (CSRF token missing.): /comments/'
  - 'Forbidden (CSRF cookie not set.): /comments/'
  - 'Forbidden (Origin checking failed - https://shop.example does not match any trusted origins.): /comments/'
links:
  - https://docs.djangoproject.com/en/stable/howto/csrf/
  - https://docs.djangoproject.com/en/stable/ref/settings/#csrf-trusted-origins
---

## Cause
Django asks for a secret text (the CSRF token) with every `POST`. It proves that the form
comes from your own website, and not from another one that wants to misuse the login of
your visitor. Here, the token or its cookie is missing, or the address isn't trusted.

## Fix
1. For "CSRF token missing", put the token inside the form:
   ```django
   <form method="post">
     {% csrf_token %}
   ```
   The view must use `render(request, ...)`, or the token stays empty.
2. For a request with JavaScript, send the value of the cookie `csrftoken` in the header
   `X-CSRFToken`.
3. For "CSRF cookie not set", open the page with the form first, and allow cookies. With
   `CSRF_COOKIE_SECURE = True`, the cookie only works with `https://`.
4. For "Origin checking failed", add the address of your website to `settings.py`:
   ```python
   CSRF_TRUSTED_ORIGINS = ["https://shop.example"]
   ```

Don't use `@csrf_exempt` to get rid of the error. Another website could then send this
form in the name of your visitors.
