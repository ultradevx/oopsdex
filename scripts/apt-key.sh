#!/usr/bin/env bash
# Makes the key that signs our list for apt, see scripts/apt.sh. Only the owner of Oopsdex needs it, and only once: with
# another key, everybody who has the list must add it again. So keep a copy in a password manager.
# It works in Git Bash on Windows, on macOS and on Linux.
# Usage: scripts/apt-key.sh [<new file>]
set -euo pipefail

file=${1:-$HOME/oopsdex-apt-key.txt}
[ ! -e "$file" ] || { echo "$file is there already." >&2; exit 1; }
command -v gpg > /dev/null || { echo "This needs gpg. Git Bash on Windows has it." >&2; exit 1; }
work=$(mktemp -d)
trap 'gpgconf --homedir "$work" --kill all 2> /dev/null || true; rm -rf "$work"' EXIT
chmod 700 "$work"
gpg=(gpg --homedir "$work" --batch --quiet --no-tty --pinentry-mode loopback --passphrase "")
"${gpg[@]}" --quick-generate-key "Oopsdex packages" ed25519 sign never
(umask 077 && "${gpg[@]}" --armor --export-secret-keys > "$file")
echo "The key is in $file. Nobody else may see it."
echo
echo "1. Open https://github.com/ultradevx/oopsdex/settings/secrets/actions/new"
echo "2. Name: APT_SIGNING_KEY"
echo "3. Secret: everything in that file, with the lines BEGIN and END"
echo "4. Keep a copy in your password manager, and delete the file."
