<p align="center"><img src="docs/logo.svg" alt="" width="120"></p>

<h1 align="center">Oopsdex</h1>

<p align="center"><b>Find out what is wrong with your app, why, and how to fix it.</b></p>

Oopsdex is a handbook of problems written by developers, for every stack:
Laravel, Django, Node, Docker, Go, Rust… Point it at a log or paste an error, and
get the cause and the fix. Point it at your project, and it shows possible
security problems in the code, known ones in the packages it installs, and the
outside addresses that it talks to.

- **[Paste your error](https://oopsdex.ultradevx.dev/)** or **[check your project](https://oopsdex.ultradevx.dev/check/)** on the website, without installing anything. Your code stays on your device.
- **[Get it for VS Code](https://marketplace.visualstudio.com/items?itemName=ultradevx.oopsdex)**: it underlines possible security problems while you work.
- **[Install it](#install)** for your terminal.

> 🚧 **Oopsdex is young, and your help matters.** It knows about 300 errors and has more than 80
> security checks, and a lot is still missing.
> **[Pick a task](https://oopsdex.ultradevx.dev/contribute/)**: many are one small text file, and good
> for a first pull request. Questions are welcome on [Discord](https://discord.gg/KgAMnmDbje).

<p align="center"><img src="docs/demos/oopsdex.gif" width="880" alt="Oopsdex in a terminal. First it explains a pasted database error of Laravel. Then it runs npm run build, which fails, and explains why below the output. Then it watches the log of a running app and explains each new error once. Last, it finds an SQL injection in a small project."></p>

## Install

The [install page](https://oopsdex.ultradevx.dev/install/) has one command for each system.

**Download it** (you don't need Go):

| System | File |
| --- | --- |
| Windows | [oopsdex_windows_amd64.exe](https://github.com/ultradevx/oopsdex/releases/latest/download/oopsdex_windows_amd64.exe) |
| macOS, Apple chip (M1 or newer) | [oopsdex_darwin_arm64](https://github.com/ultradevx/oopsdex/releases/latest/download/oopsdex_darwin_arm64) |
| macOS, Intel chip | [oopsdex_darwin_amd64](https://github.com/ultradevx/oopsdex/releases/latest/download/oopsdex_darwin_amd64) |
| Linux | [oopsdex_linux_amd64](https://github.com/ultradevx/oopsdex/releases/latest/download/oopsdex_linux_amd64) |

Rename the file to `oopsdex` (`oopsdex.exe` on Windows) and put it in a folder
that is in your `PATH`. On macOS and Linux, also run `chmod +x oopsdex`. The
files aren't signed yet, so Windows or macOS may warn you the first time. ARM
versions and checksums are on the
[releases page](https://github.com/ultradevx/oopsdex/releases/latest).

**Or install it with [Go](https://go.dev/dl/)** 1.24 or newer:

```sh
go install github.com/ultradevx/oopsdex@latest
```

**To update,** run `oopsdex update`. It asks GitHub for the newest version and shows the
command for your computer.

## Use

Type `oopsdex` in your project. Paste an error, or choose from the menu:

![The start screen of Oopsdex: its name with two eyes, a line to paste an error in, and a menu](docs/start.png)

Everything also works as a command:

```sh
oopsdex explain storage/logs/laravel.log     # a log file
oopsdex explain laravel.log.2.gz             # also a compressed one
oopsdex run -- npm run build                 # run a command, and explain its errors if it fails
oopsdex run --json -- npm run build          # the same, with the explanation as JSON
oopsdex run --log storage/logs/laravel.log -- php artisan migrate   # errors that go to a log
npm run build 2>&1 | oopsdex explain         # what a command prints
oopsdex explain "npm error code ERESOLVE"    # an error you paste
oopsdex explain "circular import"            # or search with a few words
oopsdex explain --follow storage/logs/laravel.log   # new errors, while your app is running
oopsdex redact app.log --output safe.log     # the log without its secrets, to share it

oopsdex doctor                               # everything at once: one line for each part of your project

oopsdex check                                # possible security problems in this folder
oopsdex check path/to/project                # or in another one
oopsdex check --online                       # also old versions of PHP, Node.js, PostgreSQL ... (needs internet)
oopsdex check --exclude "examples/**"        # leave out files and folders

oopsdex packages                             # known security problems in installed packages (needs internet)

oopsdex watch                                # the outside addresses in this folder's code
oopsdex watch -- npm run dev                 # start your app and see which ones it contacts

oopsdex dashboard                            # errors and security problems, in one screen
oopsdex dashboard --app 8000                 # also the requests to your app on this port

oopsdex list                                 # everything in the handbook
oopsdex list laravel                         # only one stack
oopsdex list --json                          # array of id, title and kind (error, security or service)
oopsdex list php --json                      # the same fields for one stack
oopsdex show missing-app-key                 # one entry
oopsdex show missing-app-key --open          # the same, and open its page in the browser

oopsdex update                               # is there a newer version? (needs internet)
```

### In GitHub Actions

Use `oopsdex run` around your build or test command. If the command fails, the job still fails with the same exit code, and the log explains the error right below it, with the cause and the fix. Copy this into `.github/workflows/test.yml`, and replace `npm test` with the build or test command of your project:

```yaml
name: Test
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - name: Install Oopsdex
        run: |
          curl -fsSL -o oopsdex https://github.com/ultradevx/oopsdex/releases/latest/download/oopsdex_linux_amd64
          sudo install oopsdex /usr/local/bin/
      - name: Run the tests
        run: oopsdex run -- npm test
```

**To complete commands and entries with the Tab key,** add one line to the settings of your
shell, and open a new terminal. Then `oopsdex show missing-a` + Tab gives `missing-app-key`.

| Shell | File | Line |
| --- | --- | --- |
| Bash | `~/.bashrc` | `eval "$(oopsdex completion bash)"` |
| Zsh | `~/.zshrc` | `eval "$(oopsdex completion zsh)"` |
| fish | `~/.config/fish/config.fish` | `oopsdex completion fish \| source` |
| PowerShell | the file that `$PROFILE` shows | `oopsdex completion powershell \| Out-String \| Invoke-Expression` |

For scripts and CI, add `--json` to `explain`, `run`, `check`, `packages`, `watch` or `show`. `explain` exits with 0 if
it knows the error and 1 if not, also if it only found a similar one. `check` exits with 0 if it found nothing and 1 if
it found possible problems, and `packages` does the same. `watch` exits with 1 if there is an address that you should
look at. 2 always means that something went wrong.

## The problem

Every developer loses hours to errors like these:

```
SQLSTATE[HY000] [2002] Connection refused
npm error code ERESOLVE
ModuleNotFoundError: No module named 'cv2'
toomanyrequests: You have reached your pull rate limit
```

The fix is usually known. Someone, somewhere, already solved it. But the
answer is scattered across Stack Overflow threads, GitHub issues and old blog
posts, and the real error is often buried in a long build log or a huge log
file.

## How Oopsdex helps

```
$ oopsdex explain storage/logs/laravel.log

❌ Laravel can't reach the database server
   SQLSTATE[HY000] [2002] Connection refused (Connection: mysql, Host: 127.0.0.1, …
   (line 1,204, seen on 37 lines, last on line 9,881)

   Cause:
     Nothing is listening on the database host and port from your settings. The
     database is stopped, or `DB_HOST` or `DB_PORT` is wrong.

   Fix:
     1. Check that the database is running.
     2. Check `DB_HOST` and `DB_PORT` in `.env`. The error message shows the values
        Laravel really used.
     …
```

- **Works with any failure output:** error logs, build logs, CI logs, test
  output, or an error you paste in.
- **Reads huge log files** without loading them into memory, and shows an error
  that repeats 1,000 times only once.
- **Explains each error:** what it means, why it happens and how to fix it.
- **Explains errors while you work.** Run `oopsdex explain --follow <log file>` in a second
  terminal. It explains each new error in the moment it happens. If the same error comes
  again, it only counts it. Ctrl+C ends it.
- **Explains a command when it fails.** `oopsdex run -- npm run build` runs the command as
  usual, with its output and colors. If it fails, Oopsdex explains the known errors below the
  output. If it works, Oopsdex says nothing. The exit code stays the command's own, so it
  also works in scripts and CI:
  ```yaml
  - run: oopsdex run -- npm test
  ```
  With `--json`, the explanation has the same fields as `explain --json`. It goes to standard
  error, on a new line after whatever the command wrote there, so the command's standard output
  stays as it is. An unknown error gives `[]`.

  Some commands write the real error to a log, like many Laravel commands. With
  `--log <file>`, Oopsdex also explains the errors that the command added to that log while it
  ran, not the old ones. The log doesn't need to exist yet:
  ```sh
  oopsdex run --log storage/logs/laravel.log -- php artisan migrate
  ```
  With `--json`, the errors from the log have its name in `file`.
- **Finds similar errors** if the message is a bit different or has a typing mistake. It
  always says when it isn't sure.
- **Runs on your computer.** The handbook is built into the program, so
  `explain` works offline. Your logs never leave your machine.

### Everything at once

`oopsdex doctor` looks at your project from every side that Oopsdex knows, and gives one line
for each. Below each problem, it names the command that shows the details:

```
$ oopsdex doctor
my-shop: Laravel, PHP

✗ Code       1 possible security problem: A variable is put directly into an SQL query
             → oopsdex check
! Logs       1 known error in storage/logs/laravel.log
             → oopsdex explain storage/logs/laravel.log
✓ Addresses  the code talks to no outside address
✗ Packages   1 package with known security problems, like lodash 4.17.15
             → oopsdex packages
! Versions   PHP 8.1 gets no more security fixes
             → oopsdex check --online
✓ Services   Stripe and Docker Hub are up
✓ Oopsdex    you have the newest version, v0.16.0

2 problems and 2 warnings. The command below each one shows the details.
```

- **✗ is a problem** to fix: risky code, packages or versions with known security problems,
  or a service that is down. **!** is a warning: errors in a log (which can be old), an
  outside address to look at, an old version without fixes, or an old copy of Oopsdex.
- `--offline` leaves out the four areas that need the internet. It never sends your code: only
  the names and versions of your packages go to OSV.dev and Packagist, as with
  `oopsdex packages`.
- `--exclude` leaves out folders, like `check`. `--json` is for scripts. It exits with 1 if
  there is a problem, and with 0 for warnings, so it also works in CI.

To put the report in a GitHub Actions job summary, use `--markdown` instead of `--json`.
The table has one row per area. The exit code stays the same.

```sh
oopsdex doctor --markdown >> "$GITHUB_STEP_SUMMARY"
```

### Share a log without its secrets

Before you paste a log into an issue, a chat or an AI tool, let Oopsdex hide what others
shouldn't see. [On our website](https://oopsdex.ultradevx.dev/share/), it works in your
browser without installing anything, and with the program:

```sh
oopsdex redact storage/logs/laravel.log --output safe.log
```

```
Login failed for ana@shop.io from 85.12.34.56     →  Login failed for [email-1] from [ip-1]
DATABASE_URL=postgresql://shop:Winter24@10.0.0.5   →  DATABASE_URL=postgresql://shop:[hidden]@10.0.0.5
Authorization: Bearer eyJhbGciOiJIUzI1NiJ9...       →  Authorization: Bearer [hidden]
open '/home/ana/shop/.env'                         →  open '/home/[user]/shop/.env'
```

- **It hides** passwords, keys and tokens (by their name, like `password=`, or by their shape,
  like `sk_live_...` or `AKIA...`), private keys, email addresses, public IP addresses and
  user names in paths. A secret that it found is also hidden where it comes again without a
  name.
- **The same address gets the same name,** like `[email-1]`, so you still see that the same
  visitor came back.
- **It keeps what helps to find the error:** private and local addresses like `127.0.0.1` or
  `10.0.0.5`, and every error message. `oopsdex explain safe.log` explains it as before.
- **You can keep a clue.** Sometimes the IP address of a blocked visitor is exactly what you
  need. `--keep` takes a list of `ips`, `emails` and `users` (user names in paths):

  ```sh
  oopsdex redact app.log --keep ips
  oopsdex redact app.log --keep ips,emails
  ```

  Passwords, keys and tokens are always hidden.
- **It never changes the log itself**, and it sends nothing anywhere. At the end, it says
  what it hid. Read the result before you share it: Oopsdex can miss secrets that it doesn't
  know.
- Without `--output`, it prints the result, also for what you pipe in:
  `cat app.log | oopsdex redact`. On Windows, use `--output` rather than `>`, which writes
  another encoding in PowerShell.

## Security checks

```
$ oopsdex check

Found: Express, Node.js
Read 12 code files. Tests and installed packages are left out.
Looked for passwords and keys in 9 other files too.

⚠️  Possible problem: A JavaScript variable is put directly into an SQL query
   core/appHandler.js:10
     var query = "SELECT name,id FROM Users WHERE login='" + req.body.login + "'";

   Risk:
     If the variable comes from a visitor, they can change the query. They could
     read other people's data, log in as someone else or delete tables.

   Fix:
     1. Write a placeholder and pass the value separately:
     …
```

There are checks for JavaScript, PHP, Python, Go, Rust, Java, C#, Dart, Kotlin, Swift and Ruby,
with their frameworks like Laravel, React, Django and Flutter. They look for problems like SQL
injection, unescaped HTML and system commands built from input.

**[Do the same in your browser](https://oopsdex.ultradevx.dev/check/)**, without installing
anything. Open a folder, a ZIP or a file like `package-lock.json`. Your code stays on your device:

![The page shows an AWS key in the code, with the key hidden, the risk and the fix](docs/check.png)

**Passwords and keys** are found in every language and in settings files: keys of AWS, Stripe,
GitHub and AI services, private keys, and passwords in the code. Oopsdex never shows them,
only the place:

```
⚠️  Possible problem: An AWS access key is in the code
   src/upload.js:3
     const s3 = new S3Client({ credentials: { accessKeyId: "AKIA[hidden]", …
```

A file that Git ignores, like your own `.env`, is fine. If Git does **not** ignore it, Oopsdex
tells you. It only reads the files as they are now, not the old commits.

**What it can't do:** Oopsdex reads one line at a time. It doesn't know where a value
comes from, so some results are fine, and it misses problems that it has no pattern
for. "Nothing found" doesn't mean that an app is secure. If a result is fine, add a
comment to the line: `oopsdex:ignore` and the reason.

**Fix it by itself:** for a few problems, the fix is always the same and always right, like a
certificate check that is switched off. `oopsdex check` shows these with `Fix it:`, and
`--fix` makes the change:

```
$ oopsdex check --fix --dry-run
--- a/src/api.js
+++ b/src/api.js
@@ -12 +12 @@ Check the certificate again
-const agent = new https.Agent({ rejectUnauthorized: false });
+const agent = new https.Agent({ rejectUnauthorized: true });

--fix would change 1 line in 1 file. Nothing was changed.
```

- Without `--dry-run`, it changes the lines and then shows what is left, like `oopsdex check`.
  The exit code is about what is left.
- It only changes files that Git has as they are, so you can see each change with `git diff`
  and undo it. Commit first, or add `--force`.
- It only changes the lines that `check` reports, and never files outside the folder, links,
  or lines with `oopsdex:ignore`. Each file keeps its line endings and permissions.
- Where the right fix depends on your project, like SQL injection, it changes nothing. The
  fix is in the result, as before.

**Leave out files and folders**, like examples with unsafe code on purpose. Give `--exclude`
once for each pattern, to `check` or `dashboard`:

```sh
oopsdex check --exclude "examples/**" --exclude "*.min.js"
```

- Patterns are for paths in the checked folder, with `/`. On Windows, `\` works too.
- `*` and `?` stay within one folder, `**` stands for any number of folders, and `[abc]`
  means one of these letters.
- A pattern without `/`, like `fixtures`, fits a file or folder of that name anywhere. With
  `/` at the end, like `fixtures/`, it fits only folders.
- A pattern with `/` in it, like `docs/*.php` or `./app.js`, starts at the checked folder.
- What is left out also doesn't count for the list of frameworks, the versions of `--online`
  and the logs of the dashboard.

Put patterns in quotes, so that your shell doesn't change them.

**On GitHub, for every pull request:** save this as `.github/workflows/oopsdex.yml`. It shows each
possible problem at its line:

```yaml
name: Oopsdex
on: pull_request
permissions:
  contents: read
jobs:
  check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: ultradevx/oopsdex@main
        with:
          folder: .     # the folder of your project
          fail: false   # only show the problems. Without this line, the job fails
```

It downloads the newest version of Oopsdex, and your code stays on the computer of GitHub that
runs the job. GitHub shows at most 10 problems at their line. The summary of the run has all.

**Before every commit, with [pre-commit](https://pre-commit.com):** put this into
`.pre-commit-config.yaml` in the main folder of your project, then run `pre-commit install` once:

```yaml
repos:
  - repo: https://github.com/ultradevx/oopsdex
    rev: v0.17.0   # the Oopsdex version to use. v0.16.0 and older have no hook
    hooks:
      - id: oopsdex-check
        # args: [--exclude, "examples/**"]   # leave out files and folders
```

A commit stops when `oopsdex check` finds a possible problem. You don't need to install
Oopsdex: pre-commit builds it the first time.

- It checks the whole project, not only the files in your commit. So an old problem, or one in
  a new file that you haven't added to Git, also stops the commit.
- A password or key in a file that `.gitignore` leaves out doesn't stop it.
- Your project needs code in a language that Oopsdex can check. If there is none, the commit
  stops with a message.

## Packages with known problems

Most of the code in your app isn't yours: it comes from packages. When somebody finds a
security problem in one, it goes on a public list. This shows which of yours are on it:

```
$ oopsdex packages

Found 1 list of packages: package-lock.json
Lists in folders for tests are left out.
Asking OSV.dev about 412 packages. It gets the names and versions, and nothing else.

⚠️  lodash 4.17.15: 5 known security problems
   package-lock.json

     high      Command Injection in lodash
               https://osv.dev/vulnerability/GHSA-35jh-r3h4-6jhm
     …

   Fix:
     Update to 4.18.1 or newer:
     npm update lodash
```

One command for all of these, also if your project has several:

| Language | Lists it reads |
| --- | --- |
| JavaScript | `package-lock.json`, `yarn.lock`, `pnpm-lock.yaml`, `bun.lock` |
| PHP | `composer.lock` |
| Python | `requirements.txt`, `uv.lock`, `poetry.lock` |
| Go, Rust | `go.mod`, `Cargo.lock` |

**It needs internet, and it says what it sends:** the names and versions of your packages, to
[OSV.dev](https://osv.dev), a free public list that Google runs. For PHP, it also asks
[Packagist](https://packagist.org), where the packages come from, because new problems are
there days earlier. Your code, your file names and the name of your project stay on your
computer.

**Names of private packages aren't sent** if the list says that they come from another place,
like a private registry, or if your settings say it: `.npmrc`, `.yarnrc.yml`,
`pnpm-workspace.yaml`, `--index-url` in requirements files, and `GOPRIVATE`. With
`--extra-index-url`, nobody can tell which packages come from there, so all names are sent.

## Who does your app talk to?

`oopsdex watch` lists every outside address in your code and settings, with the file
and line:

```
$ oopsdex watch

Read 42 files and found 4 outside addresses.
Tests, documentation, installed packages and links to click are left out.

⚠️  Look at these
   webhook.site  (Webhook.site: shows the requests that it receives)
     Whoever made this address can read everything that is sent to it. It is for tests, not for a finished app.
     app/Jobs/SendReport.php:31

❔ Do you know these?
   api.some-company.com
     app/Services/Rates.php:12
   my-shop.s3.amazonaws.com  (Amazon Web Services: files, databases and servers)
     Anybody can get an address or an account there. Check that this one is yours.
     config/filesystems.php:52

✅ Known
   api.stripe.com  (Stripe: payments)
     app/Services/Payment.php:20
```

It also points out bare IP addresses, `http://` without encryption, and addresses that
are written to look like another one, like `https://api.stripe.com@other.com`. It shows
only the name of the computer, never the whole address, because that can contain a key.

**What it can't do:** it reads only your own code, not installed packages. It can't show an
address that the app puts together while it runs, or one that somebody hides on purpose. If
an address is fine, add `oopsdex:ignore` and the reason in a comment.

### While your app runs

Put `--` and the command that starts your app after it. Then use your app, and stop it as
usual, for example with Ctrl+C:

```
$ oopsdex watch -- npm run dev

oopsdex: ✅ api.stripe.com  (Stripe: payments)
oopsdex: ❔ stats.some-company.com
^C
oopsdex: the app contacted 2 outside addresses.

❔ Do you know these?
   stats.some-company.com
     4 connections
     Not found in your code. An installed package or a tool can be the reason.

✅ Known
   api.stripe.com  (Stripe: payments)
     1 connection
     src/payment.js:20
```

This also shows what **installed packages** contact. It works by giving your app a proxy on
your own computer. It sees which computer the app talks to, but not the content, because
that is encrypted. Nothing is saved or sent to us.

| Works | Doesn't use the proxy, so it isn't shown |
| --- | --- |
| Node.js 22.21, 24 or newer: `fetch`, `http`, `https` | Older versions of Node.js |
| PHP: Laravel's `Http`, Guzzle, `curl` | PHP: `file_get_contents` |
| Python: `requests`, `httpx`, `urllib` | Python: `aiohttp` |
| Go: `net/http`. Rust: `reqwest` | Databases, Java, and what the browser itself loads |

Harmful code can avoid the proxy on purpose. So an empty list doesn't prove that an app is
safe.

The known services are small files in [`handbook/services/`](handbook/services).
[Add one that you use](CONTRIBUTING.md#adding-a-service): it takes five minutes.

## Dashboard

`oopsdex dashboard` finds the logs of your project, and shows the known errors and the
possible security problems in one terminal screen:

![The dashboard shows six errors of the project my-shop, with the file of each one](docs/dashboard.png)

Press Enter to see the cause or risk, the fix and every place. It reads `*.log` in the
project folder and in folders called `log` or `logs` (like Laravel's `storage/logs`),
plus `npm-debug.log` and `yarn-error.log`. It never changes your files and works offline.
Of a very large log, it reads the last 20 MB; `oopsdex explain` reads all of it.

### The requests to your app

Start your app as usual. Then give the dashboard its port, the number at the end of its
address:

```
oopsdex dashboard --app 8000
```

It shows you a second address for your app, like `http://localhost:18000`. Use your app
there, and each request appears in the dashboard. Enter shows what was sent and what the
app answered, laid out to be read:

![A login request that failed. The password is hidden](docs/requests.png)

- **It works with every framework,** and you don't change anything in your app.
- **Secrets are hidden:** what looks like a password, token or cookie. Oopsdex can't know
  every secret, and names or emails stay visible. Look before you share your screen.
- **Nothing is saved.** The newest 200 requests stay in memory until you quit.
- **Only your own computer can open it.** It is for development, not for live websites.

Scripts, styles and images are left out unless they fail. Requests that a page sends
straight to another address, like an API on another port, don't appear.

## In VS Code

The [Oopsdex extension](editors/vscode) underlines possible security problems in your code
while you write it, with the risk and the fix. Its icon on the left shows the whole project:
the problems, the known errors in the logs, and more. To explain an error, select it,
right-click and choose **Oopsdex: Explain this error**: the cause and the fix open next to
your code. It uses the program, so install Oopsdex first.

Get it on the [Visual Studio Marketplace](https://marketplace.visualstudio.com/items?itemName=ultradevx.oopsdex),
or search for "Oopsdex" in the Extensions view of VS Code, or run:

```sh
code --install-extension ultradevx.oopsdex
```

In VSCodium, Cursor and Windsurf, search for "Oopsdex" in the Extensions view too: it's on
[Open VSX](https://open-vsx.org/extension/ultradevx/oopsdex).

To try it, open the [`examples`](examples) folder: one small, real file for each security
check in every language Oopsdex knows, and logs with errors to explain.

[editors/vscode](editors/vscode) has the settings and other ways to install it.

## In your AI tools (MCP)

AI tools like Claude Code, Cursor, VS Code, Codex and Gemini CLI can use the handbook directly, through the
[Model Context Protocol](https://modelcontextprotocol.io). When your build fails, the AI then
looks up the tested fix instead of guessing. `oopsdex mcp` gives them five tools:

| Tool | What it does |
| --- | --- |
| `explain_error` | Explains an error message, the output of a command, or a log file of the project |
| `search_handbook` | Finds entries with a few words, like "laravel csrf" |
| `get_entry` | Returns one entry: the cause and the fix, or the risk and the fix |
| `check_project` | Finds possible security problems in the code, with file, line, risk and fix. Its optional `exclude` leaves out files and folders, like `oopsdex check --exclude` |
| `redact` | Hides the passwords, keys, emails and public IP addresses of a log, before the AI shares it |

All five only read, use no internet, and only read files in the folder of the project.
Install Oopsdex first, then add it to your AI tool:

**Claude Code**, in the folder of your project:

```sh
claude mcp add oopsdex -- oopsdex mcp
```

**Cursor**, in `.cursor/mcp.json` of your project:

```json
{ "mcpServers": { "oopsdex": { "command": "oopsdex", "args": ["mcp", "${workspaceFolder}"] } } }
```

**VS Code**, in `.vscode/mcp.json` of your project:

```json
{ "servers": { "oopsdex": { "type": "stdio", "command": "oopsdex", "args": ["mcp", "${workspaceFolder}"] } } }
```

**Codex:**

```sh
codex mcp add oopsdex -- oopsdex mcp
```

**Gemini CLI**, in the folder of your project. Gemini only uses it in folders that you trust:

```sh
gemini mcp add oopsdex oopsdex mcp
```

**Claude Desktop:** download [oopsdex.mcpb](https://github.com/ultradevx/oopsdex/releases/latest/download/oopsdex.mcpb)
and open it. Claude Desktop installs it and asks for the folder of your project. You don't
need to install Oopsdex for this. Or add it to `claude_desktop_config.json` yourself, with the
folder:

```json
{ "mcpServers": { "oopsdex": { "command": "oopsdex", "args": ["mcp", "/path/to/your/project"] } } }
```

Oopsdex is also in the official [MCP Registry](https://registry.modelcontextprotocol.io), as
`io.github.ultradevx/oopsdex`, so AI tools that search it can find it. On
[Glama](https://glama.ai/mcp/servers/ultradevx/oopsdex), you can see its tools and try it in
the browser before you install it:

[![ultradevx/oopsdex MCP server](https://glama.ai/mcp/servers/ultradevx/oopsdex/badges/score.svg)](https://glama.ai/mcp/servers/ultradevx/oopsdex)

**Online, without installing:** add this address as a connector, for example in the Claude app
under Settings → Connectors → Add custom connector, or in ChatGPT:

```
https://oopsie.oopsdex.workers.dev/mcp
```

In Claude Code: `claude mcp add --transport http oopsdex https://oopsie.oopsdex.workers.dev/mcp`.
In Codex: `codex mcp add oopsdex --url https://oopsie.oopsdex.workers.dev/mcp`. In Gemini CLI:
`gemini mcp add --transport http oopsdex https://oopsie.oopsdex.workers.dev/mcp`. The online version has
`explain_error`, `search_handbook`, `get_entry` and `check_code`, which checks a piece of code that
you give it. It can't read your files, so it has no `check_project`. What you send goes to our
server on Cloudflare, which saves nothing: see [privacy](https://oopsdex.ultradevx.dev/privacy/).

If the AI tool can't find `oopsdex`, write its whole path in `command`, like
`/usr/local/bin/oopsdex`. Like the skills below, the AI tool sends what the tools return to
its AI model.

## Skills for Claude Code

If you use [Claude Code](https://code.claude.com), it can use Oopsdex for you:

```
/plugin marketplace add ultradevx/oopsdex
/plugin install oopsdex@oopsdex
```

| Skill | Its one job |
| --- | --- |
| [`explain-error`](skills/explain-error/SKILL.md) | Finds the cause of an error and fixes it |
| [`security-check`](skills/security-check/SKILL.md) | Runs the security checks, decides which results are real, and fixes those |
| [`add-error`](skills/add-error/SKILL.md) | Turns an error you solved into a handbook entry |
| [`add-security-check`](skills/add-security-check/SKILL.md) | Writes a new security check and tests it |
| [`fix-build`](skills/fix-build/SKILL.md) | Runs a failing build, test or install, fixes each error, and runs it again until it passes |
| [`check-changes`](skills/check-changes/SKILL.md) | Checks only what you changed for security problems and passwords, before a commit or pull request |
| [`explain-ci`](skills/explain-ci/SKILL.md) | Finds out why a GitHub Actions run failed, from its log |
| [`share-log`](skills/share-log/SKILL.md) | Hides the secrets of a log before it goes into an issue, a pull request or a chat |

Claude picks the right one when you ask, for example "why does this fail?". You can
also start one yourself: `/oopsdex:security-check`. The skills include the handbook, so
they work without installing Oopsdex. With [the MCP tools](#in-your-ai-tools-mcp) connected,
they use those first. Unlike the `oopsdex` command, which reads
your code on your computer, Claude Code sends the code and logs it reads to its AI model.

## The handbook: written by developers, for developers

Oopsdex's knowledge lives in small, reviewed files in this repo, organized
by stack, like [tldr-pages](https://github.com/tldr-pages/tldr):

```
handbook/errors/
  php/laravel/sqlstate-2002-connection-refused.md
  php/composer/requirements-could-not-be-resolved.md
  python/module-not-found.md
  js/npm/eresolve.md
  docker/pull-rate-limit.md
  go/missing-go-sum-entry.md
```

Each file describes one error: the message, its cause and the fix. For
example, see
[missing-app-key.md](handbook/errors/php/laravel/missing-app-key.md?plain=1).

**You don't need to know Go to contribute.** Hit an error at work and solved
it? Add an entry so the next developer doesn't lose the same hours. Laravel
developers cover Laravel, Django developers cover Django, and translators can
make the explanations readable in other languages.

Every entry is reviewed before it's merged. Many are also proven: we cause the error in
a real app, apply the fix and check that the error is gone. For security checks, we attack
the app before and after the fix. **[See the evidence](labs/evidence/README.md).**

## Roadmap

**Works today**

- [x] `oopsdex explain`: finds and explains errors in logs, command output or pasted text, also while an app is running
- [x] `oopsdex run`: runs a command, and explains its errors when it fails
- [x] `oopsdex redact`: the log without its secrets, to share it
- [x] `oopsdex doctor`: everything about a project in one view
- [x] [Errors](https://oopsdex.ultradevx.dev/errors/) for more than 20 languages and tools, from Laravel and React to Docker and Git
- [x] `oopsdex check`: [security checks](https://oopsdex.ultradevx.dev/security/) for JavaScript, PHP, Python, Go, Rust, Java, C#, Dart and more, and passwords and keys in every language
- [x] `oopsdex check --online`: also versions of languages and databases with [known security problems](https://oopsdex.ultradevx.dev/news/), or without support
- [x] `oopsdex packages`: known security problems in the packages that a project installs
- [x] `oopsdex watch`: the outside addresses in your code, and the ones that your app
  contacts while it runs
- [x] `oopsdex dashboard`: errors, security problems and the requests to your app in one
  terminal screen, with secrets hidden
- [x] [Test apps](labs) for Laravel, Node.js and React, Django, Flask, Go, Rust, and Git, which prove the handbook with real errors and real attacks
- [x] A GitHub Action that shows the results of `oopsdex check` in every pull request
- [x] Eight skills for Claude Code
- [x] `oopsdex mcp`: the handbook and the security check in AI tools like Claude Code, Cursor, VS Code, Codex and Gemini CLI
- [x] [An extension for VS Code](editors/vscode) that shows the security problems in the editor and explains errors
- [x] Downloads for Windows, macOS and Linux
- [x] [A website](https://oopsdex.ultradevx.dev/) with one page per error and security check
- [x] [A news page](https://oopsdex.ultradevx.dev/news/) with new versions and security problems, checked every hour
- [x] [The same security check in the browser](https://oopsdex.ultradevx.dev/check/), also on a phone

**Planned, and open for you to build**

- In more editors: [JetBrains](https://github.com/ultradevx/oopsdex/issues/669), [Neovim](https://github.com/ultradevx/oopsdex/issues/668), [Zed](https://github.com/ultradevx/oopsdex/issues/1078), or
  [all of them with a language server](https://github.com/ultradevx/oopsdex/issues/1062)
- Easier to install: [Homebrew](https://github.com/ultradevx/oopsdex/issues/661), [Scoop](https://github.com/ultradevx/oopsdex/issues/662), [winget](https://github.com/ultradevx/oopsdex/issues/663), [npx](https://github.com/ultradevx/oopsdex/issues/664), [Docker](https://github.com/ultradevx/oopsdex/issues/665)
- [A browser extension](https://github.com/ultradevx/oopsdex/issues/1077) that explains a selected error
- [A GitHub App](https://github.com/ultradevx/oopsdex/issues/1088) that explains failed CI runs in the pull request
- Security checks that [follow where a value comes from](https://github.com/ultradevx/oopsdex/issues/1063)
- [The website in more languages](https://github.com/ultradevx/oopsdex/issues/1081)

[All open tasks](https://oopsdex.ultradevx.dev/contribute/), from small to expert. Write a comment on
a task before you start, so nobody else works on the same one.

[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) explains how it all fits together.
Have an opinion on what should come first? Tell us in
[Discussions](../../discussions).

## Outage check (prototype)

Sometimes the error isn't yours. This finds the cloud services a project uses
(GitHub, npm, Docker Hub, Vercel, OpenAI, Stripe…) and asks their public status
pages whether they are down. Unlike `explain`, it needs internet.

```sh
oopsdex scan path/to/your/project   # check the services a project uses
oopsdex status                      # check every service Oopsdex knows
oopsdex serve                       # the same as a web page at http://localhost:8080
```

## Contributing

All contributions are welcome. [Help build Oopsdex](https://oopsdex.ultradevx.dev/contribute/)
lists the open tasks for your first pull request, the bigger ones, and the errors that are
waiting. Start with [CONTRIBUTING.md](CONTRIBUTING.md), look for issues labeled
[`good first issue`](../../issues?q=is%3Aissue+is%3Aopen+label%3A%22good+first+issue%22),
or share your ideas in [Discussions](../../discussions).

## License

[MIT](LICENSE)
