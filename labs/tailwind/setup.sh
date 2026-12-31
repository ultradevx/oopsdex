# The newest Tailwind CSS with its command line tool, as the official docs set it up, and Chrome to
# look at the page. It needs Google Chrome or Chromium on this computer.

setup() {
  npm init -y
  npm install tailwindcss@latest @tailwindcss/cli@latest
  mkdir src
  echo '@import "tailwindcss";' >src/input.css
  # The browser isn't a part of the project, so it has its own folder.
  mkdir -p "$BROWSER"
  npm install --prefix "$BROWSER" playwright-core
}
BROWSER=$WORK/$LAB/browser

# For the silent changes: a project with Tailwind CSS 3, and its config file.
setup_old() {
  npm init -y
  npm install tailwindcss@3
  npx tailwindcss init
  sed -i "s#content: \[\]#content: ['./src/**/*.html']#" tailwind.config.js
  mkdir src
  printf '@tailwind %s;\n' base components utilities >src/input.css
}

# update does what the upgrade guide says, in one of its two ways. By hand, the old config file stays.
# The official upgrade tool moves its settings to the CSS file, and changes classes in the HTML.
update() {
  if [ "$KIND" = synced ]; then
    npx --yes @tailwindcss/upgrade@latest --force
    [ ! -e tailwind.config.js ] || { echo "The upgrade tool didn't move the settings."; return 1; }
  else
    sed -i '/^@tailwind /d' src/input.css
    printf '@import "tailwindcss";\n@config "../tailwind.config.js";\n' | cat - src/input.css >src/new.css
    mv src/new.css src/input.css
  fi
  npm install tailwindcss@latest @tailwindcss/cli@latest
}

# new_config has nothing to do, because the upgrade tool already wrote the settings.
new_config() { ! grep -q @config src/input.css; }

# no_error succeeds if Tailwind CSS showed no error and no warning. look checks the browser.
no_error() { ! grep -iE 'error|warn|invalid|unknown' build.log; }

versions() {
  jq -r '"Tailwind CSS \(.version)"' node_modules/tailwindcss/package.json
  "$(chrome)" --version | grep -oE '[0-9]+(\.[0-9]+)+' | sed 's/^/Chrome /'
}

chrome() { command -v google-chrome || command -v chromium || command -v chromium-browser; }

# add_css adds its input to the end of the CSS file, without the two spaces that indent it in a case.
add_css() { sed 's/^  //' >>src/input.css; }

# build makes src/output.css from src/input.css and the classes in src/index.html.
build() {
  local tool=@tailwindcss/cli
  [ -d node_modules/@tailwindcss/cli ] || tool=tailwindcss
  npx "$tool" -i src/input.css -o src/output.css >build.log 2>&1 || { cat build.log; return 1; }
}

# look [phone] builds the CSS, opens src/index.html in Chrome, and runs the JavaScript from its input.
# See look.cjs for what the code can use.
look() {
  build
  CHROME=$(chrome) NODE_PATH=$BROWSER/node_modules node "$LABS/tailwind/look.cjs" "${1:-computer}"
}
