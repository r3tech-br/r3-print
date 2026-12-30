//go:build !windows

package print

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/klippa-app/go-pdfium/requests"
)

// SendPDF envia PDF ao CUPS (lp). Em desenvolvimento, use R3_PRINT_DRY_RUN=1.
func SendPDF(printer string, pdfBytes []byte, documentName string, paperWidthMM int, copies int) error {
	if copies < 1 {
		copies = 1
	}
	if copies > 5 {
		copies = 5
	}
	if dryRunEnabled() {
		logDryRun("PDF", printer, documentName, len(pdfBytes))
		return nil
	}

	inst, err := pdfInstance()
	if err != nil {
		return err
	}
	defer inst.Close()

	// Valida PDF (mesmo pipeline PDFium do Windows).
	payload := pdfBytes
	doc, err := inst.OpenDocument(&requests.OpenDocument{File: &payload})
	if err != nil {
		return err
	}
	defer inst.FPDF_CloseDocument(&requests.FPDF_CloseDocument{Document: doc.Document})
	countResp, err := inst.FPDF_GetPageCount(&requests.FPDF_GetPageCount{Document: doc.Document})
	if err != nil {
		return err
	}
	if countResp.PageCount == 0 {
		return fmt.Errorf("PDF sem páginas")
	}

	tmp, err := os.CreateTemp("", "r3pdv-*.pdf")
	if err != nil {
		return err
	}
	path := tmp.Name()
	defer os.Remove(path)
	if _, err := tmp.Write(pdfBytes); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	_ = paperWidthMM // CUPS escolhe o driver; tamanho térmico é validado em PROD no Windows.

	for i := 0; i < copies; i++ {
		cmd := exec.Command("lp", "-d", printer, "-t", documentName, path)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("lp PDF falhou: %w (%s)", err, string(out))
		}
	}
	return nil
}