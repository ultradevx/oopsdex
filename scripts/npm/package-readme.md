# Oopsdex

**Finds security problems in your code and signs of malware on your computer. Explains errors, and how to fix them.**

Check the code in this folder:

```sh
npx oopsdex check
```

Or start it with `npx oopsdex`. Then paste an error, or choose from the menu:

![Oopsdex in a terminal finds an SQL injection in a small project, and then explains errors with the cause and the fix](https://raw.githubusercontent.com/ultradevx/oopsdex/main/docs/demos/oopsdex.gif)

Everything also works as a command:

```sh
npx oopsdex check                                # possible security problems in this folder
npx oopsdex packages                             # known security problems in installed packages
npx oopsdex guard                                # signs of malware on this computer
npx oopsdex explain "npm error code ERESOLVE"    # an error you paste
npx oopsdex run -- npm run build                 # run a command, and explain its errors if it fails
```

To have it in every folder as `oopsdex`, run `npm install -g oopsdex`.

Oopsdex isn't only for JavaScript: it knows errors of more than 50 languages and tools, like
Laravel, Django, Docker and Git. It runs on your computer, and your code and logs stay there.

[All commands](https://github.com/ultradevx/oopsdex/blob/main/docs/commands.md),
[the website](https://oopsdex.ultradevx.dev/) and
[the code](https://github.com/ultradevx/oopsdex). Did you solve an error that it doesn't know?
[Add it](https://oopsdex.ultradevx.dev/contribute/).
