# Oopsdex

**Find out what is wrong with your app, why, and how to fix it.**

```sh
npx oopsdex
```

Paste an error, and get the cause and the fix. Or choose from the menu:

![Oopsdex in a terminal explains an error, with the cause and the fix](https://raw.githubusercontent.com/ultradevx/oopsdex/main/docs/demos/oopsdex.gif)

Everything also works as a command:

```sh
npx oopsdex explain "npm error code ERESOLVE"    # an error you paste
npx oopsdex run -- npm run build                 # run a command, and explain its errors if it fails
npx oopsdex check                                # possible security problems in this folder
npx oopsdex packages                             # known security problems in installed packages
```

To have it in every folder as `oopsdex`, run `npm install -g oopsdex`.

Oopsdex isn't only for JavaScript: it knows errors of more than 20 languages and tools, like
Laravel, Django, Docker and Git. It runs on your computer, and your code and logs stay there.

[All commands](https://github.com/ultradevx/oopsdex/blob/main/docs/commands.md),
[the website](https://oopsdex.ultradevx.dev/) and
[the code](https://github.com/ultradevx/oopsdex). Did you solve an error that it doesn't know?
[Add it](https://oopsdex.ultradevx.dev/contribute/).
