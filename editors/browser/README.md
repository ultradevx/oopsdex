# Oopsdex for Chrome and Firefox

Select an error on any page, like in an issue or in the log of a CI job. Right-click it and choose
**Explain with Oopsdex**. A small window shows the cause and the fix. The button of the extension
opens the same window, to paste an error from the console of the browser.

The whole handbook is in the extension, so it works offline and without the program `oopsdex`.
**It sends nothing anywhere.** Its only permission is the entry in the right-click menu:

- It can't read your pages. The browser gives it only the text that you selected, when you choose
  the entry.
- It can't ask any server, because its own rules in `manifest.json` forbid that. Only a link that
  you click opens a page.

## Install

It isn't in the stores yet. Download `oopsdex-browser.zip` from the
[newest release](https://github.com/ultradevx/oopsdex/releases/latest).

**Chrome, Edge, Brave** and others that are made from Chromium, from version 121:

1. Unpack the file into a folder that you keep.
2. Open `chrome://extensions` and turn on **Developer mode**.
3. Click **Load unpacked** and choose the folder.

**Firefox**, from version 121. It keeps an extension from outside of its store only until you close
it:

1. Open `about:debugging#/runtime/this-firefox`.
2. Click **Load Temporary Add-on…** and choose the file. You don't have to unpack it.

For a new version, do the same with the new file.

## Work on it

`scripts/build-browser.sh` puts the files of this folder, the newest handbook and the search of the
website ([`bot/search.js`](../../bot/search.js)) into `dist/oopsdex-browser.zip`. It needs Go and
`jq`. The tests use your Chrome, and Firefox if you have `geckodriver`, each with an empty profile:

```sh
scripts/build-browser.sh v0.0.1
node --test editors/browser/test/browser.test.js
```
