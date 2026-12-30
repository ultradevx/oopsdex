entry=security/ruby/rails/sql-injection

unsafe() {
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
}

works() {
  start_rails
  page '/users?name=Ana' | shows ana@example.com
}

attack() {
  start_rails
  # Search for: x' or '1'='1
  page "/users?name=x'+or+'1'='1" | shows secret-boss@example.com
}

safe_1() {
  sed -i 's/User.where(.*/User.where(name: params[:name])/' app/controllers/users_controller.rb
}

safe_2() {
  sed -i 's/User.where(.*/User.where("name = ?", params[:name])/' app/controllers/users_controller.rb
}

safe_3() {
  # A search for a part of the name. SQLite needs the word ESCAPE.
  write app/controllers/users_controller.rb <<'E'
  class UsersController < ApplicationController
    def index
      users = User.where("name LIKE ? ESCAPE '\\'", "%#{User.sanitize_sql_like(params[:name])}%")
      render plain: users.map(&:email).join("\n")
    end
  end
E
}

safe_4() {
  sed -i 's/User.where(.*/User.find_by_sql(["SELECT * FROM users WHERE name = ?", params[:name]])/' app/controllers/users_controller.rb
}
