# Ruby calls a method on nil

Tested on 2026-12-30 with Rails 8.1.4.1, Ruby 4.1.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write app/controllers/posts_controller.rb <<'E'
class PostsController < ApplicationController
  def show
    @post = Post.find_by(id: params[:id])
    render plain: "This is " + @post.title
  end
end
E
````

## 2. Run the app
````sh
# Nobody wrote a post yet.
start_rails
code=$(page /posts/42 -o page.html -w '%{http_code}')
echo "GET /posts/42: HTTP $code"
if [ "$code" = 500 ]; then
  grep -m1 -A6 'Error (' log/development.log
  return 1
fi
````

It fails with the real error:
````text
GET /posts/42: HTTP 500
NoMethodError (undefined method 'title' for nil):
app/controllers/posts_controller.rb:4:in 'PostsController#show'
````

## 3. What Oopsdex says
````text
❌ Ruby calls a method on nil
   undefined method 'title' for nil):
````

## 4. Step 2 of the fix

> 2. If it must be there, stop early. In Rails, `find` shows a 404 page if there is nothing,
>    but `find_by` gives `nil`:
>    `@post = Post.find(params[:id])`

````sh
# Now the answer is a page with the number 404, and not a crash.
sed -i 's/Post.find_by(id: params\[:id\])/Post.find(params[:id])/' app/controllers/posts_controller.rb
````

Ran with Rails 8.1.4.1, Ruby 4.1.0.
The error is gone:
````text
GET /posts/42: HTTP 404
````

## 5. Step 3 of the fix

> 3. If it may be missing, use `&.`. It then gives `nil` instead of an error:
>    `user&.name || "Guest"`

````sh
sed -i 's/@post.title/(@post\&.title || "an empty page")/' app/controllers/posts_controller.rb
````

Ran with Rails 8.1.4.1, Ruby 4.1.0.
The error is gone:
````text
GET /posts/42: HTTP 200
````
