# Duelo Rítmico

Prototipo de RPG por turnos con dados de D&D. Cuando el enemigo ataca y eliges
**Bloquear** o **Esquivar**, su ataque se convierte en una secuencia rítmica al
estilo FNF, con música y flechas generadas al azar en cada ataque.

## Descargar la última versión

Ve a **[Releases → la más reciente](../../releases/latest)** y baja uno de los dos zips:

| Archivo | Para qué sirve |
| --- | --- |
| `DueloRitmico-X.Y.Z-exe.zip` | `DueloRitmico.exe` para Windows y `DueloRitmico-linux` para Linux (CachyOS). Se abre en su propia ventana. |
| `DueloRitmico-X.Y.Z-html.zip` | El juego en un solo `.html`: se abre en cualquier navegador. |

La versión que tienes instalada aparece abajo del menú del juego (Esc).

### Windows
Doble clic en `DueloRitmico.exe`. Si sale «Windows protegió su PC», pulsa
«Más información» → «Ejecutar de todas formas» (el programa no está firmado).

### Linux (CachyOS)
```bash
chmod +x DueloRitmico-linux
./DueloRitmico-linux
```

Tus ajustes (velocidad, offsets, calibración, volumen) se guardan aparte y se
conservan al actualizar.

## Publicar una versión nueva

1. Cambia `juego/DueloRitmico.html` y súbelo a `main`.
2. Anota los cambios en `CHANGELOG.md` con un título `## vX.Y.Z`.
3. En GitHub: **Actions → Publicar versión → Run workflow**, escribe la versión
   (por ejemplo `1.1.0`) y pulsa **Run workflow**.
   También sirve subir una etiqueta desde git: `git tag v1.1.0 && git push origin v1.1.0`.
4. En unos 2 minutos aparece la Release con el `.exe`, el ejecutable de Linux y el
   `.html`, lista para descargar.

Cada cambio en `main` también genera una versión de prueba en **Actions → la
ejecución → Artifacts**.

### Compilar en tu PC
Necesitas Go 1.22 o superior y `zip`:
```bash
bash scripts/build.sh 1.1.0
```
Los zips quedan en `dist/`.

## Estructura

| Carpeta | Contenido |
| --- | --- |
| `juego/` | El juego completo en un archivo HTML (canvas + WebAudio, sin dependencias). |
| `lanzador/` | Lanzador en Go: lleva el juego dentro y lo abre en una ventana de Edge/Chrome/Chromium. |
| `paquete/` | Archivos que van dentro de los zips (LEEME, accesos directos). |
| `scripts/build.sh` | Empaqueta una versión. |
| `.github/workflows/` | Compilación automática y Releases. |

## Tus propias canciones

Menú (Esc) → **Música**: carga canciones MIDI (`.mid`). Tu melodía se convierte en las
flechas. Hay una canción de ejemplo en [`ejemplos/choque-de-aceros.mid`](ejemplos/choque-de-aceros.mid),
y la guía para hacerlas está en [`ejemplos/COMO-HACER-CANCIONES.txt`](ejemplos/COMO-HACER-CANCIONES.txt).

## Créditos

- Juego: EmmaDcherry. La música de los combates y las voces se generan en el propio juego.
- Sprites de la caballera, la Banshee y el duende de ¡Tamaulipas!: aportados por EmmaDcherry.
- Invocación «Gata bajo la lluvia»: sprites de la cantante aportados por EmmaDcherry.
  Canción «Gata bajo la lluvia», de Rafael Pérez-Botija (popularizada por Rocío Dúrcal);
  versión interpretada por Ado. El audio no viene con el juego: cada jugador usa su propio archivo.
- Invocación «¡Tamaulipas!»: audio del meme «Tamaulipas» (YouTube Shorts).

Los derechos de las canciones y audios pertenecen a sus autores. Si eres autor de alguno
y quieres que se quite, abre un issue.
