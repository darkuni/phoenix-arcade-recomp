package cabinet

import (
	"os"
	"testing"

	"github.com/darkuni/phoenix-arcade-recomp/internal/assets"
	"github.com/darkuni/phoenix-arcade-recomp/internal/board"
)

func TestHiFind(t *testing.T) {
	r, _ := assets.Load(os.Getenv("ROM_ZIP"))
	b := board.New(r)
	var snapA, snapA2 [2][0x1000]byte
	for f := 0; f < 30000; f++ {
		b.In0 = 0xff
		switch {
		case f >= 3000 && f < 3004:
			b.In0 &^= board.InCoin
		case f >= 3100 && f < 3104:
			b.In0 &^= board.InStart1
		}
		if f == 3300 {
		}
		if f%8000 == 0 {
			t.Logf("f%d score %x lives %d hi %x", f, b.VRAM[0][0x381:0x384], b.VRAM[0][0x390], b.VRAM[0][0x389:0x38c])
		}
		if f > 3200 && f%10 < 3 {
			b.In0 &^= board.InFire
		}
		b.RunFrame()
		b.DrainSamples()
		if f == 2000 {
			snapA = b.VRAM
		}
		if f == 2900 {
			snapA2 = b.VRAM
		}
	}
	for p := 0; p < 2; p++ {
		for a := 0; a < 0x1000; a++ {
			if snapA[p][a] == snapA2[p][a] && b.VRAM[p][a] != snapA[p][a] {
				t.Logf("page %d %03x %02x -> %02x", p, a, snapA[p][a], b.VRAM[p][a])
			}
		}
	}
	sc := b.VRAM[0][0x381:0x384]
	dig := []int{int(sc[0] >> 4), int(sc[0] & 15), int(sc[1] >> 4), int(sc[1] & 15), int(sc[2] >> 4), int(sc[2] & 15)}
	for p := 0; p < 2; p++ {
		for base := 0; base < 0xf0; base++ {
			for _, st := range []int{1, -1, 0x20, -0x20} {
				for a := 0; a < 0x1000; a++ {
					ok := true
					for k, d := range dig {
						x := a + k*st
						if x < 0 || x >= 0x1000 || int(b.VRAM[p][x]) != base+d {
							ok = false
							break
						}
					}
					if ok {
						t.Logf("digits page %d at %03x base %02x stride %d", p, a, base, st)
					}
				}
			}
		}
	}
	last := [3]byte{b.VRAM[0][0x381], b.VRAM[0][0x382], b.VRAM[0][0x383]}
	t.Logf("last score %x p0 % x p1 % x", last, b.VRAM[0][0x380:0x392], b.VRAM[1][0x380:0x392])
	for p := 0; p < 2; p++ {
		for a := 0; a+2 < 0x1000; a++ {
			if b.VRAM[p][a] == last[0] && b.VRAM[p][a+1] == last[1] && b.VRAM[p][a+2] == last[2] {
				t.Logf("found page %d %03x", p, a)
			}
		}
	}
}
