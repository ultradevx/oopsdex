---
title: Django can't find this field on the model
match: 'Cannot resolve keyword ''[^'']*'' into field'
example: 'django.core.exceptions.FieldError: Cannot resolve keyword ''name'' into field. Choices are: id, title'
links:
  - https://docs.djangoproject.com/en/stable/topics/db/queries/#field-lookups
  - https://docs.djangoproject.com/en/stable/topics/db/queries/#lookups-that-span-relationships
---

## Cause
A query uses a field that the model doesn't have, for example in `filter()`, `order_by()`
or `values()`. The names after "Choices are" are the ones that you can use.

## Fix
1. Compare your name with the list after "Choices are", and correct it.
2. If the field belongs to another model, go there with two underscores:
   ```python
   Post.objects.filter(author__name="Ana")
   ```
3. If it's a `@property` or a method of the model, the database doesn't know it. Use a
   real field in the query, or filter the results in Python.
4. If you want a new field, add it to the model. Then run both commands:
   ```sh
   python manage.py makemigrations
   python manage.py migrate
   ```

If the name comes from the address, like `?sort=name`, only allow names from your own
list. Otherwise every visitor can cause this error, or sort by a field that is private.
