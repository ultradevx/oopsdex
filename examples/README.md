# Examples

Small, real files to try every part of Oopsdex: in the terminal, or in VS Code with the
[Oopsdex extension](https://marketplace.visualstudio.com/items?itemName=ultradevx.oopsdex).
They are made to have problems, so don't copy them into a real project.

| Folder | What it shows | Try it |
| --- | --- | --- |
| [`security/`](security) | One file for each security check, in every language Oopsdex knows. [The list](security/README.md) | Open a file in VS Code, or `oopsdex check examples/security` |
| [`errors/`](errors) | Logs with real errors from Laravel, Node.js, Python, Docker, Git, Go, Rust and PostgreSQL | `oopsdex explain examples/errors/laravel.log` |
| [`redact/`](redact) | A log with email addresses, IP addresses, a password and keys | `oopsdex redact examples/redact/app.log` |
| [`addresses/`](addresses) | A small app that talks to other services, one of them without encryption | `oopsdex watch examples/addresses` |
| [`plugins/`](plugins/empty-catch/main.go) | A security check as a program in Go, for `oopsdex check --plugin` | [How to build it](../CONTRIBUTING.md#writing-a-plugin-with-a-check) |
| [`project/`](project) | A small Laravel shop with a few problems at once | `oopsdex doctor examples/project`, or `oopsdex dashboard examples/project` |

## Errors

Each log has two or three errors that the handbook explains. In VS Code, open a log, select
an error line, right-click and choose **Oopsdex: Explain this error**.

| Log | Errors in it |
| --- | --- |
| [`laravel.log`](errors/laravel.log) | No application key, the database refuses the connection, a view is missing |
| [`node-app.log`](errors/node-app.log) | The port is in use, a module is missing, a promise isn't handled |
| [`python.log`](errors/python.log) | A module is missing, a file is missing, a key is missing in a dictionary |
| [`docker.log`](errors/docker.log) | The port is taken, Docker isn't running |
| [`git.log`](errors/git.log) | The push is rejected, the server doesn't accept the SSH key |
| [`go-build.log`](errors/go-build.log) | A variable isn't used, go.sum misses an entry |
| [`rust-build.log`](errors/rust-build.log) | A value is used after it moved, the types don't match |
| [`postgres.log`](errors/postgres.log) | The password is wrong, a table doesn't exist |

## Redact

`oopsdex redact examples/redact/app.log` prints the log with `[email-1]`, `[ip-1]` and
`[hidden]` in place of the personal data and the secrets, so you can share it.

## Addresses

`oopsdex watch examples/addresses` lists who the app talks to: three known services, one
address without encryption, and one that is put together while the app runs.

## Project

`oopsdex doctor examples/project` checks everything at once: a possible SQL injection in the
code, a known error in the log and an outside address. Without `--offline`, it also finds
that the Dockerfile uses PHP 8.1, which gets no more security fixes.

The tests check that every example still shows what this page says:
`go test ./internal/check ./internal/cli -run 'Example'`.
