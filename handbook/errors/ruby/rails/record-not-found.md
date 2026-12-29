---
title: Rails didn't find this row in the database
match: 'Couldn''t find [\w:]+ with(?:out an ID| ''| \[| an out of range value)'
example:
  - 'ActiveRecord::RecordNotFound (Couldn''t find Post with ''id''=5):'
  - 'ActiveRecord::RecordNotFound (Couldn''t find Post without an ID):'
links:
  - https://guides.rubyonrails.org/active_record_querying.html#find
  - https://guides.rubyonrails.org/action_controller_advanced_topics.html
---

## Cause
`Post.find(5)` wants exactly this row, and it isn't there. On the server, the visitor then
gets a 404 page. That is often right, because somebody opened an old link.

## Fix
1. Look if it's there: `bin/rails runner 'p Post.find_by(id: 5)'`
   `nil` means no.
2. If it was deleted, nothing is broken. If your own page has a link to it, remove the
   link.
3. If it says `without an ID`, `params[:id]` is empty. With `resources :comments` inside
   of `resources :posts`, the post is in `params[:post_id]`.
4. If you see more in the message, like `[WHERE "posts"."user_id" = ?]`, the row may
   exist, but not for this user. This is good, and protects other people's data. Don't
   remove it.
5. If it's fine that there is none, use `find_by`. It gives `nil`:
   `post = Post.find_by(id: params[:id])`
   Then you must ask `if post` each time.
6. In a background job, the row may have been deleted before the job ran:
   `discard_on ActiveJob::DeserializationError`
