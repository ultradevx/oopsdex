# Rails has database changes that didn't run yet

Tested on 2026-12-30 with Rails 8.1.4.1, Ruby 4.1.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# As after a "git pull": the file is there, but the database doesn't have the change.
bin/rails generate migration AddTextToPosts text:text
````

## 2. Run the app
````sh
visit /posts
````

It fails with the real error:
````text
GET /posts: HTTP 500
ActiveRecord::PendingMigrationError (
Migrations are pending. To resolve this issue, run:
        bin/rails db:migrate
You have 1 pending migration:
````

## 3. What Oopsdex says
````text
❌ Rails has database changes that didn't run yet
   ActiveRecord::PendingMigrationError (
````

## 4. Steps 1 and 2 of the fix

> 1. Run the changes: `bin/rails db:migrate`

> 2. Load the page again. To see what has run, use `bin/rails db:migrate:status`. `down`
>    means that it didn't run yet.

````sh
# "down" means that it didn't run yet, and "up" that it did.
bin/rails db:migrate:status | grep 'down .*Add text to posts'
bin/rails db:migrate
bin/rails db:migrate:status | grep 'up .*Add text to posts'
````

Ran with Rails 8.1.4.1, Ruby 4.1.0.
The error is gone:
````text
GET /posts: HTTP 200
````
