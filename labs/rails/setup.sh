# The newest Rails, exactly as "rails new" makes a project, with an SQLite database and one page.
export RAILS_ENV=${RAILS_ENV:-development} BUNDLE_JOBS=4 DISABLE_BOOTSNAP_LOAD_PATH_CACHE=1

setup() {
  gem install rails --no-document
  # Without the parts that the cases don't need, so it is made faster.
  rails new . --name shop --skip-git --skip-kamal --skip-docker --skip-system-test --skip-ci
  bin/rails generate scaffold Post title:string
  bin/rails generate model User name:string email:string
  bin/rails db:migrate
}

versions() {
  bin/rails --version
  ruby -e 'puts "Ruby #{RUBY_VERSION}"'
}

start_rails() { serve bin/rails server --port "$PORT" --binding 127.0.0.1; }

# visit <path> [curl options] opens a page. If it fails, it prints the error from the log.
visit() {
  : > log/development.log
  start_rails
  local code
  code=$(page "$@" -o page.html -w '%{http_code}')
  echo "GET $1: HTTP $code"
  if [ "$code" -ge 400 ]; then
    grep -m1 -A6 'Error (' log/development.log
    return 1
  fi
}

# add_users puts two users into the database.
add_users() {
  bin/rails runner 'User.create!(name: "Ana", email: "ana@example.com"); User.create!(name: "Boss", email: "secret-boss@example.com")'
}
