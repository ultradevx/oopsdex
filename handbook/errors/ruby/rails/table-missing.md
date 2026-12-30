---
title: Rails can't find this table
match:
  - 'Could not find table ''[^'']+'''
  - 'SQLite3::SQLException: no such table: '
example:
  - 'ActiveRecord::StatementInvalid (Could not find table ''posts''):'
  - 'ActiveRecord::StatementInvalid (SQLite3::SQLException: no such table: posts:'
links:
  - https://guides.rubyonrails.org/active_record_migrations.html
  - https://guides.rubyonrails.org/active_record_basics.html
---

## Cause
There is a model, but the database has no table for it. Mostly the migrations haven't run
yet.

## Fix
1. See which ones are missing: `bin/rails db:migrate:status`
   `down` means that it hasn't run.
2. Run them: `bin/rails db:migrate`
3. If only the tests fail, the test database is old:
   `bin/rails db:test:prepare`
4. On the server, run them there too: `RAILS_ENV=production bin/rails db:migrate`
   Each environment has its own database.
5. If there is no migration for this table, make one:
   `bin/rails generate migration CreatePosts title:string`
6. If all are `up`, compare the names. The model `Post` wants the table `posts`. If yours
   has another name, write it into the model: `self.table_name = "blog_posts"`
7. With SQLite, you may look at a new, empty file. Check the path in
   `config/database.yml`.
   In Docker, the file is gone with the container if there is no volume.

Don't run `db:reset` or `db:schema:load` on a server to fix this. They delete all data.
