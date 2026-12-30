---
title: An end is missing in your Ruby file
match:
  - 'unexpected end-of-input'
  - 'Unmatched keyword, missing [`'']end'''
example:
  - 'app.rb:14: syntax error, unexpected end-of-input, expecting `end'''
  - '   ^ unexpected end-of-input, assuming it is closing the parent top level context'
  - 'Unmatched keyword, missing `end'' ?'
links:
  - https://docs.ruby-lang.org/en/master/syntax/control_expressions_rdoc.html
  - https://github.com/ruby/syntax_suggest
---

## Cause
Ruby came to the end of the file, but something is still open. Each `def`, `if`, `do`,
`class`, `case` and `begin` needs its own `end`.

## Fix
1. Don't look at the last line. The place is further up. Let Ruby help you:
   `ruby -wc app.rb`
   A line like `mismatched indentations at 'end' with 'if' at 2` means that the `if` in
   line 2 has no `end`.
2. Newer versions also show the part of the file with `>` in front. Look there first.
3. If you don't see it, let your editor set the spaces at the start of the lines. From the
   missing `end` on, everything stands too far to the right.
4. Look for a `(`, `[`, `{` or a quote `"` that nobody closed. This gives the same
   message.
5. In an `.erb` file, a block needs `<% end %>` too. `<% @posts.each do |post| %>` opens
   one.
6. An `if` at the end of a line needs no `end`: `return if name.nil?`
