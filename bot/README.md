# Oopsie, our bot

Oopsie helps on Discord and on [GitHub](#on-github). This is what it can do on Discord:

| Command | What it does |
| --- | --- |
| `/explain` | Explains an error that you paste, with the cause and the fix |
| `/check` | Finds possible security problems in code that you paste |
| `/contribute` | Shows a beginner task |
| `/news` | Turns notifications for new versions and security problems on or off: it gives the role News, or takes it away |
| **Explain this error** | The same as `/explain`, for a message in the server: hold it (phone) or right-click it, then **Apps** |

It also welcomes each new person in `#introductions`, and gives people the roles that they choose
in `#roles`. Every hour, it starts the update of [our website](../website), and it brings us the
[names for the thank-you list](#names-for-the-thank-you-list).

Only the person who asks sees the answer to a command. Oopsie saves nothing, and on Discord it answers only from
the [handbook](../handbook), without AI. Only [the chat](#the-chat-on-our-website-and-in-the-app) can use one.

## On GitHub

| When | What Oopsie does |
| --- | --- |
| `/take` or `/drop` in a task | Gives the task to the person, or takes it back |
| A task was quiet for a week | Asks the person how it is going. After another week, the task is free again |
| A new pull request, also of the team | Takes a first look: is the task linked, is the Go code formatted, and do the files of the handbook pass our tests |
| Its tests fail | Shows the few lines of the log that matter, and how to try it at home. Says so when they pass |
| It is merged, and the person isn't in the team | Says thanks, and shows a free task that is similar |
| Somebody outside of the team didn't answer our review for a week | Asks once if the person needs help |

It never approves or merges anything, and never runs code from a pull request. It runs in GitHub
Actions and not in the worker below:

| Workflow | Script |
| --- | --- |
| [take.yml](../.github/workflows/take.yml) | [take.sh](../scripts/take.sh) |
| [first-look.yml](../.github/workflows/first-look.yml) | [scripts/look](../scripts/look/main.go) |
| [failed-tests.yml](../.github/workflows/failed-tests.yml) | [scripts/failed](../scripts/failed/main.go) |
| [thanks.yml](../.github/workflows/thanks.yml) | [thanks.sh](../scripts/thanks.sh) |
| [quiet-tasks.yml](../.github/workflows/quiet-tasks.yml) | [quiet.sh](../scripts/quiet.sh) and [quiet-pulls.sh](../scripts/quiet-pulls.sh) |

It works without any setup, but then the comments come from `github-actions`. To give Oopsie its own
name and picture, once:

1. [Create the GitHub App](https://github.com/settings/apps/new?name=Oopsie+of+Oopsdex&url=https%3A%2F%2Foopsdex.com&description=Helps+people+who+contribute+to+Oopsdex&public=false&webhook_active=false&issues=write&pull_requests=write&contents=read).
   This link fills in the form: the permissions **Issues** and **Pull requests** (read and write) and
   **Contents** (read), and no webhook.
2. Copy its **Client ID** into the repository variable `OOPSIE_CLIENT_ID`.
3. Click **Generate a private key**, and put the text of that file into the repository secret
   `OOPSIE_KEY`. Then delete the file.
4. Open **Install App**, and install it only on this repository.

## The GitHub App for every project

People install this App to get [failed runs explained in their pull requests](../docs/github-app.md).
It is another App than the one above, which only works in this repository.

GitHub sends a request to `/github` of the same worker when a run ends. [github.js](github.js) checks
its signature, reads the end of the failed step, and looks for the errors of the handbook. The comment
only has text of the handbook, never a line of the log.

To set it up, once:

1. [Create the GitHub App](https://github.com/settings/apps/new?name=Oopsdex&url=https%3A%2F%2Foopsdex.com&description=Explains+failed+runs+in+the+pull+request%2C+with+the+cause+and+the+fix&public=true&webhook_active=true&webhook_url=https%3A%2F%2Foopsie.oopsdex.workers.dev%2Fgithub&events%5B%5D=workflow_run&actions=read&pull_requests=write).
   This link fills in the form: **Actions** (read), **Pull requests** (read and write), the event
   **Workflow run**, and the address of the worker. Choose a long random text as the **Webhook secret**,
   for example from `openssl rand -hex 32`.
2. Put that text into the repository secret `EXPLAIN_APP_SECRET`.
3. Click **Generate a private key**, and put the text of that file into the repository secret
   `EXPLAIN_APP_KEY`. Then delete the file.
4. Copy the **App ID**, the number and not the Client ID, into `EXPLAIN_APP_ID` in
   [wrangler.toml](wrangler.toml). After the merge, the App works.
5. If its address isn't `github.com/apps/oopsdex`, correct it in [docs/github-app.md](../docs/github-app.md).

Don't install it on this repository: here, `failed-tests.yml` explains failed tests already.

## The online MCP server

The same worker answers AI tools at `/mcp`, in [mcp.js](mcp.js): ChatGPT or Cursor add its
address as a connector, and the Claude app has it in
[Claude's directory](https://claude.ai/directory/oopsdex). It has seven tools:

| Tool | What people see | Where its answers are |
| --- | --- | --- |
| `explain_error` | Explain an error message | `handbook/errors/` |
| `check_code` | Find security problems in code | `handbook/security/` |
| `security_help` | Get help after a hack, and stay protected | `handbook/oopsie/` |
| `check_message` | Check a message for scam | `handbook/scam/`, and [scam.js](scam.js) for the links |
| `explain_malware` | Explain the name of a virus | `handbook/malware/`, and [malware.js](malware.js) for the names |
| `search_handbook` | Search the handbook | errors and security |
| `get_entry` | Read a page of the handbook | errors and security |

No other AI answers there, so it has no daily limit. It only reads the handbook, needs no login, saves nothing, and never logs what people send. It can't read
files, so a whole project needs the program: `oopsdex mcp`.

AI apps that can show more than text, like Claude and ChatGPT, get a card for each answer, from [card.js](card.js). It is an
[MCP App](https://modelcontextprotocol.io/seps/1865-mcp-apps-interactive-user-interfaces-for-mcp): one small page that the app shows in
a closed frame. It loads nothing and sends us nothing. Its buttons write into the chat or open a page, only after a click. Every
other AI tool gets the same text as before.

In Claude's directory, the description of a tool may only be about this tool. `bot.test.js`
checks that.

## The chat on our website and in the app

The page [oopsie/](https://oopsdex.com/oopsie/) and the window **Ask Oopsie** of the app answer clear questions themselves, from
[`handbook/oopsie/`](../handbook/oopsie). For the rest, they ask the same worker ([chat.js](chat.js)). How it thinks and why it is safe is in
[docs/ARCHITECTURE.md](../docs/ARCHITECTURE.md#how-the-chat-with-oopsie-works).

| Address | What it does |
| --- | --- |
| `/ask` | An AI of [Cloudflare Workers AI](https://developers.cloudflare.com/workers-ai/) thinks about a question. It needs no key |
| `/mail` | Sends a message to our support. The answer goes to the person who wrote it |

| Limit | For one person | For all together |
| --- | --- | --- |
| Questions to the AI | 8 in a minute, 25 in a day | 40 in a minute, 200 in a day |
| Messages to our support | 2 in a minute, 4 in a day | 60 in a day |

200 answers need fewer than the 10,000 neurons that Cloudflare gives for free each day. If you change `MODEL` or `MOST` in `chat.js`, count again.

To set it up, once:

1. In Cloudflare, open **Email** > **Email Routing** > **Destination addresses** for `oopsdex.com`. The mailbox that gets
   `support@oopsdex.com` must be **Verified** there.
2. Put the address of this mailbox into the repository secret `SUPPORT_TO`, and run `bot.yml`. Without it, the chat shows our address instead.
3. Against somebody who sends a flood of requests, add a rule in Cloudflare under **Security** > **WAF** > **Rate limiting rules**: the
   host `mcp.oopsdex.com` with the path `/ask` or `/mail`, more than 20 requests in 10 seconds from one IP address, then **Block**. It stops them before the worker
   starts, so they don't use up its free requests. The limits above still work without it.

## Names for the thank-you list

On the page [donate/](https://oopsdex.com/donate/), somebody who buys a tea can write a name first. The
page asks the same worker ([tea.js](tea.js)):

1. `/tea` gets the name, the coin, the network and the dollars. It answers with an amount like
   0.993172 USDT, and a ticket. The last digits belong to this person only. With Solana, there is also a
   code for the QR code. The wallet writes it into the payment, so we know whose it is even if somebody
   changes the amount. A tea starts at 10 cents. With Bitcoin nobody can send so little, so then the
   answer has the smallest amount that works, and the page says so.
2. `/tea/look` gets the ticket, and looks for a payment with exactly this amount in public lists of the
   networks ([payments.js](payments.js)). For Solana it has three, and asks the next one if one doesn't work.
   The page asks again until it is there.
3. Only then, Oopsie asks in `#donation-names`, a private channel of our Discord server that only the owner sees:

| Button | What it does |
| --- | --- |
| **Show** | The name gets on the list in about a minute. It also starts the update of the website, which keeps it |
| **No** | The name doesn't get on the list |
| **Another name** | You type a name, if the person told you who it was. An empty one means without a name |
| **Keep it without a name** | The list says "Somebody" |
| **All open teas** | Shows what still waits for your answer. Only you see it |
| **Change the name** | Stays below every answer, also after a long time. Leave the name empty to take it away |

If several names fit, each one has its own button with the name.

- **A click only counts from the owner of the server,** or from somebody with the permission **Administrator** or
  **Manage Server**. So it's no problem if more people see the channel one day.
- **If the channel doesn't work,** because it is deleted or Oopsie may not write there, the question is a direct
  message to the owner, like before. Oopsie reads both places before it asks, so it never asks twice. If the
  channel is deleted, its open questions come again as direct messages. The ID of the channel is `NAMES` in `tea.js`.
- In the channel, the last line of a question calls the owner. Without that, Discord makes no sound.

- **The last digits are counted, not random** ([counter.js](counter.js)), so the same amount only comes again
  after all the others: 9000 with USDT, USDC and SOL, 900 with ETH, and 90 with BTC, for each base amount. None
  ends with 0. The counter is a Durable Object of Cloudflare, one for each coin. It saves only numbers, and
  deletes those that nobody used for a week. If it doesn't answer, the digits are random, and the log says so.
- **🍵 is sure, 🤔 is a guess.** Some exchanges take their fee from the amount, and some people don't type the
  last digits. So a payment without some of them counts as "maybe" at once, and after ten minutes also one
  between half and double of the amount. And if somebody tells the page that they sent another amount, like 5
  USDT, `/tea/look` gets that as `sent`, and Oopsie looks for it at once. Everybody can see payments and say
  so, so look at the time before you click. An amount with the last digits of somebody else never counts,
  except with Bitcoin, where nobody can see that. If the exact ticket for it comes before the owner answers, Oopsie changes the
  message to the right name. After a **No**, it writes a new one. Without the exact amount, each ticket gets
  only one question. If two people say that they sent the same, both names are in the message.
- **The ticket is signed,** so nobody can change its name, amount or time. It works for three days. The key
  comes from `DISCORD_BOT_TOKEN`: with a new token, the old tickets stop working.
- **For BTC, ETH and SOL, the amount follows the price of now** ([amount.js](amount.js)), from Coinbase or
  Kraken. Without a sensible price, there is no amount. If a coin gets close to the limits in `SENSIBLE`,
  change them. With Bitcoin, an amount is never below 600 satoshis, because nobody can send less than about 330
  to our address, and many wallets want 546.
- Every hour, Oopsie looks whether the website really has the name, and starts the update again if not.
- **A name is never lost.** It is in two places: in `gifts.json` on the website, and in the small database of the
  bot, table `names`. Each one also has the time of the last change, and the newer one is right. Every build reads the
  names of the bot, and the bot reads `gifts.json` every ten minutes, so each copy repairs the other. For a
  name that was taken away, both keep only that fact and the time, so an old copy can't bring it back.
- Only our own website may use both. One person can ask ten times in a minute. For that limit, Cloudflare
  gets a code and not the IP address (`TEA_LIMIT` in [wrangler.toml](wrangler.toml)).
- Nobody can use Oopsie to keep the public lists busy: it looks for the same coin and network at most every
  ten seconds, keeps what it found in the cache of Cloudflare, and goes on from there. All searches together
  have a limit too (`SOURCE_LIMIT`).
- It needs `DISCORD_BOT_TOKEN` and `WEBSITE_KEY`, see [below](#publish-it), and in `#donation-names` the permissions
  **View Channel**, **Send Messages** and **Read Message History**. So that the direct message works too, the owner
  must allow messages from members of our server, in the privacy settings of Discord.
- **No payment is forgotten** ([queue.js](queue.js)). Every ten minutes, Oopsie reads the payments on the website
  (they are new every hour), and asks about each one that has no name and no message yet. So it also works if somebody
  closed the page, or never typed a name. At most five new messages come at once, and the next run sends the rest.
- **For a guess, it compares the payment with everybody who asked for an amount** in the three days before it. The
  message says why somebody fits:

  | What fits | Points |
  | --- | --- |
  | The exact amount on this network, or our QR code | It is sure, and the others don't count |
  | Exactly what somebody typed under "I sent another amount" | 7, or 6 with another coin or network |
  | Exactly our amount, but with another coin or network | 7 |
  | Our amount without its last digits | 6, or 4 with another coin or network |
  | The same last digits, but less, like after a fee | 6, or 5 |
  | Up to half less | 3, or 1 |
  | The same value in dollars, 5% more or less | 3 |
  | Only the same coin and network | 1 |
  | It came within 30 minutes, or within 6 hours | 2 or 1 more |

  Whoever has 3 points or more is in the message, the best one first, and "probably" starts at 6. If nobody
  fits, the message starts with 🫖. **The points never decide:** a name only gets on the list after your click.
- **What still waits:** if a payment has no answer after a day, one message 📋 lists all of them with links. It comes
  again every day until each one has an answer.
- **What it saves:** each name with its coin, network, amount and time, and what the person typed as another amount,
  for four days or until you say yes. The payments, the names that you said yes to, and which message says thanks stay
  as long as the tea is on the list, which has at most 200. It is in the same Durable Object as the counter. If it
  doesn't answer, everything works as before, only without these guesses, the live list and the thank-yous, and the
  log says so. If you change that, change the page `privacy/` too.

### What happens after the answer

[thanks.js](thanks.js) does two things at once, because a build of the website takes 10 to 40 minutes:

- **The live list.** `/teas` answers the page `donate/` with the newest teas: the last `gifts.json`, and on top of it
  the names and payments that no build has yet. It only has what the page shows anyway. Cloudflare keeps the answer for
  30 seconds. If `gifts.json` marks a payment as our own money (`ours` in `website/thanks.go`), nobody asks about
  it, thanks for it or shows it.
- **The thank-you in `#donations`,** which everybody can read: one message for each tea with an answer, also if it has no
  name. If the name changes, this message changes too. If somebody deletes it, it doesn't come back. The cups, the
  prices and the public pages of the networks come from [internal/gifts/rules.go](../internal/gifts/rules.go), like
  for the page. For BTC, ETH and SOL, the price of that moment says which tea it was. The ID of the channel is
  `DONATIONS` in `thanks.js`. If a message fails, the next try is within ten minutes.

You can also change a name on GitHub, see [website/README.md](../website/README.md#the-thank-you-list).

## Work on it

You need Go and Node.js 24. There is nothing to install.

```sh
go run ./bot > bot/handbook.json   # the handbook for the bot, again after every change to it
node --test bot/bot.test.js
```

| File | What is in it |
| --- | --- |
| `worker.js` | Receives a command and chooses the answer |
| `chat.js` | The chat: the AI, the messages to our support, and their limits |
| `match.js` | Finds the answer to a message in `handbook/oopsie/`. The website uses it too |
| `hide.js` | Hides passwords and keys in such a message. The website uses it too |
| `search.js` | Finds errors and problems, with the same rules as the program, and errors that look similar |
| `reply.js` | Writes the messages |
| `welcome.js` | Welcomes new people |
| `website.js` | Starts the update of the website every hour |
| `tea.js` | The names for the thank-you list, and the questions about them |
| `thanks.js` | The live thank-you list for the page, and the thank-yous in `#donations` |
| `cups.js` | How an amount looks, and which tea it buys. The website uses it too |
| `amount.js` | The amount that somebody has to send, and the prices for it |
| `counter.js` | Counts the last digits of these amounts, in a small database |
| `queue.js` | Keeps the names and the payments, and compares them |
| `payments.js` | Finds the payments for it, with the same rules as [internal/gifts](../internal/gifts) |
| `names.js` | The rules for such a name. The website uses them too |
| `roles.js` | The roles that people choose for themselves, and the window for it |
| `setup.js` | Creates these roles, and the message in `#roles` |
| `github.js` | The GitHub App: explains failed runs in pull requests |
| `hex.js` | Reads a signature |
| `discord.js` | Asks Discord to do something |
| `commands.js` | The list of commands, and sends it to Discord |
| `export.go` | Turns the handbook, and the rules for payments, into JSON |

## Publish it

After a merge, [bot.yml](../.github/workflows/bot.yml) publishes it on Cloudflare Workers. It
needs the repository secret `CLOUDFLARE_API_TOKEN`, made with Cloudflare's template
"Edit Cloudflare Workers". If the token can use several accounts, also set
`CLOUDFLARE_ACCOUNT_ID`.

The first publishing with `[[migrations]]` in `wrangler.toml` makes the small database of the counter, on the
free plan too. After that, `wrangler rollback` can't go back to a version from before it: revert the commit of
the problem instead, and leave that part in the file.

To welcome new people, to give roles and to ask about names for the thank-you list, Oopsie also needs its own token, as the secret `DISCORD_BOT_TOKEN`.
Without it, only the commands work.

To update the website every hour, and with a new name, it needs a key for GitHub, as the secret `WEBSITE_KEY`: a
[fine-grained token](https://github.com/settings/personal-access-tokens/new) only for this
repository, with the permission **Actions: Read and write** and nothing else. This key can start
every workflow, also a release, so nobody else may have it. When it gets too old, make a new one,
change the secret, and run `bot.yml` again.

Only once: put the address of the worker into the Discord app, under **General
Information** > **Interactions Endpoint URL**. After a change in `commands.js`, run that file.

For the roles, Oopsie needs the permission **Manage Roles**, and its own role must be above the
ones that people choose and below `Maintainer`: a bot can only give roles below its own. After a
change of the list in `roles.js`, run `setup.js`.
