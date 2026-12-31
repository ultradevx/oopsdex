[← Back to the README](../README.md)

# Packages and addresses

Two commands show what your app brings along: `oopsdex packages` finds packages with known
security problems, and `oopsdex watch` finds the outside addresses that your app talks to.

## Packages with known problems

Most of the code in your app isn't yours: it comes from packages. When somebody finds a
security problem in one, it goes on a public list. This shows which of yours are on it:

```
$ oopsdex packages

Found 1 list of packages: package-lock.json
Lists in folders for tests are left out.
Asking OSV.dev about 412 packages. It gets the names and versions, and nothing else.

⚠️  lodash 4.17.15: 5 known security problems
   package-lock.json

     high      Command Injection in lodash
               https://osv.dev/vulnerability/GHSA-35jh-r3h4-6jhm
     …

   Fix:
     Update to 4.18.1 or newer:
     npm update lodash
```

One command for all of these, also if your project has several:

| Language | Lists it reads |
| --- | --- |
| JavaScript | `package-lock.json`, `yarn.lock`, `pnpm-lock.yaml`, `bun.lock` |
| PHP | `composer.lock` |
| Python | `requirements.txt`, `uv.lock`, `poetry.lock` |
| Go, Rust | `go.mod`, `Cargo.lock` |

**It needs internet, and it says what it sends:** the names and versions of your packages, to
[OSV.dev](https://osv.dev), a free public list that Google runs. For PHP, it also asks
[Packagist](https://packagist.org), where the packages come from, because new problems are
there days earlier. Your code, your file names and the name of your project stay on your
computer.

**Without internet,** or if nothing may be sent, use a file with all known problems. Download it
on any computer:

```sh
oopsdex packages --download-db problems.zip      # about 300 MB
oopsdex packages --offline-db problems.zip       # in the project, as often as you like
```

The result is the same as with the internet. `--download-db problems.zip .` only downloads what the
project in this folder needs, which is much less without JavaScript. The same command updates the
file. New problems are found every day, so Oopsdex warns you when the file is older than a week.

**Names of private packages aren't sent** if the list says that they come from another place,
like a private registry, or if your settings say it: `.npmrc`, `.yarnrc.yml`,
`pnpm-workspace.yaml`, `--index-url` in requirements files, and `GOPRIVATE`. With
`--extra-index-url`, nobody can tell which packages come from there, so all names are sent.

### Does your Go code use it?

In a Go project, each problem also says whether your code imports the package that has it, itself or
through other packages:

- **Your code imports it,** with the line that leads to it. These come first. It doesn't say yet whether
  your code calls the function with the problem.
- **Your code doesn't import the package with this problem.** All imported code was read.
- **Not known,** if the list doesn't name a package, if some of the code isn't on this computer, if there is
  a `go.work`, or if `go.mod` is for Go 1.16 or older. That doesn't mean that you are safe.

Malicious packages always stay at the top, and packages of other languages keep their place.

It reads your project and the modules that Go has downloaded already, and downloads and runs nothing.
To have all of them, run `go mod download` yourself. `--json` has the same in `use` and `used_at`.

## Who does your app talk to?

`oopsdex watch` lists every outside address in your code and settings, with the file
and line:

```
$ oopsdex watch

Read 42 files and found 4 outside addresses.
Tests, documentation, installed packages and links to click are left out.

⚠️  Look at these
   webhook.site  (Webhook.site: shows the requests that it receives)
     Whoever made this address can read everything that is sent to it. It is for tests, not for a finished app.
     app/Jobs/SendReport.php:31

❔ Do you know these?
   api.some-company.com
     app/Services/Rates.php:12
   my-shop.s3.amazonaws.com  (Amazon Web Services: files, databases and servers)
     Anybody can get an address or an account there. Check that this one is yours.
     config/filesystems.php:52

✅ Known
   api.stripe.com  (Stripe: payments)
     app/Services/Payment.php:20
```

It also points out bare IP addresses, `http://` without encryption, and addresses that
are written to look like another one, like `https://api.stripe.com@other.com`. It shows
only the name of the computer, never the whole address, because that can contain a key.

**What it can't do:** it reads only your own code, not installed packages. It can't show an
address that the app puts together while it runs, or one that somebody hides on purpose. If
an address is fine, add `oopsdex:ignore` and the reason in a comment.

### While your app runs

Put `--` and the command that starts your app after it. Then use your app, and stop it as
usual, for example with Ctrl+C:

```
$ oopsdex watch -- npm run dev

oopsdex: ✅ api.stripe.com  (Stripe: payments)
oopsdex: ❔ stats.some-company.com
^C
oopsdex: the app contacted 2 outside addresses.

❔ Do you know these?
   stats.some-company.com
     4 connections
     Not found in your code. An installed package or a tool can be the reason.

✅ Known
   api.stripe.com  (Stripe: payments)
     1 connection
     src/payment.js:20
```

This also shows what **installed packages** contact. It works by giving your app a proxy on
your own computer. It sees which computer the app talks to, but not the content, because
that is encrypted. Nothing is saved or sent to us.

| Works | Doesn't use the proxy, so it isn't shown |
| --- | --- |
| Node.js 22.21, 24 or newer: `fetch`, `http`, `https` | Older versions of Node.js |
| PHP: Laravel's `Http`, Guzzle, `curl` | PHP: `file_get_contents` |
| Python: `requests`, `httpx`, `urllib` | Python: `aiohttp` |
| Go: `net/http`. Rust: `reqwest` | Databases, Java, and what the browser itself loads |

Harmful code can avoid the proxy on purpose. So an empty list doesn't prove that an app is
safe.

The known services are small files in [`handbook/services/`](../handbook/services).
[Add one that you use](../CONTRIBUTING.md#adding-a-service): it takes five minutes.
