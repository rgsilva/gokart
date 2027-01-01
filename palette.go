package main

import (
	"unsafe"

	"github.com/rgsilva/gokart/palette"
	gokart "github.com/rgsilva/gokart/sim"
)

// alignedBytes is n bytes starting at a 16-byte boundary, as the DMA
// reads them.
func alignedBytes(n int) []byte {
	b := make([]byte, n+16)
	off := (16 - int(uintptr(unsafe.Pointer(&b[0]))%16)) % 16
	return b[off : off+n]
}

// sendPalettes puts the palettes built since the upload back in VRAM,
// for a race whose textures are already there.
func (r *renderer) sendPalettes() {
	r.karts[0].SendPalette()
	r.heroes[0].SendPalette()
}

// buildRacePalettes builds every kart's palettes for both sheets.
func (r *renderer) buildRacePalettes(race *gokart.Race) {
	for i := range race.Karts {
		k := &race.Karts[i]
		palette.Build(kartPalette, kartMask, k.Color, k.Gopher, r.kartCLUT[i])
		palette.Build(heroPalette, heroMask, k.Color, k.Gopher, r.heroCLUT[i])
	}
}
