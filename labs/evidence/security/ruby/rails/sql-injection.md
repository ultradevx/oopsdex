# A Ruby variable is put directly into an SQL query

Tested on 2026-12-29 with Rails 8.1.4.1, Ruby 4.1.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The unsafe code
````sh
add_users
write app/controllers/users_controller.rb <<'E'
class UsersController < ApplicationController
  def index
    users = User.where("name = '#{params[:name]}'")
    render plain: users.map(&:email).join("\n")
  end
end
E
sed -i 's/^Rails.application.routes.draw do/&\n  resources :users/' config/routes.rb
````

## 2. Attack it
````sh
start_rails
# Search for: x' or '1'='1
page "/users?name=x'+or+'1'='1" | shows secret-boss@example.com
````

The attack works:
````text
ana@example.com
secret-boss@example.com
````

## 3. What Oopsdex finds
````text
app/controllers/users_controller.rb:3
  users = User.where("name = '#{params[:name]}'")
````

## 4. The safe code
````sh
sed -i 's/User.where(.*/User.where(name: params[:name])/' app/controllers/users_controller.rb
````

## 5. Attack it again
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
````
