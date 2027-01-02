[← Back to the README](../README.md)

# Dashboard

`oopsdex dashboard` shows the possible security problems in your code and the known errors in
your logs, in one terminal screen:

![The dashboard of the project my-shop: the menu on the left, six errors in the middle, and the cause and the fix of the chosen one on the right](dashboard.png)

Choose a problem with the arrow keys, and its answer is next to it: the risk or cause, the fix and every
place. In a smaller window, the menu is one line at the top. In a very small one, Enter opens the answer.

| Key | What it does |
| --- | --- |
| <kbd>↑</kbd> <kbd>↓</kbd> or <kbd>j</kbd> <kbd>k</kbd> | Choose a problem, or scroll the answer |
| <kbd>←</kbd> <kbd>→</kbd> | Go to the menu, the list or the answer |
| <kbd>Tab</kbd> or <kbd>1</kbd> <kbd>2</kbd> <kbd>3</kbd> | Show the next list |
| <kbd>Enter</kbd> | Open the file at its line in VS Code or Cursor. Without one of them, go to the answer |
| <kbd>c</kbd> | Copy the fix |
| <kbd>/</kbd> | Search the list. <kbd>Esc</kbd> shows all of it again |
| <kbd>r</kbd> | Read the project again |
| <kbd>q</kbd> | Quit |

- **The last line only shows the keys that work right now.** Over SSH, Enter opens no editor, because it would
  open on the other computer. A `.code-workspace` file never opens, because it can have settings and tasks of a
  stranger.
- **Copying works** on Windows and macOS, and on Linux with `wl-copy` (from `wl-clipboard`) or `xclip`. Elsewhere, like
  over SSH, Oopsdex asks your terminal to do it. Many do, but some don't, and Oopsdex says so.

For the errors, it reads `*.log`
in the project folder and in folders called `log` or `logs` (like Laravel's `storage/logs`),
plus `npm-debug.log` and `yarn-error.log`. It never changes your files and works offline.
Of a very large log, it reads the last 20 MB; `oopsdex explain` reads all of it.

## The requests to your app

Start your app as usual. Then give the dashboard its port, the number at the end of its
address:

```
oopsdex dashboard --app 8000
```

It shows you a second address for your app, like `http://localhost:18000`. Use your app
there, and each request appears in the dashboard. Next to it you see what was sent and what the
app answered, laid out to be read:

![A login request that failed. The password is hidden](requests.png)

- **It works with every framework,** and you don't change anything in your app.
- **Secrets are hidden:** what looks like a password, token or cookie. Oopsdex can't know
  every secret, and names or emails stay visible. Look before you share your screen.
- **Nothing is saved.** The newest 200 requests stay in memory until you quit.
- **Only your own computer can open it.** It is for development, not for live websites.

Scripts, styles and images are left out unless they fail. Requests that a page sends
straight to another address, like an API on another port, don't appear.
