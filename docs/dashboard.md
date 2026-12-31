[← Back to the README](../README.md)

# Dashboard

`oopsdex dashboard` shows the possible security problems in your code and the known errors in
your logs, in one terminal screen:

![The dashboard shows six errors of the project my-shop, with the file of each one](dashboard.png)

Press Enter to see the risk or cause, the fix and every place. For the errors, it reads `*.log`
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
there, and each request appears in the dashboard. Enter shows what was sent and what the
app answered, laid out to be read:

![A login request that failed. The password is hidden](requests.png)

- **It works with every framework,** and you don't change anything in your app.
- **Secrets are hidden:** what looks like a password, token or cookie. Oopsdex can't know
  every secret, and names or emails stay visible. Look before you share your screen.
- **Nothing is saved.** The newest 200 requests stay in memory until you quit.
- **Only your own computer can open it.** It is for development, not for live websites.

Scripts, styles and images are left out unless they fail. Requests that a page sends
straight to another address, like an API on another port, don't appear.
