package main

import (
	"os/exec"
	"syscall"
	"unsafe"
)

func hide(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }

func openDefault(url, page string) error {
	cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", page)
	hide(cmd)
	return cmd.Start()
}

func fail(msg string) {
	u := syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
	t, _ := syscall.UTF16PtrFromString(msg)
	c, _ := syscall.UTF16PtrFromString("Duelo Rítmico")
	u.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x10)
}
