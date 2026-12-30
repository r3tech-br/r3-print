package print

import (
	"fmt"
	"log"
	"os"

	"github.com/r3tech-br/r3-print/internal/devmode"
)

func dryRunEnabled() bool {
	return devmode.DryRun()
}

func logDryRun(kind, printer, documentName string, byteCount int) {
	msg := fmt.Sprintf("DRY-RUN %s: %s em %q (%d bytes)", kind, documentName, printer, byteCount)
	log.Println(msg)
	_, _ = os.Stderr.WriteString(msg + "\n")
}