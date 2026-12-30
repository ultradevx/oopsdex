---
title: Rails has no gem for your database
match:
  - 'Specified ''[^'']+'' for database adapter, but the gem is not loaded'
  - 'Error loading the ''[^'']+'' Active Record adapter\. Missing a gem'
example:
  - 'Specified ''mysql2'' for database adapter, but the gem is not loaded. Add `gem ''mysql2''` to your Gemfile'
  - 'Error loading the ''mysql2'' Active Record adapter. Missing a gem it depends on? mysql2 is not part of the bundle.'
links:
  - https://guides.rubyonrails.org/configuring.html#configuring-a-database
  - https://bundler.io/guides/gemfile.html
---

## Cause
`config/database.yml` says which kind of database you use. The gem that talks to it isn't
in your project, or has a version that doesn't fit.

## Fix
1. Look at `adapter:` in `config/database.yml`. If it's the wrong one, correct it.
   `mysql2` is for MySQL and MariaDB, `postgresql` for PostgreSQL, and `sqlite3` for
   SQLite.
2. Add the gem:
   `bundle add mysql2`
   For `postgresql`, the gem is called `pg`. For `sqlite3`, it's `sqlite3`.
3. If `bundle add` can't build it, the files of the database are missing. On Ubuntu and
   Debian, `sudo apt install default-libmysqlclient-dev` helps for `mysql2`, and
   `sudo apt install libpq-dev` for `pg`.
4. If it's in the `Gemfile`, look whether it's in a `group`. A gem in
   `group :development` isn't there on the server. Move it out of the group.
5. If the message has another version in it, like `sqlite3 (~> 2.1)`, write this version
   in the `Gemfile`, and run `bundle update sqlite3`

After that, restart the server.
