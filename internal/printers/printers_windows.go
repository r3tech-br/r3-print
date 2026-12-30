//go:build windows

package printers

import (
	"strings"
	"unsafe"

	"github.com/lxn/win"
	"golang.org/x/sys/windows"
)

const (
	PRINTER_ENUM_LOCAL = win.PRINTER_ENUM_LOCAL
	enumPrintersLevel  = 4
)

func spoolerErr() error {
	if e := win.GetLastError(); e != 0 {
		return windows.Errno(e)
	}
	return windows.ERROR_GEN_FAILURE
}

func List() ([]string, error) {
	names := make([]string, 0)
	var needed, returned uint32
	_ = win.EnumPrinters(
		PRINTER_ENUM_LOCAL,
		nil,
		enumPrintersLevel,
		nil,
		0,
		&needed,
		&returned,
	)
	if list, handled, fail := listNamesWhenEnumNeedsNoBuffer(needed, returned); handled {
		if fail {
			return names, spoolerErr()
		}
		return list, nil
	}
	if needed == 0 {
		return names, nil
	}
	buf := make([]byte, needed)
	if !win.EnumPrinters(
		PRINTER_ENUM_LOCAL,
		nil,
		enumPrintersLevel,
		&buf[0],
		needed,
		&needed,
		&returned,
	) {
		return names, spoolerErr()
	}
	elemSize := unsafe.Sizeof(win.PRINTER_INFO_4{})
	for i := uint32(0); i < returned; i++ {
		info := (*win.PRINTER_INFO_4)(unsafe.Pointer(uintptr(unsafe.Pointer(&buf[0])) + uintptr(i)*elemSize))
		if info.PPrinterName != nil {
			if n := safeUTF16(info.PPrinterName); n != "" {
				names = append(names, n)
			}
		}
	}
	return names, nil
}

func safeUTF16(p *uint16) (s string) {
	defer func() {
		if recover() != nil {
			s = ""
		}
	}()
	return win.UTF16PtrToString(p)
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