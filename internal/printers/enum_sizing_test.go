package printers

import "testing"

func TestListNamesWhenEnumNeedsNoBuffer_zeroPrinters(t *testing.T) {
	list, handled, fail := listNamesWhenEnumNeedsNoBuffer(0, 0)
	if !handled || fail {
		t.Fatalf("handled=%v fail=%v", handled, fail)
	}
	if list == nil || len(list) != 0 {
		t.Fatalf("esperado slice vazio, got %v", list)
	}
}

func TestListNamesWhenEnumNeedsNoBuffer_needsBuffer(t *testing.T) {
	_, handled, _ := listNamesWhenEnumNeedsNoBuffer(4096, 2)
	if handled {
		t.Fatal("needed>0 não deve ser handled aqui")
	}
}

func TestListNamesWhenEnumNeedsNoBuffer_ambiguous(t *testing.T) {
	_, handled, fail := listNamesWhenEnumNeedsNoBuffer(0, 1)
	if !handled || !fail {
		t.Fatalf("needed=0 returned>0 deve sinalizar erro")
	}
}