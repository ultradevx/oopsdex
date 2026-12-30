# Laravel can't find the built CSS and JavaScript

Tested on 2026-12-30 with Laravel 13.50.0, PHP 8.5.4, Node.js 26.15.0, Vite 8.4.6.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# A new project loads a font from the internet. This test doesn't need it.
perl -0pi -e 's/^\s*fonts: \[.*?^\s*\],\n//ms; s/^import .*fonts.*\n//m' vite.config.js
echo "<html><head>@vite('resources/js/app.js')</head><body>Shop</body></html>" > resources/views/welcome.blade.php
echo 'console.log("Welcome to the shop");' > resources/js/app.js
````

## 2. Run the app
````sh
visit /
````

It fails with the real error:
````text
GET /: HTTP 500
[2026-12-30 22:25:10] local.ERROR: Vite manifest not found at: /app/public/build/manifest.json (View: /app/resources/views/welcome.blade.php) {"exception":"[object] (Illuminate\\View\\ViewException(code: 0): Vite manifes
[stacktrace]
#0 /app/vendor/laravel/framework/src/Illuminate/View/Engines/PhpEngine.php(56): Illuminate\\View\\Engines\\CompilerEngine->handleViewException()
#1 /app/vendor/laravel/framework/src/Illuminate/View/Engines/CompilerEngine.php(72): Illuminate\\View\\Engines\\PhpEngine->evaluatePath()
#2 /app/vendor/laravel/framework/src/Illuminate/View/View.php(208): Illuminate\\View\\Engines\\CompilerEngine->get()
````

## 3. What Oopsdex says
````text
❌ Laravel can't find the built CSS and JavaScript
   Vite manifest not found at: /app/public/build/manifest.json (View: /app/resources/views/welcome.blade.php) {"exception":"[object] (Illuminate\\View\\ViewExcepti…
````

## 4. Steps 1 and 3 of the fix

> 1. Install the packages: `npm install`

> 3. On a server, build the files on every deploy: `npm run build`

````sh
npm install
npm run build
````

Ran with Laravel 13.50.0, PHP 8.5.4, Node.js 26.15.0, Vite 8.4.6.
The error is gone:
````text
GET /: HTTP 200
````

## 5. Steps 1 and 2 of the fix

> 1. Install the packages: `npm install`

> 2. While developing, keep this running: `npm run dev`

````sh
npm install
# Laravel's plugin refuses to start this server if it sees the CI variable of GitHub Actions.
LARAVEL_BYPASS_ENV_CHECK=1 npm run dev -- --port $((PORT + 1)) >vite.log 2>&1 &
# It keeps running until the end of the test.
for _ in $(seq 300); do
  if [ -e public/hot ] && lsof -t -iTCP:$((PORT + 1)) -sTCP:LISTEN >"$APP/../vite.pid"; then return; fi
  sleep 0.2
done
cat vite.log
return 1
````

Ran with Laravel 13.50.0, PHP 8.5.4, Node.js 26.15.0, Vite 8.4.6.
The error is gone:
````text
GET /: HTTP 200
````
