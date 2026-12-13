#!/usr/bin/env bash
# Empaqueta una version del juego:
#   dist/DueloRitmico-<version>-html.zip  -> el juego en un .html (cualquier PC con navegador)
#   dist/DueloRitmico-<version>-exe.zip   -> DueloRitmico.exe (Windows) + DueloRitmico-linux
# Uso: bash scripts/build.sh [version]     (sin version usa la etiqueta de git, o "dev")
set -euo pipefail
cd "$(dirname "$0")/.."
VER="${1:-$(git describe --tags --always 2>/dev/null || echo dev)}"
VER="${VER#v}"
T=dist/tmp
rm -rf dist && mkdir -p "$T/html/DueloRitmico" "$T/exe/DueloRitmico"

# 1) el juego con su numero de version
sed "s|<span id=\"gameVer\">dev</span>|<span id=\"gameVer\">$VER</span>|" juego/DueloRitmico.html > "$T/html/DueloRitmico/DueloRitmico.html"
cp paquete/LEEME.txt "paquete/Jugar (Windows).bat" paquete/jugar-linux.sh "$T/html/DueloRitmico/"
cp -r ejemplos "$T/html/DueloRitmico/"

# 2) lanzadores: llevan el juego dentro
cp "$T/html/DueloRitmico/DueloRitmico.html" lanzador/DueloRitmico.html
(
  cd lanzador
  GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H windowsgui" -o "../$T/exe/DueloRitmico/DueloRitmico.exe" .
  GOOS=linux   GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o "../$T/exe/DueloRitmico/DueloRitmico-linux" .
)
cp paquete/LEEME-exe.txt "$T/exe/DueloRitmico/LEEME.txt"
cp paquete/LEEME.txt "$T/exe/DueloRitmico/LEEME-juego.txt"
cp -r ejemplos "$T/exe/DueloRitmico/"

# 3) zips
(cd "$T/html" && zip -qr "../../DueloRitmico-$VER-html.zip" DueloRitmico)
(cd "$T/exe"  && zip -qr "../../DueloRitmico-$VER-exe.zip"  DueloRitmico)
rm -rf "$T"
ls -1 dist
