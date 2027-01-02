#!/usr/bin/env bash
# Builds Oopsdex for Linux: a .deb, an .rpm and an AppImage, in app/dist. They are for the chip of this computer, because
# the window needs the GTK and the WebKit of the system. For ARM, there is no AppImage.
# It needs Go, dpkg-deb, rpmbuild, and libgtk-4-dev and libwebkitgtk-6.0-dev.
# Usage: app/build/linux.sh v0.1.0
set -euo pipefail

version=${1:?give the version, like v0.1.0}
version=${version#v}
arch=$(dpkg --print-architecture) # like amd64 or arm64
machine=$(uname -m)               # the same for .rpm, like x86_64 or aarch64
cd "$(dirname "$0")/.."
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
umask 022
mkdir -p dist
after=$(build/after.sh "$version")

SOURCE_DATE_EPOCH=$(git log -1 --format=%ct)
export SOURCE_DATE_EPOCH
summary="Shows what is new on your computer"
text="It looks for malware together with your antivirus program, and tells you when a
 program starts by itself, or talks to the internet from an unusual place. It never
 moves or deletes a file without your click, and sends nothing about you."
website=https://oopsdex.com

go build -tags production -trimpath -ldflags "-s -w -X main.version=$version -X main.after=$after" -o "$work/oopsdex-app" .

# files <folder>: what a package installs
files() {
  install -D -m 755 "$work/oopsdex-app" "$1/usr/bin/oopsdex-app"
  install -D -m 644 build/linux/dev.ultradevx.oopsdex.desktop "$1/usr/share/applications/dev.ultradevx.oopsdex.desktop"
  install -D -m 644 build/icon.png "$1/usr/share/icons/hicolor/512x512/apps/oopsdex-app.png"
  install -D -m 644 ../docs/logo.svg "$1/usr/share/icons/hicolor/scalable/apps/oopsdex-app.svg"
  install -D -m 644 ../LICENSE "$1/usr/share/doc/oopsdex-app/copyright"
}

# ---- .deb ----
root=$work/deb
files "$root"
mkdir "$root/DEBIAN"
install -m 755 build/linux/after-install.sh "$root/DEBIAN/postinst"
install -m 755 build/linux/after-remove.sh "$root/DEBIAN/postrm"
install -D -m 644 build/linux/apparmor "$root/usr/share/oopsdex-app/apparmor"
cat > "$root/DEBIAN/control" <<END
Package: oopsdex-app
Version: $version
Architecture: $arch
Maintainer: The Oopsdex contributors <https://github.com/ultradevx/oopsdex/issues>
Installed-Size: $(du -sk "$root/usr" | cut -f1)
Depends: libc6 (>= 2.34), libgtk-4-1, libwebkitgtk-6.0-4
Section: utils
Priority: optional
Homepage: $website
Description: $summary
 $text
END
dpkg-deb --root-owner-group -Zxz --build "$root" "dist/oopsdex-app_${version}_$arch.deb"

# ---- .rpm ----
root=$work/rpm
files "$root"
# rpmbuild finds the libraries that the program needs by itself, so the package works in each
# system that has them, no matter how they are called there.
cat > "$work/oopsdex-app.spec" <<END
Name: oopsdex-app
Version: $version
Release: 1
Summary: $summary
License: MIT
URL: $website

%description
$(sed 's/^ //' <<< "$text")

%install
cp -R "$root/usr" "%{buildroot}/usr"

%postun
$(sed 1d build/linux/after-remove.sh)

%files
/usr/bin/oopsdex-app
/usr/share/applications/dev.ultradevx.oopsdex.desktop
/usr/share/icons/hicolor/*/apps/oopsdex-app.*
%doc /usr/share/doc/oopsdex-app
END
rpmbuild --quiet -bb --target "$machine" --define "_topdir $work/rpmbuild" --define "_rpmdir $work/rpms" \
  --define "__os_install_post %{nil}" --define "debug_package %{nil}" --define "_binary_payload w9.gzdio" \
  --define "_build_id_links none" --define "_buildhost oopsdex" \
  --define "use_source_date_epoch_as_buildtime 1" --define "clamp_mtime_to_source_date_epoch 1" "$work/oopsdex-app.spec"
mv "$work/rpms/$machine/oopsdex-app-$version-1.$machine.rpm" dist/

if [ "$machine" != x86_64 ]; then
  ls -l dist
  exit
fi

# ---- AppImage ----
# It has GTK and WebKit inside, so it is much larger. Wails knows which files they need. The two tools
# are fixed versions, and only used if they are exactly the files that somebody tried.
get() { # get <address> <sha256> <file>
  curl -sfL --retry 3 -o "$3" "$1"
  echo "$2  $3" | sha256sum --check --quiet
}
image=$work/appimage
mkdir "$image"
get https://github.com/linuxdeploy/linuxdeploy/releases/download/1-alpha-20251107-1/linuxdeploy-x86_64.AppImage \
  c20cd71e3a4e3b80c3483cef793cda3f4e990aca14014d23c544ca3ce1270b4d "$image/linuxdeploy-x86_64.AppImage"
get https://github.com/AppImage/type2-runtime/releases/download/20251108/runtime-x86_64 \
  2fca8b443c92510f1483a883f60061ad09b46b978b2631c807cd873a47ec260d "$work/runtime"
install -m 644 build/icon.png "$image/oopsdex-app.png"
wails=$(go list -m -f '{{.Version}}' github.com/wailsapp/wails/v3)
LDAI_RUNTIME_FILE=$work/runtime go run "github.com/wailsapp/wails/v3/cmd/wails3@$wails" generate appimage \
  -binary "$work/oopsdex-app" -icon "$image/oopsdex-app.png" -desktopfile "$PWD/build/linux/dev.ultradevx.oopsdex.desktop" \
  -builddir "$image" -outputdir "$work"
mv "$work/oopsdex-app-x86_64.AppImage" "dist/Oopsdex-$version-x86_64.AppImage"
ls -l dist
