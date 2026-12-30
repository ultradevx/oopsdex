---
title: An Elixir map doesn't have this key
match: '\(KeyError\) key .+ not found'
example:
  - '** (KeyError) key :name not found in: %{age: 3}'
  - '** (KeyError) key :name not found in:'
  - '** (KeyError) key :name not found'
links:
  - https://hexdocs.pm/elixir/KeyError.html
  - https://hexdocs.pm/elixir/Map.html
---

## Cause
`user.name`, `Map.fetch!` and `%{user | name: "Ann"}` only work if the key exists. The
message shows the data, so you can see which keys it has.

## Fix
1. Compare the kind of key. `"name"` and `:name` are different keys. Data from JSON and
   from web forms has text keys: `params["name"]`
2. If the key can be missing, use a default: `Map.get(user, :name, "Guest")`
3. To add a new key, use `Map.put(user, :name, "Ann")`. The form `%{user | ...}` only
   changes keys that are already there.
4. If the data is a struct like `%User{}`, add the field to its `defstruct` or schema.
5. If the data in the message is `nil`, the variable itself is `nil`. Find out why it is
   empty.

Don't turn text from users into atoms with `String.to_atom`. Atoms stay in memory
forever, so this can stop your app.
