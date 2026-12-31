---
title: Godot calls a function on a node that isn't there
match: 'Attempt to call function ''[^'']*'' in base ''[^'']*'' on a null instance'
example: 'SCRIPT ERROR: Attempt to call function ''play'' in base ''null instance'' on a null instance.'
links:
  - https://docs.godotengine.org/en/stable/tutorials/scripting/nodes_and_scene_instances.html
  - https://docs.godotengine.org/en/stable/tutorials/scripting/gdscript/gdscript_basics.html
---

## Cause
The object before the dot doesn't exist. Often `$Name` or `get_node()` found no node: the
path is wrong, or the code runs before the node is in the scene.

## Fix
1. Look one or two lines higher in the output. There, `Node not found: "AnimationPlayer"`
   tells you which path is wrong. The path starts at the node that has the script. For a
   deeper node, write all names: `$Player/Sprite`
2. The children of a node don't exist yet in `_init()`. Get them in `_ready()`, or with
   `@onready` (in Godot 3, it's `onready` without the `@`):
   ```gdscript
   @onready var sprite = $Player/Sprite

   func _ready():
       sprite.play("run")
   ```
3. Is it normal that the node is sometimes missing? Then check it first:
   ```gdscript
   var anim = get_node_or_null("AnimationPlayer")
   if anim:
       anim.play("run")
   ```
4. If the message says `previously freed`, the node was deleted with `free()` or
   `queue_free()`. Check it before you use it:
   ```gdscript
   if is_instance_valid(enemy):
       enemy.hide()
   ```
