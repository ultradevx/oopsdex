---
title: A new required field has no value for the old rows
match: 'impossible to add a non-nullable field'
example:
  - 'It is impossible to add a non-nullable field ''b'' to p without specifying a default. This is because the database needs something to populate existing rows.'
  - 'Field ''b'' on model ''p'' not migrated: it is impossible to add a non-nullable field without specifying a default.'
links: https://docs.djangoproject.com/en/stable/topics/migrations/
---

## Cause
You added a field that may not be empty to a model that already has a table.
Django doesn't know which value the rows in that table should get.

## Fix
1. Give the field a default value, then run `makemigrations` again:
   `count = models.IntegerField(default=0)`
2. Or allow it to be empty, if that makes sense for your data:
   `count = models.IntegerField(null=True, blank=True)`
3. Or choose `1` in the question Django asks, and type a value for the old rows only.
4. Then update the database with `python manage.py migrate`.
