entry=security/ruby/shell-command

unsafe() {
  write app/controllers/lookup_controller.rb <<'E'
  require "open3"

  class LookupController < ApplicationController
    def index
      output, status = Open3.capture2e("getent hosts #{params[:host]}")
      render plain: output
    end
  end
E
  sed -i 's/^Rails.application.routes.draw do/&\n  get "lookup", to: "lookup#index"/' config/routes.rb
}

works() {
  start_rails
  page '/lookup?host=localhost' | shows localhost
}

attack() {
  start_rails
  # Look up: localhost; echo hacked-$((40+2))
  page '/lookup?host=localhost;echo+hacked-$((40%2B2))' -g | shows hacked-42
}

safe_2() {
  sed -i 's/Open3.capture2e(.*/Open3.capture2e("getent", "hosts", params[:host])/' app/controllers/lookup_controller.rb
}

safe_4() {
  sed -i 's/#{params\[:host\]}/#{Shellwords.escape(params[:host])}/' app/controllers/lookup_controller.rb
}
