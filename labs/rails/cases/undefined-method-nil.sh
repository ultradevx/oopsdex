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
  # Nobody wrote a post yet. A page that isn't there must say so, with a 404.
  start_rails
  code=$(page /posts/42 -o page.html -w '%{http_code}')
  echo "GET /posts/42: HTTP $code"
  if [ "$code" != 404 ]; then
    grep -m1 -A6 'Error (' log/development.log
    return 1
  fi
}

fix() {
  sed -i 's/Post.find_by(id: params\[:id\])/Post.find(params[:id])/' app/controllers/posts_controller.rb
}
