//go:build windows

package printers

import "testing"

func TestList_zeroPrintersNoPanic(t *testing.T) {
	// Em máquinas sem impressora local, EnumPrinters pode devolver needed=0.
	names, err := List()
	if err != nil {
		t.Logf("List (pode falhar sem spooler): %v", err)
		return
	}
	if names == nil {
		t.Fatal("esperado slice não-nil (vazio permitido)")
	}
}