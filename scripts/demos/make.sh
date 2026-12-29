#!/usr/bin/env bash
# Makes the demos: one GIF with all of them for the README, docs/demos/oopsdex.gif, and a
# video of each one for the website, in website/static/demos/. Run it again when the output of Oopsdex changes. See README.md.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$here/../.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

version=$(git -C "$repo" describe --tags --abbrev=0)
(cd "$repo" && go build -ldflags "-X main.version=$version" -o "$work/oopsdex" .)
npm install --silent --no-audit --no-fund --prefix "$work" @xterm/xterm@6.0.0 @xterm/addon-unicode11@0.9.0 @xterm/addon-webgl@0.19.0
mkdir "$work/run" "$work/frames"
python3 "$here/record.py" "$work/oopsdex" "$work/run"
node "$here/shoot.js" "$work/run/scenes.json" "$work/frames" "$work/node_modules"

for name in start run follow check; do
  frames="$work/frames/$name/%04d.png"
  ffmpeg -v error -y -framerate 15 -i "$frames" -c:v libx264 -pix_fmt yuv420p -crf 24 -preset slow \
    -movflags +faststart -vf "pad=ceil(iw/2)*2:ceil(ih/2)*2" "$repo/website/static/demos/$name.mp4"
  # The picture that the website shows before the video starts, or instead of it.
  last=$(ls "$work/frames/$name" | sed -n "$(( $(ls "$work/frames/$name" | wc -l) * 3 / 4 ))p")
  ffmpeg -v error -y -i "$work/frames/$name/$last" -vf "scale=iw/2:-1" -q:v 4 "$repo/website/static/demos/$name.jpg"
done
ffmpeg -v error -y -framerate 15 -i "$work/frames/tour/%04d.png" -loop 0 \
  -vf "split[a][b];[a]palettegen=max_colors=128:stats_mode=diff[p];[b][p]paletteuse=dither=none:diff_mode=rectangle" \
  "$repo/docs/demos/oopsdex.gif"
ls -l "$repo/docs/demos" "$repo/website/static/demos"
