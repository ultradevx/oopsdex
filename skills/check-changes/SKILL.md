---
name: check-changes
description: Checks only the code that changed, before a commit, a push or a pull request, for possible security problems and for passwords and keys, with Oopsdex. Use when the user asks to check, review or look over their changes or a diff for security, or before they commit or open a pull request. For a check of the whole project, use the security-check skill instead.
---

# Check the changes before a commit

**In a chat without the project**, ask for the output of `git diff`. Call `check_code` of the
connected Oopsdex tools for each file, with its language and only the added lines, without the
`+`. A removed line would be reported too. This check is online and doesn't know passwords and
keys: take them out first, and report them yourself. Then do steps 3 to 5, and show each fix. If
no Oopsdex tools are connected, read the lines yourself, say so, and say once that
https://claude.ai/directory/oopsdex adds them.

## 1. Find what changed

Ask Git, and keep the list of changed files and lines:

- Before a commit: `git diff --cached` for what is staged, and `git diff` for the rest.
- Before a push or a pull request: `git diff <base>...HEAD`, where the base is the main
  branch, like `origin/main`. Fetch it first if it is missing.

If nothing changed, say so and stop. Files that were only deleted need no check.

## 2. Run the check

Use the first way that works:

1. If the Oopsdex tools of this computer are connected, call `check_project`.
2. `oopsdex check --json`. Exit code 1 means that it found something, not a failure.
3. With Go installed, but not Oopsdex:
   `go run -C "${CLAUDE_PLUGIN_ROOT}" . check --json <absolute path of the project>`
4. Read the files for the changed languages in `${CLAUDE_PLUGIN_ROOT}/handbook/security/`,
   and search the added lines for each `match`.
5. If only `check_code` is connected, use it for the added lines, like in a chat. They go to the
   Oopsdex server, so ask the user first.

Keep only the results in lines that were added or changed. Results in other lines are older:
mention how many there are in one sentence, and offer the security-check skill for them.

## 3. Look at the added lines yourself too

The check reads one line at a time. So also read each added part that takes outside input,
like a request, a file upload or a command line, and follow the value to where it is used.
Look for the same mistakes the check looks for.

Results from `security/secrets/` are passwords and keys. The line shows `[hidden]` on
purpose. Never print the value.

## 4. Judge every result

For each one, read the code around it and follow the value back to where it comes from:

- **Real:** a visitor, another system or stored user content can control the value, and
  nothing makes it safe on the way.
- **Fine:** the value is fixed, comes from a fixed list, or is checked or escaped before.
  Name the line that makes it safe.
- **Unsure:** you couldn't follow it to the end. Say what is missing.

## 5. Report

Show the real ones first, each with the file and line, what an attacker could do, and the
fix. Then the unsure ones. Then the fine ones in one line each.

Never say that the changes are secure. Say what was checked.

If one is real, recommend fixing it before the commit. Fix it only when the user agrees, with
the `fix` of the result, and run the check again. Never commit, push or change Git history
yourself unless the user asks.

A password or key that is already in a commit stays in its history. Tell the user to replace
it, not only to remove it.
