#!/usr/bin/env bash
# Proves on Linux what the app says about the internet: with updates turned off, it opens no connection, and with updates on,
# it only talks to GitHub. Linux writes down every connection that the app and its window try to open.
# It needs strace, a screen (xvfb-run) and the internet. Usage: app/build/try-private.sh <program>
# With GH_TOKEN, GitHub doesn't refuse the question for its addresses when many others ask from the same network.
set -euo pipefail

program=${1:?give the program}
token=${GH_TOKEN:-}
unset GH_TOKEN # the app must run like on the computer of somebody, without it
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# look <settings> writes the connections of a run with a window. The first question for a new version comes after a minute.
look() {
  export HOME="$work/home-$2"
  export XDG_CONFIG_HOME="$HOME/.config" XDG_CACHE_HOME="$HOME/.cache" XDG_DATA_HOME="$HOME/.local/share"
  mkdir -p "$XDG_CONFIG_HOME/oopsdex" "$HOME/Downloads"
  echo "$1" > "$XDG_CONFIG_HOME/oopsdex/app.json"
  strace -f -qq -e trace=connect -o "$work/trace" "$program" --window > "$work/says" 2>&1 & pid=$!
  sleep 45
  echo "#!/bin/sh" > "$HOME/Downloads/new.sh" # it also looks at a new download in this time
  sleep 45
  kill -0 $pid || { cat "$work/says"; echo "It doesn't run, so this proves nothing."; exit 1; }
  pgrep -f WebKitWebProcess > /dev/null || { echo "It has no window, so this proves nothing."; exit 1; }
  "$program" --quit
  wait $pid || true
  # Without 127.0.0.1 and ::1, which are this computer. Port 53 is the question for the address of a name.
  sed -nE 's/.*htons\(([0-9]+)\).*(inet_addr\(|inet_pton\(AF_INET6, )"([^"]+)".*/\3 \1/p' "$work/trace" | sed -E '/^(127\.|::1 )/d' | sort -u > "$work/$2"
  cp "$XDG_CONFIG_HOME/oopsdex/app.json" "$work/$2.json"
}

look '{"asked": true, "told": true, "updates": {"off": true}}' off
if grep -q AF_INET "$work/trace"; then
  echo "It fails: updates are off, but it opened a connection:"
  grep AF_INET "$work/trace" | head
  exit 1
fi
echo "ok: with updates off, there is no connection"

look '{"asked": true, "told": true}' on
cat "$work/on"
grep -q '"newest": *"v' "$work/on.json" || { cat "$work/on.json"; echo "It fails: it doesn't know the newest version, so this proves nothing."; exit 1; }
curl -fsS --retry 3 ${token:+-H "Authorization: Bearer $token"} https://api.github.com/meta > "$work/meta.json"
python3 - "$work/meta.json" "$work/on" <<'PY'
import ipaddress, json, sys
github = [ipaddress.ip_network(n) for n in json.load(open(sys.argv[1]))["web"]]
seen = [line.split() for line in open(sys.argv[2])]
outside = [a for a, port in seen if port != "53" and not any(ipaddress.ip_address(a) in n for n in github)]
if outside or not any(port == "443" for _, port in seen):
    sys.exit(f"It fails: these aren't GitHub: {outside}")
PY
echo "ok: with updates on, it only talks to GitHub"
