entry=ruby/rails/uninitialized-constant

cause() {
  # The name of the file has no "s", but the class in it is PostsController.
  mv app/controllers/posts_controller.rb app/controllers/post_controller.rb
}

try() {
  visit /posts
}

fix_1_2() {
  mv app/controllers/post_controller.rb app/controllers/posts_controller.rb
  bin/rails zeitwerk:check
}
