# Contributing to Oopsdex

Thanks for helping! Oopsdex is built to be easy to contribute to, even if
this is your first open-source pull request or you've never written Go.

The main ways to help are **adding an error you have solved**, **adding a security
check** and **adding a service**. Each is one small text file, and you don't need Go for it.
A service is the smallest: a good first pull request.

**Do you use Claude Code?** Install the
[Oopsdex skills](docs/ai-tools.md#skills-for-claude-code) and say "add this error to oopsdex"
after you solved one. It writes the file, tests it and asks you before it shares
anything. Read the result yourself before you agree: your name is on it.

**Taking a task:** write `/take` in a comment on [an open task](https://oopsdex.com/contribute/),
and it is yours. Write `/drop` if you have no time after all. After a quiet week, our bot Oopsie
asks how it is going. A short answer is enough to keep the task.

Stuck, or not sure where to start? Ask on [Discord](https://discord.gg/KgAMnmDbje).

## Adding an error

1. **Check that it's new.** Look in the [`handbook/errors/`](handbook/errors)
   folder.
2. **Create a file** `handbook/errors/<stack>/<short-name>.md`, for example
   `handbook/errors/php/laravel/missing-app-key.md`. Use only lowercase letters, numbers
   and dashes. You can do this on GitHub: open the folder, then **Add file**.
3. **Copy [`_template.md`](handbook/errors/_template.md) into it** and fill it in:

   ```markdown
   ---
   title: Laravel has no application key
   match: 'No application encryption key has been specified'
   example: 'local.ERROR: No application encryption key has been specified.'
   links: https://laravel.com/docs/encryption
   ---

   ## Cause
   Why it happens, in one to four short lines.

   ## Fix
   1. The most likely fix first, with the exact command: `php artisan key:generate`
   2. The next one to try.
   ```

4. **Do you have Go?** Then try it first. The second command must show your entry:
   ```sh
   go test -run TestHandbook ./internal/handbook
   go run . explain "the error line of your example"
   ```
5. **Open a pull request.** The tests check your entry and say what to change.

The header:

| Key | What to write |
| --- | --- |
| `title` | What is wrong, in plain words. At most 70 characters. |
| `match` | The part of the message that is always the same. It is a [regular expression](https://pkg.go.dev/regexp/syntax), so put `\` before `. [ ] ( ) * + ? $`, and use `\d+` for a number that changes. |
| `example` | A real line that contains the error. Remove passwords, names and private paths. |
| `links` | Optional: the official page about it. |
| `fix` | Optional: a change that Oopsdex makes by itself, see below. |

- Put `match` and `example` in `'single quotes'`. Write a quote inside them
  twice: `'can''t'`.
- For several values, use a list, with `  - 'value'` on each line.

**What makes a good entry**

- The fix works. You have used it, or it comes from the official docs.
- It explains why, not only what to type.
- Its steps are one list with the numbers 1, 2, 3 and so on, because the tests name them by number.
- It warns about a fix that is dangerous or only hides the problem.
- It uses short lines (at most 90 characters) and simple words. Many readers
  aren't native English speakers.

Did a tool help you write it? That's fine, but try the fix yourself first. We
don't merge entries that nobody has checked.

## Teaching Oopsie

Oopsie is the chat on [our website](https://oopsdex.com/oopsie/) and in the app. It learns from small files in
[`handbook/oopsie/`](handbook/oopsie), and you don't need Go for it:

1. **Copy [`_template.md`](handbook/oopsie/_template.md)** into the folder that fits, like `handbook/oopsie/hacked/`, or open a topic that is
   there already and add your words to it. That helps most: Oopsie only understands what somebody has asked before.
2. **Write in `asks` how people really ask,** at least three ways. Think of somebody who is scared and doesn't know computers. Other languages are
   welcome too. Words that mean the same, like laptop and PC, go into [`words.json`](handbook/oopsie/words.json).
3. **Write a short answer.** What to do first comes first. Say nothing that you aren't sure about, and never that something is safe.
4. **Try it:** `go test ./internal/oopsie`. It says if another topic takes your question away.

| Key | What to write |
| --- | --- |
| `asks` | How people ask for it, in `'single quotes'`. |
| `urgent` | `yes` if somebody needs help now. `first` if they lose more with each minute, like with a stranger on the computer. |
| `small` | `yes` for small talk like "hello". It only counts if nothing else is in the message. |
| `do` | What Oopsie can offer in the app, up to three. The names are in [`oopsie.go`](internal/handbook/oopsie.go). |
| `page` | The page of our website about it, like `hacked/`. |

Did Oopsie understand something wrong? Add the message to
[`questions.json`](internal/oopsie/testdata/questions.json) with the right topic, without private things. Then it stays right.

## Teaching Oopsdex a new log

`oopsdex cause` finds the first real error in a long log. If it chooses the wrong line for your
tool, you can fix that without knowing Go:

1. **Find the kind of line** in [`handbook/logs.json`](handbook/logs.json). Each group in `lines` says in
   `about` what it is for, like "It says what is wrong" or "It only says that something failed".
2. **Copy a line there** and change it. `match` is a
   [regular expression](https://regex101.com) with `\\` in place of `\`, and `example` is a real
   line of your log, without the time in front:
   ```json
   { "match": "^%Error: ", "example": "%Error: cart.v:12:9: Can't find definition of variable: 'totl'" }
   ```
   The first `match` that fits a line decides, so a special one comes before a general one. It must
   work in Go and in JavaScript, so without `(?i)` and lookaheads.
   If the line has the name of a failed test, put it in a group and give its number: `"name": 1`.
   Two other lists make the answer less sure: `vague` for an error that doesn't say why, and
   `tolerated` for an error that a script often goes on after.
3. **Add a short log** to [`small.txt`](internal/cause/testdata/small.txt), without private data. Put `@@`
   in front of the right line.
4. **Try it:** `go test ./internal/cause` and `go run . cause your.log`

## Adding a security check

A security check finds risky code. It is one file in
[`handbook/security/`](handbook/security). Copy
[`_template.md`](handbook/security/_template.md) to
`handbook/security/<stack>/<short-name>.md`, for example
`handbook/security/php/laravel/mass-assignment.md`:

```markdown
---
title: Go doesn't check who it is talking to
files: '*.go'
match: 'InsecureSkipVerify\s*[:=]+\s*true'
unsafe: 'config.InsecureSkipVerify = true'
safe: 'config.RootCAs = pool'
links: https://pkg.go.dev/crypto/tls#Config
---

## Risk
What an attacker could do, in one to four short lines.

## Fix
1. The best way to do it safely, with real code.
```

| Key | What to write |
| --- | --- |
| `title` | The possible problem, in plain words. At most 70 characters. |
| `files` | Which files to read, like `*.php` or `config/app.php`. |
| `match` | A regular expression for the risky code. It is tried on one line at a time. For YAML files, there is [a better way](#a-check-for-yaml-files). |
| `except` | Optional: lines that match this are fine, for example because they call a cleaning function. |
| `unsafe` | Real code that the check must find. Add one for each `match`. |
| `safe` | Similar code that it must **not** report, like the fixed version. |
| `links` | Optional: the official page about it. |

The tests run your check on the `unsafe` and `safe` code. Values follow the same
quoting rules as errors.

**Add an example file.** Every check has a small, real file in
[`examples/security/`](examples/security), so people can open it in VS Code and see the check work.
Name it after the check: `handbook/security/python/eval.md` gets
`examples/security/python/eval.py`. If the check reads a special file name, like
`config/app.php`, put it in a folder named after the check:
`examples/security/php/laravel/debug-mode-on/config/app.php`.

- Start with a comment that says which line is underlined, and, if the check has a
  `fix:`, that **Fix it** changes it. Look at
  [`examples/security/python/unsafe-yaml-load.py`](examples/security/python/unsafe-yaml-load.py).
- Show only this one problem. No other check may find anything in the file.
- `go test ./internal/check -run TestExamples` fails until the example is there.

**Try it on a real project before you open the pull request:**
`go run . check <folder>`. A check that reports a lot of good code does more harm
than good, because people stop reading the results.

**Looking for an idea?** `go test -v -run TestMistakes ./internal/check` shows typical
mistakes that no check finds yet.

### A check for YAML files

In settings for Kubernetes, Docker Compose or GitHub Actions, one line isn't enough:
`privileged: true` is only a problem in the right place. Write `yaml` in place of `match`, with
the path of the setting. See
[untrusted-checkout.md](handbook/security/github-actions/untrusted-checkout.md?plain=1).

```yaml
files:
  - '*compose*.yml'
  - '*compose*.yaml'
yaml: 'services.*.privileged: ^true$'
unsafe: |
  services:
    app:
      privileged: true
safe: |
  services:
    app:
      privileged: false
```

| Path | What it finds |
| --- | --- |
| `services.app.image` | The setting `image`, with any value |
| `services.*.image` | `*` is any key |
| `jobs.*.steps[].run` | `[]` is each item of a list |
| `**.containers[].image` | `**` is any number of levels, so it works for a Pod and a Deployment |
| `services.*.image: :latest$` | After `: ` comes a regular expression for the value |

- **Several paths:** write a list. Each one needs an `unsafe` example.
- **`when`** is optional. It has paths too, and one of them must be in the file. For example, a
  check only counts for workflows with `on.pull_request_target`.
- **The examples are small files.** Write `|` and the lines below it, with more spaces in front.
- In a script after `run: |`, the regular expression is tried on each line, and Oopsdex shows the
  line that matches.

### A check that follows a value

Some problems are split over several lines: one line reads what a visitor sent, and a later one puts
it into a query. For JavaScript with TypeScript, and for Python, a check can follow the value inside one
function. Add these keys to a check with `match`, see the ones for SQL injection
[in JavaScript](handbook/security/js/node/sql-injection.md?plain=1) and
[in Python](handbook/security/python/sql-injection.md?plain=1). Each one has one or more regular
expressions:

| Key | What to write |
| --- | --- |
| `from` | What comes from a visitor, like `^req\.query$`. The answer of a function has `()` at the end: `^req\.get\(\)$` |
| `clean` | Functions that make the value safe **for this problem**, like `^parseInt$` |
| `into` | Functions that the value must not reach, like `\.query$`. Only their first argument counts. For the second one, write `#2`: `\.redirect#2$` |
| `text` | Text that must be around the value, like `SELECT`. It keeps other functions with the same name out. In JavaScript, you can leave it out: then the value alone is the problem, like in a system command |

For JavaScript, there are three more. All of them are optional:

| Key | What to write |
| --- | --- |
| `before` | All text in front of the value, like `^(?:https?://)?$`. In `"https://" + host`, a visitor chooses the website, but not in `"https://shop.example/" + page` |
| `checked` | Functions that check the value, like `\.startsWith$`. After one of them, Oopsdex isn't sure anymore and says nothing |
| `unless` | An option that makes the function safe, like `\.sendFile\.root$` for `res.sendFile(name, { root })` |

In Python, `from` can also have a decorator, like `^@app\.get\(\)$`. Then the arguments of this function
come from a visitor. With `<id>` in the address, only those count that are in the address. Otherwise their
type decides: `str` is a text, and a type that `clean` matches is fine, like `int`.

The names are written as in the code, with dots, and without what is in the brackets. Add `unsafe` and
`safe` examples with several lines after `|`. A line that `match` finds is no longer reported if every
value in it is fixed or clean, so be careful with `clean`.

A check is for one language, because the names of the functions are too. **Another language** needs its
own reader in [internal/follow](internal/follow). The keys stay the same.

### A fix that Oopsdex makes by itself

`oopsdex check --fix` changes the line, if the check has a `fix`. Add one **only if the change is
right in every project**, whatever it uses. A wrong change in somebody's code is worse than
none. If the right fix depends on the project, like which database library it uses, leave
`fix` out: then `## Fix` says what to do, as before. A fix may only remove the risk. Everything
else that the code does must stay the same.

```yaml
fix:
  title: Check the certificate again
  replace: '^([^?]*\brejectUnauthorized[''"]?\s*:\s*)false\b'
  with: '${1}true'
  fixed:
    - unsafe: 'const agent = new https.Agent({ rejectUnauthorized: false });'
      fixed: 'const agent = new https.Agent({ rejectUnauthorized: true });'
```

| Key | What to write |
| --- | --- |
| `title` | What the fix does, in a few words. VS Code shows it on a button: "Fix it: Check the certificate again". At most 50 characters. |
| `replace` | A regular expression for the part of the line to change. Make it strict: if it doesn't match, nothing changes, and that is fine. |
| `with` | What to write instead. `${1}` is what the first group `( )` found. Write `$$` for a `$`. |
| `fixed` | Each `unsafe` example that the fix changes, and the line after the fix. |

Some checks find the same problem in several forms, and each form needs another text. Then
write a list, where each fix starts with `- title:`. Oopsdex takes the first one that fixes the
line. See [unsafe-yaml-load.md](handbook/security/python/unsafe-yaml-load.md?plain=1).

```yaml
fix:
  - title: Load only plain data
    replace: '(\bLoader\s*=\s*yaml\.C?)(Unsafe)?Loader\b'
    with: '${1}SafeLoader'
    fixed:
      - unsafe: 'config = yaml.load(file, Loader=yaml.Loader)'
        fixed: 'config = yaml.load(file, Loader=yaml.SafeLoader)'
  - title: Use the safe function
    replace: '\byaml\.unsafe_load(_all)?\('
    with: 'yaml.safe_load${1}('
    fixed:
      - unsafe: 'config = yaml.unsafe_load(file)'
        fixed: 'config = yaml.safe_load(file)'
```

The tests prove it with your examples:

- Each `unsafe` example below `fixed` becomes exactly its `fixed` line, and the check doesn't
  find that line anymore.
- The fix must not change any other `unsafe` example. Leave out an example on purpose if the fix
  isn't certain there, like `verify=False` alone on a line, where Oopsdex can't see which
  function gets it.
- It never changes a `safe` example.
- With several fixes, each one has its own examples and its own title, and no two of them change
  the same example.

Oopsdex only offers the fix if the check finds the line, the line changes, and no check finds a
problem in it afterwards. It never changes a line with a password or key, a comment, or a line
with `oopsdex:ignore`. Checks for passwords and keys can't have a fix.

### Passwords and keys

Checks for passwords and keys go into `handbook/security/secrets/`. They work like the others,
with a few differences:

- `files: '*'` is allowed here, and means every text file.
- They also read comments. Files that Git ignores are left out.
- What they find is hidden. Without a group `( )`, that is everything that `match` finds. With
  one, it is only what the group finds: `password: "([^"]+)"`
- **Never use a real key as an example**, also not an old one. Make one up, like
  `AKIA0123456789ABCDEF`.

## Adding a change that gives no error

After a big update, some things work in another way, and there is no error message. Each one is a
file in [`handbook/updates/`](handbook/updates), like
[`php/laravel-13/logged-out.md`](handbook/updates/php/laravel-13/logged-out.md). All files in one
folder are one page of the website, like `updates/laravel-13/`.

- `old` and `new` are the two versions, like `Laravel 12` and `Laravel 13`.
- `hits` says where it happens: `an updated app`, `an updated app with the new config files`,
  `a new app`, or several of them. What these three are is different for each framework, so a new
  page needs a text in `updateTexts` in [`website/updates.go`](website/updates.go).
- `files`, `match`, `except`, `unsafe` and `safe` find the lines in a project that may be hit, so
  `oopsdex changes` can show them. They work like in [a security check](#adding-a-security-check):
  `unsafe` has lines that are hit, and `safe` has lines that aren't. Leave out all five if no line of
  code can show it.
- `fixed-in`, `fixed` and `fixed-line` are optional: the files, the pattern and an example of a line
  that is only there after the fix. Then `oopsdex changes` says that the project has it.
- The first of the `links` is the official upgrade guide.
- The sections are `What happens`, `Example`, `Fix` with numbered steps, and `Why it changed`. If the
  makers don't say why, write that.

It needs a test that runs the old version, the new version, and the new version with the fix. See
[Add a change that gives no error](labs/README.md#add-a-change-that-gives-no-error). Try to find a
case where your sentence isn't true: an older app, a new app, or another way to write the code.

## Adding a sign of a scam

The page "Is this a scam?" of the app looks for signs in a message. Each one is a file in [`handbook/scam/`](handbook/scam). Copy
[`_template.md`](handbook/scam/_template.md). You don't need Go for it.

- `match` finds the words. Stay in one sentence: `[^.!?\n]` is every letter until its end.
- `except` is for sentences with the same words that are fine, like "Never send this code to anybody".
- `strong: yes` is only for something that nobody good ever writes. Without it, one sign alone only says "Be careful".
- `scam` has invented messages with the sign, at least one for each `match`. `fine` has normal messages that look similar. **Never use a
  real message:** it can have a name, a number or a harmful link.

A false warning is worse than a missed one, because people stop reading. So add normal messages to `examFine` in
[`internal/scam/exam_test.go`](internal/scam/exam_test.go) too. The companies that criminals imitate are in
[`internal/scam/names.go`](internal/scam/names.go).

## Adding a sign of malware

`oopsdex guard` looks for things that malware does and good programs almost never. Each sign is a file in
[`handbook/guard/`](handbook/guard): in `start/` for the command of a program that starts by itself, and
in `install/` for a script of an npm package. In `python/` are the lines that a Python environment runs at
each start, and in `paste/` the commands that a website wants somebody to paste, for the desktop app. Copy one, like
[`runs-from-the-internet.md`](handbook/guard/start/runs-from-the-internet.md).

- `match` finds the command. Write it in small letters: it then finds capital letters too.
- `unsafe` has commands with the sign, at least one for each `match`. `safe` has commands of good programs
  that look similar. No sign may find them.
- The first of the `links` says where this is described, for example at [MITRE ATT&CK](https://attack.mitre.org).
- Never use a real address or a real program of malware. Take `203.0.113.24`, which belongs to nobody,
  and write only the command, not what it loads.

A sign that also finds good programs is worse than none, because people stop reading. So look at your own
computer with `go run . guard` first.

## Writing a plugin with a check

A check in the handbook looks for a pattern in a line, or for a setting in a YAML file. If yours
needs real logic, for example over several lines, write it as a plugin: a program that becomes a
`.wasm` file. Then anybody can use it, without waiting for us:

```sh
oopsdex check --plugin empty-catch.wasm
```

You can use Go, Rust, AssemblyScript or any other language that builds WebAssembly. One plugin is
one check. It exports its memory with the name `memory`, and three functions:

| Function | What it does |
| --- | --- |
| `about() → text` | Says what the plugin looks for, as JSON |
| `alloc(size) → address` | Gives a place in the memory of the plugin for the input |
| `check(address, name, text) → text` | Gives the numbers of the lines with a problem, like `[3, 17]`, or `[]`. At the address, there is first the name of the file with `name` bytes, and then its text as UTF-8 with `text` bytes |

Numbers and addresses are of the type `i32`. A text that you give back is one number of the type
`i64`: `address << 32 | size`, both in bytes.

`about` gives a JSON object like this. `links` can be left out, everything else is needed:

```json
{
  "title": "An error is caught and thrown away",
  "files": ["*.js", "*.php", "config/app.php"],
  "risk": "Nobody ever sees the error …",
  "fix": "Handle the error, or write it to your log.",
  "links": ["https://cwe.mitre.org/data/definitions/390.html"]
}
```

[`examples/plugins/empty-catch`](examples/plugins/empty-catch/main.go) is a whole plugin in Go. Its
first lines say how to build it. In Rust, one file is enough:

```rust
const ABOUT: &str = r#"{
    "title": "A TODO about security was forgotten",
    "files": ["*.py", "*.rs"],
    "risk": "Somebody knew about a problem, and it is still there.",
    "fix": "Do what the comment says, or explain in it why that isn't needed."
}"#;

fn give(text: String) -> u64 {
    let text = text.into_bytes().leak(); // Oopsdex reads it after the function has ended
    (text.as_ptr() as u64) << 32 | text.len() as u64
}

#[no_mangle]
pub extern "C" fn about() -> u64 {
    give(ABOUT.to_string())
}

#[no_mangle]
pub extern "C" fn alloc(size: usize) -> *mut u8 {
    vec![0; size].leak().as_mut_ptr()
}

#[no_mangle]
pub unsafe extern "C" fn check(at: *mut u8, name: usize, text: usize) -> u64 {
    let input = Vec::from_raw_parts(at, name + text, name + text); // from alloc, and freed at the end
    let text = String::from_utf8_lossy(&input[name..]);
    let lines: Vec<String> = (1..)
        .zip(text.lines())
        .filter(|(_, line)| line.contains("TODO") && line.contains("security"))
        .map(|(number, _)| number.to_string())
        .collect();
    give(format!("[{}]", lines.join(",")))
}
```

```sh
rustup target add wasm32-unknown-unknown
rustc --target wasm32-unknown-unknown --crate-type cdylib -O todo.rs
```

Good to know:

- **A plugin only calculates.** There are no files, no network, no time and no other programs. If
  your language asks for them, like Go does, it gets an error or nothing. What a plugin prints is
  only shown when it crashes.
- **There are limits:** 64 MB of memory, a billion steps for one file (about two seconds), 20
  billion for all files together, and 8 MB for the `.wasm` file.
- **An error ends the plugin**, but no other check. Oopsdex then says what went wrong, and the
  command ends with an error, so that it doesn't look like success.
- Oopsdex leaves out tests, installed packages, files with more than 1 MB and lines with
  `oopsdex:ignore` by itself. It also hides passwords and keys in the lines that it shows.
- SIMD, threads and components don't work. Leave them switched off when you build.

[How plugins run](docs/ARCHITECTURE.md#how-plugins-run) explains the sandbox.

## Adding a service

`oopsdex watch` shows who an app talks to. For that, it must know who runs an address.
Copy [`_template.md`](handbook/services/_template.md) to
`handbook/services/<name>.md` and fill it in. That is the whole file:

```markdown
---
title: Mailgun
hosts:
  - 'api.mailgun.net'
  - 'smtp.mailgun.org'
about: sends emails
links: https://documentation.mailgun.com/docs/mailgun/api-reference/api-overview
---
```

| Key | What to write |
| --- | --- |
| `title` | The name of the service. |
| `hosts` | The addresses that apps use, without `https://`. `*.example.com` means every name that ends with `.example.com`. |
| `about` | What it is for, in a few words. |
| `links` | An official page that names these addresses. We check it. |
| `shared` | Write `yes` if anybody can get an address or an account there, like `my-files.s3.amazonaws.com`. Otherwise leave it out. |
| `warning` | Only for a service that a finished app shouldn't use, like one that shows everything it receives. Say why, in at most 120 characters. |

Use `*` only if the company controls every name behind it, or add `shared: yes`. Otherwise a
stranger's address would be shown as known. Try it with `go run . watch <folder>`.

## Adding a malware family

The pages about [malware, in simple words](https://oopsdex.com/malware/) explain each family of
malware that has a name. Each one is a small file in [`handbook/malware/`](handbook/malware), in the
folder of what it mainly does, like `stealer/` or `ransomware/`:

```markdown
---
title: Lumma Stealer
names: LummaStealer
systems: Windows
since: 2022
links: https://attack.mitre.org/software/S1213
---

## What it does
Steals passwords, cookies and crypto wallet data from your browsers and takes screenshots. It comes
with cracked software and fake emails, and the stolen data is sold to other criminals.
```

- **One or two sentences** in simple words. Say what it does to a person, and what is special about it.
  Leave out countries and governments.
- **Only what a source says.** The first link is that source: a security company, a CERT or MITRE ATT&CK.
- `names` are other names for the same malware, `since` is the year when it was found first. Leave a
  line out if you don't know it.
- **A second source is worth a lot:** with two websites as sources, its year and another name, a family gets
  its own page. The others are on the page of their kind.
- **Look it up first,** because the same malware often has several names. The test also finds a name that
  is there twice.
- `file`, `task`, `service`, `run` and `launchagent` are exact names that only this malware uses, like
  `task: 'TVInstallRestore'`. A name that a good program could have doesn't belong there.
- **A long page** is only for a name that many people search for. Add `defender`, the exact names that
  Microsoft Defender shows, and answers like `## Is it dangerous?`, `## How it gets in` and
  `## How to remove it`. Every fact needs a source in `links`. See
  [`lumma-stealer.md`](handbook/malware/stealer/lumma-stealer.md).
- **A name that many different things share,** like Wacatac, isn't a family. It belongs into
  [`handbook/names/`](handbook/names), so that nobody reads "this is Wacatac" about their file.

Never add a file, a sample or an address of real malware.

## Adding a guide

`oopsdex guard --protection` and our app show help in steps: how to turn a protection on, and what to do after
malware ran. The website has [a page for each guide](https://oopsdex.com/guides/). Each one is a small file in
[`handbook/guides/`](handbook/guides). You don't need Go for it.
The systems change their buttons often, so **correcting a guide is as good as adding one.**

- For a protection, the folder is the system, and the name is the thing, like `windows/firewall.md`. The things
  are `antivirus`, `firewall`, `updates`, `disk` and `login`, and on macOS `apps` and `system`. If Oopsdex can't ask the
  antivirus program of a system about a file, `scanner` says how to get one that it can ask, like `macos/scanner.md`.
- For Linux, the folder is the `ID` in `/etc/os-release`, like `arch/`. A guide in `linux/` is for all the
  others.
- In `opened/`, the name is the kind of malware, like `stealer.md`, or `password.md`.
  Google shows the title in `guideSearch` in [`website/guides.go`](website/guides.go): the words that somebody types in this moment.

Copy [`_template.md`](handbook/guides/_template.md). A step looks like this:

```markdown
2. **Turn it on.** Below Microsoft Defender Firewall, turn the switch on.
   [Microsoft: the firewall](https://support.microsoft.com/...)
```

- **A short title in bold,** then one to three short sentences. The reader is scared and knows nothing about
  computers. Tell them one thing to do in each step.
- **Use the real names of the buttons,** in English, as the newest version of the system shows them. Write that
  version in `version`. Try the steps yourself if you can.
- Commands go into a ` ```sh ` block. The link is the last line of the step, and it can be left out.
- `links` says where the steps come from. Take the official page of the maker, or of an office like CISA or NCSC.
- `opens` is a page of the settings that our app can open, in quotes. New addresses must also be in the list
  `settingsPages` in [`internal/handbook/guides.go`](internal/handbook/guides.go), because an address can start
  a program.
- **Never promise that a computer is safe now.** Nobody can know that.

Then `go test -run TestHandbook ./internal/handbook` says what is missing, and
`go run . guard --opened stealer` shows it.

## Adding a list of packages

`oopsdex packages` reads files like `composer.lock`. Yours is missing, for example the one of
Ruby, C#, Java or Dart? This needs some Go. Look at `readComposer` in
[`internal/packages/formats.go`](internal/packages/formats.go), and add a function like it, a
line in the table `formats` and an example in `formats_test.go`. Two things matter:

- Leave out packages that aren't from the public place (`elsewhere`), so that private names
  are never sent. If the list doesn't say it, read the settings, see `settings.go`.
- Give an error if the file isn't readable, so that it doesn't look like one without problems.

## Translating the website

The website is also in [Arabic](https://oopsdex.com/ar/),
[Kurdish Sorani](https://oopsdex.com/ckb/) and
[Kurdish Kurmanji](https://oopsdex.com/ku/). Yours may be
[one of the open tasks](https://github.com/ultradevx/oopsdex/labels/translation). Each language is one
file in [`website/languages`](website/languages), and you only need that file. A text that isn't
translated yet shows up in English, so a part of a language is already a help.

**Fix a translation:** search for the text in the file of the language, and change it. If you
speak one of these languages, please read a page or two: that alone helps a lot.

**Add a language:**

1. Make a file with the [code of the language](https://en.wikipedia.org/wiki/List_of_ISO_639_language_codes),
   like `website/languages/fr.json`, with its name as its speakers write it. A language that is
   written from right to left also needs `"rightToLeft": true`.

   ```json
   {
     "name": "Français",
     "texts": {}
   }
   ```

2. Run `go run ./website -texts`. It puts all English texts into the file, in the order of the
   pages, and says how many are left. Run it again when a page has new texts.
3. Look for the flag for the menu, like `website/static/flags/fr.svg`. Many are there already. If
   yours isn't, copy it from the folder `flags/4x3` of [flag-icons](https://github.com/lipis/flag-icons).
4. Write your language into the empty texts, and look at it with `go run ./website -serve`, for
   example on `http://localhost:8080/fr/`.

Some texts have small parts that your translation needs too. You can put them where your
language wants them:

- `<1>` and `</1>` are around the words of a link: `After the download, <1>install it</1>.`
- `{1}` becomes a number or a name: `{1} found`. If the word changes with the number, write a
  text that fits every number, like `Found: {1}`.
- `<code>oopsdex update</code>` is a command, so it stays the same.

The build stops and names the text if such a part is missing. The errors, the security checks,
the news and the privacy page are only in English for now.

## Setup for working on the code

1. Install [Go](https://go.dev/dl/) 1.25+ and [Git](https://git-scm.com/).
2. Fork this repo on GitHub (the **Fork** button, top right), then clone
   **your fork**:
   ```sh
   git clone https://github.com/<your-username>/oopsdex.git
   cd oopsdex
   ```
3. Check that everything works:
   ```sh
   go test ./...
   go run . explain internal/cli/testdata/laravel.log
   go run . check examples/security/python
   ```
   The last one finds problems: they are in the examples on purpose.

[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) shows where things are, the rules we
follow and what is planned.

## Making a change

1. Create a branch: `git checkout -b feat/short-description`
   (use `fix/` for bug fixes, `docs/` for documentation).
2. Make your change and commit it.
3. Push the branch to your fork: `git push -u origin feat/short-description`
4. On GitHub, open a pull request from your branch to `main` in
   `ultradevx/oopsdex`.
5. CI runs the tests automatically, and Oopsie writes a comment if something small is missing, or
   shows the lines that matter when a test fails. A maintainer reviews and merges your PR.

## Adding a service to the outage check

1. **Find the status page.** Most companies have one, like
   `https://status.example.com`.
2. **Check that it uses the standard format.** Open
   `https://status.example.com/api/v2/status.json` in your browser. If you see
   JSON with `"status":{"indicator":...}`, it works with Oopsdex. If not, say so
   in the issue, because that service needs a new checker (a bigger task).
3. **Add one entry to `internal/outage/services.go`:**
   ```go
   {
       ID: "example", Name: "Example", Page: "https://status.example.com",
       Files:    []string{"example.config.json"},     // files that mean "this project uses Example"
       Keywords: []string{"example-sdk", "EXAMPLE_API_KEY"}, // text found in package.json, requirements.txt, .env.example…
   },
   ```
   - `ID`: lowercase, no spaces, unique.
   - `Page`: starts with `https://`, with no trailing `/`.
   - Add at least one `Files` or `Keywords` entry so `oopsdex scan` can detect
     the service. Pick specific keywords like the SDK's package name, not
     common words that cause false matches.
4. **Test it:**
   ```sh
   go test ./...
   go run . status
   ```
   Your service should appear with a real status.
5. **Open a pull request.** Mention the issue it closes, e.g. `Closes #12`.

## Fuzz tests

The parts that read outside text (logs, `explain`, `redact` and the patterns of the
handbook) also have fuzz tests. `go test ./...` only tries their saved inputs. To search
for new ones, run one test at a time:

```sh
go test ./internal/redact -run '^$' -fuzz '^FuzzSecrets$' -fuzztime 1m
```

The others are `FuzzPrivateKey` (redact), `FuzzEachLine` (logs), `FuzzLog` (explain and cause),
`FuzzPatterns` (handbook), `FuzzBody` (requests), `FuzzParse` (yaml), `FuzzRead` (wasm),
`FuzzShortcut` (guard) and `FuzzReveal` (reveal). When one fails, Go saves the input in `testdata/fuzz/`. Fix the problem,
and commit that file with the fix. The
[Fuzz workflow](.github/workflows/fuzz.yml) runs them all every week.

## Other ways to help

- Fix a bug or pick an issue labeled `good first issue` or `help wanted`.
- Improve detection (new manifest files, fewer false positives).
- Prove a handbook entry on a real app: add a case to the [labs](labs/README.md). Each step
  that ran gets a label, like "✓ Fixed it on Linux on 30 Dec 2026, with …".
- Improve a [skill](skills), or add one. Each skill does one job. Try it with a real
  Claude Code session, with `claude --plugin-dir .`, and say in the pull request what
  you asked and what happened. It must also work in a chat, where Claude can't open files.
  Then copy it: `cp -R skills packaging/claude/`.
- Improve docs, the dashboard design or error messages.
- The [README](README.md) is short on purpose: what Oopsdex is, how to install it and how to
  start. If a task says "the README mentions it", describe a new command or option on its page
  in [`docs/`](docs), like [docs/commands.md](docs/commands.md).
- Report a service that shows the wrong status.

For bigger changes, please open an issue first so we can agree on the
approach before you write a lot of code.

## Pull request checklist

- [ ] `go test ./...` passes
- [ ] Code is formatted with `gofmt -w .`
- [ ] One topic per pull request

## Code of conduct

Be kind and patient. Everyone here is volunteering their time. See
[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).
