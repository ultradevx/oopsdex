---
title: Deleted or hidden rows show up in a list
old: Laravel 12
new: Laravel 13
hits:
  - an updated app
  - an updated app with the new config files
  - a new app
files:
  - '*.php'
match:
  - '\$\w+->(withTrashed|withoutGlobalScopes?)\('
except:
  - '=>\s*(fn|function)\s*\(|->when\('
unsafe:
  - '$query->withTrashed()->where(''title'', ''like'', ''%Laravel%'');'
  - '$q->withoutGlobalScope(PublishedScope::class);'
safe:
  - 'Post::with([''user'' => fn ($query) => $query->withTrashed()])->get();'
  - '$query->where(''title'', ''like'', ''%Laravel%'');'
  - 'Post::withTrashed()->get();'
  - '$user->posts()->withTrashed()->get();'
links: https://laravel.com/docs/13.x/upgrade#global-scope-removal-in-nested-where-conditions
---

## What happens
A query has `withTrashed()` or `withoutGlobalScope()` inside of `where(function …)`. Laravel 12
ignored it there, so the list had no deleted rows. Laravel 13 uses it for the whole query, and the
deleted rows are in the list.

If you use a global scope to hide drafts, or the rows of other customers, look at these queries
before you update.

## Example
```php
Post::where(function ($query) {
    $query->withTrashed()->where('title', 'like', '%Laravel%');
})->pluck('title');
```

## Fix
1. Remove `withTrashed()` or `withoutGlobalScope()` from the inner function:

   ```php
   Post::where(function ($query) {
       $query->where('title', 'like', '%Laravel%');
   })->pluck('title');
   ```

Do you want the deleted rows? Then start the query with `Post::withTrashed()`, where everybody sees
it.

## Why it changed
The code asked for the deleted rows, but Laravel 12 ignored this without a word. Now the query does
what the code says.
