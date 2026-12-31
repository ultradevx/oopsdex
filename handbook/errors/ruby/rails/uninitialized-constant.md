---
title: Ruby can't find a class or module
match: 'uninitialized constant \S+'
example:
  - 'main.rb:3:in ''<main>'': uninitialized constant JSON (NameError)'
  - 'NameError (uninitialized constant PostsController):'
  - 'uninitialized constant ActiveSupport::LoggerThreadSafeLevel::Logger (NameError)'
links:
  - https://guides.rubyonrails.org/autoloading_and_reloading_constants.html
  - https://guides.rubyonrails.org/routing.html
---

## Cause
A name with a capital letter, like `PostsController`, is a class or a module. Rails looks
for it in a file with the same name in small letters, and didn't find it there.
In a script without Rails, nothing has loaded the file with this name yet.

## Fix
1. In a script without Rails, load what you use at the top, like `require "json"` or
   `require_relative "user"`, and write the name with the same
   capital letters. The next steps are for Rails.
2. Compare the file and the class. `PostsController` must be in
   `app/controllers/posts_controller.rb`, and `Admin::PostsController` in
   `app/controllers/admin/posts_controller.rb`.
3. Let Rails check all names: `bin/rails zeitwerk:check`
4. Controllers have the plural, `PostsController`, and models the singular, `Post`.
5. If the file isn't there at all, make it: `bin/rails generate controller Posts index`
6. If the name is from a gem, add it to the `Gemfile`, run `bundle install` and start the
   server again. If the gem is only in `group :development`, a server doesn't have it.
7. For your own files in `lib`, add this to `config/application.rb` (Rails 7.1 and newer):
   `config.autoload_lib(ignore: %w[assets tasks])`
8. If it says `LoggerThreadSafeLevel::Logger`, your Rails is older than 7.1, and a gem
   that it uses has changed. Update Rails. Until then, write this as the first line of
   `config/boot.rb`: `require "logger"`
