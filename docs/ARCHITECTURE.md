# How Oopsdex is built

> **Oopsdex finds security problems in your code and signs of malware on your computer. It explains errors, and how to fix them.**

Every feature works the same way:

```
read something  →  check it against the handbook  →  report what was found
```

`oopsdex check` and `oopsdex watch` read code. `oopsdex explain` reads logs. `oopsdex
packages` is the exception: it reads lists of packages, and checks them against public lists.
`oopsdex dashboard` does what `check` and `explain` do, for a whole project.

## Folders

| Folder | What is in it |
| --- | --- |
| `handbook/errors/` | One file per error message. **This is what most people contribute.** |
| `handbook/security/` | One file per security check |
| `handbook/malware/` | One file per malware family, for the pages in `malware/` of the website. One with more sections than "What it does" gets a long page of its own |
| `handbook/names/` | Names that antivirus programs give to many different things, like Wacatac. They have a page on the website, but the app and `oopsdex guard` don't take them for one family |
| `handbook/guides/` | Help in steps, for `oopsdex guard` and the pages in `guides/` of the website: one folder per system for turning a protection on, and `opened/` for what to do after malware ran, or after somebody stole a password. The desktop app leads through them, one step at a time |
| `handbook/guard/` | One file per sign of malware, for `oopsdex guard`. The ones in `python/` are for the lines that a Python environment runs at each start. The ones in `paste/` are for the desktop app: a command that a website wants somebody to paste |
| `handbook/scam/` | One file per sign of a scam in a message, for the page "Is this a scam?" of the desktop app |
| `handbook/oopsie/` | One file per question that somebody can ask Oopsie, with the answer, for the chat on our website and in the desktop app. `words.json` has the words that mean the same |
| `handbook/updates/` | One file per change that gives no error after an update, like from Laravel 12 to 13 |
| `handbook/services/` | One file per online service, with its addresses |
| `handbook/logs.json` | How the logs of CI systems, build tools and servers look, for `oopsdex cause` |
| `skills/` | Instructions that let Claude use Oopsdex, one job per skill |
| `.claude-plugin/` | Lets people install the skills from this repo |
| `packaging/claude/` | The small plugin for Claude's directory: a copy of the skills, and the online MCP server |
| `labs/` | Test apps that prove the handbook, and the evidence |
| `bot/` | Oopsie, the bot of our Discord server, the online MCP server, and the GitHub App that explains failed runs |
| `website/` | Turns the handbook into our website, with one page per entry |
| `website/browser/` | The part of Oopsdex that the start page and the pages `check/` and `share/` run in the browser |
| `editors/vscode/` | The extension for VS Code. It starts `oopsdex check` and `oopsdex explain` and shows what they print |
| `editors/jetbrains/` | The plugin for JetBrains IDEs. It starts `oopsdex explain` and shows the answer in a window |
| `editors/neovim/` | The plugin for Neovim. It starts `oopsdex explain` and shows the answer in a small window |
| `editors/zed/` | The extension for Zed. It gets the program and starts `oopsdex lsp` |
| `editors/browser/` | The extension for Chrome and Firefox. It has the handbook in it, and searches it with `bot/search.js`. `scripts/build-browser.sh` builds it |
| `app/` | The desktop app for Windows, macOS and Linux. It shows what `internal/guard/` and `internal/check/` find in a window. It has its own `go.mod`, see its [README](../app/README.md) |
| `handbook/handbook.go` | Gives the files of the handbook that the desktop app needs, like `handbook/guard/`, `handbook/guides/`, `handbook/scam/`, `handbook/oopsie/` and `handbook/malware/` |
| `main.go` | Starts the program and builds the handbook into it |
| `action.yml` | Our GitHub Action. It starts `scripts/action.sh` |
| `internal/cli/` | The commands and what they print |
| `internal/handbook/` | Reads the entries and checks them for mistakes |
| `internal/logs/` | Reads logs of any size and encoding, also while an app writes to them |
| `internal/explain/` | Finds known errors in a log, or in all logs of a project |
| `internal/texts/` | Looks for many texts in a line at once, so that a log is read fast |
| `internal/cause/` | Finds the first real error in a log, for `oopsdex cause`. What it knows about each tool is in `handbook/logs.json` |
| `internal/hook/` | Remembers what the last failed command printed, for `oopsdex explain`. It runs between the terminal and the shell |
| `internal/clipboard/` | Reads the text that somebody copied, for `explain --clipboard`, and copies a fix for the dashboard |
| `internal/scam/` | Looks for the signs of `handbook/scam/` in a message, and finds out where its links really go. It never goes online |
| `internal/oopsie/` | Finds the answer to a message in `handbook/oopsie/`. `bot/match.js` does the same in JavaScript, and both have the same questions as a test |
| `internal/qr/` | Makes a QR code, for the addresses on the page `donate/` and for the steps in the desktop app |
| `internal/guard/` | Looks for signs of malware: what starts by itself, install scripts, editor extensions, open connections, and a program before somebody starts it. It also scans folders with the antivirus program of the computer, has a quarantine, and looks at the protection of the computer |
| `internal/check/` | Finds possible security problems in code |
| `internal/follow/` | Finds out where a value in JavaScript or Python comes from, for checks over several lines |
| `internal/reveal/` | Makes the texts readable that a script hides, like `'ie' + 'x'` or Base64, for `oopsdex guard`. It never runs them |
| `internal/office/` | Finds the macros in documents of Microsoft Office, and reads their text |
| `internal/yaml/` | Reads YAML files with the line of each value, for the checks of settings |
| `internal/plugin/` | Runs security checks that somebody wrote as a program, for `check --plugin` |
| `internal/wasm/` | A small interpreter for WebAssembly, the sandbox of the plugins |
| `internal/watch/` | Finds the outside addresses in code and settings |
| `internal/packages/` | Finds the packages of a project that have known security problems |
| `internal/versions/` | Finds out which versions of languages and databases a project uses |
| `internal/requests/` | Passes requests on to an app, and hides the secrets in what it shows |
| `internal/hide/` | Hides secrets in text, by their name or their shape. `requests` and `redact` use it |
| `internal/redact/` | Hides secrets and personal data in a log, for `oopsdex redact` and the page `share/` |
| `internal/dashboard/` | Shows security problems, errors and requests in one terminal screen |
| `internal/editor/` | Finds VS Code and Cursor, and opens a file at a line in them. The desktop app uses it too |
| `internal/peek/` | The way from `oopsdex mcp` to the requests in the app for the desktop, if somebody turned it on |
| `internal/mcp/` | A small server for the Model Context Protocol, so that AI tools can call `oopsdex mcp` |
| `internal/lsp/` | A small language server, so that editors can show the security checks with `oopsdex lsp` |
| `internal/project/` | Reads a project's own code, and knows its frameworks |
| `internal/outage/` | Checks whether services like GitHub or npm are down |
| `internal/news/` | Finds new versions and security problems for the page `news/` of the website |
| `internal/gifts/` | Finds the gifts for the thank-you list on the page `donate/` of the website |
| `internal/discord/` | Keeps the lists in our Discord server up to date, and tells about important news |
| `internal/update/` | Finds out whether this copy of Oopsdex is old |
| `packaging/aur/` | The package `oopsdex-bin` for Arch Linux. `release.yml` gives each new version to the AUR |
| `Dockerfile` | The image `ghcr.io/ultradevx/oopsdex`. `release.yml` publishes it with `scripts/image.sh` |
| `scripts/build-packages.sh` | Makes the `.deb` and `.rpm` packages of a release. `scripts/try-packages.sh` installs them in containers |
| `scripts/app-files.sh` | Collects the files of the desktop app for a release. `app.yml` builds and tries them, and `release.yml` publishes them |
| `Formula/`, `Casks/` | What Homebrew reads: the program for the terminal, and the app for macOS. `scripts/homebrew.sh` writes both from `packaging/homebrew/`, and `release.yml` opens a pull request with each new version |
| `bucket/` | The manifest for Scoop on Windows. `release.yml` opens a pull request with each new version |
| `scripts/apt.sh` | Makes the list for apt with the `.deb` files of the newest release, which `website.yml` publishes at `oopsdex.com/apt/`. The secret `APT_SIGNING_KEY` signs it, from `scripts/apt-key.sh` |
| `scripts/tell/` | Tells Bing and other search engines which pages of the website are new, changed or gone, with [IndexNow](https://www.indexnow.org). `website.yml` runs it after each publish. The key is in the secret `INDEXNOW_KEY` |
| `scripts/winget.sh` | Writes the files for winget on Windows, see [How a new version gets into winget](#how-a-new-version-gets-into-winget) |
| `flake.nix` | Builds Oopsdex with Nix. When a package in `go.mod` changes, `vendorHash` in it must change too. `nix.yml` then fails and says the new one |
| `scripts/` | Building releases and the bundle for Claude Desktop and the MCP Registry, the GitHub Action, the demos in the README and on the website, creating starter issues, what Oopsie does on [GitHub](../bot/README.md#on-github), and news for our Discord server |
| `docs/` | How to use Oopsdex, one page for each part, and this page. The README is only the short start |

Each folder in `internal/` has one job and its own tests. `cli` uses the others,
and they never use `cli`:

```
main → cli ─→ dashboard → explain, check, project, requests, editor, clipboard
           ├→ explain   → handbook, logs, project
           ├→ cause     → explain, handbook, logs, redact
           ├→ check     → handbook, logs, plugin, project
           ├→ watch     → handbook, project
           ├→ guard     → handbook, logs, project
           ├→ packages  → project
           ├→ versions  → project
           ├→ mcp
           ├→ peek
           ├→ lsp
           ├→ news
           ├→ outage    → project
           └→ update

website → news, check, packages, handbook
scripts/post → discord → news, handbook
website/browser → cause, check, packages, project, handbook, redact

project → logs
handbook → texts
```

## Rules

1. **Knowledge goes in the handbook, not in Go code.** Someone who knows Django
   but not Go must be able to add a Django error.
2. **Adding a framework means adding files.** If it needs a change in the
   program, the program is missing something general.
3. **What Oopsdex reads stays on the user's computer.** This is also true for the website. `explain`, `check`
   and `watch` never use the network, with one exception that somebody has to ask for:
   `check --online` downloads `news.json` from our website, and compares the versions on the
   computer. `watch -- <command>` only passes on what the app sends. A command that needs it says so in its help. `packages` also says what it
   sends before the result. The page `check/` asks about packages only after a click.
   `scripts/private.test.sh` proves it for every command, and a new command must be added there. We don't
   accept a change that collects data about the people who use Oopsdex.
   So Oopsdex never looks for updates by itself: only `oopsdex update` asks GitHub. The hint
   that a copy is old comes from the date of the program file.
4. **Say only what we know.** Oopsdex reports a "possible problem". It never says
   that an app is secure.
5. **No empty folders.** A folder is added together with the first thing in it.
6. **Few dependencies.** Today there are two, both from the Go team: `golang.org/x/term` reads
   single keys on every system, and `golang.org/x/sys` asks Windows about programs. A new one
   needs a good reason in its pull request. The desktop app needs Wails for its window. So it has
   its own `go.mod`, and nobody needs Wails to build or test the rest.

## How plugins run

`oopsdex check --plugin` runs a `.wasm` file in `internal/wasm`. This is an interpreter of our own,
for two reasons:

- **The sandbox is easy to check.** WebAssembly has no way to the outside except for functions
  that the program around it gives it. Ours are all in `internal/plugin/wasi.go`, and none of them
  does anything outside. An interpreter also needs no memory in which the processor may run code,
  like a compiler would.
- **It is small.** The usual package for Go, wazero, also has compilers for each processor and the
  real system calls of WASI. That is good for servers, but a plugin only reads a file for some
  milliseconds. If plugins ever need more speed, only `internal/plugin` has to change.

It counts each step, so a plugin stops at the same place on every computer, and a slow computer
doesn't find less. It passes the official tests of WebAssembly 2.0, except for SIMD and for modules
that share a memory or a table. It doesn't check the types of values before it runs a file. A file
with wrong types can't leave the sandbox, it only calculates nonsense.

`check` calls a plugin once for each file, with its text in UTF-8. The results aren't in the cache.

## How `oopsdex explain` reads a big log

A log can have some gigabytes, and most lines have no error at all. So the time goes into finding
that out:

- **One look for all errors.** Each pattern in the handbook has a plain text that must be in the
  line. `internal/texts` looks for all of these texts in one pass, so more errors in the handbook
  don't make it slower. Only for the few errors whose text is there, the regular expression runs.
- **Several cores.** `scan.go` in `internal/explain` cuts the log into blocks of whole lines. Up to
  four goroutines look at the blocks at the same time, each line alone. Then one goes through the
  results in the order of the log, and does what depends on earlier lines: counting, hiding a
  password that an earlier line had, and deciding which lines belong to a known error.
- **The same memory for every size.** There is a fixed number of blocks, which are used again and
  again. A log that fits into one block needs no other goroutine.

`explain --follow` and `run --log` get only a few lines at a time, and read them one after the other
with the same code. The tests compare all of this with the simple way, where every line is compared
with every error. After a change, this shows how many MB are read per second:

```sh
go test ./internal/explain -run '^$' -bench Log
```

## How `oopsdex explain --follow` works

It looks at the size of the log twice a second, and reads what is new:

- `follow.go` in `internal/logs` starts at the end of the log and waits for more. It also goes
  on if the log is emptied or replaced by a new one, as many tools do once a day. It remembers
  the first and the last bytes that it read, because a log that is written again can be longer
  than the old one.
- `follow.go` in `internal/explain` decides what to show: a new error at once, and the same
  one again at most every five seconds, only as a number.

The log is only open for a moment each time, because on Windows an app can't rename its log
while another program has it open. So the last lines before a log is replaced can be missed,
if they came less than half a second before. The tests pass in a function that waits, and do
the next step of the app in it. So they never wait for real time.

`oopsdex watch --docker <container>` shows errors in the same way, but `docker.go` in
`internal/logs` gets the lines from the program `docker logs`. Docker writes the time of each
line. So after a restart, it goes on after the last line that it read. A line without a time is a
message of `docker` itself. In the tests, the test program plays `docker`.

`oopsdex run --log <file>` reads the log in the same way while the command runs. It starts
where the log ended before the command, and says what it found only if the command fails. A
command that fails twice in the same way can write exactly the same log again. Then only the
time of the file says that it is new.

## How `oopsdex cause` works

It reads the log once, line by line, and keeps only the errors and a few lines around them. So a
log of any size needs little memory. All it knows about tools is in
[`handbook/logs.json`](../handbook/logs.json), and `internal/cause` only has the rules:

1. **Cut off the front.** CI systems and Docker write a time, a job or the name of a container in
   front of each line. This also says what kind of log it is. Containers and jobs that write at the
   same time are read as if each had its own log.
2. **Follow the steps.** In CI, only a step that failed counts. If it was allowed to fail, the job
   went on, and a later step of the same job failed too. Then that one counts. Steps that only
   clean up run after a failure, so they count only if nothing else failed.
3. **Say what each line is.** The first pattern in the file that fits a line decides: an error, a
   line that is only the result of one, a warning, the begin of a failed test, and so on. A heading,
   a line of dots or a line of a stack trace is never the answer. When a block of tests passes, or a
   retry works, the errors before it are forgotten.
4. **Choose the error.** The first one of the highest level: an error with which a test or a task
   failed, then an error of a tool, then the first line of a failed test that no pattern knows, then
   what an app wrote to its log, then a line that only has a word like "failed". A script often goes
   on after an error of a small command like `rm`. So if a later error is of another kind, it counts
   more. "Caused by" in Java says more than the exception before it, and in a chain
   of Python the first traceback is the cause. If a program can't reach another one, and that one
   has an error too, the other one is the cause.
5. **In the log of an app,** nothing ends, so there is no first error. It counts how often each
   error repeats since its first time, and takes the most frequent one. An error that is there all
   day loses against one that began later and comes as often. If the app crashed, it is the error at
   the end, or the first one that gives the same reason.
6. **Find the place.** The first file with a line number in or near the error that isn't from a
   library.

"Sure" must mean that it is right, so it says "probably" as soon as another line can be the reason:

- another error comes before it, or one of another kind comes after it
- more than a few lines come between it and the line that says that the step failed
- it only says that something failed, but not why, or no pattern knows it
- a later step ran after the one that failed
- in the log of an app, another error is almost as frequent

For a tool that it doesn't know, it takes the last line before the job failed. Without such a line,
it takes one of the last lines of the log, if it says that something didn't work.

It asks `explain` only about the error and the lines around it, and `redact` hides the secrets in all
that comes out. People see only a few lines. `--json` and the tool `find_cause` have more, but never
more than about 6,000 letters. The limits for each part are in `internal/cause/fit.go`.

A log can have 100,000 lines, and most patterns fit almost none of them. The regexp of Go needs long to
say so, above all in the browser. `internal/cause/fast.go` answers that first, and reads each letter only
once. It is made from the same pattern, and its tests compare both on thousands of lines. Only if the
pattern fits, regexp looks for its groups.

The start page of the website uses the same Go code. When somebody pastes or opens a log with more than
40 lines, `static/check/log.js` gives it to the program in `website/browser`, which runs in a worker.
`check.test.js` compares the answers with those of `oopsdex cause` in the terminal. The online MCP server
can't do it yet: it is JavaScript, and takes at most 100 KB.

The tests have real logs with their answers in `internal/cause/testdata`. `small.txt` has a short one
for each tool, and each of them is also tried inside the log of a CI system.

## How `oopsdex check` works

It reads a project's own code line by line and tries the checks for that kind of
file. That is simple, fast, and lets anyone add a check, but it can't follow a value
through the program. Every check proves two things in the tests: it finds its
`unsafe` code and leaves its `safe` code alone. New checks are also tried on real
projects, because false alarms make people stop reading.

Two kinds of checks need the whole file, so they run before its first line: those with `yaml`, and
those with `from`, which follow a value. `internal/follow` walks through each function, from top to
bottom. For each variable it knows one of four states: fixed, safe, unknown, or from a visitor. When two
ways come together, like after an `if`, the worse one counts. A text can go over several lines, and then
its worst value counts for all of them, because the patterns mostly see only the first one. If the
code doesn't fit together, it says nothing about the file, and the patterns decide alone. Only files
with a call that the check knows are read like this, so a big project takes about as long as before.

`follow.go` has what all languages share: the states, how two values come together, which lines are safe,
and what is found. Each language has its own way to read the code:

- **JavaScript and TypeScript** have no full parser. The code is split into words and signs, and the
  walk goes through these.
- **Python** has a small parser, because its blocks are made of spaces, and `[a for a in b if c]` is
  used before it is explained. `python_tokens.go` splits the code, and `python_parse.go` makes a tree
  (`python_tree.go`) of it. `python.go` walks through the statements, and `python_values.go` knows what
  `+`, `%`, `join` and the like do. The code of a function can run at any time. So for a variable of
  another function, everything that it ever gets counts, and the code is read again until nothing new
  comes up.

For a new language like PHP, write a reader with the same result, `func(code, rules) (Result, bool)`, and
add the ends of its files to `followed` in `internal/handbook/security.go`.

`mistakes_test.go` in `internal/check` has a list of typical mistakes. It shows how many we
find, and fails if one is no longer found.

Code in a comment doesn't run, so it isn't reported. `comments.go` in `internal/project` finds the
comments that go over several lines, like `/* */`, and puts spaces in their place. It knows only as
much about each language as it needs for that. When it isn't sure, the text stays code: a wrong
result is annoying, but a hidden problem is worse. Passwords and keys count in comments too.

`check --fix` is in `fix.go` in `internal/check`. A check may have a `fix` in the handbook, only
for a change that is right in every project. The report has it for each line it fits. `Fixes`
reads each file again and changes only those lines, and only if they are still the same. It
leaves out a whole file if one of its lines can't be fixed, and files outside the project or
behind a link. The file is then written to a new file first, and renamed. Without `--force`,
`internal/cli` only lets it change files that `git status` says are committed. The settings in a
project's `.git` folder can start programs, so `git.go` in `internal/project` never lets Git use
them.

`check --staged` is in `internal/project/staged.go`. It asks Git once for the list of staged files,
and then one `git cat-file --batch` for their content, because starting Git for each file takes
long. The settings of a project can name programs that Git starts, so it only uses commands that
don't start any, and a test checks that.

`check --sarif` is in `internal/cli/sarif.go`. It prints the same report as `--json`, in the format
that GitHub's security tab reads. The names of the files start at the folder where Oopsdex runs,
because GitHub looks for them from the main folder of the repository.

`check --staged` is in `internal/project/staged.go`. It asks Git once for the list of staged files,
and then one `git cat-file --batch` for their content, because starting Git for each file takes
long. The settings of a project can name programs that Git starts, so it only uses commands that
don't start any, and a test checks that.

`--exclude` is in `internal/project/exclude.go`. Every walk of `check`, `watch` and
`dashboard` goes through it, so what is left out isn't counted anywhere. `packages`, `scan` and
`mcp` don't have the option.

The checks in `handbook/security/secrets/` look for passwords and keys, and differ a little:

- They read every text file, also comments.
- `gitignore.go` in `internal/project` knows which files Git ignores. Those stay on this
  computer, so a password in them is fine. Its test asks Git about the same files. If such a file is
  in Git already, `.gitignore` does nothing for it, so `Tracked` in `git.go` asks Git.
- A secret never leaves `internal/check`. `hideSecrets` cleans each line before it goes into
  the report, so the terminal, the dashboard and `--json` can't show one by mistake.

## How the GitHub Action works

`scripts/action.sh` downloads the newest release, runs `oopsdex check --json` and prints a line
like `::error file=…,line=…::…` for each problem. GitHub shows that at the line in the pull
request. Somebody who writes a version instead of `main` gets exactly that version.

It runs in other people's projects, on code that strangers send. So these rules matter:

- **A download is only started if it fits `checksums.txt`** of the same release.
- **Values never become a part of a command.** `action.yml` passes them on as environment
  variables. A folder can't become an option either.
- **Names of files are escaped,** because a line break in one could start another command of
  GitHub. In the comment on the pull request, they are inside `<pre>`, so they can't become Markdown.
- **It only changes a comment of its own.** Somebody else could write one with the same mark. A
  problem with the comment never fails the job.

`.github/workflows/action.yml` tries it on Linux, macOS and Windows, on Intel and ARM.

`ci/gitlab.yml` does the same for GitLab, with the same rules, in one file that a project can
include. `.github/workflows/gitlab.yml` runs its script in the same container as GitLab.

`ci/check.sh` does it for Azure Pipelines and Bitbucket. `ci/azure.yml` and the step in
`docs/azure-and-bitbucket.md` download and start it. Azure runs every `##vso[` in a log as a command,
wherever it is in the line, so the script never prints one from the name of a file.

## How `oopsdex lsp` works

An editor starts `oopsdex lsp` and sends it the text of every open file, also what isn't saved
yet. `internal/lsp` speaks the [protocol](https://microsoft.github.io/language-server-protocol/)
and knows nothing about the checks. `internal/cli/lsp.go` connects both.

- **It checks a file when it opens, and 0.3 seconds after the last change.** So it does nothing
  while somebody types.
- **It reads the same files as `oopsdex check`.** Tests, installed packages and passwords in files
  that Git ignores aren't reported.
- **A change must be safe.** `project.AddIgnore` only offers the comment where it surely is one,
  and not in the middle of a long text or on a page. Otherwise it offers nothing.

`.github/workflows/lsp.yml` tries it in Neovim, Helix and Emacs, with the settings from
[docs/editors.md](editors.md).

## How `oopsdex mcp` works

AI tools like Claude Code start `oopsdex mcp` and send it one JSON message per line on its
standard input. `internal/mcp` answers them. It knows nothing about the handbook, only the
protocol, and has no dependencies.

- **Two kinds of clients.** Since protocol version 2026-07-28, each request names its version in
  `_meta`, and there is no handshake. Older clients start with `initialize`. The server answers
  both.
- **The tools are in `internal/cli/mcp.go`.** They give the same facts as the commands,
  and add the same fields as `--json`. Their texts are in `mcp_text.go` and not the ones of the terminal:
  an AI tool needs no layout, and `bot/mcp.js` writes the same ones. Both change together.
- **They only read, and only in one folder:** the one that `oopsdex mcp` gets, or the one where
  it starts. A path outside it, also through a link, is refused. It doesn't start in `/` or in
  the home folder, because then the AI could read every file of the computer.
- **`check_message` and `check_file` look at something that a stranger wrote** (`mcp_look.go`). Their answers only have
  short pieces of it, in quotes, in one line and without control characters, and say in front of them that they are no
  instructions. An address has no `https://`, so that no chat makes a link out of it.
- **`recent_requests` and `get_request` ask the app for the desktop** (`mcp_requests.go`), as the next part says. Here too,
  nearly everything is from strangers. It is in quotes, or each of its lines begins with `| `, so no body can look like a
  line of Oopsdex.

### How an AI tool sees the requests

The page **Requests** of the app and `oopsdex mcp` are two programs, and the requests are only in the memory of the first one.
`internal/peek` connects them, if somebody turned the switch on. The app opens a random port at `127.0.0.1`, and writes the
port and a random key into `requests-for-ai.json` in the data folder, next to the history. Only this user can read the file. With
the switch off, after **Stop**, with another app and after the end, both are gone. The next time, both are new.

Every user of a computer reaches a port at `127.0.0.1`, and so does each website in a browser. So the port alone is worth nothing:

- **The key never goes through the port.** A question has an HMAC of its address and a random number, and an answer has one of
  its text and the same number. After a crash the file is still there, and another user could take the port. They learn no key, and
  the AI never gets what they say. All comparisons take the same time.
- **A browser is refused:** with an `Origin`, a `Referer`, a cookie or a `Sec-…` header, and with every `Host` but
  `127.0.0.1` and the port. No answer allows another website to read it. Everybody who is refused gets the same empty answer.
- **There are only two questions,** the list and one request, and both only read. An answer has at most 50 requests, or 8,000 bytes of
  each body and 6,000 of each log. At most 8 connections are open at a time.
- **Hidden values don't exist here.** The answer is made from the texts with `[hidden]`, and never from the values that the page
  can show. It doesn't even say that there are any.

Why not a Unix socket or a named pipe? A socket in a private folder would need no key on Linux and macOS. But its path
can have only about 100 letters, and Windows needs something else, with its own rules for who may open it. One way that works the same
on all three, and that one test can prove, is easier to trust. It can't stop another program of the same user: that
one can read the memory of the app too.

Each release also has `oopsdex.mcpb`, which Claude Desktop installs with a double click and
the [MCP Registry](https://registry.modelcontextprotocol.io) lists. `scripts/build-mcpb.sh`
builds it: a bundle chooses a program for each system but not for each chip, so
`scripts/universal` joins the two programs for macOS into one. Then `release.yml` publishes
`scripts/registry.sh`'s entry with `mcp-publisher`, logged in as this repo through GitHub.

## How `oopsdex packages` works

Thousands of people keep public lists of security problems in packages. We use those and
don't copy them into the handbook, because they change every hour.

- `packages.go` finds the lists of a project, like `package-lock.json`. Its table `formats`
  has every kind. To support a new one, add a line there and a function in `formats.go`.
- `settings.go` decides which packages are private. Many lists don't say it, so it reads the
  settings of the package manager, like `.npmrc`, also in the home folder.
- `offline.go` reads a file instead of asking, and downloads that file. It has the ZIP files of
  OSV.dev as they are. Which versions a record names is the only thing that it decides itself;
  everything after that is the same code.
- `osv.go` asks OSV.dev, and `packagist.go` asks Packagist about PHP packages. Both have some
  problems under different names, and `merge` makes one out of them. Then it asks about the
  version that it wants to suggest, because that can have problems of its own.
- `version.go` compares versions, to pick the update. For npm, Python, Go and Rust, OSV.dev
  itself decides which versions have a problem. For Packagist we do, because it answers with
  ranges like `>=7.4.0,<7.4.27`.

Three rules keep it honest:

- **Send as little as possible.** Only names and versions. The name of a private package can
  be a secret, so it stays here if the list or the settings say where the package comes from.
  `TestSent` compares every byte that is sent, and `TestPrivateNames` has the ways to use a
  private registry.
- **Not checked is never fine.** Without internet or without anything to check, the exit code
  is 2. A list that can't be read is always named, and the exit code is 2, or 1 if another
  list has problems.
- **Use what the package manager reads.** A lock file has the exact versions, also of the
  packages that other packages need. `package.json` has only wishes like `^4.17.0`.

## How the news on the website work

Every hour, our bot starts `website.yml` (`bot/website.js`). It builds the website again, and
`internal/news` looks for news:

1. It reads `news.json` from our own website: the news of the last time.
2. It adds the new and changed records from the official
   [CVE list](https://github.com/CVEProject/cvelistV5), and reads the newest versions from
   [endoflife.date](https://endoflife.date), npm and Flutter.
3. The website gets the page `news/` and the file `news.json`.

So nothing is saved in the repository, and the workflow needs no right to change it. If a source
can't be reached, the old news stay, and the next run continues from there. Without an old
`news.json`, it reads the last 30 days again.

- **To add a language or framework,** copy a line in
  [`products.go`](../internal/news/products.go). Its names there must be exactly the ones in the
  CVE list: many other products have "laravel" or "angular" in their name.
- **We only say which version to install if it comes from the list of versions,** never from a
  security record. Some records name versions that only paying customers get.

## How the thank-you list works

`internal/gifts` looks for gifts to our addresses in `website/donate.go`, in the same way as for the
news: it reads `gifts.json` from our own website, adds what is new, and the website publishes it
again. Without an old `gifts.json`, it starts with the day when the page went online.

| Network | Where the payments come from |
| --- | --- |
| Bitcoin | [mempool.space](https://mempool.space/docs/api/rest), or [Blockstream](https://github.com/Blockstream/esplora/blob/master/API.md) if it doesn't work |
| Solana | Solana's own [JSON-RPC](https://solana.com/docs/rpc/http), or the Portal if it doesn't work. The bot also asks the one of [PublicNode](https://solana.publicnode.com) before the Portal |
| Ethereum, Base, Arbitrum, Polygon, BNB Chain | The public [Portal of SQD](https://docs.sqd.dev/en/portal/overview) |
| Tron | [TronGrid](https://developers.tron.network/reference/get-trc20-transaction-info-by-account-address) |

- **None of them needs an account or a key.** They only get our public addresses, and the IDs of payments
  that they told us about. All of them together have four minutes.
- **A source can stop in the middle.** `next` in `gifts.json` is the first block that isn't done, for both
  sources of Solana. So the other one, or the next build, goes on exactly there. The last seconds before the newest
  block are read twice, because the servers of Solana don't all know the same yet.
- **The contract decides whether a coin is real,** never its name: everybody can make a token with
  the name USDT. [`coins.go`](../internal/gifts/coins.go) has the contracts, and the official pages
  that they come from.
- **If something in an answer is unexpected, nothing of it gets into the list.** The build warns, and
  the next one reads the same part again.
- **We never show a text from the sender,** like a memo.
- **The amount says whose payment it is.** Everybody can see all payments, so nobody can prove later who sent
  one. That's why the name comes first: `/tea` of our bot (`bot/tea.js`) gives it an amount with its own
  last digits, like 0.993172 USDT, and only a payment with exactly this amount after that moment is sure.
- **The last digits are counted, not random,** so 1000 people can ask at the same moment. Cloudflare runs one
  counter for each coin (`bot/counter.js`), and the same amount only comes again after all the others.
- **It isn't a perfect proof.** A satoshi is the smallest part of a Bitcoin, so there are only 90 amounts for
  each price, and two people can have the same one. That does no harm: each payment gets one name, and both
  sent the same. Somebody could also collect many amounts and wait for a payment. So the owner of our Discord
  server still says yes or no.
- **The QR code has the amount too, if that is safe** (`website/static/qr.js`): with Solana Pay, with BIP 21 for
  Bitcoin, and with EIP-681 for ETH. The link of a token like USDT on Ethereum would start with the address of its
  contract, and a wallet that doesn't understand it would send the money there. So these codes, and Tron, have only
  our address. With Solana, the link also has a code that only this ticket has, and it is in the payment later.
- **We save as little as possible about people.** The page keeps a ticket with the name, the amount and the time of
  the server, signed by the bot. `bot/queue.js` has the name for four days, so that a payment finds its owner
  after the page is closed, or with another amount. The counter holds only numbers. After a yes, the bot starts
  `website.yml` with the ID of the payment and the name, and the build writes it into `gifts.json`.
- **A new name doesn't wait for the build.** `/teas` of the bot (`bot/thanks.js`) has the newest list, and
  `website/static/teas.js` shows it. The build stays right for everything else: `checked` in `gifts.json` says which
  list is newer.
- **Two copies of the names repair each other,** `gifts.json` and the database of the bot. Both have the time of the
  last change, also if a name went away, and the later one wins.
- **No payment is forgotten.** The bot reads `gifts.json` and asks the owner about each payment without a name. It
  compares it with everybody who asked for an amount, says who fits and why, and reminds of what is open. How it
  compares is in [bot/README.md](../bot/README.md#names-for-the-thank-you-list).
- **Nothing reaches the owner without a real payment.** The bot looks for it first, in the same sources
  (`bot/payments.js`), and reads its last messages before it writes one, so each payment gets only one.
- **An amount that is only close is a guess,** and the message says so. An exchange can take its fee from the
  amount, some people don't type the last digits, and some change the amount and tell the page. An amount
  with the last digits of somebody else doesn't count, if the bot can see that.
- **The bot follows the same rules as the build.** `go run ./bot` gives it the contracts and the smallest
  amounts of `coins.go`. The Go tests write what the sources said and what they found into
  `testdata/answers.json`, and the tests of the bot must find the same. After a change of a rule, run
  `OOPSDEX_WRITE=1 go test ./internal/gifts`.
- **Only final payments count,** for the bot too. With Bitcoin that takes three blocks, and with Ethereum,
  Base and Arbitrum it can take about 15 minutes or more. The page says then that it can be closed.
- **A name must not get lost,** because nobody else has it. Builds run one after the other, but GitHub drops
  one that waits when a newer one comes. So the bot reads `gifts.json` every hour, and starts the build
  again if a name is missing. After a day, it asks the owner to look at it. If our website doesn't answer
  a build, the build uses the copy that the last one left in the cache of GitHub Actions.
- **The rules for a name are there twice,** in `bot/names.js` for the page and the bot, and in
  `internal/gifts/names.go` for the build. Both have the same tests, in `testdata/names.json`.

## How the data for other tools is made

[`website/data.go`](../website/data.go) writes `data/oopsdex.json` with each build of the website, from
the same entries as the pages. [docs/data.md](data.md) explains it to the people who use it.

- **It has no facts of its own.** To change something in it, change the handbook or run a lab.
- **The same handbook gives the same bytes.** So nothing from GitHub or from the clock is in it. The date
  is the one of the newest commit in the handbook, or of the newest test. That needs all commits.
  Without them, a build on your computer only uses the tests.
- **A new key also goes into the schema,** `website/static/data/oopsdex.schema.json`. A test fails
  otherwise. Never take a key away or give it another meaning without a new `format`.

`scripts/build-data.sh` puts the same file into each release.

## How the chat with Oopsie works

Oopsie answers on the page `oopsie/` of the website and in the window **Ask Oopsie** of the desktop app. Both open over the page that somebody is on.

1. **It reads the message.** `internal/oopsie/match.go` and `bot/match.js` compare it with `handbook/oopsie/`: the whole text, and
   each sentence alone. What is urgent comes first, "I was *not* hacked" isn't the same as "I was hacked", and a "hello" only
   counts alone. `testdata/questions.json` has questions and whole stories for the tests of both. They must always agree.
2. **A clear question gets the answer of the handbook,** without a server. An error goes to `handbook/errors/`.
3. **For everything else, an AI can think about it** (`bot/chat.js`), a model that runs at Cloudflare. It gets the topics that fit best, first
   writes down what happened, and then answers, asks back, or chooses a topic or an action. The website asks it by itself, and says so next
   to the field. The app shows exactly what it would send, and waits for a click each time, or for one click for the whole chat. Up to
   eight earlier questions and answers go with it, so that the AI remembers the chat. The older ones are short, because each letter costs something.
4. **If the AI doesn't answer,** the website goes back to what the handbook found. So Oopsie works without it too.

These rules keep it safe:

- **The AI can't do anything.** It can only name an action from `handbook.OopsieActions`. What people read about it, with the risk and the way
  back, is always from `app/internal/page/oopsie.go`, and nothing happens before a yes. Each yes counts once. Never add an action that takes
  a text, like a file or a command: the AI, or a message that somebody pasted, could choose it.
- **What an AI invents doesn't reach people.** `tidy` takes out addresses, phone numbers and commands, except for our own
  addresses. The rest is only shown as text.
- **Oopsie never sees a password.** Windows asks for it in its own window. `hide.js` and `internal/redact` hide one that somebody types.
- **Nobody can make it expensive.** There are limits for each person in a minute and in a day, and for all people together. The one for a day is
  lower than what Cloudflare gives for free. They come before the AI, and the cheapest one comes first.
- **Our server saves nothing,** except for the numbers of these limits. On the website, the browser of the person keeps the chat for a day (`static/oopsie.js`), as
  text and never as HTML. The app keeps it in its memory until somebody quits it, and never on the disk: a list of environment variables can be in it.

`face.js` in the app is the face next to the field, with its moods. The website uses the same file.

## How the Discord server stays up to date

A channel with a message for everything is one that nobody reads. So `internal/discord` has two
kinds of messages:

- **How is it now?** One pinned message in each channel, which changes by itself: the versions
  in `#version-news`, the beginner tasks in `#general`, the pull requests in `#github-updates`,
  and the newest entries in `#errors` and `#security-checks`. Nobody gets a notification for a
  change.
- **What just happened?** A new message, because a change is silent: critical and high security
  problems, a new version like PHP 8.6, support that ends, new beginner tasks and new pull
  requests. New entries and thank-yous come once a day. If there is more later, a longer message
  takes the place of the first one.

New pull requests wait five minutes for others, so that somebody who opens 50 of them sends one
message with a list, and not 50. Each one starts a run of `review.yml` and stops the one before
it. The last run finds the stopped ones by their names.

The message changes after a merge. For that, `review.yml` leaves an artifact with the number of
the message and of its pull requests.

Our server only sends a notification if somebody is mentioned. So the news about versions mention
the role in the variable `DISCORD_NEWS`, once for each run. Without it, they mention nobody.

The job `post` in `website.yml` runs `scripts/post` after each merge, when a task changes, and every
hour. GitHub keeps its notes in a cache (`discord.json`): which messages to change, and what it
already told. If the notes are lost, it posts a new list, and somebody has to pin it. An alert waits
until no new problem of that product came for 45 minutes, there is one a day for each product, and
never the same twice. Releases and new tasks come from `scripts/discord.sh`.

## How the check on the website works

The page [check/](https://oopsdex.com/check/) runs `internal/check` and
`internal/packages` in the browser. Nothing is written twice, so a new security check is there
a few minutes after the merge. It finds the same as in the terminal, if people open the main
folder of a project: a browser can't see a `.git` or `.gitignore` in a folder above.

- `website/browser/main.go` is a normal program that prints JSON. `website/check.go` compiles
  it to WebAssembly, which browsers can run.
- `static/check/files.js` shows it a folder, a ZIP or a file as a disk. Go asks for each file,
  so JavaScript doesn't need to know which ones are read, and `node_modules` is never opened.
- `static/check/worker.js` runs it beside the page, so the page doesn't freeze. After a click on
  "Ask", it sends exactly the list of packages that the page has shown. `static/check/program.js`
  starts it.
- `static/check/report.js` shows the result. Text from a project is always text there, never
  HTML.
- `send_js.go` in `internal/packages` asks with the browser's `fetch`. With `net/http`, the
  download would be twice as large.

People give this page their code. So a rule in the page, `checkPolicy`, makes the browser block
requests to other websites, except to OSV.dev and Packagist. `browser.test.js` tries to get out in
nine ways, once with the rule and once without it. Three details matter there:

- The worker must start from a `blob:` address. One from a normal file doesn't get the rule.
- `TestCheckPolicy` compares the rule word for word, so nobody weakens it by accident.
- The rule can't stop a script that opens another page or uses WebRTC. So look closely at every
  change of the scripts in `static/check/`, and of `static/page.js`.

The start page and `share/` start the same program for a log. Their rules, `startPolicy` and
`sharePolicy`, allow no other website at all.

All other pages have `pagePolicy`: they can only load files from our own website, and send nothing
anywhere. Only the page `donate/` can also send a name to our bot, to one address (`donatePolicy`). `pagePolicy` also blocks scripts and styles inside the HTML, so put them into `page.js` and
`style.css`.

The page check/ only sees what people open, so no `.npmrc` in the home folder or in a folder above, and
Safari hides all files that start with a dot. That's why it warns about private packages, and can
show all names before it sends them.

## How `oopsdex watch` works

It reads the same files as `check`, plus settings like `.env`:

- `line.go` finds the addresses in one line of code.
- `judge.go` decides what to say about an address: look at it, unknown or known.
- `watch.go` does that for a whole project.

Two rules keep it honest. If it isn't sure whether something is an address, it shows it:
one too many is better than a hidden one. And it keeps only the host name and the place,
never the line, because an address can contain a password.

With a command (`oopsdex watch -- npm run dev`), it starts the app and watches it:

- `live.go` starts the app with settings like `HTTPS_PROXY`, collects what it contacts and
  looks up each address in the code. One that isn't there often comes from a package.
- `proxy.go` passes the requests on. It listens only on this computer, and it uses the proxy
  of the computer itself if there is one.

Encrypted requests stay encrypted. To read them, people would have to trust a certificate
of ours, and a mistake there could make their computer less safe. The app's own output and
exit code stay as they are; Oopsdex writes to the error output.

## How `oopsdex guard` works

It only reads what the system says, without an administrator:

- `starts_*.go` finds the programs that start by themselves, and `connections_*.go` the open
  connections with their programs. There is one file for each system. What they can't read is
  in a second list, so that nobody thinks that it was fine.
- `parse.go` and `parse_connections.go` read what the systems answer. They run everywhere, so
  the tests check the answers of Windows and macOS on Linux too.
- `ways.go` does the same for the places on Windows where a program can take the place of another one:
  services, WMI, COM objects and more. `ways_windows.go` reads them from the registry, and
  `wmi_windows.go` asks WMI directly with COM, because PowerShell takes long to start. Windows itself has
  an entry in WMI, so without an administrator, an empty answer counts as unread.
- `guard.go` and `connections.go` decide what somebody should look at. The signs in a command
  come from `handbook/guard/`.
- `script_of.go` finds the script in a command like `node agent.js`. It only reads the text, and gives
  nothing if it isn't sure.
- `python.go` reads the Python environments in the folder of a project: the lines of `.pth` files that Python
  runs, the modules that `.start` files name, and `sitecustomize.py`. It never starts Python, because that
  would already run the code. It reads the `RECORD` files, which say which package brought a file, only
  when it found something.
- `known.go` remembers what somebody knows, with a hash of the program and of its script. The desktop
  app in `app/` uses the same file at the same time, so it reads the file again before it writes.
- `watcher.go` is for `--watch`. It gets each result, and gives back what is new. It looks at
  nothing itself and doesn't print, so another program can use it too.

`--watch` never forgets what it has seen while it runs. Sometimes a system can't answer for a
moment, and then nothing is new when it answers again. It asks for the signature of a file only
once, because that takes long, and again when the file changes.

### A program before it starts

`oopsdex guard --file` calls `Examine` in `examine.go`. It gives back what it found and prints nothing, so
an app with windows can use it too. The parts are:

- `kind.go` finds out what the file is from its first bytes. `pretend.go` compares that with its name.
  A computer goes by the name of a script, so a `.bat` file is a script, also if it begins like a PDF.
- `system_name.go` knows the programs of Windows whose names malware takes, and the folders of the real ones.
  It also knows a small part of the letters that look the same, from the list of Unicode. The scan of running
  programs uses it too, through `nameWarnings`. `handbook/guard/start/system-name.md` has the same names for
  the commands of programs that start by themselves, and a test keeps the two lists the same.
- `script_signs.go` looks for the signs of `handbook/guard/` in each line of a script, and of every other text.
  `hidden.go` does the same for what a script or a command hides. `internal/reveal` makes that readable.
- `examine_*.go` asks the system who made the file and where it came from. `origin.go` and
  `parse_signer.go` read the answers, on every system, for the tests.
- `antivirus.go` reads what Microsoft Defender and ClamAV print. The names of threats are found by their
  shape, because the words around them are in the language of Windows. A file name can have line breaks in it
  and look like a threat, so a line only counts in its right place. "Not scanned" and "nothing found" are two
  different results. The service of ClamAV says nothing about what it left out, also in a small archive, so
  only `clamscan` with its limits set can say that nothing was found.
- `threat.go` in `internal/handbook` turns a name like `Trojan:Win32/LummaStealer.CCJB!MTB` into a family of
  `handbook/malware/`. Many names are short or normal words that other malware has too, like "Snake" or
  "Royal". These only count if the kind of malware fits as well. No family is better than a wrong one.
- `start_plan.go` says how an app may start the program after that. It starts nothing. With known malware,
  there is only Windows Sandbox, without a network, or no way at all. It never shows a whole drive to it.

Each part must say what it didn't look at: in `Unread`, or with `Scan.Looked`. Else, it reads as if nothing
was found. `tricks_test.go` has files that hide something. If you have ClamAV,
`clamav_test.go` also asks the real one, with a harmless sign that the test makes up.

Programs like `clamscan` are started without a shell and with the whole path of the file. So a file name
can't become a command or an option.

### What a script hides

`internal/reveal` gets a script and gives the texts that it hides, with their line, and how they were hidden. It never
runs anything and reads no files. `scan.go` finds Base64 and hexadecimal numbers in every kind of script. For PowerShell,
JavaScript and Python, `walk.go` goes through the code once from top to bottom, and calculates only texts, numbers and lists
that are in the script. `calls.go` knows functions like `atob`. `shell.go` and `batch.go` are for the shell and for
Windows batch. It doesn't use `internal/follow`, because that needs code without mistakes, and malware is often broken or in
one very long line. Three rules are important:

- **Each text that it finds goes through all of it again**, so layers in each other need no code of their own.
- **Everything counts for a limit:** what it reads, and what it makes. The limits are at the top of `reveal.go`. They count
  bytes and not seconds, so that a slow computer finds the same. At a limit, it says so in `Cut`.
- **Much good code is in pieces too**, like a long message in several lines. So `Plain` has what everybody could read
  before. `hidden.go` only warns if the sign isn't in there.

`TestStrange` tries files with the same few signs again and again. If you add a trick, add its signs there too.

### A scan of many files

`oopsdex guard --scan` calls `QuickScan` or `ScanPlace` in `scan.go`. Both print nothing, tell a function how far they are,
and end soon after somebody stops their context. An app can use the same functions. The parts are:

- `files.go` goes through a folder. It follows no link, and looks again whether the folder is still the same
  after it opened it. It leaves out devices, other computers and files that are only in the cloud. If it can't read a
  folder to the end, nobody may ask about that folder as a whole. `disks.follow` follows a link that somebody chose or
  that starts a program, one step at a time, and asks at each step whether it leads to another computer.
  `places_*.go` knows for each system which programs run, and which folders are on another computer. It finds that out
  without touching them: on Windows, already a look at `\\server\share` sends the name of the user there.
- `antivirus_many*.go` asks the antivirus program about many files at once, because each start is slow. `clamscan`
  gets the list on its standard input and answers file by file. If it hangs or ends at a file, Oopsdex starts it again
  with the files after that one. If it ends at some files in a row, `probe` asks about a small file of Oopsdex: that says
  whether the files are the problem or the antivirus program. A name with a line break would be two files in the list, so
  `clam_links.go` makes a link with a simple name for it, in a temporary folder.
- `antivirus_folder.go` is for Microsoft Defender, which takes one file or one folder. It asks about a folder if
  that is faster than all files alone. If Defender finds something there, Oopsdex asks again about each file that it names,
  so the texts are the same as in `--file`. If the names don't fit the number of threats, or if the console can't show a
  name, no file of that folder counts as scanned until it was asked about alone.
- `running.go` is for programs whose file was deleted. On Linux, they can still be read while they run. Oopsdex keeps such
  a file open and gives it to the antivirus program by its number.
- `result.go` decides what a warning means: malware, an unwanted program, or the test file EICAR. `steps.go` has all
  texts that say what to do. If the malware runs, the first step is the one of its guide. `TestFirstSteps` compares them.
- `report.go` has the result. `Part.Missed` says what nobody looked at, and why. `Reason.Open` says whether that
  means "nobody knows". A new reason must decide that too. "Nothing found" needs `Part.Scanned`, so that a folder without
  a file never looks like a good result. `missed.go` turns an error of the system into a reason.

For most files, the scan does less than `Examine`: no SHA-256, and no signs in texts that nobody starts. For each finding,
it calls the whole `Examine` with the answer of the antivirus program, so both say the same. `TestScanPlace` compares them.

### The quarantine

`quarantine.go` moves one file, and only for a `Program` that came from `Examine`: the SHA-256 must still be the same.
In the quarantine, a file is one file with a line about it and its changed bytes (`quarantine_file.go`). The ending of its
name says how far a move is, so the next start can end what a crash left in the middle:

| Ending | What it means | What `repair` does |
| --- | --- | --- |
| `.part` | Oopsdex still writes it. The real file is at its place | Deletes it |
| `.copy` | It is complete and checked, but the real file is maybe still there | Deletes it only if the real file is there with the same SHA-256. Otherwise, it stays as `.kept` |
| `.kept` | It is only here | Nothing |
| `.back` | It is on its way back | The same as for `.copy` |

The real file is never deleted at its place. Oopsdex first gives it another name in the same folder, `.oopsdex-ID.away`,
and compares it once more. So if a program puts another file in the place at that moment, that one stays. If the file
changed, it gets its old name back. For the way back, `.oopsdex-ID.part` is the new file until it is complete. `rename_*.go`
gives a file a new name without ever overwriting another one. `repair` ends both.

`TestQuarantineCrash` stops at each of these moments. `protected.go` has the folders of the system that nobody may touch.

### New downloads and the history

- `downloads.go` notices when a new program or archive is complete. It is made to run all day: it only asks when the
  folder changed for the last time, and reads the list of its files after a change, or once a minute. No command uses it
  yet. It is for an app. A part of a download that nobody finished doesn't keep back the complete file for ever.
- `history.go` writes one line for each scan and each moved file. A crash can only damage the last line. `data.go` has the
  lock, so that two programs can write at once.

### The protection of the computer

`Protection` in `protection.go` gives a list of checks with their state, their texts and their guide. An app
with windows can show them as they are. All checks run at the same time, and each one has 1.5 seconds. What
isn't there by then is unknown.

- `protection_windows.go`, `protection_darwin.go` and `protection_linux.go` only ask the system. Nothing in
  them decides.
- `windows_protection.go`, `macos_protection.go` and `linux_protection.go` decide, on every system, for the
  tests. The tests of Linux have a whole small computer in a temporary folder.
- `protection_com_windows.go` speaks with the Security Center of Windows.

**Off is a strong word.** A check may only say it if the system says it. If something is missing or can't be
read, the state is unknown, and `Reason` says why. No text says that a computer is safe.

On a system that you know, `go test -v -run ProtectionHere ./internal/guard` shows what the checks say there.

The steps come from `handbook/guides/`. On Linux, the folder comes from `/etc/os-release`: for Mint, it looks
in `linuxmint/`, `ubuntu/`, `debian/` and then `linux/`. So a new system needs only a new folder. A guide can name a
page of the settings that an app opens. An address can start a program, so only the ones in `settingsPages` of
`guides.go` work, and the app asks `handbook.SettingsPage` again right before it opens one.

### From a finding to the right steps

A result alone doesn't help somebody who is scared. So each one leads to a guide of `handbook/guides/`:

- **Malware:** `opened.go` chooses what to do for somebody who already opened it. `Program.OpenedGuide` is for one file,
  and `Report.Opened` for a scan: first for what already runs or starts by itself, then for the kind where every minute
  counts. `threat_kind.go` in `internal/handbook` finds the kind in a name like `Ransom:Win32/Teerac.A`, also if nobody
  knows the family. A mere suspicion has no such steps. They would scare people for nothing.
- **No antivirus program:** `Scan.NoAntivirus` says that there is none, that it is off, or that it has no list yet. Then
  `AntivirusGuide` in `get_antivirus.go` gives the steps to get one. If the antivirus program only left a file out, these
  steps wouldn't help, so there are none. macOS has two guides: `antivirus.md` for its own XProtect, which nobody can ask
  about a file, and `scanner.md` for ClamAV, which Oopsdex can ask.

In `internal/cli`, `guard_task.go` reads the options that do one thing, like `--file` or `--scan`. `guard_guide.go` prints the
steps and the commands to copy. **A name of a file comes from outside,** so a command only gets it from `shellWord`,
which puts it in the right quotes, or says that nobody should copy it.

## How `oopsdex dashboard` works

It doesn't find anything itself. `explain`, `check` and `requests` do, and the dashboard
shows what they return. The package has these parts:

- `content.go` and `requests.go` turn the results into lists.
- `screen.go` and `draw.go` hold the state and draw it as rows of text. They don't know
  about a terminal, so the tests press keys and read the screen. `split.go` puts panes next to each other and lists the
  keys below them. It knows nothing about the dashboard.
- `act.go` opens a file with `internal/editor`, which the desktop app uses too, and copies a fix with
  `internal/clipboard`. It says only that something is copied if that is certain.
- `run.go` and `terminal.go` connect that to a real terminal. They put it back as it was
  at the end, also after a signal or a crash.

**`oopsdex check --look`** is the same screen with only one list, see `look.go`. Its answer comes from the pieces below, so it
looks like the result of `check`. `internal/cli/look.go` decides who gets the question after a check. A script, a hook, CI or
a task of an editor must never wait for a key: on Linux and macOS, Oopsdex only asks if it is the leader of its process
group and not of its session, which a shell only does for a command that somebody typed. On Windows nobody can tell, so there
the question has a limit.

Log lines and file names come from outside and could contain codes that control the
terminal. So text is cleaned before it is laid out, and `encode` cleans it once more: it
is the only function that writes terminal codes for such text.

### The start screen and the colors

The same package has what people see when they only type `oopsdex`:

- `start.go` draws the name, the line for an error and the menu, and `typing.go` reads what
  is typed or pasted. It only returns what the user chose. `internal/cli/start.go` runs it as
  a normal command, and shows the screen again after that. Without a terminal, for example in
  a pipe, it prints the help.
- `logo.go` is the name as pixels. The eyes look at what the user does.
- `paint.go` colors the results of the commands. Most lines get their color from how they
  look. For headings, texts of the handbook and code, the commands call `Heading`,
  `Markdown` and `Quote`. Pipes and files get the same text without colors and
  layout. `NO_COLOR` turns off only the colors.
- `keys.go` reads the keyboard only when a screen asks for a key. Otherwise a closed screen
  would take the first key of the next one.
- `clipboard_windows.go` asks `internal/clipboard` for Ctrl+V in the older console window of
  Windows. All other terminals paste by themselves.

### What a command prints

`pieces.go` in `internal/dashboard/` has the pieces of the output: a title with a dot, a fainter note, lines of code with
their numbers, and a part like "Risk" or "Fix" with its text next to it. A command only calls them, for example in
`printProblem` in `internal/cli/check_output.go`. Each piece knows three ways:

- **In a terminal,** it uses the width of the window and the 16 colors of the person's own theme. Below 55 columns, the name
  of a part is above its text.
- **With `NO_COLOR`,** signs say what the colors say, like `^^^` below a part of a line.
- **In a pipe, a file or CI,** there are no codes of a terminal, no line is broken, and a colon follows each name ("Fix:"), so
  that other programs can find it.

`check` also shows the line before and after a problem. Nobody checked those, so `internal/check/near.go` hides in them what
`oopsdex redact` hides in a log. It only marks a part of a line if it is sure: not if a secret is hidden in the line, and not if
the check found the whole line.

### The requests to an app

With `--app 8000`, `internal/requests` opens a second port on this computer and passes
everything on to the app. The browser and the app get exactly what the other one sent.

- `recorder.go` passes requests on and keeps the newest 200 in memory. It refuses requests
  under another name than this computer's, so a website can't use it to read the app.
- `body.go` lays out JSON, forms and text. JSON that was cut at the end works too.
- `hide.go` hides secrets **before** a request gets into the list. It goes by the name
  (`password`, `X-Api-Key`), by the look (`ghp_…`), and by what it has seen: a password
  that the app sends back in its answer is hidden there too.

If you find a secret that isn't hidden, add its name to `secretNames` and an example to
`hide_test.go`.

## How the skills work

A skill is a Markdown file that Claude Code reads when it fits the user's question.
Oopsdex finds a problem, and the skill tells Claude how to confirm it and fix it in
that project. Skills never repeat what the handbook says. They read it, so one skill
works for every framework.

`plugin.json` has no `version` on purpose. Claude Code then treats every commit on
`main` as a new version, so people get new handbook entries when the plugin updates.

There are two plugins with the same name and the same skills:

- **This whole repo,** for Claude Code. It has the handbook and the program in it, so the skills work
  on the computer of the user. It doesn't add the online MCP server: people who already use
  `oopsdex mcp` would get each tool twice, and errors would leave the computer.
- **`packaging/claude/`,** for Claude's directory. A chat has no files, so this one adds the online MCP
  server, in `.mcp.json`. The directory wants at most 512 files, and this repo has more.

If you change a skill, copy it: `cp -R skills packaging/claude/`. A test checks that both are the
same.

## How the labs work

[`labs/`](../labs) has one small app per framework. It installs the newest official
version; we don't fork or copy frameworks. `labs/run.sh` causes each error on purpose,
checks that Oopsdex recognizes it, applies one step of the fix from the handbook and checks
that the error is gone. For a security check it attacks the app before and after the fix. The
commands, output and versions are saved in `labs/evidence/`.

`go run ./labs/index` reads these pages and writes `handbook/tested.json`: which steps ran, when
and with which versions. The program, the website, the MCP servers and the VS Code extension make
their labels from it, like "✓ Fixed it on Linux on 30 Dec 2026, with …" or "○ Not tested yet". The
rule is that a label never says more than what really ran:

- Each test has a mark, a short fingerprint of the commands and versions in its steps. If somebody
  changes them, the mark doesn't fit anymore, and the label goes away until the test ran again.
- Steps that only ran together say so.
- If a step names a version, its case can have a row of versions. `labs/rows.sh` runs the cause and
  the step on each one, and the label gets a second line, like "✓ Works with Node.js 20.11.0 and
  22.24.0. ✗ Doesn't work with 21.1.0." Without `--save`, a result that isn't the saved one fails.
- The checks of a plugin get no label, because we know nothing about their tests.

The code is in [`internal/handbook/tested.go`](../internal/handbook/tested.go). The VS Code
extension has a copy in JavaScript, and both must pass the examples in
`internal/handbook/testdata/labels.json`.

They run on GitHub when a pull request changes them, and every Monday with the newest
versions, because messages change: older npm versions wrote `npm ERR!`, newer ones write
`npm error`. They aren't required for merging, so a new framework version can't block a
pull request that has nothing to do with it.

A framework is called **supported** once its lab passes. New entries don't need a case,
but they stay marked as "not tested yet" until they have one.

## How a new version gets into winget

winget reads its programs from [microsoft/winget-pkgs](https://github.com/microsoft/winget-pkgs), and
Microsoft checks every new version there. So this part needs a person, after each release:

1. Start [winget.yml](https://github.com/ultradevx/oopsdex/actions/workflows/winget.yml). It installs
   the newest release with winget, and shows three links at the end.
2. Delete your old copy of winget-pkgs, or its branch `patch-1`. The links need that name.
3. Open the first link, and press "Propose new file". Go back without opening the pull request.
4. Open the other two links, and press "Commit changes" for the branch `patch-1`.
5. Open the pull request from `patch-1`, with the title `New package: ultradevx.oopsdex version 0.24.0`
   the first time, and later `Update: ultradevx.oopsdex to 0.25.0`. The first time, Microsoft asks in
   a comment if you accept its agreement.

On a computer with Windows, `wingetcreate update ultradevx.oopsdex` does the same for later versions.

## How similar errors are found

First, `explain` tries the patterns of the handbook. A match is a sure answer. If there is
none, it looks for entries that use the same words, like a search engine:

- A word that few entries have, like `circular`, counts more than one that many have.
- A word in the pattern counts more than one in the explanation.
- One wrong letter in a word is fine.

This is only a guess. So we always say "looks similar", and `--json` leaves it out. In a log,
only lines that look like an error are searched, because healthy lines use the same words.

On the website, a search with a few words also looks through the security checks, and then through the names of malware and
the guides. These have a list of their own in `search.json`, so they never push an error away.

`similar.go` does this in the program, and `bot/search.js` does the same for the bot and the
website. The searches in [`searches.json`](../internal/explain/testdata/searches.json) test
how good it is, and that both find the same. If a search doesn't find what it should, add
it there.

## How the Discord bot works

[`bot/`](../bot) answers commands like `/explain` in our Discord server. Discord sends
each command as a web request to Cloudflare Workers, a free service that runs small
programs. So there is no server that has to stay on, and nothing that people paste is saved.
It also takes the names for the [thank-you list](#how-the-thank-you-list-works) from our website.

It is written in JavaScript, because Go programs are too large for the free plan. Both
use the same handbook: `go run ./bot` turns it into JSON. The tests check that every
example gives the same result in JavaScript, so the answers can't drift apart.
