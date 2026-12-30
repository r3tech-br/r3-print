//go:build !windows

package print

import "testing"

func TestSendPDF_dryRunSkipsSpooler(t *testing.T) {
	t.Setenv("R3_PRINT_DRY_RUN", "1")
	// Conteúdo irrelevante — dry-run não abre PDFium nem chama lp.
	if err := SendPDF("DRY-RUN", []byte("%PDF-1.0\n"), "smoke-doc", 80, 2); err != nil {
		t.Fatalf("SendPDF dry-run: %v", err)
	}
}

func TestSendRaw_dryRunSkipsSpooler(t *testing.T) {
	t.Setenv("R3_PRINT_DRY_RUN", "1")
	if err := SendRaw("DRY-RUN", []byte{0x1b, 0x40}, "smoke-raw"); err != nil {
		t.Fatalf("SendRaw dry-run: %v", err)
	}
}