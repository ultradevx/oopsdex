# Ruby on Rails can't find a class or module

Tested on 2026-12-30 with Rails 8.1.4.1, Ruby 4.1.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# The name of the file has no "s", but the class in it is PostsController.
mv app/controllers/posts_controller.rb app/controllers/post_controller.rb
````

## 2. Run the app
````sh
visit /posts
````

It fails with the real error:
````text
GET /posts: HTTP 500
Caused by: NameError (uninitialized constant PostsController)
Information for: ActionDispatch::MissingController (uninitialized constant PostsController):
actionpack (8.1.4.1) lib/action_dispatch/http/request.rb:101:in 'ActionDispatch::Request#controller_class_for'
actionpack (8.1.4.1) lib/action_dispatch/http/request.rb:90:in 'ActionDispatch::Request#controller_class'
actionpack (8.1.4.1) lib/action_dispatch/routing/route_set.rb:61:in 'ActionDispatch::Routing::RouteSet::Dispatcher#controller'
````

## 3. What Oopsdex says
````text
❌ Ruby on Rails can't find a class or module
   uninitialized constant PostsController)
````

## 4. Steps 1 and 2 of the fix

> 1. Compare the file and the class. `PostsController` must be in
>    `app/controllers/posts_controller.rb`, and `Admin::PostsController` in
>    `app/controllers/admin/posts_controller.rb`.

> 2. Let Rails check all names: `bin/rails zeitwerk:check`

````sh
mv app/controllers/post_controller.rb app/controllers/posts_controller.rb
bin/rails zeitwerk:check
````

Ran with Rails 8.1.4.1, Ruby 4.1.0.
The error is gone:
````text
GET /posts: HTTP 200
````
