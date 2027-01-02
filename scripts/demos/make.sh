#!/usr/bin/env bash
# Records the demos in the real Terminal of a Mac, light and dark, and makes the files of the website and the README.
# Usage: make.sh [folder]. With a folder, it only records, and puts the videos there. See README.md.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd); repo=$(cd "$here/../.." && pwd); shop=~/shop
[ "$(uname)" = Darwin ] || { echo "This needs a Mac. Without one, start the workflow demos on GitHub."; exit 1; }
[ ! -e "$shop" ] || { echo "There is already a folder $shop. The demo makes its own, so move yours first."; exit 1; }
work=$(mktemp -d); trap 'rm -r "$work" "$shop"' EXIT
out="$work/videos"; [ $# -eq 0 ] || out=$1
mkdir -p "$out" "$work/bin" "$work/zsh" "$shop/src" "$shop/scripts" "$shop/storage/logs"; out=$(cd "$out" && pwd)

version=${VERSION:-$(git -C "$repo" describe --tags --abbrev=0)}
(cd "$repo" && go build -ldflags "-X main.version=$version" -o "$work/bin/oopsdex" .)
echo "PROMPT='%B%1~%b %# '; unsetopt PROMPT_SP; HISTFILE=" > "$work/zsh/.zshrc"
echo '{ "name": "shop", "version": "1.0.0", "private": true, "scripts": { "build": "node scripts/build.js" }, "dependencies": { "vue": "^3.5.0" } }' > "$shop/package.json"
printf 'const esbuild = require("esbuild");\n\nesbuild.buildSync({ entryPoints: ["src/app.js"], bundle: true, outdir: "dist" });\n' > "$shop/scripts/build.js"
cat > "$shop/src/orders.js" <<'S'
import express from 'express';
const app = express();

app.get('/orders', async (req, res) => {
  const rows = await db.query("SELECT * FROM orders WHERE user_id=" + req.query.user);
  res.json(rows);
});
S
cat > "$shop/src/pay.js" <<'S'
const https = require('https');
const agent = new https.Agent({ rejectUnauthorized: false });
S
git init -q "$shop"

for tool in profile look record; do swiftc -O "$here/$tool.swift" -o "$work/$tool"; done
cat > "$work/play" <<S
#!/bin/bash
export DEMO_PATH="$work/bin:$PATH" DEMO_ZSH="$work/zsh"
exec "$(command -v python3)" "$here/play.py" "\$(cat "$work/scene")" "$work/done"
S
chmod +x "$work/play"
"$work/profile" "$work" "$work/play"
defaults write com.apple.Terminal AppleShowScrollBars -string WhenScrolling
for look in light dark; do
  "$work/look" $look; sleep 2
  for scene in check start run follow; do
    killall Terminal 2> /dev/null || true; sleep 1.5
    rm -f "$work"/done*; echo $scene > "$work/scene"
    open -a Terminal "$work/Oopsdex $look.terminal"
    "$work/record" "$out/$scene-$look.mp4" "$work/done" $look
  done
done
killall Terminal || true
[ $# -gt 0 ] || "$here/encode.sh" "$out"
