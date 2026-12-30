[← Back to the README](../README.md)

# Oopsdex in Docker

With the image, you can check a project without installing Oopsdex:

```sh
docker run --rm -v "$PWD:/src" ghcr.io/ultradevx/oopsdex check
```

Oopsdex starts in the folder `/src`, so `-v "$PWD:/src"` gives it your project. Every
[command](commands.md) works the same way. For text from another program, add `-i`:

```sh
npm run build 2>&1 | docker run --rm -i ghcr.io/ultradevx/oopsdex explain
```

- **Your code stays on your computer,** like without Docker. `check` and `explain` also work with
  `--network none`.
- **The image is almost empty.** It has the program, the certificates for HTTPS, and nothing else.
  So `oopsdex run -- <command>` and `oopsdex watch -- <command>` can't start your command,
  `check --staged` and `check --history` find no Git, and `packages` doesn't see what is installed
  outside of your folder.
- **It doesn't run as root.** If only you can read your folder, or if it should write into it, for
  example with `check --fix` or `redact --output`, start it as yourself: `docker run --rm --user "$(id -u):$(id -g)" …`
- **It has versions.** `ghcr.io/ultradevx/oopsdex:0.24.0` always stays the same, and `latest` is the
  newest release. The image is for Intel and ARM.

To update it, run `docker pull ghcr.io/ultradevx/oopsdex`.

## In CI

Many CI systems start each job in a container, and need a shell in it. This image has none, so
start it with `docker run`, as above. It exits with 1 if it finds a possible problem.
