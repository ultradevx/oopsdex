# For the other scripts here: makes a small project with one problem, and goes into it.
# "settings" prints the settings of an editor from docs/editors.md.
set -euo pipefail

root=$(cd "$(dirname "$0")/../.." && pwd)
settings() { sed -n "/^\`\`\`$1\$/,/^\`\`\`\$/p" "$root/docs/editors.md" | sed '1d;$d'; }

HOME=$(mktemp -d)
export HOME XDG_CONFIG_HOME="$HOME/.config"
mkdir -p "$HOME/app/.git" "$XDG_CONFIG_HOME"
cd "$HOME/app"
printf '%s\n' '// 😀' 'db.query("SELECT * FROM users WHERE id=" + req.query.id);' > app.js
