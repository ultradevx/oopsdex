---
title: Godot calls a method on a variable that is null
match:
  - 'Cannot call method ''[^'']*'' on a null value'
  - 'Nonexistent function ''[^'']*'' in base ''Nil'''
example:
  - 'SCRIPT ERROR: Cannot call method ''get_node'' on a null value.'
  - 'SCRIPT ERROR: Invalid call. Nonexistent function ''play'' in base ''Nil''.'
links:
  - https://docs.godotengine.org/en/stable/tutorials/scripting/gdscript/gdscript_basics.html
  - https://docs.godotengine.org/en/stable/tutorials/scripting/nodes_and_scene_instances.html
---

## Cause
The variable or the result before the dot is empty (`null`). It was never set, or a
function like `get_first_node_in_group()` found nothing.

## Fix
1. The line below the message names the file and the line. If a variable is before the
   dot, give it a value first. For a node of the scene:
   ```gdscript
   @onready var sprite = $Player/Sprite

   func _ready():
       sprite.play("run")
   ```
   `var sprite: AnimatedSprite2D` alone only names the type. The variable is still empty.
2. If a function is before the dot, keep its result and check it:
   ```gdscript
   var enemy = get_tree().get_first_node_in_group("enemies")
   if enemy:
       print(enemy.get_node("Sprite"))
   ```
3. For `@export var sprite: AnimatedSprite2D`, choose the node in the Inspector.
