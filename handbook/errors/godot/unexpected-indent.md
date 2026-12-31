---
title: A line in a Godot script starts too far to the right
match:
  - 'Unexpected "Indent" in class body'
  - 'Expected statement, found "Indent" instead'
  - 'Parse Error: Unexpected indentation'
example:
  - 'SCRIPT ERROR: Parse Error: Unexpected "Indent" in class body.'
  - 'SCRIPT ERROR: Parse Error: Expected statement, found "Indent" instead.'
  - 'SCRIPT ERROR: Parse Error: Unexpected indentation.'
links: https://docs.godotengine.org/en/stable/tutorials/scripting/gdscript/gdscript_basics.html
---

## Cause
A line starts with more spaces or tabs than the line above it allows. GDScript uses them
to see what belongs together. With `in class body`, the line is outside of a function.
Often it was copied, or the `func` line above it is missing.

## Fix
1. Go to the line in the message, like `res://main.gd:3`. If it doesn't belong to a
   function, remove the spaces or tabs at its start:
   ```gdscript
   var speed = 10
   var health = 5
   ```
2. If it does belong to a function, look at the `func` line above. It must be there,
   without a `#` in front:
   ```gdscript
   func _ready():
       print("hi")
   ```
3. Inside a function, a line starts further right only after a line that ends with `:`,
   like `if running:`. If not, start it at the same place as the line above.
4. Use only tabs or only spaces in one file, not both. In the script editor of Godot 4,
   **Edit > Indentation > Convert Indent to Tabs** changes all spaces at once. In Godot 3,
   it's directly in the **Edit** menu.
