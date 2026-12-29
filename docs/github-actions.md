[← Back to the README](../README.md)

# Oopsdex in GitHub Actions

## Explain why a job failed

Use `oopsdex run` around your build or test command. If the command fails, the job still fails with the same exit code, and the log explains the error right below it, with the cause and the fix. Copy this into `.github/workflows/test.yml`, and replace `npm test` with the build or test command of your project:

```yaml
name: Test
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - name: Install Oopsdex
        run: |
          curl -fsSL -o oopsdex https://github.com/ultradevx/oopsdex/releases/latest/download/oopsdex_linux_amd64
          sudo install oopsdex /usr/local/bin/
      - name: Run the tests
        run: oopsdex run -- npm test
```

## Show security problems in every pull request

Save this as `.github/workflows/oopsdex.yml`. It shows each
possible problem at its line:

```yaml
name: Oopsdex
on: pull_request
permissions:
  contents: read
jobs:
  check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: ultradevx/oopsdex@main
        with:
          folder: .     # the folder of your project
          fail: false   # only show the problems. Without this line, the job fails
```

It downloads the newest version of Oopsdex, and your code stays on the computer of GitHub that
runs the job. GitHub shows at most 10 problems at their line. The summary of the run has all.

**One comment with everything:** many people never open the run. With `comment: true`, the action
also writes one comment on the pull request, and changes it on each push. When everything is fine
again, it says so. For that, the job needs one more permission:

```yaml
permissions:
  contents: read
  pull-requests: write
jobs:
  check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: ultradevx/oopsdex@main
        with:
          comment: true
```

In a pull request from a fork, GitHub doesn't let the job write. Then the action leaves out the
comment, and does the rest as usual.

[Security checks](security-checks.md) explains what it finds, and how to leave out files.

## The report of your project

To put the report of [`oopsdex doctor`](commands.md#everything-at-once) in a GitHub Actions job summary, use `--markdown` instead of `--json`.
The table has one row per area. The exit code stays the same.

```sh
oopsdex doctor --markdown >> "$GITHUB_STEP_SUMMARY"
```
