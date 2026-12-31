# The newest Next.js in a JavaScript project, set up by hand as the official docs show it, and Chrome
# for the cases that click on something. They need Google Chrome or Chromium on this computer.
export NEXT_TELEMETRY_DISABLED=1
# On GitHub, Next.js also warns that no build cache was saved. This is not about the app, so it
# must not see that it runs there.
unset CI GITHUB_ACTIONS CONTINUOUS_INTEGRATION BUILD_NUMBER RUN_ID

setup() {
  new_app latest
  # The browser isn't a part of the project, so it has its own folder.
  mkdir -p "$BROWSER"
  npm install --prefix "$BROWSER" playwright-core
}
BROWSER=$WORK/$LAB/browser

# For the silent changes: a project with Next.js 15.
setup_old() { new_app 15; }

new_app() {
  npm init -y
  npm pkg delete type # newer versions of npm write "commonjs", but a real Next.js project has no type
  npm pkg set scripts.build="next build" scripts.start="next start"
  npm install "next@$1" react@latest react-dom@latest
  mkdir app public
  write app/layout.js <<'JS'
  export default function Layout({ children }) {
    return <html lang="en"><body>{children}</body></html>
  }
JS
}

# update installs the new version. The official tool changes some of the code too. The guide says to
# run both of its parts. Without --skip-adoption, it also switches on new features that nobody asked for.
update() {
  if [ "$KIND" = synced ]; then
    npx --yes @next/codemod@latest upgrade latest --yes --skip-adoption
    npx --yes @next/codemod@latest next-async-request-api . --force
  else
    npm install next@latest react@latest react-dom@latest
  fi
}

# new_config has nothing to do, because the official tool already changed the settings.
new_config() { :; }

# no_error succeeds if the build and the server showed no error and no warning.
no_error() { ! cat build.log server.log 2>/dev/null | grep -iE 'error|warn|invalid|deprecated|⨯|⚠'; }

versions() {
  jq -r '"Next.js \(.version)"' node_modules/next/package.json
  node --version | sed 's/^v/Node.js /'
  if [ -d node_modules/eslint ]; then jq -r '"ESLint \(.version)"' node_modules/eslint/package.json; fi
}

chrome() { command -v google-chrome || command -v chromium || command -v chromium-browser; }

# start builds the app and starts it, as on a real server.
start() {
  rm -rf .next
  npm run build >build.log 2>&1 || { cat build.log; return 1; }
  serve npx next start -p "$PORT"
}

# heading <path> prints the text of the <h1> on a page, without the comments of React.
heading() { page "$1" | grep -oE '<h1>.*</h1>' | sed 's/<[^>]*>//g'; }

# photo writes a picture of 1200 × 800 pixels to a file.
photo() {
  node - "$1" <<'JS'
  const sharp = require('sharp')
  const [width, height] = [1200, 800]
  const pixels = Buffer.from({ length: width * height * 3 }, (_, i) => (i * 7 + Math.floor(i / 3600)) % 256)
  sharp(pixels, { raw: { width, height, channels: 3 } }).jpeg({ quality: 100 }).toFile(process.argv[2])
JS
}
