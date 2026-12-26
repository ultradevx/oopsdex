---
title: Django found no entry in the database for get()
match: '\w matching query does not exist'
example: 'blog.models.Post.DoesNotExist: Post matching query does not exist.'
links:
  - https://docs.djangoproject.com/en/stable/topics/http/shortcuts/#get-object-or-404
  - https://docs.djangoproject.com/en/stable/ref/models/querysets/#get
---

## Cause
`Post.objects.get(...)` must find exactly one entry, and there is none. It was deleted,
the address has a wrong number, or you are using another database, like an empty one on
the server.

## Fix
1. In a view, show a normal "404 Not Found" page instead of an error:
   ```python
   from django.shortcuts import get_object_or_404

   post = get_object_or_404(Post, pk=post_id)
   ```
2. If it's fine that there is nothing, use `first()` and check the result:
   ```python
   post = Post.objects.filter(slug=slug).first()
   if post is None:
       ...
   ```
3. If the entry should be there, look at what exists. Start `python manage.py shell`:
   `Post.objects.values_list("pk", flat=True)`
4. If the entry should be made when it's missing, use `get_or_create()`.

Don't write `except:` around it without a name. It also hides real errors. If you need
`try`, catch only `Post.DoesNotExist`.
