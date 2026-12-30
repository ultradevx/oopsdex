---
title: Godot uses a property of a variable that is null
match:
  - 'Invalid [gs]et index ''[^'']*'' \(on base: ''(?:Nil|null instance|previously freed)'
  - 'Invalid (?:access to|assignment of) property or key ''[^'']*'' .*on a base object of type ''(?:Nil|null instance|previously freed)'
example:
  - 'SCRIPT ERROR: Invalid get index ''position'' (on base: ''Nil'').'
  - 'SCRIPT ERROR: Invalid access to property or key ''position'' on a base object of type ''Nil''.'
links:
  - https://docs.godotengine.org/en/stable/tutorials/scripting/gdscript/gdscript_basics.html
  - https://docs.godotengine.org/en/stable/classes/class_object.html
---

## Cause
The variable before the dot is empty (`null`), so it has no `position` or other property.
It was never set, `$Name` found no node, or the node was deleted.

## Fix
1. The line below the message names the file and the line, like `res://main.gd:4`. Look at
   the variable before the dot there, and give it a value first:
   ```gdscript
   @onready var target = $Player

   func _ready():
       print(target.position)
   ```
2. For `@export var target: Node2D`, click the node with the script, and choose a node for
   `Target` in the Inspector. It's empty until you do that.
3. `null instance` means that `$Name` found no node. Correct the path. The line
   `Node not found` above shows it.
4. `previously freed` means that the node was deleted. Check it before you use it:
   ```gdscript
   if is_instance_valid(enemy):
       print(enemy.position)
   ```
5. If the variable may be empty, check it with `if target:`.
