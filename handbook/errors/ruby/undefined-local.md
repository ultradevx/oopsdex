---
title: Ruby doesn't know this name
match: 'undefined local variable or method [`'']\w+[?!]?'' for'
example:
  - 'NameError (undefined local variable or method ''item'' for an instance of OrdersController):'
  - 'undefined local variable or method `item'' for main:Object (NameError)'
links:
  - https://docs.ruby-lang.org/en/master/syntax/assignment_rdoc.html
  - https://guides.rubyonrails.org/action_view_overview.html
---

## Cause
Your code uses the name in the message, but there is no variable and no method with this
name at this place.

## Fix
1. Check the spelling. Ruby often adds `Did you mean?` with the right name.
2. A method doesn't see the variables outside of it. Pass the value in:
   ```ruby
   def show(item)
     puts item
   end
   ```
3. A variable made inside a block, like `each do ... end`, is gone after `end`. Set it
   before the block: `total = 0`
4. In Rails, a view only sees variables with `@`. Write `@item = ...` in the controller,
   and `@item` in the view.
5. In a partial, pass it on: `<%= render "item", item: @item %>`
6. If you meant a text, the quotes are missing: `"item"`
7. If it's the name of a column, the table may not have it. Look in `db/schema.rb`.
