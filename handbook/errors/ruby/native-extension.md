---
title: A gem couldn't be built on your computer
match: 'Failed to build gem native extension'
example: 'ERROR: Failed to build gem native extension.'
links:
  - https://guides.rubygems.org/gems-with-extensions/
  - https://guides.rubyonrails.org/install_ruby_on_rails.html
---

## Cause
A part of this gem is written in C. It has to be built on your computer, and something for
that is missing. The real reason is further down in the output.

## Fix
1. Read the lines below the message. Look for the first one with `missing`, `not found` or
   `error:`. If there is only the name of a file, `mkmf.log`, open that file.
2. If there is no compiler at all (`make: not found`, `gcc: not found`), or `ruby.h` is
   missing:
   - Ubuntu and Debian: `sudo apt install build-essential ruby-dev`
   - Mac: `xcode-select --install`
   - Windows: `ridk install`
3. Often the files of a library are missing. On Ubuntu and Debian:
   - `pg`: `sudo apt install libpq-dev`
   - `mysql2`: `sudo apt install default-libmysqlclient-dev`
   - `sqlite3`: `sudo apt install libsqlite3-dev`
   - `psych`: `sudo apt install libyaml-dev`
4. If it's an `error:` in the C code, the gem is often too old for your Ruby. Get a newer
   one: `bundle update name-of-the-gem`
5. In Docker, install these packages in the `Dockerfile`, before `bundle install`.

Don't use `sudo gem install`. The problem stays, and the files then belong to `root`.
