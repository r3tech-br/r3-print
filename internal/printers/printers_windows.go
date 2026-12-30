//go:build windows

package printers

import (
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	PRINTER_ENUM_LOCAL = 0x00000002
)

type PRINTER_INFO_2 struct {
	ServerName         *uint16
	PrinterName        *uint16
	ShareName          *uint16
	PortName           *uint16
	DriverName         *uint16
	Comment            *uint16
	Location           *uint16
	DevMode            uintptr
	SepFile            *uint16
	PrintProcessor     *uint16
	Datatype           *uint16
	Parameters         *uint16
	SecurityDescriptor uintptr
	Attributes         uint32
	Priority           uint32
	DefaultPriority    uint32
	StartTime          uint32
	UntilTime          uint32
	Status             uint32
	Cjobs              uint32
	AveragePPM         uint32
}

var (
	modWinspool              = windows.NewLazySystemDLL("winspool.drv")
	procEnumPrintersW          = modWinspool.NewProc("EnumPrintersW")
)

func List() ([]string, error) {
	var needed, returned uint32
	r1, _, _ := procEnumPrintersW.Call(
		uintptr(PRINTER_ENUM_LOCAL),
		0,
		2,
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
	buf := make([]byte, needed)
	r1, _, err := procEnumPrintersW.Call(
		uintptr(PRINTER_ENUM_LOCAL),
		0,
		2,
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
	var names []string
	elemSize := unsafe.Sizeof(PRINTER_INFO_2{})
	for i := uint32(0); i < returned; i++ {
		info := (*PRINTER_INFO_2)(unsafe.Pointer(uintptr(unsafe.Pointer(&buf[0])) + uintptr(i)*elemSize))
		if info.PrinterName != nil {
			names = append(names, windows.UTF16PtrToString(info.PrinterName))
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
