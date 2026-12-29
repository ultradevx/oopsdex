# Ruby calls a method on nil

Tested on 2026-12-29 with Rails 8.1.4.1, Ruby 4.1.0.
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
# Nobody wrote a post yet. A page that isn't there must say so, with a 404.
start_rails
code=$(page /posts/42 -o page.html -w '%{http_code}')
echo "GET /posts/42: HTTP $code"
if [ "$code" != 404 ]; then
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

## 4. Apply the fix
````sh
sed -i 's/Post.find_by(id: params\[:id\])/Post.find(params[:id])/' app/controllers/posts_controller.rb
````

## 5. Run it again
The error is gone:
````text
GET /posts/42: HTTP 404
````
