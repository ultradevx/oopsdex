[← Back to the README](../README.md)

# Oopsdex in Azure Pipelines and Bitbucket

Both download the newest version of Oopsdex and compare it with the `checksums.txt` of the
release. A program that doesn't fit is never started. Your code stays on the computer that runs the
job.

## Azure Pipelines

Add this to your `azure-pipelines.yml`:

```yaml
resources:
  repositories:
    - repository: oopsdex
      type: github
      name: ultradevx/oopsdex
      endpoint: github # the name of your connection to GitHub

steps:
  - template: ci/azure.yml@oopsdex
```

Azure needs a connection to GitHub to read the template, also for a public project. Make one in
your project under "Project settings" > "Service connections" > "New service connection" >
"GitHub", and write its name after `endpoint:`.

If you don't want a connection, copy [`ci/azure.yml`](../ci/azure.yml) into your project, and use it
without `resources:`, like `- template: azure.yml`.

The page of the run shows each possible problem, with its file and line. These are the settings:

```yaml
steps:
  - template: ci/azure.yml@oopsdex
    parameters:
      folder: backend
      fail: true
      version: v0.24.0
```

| Parameter | Default | What it does |
| --- | --- | --- |
| `folder` | `.` | The folder of your project. |
| `fail` | `false` | With `true`, the job fails if there is a possible problem. |
| `version` | `latest` | A version from `v0.24.0`, if you don't want the newest one. |

It works on the computers of Microsoft with Linux, macOS and Windows. Your own ones need `bash`,
`curl` and `jq`.

## Bitbucket Pipelines

Add this step to your `bitbucket-pipelines.yml`:

```yaml
pipelines:
  pull-requests:
    '**':
      - step:
          name: Oopsdex
          image: alpine:3
          script:
            - apk add --no-cache bash curl jq
            - script=$(curl -fsSL https://raw.githubusercontent.com/ultradevx/oopsdex/main/ci/check.sh) && bash -c "$script"
```

The pull request then shows a [report](https://support.atlassian.com/bitbucket-cloud/docs/code-insights/)
with each possible problem at its line. It needs no password or token: Bitbucket lets each pipeline
write a report about its own commit.

To change something, set these variables, for example in the script: `export OOPSDEX_FAIL=true`

| Variable | Default | What it does |
| --- | --- | --- |
| `OOPSDEX_FOLDER` | `.` | The folder of your project. |
| `OOPSDEX_FAIL` | `false` | With `true`, the step fails if there is a possible problem. |
| `OOPSDEX_VERSION` | `latest` | A version like `v0.23.0`, if you don't want the newest one. |

[Security checks](security-checks.md) explains what Oopsdex finds, and how to leave out a line.
