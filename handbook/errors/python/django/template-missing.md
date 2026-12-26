---
title: Django can't find this HTML template
match: 'TemplateDoesNotExist(: | at )'
example:
  - 'django.template.exceptions.TemplateDoesNotExist: blog/index.html'
  - 'TemplateDoesNotExist at /blog/'
links:
  - https://docs.djangoproject.com/en/stable/topics/templates/#configuration
  - https://docs.djangoproject.com/en/stable/intro/tutorial03/
---

## Cause
Django looks for templates in the folder `templates` of each app, and in the folders that
you name in `settings.py`. The file isn't in any of them, or its name is different.

## Fix
1. Read the error page in the browser. Under "Template-loader postmortem" it lists every
   place where Django looked.
2. For a template of an app, use this place. The name of the app is there twice:
   `blog/templates/blog/index.html`
   In the view, write `render(request, "blog/index.html")`.
3. Check that the app is in `INSTALLED_APPS`. If not, Django doesn't look in its folder.
4. For a folder `templates` next to `manage.py`, name it in `TEMPLATES` in `settings.py`:
   ```python
   'DIRS': [BASE_DIR / 'templates'],
   ```
5. If it works on your computer but not on the server, compare upper and lower case. On
   Linux, `Index.html` and `index.html` are two files. Also check that it's in Git.
6. If you have just made the folder `templates`, restart the server.
