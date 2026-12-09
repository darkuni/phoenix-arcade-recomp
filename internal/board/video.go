package board

import (
	"image"
	"image/color"
)

// The picture: two 32 x 32 maps of 8 x 8 tiles on a 256 x 208 raster; the
// monitor is turned 90 degrees, so the player sees it 208 wide, 256 tall.
const (
	RawW    = 256
	RawH    = 208
	ScreenW = RawH
	ScreenH = RawW
)

// Gfx is the decoded graphics and colours.
type Gfx struct {
	BG, FG  [256][64]byte
	Palette [256]color.RGBA
}

func decode(r []byte, dst *[256][64]byte) {
	for c := 0; c < 256; c++ {
		for y := 0; y < 8; y++ {
			lo, hi := r[c*8+y], r[0x800+c*8+y]
			for x := 0; x < 8; x++ {
				dst[c][y*8+x] = (hi>>x&1)<<1 | lo>>x&1
			}
		}
	}
}

// NewGfx decodes the tiles and the colour PROMs. Each gun has two
// open-collector bits into 100 ohm up / 270 ohm down: the high bit through
// 1 ohm (off or on), the low bit through 270 ohm (dim or bright).
func NewGfx(bg, fg, prom []byte) *Gfx {
	g := &Gfx{}
	decode(bg, &g.BG)
	decode(fg, &g.FG)
	level := func(hi, lo byte) float64 {
		gnd := 1 / 270.0
		if lo == 0 {
			gnd += 1 / 270.0
		}
		if hi == 0 {
			gnd += 1 / 1.0
		}
		r := 1 / gnd
		return 5 * r / (100 + r)
	}
	var v [256][3]float64
	lo, hi := 1e9, -1e9
	for i := 0; i < 256; i++ {
		col := i&0x60 | (i>>1&1)<<4 | (i&1)<<3 | (i>>4&1)<<2 | (i>>3&1)<<1 | i>>2&1
		p0, p1 := prom[col], prom[0x100+col]
		v[i] = [3]float64{
			level(p1&1, p0&1),
			level(p1>>2&1, p0>>2&1),
			level(p1>>1&1, p0>>1&1),
		}
		for _, x := range v[i] {
			lo, hi = min(lo, x), max(hi, x)
		}
	}
	for i := range v {
		n := func(x float64) uint8 { return uint8((x-lo)/(hi-lo)*255 + 0.5) }
		g.Palette[i] = color.RGBA{n(v[i][0]), n(v[i][1]), n(v[i][2]), 255}
	}
	return g
}

// Render draws the frame into dst (RawW x RawH, unrotated).
func (b *Board) Render(g *Gfx, dst *image.RGBA) { b.render(g, dst, false, false) }

// RenderField draws the frame without the text in the reserve-ship / COIN
// row (the third front-layer column), which the widescreen layout shows in
// the side bars. Only text tiles go: the birds and the back layer stay.
func (b *Board) RenderField(g *Gfx, dst *image.RGBA) { b.render(g, dst, false, true) }

// textTile reports whether a front-layer tile code is a letter, digit or
// the reserve-ship mark.
func textTile(code byte) bool { return code != 0 && (code < 0x30 || code == 0x7f) }

func (b *Board) render(g *Gfx, dst *image.RGBA, hud, field bool) {
	ram := &b.VRAM[b.Page]
	bank := int(b.PalBank) << 4
	for y := 0; y < RawH; y++ {
		row, ty := y>>3*32, (y&7)*8
		o := dst.PixOffset(0, y)
		for x := 0; x < RawW; x++ {
			bx := (x + int(b.Scroll)) & 0xff
			code := ram[0x800+row+bx>>3]
			c := g.Palette[(int(code>>5)|bank)*4+int(g.BG[code][ty+bx&7])]
			if hud {
				c = color.RGBA{0, 0, 0, 255}
			}
			code = ram[row+x>>3]
			if field && x>>3 == 2 && textTile(code) {
				code = 0
			}
			if pen := g.FG[code][ty+x&7]; pen != 0 {
				c = g.Palette[(int(code>>5)|8|bank)*4+int(pen)]
			}
			p := dst.Pix[o+4*x : o+4*x+4 : o+4*x+4]
			p[0], p[1], p[2], p[3] = c.R, c.G, c.B, 255
		}
	}
}

// RenderHUD draws the front layer only (the read-outs are front tiles; the
// stars behind them are the back layer).
func (b *Board) RenderHUD(g *Gfx, dst *image.RGBA) { b.render(g, dst, true, false) }

// Rotate turns the raw frame the way the monitor shows it (90 degrees
// clockwise): src is RawW x RawH, dst ScreenW x ScreenH.
func Rotate(src, dst *image.RGBA) {
	for y := 0; y < ScreenH; y++ {
		for x := 0; x < ScreenW; x++ {
			so := src.PixOffset(y, RawH-1-x)
			do := dst.PixOffset(x, y)
			copy(dst.Pix[do:do+4], src.Pix[so:so+4])
		}
	}
}
