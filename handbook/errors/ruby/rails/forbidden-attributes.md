---
title: Rails doesn't allow these form values yet
match: 'ActiveModel::ForbiddenAttributesError'
example: 'ActiveModel::ForbiddenAttributesError (ActiveModel::ForbiddenAttributesError):'
links:
  - https://guides.rubyonrails.org/action_controller_overview.html#strong-parameters
  - https://api.rubyonrails.org/classes/ActionController/Parameters.html
---

## Cause
Your code gives everything from the form to the model, like `Post.create(params[:post])`.
A stranger could add more fields to it, like `admin`. So you must say which ones are
allowed.

## Fix
1. Write a method for this at the end of the controller, and list the fields:
   ```ruby
   private

   def post_params
     params.expect(post: [:title, :body])
   end
   ```
   Before Rails 8, write `params.require(:post).permit(:title, :body)`
2. Use it everywhere instead of `params[:post]`:
   `Post.create(post_params)` and `@post.update(post_params)`
3. For a field with several values, like checkboxes, add `[]`: `tag_ids: []`
4. If a value then isn't saved, it's missing in the list. The log says
   `Unpermitted parameter`.

Don't use `permit!`. It allows everything, and somebody can then make themselves an admin.
Never put fields like `admin`, `role` or `user_id` in the list. Set them in your own code.
