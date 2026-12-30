[← Back to the README](../README.md)

# Failed runs, explained in the pull request

When a workflow of GitHub Actions fails in a pull request, our GitHub App reads the end of the
failed step. If the [handbook](https://oopsdex.ultradevx.dev/) knows the error, it writes one
comment with the cause and the fix. If not, it says nothing.

Your project needs no workflow and no settings for it.

## Install it

Open [github.com/apps/oopsdex](https://github.com/apps/oopsdex), click **Install**, and choose your
repositories. The next failed run of a pull request gets a comment, also if it comes from a fork.

To stop it, remove the App under **Settings → GitHub Apps** of your account or organization.

## What it does

- Each workflow has at most one comment in a pull request. The App updates it after the next run,
  and says when the workflow passes again.
- It explains up to three errors, and links to the jobs that have them.
- It reads the first failed step of up to five jobs, and only the end of its output: about 25,000
  letters for one job, and less for each if several failed.

## What it can read

| Permission | What for |
| --- | --- |
| **Actions:** read | To know that a run failed, and to read its log |
| **Pull requests:** read and write | To find the pull request, and to write the comment |
| **Metadata:** read | GitHub gives it to every App |

It can't read your code, your secrets or your settings, and it can't change them.

- **Nothing from your log is in the comment.** It only has the text of our handbook, and the names
  of the workflow, the jobs and the steps. So a password in a log can't get into the comment.
- **Logs aren't stored.** The App keeps the end of a log in memory while it looks for known errors.
  It sends the log to nobody, also not to an AI.
- For each run, it asks GitHub for a key that works for one hour, and only for this repository.

It runs on Cloudflare Workers. The code is in [`bot/github.js`](../bot/github.js).

## Without the App

- `oopsdex explain` reads a log on your own computer: copy the error, and paste it.
- [Our GitHub Action](github-actions.md) explains a failed job in its summary, and also finds
  security problems. You add it to your own workflow.
