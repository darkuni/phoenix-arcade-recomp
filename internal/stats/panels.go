package stats

import (
	"fmt"
	"image"
	"image/color"

	"github.com/darkuni/phoenix-arcade-recomp/internal/video"
)

var (
	ColLabel = color.RGBA{120, 200, 255, 255}
	ColValue = color.RGBA{255, 255, 255, 255}
	ColHot   = color.RGBA{255, 220, 60, 255}
	ColDim   = color.RGBA{120, 130, 150, 255}
	colDark  = color.RGBA{40, 45, 70, 255}
	colPink  = color.RGBA{255, 120, 170, 255}
)

func num(n int) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func pct(pm int) string { return fmt.Sprintf("%d.%d%%", pm/10, pm%10) }

// bar draws a small progress bar, full = w pixels.
func bar(dst *image.RGBA, x, y, w int, frac float64, c color.RGBA) {
	video.Fill(dst, video.Rect{X: x, Y: y, W: w, H: 3}, colDark)
	frac = max(0, min(1, frac))
	if n := int(frac*float64(w) + 0.5); n > 0 {
		video.Fill(dst, video.Rect{X: x, Y: y, W: n, H: 3}, c)
	}
}

// DrawPanels draws the Phoenix+ read-outs in the side bars of the
// widescreen picture: this game on the left, all time on the right.
func DrawPanels(dst *image.RGBA, t *Tracker) {
	const lx, rx = 6, video.RightX + 6
	w := video.SideW - 12
	y := 8
	line := func(x int, label, val string, c color.RGBA) {
		DrawText(dst, x, y, label, ColLabel, 1)
		DrawText(dst, x+w-TextWidth(val, 1), y, val, c, 1)
		y += 10
	}
	DrawText(dst, lx, y, "PHOENIX+", colPink, 2)
	y += 18
	DrawText(dst, lx, y, "THIS GAME", ColHot, 1)
	y += 12
	g := t.Game
	if !t.Active {
		DrawText(dst, lx, y, "INSERT COIN", ColDim, 1)
		y += 12
	}
	line(lx, "SCORE", num(t.Score), ColValue)
	line(lx, "SHOTS", num(g.Shots), ColValue)
	line(lx, "HITS", num(g.Hits), ColValue)
	line(lx, "HIT RATE", pct(HitRate(g)), ColValue)
	line(lx, "SHIELDS", num(g.Shields), ColValue)
	line(lx, "MOTHERSHIPS", num(g.Motherships), ColValue)
	line(lx, "SHIPS LOST", num(g.ShipsLost), ColValue)

	y = 26
	DrawText(dst, rx, y, "ALL TIME", ColHot, 1)
	y += 12
	l := t.Life
	line(rx, "GAMES", num(l.Games), ColValue)
	line(rx, "BEST SCORE", num(l.BestScore), ColHot)
	line(rx, "SHOTS", num(l.Shots), ColValue)
	line(rx, "HITS", num(l.Hits), ColValue)
	line(rx, "HIT RATE", pct(HitRate(l)), ColValue)
	line(rx, "SHIELDS", num(l.Shields), ColValue)
	line(rx, "MOTHERSHIPS", num(l.Motherships), ColHot)
	line(rx, "SHIPS LOST", num(l.ShipsLost), ColValue)
}

// DrawToast shows a short message at the bottom centre of a picture.
func DrawToast(dst *image.RGBA, s string) {
	b := dst.Bounds()
	w := TextWidth(s, 1)
	x := (b.Dx() - w) / 2
	y := b.Dy() - 30
	for yy := y - 3; yy < y+8; yy++ {
		for xx := x - 4; xx < x+w+4; xx++ {
			if image.Pt(xx, yy).In(b) {
				dst.SetRGBA(xx, yy, color.RGBA{0, 0, 0, 255})
			}
		}
	}
	DrawText(dst, x, y, s, ColHot, 1)
}
