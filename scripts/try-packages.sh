#!/usr/bin/env bash
# Installs the packages of scripts/build-packages.sh in a new Ubuntu, Debian and Fedora, and
# tries the program and the Tab key there. It needs Docker, and only takes the packages for this
# computer.
# Usage: scripts/try-packages.sh v0.1.0
set -euo pipefail

version=${1:?give the version, like v0.1.0}
cd "$(dirname "$0")/../dist"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
chmod 755 "$work"

cat > "$work/try.sh" <<'END'
set -eu
system=$(. /etc/os-release; echo "$PRETTY_NAME")
trap '[ $? = 0 ] || echo "::error::It fails in $system."' EXIT
[ "$(oopsdex version)" = "oopsdex $VERSION" ]
[ "$(readlink -f "$(command -v oopsdex)")" = /usr/bin/oopsdex ] # in Fedora, /usr/sbin is a link to it
[ "$(stat -c '%U %a' /usr/bin/oopsdex)" = "root 755" ]
echo "npm error code ERESOLVE" | oopsdex explain | grep Fix:

# What the Tab key does after "oopsdex che" and "oopsdex check --js" in each shell
cat > /tmp/bash.sh <<'BASH'
. /usr/share/bash-completion/bash_completion
_comp_load oopsdex 2>/dev/null || __load_completion oopsdex
complete -p oopsdex | grep _oopsdex
COMP_WORDS=(oopsdex check --js) COMP_CWORD=2
_oopsdex
[ "${COMPREPLY[*]}" = --json ]
BASH
bash /tmp/bash.sh
[ "$(fish -c 'complete -C "oopsdex che"')" = check ]
# zsh only completes in a terminal, so this types into one.
cat > /tmp/zsh.sh <<'ZSH'
zmodload zsh/zpty
zpty shell zsh -f -i
zpty -w shell 'autoload -Uz compinit && compinit -u; PS1="ready> "'
zpty -r -m shell text '*ready> *'
zpty -w -n shell $'oopsdex check --js\t'
zpty -r -m shell text '*--json*' && print "zsh completes --json"
ZSH
timeout 20 zsh -f /tmp/zsh.sh | grep "zsh completes"
echo "It works in $system."
END

run() { docker run --rm --volume "$PWD:/dist:ro" --volume "$work:/work:ro" --env VERSION="$version" --env DEBIAN_FRONTEND=noninteractive "$@"; }
deb=oopsdex_${version#v}_$(go env GOARCH).deb
rpm=oopsdex-${version#v}-1.$(uname -m).rpm

pids=()
for system in ubuntu:latest debian:oldstable; do
  run "$system" sh -ec "apt-get -qq update; apt-get -qq install -y bash-completion fish zsh /dist/$deb >/dev/null 2>&1
    sh /work/try.sh; dpkg -i /dist/$deb >/dev/null; apt-get -qq purge -y oopsdex >/dev/null; [ ! -e /usr/bin/oopsdex ]; [ ! -e /usr/share/oopsdex ]" &
  pids+=($!)
done
run fedora:latest sh -ec "dnf -q install -y bash-completion fish zsh /dist/$rpm >/dev/null 2>&1
  sh /work/try.sh; dnf -q reinstall -y /dist/$rpm >/dev/null 2>&1; dnf -q remove -y oopsdex >/dev/null; [ ! -e /usr/bin/oopsdex ]; [ ! -e /usr/share/oopsdex ]" &
pids+=($!)
for pid in "${pids[@]}"; do wait "$pid"; done
