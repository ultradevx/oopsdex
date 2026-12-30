# Rails has no route for this address

Tested on 2026-12-30 with Rails 8.1.4.1, Ruby 4.1.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
sed -i '/resources :posts/d' config/routes.rb
````

## 2. Run the app
````sh
visit /posts
````

It fails with the real error:
````text
GET /posts: HTTP 404
ActionController::RoutingError (No route matches [GET] "/posts"):
````

## 3. What Oopsdex says
````text
❌ Rails has no route for this address
   No route matches [GET] "/posts"):
````

## 4. Steps 1 and 2 of the fix

> 1. See which routes you have: `bin/rails routes`
>    To search in them: `bin/rails routes -g posts`

> 2. If it's missing, add it in `config/routes.rb`:
>    `resources :posts`
>    With `only: [:index]`, all others are left out. Add the one you need.

````sh
bin/rails routes -g posts | shows 'No routes were found'
sed -i 's/^Rails.application.routes.draw do/&\n  resources :posts/' config/routes.rb
````

Ran with Rails 8.1.4.1, Ruby 4.1.0.
The error is gone:
````text
GET /posts: HTTP 200
````
