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

// audios de las invocaciones: busca junto al ejecutable, en la carpeta actual y en
// Escritorio/Documentos/Descargas/Musica (o en una subcarpeta con el nombre de la invocacion)
// y los copia al lado del juego como tamaulipas.<ext> y gata.<ext>.
func copySummonAudio(dir string) {
	copyAudio(dir, "tamaulipas", "tamaulipas")
	copyAudio(dir, "gata", "gata")
}

var audioExt = map[string]bool{".mp3": true, ".ogg": true, ".wav": true, ".m4a": true, ".opus": true, ".webm": true}

func copyAudio(dir, match, base string) {
	var places []string
	if exe, err := os.Executable(); err == nil {
		places = append(places, filepath.Dir(exe))
	}
	if wd, err := os.Getwd(); err == nil {
		places = append(places, wd)
	}
	if home, err := os.UserHomeDir(); err == nil {
		for _, d := range []string{"Escritorio", "Desktop", "Documentos", "Documents", "Descargas", "Downloads", "Música", "Music", ""} {
			places = append(places, filepath.Join(home, d), filepath.Join(home, d, match))
		}
	}
	for ext := range audioExt {
		os.Remove(filepath.Join(dir, base+ext)) // evita quedarse con una copia vieja
	}
	for _, p := range places {
		entries, err := os.ReadDir(p)
		if err != nil {
			continue
		}
		for _, e := range entries {
			name := strings.ToLower(e.Name())
			ext := filepath.Ext(name)
			if e.IsDir() || !audioExt[ext] || !strings.Contains(name, match) {
				continue
			}
			if b, err := os.ReadFile(filepath.Join(p, e.Name())); err == nil && len(b) > 0 {
				os.WriteFile(filepath.Join(dir, base+ext), b, 0o644)
				return
			}
		}
	}
}
