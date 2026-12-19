package packer

import (
	"fmt"
	"testing"
)

func buildBenchmarkItems(n int) []Item {
	items := make([]Item, n)
	for i := 0; i < n; i++ {
		w := 16 + ((i * 13) % 48)
		h := 16 + ((i * 29) % 64)
		items[i] = Item{
			ID:     fmt.Sprintf("sprite_%03d", i),
			Width:  w,
			Height: h,
		}
	}
	return items
}

func BenchmarkPackMaxRects100Sprites(b *testing.B) {
	items := buildBenchmarkItems(100)
	opts := Options{Algorithm: AlgorithmMaxRects, MaxWidth: 2048, MaxHeight: 2048, Padding: 2, Extrude: 1}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Pack(items, opts); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkPackMaxRects100SpritesRotated(b *testing.B) {
	items := buildBenchmarkItems(100)
	opts := Options{Algorithm: AlgorithmMaxRects, MaxWidth: 2048, MaxHeight: 2048, Padding: 2, Extrude: 1, AllowRotation: true}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Pack(items, opts); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkPackShelf100Sprites(b *testing.B) {
	items := buildBenchmarkItems(100)
	opts := Options{Algorithm: AlgorithmShelf, MaxWidth: 2048, MaxHeight: 2048, Padding: 2, Extrude: 1}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Pack(items, opts); err != nil {
			b.Fatal(err)
		}
	}
}
