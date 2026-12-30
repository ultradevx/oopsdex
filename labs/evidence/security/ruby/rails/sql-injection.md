# A Ruby variable is put directly into an SQL query

Tested on 2026-12-30 with Rails 8.1.4.1, Ruby 4.1.0.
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

## 4. Step 1 of the fix

> 1. Pass the value by name. Rails then makes it safe:
>    `User.where(name: params[:name])`

````sh
sed -i 's/User.where(.*/User.where(name: params[:name])/' app/controllers/users_controller.rb
````

Ran with Rails 8.1.4.1, Ruby 4.1.0.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
````

## 5. Step 2 of the fix

> 2. If you need more than "is the same", write `?` and pass the value after a comma:
>    `User.where("age > ?", params[:age])`

````sh
sed -i 's/User.where(.*/User.where("name = ?", params[:name])/' app/controllers/users_controller.rb
````

Ran with Rails 8.1.4.1, Ruby 4.1.0.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
````

## 6. Step 3 of the fix

> 3. To search for a part of a text, clean `%` and `_` too:
>    ```ruby
>    User.where("name LIKE ?", "%#{User.sanitize_sql_like(name)}%")
>    ```
>    With SQLite, write `LIKE ? ESCAPE '\\'`, or it finds nothing when there is a `%`.

````sh
# A search for a part of the name. SQLite needs the word ESCAPE.
write app/controllers/users_controller.rb <<'E'
class UsersController < ApplicationController
  def index
    users = User.where("name LIKE ? ESCAPE '\\'", "%#{User.sanitize_sql_like(params[:name])}%")
    render plain: users.map(&:email).join("\n")
  end
end
E
````

Ran with Rails 8.1.4.1, Ruby 4.1.0.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
````

## 7. Step 4 of the fix

> 4. For `find_by_sql`, pass a list:
>    `User.find_by_sql(["SELECT * FROM users WHERE id = ?", id])`

````sh
sed -i 's/User.where(.*/User.find_by_sql(["SELECT * FROM users WHERE name = ?", params[:name]])/' app/controllers/users_controller.rb
````

Ran with Rails 8.1.4.1, Ruby 4.1.0.
The attack fails, the app still works, and Oopsdex no longer reports the code:
````text
````
