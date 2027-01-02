#!/usr/bin/env bash
# Makes the files of the website and the README out of the videos of make.sh. Usage: encode.sh <folder with the videos>
set -euo pipefail
repo=$(cd "$(dirname "$0")/../.." && pwd); raw=$(cd "$1" && pwd); site="$repo/website/static/demos"
work=$(mktemp -d); trap 'rm -r "$work"' EXIT
# The Mac only saves a picture when something changes. So the last one stays 2.5 seconds longer.
still="fps=15,tpad=stop_mode=clone:stop_duration=2.5,format=rgb24"
# How far a pixel is from the edge of the window, with its round corners. Outside, it is more than 0.
edge="(hypot(max(0,abs(X-755.5)-725),max(0,abs(Y-693.5)-663))+min(0,max(abs(X-755.5)-725,abs(Y-693.5)-663))-31)"
for look in light dark; do
  # Outside is the color of the page, because the window has a small shadow there. The light window gets a thin line around it.
  page="255 255 255"; line="201 203 211 255"; gif=oopsdex # the page on npm shows it too, so its name stays
  [ $look = dark ] && page="15 17 24" && line="0 0 0 0" && gif=oopsdex-dark
  read -r r g b <<< "$page"; read -r lr lg lb la <<< "$line"
  ffmpeg -v error -y -f lavfi -i "color=black:s=1512x1388,format=rgba,geq=r='if(gt($edge,0),$r,$lr)':g='if(gt($edge,0),$g,$lg)':b='if(gt($edge,0),$b,$lb)':a='if(gt($edge,0),255,if(gt($edge,-2.5),$la,0))'" -frames:v 1 "$work/$look.png"
  for name in check start run follow; do
    ffmpeg -v error -y -i "$raw/$name-$look.mp4" -i "$work/$look.png" -filter_complex "[0]$still[v];[v][1]overlay,format=yuv420p" \
      -c:v libx264 -crf 23 -preset slow -tune animation -movflags +faststart "$site/$name-$look.mp4" &
  done; wait
  for name in check start run follow; do # the picture before the video starts: its end, with the answer
    ffmpeg -v error -y -sseof -0.3 -i "$site/$name-$look.mp4" -frames:v 1 -vf "scale=1008:-2" -q:v 4 "$site/$name-$look.jpg"
  done
  # The README shows all four, one after the other. It only keeps the pictures where something changes, so the file stays small.
  ffmpeg -v error -y -i "$raw/check-$look.mp4" -i "$raw/start-$look.mp4" -i "$raw/run-$look.mp4" -i "$raw/follow-$look.mp4" -i "$work/$look.png" -filter_complex \
    "[0]$still[a];[1]$still[b];[2]$still[c];[3]$still[d];[a][b][c][d]concat=n=4[v];[v][4]overlay,scale=1260:-1:flags=lanczos,mpdecimate=max=0,split[x][y];[x]palettegen=max_colors=64:stats_mode=full[p];[y][p]paletteuse=dither=none:diff_mode=rectangle" \
    -fps_mode vfr -loop 0 "$repo/docs/demos/$gif.gif"
done
ls -l "$repo/docs/demos" "$site"
