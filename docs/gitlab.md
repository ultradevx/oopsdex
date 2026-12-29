[← Back to the README](../README.md)

# Oopsdex in GitLab

## Show security problems in every merge request

Add this to the `.gitlab-ci.yml` of your project:

```yaml
include:
  - remote: https://raw.githubusercontent.com/ultradevx/oopsdex/main/ci/gitlab.yml
```

It adds the job `oopsdex` to the stage `test`. The job runs in every merge request and on the
default branch, and gives GitLab a [code quality report](https://docs.gitlab.com/ci/testing/code_quality/).
GitLab compares the two and shows in the merge request which possible problems are new. The log of
the job has all of them.

The job downloads the newest version of Oopsdex and compares it with the `checksums.txt` of the
release. It never starts a program that doesn't fit. Your code stays on the computer that runs the
job.

## Settings

Set these under `variables:` in your `.gitlab-ci.yml`:

| Variable | Default | What it does |
| --- | --- | --- |
| `OOPSDEX_FOLDER` | `.` | The folder of your project. |
| `OOPSDEX_FAIL` | `"false"` | With `"true"`, the job fails if there is a possible problem. |
| `OOPSDEX_VERSION` | `latest` | A version like `v0.23.0`, if you don't want the newest one. |

For example:

```yaml
include:
  - remote: https://raw.githubusercontent.com/ultradevx/oopsdex/main/ci/gitlab.yml

variables:
  OOPSDEX_FOLDER: backend
  OOPSDEX_FAIL: "true"
```

You can change everything else in the job too, like its stage or its image:

```yaml
oopsdex:
  stage: lint
```

[Security checks](security-checks.md) explains what Oopsdex finds, and how to leave out a line.
