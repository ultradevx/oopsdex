[← Back to the README](../README.md)

# Security checks

```
$ oopsdex check

Express, Node.js · 12 code files · 9 others for passwords and keys · left out: tests, packages

● A JavaScript variable is put directly into an SQL query
  Possible problem 1 of 4

  core/appHandler.js:10
     9 | module.exports.userSearch = function (req, res) {
  > 10 |     var query = "SELECT name,id FROM Users WHERE login='" + req.body.login + "'";
       |                 ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    11 |     db.sequelize.query(query, {

  Risk:  If the variable comes from a visitor, they can change the query. They could
         read other people's data, log in as someone else or delete tables.

  Fix:   1. Write a placeholder and pass the value separately:
         …
```

In a terminal, it has colors. The mark below the line shows which part of it the check found. If that isn't
certain, there is none. Passwords and keys are hidden in the lines around a problem too.

## Look through the problems

If you typed the command yourself and it found something, press Enter after the result. Or start it with
`oopsdex check --look`. Then the problems are on the left, and all about the chosen one is on the right. In a narrow
window, Enter opens it.

| Key | What it does |
| --- | --- |
| ↑ ↓ | Choose a problem |
| → ← | Scroll in the answer, and go back to the list |
| Enter | Open the file at this line in VS Code or Cursor, if Oopsdex finds one of them |
| c | Copy the fix |
| n p | The next place of the same problem, or the one before |
| h | Leave this problem out of the list. Oopsdex writes nothing, so the next check finds it again |
| / | Search the list |
| q Esc | End |

Nothing here changes a file, and the exit code stays the same. A script, a hook of Git, CI, a pipe and a task of an editor
never get the question, so they never wait. On Windows, Oopsdex can't tell a script from a person. There, it
only shows the command: `oopsdex check --look`.

There are checks for JavaScript, PHP, Python, Go, Rust, Java, C#, Dart, Kotlin, Swift and Ruby,
with their frameworks like Laravel, React, Django and Flutter. They look for problems like SQL
injection, unescaped HTML and system commands built from input.

For YAML files of Kubernetes, Docker Compose and GitHub Actions, the checks know where a setting
is in the file. So `privileged: true` is only reported where it really is about a container. If
Oopsdex can't read such a file, for example a template of Helm, it says so.

