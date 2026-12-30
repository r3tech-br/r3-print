package print

import (
	"image"
	"image/color"
	"testing"
)

func TestLuminanceOnWhite_pureBlack(t *testing.T) {
	if v := luminanceOnWhite(0, 0, 0, 255); v > 30 {
		t.Fatalf("preto puro: got %d", v)
	}
}

func TestLuminanceOnWhite_antialiasedGrayStaysDarkEnoughToBinarize(t *testing.T) {
	// Cinza típico de anti-alias em cupom PDF (~80% preto).
	onWhite := luminanceOnWhite(205, 205, 205, 255)
	if onWhite >= thermalMonoThreshold {
		t.Fatalf("anti-alias cinza deveria binarizar como preto, onWhite=%d threshold=%d", onWhite, thermalMonoThreshold)
	}
}

func TestBinarizeThermal(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 1))
	img.SetRGBA(0, 0, color.RGBA{200, 200, 200, 255})
	img.SetRGBA(1, 0, color.RGBA{255, 255, 255, 255})
	binarizeThermal(img)
	p0 := img.RGBAAt(0, 0)
	if p0.R != 0 || p0.G != 0 || p0.B != 0 || p0.A != 255 {
		t.Fatalf("pixel cinza: got %+v", p0)
	}
	p1 := img.RGBAAt(1, 0)
	if p1.R != 255 || p1.G != 255 || p1.B != 255 || p1.A != 255 {
		t.Fatalf("pixel branco: got %+v", p1)
	}
}

func TestFlattenOnWhite_transparentBecomesOpaqueWhite(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.SetRGBA(0, 0, color.RGBA{0, 0, 0, 128})
	flat := flattenOnWhite(img)
	_, _, _, a := flat.At(0, 0).RGBA()
	if a>>8 != 255 {
		t.Fatalf("alpha esperado 255, got %d", a>>8)
	}
	onWhite := luminanceOnWhite(uint8(flat.RGBAAt(0, 0).R), uint8(flat.RGBAAt(0, 0).G), uint8(flat.RGBAAt(0, 0).B), 255)
	if onWhite < 100 || onWhite > 200 {
		t.Fatalf("preto 50%% no branco deveria ficar ~cinza médio, onWhite=%d", onWhite)
	}
}