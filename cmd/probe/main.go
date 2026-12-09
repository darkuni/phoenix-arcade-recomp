// probe is a development tool: it runs Phoenix headless and logs the sound
// latches, or dumps RAM snapshots for finding the stats.
package main

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/darkuni/phoenix-arcade-recomp/internal/assets"
	"github.com/darkuni/phoenix-arcade-recomp/internal/board"
)

func main() {
	r, err := assets.Load(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	b := board.New(r)
	mode := os.Args[2]
	frames, _ := strconv.Atoi(os.Args[3])
	coin := 300
	if os.Getenv("NOCOIN") != "" {
		coin = 1 << 30
	}
	inf, _ := strconv.ParseUint(os.Getenv("LIVES"), 16, 16) // RAM offset to hold at 3
	var lastA, lastB byte = 0xff, 0xff
	for frame := 0; frame < frames; frame++ {
		b.In0 = 0xff
		switch {
		case frame >= coin && frame < coin+4:
			b.In0 &^= board.InCoin
		case frame >= coin+30 && frame < coin+34:
			b.In0 &^= board.InStart1
		}
		if frame > coin+60 {
			if frame%12 < 3 {
				b.In0 &^= board.InFire
			}
			if frame%400 == 200 {
				b.In0 &^= board.InShield
			}
			if frame%240 < 120 {
				b.In0 &^= board.InLeft
			} else {
				b.In0 &^= board.InRight
			}
		}
		if inf != 0 {
			b.VRAM[0][inf] = 3
			b.VRAM[1][inf] = 3
		}
		b.RunFrame()
		switch mode {
		case "snd":
			if b.Snd.A != lastA || b.Snd.B != lastB {
				fmt.Printf("%6d A %02x B %02x\n", frame, b.Snd.A, b.Snd.B)
				lastA, lastB = b.Snd.A, b.Snd.B
			}
		case "ram":
			if frame%60 == 0 {
				fmt.Printf("F%d %d ", frame, b.Page)
				for p := 0; p < 2; p++ {
					for i := 0; i < 0x1000; i++ {
						fmt.Printf("%02x", b.VRAM[p][i])
					}
				}
				fmt.Println()
			}
		}
	}
}
