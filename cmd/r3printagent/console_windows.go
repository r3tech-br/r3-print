//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var (
	modKernel32        = syscall.NewLazyDLL("kernel32.dll")
	procAllocConsole   = modKernel32.NewProc("AllocConsole")
	procFreopen        = syscall.NewLazyDLL("msvcrt.dll").NewProc("freopen")
)

func allocConsole() {
	_, _, _ = procAllocConsole.Call()
	// stderr para o console novo
	mode, _ := syscall.UTF16PtrFromString("w")
	path, _ := syscall.UTF16PtrFromString("CONOUT$")
	_, _, _ = procFreopen.Call(
		uintptr(unsafe.Pointer(path)),
		uintptr(unsafe.Pointer(mode)),
		uintptr(2), // stderr
	)
}