# Oopsdex

**A community-written handbook of error messages from every stack.**

Laravel, Django, Node, Docker, Go… Each error gets a short explanation of
its cause and how to fix it. Paste an error, or point Oopsdex at a log, and
get the answer.

> 🚧 **Early stage.** Oopsdex is being designed right now, and this is the
> best time to help shape it. Share your ideas in
> [Discussions](../../discussions).

## The problem

Every developer loses hours to errors like these:

```
SQLSTATE[HY000] [2002] Connection refused
npm ERR! code ERESOLVE
ModuleNotFoundError: No module named 'cv2'
toomanyrequests: You have reached your pull rate limit
```

The fix is usually known. Someone, somewhere, already solved it. But the
answer is scattered across Stack Overflow threads, GitHub issues and old blog
posts, and the real error is often buried in a long build log or a huge log
file.

## How Oopsdex helps

```
$ oopsdex explain storage/logs/laravel.log

❌ SQLSTATE[HY000] [2002] Connection refused        (line 1,204)

   Cause:  Laravel can't reach the database server.
   Fix:    1. Check that MySQL is running.
           2. Check DB_HOST and DB_PORT in your .env file.
           3. In Docker, DB_HOST must be the database service name, not 127.0.0.1.
```

- **Works with any failure output:** error logs, build logs, CI logs, test
  output, or an error you paste in.
- **Reads huge log files** and focuses on the errors.
- **Explains each error:** what it means, why it happens and how to fix it.
- **Runs on your computer.** Your logs and code never leave your machine, and
  nothing is collected.

## The handbook: written by developers, for developers

Oopsdex's knowledge lives in small, reviewed files in this repo, organized
by stack, like [tldr-pages](https://github.com/tldr-pages/tldr):

```
errors/
  php/laravel/sqlstate-2002-connection-refused.md
  php/composer/requirements-could-not-be-resolved.md
  python/module-not-found.md
  js/npm/eresolve.md
  docker/pull-rate-limit.md
  go/missing-go-sum-entry.md
```

Each file describes one error: the message, its cause and the fix. (The
exact format is still being designed. Join the discussion!)

**You don't need to know Go to contribute.** Hit an error at work and solved
it? Add an entry so the next developer doesn't lose the same hours. Laravel
developers cover Laravel, Django developers cover Django, and translators can
make the explanations readable in other languages.

Every entry is reviewed before it's merged, so the handbook stays accurate.

## Roadmap

- [ ] Final entry format and contributor guide
- [ ] The first 50 entries across Laravel, PHP, Node/npm, Python, Docker and Go
- [ ] `oopsdex explain`: find and explain errors in a log file, piped output or a pasted error
- [ ] Fast handling of huge log files
- [ ] Hide secrets and personal data when sharing an excerpt
- [ ] Translations of entries
- [ ] Integrations: VS Code, GitHub Actions, popular log viewers
- [ ] Outage check: when an error involves an external service (npm, Docker Hub, Stripe…), check its status page. An early prototype is already in this repo.

### Future ideas (not planned yet)

- **Security checks.** Oopsdex would read your project's code (for example a
  Laravel app) and point out common vulnerabilities such as SQL injection,
  explaining each one the same way as errors: what the risk is, where it is in
  your code, and how to fix it. Like errors, the checks would be written by
  the community, one reviewed file per vulnerability pattern for each stack.

Have an opinion on what should come first? Tell us in
[Discussions](../../discussions).

## What's in the repo today

An early prototype of the **outage check**. It detects the cloud services a
project uses (GitHub, npm, Docker Hub, Vercel, OpenAI, Stripe…) and checks
their public status pages. You need [Go](https://go.dev/dl/) 1.24 or newer:

```sh
git clone https://github.com/ultradevx/oopsdex.git
cd oopsdex
go run . scan path/to/your/project   # detect services and check their status
go run . serve                       # dashboard at http://localhost:8080
```

Works on Windows, macOS and Linux.

## Contributing

All contributions are welcome. Start with [CONTRIBUTING.md](CONTRIBUTING.md),
look for issues labeled
[`good first issue`](../../issues?q=is%3Aissue+is%3Aopen+label%3A%22good+first+issue%22),
or share your ideas in [Discussions](../../discussions).

## License

[MIT](LICENSE)
