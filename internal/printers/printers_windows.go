//go:build windows

package printers

import (
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	PRINTER_ENUM_LOCAL = 0x00000002
	enumPrintersLevel  = 4 // PRINTER_INFO_4 — só nome; evita stride errado de PRINTER_INFO_2
)

// PRINTER_INFO_4 layout (winspool) — usado só para listar nomes locais.
type PRINTER_INFO_4 struct {
	PPrinterName *uint16
	PServerName  *uint16
	Attributes   uint32
}

var (
	modWinspool     = windows.NewLazySystemDLL("winspool.drv")
	procEnumPrintersW = modWinspool.NewProc("EnumPrintersW")
)

func List() ([]string, error) {
	names := []string{}
	var needed, returned uint32
	_, _, _ = procEnumPrintersW.Call(
		uintptr(PRINTER_ENUM_LOCAL),
		0,
		uintptr(enumPrintersLevel),
		0,
		0,
		uintptr(unsafe.Pointer(&needed)),
		uintptr(unsafe.Pointer(&returned)),
	)
	if list, handled, fail := listNamesWhenEnumNeedsNoBuffer(needed, returned); handled {
		if fail {
			return nil, windows.GetLastError()
		}
		return list, nil
	}
	if needed == 0 {
		return names, nil
	}
	buf := make([]byte, needed)
	r1, _, err := procEnumPrintersW.Call(
		uintptr(PRINTER_ENUM_LOCAL),
		0,
		uintptr(enumPrintersLevel),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(needed),
		uintptr(unsafe.Pointer(&needed)),
		uintptr(unsafe.Pointer(&returned)),
	)
	if r1 == 0 {
		if err != nil && err != windows.ERROR_SUCCESS {
			return nil, err
		}
		return nil, windows.GetLastError()
	}
	elemSize := unsafe.Sizeof(PRINTER_INFO_4{})
	for i := uint32(0); i < returned; i++ {
		info := (*PRINTER_INFO_4)(unsafe.Pointer(uintptr(unsafe.Pointer(&buf[0])) + uintptr(i)*elemSize))
		if info.PPrinterName != nil {
			names = append(names, windows.UTF16PtrToString(info.PPrinterName))
		}
	}
	return names, nil
}

func Exists(name string) (bool, error) {
	list, err := List()
	if err != nil {
		return false, err
	}
	for _, p := range list {
		if strings.EqualFold(p, name) {
			return true, nil
		}
	}
	return false, nil
}

// MachineName returns the Windows computer name.
func MachineName() string {
	var buf [256]uint16
	n := uint32(len(buf))
	if err := windows.GetComputerNameEx(windows.ComputerNameNetBIOS, &buf[0], &n); err != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}