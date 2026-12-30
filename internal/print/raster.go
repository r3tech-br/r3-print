package print

import (
	"image"
	"image/color"
	"image/draw"
)

// thermalMonoThreshold: pixels mais claros que isso viram branco no 1-bit térmico.
// PDFs do PDV costumam anti-alias em cinza (~200–240); limiar baixo deixava o texto “lavado”.
// Módulos de QR preto/branco puro toleram ~240 sem dilatar demais o código.
const thermalMonoThreshold = 240

// flattenOnWhite compõe a imagem sobre fundo branco (alpha → 255).
// Evita página “foto fraquinha” ao mandar PNG/PDF renderizado para o spooler.
func flattenOnWhite(img image.Image) *image.RGBA {
	b := img.Bounds()
	out := image.NewRGBA(b)
	draw.Draw(out, b, &image.Uniform{color.White}, image.Point{}, draw.Src)
	draw.Draw(out, b, img, b.Min, draw.Over)
	return out
}

// luminanceOnWhite retorna luminância 0 (preto) … 255 (branco) após compor no branco.
func luminanceOnWhite(r, g, b, a uint8) int {
	if a == 0 {
		return 255
	}
	rs, gs, bs := int(r), int(g), int(b)
	// Render WinRT/PDF costuma vir premultiplicado quando a < 255.
	if a < 255 && rs <= int(a) && gs <= int(a) && bs <= int(a) {
		rs = rs * 255 / int(a)
		gs = gs * 255 / int(a)
		bs = bs * 255 / int(a)
	}
	gray := (29*rs + 150*gs + 77*bs) >> 8
	return (gray*int(a) + 255*(255-int(a)) + 127) / 255
}

// binarizeThermal in-place: preto ou branco para impressoras térmicas.
func binarizeThermal(src *image.RGBA) {
	b := src.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := src.At(x, y).RGBA()
			onWhite := luminanceOnWhite(uint8(r>>8), uint8(g>>8), uint8(bl>>8), uint8(a>>8))
			if onWhite < thermalMonoThreshold {
				src.SetRGBA(x, y, color.RGBA{0, 0, 0, 255})
			} else {
				src.SetRGBA(x, y, color.RGBA{255, 255, 255, 255})
			}
		}
	}
}