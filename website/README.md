# The website

**https://oopsdex.com/**

It has the downloads of the desktop app and the tools for developers. It also checks a project for security
problems in the browser, and has a box to paste an error or open a log file. There is one page for each security check, each error,
each guide and each kind of malware in the [handbook](../handbook).
Nobody has to write a page: add an entry to the handbook, and its page goes online a few minutes
after the merge.

## Work on it

You only need Go. Run this from the main folder:

```sh
go run ./website -serve   # shows the website on http://localhost:8080
go run ./website -serve -online   # also with the newest version, the contributors and the news
go test ./website
```

After a change, stop it with Ctrl+C and start it again.

The page [check/](https://oopsdex.com/check/) and the lists have their own tests.
They need Node.js 24 or newer, and Chrome:

```sh
npm ci --prefix website   # only axe-core, which the website itself doesn't use
go run ./website
node --test website/check.test.js website/browser.test.js
```

One of them checks the pages with [axe-core](https://github.com/dequelabs/axe-core), so that
everybody can use them: with a keyboard, with a screen reader, or without seeing well. For a new
kind of page, add it to `PAGES` in `browser.test.js`.

The pages are also in other languages, like [Kurdish](https://oopsdex.com/ckb/). Write
every new text in English, as you would without them: the build finds the texts by itself, also
`t("…")` in the scripts. Until somebody translates a new text, it is in English on every page. How
to translate is in [CONTRIBUTING.md](../CONTRIBUTING.md#translating-the-website).

| File | What is in it |
| --- | --- |
| `main.go` | Writes the website into `website/public`, and shows it |
| `site.go` | Reads the handbook and fills the pages |
| `lists.go` | Sorts the lists by language and framework |
| `logos/` | The logos in these lists. A new folder in the handbook works without one |
| `install.go` | The files and commands on the install page, and the files of the desktop app on the start page |
| `languages.go` | Finds the texts of the pages, and replaces them with those of another language |
| `languages/` | One file for each other language |
| `near.go` | Finds the similar errors for the end of each page |
| `malware.go` | The page [malware/](https://oopsdex.com/malware/), one page for each kind, and one for each family that we can say enough about, see [below](#the-pages-about-malware) |
| `kinds.go` | What the page of each kind says: what it does, how people get it, and its signs |
| `guides.go` | The page [guides/](https://oopsdex.com/guides/) and one page for each file in `handbook/guides/` |
| `news.go` | Sorts the [news](https://oopsdex.com/news/). [internal/news](../internal/news) finds them |
| `feed.go` | The Atom feeds for feed readers: the news in `news/feed.xml`, and new entries of the handbook in `feed.xml` |
| `github.go` | Asks GitHub for the newest version, everybody who helped, and who added each entry |
| `memory.go` | Keeps the last answers of GitHub. If GitHub refuses a question, because there were too many in an hour, the build takes those, for at most three days |
| `markdown.go` | Turns the text of an entry into HTML |
| `data.go` | Writes the handbook with its tests into `data/oopsdex.json`, for other tools. [docs/data.md](../docs/data.md) explains it |
| `check.go` | What the page `check/` needs: the program, the handbook, an example and its strict rule. The start page and `share/` use it for a log |
| `donate.go`, `qr.go` | The page `donate/`: the public addresses for gifts, their coins and networks, and the QR codes with only the address. `donate_test.go` has the addresses once more, so nobody can change one unseen |
| `thanks.go` | The thank-you list on that page. [internal/gifts](../internal/gifts) finds the gifts, see [below](#the-thank-you-list) |
| `static/look.js` | The switch between the light and the dark look. It runs before a page is drawn, so nobody sees the wrong look first |
| `static/donate.js`, `static/tea.js` | The window on that page with its steps, and the part that talks to our bot. The rules for a name are in [bot/names.js](../bot/names.js) |
| `static/teas.js` | The thank-you list: its pages, and the newest teas from our bot |
| `static/oopsie.js` | The chat with Oopsie: what it answers by itself, and when it asks the AI of [our bot](../bot/README.md#the-chat-on-our-website-and-in-the-app). `page.js` opens it in a small window over the other pages, and on a phone from the bottom. The browser keeps the chat for a day |
| `browser/` | The Go program that these pages run in the browser |
| `pages/` | The HTML of each kind of page. `parts.html` has parts of pages that are only in English |
| `static/` | The style, the script, the fonts and the preview picture for shared links |
| `static/app.webp`, `static/app-large.webp`, `static/app-dark.webp`, `static/app-dark-large.webp` | The window of the app on the start page, for the light and the dark look, with 1059 x 699 and 2118 x 1398 pixels. It is always a real screenshot of the newest app on a Mac, with transparent corners. A new picture needs the same shape |
| `preview.html` | The source of the preview picture |
| `google.html` | The source of the picture for the results of Google |
| `share.go` | Makes the picture of each error and security check, with its title |
| `share/` | The card and the letters for these pictures, and the files that make them |

**Colors:** every page has a light and a dark look. Take the colors from the lists at the top of `static/style.css`, like
`var(--box)`, and look at your change in both, with the switch at the top of the page, on a phone after a tap on the menu. The header is `var(--top)`. A color that is written
directly into a rule has to fit both looks, like the yellow of the buttons.

The box uses the same search as our Discord bot, [bot/search.js](../bot/search.js). If no error
matches exactly, it shows up to three that look similar. The search runs in
the browser, so what people paste or open is never sent anywhere. For a log with more than 40 lines, the
start page shows the first real error, like `oopsdex cause`, with the same Go code. The page `check/` works the
same way, and only asks two public lists about packages after a click. How it works is in
[ARCHITECTURE.md](../docs/ARCHITECTURE.md#how-the-check-on-the-website-works). Please keep it that
way: no tracking, and no files from other websites. That's why the pictures of the contributors are
copied when the website is built.

## The pages about malware

A new file in `handbook/malware/` or `handbook/guides/` gets its place by itself:

- **Each kind** has a page, like [malware/stealer/](https://oopsdex.com/malware/stealer/), with all of its families.
- **A family has its own page** only if we can say enough about it. The rule is `enough` in `malware.go`: two websites as
  sources, the year, a text of at least 110 letters, and another name, a name of a file, or other malware that is named
  with it. All others are a line on the page of their kind, like `malware/stealer/#lumma-stealer`. Google calls hundreds
  of nearly empty pages "scaled content", and that hurts the whole website. So to give a family its page, add a second source
  or its year. Please don't loosen the rule.
- **Each guide** has a page with the same name as its file, like `guides/windows/firewall/`.

The page of a kind says only what the handbook says. Each line in `kinds.go` names the family or the guide that it comes from, with
a part of its text, and `TestKindFacts` compares them. A new kind also needs its text there.

No page may say that a computer is safe or clean, and each one says that Oopsdex isn't an antivirus program.

## The thank-you list

The page `donate/` thanks for each gift, the newest first. Nobody writes this list: with `-online`,
the build looks for payments to our addresses in public lists of the networks, and goes on from
`gifts.json`, which the last build put on the website. If a list can't be reached, the old gifts
stay, the build says so in a warning, and the next one tries it again. Only real coins count, and
only payments of about 8 cents or more. How it works is in
[ARCHITECTURE.md](../docs/ARCHITECTURE.md#how-the-thank-you-list-works).

**Names:** the list says who bought the tea, or "Somebody":

1. Somebody types a name on the page, and [our bot](../bot/tea.js) gives this name its own exact amount,
   like 0.993172 USDT.
2. The bot [looks for a payment](../bot/payments.js) with exactly this amount. Until it is there, the page
   asks again every 20 seconds, for 15 minutes at most. Whoever doesn't pay only waits.
3. Then the bot asks the owner of our Discord server in a private channel, once for each payment. Some
   exchanges take their fee from the amount, and some people send another one. Then the message starts
   with 🤔 and says who fits and why, and you decide. It also asks about each payment that has no name (🫖), and
   reminds you of those without an answer.
4. After a click on **Show**, the page shows the name in about a minute, because `static/teas.js` asks the bot for the
   newest teas. The bot also starts `website.yml` with the ID of the payment and the name, and says thanks in the
   channel `#donations`.
5. That build writes the name into `gifts.json`, and every later one keeps it.

**The live list:** the page shows the list of the build at once, and then the one of the bot if it's newer
(`checked` in `gifts.json` says when a build looked). If the page is newer, it only takes the names that no build has
yet. All words, prices, pictures and links come from the page, and what the bot says is checked and only shown as
text. If the bot doesn't answer or says something strange, the list of the build stays.

**No name gets lost:** the bot keeps the names too. If `gifts.json` is lost, the build finds the payments again in the
networks, and gets the names from the bot. `named` in `gifts.json` is when a name changed the last time, and the
later change wins.

The exact amount makes it very likely that the name is right, but it's no proof. So look at the name before
you click. How it works is in [bot/README.md](../bot/README.md#names-for-the-thank-you-list).

**Change a name, or take it away:** click on **Change the name** below the question in `#donation-names`, also
after a long time. If you leave the name empty, it goes away. It also works on GitHub: open **Actions** >
**Website** > **Run workflow**. Copy the ID of the payment from [gifts.json](https://oopsdex.com/gifts.json) into the
first field, write the new name into the second one, and leave the third one empty. If a newer run cancels
yours, start it again.

You can also write a name into `names` in `thanks.go`, by the ID of the payment. It wins over the one in
`gifts.json`:

```go
var names = map[string]string{
	"0x5c50…the whole ID": "Sara",
}
```

Never add a name that nobody asked for.

**Hide a payment:** our own money, like a move between our wallets, is no gift. Add its transaction ID to
`ours` in `thanks.go`. The next build marks it in `gifts.json`, and then our bot doesn't show it either. If the bot
said thanks for it in `#donations` already, delete that message yourself.

## Publish it

After a merge, [website.yml](../.github/workflows/website.yml) publishes it on GitHub Pages. It also
does that when a task is new, taken or done, so the list of tasks is never old for long.
Every hour, [our bot](../bot/website.js) starts it again, to look for news. After that, it
[updates our Discord server](../docs/ARCHITECTURE.md#how-the-discord-server-stays-up-to-date).
It also tells Bing and other search engines which pages changed ([`scripts/tell`](../scripts/tell/main.go)).
For that, the secret `INDEXNOW_KEY` has 32 random letters and numbers. Without it, nobody is told.
Publishing needs one setting in the repository: **Settings** > **Pages** > **Source**: GitHub Actions.

The fonts are [Rubik](static/fonts/rubik-LICENSE.txt),
[JetBrains Mono](static/fonts/jetbrains-mono-LICENSE.txt), and
[Noto Kufi Arabic](static/fonts/noto-kufi-arabic-LICENSE.txt) for Kurdish and Arabic, with only the
letters that we need. All are under the SIL Open Font License.

The coins in `static/coins/` are from [cryptocurrency-icons](https://github.com/spothq/cryptocurrency-icons) (CC0),
and Arbitrum and Polygon from [web3icons](https://github.com/0xa3k5/web3icons), under the MIT License.
The names and logos belong to their owners.

Most flags in `static/flags/` are from [flag-icons](https://github.com/lipis/flag-icons), under the MIT License.
