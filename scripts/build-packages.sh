#!/usr/bin/env bash
# Puts the Linux programs of a release into .deb and .rpm packages, with the completion for the
# Tab key, and adds them to dist/checksums.txt. Run scripts/build-release.sh before.
# It needs dpkg-deb and rpmbuild, which the Ubuntu runners of GitHub have.
# Usage: scripts/build-packages.sh v0.1.0
set -euo pipefail

version=${1:?give the version, like v0.1.0}
version=${version#v}
cd "$(dirname "$0")/.."
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
umask 022

# The time of the commit instead of now, so everybody gets the same packages with the same tools.
SOURCE_DATE_EPOCH=$(git log -1 --format=%ct)
export SOURCE_DATE_EPOCH
summary="Finds security problems in your code and signs of malware, and explains errors"
website=https://oopsdex.ultradevx.dev

# files <folder> <amd64 or arm64> <deb or rpm> <folder of zsh>: what a package installs
files() {
  local program=dist/oopsdex_linux_$2
  install -D -m 755 "$program" "$1/usr/bin/oopsdex"
  install -D -m 644 LICENSE "$1/usr/share/doc/oopsdex/copyright"
  # "oopsdex update" reads this, see internal/update.
  install -d "$1/usr/share/oopsdex"
  echo "$3" > "$1/usr/share/oopsdex/package"
  mkdir -p "$1/usr/share/bash-completion/completions" "$1/usr/share/fish/vendor_completions.d" "$1$4"
  "$work/oopsdex" completion bash > "$1/usr/share/bash-completion/completions/oopsdex"
  "$work/oopsdex" completion fish > "$1/usr/share/fish/vendor_completions.d/oopsdex.fish"
  # zsh reads the file at the first Tab, as the function _oopsdex. So it must also call it.
  { echo "#compdef oopsdex"; "$work/oopsdex" completion zsh; echo '_oopsdex "$@"'; } > "$1$4/_oopsdex"
}

GOOS='' GOARCH='' CGO_ENABLED=0 go build -o "$work/oopsdex" .

for arch in amd64 arm64; do
  root=$work/deb-$arch
  files "$root" "$arch" deb /usr/share/zsh/vendor-completions
  mkdir "$root/DEBIAN"
  cat > "$root/DEBIAN/control" <<END
Package: oopsdex
Version: $version
Architecture: $arch
Maintainer: The Oopsdex contributors <https://github.com/ultradevx/oopsdex/issues>
Installed-Size: $(du -sk "$root/usr" | cut -f1)
Section: devel
Priority: optional
Homepage: $website
Description: $summary
 It works offline: your code and logs stay on your computer.
END
  # Older versions of Debian can't read zstd, which newer ones use by default.
  dpkg-deb --root-owner-group -Zxz --build "$root" "dist/oopsdex_${version}_$arch.deb"
done

for arch in x86_64 aarch64; do
  root=$work/rpm-$arch
  files "$root" "$([ "$arch" = x86_64 ] && echo amd64 || echo arm64)" rpm /usr/share/zsh/site-functions
  cat > "$work/oopsdex.spec" <<END
Name: oopsdex
Version: $version
Release: 1
Summary: $summary
License: MIT
URL: $website
# The program needs nothing from the system.
AutoReqProv: no

%description
It works offline: your code and logs stay on your computer.

%install
cp -R "$root/usr" "%{buildroot}/usr"

%files
/usr/bin/oopsdex
/usr/share/oopsdex
%doc /usr/share/doc/oopsdex
/usr/share/bash-completion/completions/oopsdex
/usr/share/fish/vendor_completions.d/oopsdex.fish
/usr/share/zsh/site-functions/_oopsdex
END
  # Without the steps that change the program, and readable for every version of rpm.
  rpmbuild --quiet -bb --target "$arch" --define "_topdir $work/rpmbuild" --define "_rpmdir $work/rpms" \
    --define "__os_install_post %{nil}" --define "debug_package %{nil}" --define "_binary_payload w9.gzdio" \
    --define "_build_id_links none" --define "_buildhost oopsdex" \
    --define "use_source_date_epoch_as_buildtime 1" --define "clamp_mtime_to_source_date_epoch 1" "$work/oopsdex.spec"
  mv "$work/rpms/$arch/oopsdex-$version-1.$arch.rpm" dist/
done

cd dist
sha256sum oopsdex_"$version"_*.deb oopsdex-"$version"-1.*.rpm >> checksums.txt
