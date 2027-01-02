# Security examples

One small, real file for each security check. Open this folder in VS Code with the
[Oopsdex extension](https://marketplace.visualstudio.com/items?itemName=ultradevx.oopsdex), then open a file:
the risky line is underlined. Move the mouse over it to read why. Where the table says **Fix it**, press
Ctrl+. (Cmd+. on a Mac) on the line, and Oopsdex changes it for you.

With the extension, you don't need a copy of this folder: run **Oopsdex: Open an example** and
choose a check.

Without VS Code, run `oopsdex check examples/security` to see them all in the terminal.

These files are made to be unsafe. Don't copy them into a real project.

## C#

| Check | File | |
| --- | --- | --- |
| A C# variable is put directly into an SQL query | [`csharp/sql-injection.cs`](csharp/sql-injection.cs) |  |
| A C# variable is put directly into an SQL query (Entity Framework) | [`csharp/sql-injection.efcore.cs`](csharp/sql-injection.efcore.cs) |  |
| An ASP.NET page prints a variable as HTML without escaping it (XSS) | [`csharp/unescaped-output.cshtml`](csharp/unescaped-output.cshtml) |  |
| C# doesn't check who it is talking to | [`csharp/tls-check-off.cs`](csharp/tls-check-off.cs) | Fix it |

## Dart and Flutter

| Check | File | |
| --- | --- | --- |
| A Dart variable is put directly into an SQL query | [`dart/sql-injection.dart`](dart/sql-injection.dart) |  |
| A Dart variable is put directly into an SQL query (drift) | [`dart/sql-injection.drift.dart`](dart/sql-injection.drift.dart) |  |
| Dart doesn't check who it is talking to | [`dart/tls-check-off.dart`](dart/tls-check-off.dart) | Fix it |
| The Flutter app saves a login token without encryption | [`dart/flutter/token-not-encrypted.dart`](dart/flutter/token-not-encrypted.dart) |  |

## Docker

| Check | File | |
| --- | --- | --- |
| A container can control Docker, and so the whole computer | [`docker/docker-socket/compose.yaml`](docker/docker-socket/compose.yaml) |  |
| A Docker container has full control over its computer | [`docker/privileged-container/compose.yaml`](docker/privileged-container/compose.yaml) |  |
| Everybody in the network can reach the database in Docker | [`docker/open-database-port/compose.yaml`](docker/open-database-port/compose.yaml) |  |

## Firebase

| Check | File | |
| --- | --- | --- |
| Everybody can change this Firebase Realtime Database | [`firebase/realtime-database-open/database.rules.json`](firebase/realtime-database-open/database.rules.json) |  |
| Everybody can change this Firebase database or its files | [`firebase/rules-open-for-everybody/firestore.rules`](firebase/rules-open-for-everybody/firestore.rules) |  |

## GitHub Actions

| Check | File | |
| --- | --- | --- |
| A GitHub workflow runs text that a stranger can write | [`github-actions/script-injection/.github/workflows/greet.yml`](github-actions/script-injection/.github/workflows/greet.yml) |  |
| A GitHub workflow with secrets gets the code of strangers | [`github-actions/untrusted-checkout/.github/workflows/test.yml`](github-actions/untrusted-checkout/.github/workflows/test.yml) |  |

## Go

| Check | File | |
| --- | --- | --- |
| A Go variable is put directly into an SQL query | [`go/sql-injection.go`](go/sql-injection.go) |  |
| A Go variable is put directly into an SQL query (Gin) | [`go/sql-injection.gin.go`](go/sql-injection.gin.go) |  |
| A Go variable is put into a shell command | [`go/shell-command.go`](go/shell-command.go) |  |
| A Go variable is put into a shell command (Echo) | [`go/shell-command.echo.go`](go/shell-command.echo.go) |  |
| A visitor may be able to choose which file Go opens | [`go/file-path-from-request.go`](go/file-path-from-request.go) |  |
| Go doesn't check who it is talking to | [`go/tls-check-off.go`](go/tls-check-off.go) | Fix it |
| Go prints a variable as HTML without escaping it (XSS) | [`go/unescaped-output.go`](go/unescaped-output.go) |  |

## Java

| Check | File | |
| --- | --- | --- |
| A Java variable is put directly into an SQL query | [`java/sql-injection.java`](java/sql-injection.java) |  |
| A Java variable is put directly into an SQL query (Java servlet) | [`java/sql-injection.servlet.java`](java/sql-injection.servlet.java) |  |
| A Java variable is put into a system command | [`java/shell-command.java`](java/shell-command.java) |  |
| Java turns data from a visitor into objects | [`java/unsafe-deserialization.java`](java/unsafe-deserialization.java) |  |

## JavaScript and TypeScript

| Check | File | |
| --- | --- | --- |
| A JavaScript variable is put directly into an SQL query | [`js/node/sql-injection.js`](js/node/sql-injection.js) |  |
| A JavaScript variable is put directly into an SQL query (NestJS) | [`js/node/sql-injection.nestjs.ts`](js/node/sql-injection.nestjs.ts) |  |
| A JavaScript variable is put into a system command | [`js/node/shell-command.js`](js/node/shell-command.js) |  |
| A JavaScript variable is put into a system command (Next.js) | [`js/node/shell-command.nextjs.ts`](js/node/shell-command.nextjs.ts) |  |
| A React component prints HTML without escaping it (XSS) | [`js/react/unescaped-html.jsx`](js/react/unescaped-html.jsx) |  |
| A React component prints HTML without escaping it (XSS) (Next.js) | [`js/react/unescaped-html.nextjs.tsx`](js/react/unescaped-html.nextjs.tsx) |  |
| A Svelte page prints a variable as HTML without escaping it (XSS) | [`js/svelte/unescaped-html.svelte`](js/svelte/unescaped-html.svelte) |  |
| A Vue page prints a variable as HTML without escaping it (XSS) | [`js/vue/unescaped-html.vue`](js/vue/unescaped-html.vue) |  |
| A Vue page prints a variable as HTML without escaping it (XSS) (Nuxt) | [`js/vue/unescaped-html.nuxt.vue`](js/vue/unescaped-html.nuxt.vue) |  |
| A visitor may be able to change a MongoDB filter (NoSQL injection) | [`js/node/database-filter-from-request.js`](js/node/database-filter-from-request.js) |  |
| A visitor may be able to choose which file Node.js opens | [`js/node/file-path-from-request.js`](js/node/file-path-from-request.js) |  |
| A visitor may choose which address Node.js opens (SSRF) | [`js/node/address-from-request.js`](js/node/address-from-request.js) |  |
| An Angular app switches the protection against foreign HTML off (XSS) | [`js/angular/unescaped-html.component.ts`](js/angular/unescaped-html.component.ts) |  |
| An Express redirect goes to an address from the request | [`js/node/redirect-from-request.js`](js/node/redirect-from-request.js) |  |
| An Express redirect goes to an address from the request (Fastify) | [`js/node/redirect-from-request.fastify.js`](js/node/redirect-from-request.fastify.js) |  |
| Every website may use this API in the visitor's name | [`js/node/cors-allows-every-website.js`](js/node/cors-allows-every-website.js) |  |
| JavaScript makes a password or token with Math.random | [`js/predictable-token.js`](js/predictable-token.js) |  |
| JavaScript puts a variable into the page as HTML (XSS) | [`js/unescaped-html.js`](js/unescaped-html.js) |  |
| Node.js doesn't check who it is talking to | [`js/node/tls-check-off.js`](js/node/tls-check-off.js) | Fix it |
| Node.js reads a login token without checking its signature | [`js/node/login-token-not-checked.js`](js/node/login-token-not-checked.js) |  |
| Scripts in the browser can read this cookie | [`js/node/cookie-readable-by-scripts.js`](js/node/cookie-readable-by-scripts.js) |  |
| Text is run as JavaScript code | [`js/node/eval.js`](js/node/eval.js) |  |
| The React Native app saves a login token without encryption | [`js/react-native/token-not-encrypted.jsx`](js/react-native/token-not-encrypted.jsx) |  |

## Kotlin and Android

| Check | File | |
| --- | --- | --- |
| A Kotlin variable is put directly into an SQL query | [`kotlin/sql-injection.kt`](kotlin/sql-injection.kt) |  |
| A Kotlin variable is put directly into an SQL query (Ktor) | [`kotlin/sql-injection.ktor.kt`](kotlin/sql-injection.ktor.kt) |  |
| The Android app may send data without encryption | [`kotlin/android/unencrypted-traffic/AndroidManifest.xml`](kotlin/android/unencrypted-traffic/AndroidManifest.xml) |  |

## Kubernetes

| Check | File | |
| --- | --- | --- |
| A Kubernetes container has full control over its computer | [`kubernetes/privileged-container.yaml`](kubernetes/privileged-container.yaml) |  |

## MongoDB

| Check | File | |
| --- | --- | --- |
| The app doesn't check who its MongoDB server is | [`mongodb/tls-check-off.js`](mongodb/tls-check-off.js) | Fix it |

## MySQL

| Check | File | |
| --- | --- | --- |
| The MySQL server in Docker has no root password | [`mysql/empty-root-password/docker-compose.yml`](mysql/empty-root-password/docker-compose.yml) |  |

## PHP and Laravel

| Check | File | |
| --- | --- | --- |
| A Blade page prints a variable without escaping it (XSS) | [`php/laravel/unescaped-output.blade.php`](php/laravel/unescaped-output.blade.php) |  |
| A PHP page prints a visitor's input without escaping it (XSS) | [`php/unescaped-output.php`](php/unescaped-output.php) |  |
| A PHP variable is put into a system command | [`php/shell-command.php`](php/shell-command.php) |  |
| A PHP variable is put into a system command (Symfony) | [`php/shell-command.symfony.php`](php/shell-command.symfony.php) |  |
| A variable is put directly into an SQL query | [`php/sql-injection.php`](php/sql-injection.php) |  |
| A variable is put directly into an SQL query (Laravel) | [`php/sql-injection.laravel.php`](php/sql-injection.laravel.php) |  |
| A variable is put directly into an SQL query (WordPress) | [`php/sql-injection.wordpress.php`](php/sql-injection.wordpress.php) |  |
| Debug mode is on in the settings for the public website | [`php/laravel/debug-mode-in-production/.env.production`](php/laravel/debug-mode-in-production/.env.production) | Fix it |
| Laravel's debug mode is switched on in the code | [`php/laravel/debug-mode-on/config/app.php`](php/laravel/debug-mode-on/config/app.php) | Fix it |
| PHP doesn't check who it is talking to | [`php/tls-check-off.php`](php/tls-check-off.php) | Fix it |
| PHP saves an uploaded file under the name from the visitor | [`php/upload-keeps-name.php`](php/upload-keeps-name.php) |  |
| PHP saves passwords with md5 or sha1 | [`php/password-with-md5.php`](php/password-with-md5.php) |  |
| PHP sends people to an address from the request | [`php/redirect-from-request.php`](php/redirect-from-request.php) |  |
| PHP turns input from a visitor into objects | [`php/unserialize-input.php`](php/unserialize-input.php) |  |
| The visitor chooses which PHP file is loaded | [`php/file-from-input.php`](php/file-from-input.php) |  |
| Visitors may be able to set every field of a model | [`php/laravel/mass-assignment.php`](php/laravel/mass-assignment.php) |  |

## Passwords and keys

| Check | File | |
| --- | --- | --- |
| A GitHub token is in the code | [`secrets/github-token.sh`](secrets/github-token.sh) |  |
| A key for OpenAI or Anthropic is in the code | [`secrets/ai-service-key.sh`](secrets/ai-service-key.sh) |  |
| A password is written in the code | [`secrets/password-in-code.js`](secrets/password-in-code.js) |  |
| A password or key is written in a settings file | [`secrets/password-in-settings.properties`](secrets/password-in-settings.properties) |  |
| A password is written into a Docker image | [`secrets/password-in-dockerfile/Dockerfile`](secrets/password-in-dockerfile/Dockerfile) |  |
| A private key is in the project | [`secrets/private-key.json`](secrets/private-key.json) |  |
| A secret Stripe key is in the code | [`secrets/stripe-live-key.php`](secrets/stripe-live-key.php) |  |
| A secret key is written in the code | [`secrets/key-in-code.py`](secrets/key-in-code.py) |  |
| An AWS access key is in the code | [`secrets/aws-access-key.js`](secrets/aws-access-key.js) |  |
| An AWS access key is in a Terraform file | [`secrets/aws-access-key.tf`](secrets/aws-access-key.tf) |  |
| Git doesn't ignore a settings file with secrets | [`secrets/settings-file-in-git/.env`](secrets/settings-file-in-git/.env) |  |
| The address of a database contains its password | [`secrets/password-in-address.js`](secrets/password-in-address.js) |  |
| The secret for login tokens is written in the code | [`secrets/login-token-secret.js`](secrets/login-token-secret.js) |  |

## PostgreSQL

| Check | File | |
| --- | --- | --- |
| PostgreSQL lets everybody in without a password | [`postgres/login-without-password/pg_hba.conf`](postgres/login-without-password/pg_hba.conf) |  |
| Row-level security is switched off for a table (Supabase) | [`postgres/row-level-security-off.sql`](postgres/row-level-security-off.sql) |  |

## Python, Flask and Django

| Check | File | |
| --- | --- | --- |
| A Django view accepts forms sent from other websites | [`python/django/csrf-exempt.py`](python/django/csrf-exempt.py) |  |
| A Python page prints a variable without escaping it (XSS) | [`python/unescaped-output.py`](python/unescaped-output.py) |  |
| A Python variable is put directly into an SQL query | [`python/sql-injection.py`](python/sql-injection.py) |  |
| A Python variable is put directly into an SQL query (Django) | [`python/sql-injection.django.py`](python/sql-injection.django.py) |  |
| A Python variable is put directly into an SQL query (FastAPI) | [`python/sql-injection.fastapi.py`](python/sql-injection.fastapi.py) |  |
| A Python variable is put into a system command | [`python/shell-command.py`](python/shell-command.py) |  |
| A Python variable is put into a system command (FastAPI) | [`python/shell-command.fastapi.py`](python/shell-command.fastapi.py) |  |
| Django's debug mode is switched on in the code | [`python/django/debug-mode-on/settings.py`](python/django/debug-mode-on/settings.py) |  |
| Flask's debug mode is switched on in the code | [`python/flask-debug-mode-on.py`](python/flask-debug-mode-on.py) | Fix it |
| Python doesn't check who it is talking to | [`python/tls-check-off.py`](python/tls-check-off.py) | Fix it |
| Python doesn't check who it is talking to (httpx) | [`python/tls-check-off.httpx.py`](python/tls-check-off.httpx.py) | Fix it |
| Python loads YAML in a way that can run code | [`python/unsafe-yaml-load.py`](python/unsafe-yaml-load.py) | Fix it |
| Python loads data from a visitor with pickle | [`python/pickle-from-input.py`](python/pickle-from-input.py) |  |
| Python reads a login token without checking its signature | [`python/jwt-not-verified.py`](python/jwt-not-verified.py) |  |
| Python saves passwords with md5 or sha1 | [`python/weak-password-hash.py`](python/weak-password-hash.py) |  |
| Text is run as Python code | [`python/eval.py`](python/eval.py) |  |
| Text is run as Python code (Django) | [`python/eval.django.py`](python/eval.django.py) |  |

## Redis

| Check | File | |
| --- | --- | --- |
| The Redis server accepts everybody | [`redis/open-to-the-network/redis.conf`](redis/open-to-the-network/redis.conf) |  |

## Ruby and Rails

| Check | File | |
| --- | --- | --- |
| A Ruby variable is put directly into an SQL query | [`ruby/rails/sql-injection.rb`](ruby/rails/sql-injection.rb) |  |
| A Ruby variable is put into a system command | [`ruby/shell-command.rb`](ruby/shell-command.rb) |  |
| A Ruby variable is put into a system command (Rails) | [`ruby/shell-command.rails.rb`](ruby/shell-command.rails.rb) |  |

## Rust and Tauri

| Check | File | |
| --- | --- | --- |
| A Rust variable is put directly into an SQL query | [`rust/sql-injection.rs`](rust/sql-injection.rs) |  |
| A Rust variable is put directly into an SQL query (Diesel) | [`rust/sql-injection.diesel.rs`](rust/sql-injection.diesel.rs) |  |
| Every website may use this Rust API from a browser | [`rust/cors-allows-every-website.rs`](rust/cors-allows-every-website.rs) |  |
| Rust code skips a safety check | [`rust/unchecked-access.rs`](rust/unchecked-access.rs) |  |
| A Rust variable is put directly into an SQL query (rusqlite) | [`rust/sql-injection.rusqlite.rs`](rust/sql-injection.rusqlite.rs) |  |
| Rust doesn't check who it is talking to | [`rust/tls-check-off.rs`](rust/tls-check-off.rs) | Fix it |
| Rust runs a command through a shell | [`rust/shell-command.rs`](rust/shell-command.rs) |  |
| Rust saves passwords with md5 or sha1 | [`rust/password-with-md5.rs`](rust/password-with-md5.rs) |  |
| Tauri app doesn't limit which scripts can run | [`rust/tauri/no-content-security-policy/tauri.conf.json`](rust/tauri/no-content-security-policy/tauri.conf.json) |  |

## Swift

| Check | File | |
| --- | --- | --- |
| A Swift variable is put directly into an SQL query | [`swift/sql-injection.swift`](swift/sql-injection.swift) |  |
| The iPhone app saves a login token without encryption | [`swift/token-not-encrypted.swift`](swift/token-not-encrypted.swift) |  |

