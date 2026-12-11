Clear Signal for Linux
======================

This folder holds the Clear Signal desktop app and a script that installs it for your user.

    sh install.sh        installs under ~/.local (no sudo), adds a launcher entry and an icon
    sh uninstall.sh      removes exactly what install.sh installed

The app needs the GTK 3 and WebKitGTK 4.1 libraries. On Ubuntu or Debian:

    sudo apt install libgtk-3-0 libwebkit2gtk-4.1-0

On Ubuntu and Debian a .deb package does this for you (it also installs the command-line program,
clrsig): download clear-signal_<version>_amd64.deb from the release page and run
    sudo apt install ./clear-signal_<version>_amd64.deb

The scripts are plain shell: read them before you run them. Check the download against the .sha256
file on the release page. The packages are not signed.

https://clrsig.com
