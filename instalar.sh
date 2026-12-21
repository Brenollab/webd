#!/bin/sh
# webd installer for Linux: Arch and Debian, and the distros built on them (Manjaro,
# EndeavourOS, Ubuntu, Mint, Pop!_OS...). x86_64 only. No root needed for webd itself.
#   One line:   curl -fsSL https://raw.githubusercontent.com/Brenollab/webd/main/instalar.sh | sh
#   Local copy: sh instalar.sh
#   Uninstall:  sh ~/Downloads/webd/instalar.sh --remover
# Everything lives in one folder, ~/Downloads/webd: the webd program, its tools (yt-dlp, ffmpeg,
# gallery-dl, deno), settings, history, log and caches. ~/.local/bin/webd points to it.
# Uninstalling deletes that folder, the link and the PATH line; downloads stay in Downloads.
set -e

REPO=https://github.com/Brenollab/webd/archive/refs/heads/main.tar.gz
MARCA='# webd: ~/.local/bin no PATH'

dl=$(xdg-user-dir DOWNLOAD 2>/dev/null || true)
[ -n "$dl" ] && [ "$dl" != "$HOME" ] || dl="$HOME/Downloads"
destino="$dl/webd"

tirar_linha() { # the PATH line this installer added, and only that one
    for rc in "$HOME/.bashrc" "$HOME/.zshrc"; do
        [ -f "$rc" ] && grep -qF "$MARCA" "$rc" || continue
        grep -vF "$MARCA" "$rc" > "$rc.webd-tmp" && cat "$rc.webd-tmp" > "$rc" && rm -f "$rc.webd-tmp"
    done
}

if [ "$1" = "--remover" ]; then
    if [ ! -d "$destino" ]; then echo "  webd nao esta instalado."; exit 0; fi
    # never delete a folder that only happens to be called webd
    if [ ! -x "$destino/webd" ]; then
        echo "  a pasta $destino nao parece ser do webd: nada foi apagado."; exit 1
    fi
    "$destino/webd" path --tirar || true
    tirar_linha
    rm -rf "$destino"
    echo "  webd removido: pasta, ferramentas, ajustes, historico, caches e PATH."
    echo "  (o que voce baixou continua em $dl)"
    exit 0
fi

# only Arch and Debian families, on x86_64
. /etc/os-release 2>/dev/null || true
case " $ID $ID_LIKE " in
    *" arch "*) familia=arch ;;
    *" debian "*|*" ubuntu "*) familia=debian ;;
    *) echo "  este instalador e para Arch e Debian (e derivados). Aqui: ${PRETTY_NAME:-desconhecido}"; exit 1 ;;
esac
if [ "$(uname -m)" != x86_64 ]; then echo "  so para x86_64 (aqui: $(uname -m))."; exit 1; fi

# tar and xz unpack ffmpeg; curl fetches webd itself. Usually there already.
falta=""
command -v curl >/dev/null || falta="$falta curl"
command -v tar >/dev/null || falta="$falta tar"
command -v xz >/dev/null || falta="$falta xz"
if [ -n "$falta" ]; then
    if [ $familia = arch ]; then cmd="sudo pacman -S --needed$falta"
    else cmd="sudo apt install -y$(echo "$falta" | sed 's/ xz/ xz-utils/')"; fi
    printf '  faltam:%s. Instalar agora com  %s ? [S/n] ' "$falta" "$cmd"
    read -r r < /dev/tty || r=n
    case "$r" in ""|s|S|y|Y|sim) $cmd ;; *) echo "  rode  $cmd  e depois este instalador de novo."; exit 1 ;; esac
fi

echo ""
echo "  instalando webd em $destino"
origem=$(cd "$(dirname "$0")" 2>/dev/null && pwd || true)
temp=""
if [ ! -f "$origem/go/webd-linux" ] || [ "$origem" = "$destino" ]; then
    temp=$(mktemp -d)
    echo "  baixando do GitHub..."
    curl -fsSL "$REPO" | tar -xz -C "$temp"
    origem=$(find "$temp" -mindepth 1 -maxdepth 1 -type d | head -n 1)
fi

mkdir -p "$destino"
# an update keeps bin/, config.json, historico.json and webd.log
cp "$origem/go/webd-linux" "$destino/webd.novo" && chmod +x "$destino/webd.novo" && mv -f "$destino/webd.novo" "$destino/webd"
cp "$origem/instalar.sh" "$origem/README.md" "$destino/"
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
