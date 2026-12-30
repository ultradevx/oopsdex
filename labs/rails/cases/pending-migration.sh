entry=ruby/rails/pending-migration

cause() {
  # As after a "git pull": the file is there, but the database doesn't have the change.
  bin/rails generate migration AddTextToPosts text:text
}

try() {
  visit /posts
}

fix_1_2() {
  # "down" means that it didn't run yet, and "up" that it did.
  bin/rails db:migrate:status | grep 'down .*Add text to posts'
  bin/rails db:migrate
  bin/rails db:migrate:status | grep 'up .*Add text to posts'
}
