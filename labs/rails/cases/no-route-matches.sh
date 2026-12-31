entry=ruby/rails/no-route-matches

cause() {
  sed -i '/resources :posts/d' config/routes.rb
}

try() {
  visit /posts
}

fix_1_2() {
  bin/rails routes -g posts | shows 'No routes were found'
  sed -i 's/^Rails.application.routes.draw do/&\n  resources :posts/' config/routes.rb
}
