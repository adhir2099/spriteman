package atlas

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/adhir2099/spriteman/internal/exporter"
	"github.com/adhir2099/spriteman/internal/packer"
)

func BenchmarkBuildAtlas20Sprites(b *testing.B) {
	tmp := b.TempDir()
	inDir := filepath.Join(tmp, "sprites")
	if err := os.MkdirAll(inDir, 0755); err != nil {
		b.Fatal(err)
	}
	for i := 0; i < 20; i++ {
		img := image.NewNRGBA(image.Rect(0, 0, 48, 48))
		col := color.NRGBA{R: uint8(40 + i*10), G: uint8(180 - i*5), B: uint8(80 + i*7), A: 255}
		for y := 6; y < 42; y++ {
			for x := 8; x < 40; x++ {
				img.SetNRGBA(x, y, col)
			}
		}
		f, err := os.Create(filepath.Join(inDir, fmt.Sprintf("sprite_%02d.png", i)))
		if err != nil {
			b.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			f.Close()
			b.Fatal(err)
		}
		f.Close()
	}

	outPNG := filepath.Join(tmp, "out", "atlas.png")
	outMeta := filepath.Join(tmp, "out", "atlas.json")
	cfg := Config{
		InputDir:   inDir,
		OutputPNG:  outPNG,
		OutputMeta: outMeta,
		Format:     exporter.FormatJSONHash,
		Algorithm:  packer.AlgorithmMaxRects,
		MaxWidth:   1024,
		MaxHeight:  1024,
		Padding:    2,
		Extrude:    1,
		Trim:       true,
		Dedupe:     true,
		Optimize:   true,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Build(cfg); err != nil {
			b.Fatal(err)
		}
	}
}
