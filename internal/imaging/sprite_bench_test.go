package imaging

import (
	"image"
	"image/color"
	"testing"
)

func BenchmarkQuantizeToPaletted256x256(b *testing.B) {
	img := image.NewNRGBA(image.Rect(0, 0, 256, 256))
	for y := 0; y < 256; y++ {
		for x := 0; x < 256; x++ {
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8((x * 3) % 256),
				G: uint8((y * 5) % 256),
				B: uint8(((x + y) * 7) % 256),
				A: 255,
			})
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = QuantizeToPaletted(img)
	}
}
