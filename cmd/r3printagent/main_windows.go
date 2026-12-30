//go:build windows

package main

import (
	"fmt"
	"os"
	"runtime/debug"

	"github.com/r3tech-br/r3-print/internal/startup"
)

func main() {
	if os.Getenv("R3PRINT_CONSOLE") == "1" {
		allocConsole()
	}
	startup.BootLog("main inicio pid=%d", os.Getpid())
	defer func() {
		if r := recover(); r != nil {
			startup.BootLog("panic: %v", r)
			startup.BootLog("panic stack:\n%s", debug.Stack())
			ShowStartupError(fmt.Sprintf("Erro interno ao iniciar.\n\n%v\n\nVeja startup.log em %%LocalAppData%%\\R3Tech\\PrintAgent", r))
			os.Exit(2)
		}
	}()
	if err := RunMain(); err != nil {
		startup.BootLog("RunMain erro: %v", err)
		ShowStartupError(err.Error() + "\n\nDetalhes em %LocalAppData%\\R3Tech\\PrintAgent\\startup.log")
		os.Exit(1)
	}
	startup.BootLog("RunMain ok (encerramento normal)")
}