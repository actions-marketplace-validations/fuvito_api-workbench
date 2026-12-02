#!/bin/sh
# Removes what install.sh installed. It deletes only those files, and the folders it made if they
# are empty.
set -eu

data=${XDG_DATA_HOME:-$HOME/.local/share}
bin=$HOME/.local/bin
app=$data/clear-signal

rm -f "$bin/clear-signal"
rm -f "$app/clear-signal"
rm -f "$data/icons/hicolor/256x256/apps/clear-signal.png"
rm -f "$data/applications/clear-signal.desktop"

rmdir "$app" 2>/dev/null || true
rmdir "$data/icons/hicolor/256x256/apps" "$data/icons/hicolor/256x256" 2>/dev/null || true

echo "Removed Clear Signal."
