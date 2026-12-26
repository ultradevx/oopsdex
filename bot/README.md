# Oopsie, our Discord bot

| Command | What it does |
| --- | --- |
| `/explain` | Explains an error that you paste, with the cause and the fix |
| `/check` | Finds possible security problems in code that you paste |
| `/contribute` | Shows a beginner task |
| `/news` | Turns notifications for new versions and security problems on or off: it gives the role News, or takes it away |
| **Explain this error** | The same as `/explain`, for a message in the server: hold it (phone) or right-click it, then **Apps** |

It also welcomes each new person in `#introductions`, and gives people the roles that they choose
in `#roles`. Every hour, it starts the update of [our website](../website).

Only the person who asks sees the answer. Oopsie saves nothing, and it answers only from
the [handbook](../handbook), without AI.

## The online MCP server

The same worker answers AI tools at `/mcp`, in [mcp.js](mcp.js): the Claude app, ChatGPT or
Cursor add its address as a connector. It has four tools, `explain_error`, `search_handbook`,
`get_entry` and `check_code`, with the same search as the bot. It only reads the handbook, needs
no login, saves nothing, and never logs what people send. It can't read files, so a whole
project needs the program: `oopsdex mcp`.

## Work on it

You need Go and Node.js 24. There is nothing to install.

```sh
go run ./bot > bot/handbook.json   # the handbook for the bot, again after every change to it
node --test bot/bot.test.js
```

| File | What is in it |
| --- | --- |
| `worker.js` | Receives a command and chooses the answer |
| `search.js` | Finds errors and problems, with the same rules as the program, and errors that look similar |
| `reply.js` | Writes the messages |
| `welcome.js` | Welcomes new people |
| `website.js` | Starts the update of the website every hour |
| `roles.js` | The roles that people choose for themselves, and the window for it |
| `setup.js` | Creates these roles, and the message in `#roles` |
| `discord.js` | Asks Discord to do something |
| `commands.js` | The list of commands, and sends it to Discord |
| `export.go` | Turns the handbook into JSON |

## Publish it

After a merge, [bot.yml](../.github/workflows/bot.yml) publishes it on Cloudflare Workers. It
needs the repository secret `CLOUDFLARE_API_TOKEN`, made with Cloudflare's template
"Edit Cloudflare Workers". If the token can use several accounts, also set
`CLOUDFLARE_ACCOUNT_ID`.

To welcome new people and to give roles, Oopsie also needs its own token, as the secret `DISCORD_BOT_TOKEN`.
Without it, only the commands work.

To update the website every hour, it needs a key for GitHub, as the secret `WEBSITE_KEY`: a
[fine-grained token](https://github.com/settings/personal-access-tokens/new) only for this
repository, with the permission **Actions: Read and write** and nothing else. This key can start
every workflow, also a release, so nobody else may have it. When it gets too old, make a new one,
change the secret, and run `bot.yml` again.

Only once: put the address of the worker into the Discord app, under **General
Information** > **Interactions Endpoint URL**. After a change in `commands.js`, run that file.

For the roles, Oopsie needs the permission **Manage Roles**, and its own role must be above the
ones that people choose and below `Maintainer`: a bot can only give roles below its own. After a
change of the list in `roles.js`, run `setup.js`.
