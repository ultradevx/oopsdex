---
title: WordPress calls a function that doesn't exist
match: 'must be a valid callback, (?:function "[^"]+" not found|class "?[\w\\]+"? (?:not found|does not have a method))'
example:
  - 'PHP Fatal error:  Uncaught TypeError: call_user_func_array(): Argument #1 ($callback) must be a valid callback, function "shop_header" not found or invalid function name'
  - 'PHP Fatal error:  Uncaught TypeError: call_user_func_array(): Argument #1 ($callback) must be a valid callback, class "Shop" not found'
links:
  - https://developer.wordpress.org/reference/functions/add_action/
  - https://developer.wordpress.org/plugins/hooks/actions/
---

## Cause
A theme or a plugin told WordPress with `add_action()` or `add_filter()` to call the
function in the message. When WordPress wanted to call it, it wasn't there.

## Fix
1. Search for the name in `wp-content`:
   `grep -rn "shop_header" wp-content/themes wp-content/plugins`
2. If you only find it in `add_action()`, the function is gone or has another name.
   Correct the name, or delete this line.
3. If the function is in another file, load this file first: `require_once`
4. For a method in a class, a text isn't enough. Inside the class, write:
   `add_action('init', [$this, 'start']);`
   With a namespace, use `__NAMESPACE__ . '\shop_header'`
5. If the code isn't yours, update the plugin or the theme.

If you can't get into the dashboard, rename the folder of the plugin in
`wp-content/plugins`. WordPress then switches it off, and nothing in it is deleted.
