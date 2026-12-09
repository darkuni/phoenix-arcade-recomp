package cabinet

import (
	"os"
	"testing"

	"github.com/darkuni/phoenix-arcade-recomp/internal/achieve"
	"github.com/darkuni/phoenix-arcade-recomp/internal/assets"
	"github.com/darkuni/phoenix-arcade-recomp/internal/board"
	"github.com/darkuni/phoenix-arcade-recomp/internal/stats"
)

// TestAchievementsPlay runs a scripted game (reserve ships held at 3) and
// lists what unlocks, and when. ROM: $ROM_ZIP.
func TestAchievementsPlay(t *testing.T) {
	zip := os.Getenv("ROM_ZIP")
	if zip == "" {
		t.Skip("ROM_ZIP not set")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	r, err := assets.Load(zip)
	if err != nil {
		t.Fatal(err)
	}
	b := board.New(r)
	a := &Cabinet{b: b, tr: stats.New()}
	a.tr.Attach(b)
	a.ach = achieve.New(achievementGame, achievementList, nil)
	for f := 0; f < 30000; f++ {
		b.In0 = 0xff
		if f >= 300 && f < 304 {
			b.In0 &^= board.InCoin
		}
		if f >= 330 && f < 334 {
			b.In0 &^= board.InStart1
		}
		if f > 400 {
			if f%12 < 3 {
				b.In0 &^= board.InFire
			}
			if f%400 == 200 {
				b.In0 &^= board.InShield
			}
			if f%240 < 120 {
				b.In0 &^= board.InLeft
			} else {
				b.In0 &^= board.InRight
			}
		}
		if f < 28000 && f%2000 != 0 {
			b.VRAM[0][0x390], b.VRAM[1][0x390] = 3, 3
		}
		b.RunFrame()
		b.DrainSamples()
		a.tr.Frame()
		before := map[int]bool{}
		for _, d := range achievementList {
			before[d.ID] = a.ach.Has(d.ID)
		}
		a.updateAchievements()
		for _, d := range achievementList {
			if a.ach.Has(d.ID) && !before[d.ID] {
				t.Logf("frame %5d score %6d: %s", f, a.tr.Score, d.Title)
			}
		}
	}
	g, n, gp, np := a.ach.Count()
	t.Logf("%d / %d achievements, %d / %d points", g, n, gp, np)
}
