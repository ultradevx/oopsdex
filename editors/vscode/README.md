# Oopsdex for VS Code

[Oopsdex](https://oopsdex.ultradevx.dev/) finds security problems in your code, and explains
errors and how to fix them. Developers wrote its handbook, for every stack. This extension
brings it into your editor:

- **Possible security problems in your code** are underlined, like SQL injection, unescaped
  HTML or a password in the code. A short message shows at the end of the line. Move the
  mouse over it to see the risk and the fix. The project is checked when you open it, after
  each save, and when its files change outside of VS Code, like with `git checkout`.
- **Quick fixes:** **Fix it** changes the line when the fix is certain. **Show the full fix**
  opens the whole entry next to your code.
- **Explain an error:** select an error message in the editor or in the terminal,
  right-click and choose **Oopsdex: Explain this error**. The cause and the fix open
  next to your code. From the Command Palette, you can also paste the message.

The extension only starts the program `oopsdex` and shows what it says. Your code
stays on your computer. The internet is only used when you click on something that needs it:
**Install it for me** and **Update the program** download the program from GitHub, and
**Check online** sends the names and versions of your packages to OSV.dev and Packagist.

## Install

1. Install the program Oopsdex. The [install page](https://oopsdex.ultradevx.dev/install/)
   has one command for each system. Or let the extension do it: when it can't find the
   program, click **Install it for me**.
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

The **Get started with Oopsdex** page opens after you install the extension. It is also in
**Help: Welcome**.

## Use

**The Oopsdex icon on the left** opens a view of the whole project. The number on it says how
many possible security problems there are.

- **Project health**: the frameworks, and one line each for the code, the logs and the
  addresses that the code talks to. Click one for the details. **Check online** adds the
  packages, the versions and the services.
- **Problems**: every possible security problem, by kind. Click one to open its line. The
  wand makes all the certain fixes, after asking.
- **Errors in logs**: the known errors in the logs of the project. Click one to open the log
  at the error, with the cause and the fix beside it.
- **Tools**: explain an error, get a copy of a log without its secrets, open a sample, or
  open an example of any check.

In the editor:

- A problem in the code shows up in the editor, with a short message at the end of the
  line, and in the **Problems** panel. Its link opens the page of the check on the website.
- The message moves with its line while you type. When you change the line itself, the message
  goes away until the next check.
- Move the mouse over the line to see the risk and the fix, which of its steps ran on a real
  app, and a link to the website.
- The quick fixes (the light bulb, or `Ctrl+.`):
  - **Fix it: …** when the handbook knows the certain fix for the line. It changes only that
    line, and only if it is still the same as when it was checked. Save, and the project is
    checked again.
  - **Mark this line as fine (oopsdex:ignore)** adds the comment `oopsdex:ignore` to the line,
    or above it if the line ends inside a string. Add the reason after it.
  - **Show the full fix** opens the whole entry next to your code.
- The status bar shows how many problems the project has. Click it to see them on the left,
  or to check the project when there are none.
- **Oopsdex: Check the project** checks it now.
- **Oopsdex: Explain this error** explains the selected text, or asks for the message. In
  the terminal, select the error, right-click and choose it there. If the handbook doesn't
  know the error yet, it links the search on the website.
- If the fix has a command for the terminal, like `npm install express`, Oopsdex offers to
  paste it there. It is only pasted: it runs when you press Enter.

To try it all, run **Oopsdex: Open an example**: it has one small, real file for almost every check,
in every language Oopsdex knows. The
[`examples`](https://github.com/ultradevx/oopsdex/tree/main/examples) folder of the
repository has them all, and logs with errors to explain.

## Commands

| Command | What it does |
| --- | --- |
| **Oopsdex: Check the project** | Checks all open folders now. |
| **Oopsdex: Explain this error** | Explains the selected text, in the editor or the terminal, or the message you paste. |
| **Oopsdex: Fix all certain problems** | Shows the lines that have a certain fix, and changes them if you agree. |
| **Oopsdex: Check packages and versions online** | Also checks what needs the internet, and shows it in **Project health**. |
| **Oopsdex: Hide secrets in a log** | Opens a copy of a log without passwords, keys, email and IP addresses. The log stays as it is. |
| **Oopsdex: Install the program** | Downloads `oopsdex` for your system from the newest release on GitHub. |
| **Oopsdex: Update the program** | Gets the newest release. If you installed `oopsdex` yourself, it puts the right command into the terminal, and you press Enter. |
| **Oopsdex: Open a sample with a problem** | Opens a small file with a problem, to try it out. |
| **Oopsdex: Open an example** | Shows a list of the security checks, and opens a small, real file for the one you pick. |

## Settings

| Setting | Default | What it does |
| --- | --- | --- |
| `oopsdex.path` | empty | The full path of the `oopsdex` program or its folder, if it isn't in your `PATH`. |
| `oopsdex.checkOnSave` | `true` | Check the project when it opens, after each save, and when its files change outside of VS Code. |
| `oopsdex.inlineMessages` | `true` | Show a short message at the end of each line with a problem. |
| `oopsdex.exclude` | `[]` | Files and folders to leave out, like `examples/**`. The same as `oopsdex check --exclude`. |

## Safety

- The extension starts `oopsdex` directly, never through a shell, so a strange folder name
  can't run a command.
- Only your user settings can set `oopsdex.path`. A project that you open can't make the
  extension start another program.
- Without `oopsdex.path`, it only looks for the program in the folders of your `PATH`, and
  never in the open project.
- Nothing asks the internet by itself. **Check online** sends the names and versions of your
  packages to [OSV.dev](https://osv.dev), and says so the first time. Your code stays on your
  computer.
- In a folder that you don't trust (Restricted Mode), the code isn't checked by itself. The
  commands still work when you start them.
- The hover shows the handbook's text without HTML and without command links.
- A command from a fix is only pasted into the terminal, never run. Commands with `sudo`,
  `rm`, `|`, `>`, `;`, `&&` or `$(` are never offered, and none that delete something, like
  `migrate:fresh`, or have a name that you must replace first. The command that updates Oopsdex
  itself is also only pasted.
- **Install it for me** downloads only over https from the releases of
  `github.com/ultradevx/oopsdex`, and follows redirects only to GitHub. It checks the
  file against the release's `checksums.txt` and deletes it if it doesn't match. The
  program goes into the extension's own folder, and is used only if `oopsdex.path` is empty
  and there is no `oopsdex` in your `PATH`.

## Work on the extension

It is plain JavaScript, without a build step. `oopsdex.js` has the parts that don't need
VS Code, `extension.js` the rest.

```sh
cd editors/vscode
npm ci
npm run examples            # makes the list for "Open an example", from examples/security
npm test                    # the tests without VS Code
npm run test:integration    # starts VS Code with the extension. oopsdex must be in your PATH
npx vsce package --no-dependencies   # makes oopsdex-<version>.vsix
```

To try it in a new window: `code --extensionDevelopmentPath="$PWD"`
