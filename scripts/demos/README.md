# Demos

`make.sh` makes the animated demos of Oopsdex, each one for the light and the dark look:

- a GIF with all of them for the README, `docs/demos/oopsdex.gif` and `oopsdex-dark.gif`
- a video of each one, and a picture of it, for the website, in `website/static/demos/`

They are real: `play.py` types the commands into the Terminal of a Mac, pastes an error into the start screen and adds lines
to a log, and `record.swift` records the window. `encode.sh` makes the small files out of these videos.

Run it again when the output changes:

```sh
scripts/demos/make.sh
```

It needs a Mac with Xcode, Go, Python 3, Node.js and ffmpeg, and the Mac asks whether your terminal can record the screen.
It makes a folder `~/shop` and deletes it at the end, it closes the Terminal, and the Mac is dark after it. So start it from
another terminal, like the one of VS Code.

**Without a Mac,** start the workflow [demos](../../.github/workflows/demos.yml) on GitHub. It records the videos, and you find
them in its artifact. Then make the files on your own computer:

```sh
scripts/demos/encode.sh <folder with the videos>
```

`screen.m` is only for that workflow: a Mac on GitHub has no sharp screen, so this makes one.
