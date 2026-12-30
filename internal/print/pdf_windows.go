//go:build windows

package print

import (
	"fmt"
	"image"
	"math"

	"github.com/klippa-app/go-pdfium"
	"github.com/klippa-app/go-pdfium/references"
	"github.com/klippa-app/go-pdfium/requests"
	"github.com/lxn/win"
)

// SendPDF imprime bytes PDF no spooler Windows (paridade com PdfPrinter C#).
func SendPDF(printer string, pdfBytes []byte, documentName string, paperWidthMM int, copies int) error {
	if copies < 1 {
		copies = 1
	}
	if copies > 5 {
		copies = 5
	}

	inst, err := pdfInstance()
	if err != nil {
		return err
	}
	defer inst.Close()

	file := pdfBytes
	doc, err := inst.OpenDocument(&requests.OpenDocument{File: &file})
	if err != nil {
		return err
	}
	defer inst.FPDF_CloseDocument(&requests.FPDF_CloseDocument{Document: doc.Document})

	countResp, err := inst.FPDF_GetPageCount(&requests.FPDF_GetPageCount{Document: doc.Document})
	if err != nil {
		return err
	}
	pageCount := countResp.PageCount
	if pageCount == 0 {
		return fmt.Errorf("PDF sem páginas")
	}

	hdc, err := createPrinterDC(printer)
	if err != nil {
		return err
	}
	if hdc == 0 {
		return fmt.Errorf("impressora inválida: %s", printer)
	}

	dpiX := float64(win.GetDeviceCaps(hdc, win.LOGPIXELSX))
	dpiY := float64(win.GetDeviceCaps(hdc, win.LOGPIXELSY))
	areaW := float64(win.GetDeviceCaps(hdc, win.HORZRES))
	areaH := float64(win.GetDeviceCaps(hdc, win.VERTRES))
	procDeleteDC.Call(uintptr(hdc))

	thermal := paperWidthMM == 58 || paperWidthMM == 80

	var images []image.Image
	for copy := 0; copy < copies; copy++ {
		for i := 0; i < pageCount; i++ {
			img, err := renderPDFPage(inst, doc.Document, i, thermal, areaW, areaH, dpiX, dpiY)
			if err != nil {
				return err
			}
			images = append(images, img)
		}
	}

	return printImages(printer, documentName, images, thermal, !thermal)
}

func renderPDFPage(inst pdfium.Pdfium, document references.FPDF_DOCUMENT, index int, thermal bool, areaW, areaH, dpiX, dpiY float64) (image.Image, error) {
	page := requests.Page{ByIndex: &requests.PageByIndex{Document: document, Index: index}}
	sizeResp, err := inst.GetPageSize(&requests.GetPageSize{Page: page})
	if err != nil {
		return nil, err
	}
	pageW := sizeResp.Width
	pageH := sizeResp.Height

	if thermal {
		w, h := thermalRenderSize(pageW, pageH, areaW, areaH, dpiX, dpiY)
		if w < 1 || h < 1 {
			return nil, fmt.Errorf("a impressora não informou uma área válida para o papel térmico")
		}
		rendered, err := inst.RenderPageInPixels(&requests.RenderPageInPixels{
			Page:   page,
			Width:  w,
			Height: h,
		})
		if err != nil {
			return nil, err
		}
		defer rendered.Cleanup()
		return rendered.Result.Image, nil
	}

	maxW := int(math.Ceil(pageW * math.Min(300, dpiX) / 96.0))
	rendered, err := inst.RenderPageInPixels(&requests.RenderPageInPixels{
		Page:   page,
		Width:  maxW,
		Height: 0,
	})
	if err != nil {
		return nil, err
	}
	defer rendered.Cleanup()
	return rendered.Result.Image, nil
}

func thermalRenderSize(pageWidth, pageHeight, horzRes, vertRes, dpiX, dpiY float64) (int, int) {
	printableW := horzRes / dpiX * 100.0
	printableH := vertRes / dpiY * 100.0
	scale := math.Min(printableW/pageWidth, printableH/pageHeight) / 100.0
	width := int(math.Floor(pageWidth * scale * dpiX))
	height := int(math.Floor(pageHeight * scale * dpiY))
	return width, height
}