entry=php/laravel/vite-manifest-not-found

cause() {
  # A new project loads a font from the internet. This test doesn't need it.
  perl -0pi -e 's/^\s*fonts: \[.*?^\s*\],\n//ms; s/^import .*fonts.*\n//m' vite.config.js
  echo "<html><head>@vite('resources/js/app.js')</head><body>Shop</body></html>" > resources/views/welcome.blade.php
  echo 'console.log("Welcome to the shop");' > resources/js/app.js
}

try() {
  visit /
}

works() {
  # The browser gets the script of the page, from PHP or from Vite's own server (Node.js).
  visit /
  script=$(grep -o 'src="[^"]*app[^"]*js"' page.html | cut -d'"' -f2)
  echo "$script"
  curl -fsS "$script" | shows 'Welcome to the shop'
}

fix_1_3() {
  npm install
  npm run build
}

fix_1_2() {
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
}
