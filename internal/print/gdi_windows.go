//go:build windows

package print

import (
	"fmt"
	"image"
	"image/color"
	"unsafe"

	"github.com/lxn/win"
	"golang.org/x/sys/windows"
)

var (
	modGdi32              = windows.NewLazySystemDLL("gdi32.dll")
	procGdiStartDocW      = modGdi32.NewProc("StartDocW")
	procGdiEndDoc         = modGdi32.NewProc("EndDoc")
	procGdiStartPage      = modGdi32.NewProc("StartPage")
	procGdiEndPage        = modGdi32.NewProc("EndPage")
	procSetStretchBltMode = modGdi32.NewProc("SetStretchBltMode")
	procStretchDIBits     = modGdi32.NewProc("StretchDIBits")
	procDeleteDC          = modGdi32.NewProc("DeleteDC")
)

type docInfoGDI struct {
	DocName  *uint16
	Output   *uint16
	Datatype *uint16
}

const (
	COLORONCOLOR = 3
	BI_RGB       = 0
	DIB_RGB_COLORS = 0
	SRCCOPY = 0x00CC0020
)

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type bitmapInfo struct {
	Header bitmapInfoHeader
	Colors [2]uint32
}

func createPrinterDC(printerName string) (win.HDC, error) {
	pn, err := windows.UTF16PtrFromString(printerName)
	if err != nil {
		return 0, err
	}
	hdc := win.CreateDC(nil, pn, nil, nil)
	if hdc == 0 {
		return 0, fmt.Errorf("CreateDC falhou para impressora: %s", printerName)
	}
	return hdc, nil
}

func printImages(printerName, documentName string, images []image.Image, thermal bool, scaleA4 bool) error {
	hdc, err := createPrinterDC(printerName)
	if err != nil {
		return err
	}
	defer procDeleteDC.Call(uintptr(hdc))

	docName, _ := windows.UTF16PtrFromString(documentName)
	di := docInfoGDI{DocName: docName}
	r1, _, e := procGdiStartDocW.Call(uintptr(hdc), uintptr(unsafe.Pointer(&di)))
	if int32(r1) <= 0 {
		return fmt.Errorf("StartDoc falhou: %v", e)
	}
	defer procGdiEndDoc.Call(uintptr(hdc))

	areaW := float64(win.GetDeviceCaps(hdc, win.HORZRES))
	areaH := float64(win.GetDeviceCaps(hdc, win.VERTRES))

	for _, img := range images {
		r1, _, e = procGdiStartPage.Call(uintptr(hdc))
		if r1 == 0 {
			return fmt.Errorf("StartPage falhou: %v", e)
		}

		if thermal {
			if err := drawThermalPage(hdc, img); err != nil {
				procGdiEndPage.Call(uintptr(hdc))
				return err
			}
		} else if scaleA4 {
			drawScaledA4(hdc, img, areaW, areaH)
		} else {
			if err := drawThermalPage(hdc, img); err != nil {
				procGdiEndPage.Call(uintptr(hdc))
				return err
			}
		}

		procGdiEndPage.Call(uintptr(hdc))
	}
	return nil
}

func drawScaledA4(hdc win.HDC, img image.Image, areaW, areaH float64) {
	b := img.Bounds()
	iw := float64(b.Dx())
	ih := float64(b.Dy())
	scale := min(areaW/iw, areaH/ih)
	destW := int(iw * scale)
	destH := int(ih * scale)
	stretchDIBits(hdc, 0, 0, destW, destH, toRGBA(img))
}

func drawThermalPage(hdc win.HDC, img image.Image) error {
	rgba := toRGBA(img)
	monoToRGBA(rgba)
	return stretchDIBits(hdc, 0, 0, rgba.Bounds().Dx(), rgba.Bounds().Dy(), rgba)
}

func stretchDIBits(hdc win.HDC, x, y, w, h int, img *image.RGBA) error {
	b := img.Bounds()
	hdr := bitmapInfoHeader{
		Size:        uint32(unsafe.Sizeof(bitmapInfoHeader{})),
		Width:       int32(b.Dx()),
		Height:      -int32(b.Dy()),
		Planes:      1,
		BitCount:    32,
		Compression: BI_RGB,
	}
	var bi bitmapInfo
	bi.Header = hdr

	procSetStretchBltMode.Call(uintptr(hdc), COLORONCOLOR)
	r1, _, e := procStretchDIBits.Call(
		uintptr(hdc),
		uintptr(x),
		uintptr(y),
		uintptr(w),
		uintptr(h),
		0,
		0,
		uintptr(b.Dx()),
		uintptr(b.Dy()),
		uintptr(unsafe.Pointer(&img.Pix[0])),
		uintptr(unsafe.Pointer(&bi)),
		DIB_RGB_COLORS,
		SRCCOPY,
	)
	if int32(r1) == 0 {
		return fmt.Errorf("StretchDIBits falhou: %v", e)
	}
	return nil
}

func monoToRGBA(src *image.RGBA) {
	const threshold = 180
	b := src.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := src.At(x, y).RGBA()
			gray := (29*int(r>>8) + 150*int(g>>8) + 77*int(bl>>8)) >> 8
			onWhite := (gray*int(a>>8) + 255*(255-int(a>>8)) + 127) / 255
			if onWhite < threshold {
				src.SetRGBA(x, y, color.RGBA{0, 0, 0, 255})
			} else {
				src.SetRGBA(x, y, color.RGBA{255, 255, 255, 255})
			}
		}
	}
}

func toRGBA(img image.Image) *image.RGBA {
	if r, ok := img.(*image.RGBA); ok {
		return r
	}
	b := img.Bounds()
	out := image.NewRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			out.Set(x, y, img.At(x, y))
		}
	}
	return out
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}