# Rails has database changes that didn't run yet

Tested on 2026-12-29 with Rails 8.1.4.1, Ruby 4.1.0.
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

## 4. Apply the fix
````sh
bin/rails db:migrate
````

## 5. Run it again
The error is gone:
````text
GET /posts: HTTP 200
````
