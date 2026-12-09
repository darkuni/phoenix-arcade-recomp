// shot runs Kicker headless and saves the picture as PNGs, for checking
// the port without a window: shot phoenix.zip out-prefix frame [frame...]
// SHOT_COIN=frame inserts a coin and starts; SHOT_WAV=file saves the sound.
package main

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"strconv"

	"github.com/darkuni/phoenix-arcade-recomp/internal/assets"
	"github.com/darkuni/phoenix-arcade-recomp/internal/board"
	"github.com/darkuni/phoenix-arcade-recomp/internal/stats"
	"github.com/darkuni/phoenix-arcade-recomp/internal/video"
)

func main() {
	if len(os.Args) < 4 {
		log.Fatal("usage: shot phoenix.zip out-prefix frame...")
	}
	r, err := assets.Load(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	b := board.New(r)
	g := board.NewGfx(r.BG[:], r.FG[:], r.PROM[:])
	raw := image.NewRGBA(image.Rect(0, 0, board.RawW, board.RawH))
	rot := image.NewRGBA(image.Rect(0, 0, board.ScreenW, board.ScreenH))
	coin, _ := strconv.Atoi(os.Getenv("SHOT_COIN"))
	land := image.NewRGBA(image.Rect(0, 0, video.LandW, video.LandH))
	tr := stats.New()
	tr.Attach(b)
	var wav []float32
	var peak float32
	inf, _ := strconv.ParseUint(os.Getenv("LIVES"), 16, 16)
	frame := 0
	for _, a := range os.Args[3:] {
		want, _ := strconv.Atoi(a)
		for ; frame < want; frame++ {
			b.In0 = 0xff
			if coin > 0 {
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
			}
			if inf != 0 {
				b.VRAM[0][inf], b.VRAM[1][inf] = 3, 3
			}
			b.RunFrame()
			tr.Frame()
			s := b.Snd.Drain()
			if os.Getenv("SHOT_WAV") != "" {
				wav = append(wav, s...)
			}
			for _, v := range s {
				if v > peak {
					peak = v
				}
			}
		}
		b.Render(g, raw)
		board.Rotate(raw, rot)
		hud := image.NewRGBA(rot.Bounds())
		b.RenderHUD(g, raw)
		board.Rotate(raw, hud)
		b.RenderField(g, raw)
		board.Rotate(raw, rot)
		video.Landscape(land, rot, hud)
		stats.DrawPanels(land, tr)
		name := fmt.Sprintf("%s%05d.png", os.Args[2], frame)
		f, err := os.Create(name)
		if err != nil {
			log.Fatal(err)
		}
		png.Encode(f, land)
		f.Close()
		fmt.Println(name, "peak", peak, "pc", fmt.Sprintf("%04x", b.CPU.PC))
	}
	if p := os.Getenv("SHOT_WAV"); p != "" {
		f, _ := os.Create(p)
		n := len(wav)
		hdr := []any{[4]byte{'R', 'I', 'F', 'F'}, uint32(36 + n*2), [4]byte{'W', 'A', 'V', 'E'},
			[4]byte{'f', 'm', 't', ' '}, uint32(16), uint16(1), uint16(2), uint32(board.SampleRate),
			uint32(board.SampleRate * 4), uint16(4), uint16(16), [4]byte{'d', 'a', 't', 'a'}, uint32(n * 2)}
		for _, h := range hdr {
			binary.Write(f, binary.LittleEndian, h)
		}
		for _, v := range wav {
			binary.Write(f, binary.LittleEndian, int16(max(-1, min(1, v))*32767))
		}
		f.Close()
	}
}
