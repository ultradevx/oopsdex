[← Back to the README](../README.md)

# Use our data

Everything that the handbook of Oopsdex knows is in one JSON file: every error and every security
check, how to find it, how to fix it, and which steps of the fix ran in a test. You can use it in your
own program, website, bot or editor. It is free, and you need no account and no key.

| File | What it is |
| --- | --- |
| [`oopsdex.json`](https://oopsdex.ultradevx.dev/data/oopsdex.json) | The data, about 1.5 MB, or 0.3 MB when your program asks for it with gzip |
| [`oopsdex.json.sha256`](https://oopsdex.ultradevx.dev/data/oopsdex.json.sha256) | Its checksum. It is small, so you can also ask it whether the data is new |
| [`oopsdex.schema.json`](https://oopsdex.ultradevx.dev/data/oopsdex.schema.json) | Its rules, as [JSON Schema](https://json-schema.org) |

The website is built again after each merge. Other websites can load the files in a browser too,
because GitHub Pages allows it (`access-control-allow-origin: *`). Each release after v0.26.0 also has
`oopsdex.json`. Use that one if your data must not change until you choose another version.

## One entry

At the top of the file are the version of the format, the date, the license and the list `entries`.
This is one of them:

```json
{
  "id": "errors/go/missing-go-sum-entry",
  "kind": "error",
  "title": "go.sum doesn't list a package you use",
  "topics": [
    "Go"
  ],
  "link": "https://oopsdex.ultradevx.dev/errors/go/missing-go-sum-entry/",
  "source": "https://github.com/ultradevx/oopsdex/blob/main/handbook/errors/go/missing-go-sum-entry.md",
  "patterns": [
    "missing go\\.sum entry for "
  ],
  "examples": [
    "main.go:2:8: missing go.sum entry for module providing package golang.org/x/text/language (imported by x); to add:"
  ],
  "why": "`go.sum` holds a checksum for every module the project uses, and one is\nmissing. Usually `go.mod` was edited by hand, or `go.sum` wasn't committed.",
  "fix": "1. Run `go mod tidy`\n2. Commit both `go.mod` and `go.sum`.\n3. In a Dockerfile, copy both files before downloading:\n   ```dockerfile\n   COPY go.mod go.sum ./\n   RUN go mod download\n   ```",
  "steps": [
    {
      "number": 1,
      "text": "Run `go mod tidy`",
      "tests": [
        {
          "date": "2026-12-30",
          "result": "works",
          "system": "Linux",
          "versions": [
            {
              "name": "Go",
              "version": "1.27.5"
            },
            {
              "name": "modernc.org/sqlite",
              "version": "1.64.0"
            }
          ],
          "together": []
        }
      ]
    },
    {
      "number": 2,
      "text": "Commit both `go.mod` and `go.sum`.",
      "tests": []
    },
    {
      "number": 3,
      "text": "In a Dockerfile, copy both files before downloading:\n```dockerfile\nCOPY go.mod go.sum ./\nRUN go mod download\n```",
      "tests": []
    }
  ],
  "testsWithoutStep": [],
  "evidence": "https://github.com/ultradevx/oopsdex/blob/main/labs/evidence/go/missing-go-sum-entry.md",
  "links": [
    "https://go.dev/ref/mod#go-sum-files"
  ]
}
```

- **`tests`** has one part for each run of this step: the day, the system and the exact versions.
  `together` has the numbers of the other steps that ran in the same test. **An empty list means that
  nobody has tested this step yet.**
- **`testsWithoutStep`** has the tests that ran a part of the fix, but don't say which steps.
- **`evidence`** is the page with the commands and the real output. Without a test, it isn't there.
- **`patterns`** are regular expressions of [Go](https://pkg.go.dev/regexp/syntax), for one line at a
  time. One of them is enough. They also work in Python, and in JavaScript with Node.js 23 or newer.
  Older versions can't read the few that have `(?i:` in the middle.
- **`why`**, **`fix`** and **`text`** are Markdown. Show the whole `fix` if you can: some have an
  important sentence before or after the steps.
- **`kind`** is `error` or `security`. A security check also has `files` (which files it reads),
  `except` (a line that fits one of these is fine) and `safe` (code that is fine). A check for
  YAML files has `yaml` and `when` instead of patterns. `oopsdex check` finds more than the patterns
  alone, because it can also follow a value over several lines.

## Examples

In a terminal, with [jq](https://jqlang.org). On macOS, write `shasum -a 256` instead of `sha256sum`:

```sh
curl -fsS https://oopsdex.ultradevx.dev/data/oopsdex.json -o oopsdex.json

# Is the download complete?
curl -fsS https://oopsdex.ultradevx.dev/data/oopsdex.json.sha256 | sha256sum --check

# The steps of one fix, and how often each one was tested.
jq -r '.entries[] | select(.id == "errors/go/missing-go-sum-entry")
  | .steps[] | "\(.number). \(.tests | length) tests: \(.text | split("\n")[0])"' oopsdex.json
```

```text
oopsdex.json: OK
1. 1 tests: Run `go mod tidy`
2. 0 tests: Commit both `go.mod` and `go.sum`.
3. 0 tests: In a Dockerfile, copy both files before downloading:
```

In JavaScript, find the entry for a line of a log:

```js
const data = await (await fetch("https://oopsdex.ultradevx.dev/data/oopsdex.json")).json();
const line = 'main.go:4:2: missing go.sum entry for module providing package golang.org/x/text';

for (const entry of data.entries) {
  if (entry.kind !== "error") continue;
  if (entry.patterns.some((pattern) => new RegExp(pattern).test(line))) {
    console.log(entry.title, entry.link);
  }
}
```

```text
go.sum doesn't list a package you use https://oopsdex.ultradevx.dev/errors/go/missing-go-sum-entry/
```

In Python, find what worked with Laravel 13:

```python
import json
from urllib.request import urlopen

with urlopen("https://oopsdex.ultradevx.dev/data/oopsdex.json") as file:
    data = json.load(file)

# Every step that worked in a test with Laravel 13.
for entry in data["entries"]:
    for step in entry["steps"]:
        for test in step["tests"]:
            for used in test["versions"]:
                if test["result"] == "works" and used["name"] == "Laravel" and used["version"].startswith("13."):
                    print(entry["id"], "step", step["number"], test["date"])
```

```text
errors/php/allowed-memory-size-exhausted step 1 2026-12-30
errors/php/allowed-memory-size-exhausted step 2 2026-12-30
errors/php/allowed-memory-size-exhausted step 3 2026-12-30
…
```

Please load the file once and keep it, instead of asking for it again for each error.

## What a test means, and what not

A test is a real run: we cause the problem in a real app, apply the step, and check that the problem is
gone. For a security check, we attack the app before and after. **It is no promise for every system.**
It says that the step worked on that day, on that system and with these versions. Yours can differ, and
your problem can have another cause. [labs/README.md](../labs/README.md) explains how we test.

**Look at `result`, and don't only count the tests.** Most are `works`. A step that names a version also
ran with other versions, and `fails` says that it doesn't work with this one. For example,
`import.meta.dirname` works with Node.js 20.11.0 and fails with 20.10.0.

If somebody changes the command or the version in a step, its old tests go away, until it was tested again.

## When the format changes

`format` is 1. New keys, new kinds of entries and new entries can come at any time, so ignore what you
don't know. Only a change that would break your program gets another number.

`date` is the day of the newest change or test, not the day when the file was made. The same handbook
always gives exactly the same file, byte by byte. So if the checksum is the same, nothing changed.

You can also make the file yourself, from the code: `go run ./website -data .`

## License

The data has the same license as the whole project, [MIT](../LICENSE). You can use it for free, also in
a product that costs money. The license asks for one thing: keep the copyright and the text of
the license in your copy. Both are in the file, in `licenseText`. A link to the page of an entry
is nice, but you don't have to.

Did you build something with it, or is something missing? Tell us in
[Discussions](https://github.com/ultradevx/oopsdex/discussions).
