//go:build windows

package main

import (
	"syscall"

	"github.com/lxn/win"
)

func ShowStartupError(message string) {
	if message == "" {
		message = "Falha ao iniciar o R3 Print Agent."
	}
	title, err := syscall.UTF16PtrFromString("R3 Print Agent")
	if err != nil {
		return
	}
	text, err := syscall.UTF16PtrFromString(message)
	if err != nil {
		return
	}
	win.MessageBox(0, text, title, win.MB_OK|win.MB_ICONERROR)
}

func ShowStartupInfo(message string) {
	title, err := syscall.UTF16PtrFromString("R3 Print Agent")
	if err != nil {
		return
	}
	text, err := syscall.UTF16PtrFromString(message)
	if err != nil {
		return
	}
	win.MessageBox(0, text, title, win.MB_OK|win.MB_ICONINFORMATION)
}