[← Back to the README](../README.md)

# Security checks in your editor

`oopsdex lsp` is a language server. Your editor starts it and shows possible security problems at
their line while you write, with the risk and the fix. It works in every editor that knows the
[Language Server Protocol](https://microsoft.github.io/language-server-protocol/) (LSP).

[Install Oopsdex](https://oopsdex.ultradevx.dev/install/) first. Then add it to your editor:

- [Neovim](#neovim)
- [Helix](#helix)
- [Emacs](#emacs)
- [Another editor](#another-editor)
- **Zed:** use the [extension](../editors/zed), which also gets the program for you.
- **VS Code, Cursor, VSCodium and Windsurf:** use the [extension](../editors/vscode). It does the
  same and more, and needs no settings.
- **IntelliJ IDEA, PhpStorm, PyCharm and other JetBrains IDEs:** use the
  [plugin](../editors/jetbrains). It explains errors.

## Neovim

For Neovim 0.11 or newer, in `init.lua`:

```lua
vim.lsp.config("oopsdex", { cmd = { "oopsdex", "lsp" }, root_markers = { ".git" } })
vim.lsp.enable("oopsdex")
vim.diagnostic.config({ virtual_text = true }) -- show the problem at the end of the line
```

Press `K` on a problem to see the fix, and `gra` to choose a change.
The [plugin for Neovim](../editors/neovim) explains errors. You can use both.

## Helix

In `~/.config/helix/languages.toml`, with the languages that you use:

```toml
[language-server.oopsdex]
command = "oopsdex"
args = ["lsp"]

[[language]]
name = "javascript"
language-servers = ["typescript-language-server", "oopsdex"]

[[language]]
name = "php"
language-servers = ["intelephense", "oopsdex"]
```

Press `Space` and `k` on a problem to see the fix, and `Space` and `a` to choose a change.

## Emacs

With Eglot, which is part of Emacs 29 and newer, in `init.el`:

```elisp
(with-eval-after-load 'eglot
  (add-to-list 'eglot-server-programs '((js-mode python-mode php-mode) . ("oopsdex" "lsp"))))
```

Open a file and run `M-x eglot`. Eglot uses one server for each language, so this takes the place
of the one that you had.

## Another editor

Look for "language server" or "LSP" in its settings. It needs two things:

- the command `oopsdex`
- the argument `lsp`

Oopsdex reads many languages, so turn it on for all files if your editor can do that.

## Good to know

- **It checks what you see,** also before you save. It waits 0.3 seconds after your last change.
- **Your code stays on your computer.** The server doesn't use the internet.
- **It reads the same files as `oopsdex check`.** Tests and installed packages aren't checked. To
  leave out more, add `--exclude`: `oopsdex lsp --exclude "examples/**"`.
- **A problem that is fine:** choose **This is fine: add oopsdex:ignore**. It writes a comment, and
  then nobody in your team sees the problem again.
