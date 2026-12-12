#!/usr/bin/env bash
# Abre el juego en el navegador predeterminado
xdg-open "$(dirname "$(readlink -f "$0")")/DueloRitmico.html" >/dev/null 2>&1 &