**[Do the same in your browser](https://oopsdex.com/check/)**, without installing
anything. Open a folder, a ZIP or a file like `package-lock.json`. Your code stays on your device:

![The page shows an AWS key in the code, with the key hidden, the risk and the fix](check.png)

## Passwords and keys

They are found in every language and in settings files: keys of AWS, Stripe,
GitHub and AI services, private keys, and passwords in the code. Oopsdex never shows them,
only the place:

```
● An AWS access key is in the code
  Possible problem 2 of 4

  src/upload.js:3
  > 3 | const s3 = new S3Client({ credentials: { accessKeyId: "AKIA[hidden]", …
```

A file that Git ignores, like your own `.env`, is fine. If Git does **not** ignore it, Oopsdex
tells you. It only reads the files as they are now. For the old commits, there is `--history`.

### In old commits

A key that somebody deleted is still in the history of Git, and everybody with a copy of the
repository can read it. This looks for passwords and keys in every version of every file, in all
branches and tags:

```sh
oopsdex check --history
```

```
● An AWS access key is in the code
  Possible problem in an old commit

  src/upload.js:3
  > 3 | const s3 = new S3Client({ credentials: { accessKeyId: "AKIA[hidden]", …
  It was added in commit 4f2a91c03b on 2025-03-04.
```

Each password or key is there once, with the first commit that has it. The line is the one in that
commit. To see it: `git show 4f2a91c03b:src/upload.js`

**What to do with a key that was found:**

1. Make it useless first: delete the key where it came from, or change the password. Do this also
   if the repository is private, because old copies stay on many computers.
2. Look at the log or the bill of the service for things you didn't do.
3. Now it can stay in the old commits. Only deleting it there doesn't help: somebody may already
   have it, and then everybody needs a new copy of the repository.

Good to know:

- It needs the whole history. A copy that was made with `git clone --depth 1` only has the last
  commit, and this is usual in CI. Then Oopsdex checks what is there, says that the older commits
  are missing, and ends with an error. `git fetch --unshallow` gets them. In GitHub Actions, give
  `actions/checkout` the setting `fetch-depth: 0`.
- It uses no internet, and downloads nothing by itself.
- Files that Git ignores now count too, if they are in a commit.
- Tests, installed packages and files over 1 MB are left out, like always.
- Is one made up, or already useless? If the file still has it, add `oopsdex:ignore` there. This
  also counts for the older versions of that file. If not, leave out the file with
  `--exclude "src/upload.js"`.
- It works with `--json`, which also has the `commit` and its `date`, and with `--sarif`.

## Following a value

For some problems, Oopsdex knows more than one line. Inside one function, it follows where a value
comes from:

| Problem | Languages |
| --- | --- |
| SQL injection | JavaScript, TypeScript and Python (`.js`, `.ts`, `.mjs`, `.cjs`, `.py`) |
| A system command | JavaScript and TypeScript (`.js`, `.ts`, `.mjs`, `.cjs`) |
| Which file is opened | JavaScript and TypeScript, also `.jsx` and `.tsx` if there is no HTML in them |
| Where a redirect goes | The same |
| Which address the server opens (SSRF) | The same |

For example:

```js
const id = req.query.id; // a visitor can choose it
const where = " WHERE id = " + id;
db.query("SELECT * FROM users".concat(where)); // found here
```

```
   src/users.js:3
     db.query("SELECT * FROM users".concat(where)); // found here
     A visitor can choose the value. It comes from line 1.
```

It also sees when a query is fine, and doesn't report it:

- The value is only text or numbers from the code, like `const TABLE = "users"`.
- It went through a function that cleans it, like `parseInt`, `Number` or `mysql.escape`. In Python, that
  is `int`, `float` or `connection.ops.quote_name`, for example.

| It follows a value through | It doesn't follow it |
| --- | --- |
| Variables, also with `+=`, and `const { id } = req.query` | Into another function or file. The arguments of a function are unknown |
| `` `…${id}` ``, `+`, `join`, `concat`, `trim` and the like | Through functions it doesn't know, like `clean(id)` |
| `if`, loops, and functions inside of the function | In files with JSX, or with code that it can't read |
| Lists with `push`, and objects | Through a check, like `if (!allowed.includes(sort)) return`. Then the value counts as unknown |

If it isn't sure about a value, the patterns decide, as for all other code.

A command, a file, a redirect and an address have some rules of their own:

- **File:** `path.basename(name)` is fine, and so is `res.sendFile(name, { root: "files" })`. After
  `file.startsWith(folder)` or `path.relative(folder, file)`, the value counts as unknown.
- **Redirect and address:** only the start matters. `"https://" + host` is a problem, but
  `"/orders/" + id` isn't. After `url.startsWith(…)` or `new URL(url)`, the value counts as unknown,
  because the code probably checks it.

### In Python

```python
def user():
    id = request.args.get("id")  # a visitor can choose it
    parts = ["SELECT * FROM users"]
    parts.append("WHERE id = " + id)
    return db.execute(" ".join(parts))  # found here
```

It knows how these give your code what a visitor sent:

| | From a visitor | Only a number, so it is fine |
| --- | --- | --- |
| **Flask** | `request.args`, `request.form`, `request.get_json()` and the like, and `id` in `@app.route("/users/<id>")` | `<int:id>`, and `request.args.get("id", type=int)` |
| **Django** | `request.GET`, `request.POST`, `request.body` and the like, also with `self.request` | |
| **FastAPI** | The arguments of a function with `@app.get("/users")` and the like, if their type is a text: `id: str` | `id: int`, `id: UUID` and the like |

| It follows a value through | It doesn't follow it |
| --- | --- |
| Variables, also with `+=`, `a, b = c, d` and `(a := b)` | Into another function or file. The arguments of a function are unknown, if they aren't from the table above |
| `f"…{id}"`, `+`, `%`, `.format()`, `join`, `strip` and the like. `%d` and `{id:d}` only take a number | Through functions it doesn't know, like `clean(id)` |
| `if`, `for`, `while`, `try`, `with`, `match`, and `[a for a in b]` | Through a check, like `if sort not in COLUMNS: abort(400)`. Then the value counts as unknown |
| Lists with `append`, `extend` and `+=`, and functions inside of the function | In objects, like `self.query`, and the fields of a Pydantic model. They are unknown |

It reads Python 3, and most of Python 2. If it can't read a file, the patterns decide alone.

## What it can't do

Except for YAML files and [the values it can follow](#following-a-value), Oopsdex reads one line
at a time. It doesn't know where a value comes from, so some results are fine, and it misses
problems that it has no pattern for. "Nothing found" doesn't mean that an app is secure.

If a result is fine, add a comment to the end of the line: `oopsdex:ignore` and the reason. It
counts only for this line. Where a comment can't come after code, like in `.env`, write it alone
on the line above. Then it counts for the next line.

## Fix it by itself

For a few problems, the fix is always the same and always right, like a
certificate check that is switched off. `oopsdex check` shows these with `Fix it:`, and
`--fix` makes the change:

```
$ oopsdex check --fix --dry-run
--- a/src/api.js
+++ b/src/api.js
@@ -12 +12 @@ Check the certificate again
-const agent = new https.Agent({ rejectUnauthorized: false });
+const agent = new https.Agent({ rejectUnauthorized: true });

● --fix would change 1 line in 1 file.
  Nothing was changed.
```

- Without `--dry-run`, it changes the lines and then shows what is left, like `oopsdex check`.
  The exit code is about what is left.
- It only changes files that Git has as they are, so you can see each change with `git diff`
  and undo it. Commit first, or add `--force`.
- It only changes the lines that `check` reports, and never files outside the folder, links,
  or lines with `oopsdex:ignore`. Each file keeps its line endings and permissions.
- Where the right fix depends on your project, like SQL injection, it changes nothing. The
  fix is in the result, as before.

## Leave out files and folders

For example, leave out examples with unsafe code on purpose. Give `--exclude`
once for each pattern, to `check`, `watch` or `dashboard`:

```sh
oopsdex check --exclude "examples/**" --exclude "*.min.js"
```

- Patterns are for paths in the checked folder, with `/`. On Windows, `\` works too.
- `*` and `?` stay within one folder, `**` stands for any number of folders, and `[abc]`
  means one of these letters.
- A pattern without `/`, like `fixtures`, fits a file or folder of that name anywhere. With
  `/` at the end, like `fixtures/`, it fits only folders.
- A pattern with `/` in it, like `docs/*.php` or `./app.js`, starts at the checked folder.
- What is left out also doesn't count for the list of frameworks, the versions of `--online`
  and the logs of the dashboard.

Put patterns in quotes, so that your shell doesn't change them.

## Your own checks, as plugins

A plugin is a security check that somebody wrote as a program, in a `.wasm` file. It can do what a
pattern can't, like looking at several lines at once:

```sh
oopsdex check --plugin empty-catch.wasm
```

Give `--plugin` once for each file. It works together with `--staged`, `--since`, `--json` and
`--sarif`, and what the plugin finds is shown like everything else.

You don't have to trust a plugin with your computer. It runs in a sandbox: it gets the text of the
files that it asks for and gives back numbers of lines. It can't open a file, use the network or
start a program, and it stops when it needs too much time or memory. Still, read its results with
care, because we don't check the plugins of other people.

[Write your own](../CONTRIBUTING.md#writing-a-plugin-with-a-check) in Go, Rust or another language.

## Before every commit

With [pre-commit](https://pre-commit.com): put this into
`.pre-commit-config.yaml` in the main folder of your project, then run `pre-commit install` once:

```yaml
repos:
  - repo: https://github.com/ultradevx/oopsdex
    rev: v0.24.0   # the Oopsdex version to use. Older ones only have the hook oopsdex-check
    hooks:
      - id: oopsdex-check-staged
        # args: [--exclude, "examples/**"]   # leave out files and folders
```

A commit stops when `oopsdex check --staged` finds a possible problem in a file of this commit.
You don't need to install Oopsdex: pre-commit builds it the first time.

- It reads the files as they are staged. If you fix a file, stage it again with `git add`.
- An old problem in another file doesn't stop the commit. But it checks a changed file as a
  whole, so an old problem in that file does.
- `.gitignore` doesn't matter here. If you add an ignored file by force, a password in it stops
  the commit.

The hook `oopsdex-check` checks the whole project instead, with each commit. It is also the right
one for `pre-commit run --all-files` in CI, where nothing is staged. A password or key in a file
that `.gitignore` leaves out doesn't stop it. If your project has no code that Oopsdex can check,
it stops with a message.

Without pre-commit, this command does the same in your own Git hook:

```sh
oopsdex check --staged
```

## In every pull request

[The GitHub Action](github-actions.md#show-security-problems-in-every-pull-request) shows each
possible problem at its line.
