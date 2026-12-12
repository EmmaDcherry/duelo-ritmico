//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
)

func hide(cmd *exec.Cmd) {}

func openDefault(url, page string) error {
	for _, o := range []string{"xdg-open", "open"} {
		if p, err := exec.LookPath(o); err == nil {
			return exec.Command(p, url).Start()
		}
	}
	return fmt.Errorf("sin xdg-open")
}

func fail(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	if p, err := exec.LookPath("kdialog"); err == nil {
		exec.Command(p, "--error", msg).Run()
	} else if p, err := exec.LookPath("zenity"); err == nil {
		exec.Command(p, "--error", "--text="+msg).Run()
	}
}
