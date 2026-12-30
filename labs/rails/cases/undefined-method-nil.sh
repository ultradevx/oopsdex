entry=ruby/undefined-method-nil

cause() {
  write app/controllers/posts_controller.rb <<'E'
  class PostsController < ApplicationController
    def show
      @post = Post.find_by(id: params[:id])
      render plain: "This is " + @post.title
    end
  end
E
}

try() {
  # Nobody wrote a post yet.
  start_rails
  code=$(page /posts/42 -o page.html -w '%{http_code}')
  echo "GET /posts/42: HTTP $code"
  if [ "$code" = 500 ]; then
    grep -m1 -A6 'Error (' log/development.log
    return 1
  fi
}

works() {
  bin/rails runner 'Post.create!(id: 1, title: "our first post")'
  start_rails
  page /posts/1 | shows 'This is our first post'
}

fix_2() {
  # Now the answer is a page with the number 404, and not a crash.
  sed -i 's/Post.find_by(id: params\[:id\])/Post.find(params[:id])/' app/controllers/posts_controller.rb
}

fix_3() {
  sed -i 's/@post.title/(@post\&.title || "an empty page")/' app/controllers/posts_controller.rb
}
