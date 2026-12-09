// Package video lays Phoenix's picture out for the window: the original
// upright screen, or the widescreen layout that moves the score rows from
// the top of the tube into the side bars, with the Phoenix+ stats.
package video

import (
	"image"
	"image/color"
)

// Upright picture: 208 wide, 256 tall (the monitor is turned on its side).
const (
	ScreenW = 208
	ScreenH = 256
)

// Widescreen: the 208 x 240 play field (upright rows 16..255, below the two
// score rows) in the middle of a 426 x 240 (16:9) canvas, with a 109 pixel
// bar either side. The reserve-ship / COIN row stays part of the field (the
// birds fly through it); only its text moves to the bars.
const (
	LandW    = 426
	LandH    = 240
	SideW    = 109
	FieldTop = 16
	FieldH   = 240
	FieldY   = 0
	RightX   = SideW + ScreenW
)

// HUD pieces of the upright picture.
var (
	HudP1   = Rect{0, 0, 72, 16}   // SCORE1 and the score
	HudHigh = Rect{64, 0, 88, 16}  // HI-SCORE
	HudP2   = Rect{144, 0, 64, 16} // SCORE2 and the score
	HudL1   = Rect{24, 16, 16, 8}  // player 1's reserve ships
	HudCoin = Rect{80, 16, 48, 8}  // COIN nn
	HudL2   = Rect{168, 16, 16, 8} // player 2's reserve ships
)

// Top and bottom of the free space in each bar, for the stats.
const (
	LeftTop, LeftBottom   = 34, LandH - 24
	RightTop, RightBottom = 34, LandH - 36
)

// Landscape builds the widescreen picture. up is the field (drawn without
// the reserve-ship / COIN text), hud the front layer alone, which the
// read-outs are lifted from.
func Landscape(dst, up, hud *image.RGBA) {
	frame(dst, up)
	l1, r0 := SideW-1, RightX+1
	clipBlit(dst, hud, HudP1, 8, 4, 0, l1)
	clipBlit(dst, hud, HudL1, 8+24, 21, 0, l1)
	// player 2 level with player 1; the high score and COIN at the bottom
	clipBlit(dst, hud, HudP2, RightX+14, 4, r0, LandW)
	clipBlit(dst, hud, HudL2, RightX+14+24, 21, r0, LandW)
	clipBlit(dst, hud, HudHigh, RightX+6, LandH-32, r0, LandW)
	clipBlit(dst, hud, HudCoin, RightX+6+16, LandH-14, r0, LandW)
	dividers(dst)
}

// Rect is a rectangle in pixels.
type Rect struct{ X, Y, W, H int }

// Fill paints a rectangle.
func Fill(dst *image.RGBA, r Rect, c color.RGBA) {
	for y := r.Y; y < r.Y+r.H; y++ {
		o := dst.PixOffset(r.X, y)
		for x := 0; x < r.W; x++ {
			dst.Pix[o+4*x], dst.Pix[o+4*x+1], dst.Pix[o+4*x+2], dst.Pix[o+4*x+3] = c.R, c.G, c.B, c.A
		}
	}
}

// Blit copies src rectangle r to (dx, dy) in dst.
func Blit(dst, src *image.RGBA, r Rect, dx, dy int) {
	for y := 0; y < r.H; y++ {
		so := src.PixOffset(r.X, r.Y+y)
		do := dst.PixOffset(dx, dy+y)
		copy(dst.Pix[do:do+r.W*4], src.Pix[so:so+r.W*4])
	}
}

// clipBlit copies src rectangle r to (dx, dy), keeping it inside the bar
// x0 .. x1-1.
func clipBlit(dst, src *image.RGBA, r Rect, dx, dy, x0, x1 int) {
	if dx < x0 {
		r.X += x0 - dx
		r.W -= x0 - dx
		dx = x0
	}
	if dx+r.W > x1 {
		r.W = x1 - dx
	}
	if r.W > 0 {
		Blit(dst, src, r, dx, dy)
	}
}

var (
	black   = color.RGBA{0, 0, 0, 255}
	divider = color.RGBA{30, 40, 90, 255}
)

// frame clears the canvas, places the play field and draws the dividers'
// background; the caller adds the read-outs, then dividers().
func frame(dst, up *image.RGBA) {
	Fill(dst, Rect{0, 0, LandW, LandH}, black)
	Blit(dst, up, Rect{0, FieldTop, ScreenW, FieldH}, SideW, FieldY)
}

func dividers(dst *image.RGBA) {
	Fill(dst, Rect{SideW - 1, 0, 1, LandH}, divider)
	Fill(dst, Rect{RightX, 0, 1, LandH}, divider)
}
