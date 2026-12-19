package atlas

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/adhir2099/spriteman/internal/exporter"
	"github.com/adhir2099/spriteman/internal/packer"
)

func TestBuildAndSliceRoundTrip(t *testing.T) {
	tmp := t.TempDir()
	inDir := filepath.Join(tmp, "sprites")
	if err := os.MkdirAll(inDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Sprite 1: 32x32 with a 16x16 blue square at (8,8)
	img1 := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	for y := 8; y < 24; y++ {
		for x := 8; x < 24; x++ {
			img1.SetNRGBA(x, y, color.NRGBA{R: 30, G: 144, B: 255, A: 255})
		}
	}
	writeTestPNG(t, filepath.Join(inDir, "hero_1.png"), img1)

	// Sprite 2: identical pixels to hero_1 to test deduplication
	writeTestPNG(t, filepath.Join(inDir, "hero_2_dup.png"), img1)

	// Sprite 3: 24x24 gold coin
	img3 := image.NewNRGBA(image.Rect(0, 0, 24, 24))
	for y := 2; y < 22; y++ {
		for x := 2; x < 22; x++ {
			img3.SetNRGBA(x, y, color.NRGBA{R: 255, G: 215, B: 0, A: 255})
		}
	}
	writeTestPNG(t, filepath.Join(inDir, "coin.png"), img3)

	outPNG := filepath.Join(tmp, "out", "atlas.png")
	outMeta := filepath.Join(tmp, "out", "atlas.json")

	report, err := Build(Config{
		InputDir:   inDir,
		OutputPNG:  outPNG,
		OutputMeta: outMeta,
		Format:     exporter.FormatJSONHash,
		Algorithm:  packer.AlgorithmMaxRects,
		MaxWidth:   512,
		MaxHeight:  512,
		Padding:    2,
		Extrude:    1,
		Trim:       true,
		Dedupe:     true,
		PowerOfTwo: true,
		Optimize:   true,
		Recursive:  true,
	})
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	if report.TotalSprites != 3 {
		t.Errorf("expected 3 total sprites, got %d", report.TotalSprites)
	}
	if report.UniqueSprites != 2 || report.Deduplicated != 1 {
		t.Errorf("expected 2 unique and 1 deduplicated, got unique=%d dedup=%d", report.UniqueSprites, report.Deduplicated)
	}

	// Slice the atlas back into individual frames and verify dimensions & pixels
	sliceDir := filepath.Join(tmp, "sliced")
	count, err := Slice(outPNG, outMeta, sliceDir)
	if err != nil {
		t.Fatalf("Slice failed: %v", err)
	}
	if count != 3 {
		t.Fatalf("expected 3 sliced frames, got %d", count)
	}

	restoredHero, err := os.Open(filepath.Join(sliceDir, "hero_1.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer restoredHero.Close()
	decoded, err := png.Decode(restoredHero)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Bounds().Dx() != 32 || decoded.Bounds().Dy() != 32 {
		t.Errorf("expected restored hero dimensions 32x32, got %dx%d", decoded.Bounds().Dx(), decoded.Bounds().Dy())
	}
}

func writeTestPNG(t *testing.T, p string, img image.Image) {
	t.Helper()
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestSliceRejectsPathTraversalAndHandlesUppercasePNG(t *testing.T) {
	tmp := t.TempDir()
	inDir := filepath.Join(tmp, "sprites")
	if err := os.MkdirAll(inDir, 0755); err != nil {
		t.Fatal(err)
	}

	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 255, G: 0, B: 0, A: 255})
		}
	}
	writeTestPNG(t, filepath.Join(inDir, "HERO.PNG"), img)

	outPNG := filepath.Join(tmp, "out", "atlas.png")
	outMeta := filepath.Join(tmp, "out", "atlas.json")
	rep, err := Build(Config{
		InputDir:   inDir,
		OutputPNG:  outPNG,
		OutputMeta: outMeta,
		Format:     exporter.FormatJSONHash,
		Algorithm:  packer.AlgorithmMaxRects,
	})
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}
	if len(rep.Document.Frames) != 1 || rep.Document.Frames[0].Name != "HERO" {
		t.Errorf("expected uppercase HERO.PNG to produce sprite ID \"HERO\", got %+v", rep.Document.Frames)
	}

	// Malicious atlas JSON attempting path traversal outside slice output dir
	evilMeta := filepath.Join(tmp, "evil.json")
	evilJSON := `{
  "frames": {
    "../../escaped": {
      "frame": {"x": 0, "y": 0, "w": 16, "h": 16},
      "rotated": false,
      "trimmed": false,
      "spriteSourceSize": {"x": 0, "y": 0, "w": 16, "h": 16},
      "sourceSize": {"w": 16, "h": 16}
    }
  },
  "meta": {"image": "atlas.png", "size": {"w": 32, "h": 32}}
}`
	if err := os.WriteFile(evilMeta, []byte(evilJSON), 0644); err != nil {
		t.Fatal(err)
	}

	sliceDir := filepath.Join(tmp, "sliced")
	if _, err := Slice(outPNG, evilMeta, sliceDir); err == nil {
		t.Fatalf("expected Slice to reject path traversal frame name, but it succeeded")
	}
}

