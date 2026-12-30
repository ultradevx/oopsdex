---
title: Rails can't find the view for this page
match:
  - 'ActionView::MissingTemplate'
  - 'is missing a template for request formats?: '
example:
  - 'ActionView::MissingTemplate (Missing template posts/show with {:locale=>[:en], :formats=>[:html]'
  - 'ActionController::MissingExactTemplate (PostsController#show is missing a template for request formats: text/html):'
links:
  - https://guides.rubyonrails.org/layouts_and_rendering.html
  - https://guides.rubyonrails.org/action_view_overview.html
---

## Cause
At the end of an action, Rails shows the view with the same name. This file isn't there,
or it's for another format.

## Fix
1. Make the file. For `posts/show` or `PostsController#show`, it is
   `app/views/posts/show.html.erb`
   The folder is the name of the controller, mostly with an `s`.
2. If it's there, check the name letter by letter. `show.erb` or `Show.html.erb` are
   wrong.
   On a Mac it may work and on the server not, because Linux tells big from small letters.
3. If the action only does something, like saving, send the visitor on:
   `redirect_to posts_path`
   Or answer with nothing: `head :no_content`
4. Look at the format in the message. If it's `:json`, somebody asked for JSON. Answer
   with it: `render json: @post`
5. If the form had a mistake, show it again with its real name:
   `render :new, status: 422`
   For a partial, the file starts with `_`, but the name in `render` doesn't.
