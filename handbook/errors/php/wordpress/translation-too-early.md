---
title: A plugin or theme loads its translation too early
match: 'Translation loading for the (?:<code>)?[\w-]+(?:</code>)? domain was triggered too early'
example: 'PHP Notice:  Function _load_textdomain_just_in_time was called <strong>incorrectly</strong>. Translation loading for the <code>shop</code> domain was triggered too early.'
links:
  - https://make.wordpress.org/core/2024/10/21/i18n-improvements-6-7/
  - https://developer.wordpress.org/advanced-administration/debug/debug-wordpress/
---

## Cause
The word before `domain` is the name of a plugin or theme. It translates a text before
WordPress is ready for this. Since WordPress 6.7 there is a message about it. Your site
still works.

## Fix
1. Update this plugin or theme. Most of them have fixed it by now.
2. If there's no update, tell its author. You don't have to do more.
3. If it's your own code, look for `__()`, `_e()` or `esc_html__()` that runs while the
   file is being loaded. Move it into the action `init`:
   ```php
   add_action('init', function () {
       $title = __('Hello', 'shop');
   });
   ```
   `get_plugin_data()` can do it too. Call it with `false` as the third value.
4. If visitors see the message, write it into a file instead. In `wp-config.php`:
   ```php
   define('WP_DEBUG_LOG', true);
   define('WP_DEBUG_DISPLAY', false);
   ```
   On a live site, set `WP_DEBUG` to `false`.

The file `wp-content/debug.log` can often be opened by everybody. Delete it when you are
done.
