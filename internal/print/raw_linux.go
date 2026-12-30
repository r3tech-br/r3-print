//go:build !windows

package print

import (
	"fmt"
	"os"
	"os/exec"
)

func SendRaw(printerName string, data []byte, documentName string) error {
	if dryRunEnabled() {
		logDryRun("RAW", printerName, documentName, len(data))
		return nil
	}
	tmp, err := os.CreateTemp("", "r3food-*.bin")
	if err != nil {
		return err
	}
	path := tmp.Name()
	defer os.Remove(path)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	cmd := exec.Command("lp", "-d", printerName, "-o", "raw", "-t", documentName, path)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("lp RAW falhou: %w (%s)", err, string(out))
	}
	return nil
}