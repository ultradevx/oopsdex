---
title: Godot can't change physics inside a physics signal
match:
  - 'Can''t change this state while flushing queries'
  - 'Function blocked during in/out signal'
example:
  - 'ERROR: Can''t change this state while flushing queries. Use call_deferred() or set_deferred() to change monitoring state instead.'
  - 'ERROR: Function blocked during in/out signal. Use set_deferred("monitoring", true/false).'
links:
  - https://docs.godotengine.org/en/stable/classes/class_object.html
  - https://docs.godotengine.org/en/stable/tutorials/physics/using_area_2d.html
---

## Cause
A signal like `body_entered` comes while Godot still calculates the physics. At this
moment, you can't switch a collision shape or an area on or off, or add a new one.

## Fix
Do it a moment later, when the physics is done.

1. To change a property, use `set_deferred()` with its name in quotes:
   ```gdscript
   func _on_body_entered(_body):
       $CollisionShape2D.set_deferred("disabled", true)
   ```
   For an area, it's `set_deferred("monitoring", false)`.
2. To add a node that has a collision shape, like a coin or a bullet:
   ```gdscript
   get_parent().call_deferred("add_child", coin)
   ```

The message isn't only a warning. The shape stays on, even if `disabled` is `true` after
your line.