func TestBuildAndSliceRoundTripWithRotation(t *testing.T) {
	tmp := t.TempDir()
	inDir := filepath.Join(tmp, "sprites")
	if err := os.MkdirAll(inDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Asymmetric tall sprite (12x48) with distinct corner colors to verify exact orientation after CW -> CCW
	tall := image.NewNRGBA(image.Rect(0, 0, 12, 48))
	for y := 0; y < 48; y++ {
		for x := 0; x < 12; x++ {
			tall.SetNRGBA(x, y, color.NRGBA{R: 100, G: 120, B: 140, A: 255})
		}
	}
	tall.SetNRGBA(0, 0, color.NRGBA{R: 255, G: 0, B: 0, A: 255})    // top-left: red
	tall.SetNRGBA(11, 0, color.NRGBA{R: 0, G: 255, B: 0, A: 255})   // top-right: green
	tall.SetNRGBA(0, 47, color.NRGBA{R: 0, G: 0, B: 255, A: 255})   // bottom-left: blue
	tall.SetNRGBA(11, 47, color.NRGBA{R: 255, G: 255, B: 0, A: 255}) // bottom-right: yellow
	writeTestPNG(t, filepath.Join(inDir, "pillar.png"), tall)

	outPNG := filepath.Join(tmp, "out", "rot_atlas.png")
	outMeta := filepath.Join(tmp, "out", "rot_atlas.json")

	// Force MaxHeight=32 so pillar MUST rotate 90° CW into 48x12 to fit!
	rep, err := Build(Config{
		InputDir:      inDir,
		OutputPNG:     outPNG,
		OutputMeta:    outMeta,
		Format:        exporter.FormatJSONHash,
		Algorithm:     packer.AlgorithmMaxRects,
		MaxWidth:      128,
		MaxHeight:     32,
		Padding:       2,
		Extrude:       1,
		Trim:          false,
		Dedupe:        true,
		AllowRotation: true,
	})
	if err != nil {
		t.Fatalf("Build with AllowRotation failed: %v", err)
	}
	if rep.RotatedCount != 1 || !rep.Document.Frames[0].Rotated {
		t.Fatalf("expected 1 rotated frame, got count=%d frame=%+v", rep.RotatedCount, rep.Document.Frames[0])
	}
	if rep.Document.Frames[0].Frame.Width != 12 || rep.Document.Frames[0].Frame.Height != 48 {
		t.Errorf("expected unrotated TexturePacker frame dims 12x48, got %+v", rep.Document.Frames[0].Frame)
	}

	// Verify Godot/CSS rejects --allow-rotation clearly
	if _, err := Build(Config{
		InputDir:      inDir,
		OutputPNG:     outPNG,
		Format:        exporter.FormatGodot,
		AllowRotation: true,
	}); err == nil {
		t.Errorf("expected error when combining --allow-rotation with --format godot")
	}

	// Slice back and verify every single corner pixel matches original upright sprite!
	sliceDir := filepath.Join(tmp, "sliced")
	if _, err := Slice(outPNG, outMeta, sliceDir); err != nil {
		t.Fatalf("Slice of rotated atlas failed: %v", err)
	}
	f, err := os.Open(filepath.Join(sliceDir, "pillar.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decoded, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	restored := image.NewNRGBA(decoded.Bounds())
	for y := 0; y < 48; y++ {
		for x := 0; x < 12; x++ {
			got := decoded.At(x, y)
			want := tall.NRGBAAt(x, y)
			gr, gg, gb, ga := got.RGBA()
			wr, wg, wb, wa := want.RGBA()
			if gr != wr || gg != wg || gb != wb || ga != wa {
				t.Fatalf("pixel mismatch at (%d,%d): got (%d,%d,%d,%d) want (%d,%d,%d,%d)", x, y, gr>>8, gg>>8, gb>>8, ga>>8, wr>>8, wg>>8, wb>>8, wa>>8)
			}
		}
	}
	_ = restored
}
