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

To leave out files or folders, such as tests or examples with unsafe code on purpose, list their patterns in `exclude`, one per line. They work like `--exclude` of `oopsdex check`:

```yaml
      - uses: ultradevx/oopsdex@main
        with:
          exclude: |
            examples/**
            *.min.js
```

[Security checks](security-checks.md) explains what it finds, and how to leave out files.

## Show the problems in GitHub's security tab

GitHub can keep the problems under **Security > Code scanning**, next to those of other tools.
It remembers which ones are new, and closes them when they are fixed. Save this as
`.github/workflows/oopsdex.yml`:

```yaml
name: Oopsdex
on:
  push:
    branches: [main]
  pull_request:
permissions:
  contents: read
  security-events: write
jobs:
  check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - name: Install Oopsdex
        run: |
          curl -fsSL -o oopsdex https://github.com/ultradevx/oopsdex/releases/latest/download/oopsdex_linux_amd64
          sudo install oopsdex /usr/local/bin/ && rm oopsdex
      - name: Check the project
        # 1 means that it found something. Then the next step must still run.
        run: oopsdex check --sarif > "$RUNNER_TEMP/oopsdex.sarif" || [ $? -eq 1 ]
      - uses: github/codeql-action/upload-sarif@v4
        with:
          sarif_file: ${{ runner.temp }}/oopsdex.sarif
          category: oopsdex
```

Code scanning is free for public repositories. Private ones need GitHub Code Security. In a pull
request from a fork, GitHub doesn't let the workflow upload the result.

## The report of your project

To put the report of [`oopsdex doctor`](commands.md#everything-at-once) in a GitHub Actions job summary, use `--markdown` instead of `--json`.
The table has one row per area. The exit code stays the same.

```sh
oopsdex doctor --markdown >> "$GITHUB_STEP_SUMMARY"
```
