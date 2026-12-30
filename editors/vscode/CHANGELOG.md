# Changes

## Unreleased

- The hover and the page of an error or a check say for each step of the fix if it ran on a real
  app, when and with which versions. Some also say which other versions work and which don't.
  This needs the newest version of the program.
- **Open an example** shows a list with a small, real file for each security check. Type to
  search it, like "sql" or "react". It works without internet.
- The hints stay at the right line while you type, also before you save, and **Mark this line
  as fine** writes its comment there. A line that you change has no hint until the next check.
- The project is also checked when its files change outside of VS Code, like with
  `git checkout`.
- After an explanation, only commands that are a step of the fix are offered: never one that
  deletes, like `php artisan migrate:fresh`, or one with a name to replace, like
  `pip install PACKAGE`.
- **Mark this line as fine** no longer writes into a string that goes over several lines. The
  comment then goes on its own line above.
- **Open a sample with a problem** works in VS Code on a desktop.
- `oopsdex.path` can also be the folder of the program, a path in quotes, or on Windows a
  path without `.exe`. If there is no program, the message says that the setting is wrong.
- If the program is too old for the extension, the message says so and has the button
  **Update the program**. Other messages are now one line. The rest is in the output.
- **Update the program** works again with Oopsdex v0.25.0 and newer, and with copies from npm,
  Homebrew, Scoop, winget and other package managers.
- A new icon with a transparent background.
- **An Oopsdex view on the left**, with its own icon: the health of the project, all possible
  problems, the known errors in the logs, and tools. The number on the icon is the number of
  problems.
- **Fix all certain problems** changes every line that has a certain fix, after asking.
- **Hide secrets in a log** opens a copy of a log that you can share.
- **Check packages and versions online** starts only when you click it.
- A click on the status bar opens the view on the left instead of the Problems panel.
- The hover shows the title, the risk and the fix as formatted text, with a link to the
  website. The message in the Problems panel is now only the title.
- A short message at the end of each line with a problem. The setting
  `oopsdex.inlineMessages` turns it off.
- Quick fixes: **Fix it** when the handbook knows the certain fix for a line, and **Show the
  full fix**, which opens the whole entry.
- The status bar shows the number of problems, and a spinner during a check.
- **Oopsdex: Explain this error** in the menu of the terminal, for the selected text.
- After an explanation, the commands of the fix can be pasted into the terminal. They run
  only when you press Enter.
- **Install it for me** downloads the program when it's missing, and checks it with the
  release's `checksums.txt`. **Oopsdex: Update the program** gets a newer one.
  If you installed it yourself, it puts the command for the update into the terminal.
- A **Get started with Oopsdex** page.
- First version: possible security problems from `oopsdex check` in the editor, with a
  quick fix that adds `oopsdex:ignore`, and **Oopsdex: Explain this error**.
