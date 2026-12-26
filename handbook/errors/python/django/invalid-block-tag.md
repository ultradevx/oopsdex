---
title: Django doesn't know this tag in the template
match: 'Invalid block tag on line \d+: '
example:
  - 'django.template.exceptions.TemplateSyntaxError: Invalid block tag on line 21: ''static''. Did you forget to register or load this tag?'
  - 'django.template.exceptions.TemplateSyntaxError: Invalid block tag on line 9: ''endfor'', expected ''elif'', ''else'' or ''endif''. Did you forget to register or load this tag?'
links:
  - https://docs.djangoproject.com/en/stable/ref/templates/language/#custom-tag-and-filter-libraries
  - https://docs.djangoproject.com/en/stable/howto/static-files/
---

## Cause
The template uses a tag that isn't loaded, like `{% static %}`. Every template must load
its tags itself, also when it extends another template that already loads them. It can
also be a typo, or an `{% if %}` or `{% for %}` that isn't closed.

## Fix
1. For `static`, write this in the same template, after `{% extends %}` if there is one:
   ```django
   {% load static %}
   ```
2. For a tag from a package, load the name from its documentation, and check that the
   package is in `INSTALLED_APPS`.
3. For your own tag, the file must be in a folder called `templatetags` in your app. Load
   it with its file name, and restart the server.
4. If the message says "expected" and names like `endif`, a tag before this line is still
   open. Close it first: `{% endif %}`, `{% endfor %}` or `{% endblock %}`
