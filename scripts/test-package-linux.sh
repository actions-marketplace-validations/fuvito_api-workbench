#!/bin/sh
# Tests scripts/package-linux.sh with stand-in programs (no Wails build needed): the .deb's
# fields and files, the launcher entry, and that install.sh then uninstall.sh leaves a home folder,
# even one with a space in its name, as it found it.
# Needs dpkg-deb, tar and desktop-file-validate (package desktop-file-utils).
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
fail() { echo "FAIL: $*" >&2; exit 1; }

printf '#!/bin/sh\necho stub-desktop\n' > "$work/desktop"
printf '#!/bin/sh\necho stub-cli\n' > "$work/cli"
chmod 0755 "$work/desktop" "$work/cli"

sh "$root/scripts/package-linux.sh" "$work/desktop" "$work/cli" v9.9.9-rc.1 "$work/out" > "$work/list"
deb=$work/out/clear-signal_9.9.9-rc.1_amd64.deb
tgz=$work/out/clear-signal-linux-amd64.tar.gz
[ -f "$deb" ] || fail "the .deb file name must keep the hyphen (GitHub renames a ~): $(cat "$work/list")"
[ -f "$tgz" ] || fail "the .tar.gz is missing"

field() { dpkg-deb --field "$deb" "$1"; }
[ "$(field Package)" = clear-signal ] || fail "Package is $(field Package)"
[ "$(field Version)" = '9.9.9~rc.1' ] || fail "Version is $(field Version)"
[ "$(field Architecture)" = amd64 ] || fail "Architecture is $(field Architecture)"
field Depends | grep -q 'libwebkit2gtk-4.1-0' || fail "Depends lacks libwebkit2gtk-4.1-0: $(field Depends)"
dpkg-deb --info "$deb" | grep -Eq '^ *(postinst|preinst|prerm|postrm)' && fail "the package must have no maintainer scripts"

contents=$(dpkg-deb --contents "$deb")
for want in './opt/clear-signal/clear-signal' './usr/bin/clrsig' './usr/share/applications/clear-signal.desktop' \
  './usr/share/icons/hicolor/256x256/apps/clear-signal.png' './usr/share/doc/clear-signal/copyright' \
  './usr/bin/clear-signal -> ../../opt/clear-signal/clear-signal'; do
  printf '%s\n' "$contents" | grep -qF -- "$want" || fail "the .deb lacks $want"
done
printf '%s\n' "$contents" | grep -F './opt/clear-signal/clear-signal' | grep -q 'root/root' || fail "files are not owned by root"

dpkg-deb --extract "$deb" "$work/root"
desktop-file-validate "$work/root/usr/share/applications/clear-signal.desktop" || fail "desktop-file-validate (.deb)"
grep -qx 'Exec=/usr/bin/clear-signal' "$work/root/usr/share/applications/clear-signal.desktop" || fail "Exec line of the .deb"
# the window the app opens has the class clear-signal (read from the running app); the entry says so
grep -qx 'StartupWMClass=clear-signal' "$work/root/usr/share/applications/clear-signal.desktop" || fail "StartupWMClass of the .deb"
[ "$("$work/root/usr/bin/clear-signal")" = stub-desktop ] || fail "clear-signal does not start the app"
[ "$("$work/root/usr/bin/clrsig")" = stub-cli ] || fail "clrsig does not start the command-line program"
[ "$(head -c 4 "$work/root/usr/share/icons/hicolor/256x256/apps/clear-signal.png" | tail -c 3)" = PNG ] || fail "the icon is not a PNG"

tar -xzf "$tgz" -C "$work"
dir=$work/clear-signal-9.9.9-rc.1
[ -d "$dir" ] || fail "the .tar.gz does not hold clear-signal-9.9.9-rc.1/"

# Install and uninstall into a home with a space in its name, with nothing else in it.
home="$work/a home"
mkdir -p "$home"
env -u XDG_DATA_HOME HOME="$home" sh "$dir/install.sh" > "$work/install.out"
entry=$home/.local/share/applications/clear-signal.desktop
[ -x "$home/.local/share/clear-signal/clear-signal" ] || fail "install.sh did not install the app"
[ -f "$home/.local/share/icons/hicolor/256x256/apps/clear-signal.png" ] || fail "install.sh did not install the icon"
desktop-file-validate "$entry" || fail "desktop-file-validate (install.sh)"
grep -qxF "Exec=\"$home/.local/share/clear-signal/clear-signal\"" "$entry" || fail "Exec line of install.sh: $(grep '^Exec' "$entry")"
[ "$(HOME=$home "$home/.local/bin/clear-signal")" = stub-desktop ] || fail "the installed command does not start the app"
grep -q 'not on your PATH' "$work/install.out" || fail "install.sh did not say that ~/.local/bin is off PATH"

env -u XDG_DATA_HOME HOME="$home" sh "$dir/uninstall.sh" > /dev/null
left=$(find "$home" \( -type f -o -type l \) | wc -l)
[ "$left" -eq 0 ] || fail "uninstall.sh left $left file(s): $(find "$home" \( -type f -o -type l \))"

echo "package-linux: ok"
