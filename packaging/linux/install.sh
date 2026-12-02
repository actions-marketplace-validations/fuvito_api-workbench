#!/bin/sh
# Installs Clear Signal for the current user, under ~/.local. It needs no sudo.
# Run uninstall.sh from this folder to remove exactly what this script installs.
set -eu

here=$(cd "$(dirname "$0")" && pwd)
data=${XDG_DATA_HOME:-$HOME/.local/share}
bin=$HOME/.local/bin
app=$data/clear-signal
icons=$data/icons/hicolor/256x256/apps
apps=$data/applications

mkdir -p "$app" "$bin" "$icons" "$apps"
install -m 0755 "$here/clear-signal" "$app/clear-signal"
ln -sf "$app/clear-signal" "$bin/clear-signal"
install -m 0644 "$here/clear-signal.png" "$icons/clear-signal.png"

# The launcher entry names the installed program by its full path, quoted as the desktop entry
# specification asks. Written with printf so that no character in the path is read as a pattern.
while IFS= read -r line; do
  case $line in
    Exec=@EXEC@) printf 'Exec="%s"\n' "$app/clear-signal" ;;
    *) printf '%s\n' "$line" ;;
  esac
done < "$here/clear-signal.desktop" > "$apps/clear-signal.desktop"
chmod 0644 "$apps/clear-signal.desktop"

# update-desktop-database is not run: it only maintains the MIME cache, and this entry names no
# MIME type. The launcher finds the entry in the folder.

missing=$(ldd "$app/clear-signal" 2>/dev/null | grep 'not found' || true)

echo "Installed Clear Signal in $app"
echo "Start it from the application launcher, or run: $bin/clear-signal"
case ":$PATH:" in
  *":$bin:"*) ;;
  *) echo "Note: $bin is not on your PATH, so the command clear-signal will not be found until you add it." ;;
esac
if [ -n "$missing" ]; then
  echo
  echo "The program needs libraries this computer does not have:"
  echo "$missing"
  echo "On Ubuntu or Debian: sudo apt install libgtk-3-0 libwebkit2gtk-4.1-0"
fi
