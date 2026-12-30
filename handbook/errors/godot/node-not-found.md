---
title: Godot finds no node at this path
match: 'Node not found: "[^"]*" \((?:relative to|absolute path attempted from) '
example:
  - 'ERROR: Node not found: "AnimationPlayer" (relative to "/root/Main").'
  - 'ERROR: (Node not found: "AnimationPlayer" (relative to "/root/Main").)'
  - 'ERROR: Node not found: "/root/Global" (absolute path attempted from "/root/Main").'
links:
  - https://docs.godotengine.org/en/stable/tutorials/scripting/nodes_and_scene_instances.html
  - https://docs.godotengine.org/en/stable/tutorials/scripting/scene_unique_nodes.html
---

## Cause
`$Name` or `get_node()` looks for a path, and no node is there. The second path in the
message is the node where the search starts: it's the node that has the script. Only a
path that begins with `/root` starts at the top of the whole tree.

## Fix
1. See which nodes really exist. Write this line before the one that fails:
   `print_tree_pretty()`
2. Compare the names with your path. Capital letters count, and every level is needed:
   `$Player/Sprite`, not `$Sprite`. `..` goes one level up: `$"../Coin"`
   A name with a space needs quotes: `$"Big Enemy"`
3. If you often move the node around, give it a name that works from everywhere in the
   scene. Right-click it, choose **Access as Unique Name**, and write `%Sprite`.
4. A node that you make in code only gets a clear name if you set it:
   ```gdscript
   var enemy = Node2D.new()
   enemy.name = "Enemy"
   add_child(enemy)
   ```
5. In `_init()`, the children don't exist yet. Use `_ready()`.

`get_node_or_null()` gives `null` without this message. Only use it when the node may
really be missing. Otherwise, the next line fails instead.
