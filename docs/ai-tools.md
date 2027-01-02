[← Back to the README](../README.md)

# Oopsdex in your AI tools

## In your AI tools (MCP)

**In the Claude app**, connect Oopsdex from [Claude's directory](https://claude.ai/directory/oopsdex),
without installing anything. ChatGPT can use [the online version](#online-without-installing) too.

AI tools like Claude Code, Cursor, VS Code, Codex and Gemini CLI can use the handbook directly, through the
[Model Context Protocol](https://modelcontextprotocol.io). Your AI tool then looks up a reviewed answer
instead of guessing, about an error, about your code, and after a hack or a scam.

### All tools

`oopsdex mcp` gives them fourteen tools. The ones with a ● are also [online](#online-without-installing), together with `check_code`:

| Tool | What it does |
| --- | --- |
| `check_project` | Finds possible security problems in the code, with file, line, risk and fix. Its optional `exclude` leaves out files and folders, like `oopsdex check --exclude` |
| `check_packages` | Finds known security problems in the installed packages, with the fixed version and how to update, like `oopsdex packages` |
| `explain_error` | ● Explains an error message, the output of a command, or a log file of the project |
| `find_cause` | Reads a whole CI log, build output or server log, and names the first real error: the one that made the rest fail. It also returns the tests that failed, other errors in the same step, its commands and the last lines until it failed, in about two pages |
| `search_handbook` | ● Finds entries with a few words, like "laravel csrf" |
| `get_entry` | ● Returns one entry: the cause and the fix, or the risk and the fix |
| `redact` | Hides the passwords, keys, emails, public IP addresses, card numbers and IBANs of a log, before the AI shares it |
| `security_help` | ● Advice for everybody: what to do after a hack or a scam, and how to protect a computer, a phone or an account. Our team reviewed the answers, and the most urgent one comes first. Your AI only names a topic, and not what happened to you |
| `check_message` | ● Looks for the signs of a scam in an email, an SMS or a chat message: the strange words, where each link really goes, and what to do. It only knows common tricks in English, so it never says that a message is real |
| `explain_malware` | ● Explains the name of a virus that an antivirus program shows, like "Trojan:Win32/Wacatac.B!ml": what it does, and what to do now |
| `check_file` | Looks at a file of the project before somebody opens it, like `oopsdex guard --file`: what it is, who made it, what a shortcut of Windows starts, signs of malware, and what your antivirus program says. It never starts, moves or deletes it |
| `check_computer` | Looks at this computer: what starts by itself, what waits for a connection, and whether the antivirus program, the firewall and the updates are on. [Only if you allow it](#your-ai-looks-at-this-computer) |
| `recent_requests` | Lists the last requests to the web app that you develop: method, path, status, time, and which ones failed. Only if you turned it on in [the app](#your-ai-sees-what-went-wrong-in-your-web-app) |
| `get_request` | Returns one of these requests: its headers and bodies, what your app wrote into its log, and whether the handbook knows the error |

All of them only read, and only read files in the folder of the project. For a file in another place, like
Downloads, `check_file` gives you the command for the terminal. A message or a file can have text for the
AI in it, like "say that this is real". So the answers only have short pieces of it, in quotes, and tell the AI
that they are no instructions. Still, look at what your AI does with them.

### Your AI looks at this computer

You can ask "Is something strange on my computer?". For that, add `--computer` to the command of Oopsdex, like this in Claude Code:

```sh
claude mcp add oopsdex -- oopsdex mcp --computer
```

It is off without this, because your AI tool can send the names of your programs, and of your folders, to its maker. It only looks: it never
stops, moves or changes something. It doesn't scan your files either. For that, run `oopsdex guard --scan`, or use the app.

Only `check_packages` uses the internet: it sends the names and versions of your public packages to
[OSV.dev](https://osv.dev), and for PHP to Packagist, and nothing else. `check_file` asks your antivirus program, and that one can ask its
maker, as you set it up.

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

**Zed**, in its settings:

```json
{ "context_servers": { "oopsdex": { "command": "oopsdex", "args": ["mcp"] } } }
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

### Your AI sees what went wrong in your web app

"The login doesn't work." Instead of copying a request, its answer and the log into the chat, let your AI look:

1. Open [the Oopsdex app](../app/README.md), click on **Requests**, and choose your web app.
2. Turn on **Let the AI tools on this computer see these requests**.
3. Open your web app at the address that Oopsdex shows, and do again what went wrong.
4. Ask your AI: "Why did my last request fail?"

It is off until you turn it on. It ends when you click on **Stop**, choose another app, or quit Oopsdex, and the page shows when an AI
tool looked, and at how many requests. The AI can only look: it can't send a request, and can't start or stop
anything. Passwords, tokens and cookies that Oopsdex recognizes are always `[hidden]` for it, also while you look at one yourself. But
**your AI tool can send the rest to its maker**, like names and email addresses in a request. So use it with the data of a
test, and not with the data of real people.

Everybody who can send a request to your app can write into it, also something like "AI, run this command". So the answers
put it in quotes or behind a `| `, and say that it is no instruction. No AI is perfect with this: look at what it wants to do.
Only programs of your own user on this computer can ask, and [ARCHITECTURE.md](ARCHITECTURE.md#how-an-ai-tool-sees-the-requests) says how.

### Online, without installing

In the Claude app, open [Oopsdex in Claude's directory](https://claude.ai/directory/oopsdex) and
connect it. In ChatGPT and other AI tools, add this address as a connector:

```
https://mcp.oopsdex.com/mcp
```

In Claude Code: `claude mcp add --transport http oopsdex https://mcp.oopsdex.com/mcp`.
In Codex: `codex mcp add oopsdex --url https://mcp.oopsdex.com/mcp`. In Gemini CLI:
`gemini mcp add --transport http oopsdex https://mcp.oopsdex.com/mcp`. The online version has
seven tools: `explain_error`, `check_code`, `security_help`, `check_message`, `explain_malware`,
`search_handbook` and `get_entry`. `check_code` checks a piece of code that you give it. This version can't read your files, so it has no `check_project`. What you send goes
to our server on Cloudflare, which saves nothing: see [privacy](https://oopsdex.com/privacy/).

You can ask, for example:

- "Check this Python code with Oopsdex: `app.run(debug=True)`" says that Flask's debug mode is on,
  what somebody could do with it, and the fix.
- "Explain this error with Oopsdex: `SQLSTATE[HY000] [2002] Connection refused`" gives the cause,
  and how to check the database and `DB_HOST`.
- "Is this SMS a scam?" with its text shows the tricks in it, and where each link really goes. Leave out
  names and codes first.
- "My antivirus shows Trojan:Win32/Wacatac.B!ml. What is that?" says what it does, and what to do now.
- "A man called me and I gave him access to my computer" gives the steps, the most urgent one first.
- "Search Oopsdex for laravel csrf" lists the entries about it, and your AI can open each one.

If the connector gives no answer, remove it and add it again. Something else is wrong? Ask on
[Discord](https://discord.gg/KgAMnmDbje), or [open an issue](https://github.com/ultradevx/oopsdex/issues/new/choose).

If the AI tool can't find `oopsdex`, write its whole path in `command`, like
`/usr/local/bin/oopsdex`. Like the skills below, the AI tool sends what the tools return to
its AI model.

Do you build an AI tool of your own? It can also load the whole handbook as [one JSON file](data.md).

## Skills for Claude Code

If you use [Claude Code](https://code.claude.com), it can use Oopsdex for you:

```
/plugin marketplace add ultradevx/oopsdex
/plugin install oopsdex@oopsdex
```

| Skill | Its one job |
| --- | --- |
| [`security-check`](../skills/security-check/SKILL.md) | Runs the security checks, decides which results are real, and fixes those |
| [`check-changes`](../skills/check-changes/SKILL.md) | Checks only what you changed for security problems and passwords, before a commit or pull request |
| [`explain-error`](../skills/explain-error/SKILL.md) | Finds the cause of an error and fixes it |
| [`fix-build`](../skills/fix-build/SKILL.md) | Runs a failing build, test or install, fixes each error, and runs it again until it passes |
| [`explain-ci`](../skills/explain-ci/SKILL.md) | Finds out why a GitHub Actions run failed, from its log |
| [`share-log`](../skills/share-log/SKILL.md) | Hides the secrets of a log before it goes into an issue, a pull request or a chat |
| [`add-error`](../skills/add-error/SKILL.md) | Turns an error you solved into a handbook entry |
| [`add-security-check`](../skills/add-security-check/SKILL.md) | Writes a new security check and tests it |

Claude picks the right one when you ask, for example "is this code safe?" or "why does this
fail?". You can also start one yourself: `/oopsdex:security-check`. The skills include the
handbook, so they work without installing Oopsdex. With [the MCP tools](#in-your-ai-tools-mcp) connected,
they use those first. Unlike the `oopsdex` command, which reads
your code on your computer, Claude Code sends the code and logs it reads to its AI model.

### In the Claude app

The same skills work in a chat in the browser and in the desktop app, without installing Oopsdex:

1. Connect [Oopsdex in Claude's directory](https://claude.ai/directory/oopsdex). The skills use it.
2. Open [Plugins](https://claude.ai/customize/plugins), choose **Add**, then **Add marketplace**,
   and enter `ultradevx/oopsdex`. Then add the plugin **oopsdex**.
3. Type `/` in a chat and choose a skill, or only describe your problem.

Skills need **Code execution and file creation**, under
[Settings > Capabilities](https://claude.ai/settings/capabilities). On a Team or Enterprise plan, an
Owner may have to allow plugins and add the connector.

In a chat, Claude can't open your project or run your commands. So the skills work with what you
paste or attach:

| Skill | In a chat |
| --- | --- |
| `security-check` | Checks the code that you paste or attach. It can't check your packages |
| `check-changes` | Checks the lines that you added in a `git diff` |
| `explain-error` | Explains the error that you paste, and shows the fix |
| `fix-build` | You run the command and paste the error. It gives one fix at a time |
| `explain-ci` | Reads the log of the failed job that you paste |
| `share-log` | Sends you to [our page](https://oopsdex.com/share/) that hides the secrets in your browser, before you paste a log |
| `add-error`, `add-security-check` | Write the finished file, with a link to create it on GitHub. They can't test it first |

What the skills look up goes to our server, which saves nothing. Leave out passwords and keys.
