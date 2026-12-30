//go:build windows

package startup

import (
	"errors"
	"syscall"

	"github.com/lxn/win"
	"golang.org/x/sys/windows"
)

const singleInstanceMutexName = `Local\R3Tech.R3PrintAgent.SingleInstance`

const mainWindowTitle = "R3 Gestão Print Agent"

var instanceMutex windows.Handle

// AcquireSingleInstance returns alreadyRunning=true when another process holds the agent mutex.
func AcquireSingleInstance() (alreadyRunning bool, err error) {
	name, err := windows.UTF16PtrFromString(singleInstanceMutexName)
	if err != nil {
		return false, err
	}
	h, err := windows.CreateMutex(nil, true, name)
	// Go devolve err=ERROR_ALREADY_EXISTS quando outra instância já criou o mutex (não é falha).
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		BootLog("outra instância já em execução (mutex existe)")
		if h != 0 {
			_ = windows.CloseHandle(h)
		}
		return true, nil
	}
	if err != nil {
		BootLog("CreateMutex erro: %v", err)
		return false, err
	}
	if windows.GetLastError() == windows.ERROR_ALREADY_EXISTS {
		BootLog("outra instância já em execução")
		_ = windows.CloseHandle(h)
		return true, nil
	}
	instanceMutex = h
	return false, nil
}

// ActivateExistingMainWindow brings the running agent window to the foreground.
func ActivateExistingMainWindow() bool {
	title, err := syscall.UTF16PtrFromString(mainWindowTitle)
	if err != nil {
		return false
	}
	hwnd := win.FindWindow(nil, title)
	if hwnd == 0 {
		return false
	}
	win.ShowWindow(hwnd, win.SW_RESTORE)
	win.SetForegroundWindow(hwnd)
	return true
}