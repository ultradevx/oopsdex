# Changes

## Unreleased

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
