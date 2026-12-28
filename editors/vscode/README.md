# Oopsdex for VS Code

[Oopsdex](https://ultradevx.github.io/oopsdex/) is a handbook of problems written by
developers, for every stack. This extension brings it into your editor:

- **Possible security problems in your code** are underlined, like SQL injection, unescaped
  HTML or a password in the code. Move the mouse over the line to see the risk and the fix.
  The project is checked when you open it and after each save.
- **Explain an error:** select an error message, right-click and choose
  **Oopsdex: Explain this error**. The cause and the tested fix open next to your code. From
  the Command Palette, you can also paste the message.

The extension only starts the program `oopsdex` and shows what it says. Everything stays on
your computer: nothing is sent anywhere.

## Install

1. Install the program Oopsdex. The [install page](https://ultradevx.github.io/oopsdex/install/)
   has one command for each system. The extension tells you if it can't find it.
2. Install the extension from the
   [Visual Studio Marketplace](https://marketplace.visualstudio.com/items?itemName=ultradevx.oopsdex):
   search for "Oopsdex" in the Extensions view, or run
   `code --install-extension ultradevx.oopsdex`. In VSCodium, Cursor and Windsurf, it's on
   [Open VSX](https://open-vsx.org/extension/ultradevx/oopsdex): search for "Oopsdex" in their
   Extensions view. Or download `oopsdex.vsix` from the [newest release](https://github.com/ultradevx/oopsdex/releases/latest),
   then run **Extensions: Install from VSIX…** in VS Code, or:

   ```sh
   code --install-extension oopsdex.vsix
   ```

## Use

- A problem in the code shows up in the editor and in the **Problems** panel. Its link opens
  the page of the check on the website.
- If a line is fine, use the quick fix (the light bulb, or `Ctrl+.`): it adds the comment
  `oopsdex:ignore` to the line. Add the reason after it.
- **Oopsdex: Check the project** checks it now.
- **Oopsdex: Explain this error** explains the selected text, or asks for the message.
  If the handbook doesn't know it yet, it links the search on the website.

## Settings

| Setting | Default | What it does |
| --- | --- | --- |
| `oopsdex.path` | empty | The full path of the `oopsdex` program, if it isn't in your `PATH`. |
| `oopsdex.checkOnSave` | `true` | Check the project when it opens and after each save. |
| `oopsdex.exclude` | `[]` | Files and folders to leave out, like `examples/**`. The same as `oopsdex check --exclude`. |

## Safety

- The extension starts `oopsdex` directly, never through a shell, so a strange folder name
  can't run a command.
- Only your user settings can set `oopsdex.path`. A project that you open can't make the
  extension start another program.
- Without `oopsdex.path`, it only looks for the program in the folders of your `PATH`, and
  never in the open project.
- In a folder that you don't trust (Restricted Mode), the code isn't checked by itself. The
  commands still work when you start them.

## Work on the extension

It is plain JavaScript, without a build step. `oopsdex.js` has the parts that don't need
VS Code, `extension.js` the rest.

```sh
cd editors/vscode
npm ci
npm test                    # the tests without VS Code
npm run test:integration    # starts VS Code with the extension. oopsdex must be in your PATH
npx vsce package --no-dependencies   # makes oopsdex-<version>.vsix
```

To try it in a new window: `code --extensionDevelopmentPath="$PWD"`
