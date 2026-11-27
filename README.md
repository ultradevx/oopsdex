# Pulse

**Is it my code, or is something down?**

Pulse scans your project, figures out which cloud services it depends on
(GitHub, npm, Docker Hub, Vercel, OpenAI, Stripe…), and tells you if any of
them are having an outage right now.

```
$ pulse scan
Detected 5 services in .:
  - GitHub               (found .github)
  - npm                  (found package.json)
  - Docker Hub           (found Dockerfile)
  - OpenAI               ("openai" in package.json)
  - Stripe               ("stripe" in .env.example)

Status:
[OK]   GitHub               All Systems Operational
[DOWN] npm                  Major Service Outage
[OK]   Docker Hub           All Systems Operational
[OK]   OpenAI               All Systems Operational
[OK]   Stripe               All Systems Operational
```

No config file and no account. Pulse reads the public status pages that
these companies already publish.

## Why Pulse?

Status trackers already exist, but they make you pick services by hand from
a huge list. Pulse is **project-aware**:

- **It detects your dependencies automatically** from files like
  `package.json`, `Dockerfile`, `vercel.json` and `.env.example`.
- **It shows only outages that affect your project.**
- **Coming soon: it explains CI failures.** A GitHub Action will comment on a
  failed build when the cause was an outage, not your code.

## Install

You need [Go](https://go.dev/dl/) 1.24 or newer.

```sh
git clone https://github.com/YOUR-USERNAME/pulse.git
cd pulse
go build -o pulse .        # on Windows: go build -o pulse.exe .
```

Works on Windows, macOS and Linux.

## Usage

```sh
pulse                    # status of every service Pulse knows
pulse scan               # detect services in the current folder and check them
pulse scan path/to/app   # same, for another folder
pulse serve              # web dashboard at http://localhost:8080
pulse serve path/to/app  # dashboard for one project's services
```

`pulse scan` exits with code `1` if a detected service has a major outage,
so you can use it in scripts and CI.

## Supported services

GitHub, npm, Docker Hub, Cloudflare, Vercel, Netlify, Render, DigitalOcean,
Supabase, OpenAI, Claude (Anthropic), Stripe, Twilio, Sentry, Discord.

**Missing one you use? Adding a service is usually one small entry in
[`services.go`](services.go).** See [CONTRIBUTING.md](CONTRIBUTING.md). It's a
great first open-source contribution.

## Roadmap

- [x] Check status pages from the terminal and a web dashboard
- [x] `pulse scan`: detect a project's services automatically
- [ ] 100+ services
- [ ] `--json` output and colored terminal output
- [ ] Support for status pages that don't use the Statuspage format (GitLab, Heroku, AWS, Google Cloud…)
- [ ] Detect cloud regions (e.g. AWS `us-east-1` from Terraform) and component-level outages
- [ ] Alerts: Slack, Discord, Telegram, email, webhooks
- [ ] Outage history stored in SQLite
- [ ] **GitHub Action that explains CI failures caused by outages**
- [ ] Prebuilt binaries for every platform, plus `winget`, Homebrew and Scoop packages

Want to work on one of these? Open an issue and say hi.

## Contributing

All contributions are welcome, from a one-line service entry to a new
feature. Start with [CONTRIBUTING.md](CONTRIBUTING.md) and look for issues
labeled [`good first issue`](../../issues?q=is%3Aissue+is%3Aopen+label%3A%22good+first+issue%22).

## License

[MIT](LICENSE)
