# Oopsdex

Oopsdex is a handbook of security problems and errors, written and reviewed by developers. With
this plugin, Claude looks up the cause and the fix there instead of guessing.

It has eight skills, and the Oopsdex connector, which the skills use. In a chat, you don't need to
install a program or make an Oopsdex account.

The connector has seven tools:

| What it does | What you can say | What you get |
| --- | --- | --- |
| **Explain an error message** | "npm install stops with ERESOLVE. Why?" | The cause, and how to fix it |
| **Find security problems in code** | "Look at this login code." | Each possible problem, its risk and the fix |
| **Get help after a hack, and stay protected** | "A man called me, and I gave him access to my computer." | What to do now, step by step. Also how to protect yourself, a phone or your children |
| **Check a message for scam** | "Is this SMS from the post real?" | The tricks in it, and where each link really goes |
| **Explain the name of a virus** | "My antivirus shows Trojan:Win32/Wacatac.B!ml." | What it does, and what you do now |
| **Search the handbook** | "What does Oopsdex know about CORS?" | A list of the pages that fit |
| **Read a page of the handbook** | "Show me the page about a missing APP_KEY." | The whole page |

## Use it

Connect Oopsdex on the page of this plugin, under **Connectors**. Then paste some code or
an error, and ask about it. Or type `/` and choose a skill:

| Skill | What it does in a chat |
| --- | --- |
| `security-check` | Checks the code that you paste for possible security problems, and decides which ones are real |
| `check-changes` | Does the same for a `git diff`, only for the lines that you added |
| `explain-error` | Finds the cause of an error that you paste, and shows the fix |
| `fix-build` | Goes through a failing build, test or install with you, one error at a time |
| `explain-ci` | Finds out why a GitHub Actions run failed, from the log that you paste |
| `share-log` | Helps you to hide passwords, keys and email addresses before you share a log |
| `add-error` | Writes an entry for the handbook about an error that you solved |
| `add-security-check` | Writes a new security check for the handbook |

For example:

- "Is this Python code safe? `app.run(debug=True)`"
- `/oopsdex:explain-error SQLSTATE[HY000] [2002] Connection refused`
- "npm install stops with `npm error code ERESOLVE`. What is wrong?"

In Claude Code, the skills also run the failing command, check your whole project and make the
fix. For that, they use the [Oopsdex program](https://oopsdex.com/install/) if it is
installed. They don't install it without asking.

Oopsdex doesn't find everything. "Nothing found" doesn't mean that your code is secure.

## What it sends

- **The connector** sends the error, the code, the message, the name of a virus, the topic or the search words to our server at
  `mcp.oopsdex.com`, which runs on Cloudflare. It only reads our handbook, saves nothing
  and keeps no logs of what you send. Please leave out passwords and keys.
- **In Claude Code,** `security-check` can also send the names and versions of your packages to
  OSV.dev and Packagist, to find known problems. It tells you first.
- **`add-error` and `add-security-check`** make a public pull request on GitHub, and only after you
  saw the file and agreed. In Claude Code they first download the public Oopsdex repository, to
  test the new file.

The plugin has no hooks and no code that runs by itself. More in our
[privacy policy](https://oopsdex.com/privacy/).

## Something doesn't work?

If Claude doesn't look anything up in Oopsdex, open the page of this plugin and check that the
connector shows **Connected**. If it gives no answer, disconnect it and connect it again.

[Open an issue](https://github.com/ultradevx/oopsdex/issues), or ask on
[Discord](https://discord.gg/KgAMnmDbje). All the code is on
[GitHub](https://github.com/ultradevx/oopsdex), under the MIT license.
