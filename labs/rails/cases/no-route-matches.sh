entry=ruby/rails/no-route-matches

cause() {
  sed -i '/resources :posts/d' config/routes.rb
}

try() {
  visit /posts
}

fix() {
  sed -i 's/^Rails.application.routes.draw do/&\n  resources :posts/' config/routes.rb
  bin/rails routes -g posts
}
