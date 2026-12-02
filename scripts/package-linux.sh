#!/bin/sh
# Builds the Linux packages of a release: clear-signal_<version>_amd64.deb and
# clear-signal-linux-amd64.tar.gz. The file name keeps the tag's hyphen (clear-signal_1.2.3-rc.1_amd64.deb)
# because GitHub does not allow a ~ in a release file name and renames it; the version inside the
# package is 1.2.3~rc.1, which is what dpkg needs to sort it before 1.2.3.
#
# Usage: sh scripts/package-linux.sh <desktop-binary> <cli-binary> <tag> <outdir>
#   tag      the release tag, for example v1.2.3 or v1.2.3-rc.1 (a pre-release: the version inside
#            the .deb becomes 1.2.3~rc.1, so that it sorts before 1.2.3)
#   MAINTAINER (environment) overrides the Maintainer field of the .deb
#
# The .deb installs the app as clear-signal, so that the command clrsig stays the command-line
# program, which the package also installs. It has no maintainer scripts: installing copies files.
# Needs dpkg-deb and a GNU tar, both present on Ubuntu.
set -eu
umask 022

if [ $# -ne 4 ]; then
  echo "usage: sh scripts/package-linux.sh <desktop-binary> <cli-binary> <tag> <outdir>" >&2
  exit 2
fi
desktop=$1
cli=$2
tag=$3
out=$4

case $tag in
  v[0-9]*) ;;
  *) echo "the tag must look like v1.2.3, got: $tag" >&2; exit 2 ;;
esac
for f in "$desktop" "$cli"; do
  [ -f "$f" ] || { echo "not a file: $f" >&2; exit 2; }
done

root=$(cd "$(dirname "$0")/.." && pwd)
src=$root/packaging/linux
icon=$root/apps/desktop/wails/build/appicon.png
for f in "$src/clear-signal.desktop" "$src/install.sh" "$src/uninstall.sh" "$src/README.txt" "$icon" "$root/LICENSE"; do
  [ -f "$f" ] || { echo "missing source file: $f" >&2; exit 2; }
done

version=${tag#v}
debversion=$(printf '%s' "$version" | sed 's/-/~/')
maintainer=${MAINTAINER:-Clear Signal <noreply@clrsig.com>}

mkdir -p "$out"
out=$(cd "$out" && pwd)
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT

# ---- .deb
deb=$stage/deb
mkdir -p "$deb/DEBIAN" "$deb/opt/clear-signal" "$deb/usr/bin" "$deb/usr/share/applications" \
  "$deb/usr/share/icons/hicolor/256x256/apps" "$deb/usr/share/doc/clear-signal"
install -m 0755 "$desktop" "$deb/opt/clear-signal/clear-signal"
ln -s ../../opt/clear-signal/clear-signal "$deb/usr/bin/clear-signal"
install -m 0755 "$cli" "$deb/usr/bin/clrsig"
install -m 0644 "$icon" "$deb/usr/share/icons/hicolor/256x256/apps/clear-signal.png"
install -m 0644 "$root/LICENSE" "$deb/usr/share/doc/clear-signal/copyright"
while IFS= read -r line; do
  case $line in
    Exec=@EXEC@) printf 'Exec=/usr/bin/clear-signal\n' ;;
    *) printf '%s\n' "$line" ;;
  esac
done < "$src/clear-signal.desktop" > "$deb/usr/share/applications/clear-signal.desktop"
chmod 0644 "$deb/usr/share/applications/clear-signal.desktop"

size=$(du -sk "$deb" | cut -f1)
cat > "$deb/DEBIAN/control" <<EOF
Package: clear-signal
Version: $debversion
Section: devel
Priority: optional
Architecture: amd64
Depends: libgtk-3-0 | libgtk-3-0t64, libwebkit2gtk-4.1-0
Installed-Size: $size
Maintainer: $maintainer
Homepage: https://clrsig.com
Description: Clear Signal: API contract validation and spec conformance
 A desktop workbench and the clrsig command-line program for checking that
 the APIs you use or serve keep their contract (Contract Validation), and
 that an implementation behaves as its OpenAPI spec says (Spec Conformance).
 The desktop app is started as clear-signal; clrsig is the command line.
EOF
chmod 0644 "$deb/DEBIAN/control"
dpkg-deb --root-owner-group --build "$deb" "$out/clear-signal_${version}_amd64.deb" >/dev/null

# ---- .tar.gz
tree=$stage/clear-signal-$version
mkdir -p "$tree"
install -m 0755 "$desktop" "$tree/clear-signal"
install -m 0644 "$icon" "$tree/clear-signal.png"
install -m 0644 "$src/clear-signal.desktop" "$tree/clear-signal.desktop"
install -m 0755 "$src/install.sh" "$tree/install.sh"
install -m 0755 "$src/uninstall.sh" "$tree/uninstall.sh"
install -m 0644 "$src/README.txt" "$tree/README.txt"
tar --owner=0 --group=0 --numeric-owner -C "$stage" -czf "$out/clear-signal-linux-amd64.tar.gz" "clear-signal-$version"

echo "$out/clear-signal_${version}_amd64.deb"
echo "$out/clear-signal-linux-amd64.tar.gz"
