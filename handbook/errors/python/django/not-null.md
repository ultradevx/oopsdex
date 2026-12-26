---
title: Django saved an entry without a value that it needs
match: 'django\.db\.utils\.IntegrityError: NOT NULL constraint failed: '
example: 'django.db.utils.IntegrityError: NOT NULL constraint failed: blog_post.author_id'
links:
  - https://docs.djangoproject.com/en/stable/topics/forms/modelforms/#the-save-method
  - https://docs.djangoproject.com/en/stable/ref/models/fields/#null
---

## Cause
A field has no value, but the database needs one. The end of the message names it:
`blog_post.author_id` is the field `author` of the model `Post` in the app `blog`. Often
the form doesn't have this field, and the view forgot to set it.

## Fix
1. If the value comes from the view, like the user, set it before you save:
   ```python
   post = form.save(commit=False)
   post.author = request.user
   post.save()
   ```
   With `commit=False`, call `form.save_m2m()` after it if the form has a list of tags or
   other many-to-many fields.
2. If the visitor should give the value, add the field to `fields` in the form.
3. In your own code, give it when you create the entry:
   `Post.objects.create(title="Hello", author=author)`
4. Only if the field may really be empty, write `null=True, blank=True` in the model. Then
   run both commands:
   ```sh
   python manage.py makemigrations
   python manage.py migrate
   ```

Don't add `null=True` only to stop the error. You then get entries without an author, and
pages that show the author fail later.
