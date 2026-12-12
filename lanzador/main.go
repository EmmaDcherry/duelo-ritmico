// Lanzador de Duelo Ritmico: lleva el juego dentro, lo copia a la carpeta de datos
// del usuario y lo abre en una ventana propia (modo app de Edge/Chrome/Chromium).
package main

import (
	_ "embed"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

//go:embed DueloRitmico.html
var game []byte

func dataDir() string {
	if runtime.GOOS == "windows" {
		if d := os.Getenv("LOCALAPPDATA"); d != "" {
			return filepath.Join(d, "DueloRitmico")
		}
	}
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
		return filepath.Join(d, "DueloRitmico")
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".local", "share", "DueloRitmico")
}

func browsers() []string {
	if runtime.GOOS == "windows" {
		var c []string
		for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
			b := os.Getenv(env)
			if b == "" {
				continue
			}
			c = append(c,
				filepath.Join(b, `Microsoft\Edge\Application\msedge.exe`),
				filepath.Join(b, `Google\Chrome\Application\chrome.exe`),
				filepath.Join(b, `BraveSoftware\Brave-Browser\Application\brave.exe`))
		}
		return c
	}
	var c []string
	for _, n := range []string{"chromium", "chromium-browser", "google-chrome-stable", "google-chrome", "brave", "brave-browser", "vivaldi-stable", "microsoft-edge-stable", "thorium-browser"} {
		if p, err := exec.LookPath(n); err == nil {
			c = append(c, p)
		}
	}
	return c
}

func fileURL(p string) string {
	p = filepath.ToSlash(p)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return "file://" + strings.ReplaceAll(p, " ", "%20")
}

func main() {
	dir := dataDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail("No pude crear la carpeta " + dir + ": " + err.Error())
		return
	}
	page := filepath.Join(dir, "DueloRitmico.html")
	if err := os.WriteFile(page, game, 0o644); err != nil {
		fail("No pude escribir el juego en " + page + ": " + err.Error())
		return
	}
	copySummonAudio(dir)
	url := fileURL(page)
	for _, b := range browsers() {
		if _, err := os.Stat(b); err != nil {
			continue
		}
		cmd := exec.Command(b,
			"--app="+url,
			"--user-data-dir="+filepath.Join(dir, "perfil"),
			"--window-size=1200,860",
			"--autoplay-policy=no-user-gesture-required",
			"--no-first-run", "--no-default-browser-check",
			"--allow-file-access-from-files")
		hide(cmd)
		if cmd.Start() == nil {
			cmd.Wait() // el lanzador termina cuando cierras la ventana del juego
			return
		}
	}
	// sin Edge/Chrome/Chromium: abre en el navegador predeterminado (Firefox, etc.)
	if err := openDefault(url, page); err != nil {
		fail("No encontré un navegador. Abre a mano este archivo:\n" + page)
	}
}

// audio de la invocacion: busca un tamaulipas.* junto al ejecutable, en la carpeta actual,
// en Escritorio/Descargas/Musica (o en una subcarpeta "tamaulipas" de ellas) y lo copia al lado del juego.
func copySummonAudio(dir string) {
	var places []string
	if exe, err := os.Executable(); err == nil {
		places = append(places, filepath.Dir(exe))
	}
	if wd, err := os.Getwd(); err == nil {
		places = append(places, wd)
	}
	if home, err := os.UserHomeDir(); err == nil {
		for _, d := range []string{"Escritorio", "Desktop", "Descargas", "Downloads", "Música", "Music", ""} {
			places = append(places, filepath.Join(home, d), filepath.Join(home, d, "tamaulipas"))
		}
	}
	names := []string{"tamaulipas.mp3", "tamaulipas.ogg", "tamaulipas.wav", "tamaulipas.m4a"}
	for _, n := range names {
		os.Remove(filepath.Join(dir, n)) // evita quedarse con una copia vieja
	}
	for _, p := range places {
		for _, n := range names {
			if b, err := os.ReadFile(filepath.Join(p, n)); err == nil && len(b) > 0 {
				os.WriteFile(filepath.Join(dir, n), b, 0o644)
				return
			}
		}
	}
}
