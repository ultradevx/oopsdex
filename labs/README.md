# Test apps

These tests prove that the handbook is right. Each lab installs the **newest official
version** of a framework, as a new project gets it, and tries the handbook on that app.

**See the results: [what is proven](evidence/README.md).**

## What a test does

For an **error**, it:

1. causes the error on purpose,
2. checks that the real error appears and that `oopsdex explain` recognizes it,
3. applies one step of the fix from the handbook,
4. checks that the error is gone.

For a **security check**, it:

1. adds the unsafe code and checks that the app works,
2. attacks it, and the attack must succeed,
3. checks that `oopsdex check` finds the code,
4. applies one step of the fix from the handbook,
5. attacks it again. Now the attack must fail, the app must still work, and Oopsdex must
   not report the code anymore.

For a **change that gives no error** after an update, it:

1. runs the code with the old version and keeps the result,
2. runs the same code with the new version in three apps: an updated app, an updated app with the
   config files of a new project (or updated by the official tool, if there is one), and a new app,
3. checks that the result is different exactly where the handbook says it, and that no error is in
   the log,
4. applies the fix. Now the result must be the old one again.

Each step that a case tries gets its own fresh copy of the app.

## What the labels mean

The program and the website show a line below each step of a fix:

- **✓ Fixed it on Linux on 30 Dec 2026, with Node.js 22.24.0**: this step alone solved the
  problem in a test, on that day and with these versions. It doesn't promise that it works with
  every version or on every system.
- **✓ Fixed it together with step 3 …**: the test did both steps, and then the problem was gone.
- **✓ A part of this fix ran …**, below the whole fix: the problem was gone too, but the fix has no
  numbers, or the case doesn't say which steps it did.
- **✓ Works with Node.js 20.11.0 and 22.24.0. ✗ Doesn't work with 21.1.0**: the same step also ran
  with these versions. Only a step that names a version needs this line.
- **○ Not tested yet**: no test ran this step. It comes from experience or the official docs.

Nobody writes these labels by hand. They come from the pages in [`evidence/`](evidence), which
`labs/run.sh --save` writes. If somebody changes the commands or the versions in a step, its label
goes away until the test ran again.

## Run them

You need Bash, [jq](https://jqlang.org), Go and the language or the database of the
lab. The labs `tailwind` and `nextjs` need Chrome or Chromium. On Windows, use WSL. The apps are created in a
temporary folder.

```sh
labs/run.sh                          # every lab
labs/run.sh laravel                  # one lab
labs/run.sh laravel/missing-app-key  # one case
labs/run.sh --save laravel           # also update the evidence
```

To start with a newer version of a framework, delete `/tmp/oopsdex-labs` first.

You can also run every lab on GitHub: open the workflow
[Labs](https://github.com/ultradevx/oopsdex/actions/workflows/labs.yml), and choose your branch.
With **save**, it commits the new evidence to this branch, but never to `main`. GitHub starts no
checks for this commit, so close and open your pull request afterwards.

## Add a case

Add one file to `labs/<lab>/cases/`. For an error:

```sh
entry=php/laravel/missing-app-key    # the handbook entry that it proves

cause() {                            # break the app
  sed -i 's/^APP_KEY=.*/APP_KEY=/' .env
}

try() {                              # must fail now, and work after the fix
  visit /
}

fix_2() {                            # step 2 of the fix in the handbook
  php artisan key:generate
}
```

A security case has `unsafe`, `works`, `attack` and `safe_1` instead. `attack` succeeds only
if the attack worked. See
[security-sql-injection.sh](laravel/cases/security-sql-injection.sh).

- The number is the step in the handbook. Write one function for each step. Leave out
  a step that you can't try here, like one for Windows. It then says "Not tested yet".
- `fix_1_2` does steps 1 and 2 together. Use it only if one of them alone isn't enough.
- If the fix in the handbook has no numbers, call it `fix` or `safe`.
- A label has only the versions of programs that the case names. If yours uses one without its
  name, like PyYAML with `import yaml`, name it in a comment.
- If the step names a version, like "Node.js 20.11 or newer", run it on several versions. Write a
  line like `row_2="Node.js 20.10.0 20.11.0 24 newest"` above `fix_2`: the last version before the
  change, the first one with it, and the newest. `24` is the newest 24.x. A release counts one week
  after it came out. [`rows.sh`](rows.sh) downloads each version (about 110 MB on the disk) and
  checks it. The test then fails if a version doesn't do what the saved evidence says, or if a new
  version doesn't work. This is only for errors, and only for Node.js for now.
- Each function starts in the folder of a fresh copy of the app. Files stay between
  the functions, variables and servers don't.
- Use the real framework and the real command. Don't print a fake error.
- Use the fix that the handbook gives. If it doesn't work, correct the handbook.
- Attack only the app of the test, on your own computer. An attack must be harmless.
- [`lib.sh`](lib.sh) has helpers like `write`, `serve`, `page` and `shows`.

## Add a change that gives no error

A case for a file in `handbook/updates/` has these functions. See
[change-nested-scope.sh](laravel/cases/change-nested-scope.sh).

```sh
entry=updates/php/laravel-13/nested-scope

code() { … }     # writes the code of the project, before the update
measure() { … }  # prints what the app does now, in one or two short lines
fix_1() { … }    # step 1 of the fix, after the update
```

- `measure` must print the same each time, so without a date or a number that changes.
- If the change gives an error in one of the apps, the case fails: then it isn't silent.
- The `setup.sh` of the lab needs four more functions: `setup_old` for the old version, `update`,
  `new_config`, and `no_error`, which looks into the log. See [setup.sh](laravel/setup.sh). If an
  official tool does the update and writes the new config, `update` can run it when `$KIND` is
  `synced`. See [the one of Tailwind CSS](tailwind/setup.sh).
