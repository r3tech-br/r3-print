//go:build windows

package print

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

type docInfo struct {
	DocName  *uint16
	OutputFile *uint16
	DataType *uint16
}

var (
	modWinspool       = windows.NewLazySystemDLL("winspool.drv")
	procOpenPrinterW  = modWinspool.NewProc("OpenPrinterW")
	procClosePrinter  = modWinspool.NewProc("ClosePrinter")
	procStartDocW     = modWinspool.NewProc("StartDocPrinterW")
	procEndDoc        = modWinspool.NewProc("EndDocPrinter")
	procStartPage     = modWinspool.NewProc("StartPagePrinter")
	procEndPage       = modWinspool.NewProc("EndPagePrinter")
	procWritePrinter  = modWinspool.NewProc("WritePrinter")
)

func SendRaw(printerName string, data []byte, documentName string) error {
	pName, err := windows.UTF16PtrFromString(printerName)
	if err != nil {
		return err
	}
	var h windows.Handle
	r1, _, e := procOpenPrinterW.Call(
		uintptr(unsafe.Pointer(pName)),
		uintptr(unsafe.Pointer(&h)),
		0,
	)
	if r1 == 0 {
		return fmt.Errorf("OpenPrinter falhou. Erro Windows: %v", e)
	}
	defer procClosePrinter.Call(uintptr(h))

	rawType, _ := windows.UTF16PtrFromString("RAW")
	docName, _ := windows.UTF16PtrFromString(documentName)
	di := docInfo{DocName: docName, DataType: rawType}
	r1, _, e = procStartDocW.Call(uintptr(h), 1, uintptr(unsafe.Pointer(&di)))
	if r1 == 0 {
		return fmt.Errorf("StartDocPrinter falhou. Erro Windows: %v", e)
	}
	defer procEndDoc.Call(uintptr(h))

	r1, _, e = procStartPage.Call(uintptr(h))
	if r1 == 0 {
		return fmt.Errorf("StartPagePrinter falhou. Erro Windows: %v", e)
	}
	defer procEndPage.Call(uintptr(h))

	var written uint32
	r1, _, e = procWritePrinter.Call(
		uintptr(h),
		uintptr(unsafe.Pointer(&data[0])),
		uintptr(len(data)),
		uintptr(unsafe.Pointer(&written)),
	)
	if r1 == 0 || int(written) != len(data) {
		return fmt.Errorf("WritePrinter falhou. Enviados %d de %d bytes. Erro Windows: %v", written, len(data), e)
	}
	return nil
}