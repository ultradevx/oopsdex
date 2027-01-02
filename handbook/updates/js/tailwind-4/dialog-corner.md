---
title: A dialog opens in the corner, not in the middle
old: Tailwind CSS 3
new: Tailwind CSS 4
hits:
  - an updated app
  - an updated app with the new config files
  - a new app
files:
  - '*.html'
  - '*.jsx'
  - '*.tsx'
  - '*.vue'
  - '*.svelte'
  - '*.astro'
  - '*.php'
  - '*.erb'
match:
  - '<dialog(\s|>|$)'
except:
  - '["''`\s]-?m[xytrblse]?-'
unsafe:
  - '<dialog class="w-80 p-4">Delete this file?</dialog>'
  - '<dialog>'
safe:
  - '<dialog class="m-auto w-80 p-4">Delete this file?</dialog>'
  - '<Dialog open>'
  - '<div role="dialog">'
links:
  - https://tailwindcss.com/docs/upgrade-guide#dialog-margins-removed
  - https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/dialog
---

## What happens
You open a `<dialog>` with `showModal()`. The browser puts it in the middle, with `margin: auto`.
Tailwind CSS 4 sets the margin of every element to 0, also the one of a dialog. So the dialog is in the
corner at the top left.

The official upgrade tool doesn't change this. Dialogs that you made from a `<div>` are not hit, and
also not a `<dialog>` with its own margin, like `m-auto`.

## Example
```html
<dialog class="w-80 p-4">Delete this file?</dialog>
```

## Fix
1. Add the old margin to your CSS file:

   ```css
   @layer base {
     dialog {
       margin: auto;
     }
   }
   ```

If you have only one dialog, the class `m-auto` on it is enough.

## Why it changed
Tailwind CSS removes the margins of all other elements too, so now a dialog is no exception.
