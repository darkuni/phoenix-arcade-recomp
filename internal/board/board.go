// Package board is the Phoenix PCB (Amstar / Centuri, 1980): an 8085 at
// 2.75 MHz, two 32 x 32 tile layers (the back one scrolling sideways) in two
// pages of video RAM that double as work RAM, colour PROMs, and the
// discrete sound board with its MM6221AA tune chip.
package board

import (
	"github.com/darkuni/phoenix-arcade-recomp/internal/assets"
	"github.com/darkuni/phoenix-arcade-recomp/internal/i8085"
)

// Timing: an 11 MHz crystal; 5.5 MHz pixel clock, 352 x 256 pixels a frame
// (61.03 Hz); the 8085 divides its 5.5 MHz input by two.
const (
	CPUHz       = 2750000
	LinesPerFrm = 256
	CyclesPerLn = 176 // 352 pixels at 5.5 MHz in 8085 cycles
	FrameHz     = 5500000.0 / (352 * 256)
	vblankLine  = 208
)

// IN0 bits (active low). The joystick and buttons are multiplexed in the
// top nibble.
const (
	InCoin   = 0x01
	InStart1 = 0x02
	InStart2 = 0x04
	InFire   = 0x10
	InRight  = 0x20
	InLeft   = 0x40
	InShield = 0x80
)

// Board is the whole machine.
type Board struct {
	ROM *assets.ROMs
	CPU i8085.CPU

	// VRAM is the two pages at 0x4000: foreground tiles at 0x000, the
	// background at 0x800, work RAM in the gaps.
	VRAM [2][0x1000]byte
	Page int

	In0  byte // active low
	DSW0 byte // switches 1-7; bit 7 is the vblank line

	PalBank byte
	Scroll  byte
	line    int

	Snd *Sound

	Hook   func(pc uint16)
	Frames uint64
	frame  uint64
}

// DefaultDSW0: 3 lives, 3K / 30K, 1 coin 1 credit.
const DefaultDSW0 = 0x60

// New builds the board around a ROM set and powers it on.
func New(r *assets.ROMs) *Board {
	b := &Board{ROM: r, DSW0: DefaultDSW0, In0: 0xff}
	b.CPU.Bus = bus{b}
	b.Snd = NewSound()
	b.Reset()
	return b
}

// Reset is the PCB reset: the CPU restarts; RAM keeps its contents.
func (b *Board) Reset() {
	b.CPU.Reset()
	b.frame = b.CPU.Cycles
}

// PowerOn clears the RAM as well.
func (b *Board) PowerOn() {
	b.VRAM = [2][0x1000]byte{}
	b.Reset()
}

// RAM is the current page (for the stats).
func (b *Board) RAM() *[0x1000]byte { return &b.VRAM[b.Page] }

// RunFrame runs one video frame (256 lines).
func (b *Board) RunFrame() {
	start := b.frame
	for line := 0; line < LinesPerFrm; line++ {
		b.line = line
		target := start + uint64(line+1)*CyclesPerLn
		for b.CPU.Cycles < target {
			if b.Hook != nil {
				b.Hook(b.CPU.PC)
			}
			b.CPU.Step()
		}
	}
	b.frame = start + LinesPerFrm*CyclesPerLn
	b.Snd.Advance(float64(LinesPerFrm*CyclesPerLn) / CPUHz)
	b.Frames++
}

// now is the time into the current frame, in seconds (for the sound
// latches, so a write lands where it happened in the frame).
func (b *Board) now() float64 {
	return float64(b.CPU.Cycles-b.frame) / CPUHz
}

type bus struct{ b *Board }

func (m bus) Read(a uint16) byte {
	b := m.b
	switch {
	case a < 0x4000:
		return b.ROM.Main[a]
	case a < 0x5000:
		return b.VRAM[b.Page][a&0xfff]
	case a >= 0x7000 && a < 0x7400:
		return b.In0
	case a >= 0x7800 && a < 0x7c00:
		v := b.DSW0 & 0x7f
		if b.line < vblankLine { // vblank reads high during the blank
			v |= 0x80
		}
		return v
	}
	return 0xff
}

func (m bus) Write(a uint16, v byte) {
	b := m.b
	switch {
	case a < 0x4000:
	case a < 0x5000:
		b.VRAM[b.Page][a&0xfff] = v
	case a < 0x5400:
		b.Page = int(v & 1)
		b.PalBank = v >> 1 & 1
	case a >= 0x5800 && a < 0x5c00:
		b.Scroll = v
	case a >= 0x6000 && a < 0x6400:
		b.Snd.WriteA(b.now(), v)
	case a >= 0x6800 && a < 0x6c00:
		b.Snd.WriteB(b.now(), v)
	}
}

func (m bus) In(byte) byte   { return 0xff }
func (m bus) Out(byte, byte) {}

// SetRate sets the sound output rate.
func (b *Board) SetRate(r int) { b.Snd.SetRate(r) }

// DrainSamples returns the stereo samples made since the last call.
func (b *Board) DrainSamples() []float32 { return b.Snd.Drain() }
