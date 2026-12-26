# Demos

`make.sh` makes the animated demos of Oopsdex:

- one GIF with all of them for the README, `docs/demos/oopsdex.gif`
- a video of each one, and a picture of it, for the website, in `website/static/demos/`

They show what Oopsdex really prints: `record.py` runs the commands, also `explain --follow`
on a log that grows, with the real timing. `stage.html` draws the output in the colors and
fonts of the website, and `shoot.js` takes a picture of every frame.

Run it again when the output changes:

```sh
scripts/demos/make.sh
```

It needs Go, Python 3, Node.js and npm with [Playwright](https://playwright.dev) and Chrome, and
ffmpeg. If Playwright doesn't find Chrome, give its path in `CHROME`.
