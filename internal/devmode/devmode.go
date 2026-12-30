package devmode

import "os"

// DryRun desabilita spooler real (útil em Linux sem impressora).
func DryRun() bool {
	v := os.Getenv("R3_PRINT_DRY_RUN")
	return v == "1" || v == "true" || v == "yes"
}