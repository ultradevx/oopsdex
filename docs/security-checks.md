[← Back to the README](../README.md)

# Security checks

```
$ oopsdex check

Found: Express, Node.js
Read 12 code files. Tests and installed packages are left out.
Looked for passwords and keys in 9 other files too.

⚠️  Possible problem: A JavaScript variable is put directly into an SQL query
   core/appHandler.js:10
     var query = "SELECT name,id FROM Users WHERE login='" + req.body.login + "'";

   Risk:
     If the variable comes from a visitor, they can change the query. They could
     read other people's data, log in as someone else or delete tables.

   Fix:
     1. Write a placeholder and pass the value separately:
     …
```

There are checks for JavaScript, PHP, Python, Go, Rust, Java, C#, Dart, Kotlin, Swift and Ruby,
with their frameworks like Laravel, React, Django and Flutter. They look for problems like SQL
injection, unescaped HTML and system commands built from input.

For YAML files of Kubernetes, Docker Compose and GitHub Actions, the checks know where a setting
is in the file. So `privileged: true` is only reported where it really is about a container. If
Oopsdex can't read such a file, for example a template of Helm, it says so.

**[Do the same in your browser](https://oopsdex.ultradevx.dev/check/)**, without installing
anything. Open a folder, a ZIP or a file like `package-lock.json`. Your code stays on your device:

![The page shows an AWS key in the code, with the key hidden, the risk and the fix](check.png)

## Passwords and keys

They are found in every language and in settings files: keys of AWS, Stripe,
GitHub and AI services, private keys, and passwords in the code. Oopsdex never shows them,
only the place:

```
⚠️  Possible problem: An AWS access key is in the code
   src/upload.js:3
     const s3 = new S3Client({ credentials: { accessKeyId: "AKIA[hidden]", …
```

A file that Git ignores, like your own `.env`, is fine. If Git does **not** ignore it, Oopsdex
tells you. It only reads the files as they are now, not the old commits.

## Following a value

For SQL injection in JavaScript, TypeScript and Python (`.js`, `.ts`, `.mjs`, `.cjs`, `.py`), Oopsdex
knows more than one line. Inside one function, it follows where a value comes from:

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
- In JavaScript and TypeScript: a check only lets fixed values or numbers through, like
  `if (!allowed.includes(sort)) return`. See [below](#checks-that-it-understands).

| It follows a value through | It doesn't follow it |
| --- | --- |
| Variables, also with `+=`, and `const { id } = req.query` | Into another function or file. The arguments of a function are unknown |
| `` `…${id}` ``, `+`, `join`, `concat`, `trim` and the like | Through functions it doesn't know, like `clean(id)` |
| `if`, loops, and functions inside of the function | In files with JSX, or with code that it can't read |
| Lists with `push`, and objects | Through a check that it doesn't understand, like `if (!isAllowed(sort)) return`. Then the value counts as unknown |

If it isn't sure about a value, the patterns decide, as for all other code.

### Checks that it understands

A column name can't be a `?` in SQL. The right way is to only accept names from a fixed list, and
then Oopsdex reports nothing:

```js
const allowed = ["name", "age"];
const sort = req.query.sort;
if (!allowed.includes(sort)) return res.sendStatus(400);
db.query("SELECT * FROM users ORDER BY " + sort); // fine
```

| The check | Good to know |
| --- | --- |
| `allowed.includes(sort)`, `allowed.indexOf(sort) !== -1`, `new Set(["name", "age"]).has(sort)` | The list has only fixed values, and nothing in the file changes it or gives it to another function. With `Object.freeze(["name"])`, it can be given away. A list from another file is unknown |
| `sort === "name" \|\| sort === "age"` | Also with `!==` and `&&` |
| `typeof id === "number"`, `Number.isInteger(id)`, `isNaN(id)` | `typeof id === "string"` says nothing about what is in the text |
| `{ name: "users.name", age: "users.age" }[sort]` | The result is always one of the fixed values |

- The value is only safe where the check holds: inside of `if (allowed.includes(sort)) { … }`, or after
  `if (!allowed.includes(sort))` with `return`, `throw`, `break`, `continue` or `sort = "name"`. If the
  code only writes a message there and goes on, the line is reported.
- It works in `allowed.includes(sort) ? sort : "name"` too.
- After a new value, like `sort = req.query.other`, the check doesn't count anymore.
- `"name,age".includes(sort)` also lets `e,a` through, so it isn't a check.
- It doesn't understand a regular expression like `/^\w+$/.test(sort)`, or a function of your own. Then
  the value is unknown.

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

--fix would change 1 line in 1 file. Nothing was changed.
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
