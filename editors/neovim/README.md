# Oopsdex for Neovim

Explains an error where you see it: in a file, in the quickfix list, or in the terminal inside
Neovim. A small window shows the cause and the fix from the
[Oopsdex handbook](https://oopsdex.ultradevx.dev/).

It only starts the program `oopsdex` on your computer. Nothing is sent anywhere.

## Install

You need Neovim 0.10 or newer, and the program:
[install Oopsdex](https://oopsdex.ultradevx.dev/install/).

With [lazy.nvim](https://lazy.folke.io), add this to your plugins:

```lua
{
  "ultradevx/oopsdex",
  cmd = "Oopsdex",
  keys = { { "<leader>oe", ":Oopsdex<CR>", mode = { "n", "x" }, desc = "Explain this error" } },
  config = function(plugin)
    -- The plugin is in a folder of the Oopsdex project.
    vim.opt.runtimepath:append(plugin.dir .. "/editors/neovim")
    vim.cmd.runtime("plugin/oopsdex.lua")
  end,
}
```

Without a plugin manager, clone the project, and add this to your `init.lua`:

```lua
vim.opt.runtimepath:append("~/oopsdex/editors/neovim") -- the folder where you cloned it
vim.keymap.set({ "n", "x" }, "<leader>oe", ":Oopsdex<CR>")
```

`:checkhealth oopsdex` says whether Neovim finds the program. If it isn't in your `PATH`, say where
it is:

```lua
vim.g.oopsdex = { path = "/home/ana/bin/oopsdex" }
```

## Use

| Command | What it explains |
| --- | --- |
| `:Oopsdex` | the error on the line under the cursor |
| `:'<,'>Oopsdex` | the error in the selected lines |
| `:Oopsdex <text>` | this error |

- The window closes when you move the cursor. Run `:Oopsdex` once more to go into it, for example
  to copy a command. `q` closes it there.
- In a terminal, first press `Ctrl-\` and then `Ctrl-n`, so that you can move the cursor to the
  error. A long line that goes on in the next one is read as one line.
- If Oopsdex doesn't know the error, there is only a short message.

## Work on it

`nvim` and `oopsdex` must be in your `PATH`. Run this from the main folder of the project:

```sh
nvim --headless --clean --cmd "set rtp+=$PWD/editors/neovim" -c "luafile editors/neovim/test/test.lua"
```
