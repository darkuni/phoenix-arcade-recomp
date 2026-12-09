// Package video lays Phoenix's picture out for the window: the original
// upright screen, or the widescreen layout with the Phoenix+ side bars.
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

// Widescreen: the whole upright picture in the middle of a 456 x 256 (16:9)
// canvas, with a 124 pixel bar either side for the Phoenix+ read-outs.
const (
	LandW  = 456
	LandH  = 256
	SideW  = 124
	RightX = SideW + ScreenW
)

// Rect is a rectangle in canvas pixels.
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

var (
	black   = color.RGBA{0, 0, 0, 255}
	divider = color.RGBA{30, 40, 90, 255}
)

// Landscape builds the widescreen picture from the upright one.
func Landscape(dst, up *image.RGBA) {
	Fill(dst, Rect{0, 0, SideW, LandH}, black)
	Fill(dst, Rect{RightX, 0, SideW, LandH}, black)
	for y := 0; y < ScreenH; y++ {
		so := up.PixOffset(0, y)
		do := dst.PixOffset(SideW, y)
		copy(dst.Pix[do:do+ScreenW*4], up.Pix[so:so+ScreenW*4])
	}
	Fill(dst, Rect{SideW - 1, 0, 1, LandH}, divider)
	Fill(dst, Rect{RightX, 0, 1, LandH}, divider)
}
