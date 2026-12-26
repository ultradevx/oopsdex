---
title: Django code runs without the settings of the project
match: 'Requested settings?( \S+)?, but settings are not configured'
example: 'django.core.exceptions.ImproperlyConfigured: Requested setting INSTALLED_APPS, but settings are not configured. You must either define the environment variable DJANGO_SETTINGS_MODULE or call settings.configure() before accessing settings.'
links:
  - https://docs.djangoproject.com/en/stable/topics/settings/#calling-django-setup-is-required-for-standalone-django-usage
  - https://docs.djangoproject.com/en/stable/howto/custom-management-commands/
---

## Cause
A file that uses Django was started directly, like `python import_posts.py`. Django then
doesn't know which `settings.py` it should read. `manage.py` does this for you.

## Fix
1. To try something, use Django's own shell instead of `python`: `python manage.py shell`
2. For a script that you need again, write a management command. It starts with
   `python manage.py <name>` and has the settings.
3. If it must stay a normal script, start Django first. Only then import your models:
   ```python
   import os
   import django

   os.environ.setdefault("DJANGO_SETTINGS_MODULE", "shop.settings")
   django.setup()

   from blog.models import Post
   ```
   Change `shop` to the folder that has your `settings.py`.
4. For tests, use `python manage.py test`. With pytest, install `pytest-django` and set
   `DJANGO_SETTINGS_MODULE` in its configuration.
