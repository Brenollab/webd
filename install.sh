#!/bin/sh
# webd installer for Linux: Arch and Debian, and the distros built on them (Manjaro,
# EndeavourOS, Ubuntu, Mint, Pop!_OS...). x86_64 only. No root needed for webd itself.
#   One line:   curl -fsSL https://raw.githubusercontent.com/Brenollab/webd/main/install.sh | sh
#   Local copy: sh install.sh
#   Uninstall:  sh ~/Downloads/webd/install.sh --uninstall
# Everything lives in one folder, ~/Downloads/webd: the webd program, its tools (yt-dlp, ffmpeg,
# gallery-dl, deno), settings, history, log and caches. ~/.local/bin/webd points to it.
# Uninstalling deletes that folder, the link and the PATH line; downloads stay in Downloads.
set -e

REPO=https://github.com/Brenollab/webd/archive/refs/heads/main.tar.gz
MARCA='# webd: ~/.local/bin on PATH'

dl=$(xdg-user-dir DOWNLOAD 2>/dev/null || true)
[ -n "$dl" ] && [ "$dl" != "$HOME" ] || dl="$HOME/Downloads"
destino="$dl/webd"

tirar_linha() { # the PATH line this installer added, and only that one
    for rc in "$HOME/.bashrc" "$HOME/.zshrc"; do
        [ -f "$rc" ] && grep -qF "$MARCA" "$rc" || continue
        { grep -vF "$MARCA" "$rc" || true; } > "$rc.webd-tmp" && cat "$rc.webd-tmp" > "$rc" && rm -f "$rc.webd-tmp"
    done
}

# a clone of the repo may sit at this same path: never install over it, never delete it
if [ -e "$destino/.git" ]; then
    echo "  $destino is webd's source code (a git clone): nothing changed."; exit 1
fi

if [ "$1" = "--uninstall" ] || [ "$1" = "--remover" ]; then
    if [ ! -d "$destino" ]; then echo "  webd is not installed."; exit 0; fi
    # never delete a folder that only happens to be called webd
    if [ ! -x "$destino/webd" ]; then
        echo "  the folder $destino doesn't look like webd's: nothing deleted."; exit 1
    fi
    "$destino/webd" path --tirar || true
    tirar_linha
    rm -rf "$destino"
    echo "  webd removed: folder, tools, settings, history, caches and PATH."
    echo "  (your downloads stay in $dl)"
    exit 0
fi

# only Arch and Debian families, on x86_64
. /etc/os-release 2>/dev/null || true
case " $ID $ID_LIKE " in
    *" arch "*) familia=arch ;;
    *" debian "*|*" ubuntu "*) familia=debian ;;
    *) echo "  this installer is for Arch and Debian (and derivatives). This is: ${PRETTY_NAME:-unknown}"; exit 1 ;;
esac
if [ "$(uname -m)" != x86_64 ]; then echo "  x86_64 only (this is: $(uname -m))."; exit 1; fi

# tar and xz unpack ffmpeg; curl fetches webd itself. Usually there already.
falta=""
command -v curl >/dev/null || falta="$falta curl"
command -v tar >/dev/null || falta="$falta tar"
command -v xz >/dev/null || falta="$falta xz"
if [ -n "$falta" ]; then
    if [ $familia = arch ]; then cmd="sudo pacman -S --needed$falta"
    else cmd="sudo apt install -y$(echo "$falta" | sed 's/ xz/ xz-utils/')"; fi
    printf '  missing:%s. Install now with  %s ? [Y/n] ' "$falta" "$cmd"
    read -r r < /dev/tty || r=n
    case "$r" in ""|s|S|y|Y|yes|sim) $cmd ;; *) echo "  run  $cmd  then this installer again."; exit 1 ;; esac
fi

echo ""
echo "  installing webd in $destino"
origem=$(cd "$(dirname "$0")" 2>/dev/null && pwd || true)
temp=""
if [ ! -f "$origem/go/webd-linux" ] || [ "$origem" = "$destino" ]; then
    temp=$(mktemp -d)
    echo "  downloading from GitHub..."
    curl -fsSL "$REPO" | tar -xz -C "$temp"
    origem=$(find "$temp" -mindepth 1 -maxdepth 1 -type d | head -n 1)
fi

mkdir -p "$destino"
# an update keeps bin/, config.json, historico.json, spotify.login and webd.log
cp "$origem/go/webd-linux" "$destino/webd.novo" && chmod +x "$destino/webd.novo" && mv -f "$destino/webd.novo" "$destino/webd"
cp "$origem/install.sh" "$origem/README.md" "$destino/"
rm -f "$destino/instalar.sh"  # old name
[ -n "$temp" ] && rm -rf "$temp"

"$destino/webd" instalar
"$destino/webd" path

case ":$PATH:" in
    *":$HOME/.local/bin:"*) ;;
    *) # Debian adds ~/.local/bin by itself only after a new login; Arch never does
        tirar_linha
        for rc in "$HOME/.bashrc" "$HOME/.zshrc"; do
            if [ -f "$rc" ]; then echo "export PATH=\"\$HOME/.local/bin:\$PATH\"  $MARCA" >> "$rc"; fi
        done ;;
esac
exit 0
