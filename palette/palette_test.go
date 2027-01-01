package palette

import (
	"bytes"
	"os"
	"testing"
)

// The kart's red palette and mask are tracked in git next to the PNGs.
func load(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) == 0 {
		t.Fatalf("%s is empty", path)
	}
	return b
}

func TestBuildPaletteBase(t *testing.T) {
	kartPalette := load(t, "../assets/kart_red.clut.raw")
	kartMask := load(t, "../assets/kart.mask.raw")
	var out [1024]byte
	Build(kartPalette, kartMask, 0, 5, out[:])
	if !bytes.Equal(out[:], kartPalette) {
		t.Fatal("red and blue changed the base palette")
	}
}

func TestBuildPaletteYellow(t *testing.T) {
	kartPalette := load(t, "../assets/kart_red.clut.raw")
	kartMask := load(t, "../assets/kart.mask.raw")
	oldKartYellow := load(t, "testdata/kart_yellow.clut.raw")
	var out [1024]byte
	Build(kartPalette, kartMask, 2, 5, out[:])
	for i := range out {
		d := int(out[i]) - int(oldKartYellow[i])
		if d < -2 || d > 2 {
			t.Fatalf("byte %d: got %d want %d", i, out[i], oldKartYellow[i])
		}
	}
}
