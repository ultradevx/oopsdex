<p align="center"><img src="docs/logo.svg" alt="" width="120"></p>

<h1 align="center">Oopsdex</h1>

<p align="center"><b>Finds security problems in your code and signs of malware on your computer. Explains errors, and how to fix them.</b></p>

<p align="center">
<a href="https://github.com/ultradevx/oopsdex/releases/latest"><img src="https://img.shields.io/github/v/release/ultradevx/oopsdex?label=release&color=ff4b33" alt="Newest release"></a>
<a href="https://github.com/ultradevx/oopsdex/actions/workflows/ci.yml"><img src="https://github.com/ultradevx/oopsdex/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
<a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-ff4b33" alt="License: MIT"></a>
</p>

Point Oopsdex at your project, and it shows possible security problems in the code,
known ones in the packages it installs, and the outside addresses that it talks to.
It also looks for signs of malware on your computer, and at a program before you start it.
Did you get an error? Paste it, or point Oopsdex at the log, and get the cause and the fix.

Behind it is a handbook written by developers, for every stack: Laravel, Django, Node, Docker,
Go, Rust…

- **Reviewed:** a developer looked at every fix. Each fix says what [ran on a real app](labs/README.md#what-the-labels-mean), when and with which versions.
- **We never collect your data.** No account, no telemetry, no tracking. Your code and logs stay on your
  computer, and a [test on every change](https://github.com/ultradevx/oopsdex/actions/workflows/private.yml)
  proves that Oopsdex sends nothing by itself. [Check it yourself](https://oopsdex.com/privacy/).
- **Always the same answer,** also in your CI and inside your AI tool.

Four ways to start:

- **[Check your project](https://oopsdex.com/check/)** or **[paste your error](https://oopsdex.com/#error)** on the website, without installing anything. Your code stays on your device.
- **[Get it for VS Code](https://marketplace.visualstudio.com/items?itemName=ultradevx.oopsdex)**: it underlines possible security problems while you work.
- **[Connect it in Claude](https://claude.ai/directory/oopsdex)**: ask about your code or an error in the Claude app, without installing anything.
- **[Install it](#install)** for your terminal.

> 🚧 **Oopsdex is young, and your help matters.** It has more than 90 security checks and knows more than
> 470 errors, and a lot is still missing.
> **[Pick a task](https://oopsdex.com/contribute/)**: many are one small text file, and good
> for a first pull request. Questions are welcome on [Discord](https://discord.gg/KgAMnmDbje).

<p align="center"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/demos/oopsdex-dark.gif"><img src="docs/demos/oopsdex.gif" width="880" alt="Oopsdex in a terminal. First it finds two possible problems in a small project, and somebody looks through them with the arrow keys. Then somebody pastes a database error of Laravel into its start screen, and it shows the cause and the fix. Then it runs npm run build, which fails, and explains why below the output. Last, it watches the log of a running app and explains each new error once."></picture></p>

## Install

The [install page](https://oopsdex.com/install/) has one command for each system.

**Download it** (you don't need Go):

| System | File |
| --- | --- |
| Windows | [oopsdex_windows_amd64.exe](https://github.com/ultradevx/oopsdex/releases/latest/download/oopsdex_windows_amd64.exe) |
| macOS, Apple chip (M1 or newer) | [oopsdex_darwin_arm64](https://github.com/ultradevx/oopsdex/releases/latest/download/oopsdex_darwin_arm64) |
| macOS, Intel chip | [oopsdex_darwin_amd64](https://github.com/ultradevx/oopsdex/releases/latest/download/oopsdex_darwin_amd64) |
| Linux | [oopsdex_linux_amd64](https://github.com/ultradevx/oopsdex/releases/latest/download/oopsdex_linux_amd64) |

Rename the file to `oopsdex` (`oopsdex.exe` on Windows) and put it in a folder
that is in your `PATH`. On macOS and Linux, also run `chmod +x oopsdex`. The
files aren't signed yet, so Windows or macOS may warn you the first time. The
[Code signing policy](app/README.md#code-signing-policy) says how we want to
sign the ones for Windows. ARM versions and checksums are on the
[releases page](https://github.com/ultradevx/oopsdex/releases/latest).

**To see that a file really comes from here,** ask GitHub or [cosign](https://docs.sigstore.dev/cosign/system_config/installation/).
[Check a download](docs/check-a-download.md) explains it, and how to build exactly the same file from
the code.

```sh
gh attestation verify oopsdex_linux_amd64 --repo ultradevx/oopsdex

# For releases after v0.24.0, without an account. Also download oopsdex_linux_amd64.sigstore.json
cosign verify-blob oopsdex_linux_amd64 --bundle oopsdex_linux_amd64.sigstore.json \
  --certificate-identity-regexp '^https://github\.com/ultradevx/oopsdex/\.github/workflows/release\.yml@refs/' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

**Or start it with npx**, without installing it, if you have [Node.js](https://nodejs.org). Each
command below works like this too:

```sh
npx oopsdex check
```

**Or use it with [Docker](docs/docker.md)**, without installing it:

```sh
docker run --rm -v "$PWD:/src" ghcr.io/ultradevx/oopsdex check
```

**Or install it with [Homebrew](https://brew.sh)** on macOS or Linux. The third line is the
[desktop app](app/README.md), only for macOS:

```sh
brew tap ultradevx/oopsdex https://github.com/ultradevx/oopsdex
brew install ultradevx/oopsdex/oopsdex
brew install --cask ultradevx/oopsdex/oopsdex-app
```

**Or install it with [Scoop](https://scoop.sh)** on Windows:

```powershell
scoop bucket add oopsdex https://github.com/ultradevx/oopsdex
scoop install oopsdex
```

**Or install it with apt** on Ubuntu, Debian and others like them. Then it gets new versions like
all your other programs. The app is `oopsdex-app`:

```sh
curl -fsSL https://oopsdex.com/apt/oopsdex.sources | sudo tee /etc/apt/sources.list.d/oopsdex.sources
sudo apt update
sudo apt install oopsdex
```

**Or install a package** on Linux, which also sets up the Tab key. The
[releases page](https://github.com/ultradevx/oopsdex/releases/latest) has one for Ubuntu and Debian
(`.deb`) and one for Fedora (`.rpm`), each for Intel and ARM:

```sh
sudo apt install ./oopsdex_*.deb
sudo dnf install ./oopsdex-*.rpm
```

**Or use it with [Nix](https://nixos.org)** on Linux, or on a Mac with an Apple chip. It builds the
newest code:

```sh
nix run github:ultradevx/oopsdex -- check    # once, without installing it
nix profile install github:ultradevx/oopsdex
```

**Or install it with [Go](https://go.dev/dl/)** 1.25 or newer:

```sh
go install github.com/ultradevx/oopsdex@latest
```

**To update,** run `oopsdex update`. It asks GitHub for the newest version and shows the
command for your computer. If you downloaded Oopsdex from GitHub, `oopsdex update --install` does
it for you: it checks the download with `checksums.txt` before it replaces anything.

## Use

Type `oopsdex` in your project. Paste an error, or choose from the menu:

![The start screen of Oopsdex: its name with two eyes, a line to paste an error in, and a menu](docs/start.png)

Everything also works as a command:

```sh
oopsdex check                                # possible security problems in this folder
oopsdex check --since main                   # only on the lines that you changed
oopsdex packages                             # known security problems in installed packages
oopsdex guard                                # signs of malware on this computer
oopsdex guard --file setup.exe               # look at a program before you start it
oopsdex explain storage/logs/laravel.log     # the errors in a log, with their causes and fixes
oopsdex explain "npm error code ERESOLVE"    # an error you paste
oopsdex cause ci.log                         # the error in a long log that made the rest fail
oopsdex run -- npm run build                 # run a command, and explain its errors if it fails
oopsdex explain                              # the last command that failed, with a hook in your shell
oopsdex watch --docker shop-app-1            # the errors of a container, as they happen
oopsdex doctor                               # everything at once, one line for each part
```

**[All commands](docs/commands.md)**, also for scripts, the Tab key and
[the hook for your shell](docs/commands.md#the-last-command-that-failed).

## What it can do

| Feature | What it does |
| --- | --- |
| <a id="security-checks"></a>**[Find security problems](docs/security-checks.md)** | [In your code](https://oopsdex.com/security/), like SQL injection, and passwords and keys in every file. Some it can fix by itself |
| <a id="packages-with-known-problems"></a>**[Check your packages](docs/packages-and-addresses.md#packages-with-known-problems)** | Shows which ones have known security problems, and the command to update them. It also works [without internet](docs/packages-and-addresses.md#packages-with-known-problems). [The news](https://oopsdex.com/news/) has new ones every hour |
| **[Look for malware](docs/commands.md#signs-of-malware)** | `oopsdex guard --scan` looks at your downloads and at what starts and runs, together with your antivirus program. `oopsdex guard` finds signs of malware that steals passwords, also in the install scripts of your npm packages. If there is something, you get the steps, also for when you already opened it |
| **[Free a port](docs/commands.md#which-program-has-this-port-and-how-do-i-free-it)** | `oopsdex ports` shows which program waits at which port, from which folder and since when. With a key, you stop it, pause it or open it. Before a stop or a pause, it says what happens, and asks |
| **[Is this computer protected?](docs/commands.md#is-this-computer-protected)** | `oopsdex guard --protection` says whether your antivirus program, firewall and updates are on, and how to turn them on, step by step |
| <a id="who-does-your-app-talk-to"></a>**[See who your app talks to](docs/packages-and-addresses.md#who-does-your-app-talk-to)** | Every outside address in your code, and the ones it contacts while it runs |
| <a id="share-a-log-without-its-secrets"></a>**[Share a log safely](docs/commands.md#share-a-log-without-its-secrets)** | Hides passwords, keys, emails, IP addresses, card numbers and IBANs first |
| <a id="how-oopsdex-helps"></a>**[Explain errors](docs/commands.md#explain-errors)** | From logs, builds, tests and CI, also while your app runs. It knows [errors](https://oopsdex.com/errors/) of more than 50 languages and tools |
| **[Find the first error](docs/commands.md#the-first-error-in-a-long-log)** | `oopsdex cause ci.log` reads a whole log of a CI job, a build or a server, and names the error that made the rest fail |
| **[Update your framework](docs/commands.md#what-an-update-changes)** | `oopsdex changes` says what works differently after the update, although there is no error, and which lines of your code to look at |
| <a id="everything-at-once"></a>**[Look at the whole project](docs/commands.md#everything-at-once)** | `oopsdex doctor` gives one line for the code, logs, packages, versions and services |
| <a id="dashboard"></a>**[Dashboard](docs/dashboard.md)** | Security problems, errors and the requests to your app, in one terminal screen |
| <a id="in-github-actions"></a>**[GitHub Actions](docs/github-actions.md)** | Shows security problems in every pull request, and explains why a job failed |
| <a id="in-gitlab"></a>**[GitLab](docs/gitlab.md)** | Shows security problems in every merge request |
| <a id="in-azure-and-bitbucket"></a>**[Azure Pipelines and Bitbucket](docs/azure-and-bitbucket.md)** | Shows security problems in every run or pull request |

Oopsdex runs on your computer. `explain` and `check` work offline, and your code and logs never
leave it. The few commands that need the internet say what they send.

**It doesn't find everything.** Oopsdex reads code line by line, so some results are fine, and
"nothing found" doesn't mean that an app is secure. For SQL injection in JavaScript, TypeScript and Python,
it also follows a value inside one function, from the request of a visitor to the query. It
[can't follow a value](docs/security-checks.md#following-a-value) into another function or file.

`oopsdex guard` isn't an antivirus program: it only knows a few typical signs of malware. For one file, it
also asks Microsoft Defender on Windows, or ClamAV on macOS and Linux if you have it. So keep your
antivirus program on.

## In VS Code

The [Oopsdex extension](editors/vscode) underlines possible security problems while you write,
with the risk and the fix. It also explains an error that you select. It uses the program, so
[install Oopsdex](#install) first.

- **VS Code:** get it on the [Marketplace](https://marketplace.visualstudio.com/items?itemName=ultradevx.oopsdex).
- **VSCodium, Cursor and Windsurf:** get it on [Open VSX](https://open-vsx.org/extension/ultradevx/oopsdex).

To try it, open the [`examples`](examples) folder. It has a small, real file for each security
check.

## In Neovim

The [Oopsdex plugin](editors/neovim) explains the error under the cursor or in the selected lines:
`:Oopsdex` shows the cause and the fix in a small window. It uses the program too.

## In JetBrains IDEs

The [Oopsdex plugin](editors/jetbrains) for IntelliJ IDEA, PhpStorm, PyCharm and the others explains
an error that you select in the editor, the console or the terminal. It uses the program too.

## In other editors

`oopsdex lsp` is a language server: it shows possible security problems while you write, in every
editor that knows LSP. **[Add it to Neovim, Helix or Emacs](docs/editors.md).** For Zed, there is an
[extension](editors/zed).

## In your browser

Select an error on a page, right-click it and choose **Explain with Oopsdex**: a small window
shows the cause and the fix. The [extension for Chrome and Firefox](editors/browser) works
offline and without the program, can't read your pages, and sends nothing anywhere.

## In your AI tools (MCP)

Ask Claude, ChatGPT or another AI tool, and it looks in Oopsdex instead of guessing. It has seven tools
online, some for developers and some for everybody:

| What it does | What you can say | What you get |
| --- | --- | --- |
| **Explain an error message** | "npm install stops with ERESOLVE. Why?" | The cause, and how to fix it |
| **Find security problems in code** | "Look at this login code." | Each possible problem, its risk and the fix |
| **Get help after a hack, and stay protected** | "A man called me, and I gave him access to my computer." | What to do now, step by step. Also how to protect yourself, a phone or your children |
| **Check a message for scam** | "Is this SMS from the post real?" | The tricks in it, and where each link really goes |
| **Explain the name of a virus** | "My antivirus shows Trojan:Win32/Wacatac.B!ml." | What it does, and what you do now |
| **Search the handbook** | "What does Oopsdex know about CORS?" | A list of the pages that fit |
| **Read a page of the handbook** | "Show me the page about a missing APP_KEY." | The whole page |

The answers come from our handbook, which our team reviewed. No AI makes them up.

| AI tool | How to add it |
| --- | --- |
| Claude app | [Connect it in Claude's directory](https://claude.ai/directory/oopsdex), without installing anything |
| Claude Code | `claude mcp add oopsdex -- oopsdex mcp` |
| Codex | `codex mcp add oopsdex -- oopsdex mcp` |
| Gemini CLI | `gemini mcp add oopsdex oopsdex mcp` |
| ChatGPT | Add `https://mcp.oopsdex.com/mcp` as a connector |
| Cursor, VS Code, Claude Desktop | [Add a few lines, or open one file](docs/ai-tools.md) |

The commands use the program on your computer, so [install it](#install) first. It has
[more tools](docs/ai-tools.md#all-tools), and can check your whole project. In the Claude app and ChatGPT, Oopsdex runs online: it only sees what the AI tool
sends to it, and saves nothing.

<a id="skills-for-claude-code"></a>**[All AI tools, step by step](docs/ai-tools.md)**. There are
also [eight skills](docs/ai-tools.md#skills-for-claude-code) for Claude Code and
[for the Claude app](docs/ai-tools.md#in-the-claude-app).

[![ultradevx/oopsdex MCP server](https://glama.ai/mcp/servers/ultradevx/oopsdex/badges/score.svg)](https://glama.ai/mcp/servers/ultradevx/oopsdex)

## The handbook: written by developers, for developers

Everything that Oopsdex knows is in small text files in [`handbook/`](handbook), sorted by
stack. Each one describes one problem, its cause and the fix, like
[missing-app-key.md](handbook/errors/php/laravel/missing-app-key.md?plain=1).

**You don't need to know Go to contribute.** Did you solve an error at work? Add it, so the next
developer doesn't lose the same hours.

Every entry is reviewed before it's merged. Many are also tested: we cause the error in a
[real app](labs), apply a step of the fix and check that the error is gone. For security checks, we
attack the app before and after the fix. What has no test yet says so.
**[See the evidence](labs/evidence/README.md).**

**Do you build a tool of your own?** All of it is also in one JSON file: [use our data](docs/data.md).

## Roadmap

These are planned, and open for you to build:

- In more editors: [JetBrains](https://github.com/ultradevx/oopsdex/issues/669)
- Easier to install on Windows, with [winget](https://github.com/ultradevx/oopsdex/issues/663)
- [A GitHub App](https://github.com/ultradevx/oopsdex/issues/1088) that explains failed CI runs in the pull request
- Security checks that [follow where a value comes from](https://github.com/ultradevx/oopsdex/issues/1063)
- [The website in your language](https://github.com/ultradevx/oopsdex/labels/translation)

[All open tasks](https://oopsdex.com/contribute/), from small to expert. Write `/take` in a
comment on a task, and it is yours.

[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) explains how it all fits together.
Have an opinion on what should come first? Tell us in
[Discussions](../../discussions).

## Contributing

All contributions are welcome. [Help build Oopsdex](https://oopsdex.com/contribute/)
lists the open tasks for your first pull request, the bigger ones, and the errors that are
waiting. Start with [CONTRIBUTING.md](CONTRIBUTING.md), look for issues labeled
[`good first issue`](../../issues?q=is%3Aissue+is%3Aopen+label%3A%22good+first+issue%22),
or share your ideas in [Discussions](../../discussions).

**Did Oopsdex help you?** Give it a star ⭐, so other developers find it too.

## License

[MIT](LICENSE)
