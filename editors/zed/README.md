# Oopsdex for Zed

Shows possible security problems in your code while you write, with the risk and the fix from the
[Oopsdex handbook](https://oopsdex.ultradevx.dev/security/). A password or key in the code is one
of them.

Your code stays on your computer. The extension starts the language server `oopsdex lsp`, which
doesn't use the internet.

## Install

The extension isn't in Zed's list yet. Until then, install it from this folder:

1. Install [Rust with rustup](https://www.rust-lang.org/tools/install). Zed needs it to build an
   extension.
2. Clone this project: `git clone https://github.com/ultradevx/oopsdex`
3. In Zed, open the command palette, choose **zed: install dev extension**, and select the folder
   `editors/zed`.

If `oopsdex` is in your `PATH`, the extension uses it. Otherwise, or if yours is too old
(0.24.0 or older), it downloads the newest release from GitHub and compares it with the checksum.
It looks for a newer one when Zed starts.

## Use

Open a file. A problem is underlined, and the panel of all problems (`diagnostics: deploy`) has the
risk and the fix. Put the cursor on it and press `Ctrl .`, or `Cmd .` on a Mac:

- **The fix**, like "Switch debug mode off", changes the line, if there is one certain fix.
- **This is fine: add oopsdex:ignore** writes a comment, and nobody in your team sees it again.

## Settings

All of this is optional. In the settings of Zed:

```json
{
  "lsp": {
    "oopsdex-lsp": {
      "binary": {
        "path": "/home/ana/bin/oopsdex",
        "arguments": ["lsp", "--exclude", "examples/**"]
      }
    }
  }
}
```

To turn it off for one language, for example Python:

```json
{ "languages": { "Python": { "language_servers": ["!oopsdex-lsp", "..."] } } }
```

## In Zed's assistant

The assistant can look up errors in the handbook and check your project, with the
[MCP server](../../docs/ai-tools.md) of Oopsdex. [Install Oopsdex](https://oopsdex.ultradevx.dev/install/)
first, and add this to the settings of Zed:

```json
{ "context_servers": { "oopsdex": { "command": "oopsdex", "args": ["mcp"] } } }
```

The extension can't do this for you: Zed
[takes no new extensions with MCP servers](https://zed.dev/docs/extensions/mcp-extensions), because
it is moving to the [MCP Registry](https://registry.modelcontextprotocol.io). Oopsdex is already
there.

## Work on it

| File | What is in it |
| --- | --- |
| `extension.toml` | The name, and the languages that Zed starts it for |
| `src/lib.rs` | Finds or downloads the program, and tells Zed how to start it |
| `src/release.rs` | Versions, the names of the files of a release, and the tests |

```sh
cargo test
cargo fmt && cargo clippy
```

After a change, choose **zed: rebuild dev extension**, or press **Rebuild** next to it in the list of
extensions. `zed --foreground` shows its messages.

## Publish it

Zed's list is the project [zed-industries/extensions](https://github.com/zed-industries/extensions).
A new version there is only needed when this folder changes, because the extension gets new
releases of Oopsdex by itself.

1. Change `version` in `extension.toml` and `Cargo.toml`, and merge that.
2. Fork the list, and add this project as a submodule in `extensions/oopsdex-lsp`.
3. Add this to its `extensions.toml`, run `pnpm sort-extensions`, and open a pull request:

   ```toml
   [oopsdex-lsp]
   submodule = "extensions/oopsdex-lsp"
   path = "editors/zed"
   version = "0.1.0"
   ```
