#!/usr/bin/env bash
# Gets an editor for lsp.yml, and prints the folder of its program.
# Usage: scripts/editors/get.sh neovim|helix|emacs <folder>
set -euo pipefail

mkdir -p "$2"
case $1 in
  neovim)
    gh release download stable --repo neovim/neovim --pattern nvim-linux-x86_64.tar.gz --dir "$2"
    tar -xzf "$2"/nvim-linux-x86_64.tar.gz -C "$2"
    echo "$2/nvim-linux-x86_64/bin"
    ;;
  helix)
    gh release download --repo helix-editor/helix --pattern '*-x86_64-linux.tar.xz' --dir "$2"
    tar -xJf "$2"/helix-*.tar.xz -C "$2" --strip-components=1
    echo "$2"
    ;;
  emacs)
    { sudo apt-get update && sudo apt-get install --yes --no-install-recommends emacs-nox; } > /dev/null
    ;;
esac
