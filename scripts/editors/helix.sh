#!/usr/bin/env bash
# Opens a file with a problem in Helix, in a terminal of tmux, and adds oopsdex:ignore.
. "$(dirname "$0")/project.sh"

mkdir "$XDG_CONFIG_HOME/helix"
settings toml > "$XDG_CONFIG_HOME/helix/languages.toml"
hx --version
trap 'tmux kill-server 2> /dev/null || true' EXIT # it can be gone already, when Helix has closed
tmux new-session -d -x 150 -y 40 "hx app.js"

# shows waits until a text is on the screen.
shows() {
  for _ in {1..100}; do
    if tmux capture-pane -p | grep -qF "$1"; then return; fi
    sleep 0.1
  done
  echo "\"$1\" isn't on the screen:"
  tmux capture-pane -p
  exit 1
}
shows "SELECT"
tmux send-keys j
shows "put directly into an SQL query"
tmux send-keys Space a
shows "This is fine: add oopsdex:ignore"
tmux send-keys Enter
shows "; // oopsdex:ignore"
tmux capture-pane -p | head -5
tmux send-keys :wq Enter
for _ in {1..50}; do
  if grep -q '; // oopsdex:ignore$' app.js; then echo "Helix: ok"; exit; fi
  sleep 0.1
done
cat app.js
exit 1
