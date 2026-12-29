entry=ruby/rails/pending-migration

cause() {
  # As after a "git pull": the file is there, but the database doesn't have the change.
  bin/rails generate migration AddTextToPosts text:text
}

try() {
  visit /posts
}

fix() {
  bin/rails db:migrate
}
