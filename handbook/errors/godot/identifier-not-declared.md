---
title: Godot doesn't know this name in the script
match: '[Ii]dentifier "[^"]*" (?:not|isn''t) declared in the current scope'
example:
  - 'SCRIPT ERROR: Parse Error: Identifier "velocity" not declared in the current scope.'
  - 'SCRIPT ERROR: Parse Error: The identifier "velocity" isn''t declared in the current scope.'
links:
  - https://docs.godotengine.org/en/stable/tutorials/scripting/gdscript/gdscript_basics.html
  - https://docs.godotengine.org/en/stable/tutorials/scripting/singletons_autoload.html
---

## Cause
The script uses a name that doesn't exist at this place. It has a typo, it was made inside
another block, or it belongs to another type of node.

## Fix
1. Check the spelling. `Speed` and `speed` are two names.
2. `velocity` and `move_and_slide()` only exist in some nodes, like `CharacterBody2D`. The
   first line of the script must say so, and the node in the scene must have this type:
   ```gdscript
   extends CharacterBody2D

   func _physics_process(delta):
       velocity.y += 10 * delta
       move_and_slide()
   ```
   In Godot 3, the node is called `KinematicBody2D`. You make `velocity` yourself, with
   `var velocity = Vector2()`, and write `velocity = move_and_slide(velocity)`.
3. A variable made inside `if`, `for` or a function only exists there. Make it before:
   ```gdscript
   var speed = 0
   if running:
       speed = 10
   print(speed)
   ```
4. If it's your own global script, open **Project > Project Settings > Globals**, and add
   it under **Autoload**. The name there must be the same as in your code. Before
   Godot 4.3, **Autoload** is directly in the **Project Settings**.
