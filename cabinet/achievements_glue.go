package cabinet

import (
	"github.com/darkuni/phoenix-arcade-recomp/internal/achieve"
	"github.com/darkuni/phoenix-arcade-recomp/internal/stats"
	"github.com/darkuni/phoenix-arcade-recomp/internal/video"
	"image"
)

// Achievement is one of the game's achievements (see achievements.go).
type Achievement = achieve.Def

// AchievementGame is the game's key in the shared progress file.
const AchievementGame = achievementGame

// Achievements is the game's achievement list, for front ends.
func Achievements() []Achievement { return append([]Achievement(nil), achievementList...) }

// updateAchievements runs once per frame, after the board and the stats.
func (a *Cabinet) updateAchievements() {
	ok, why := a.stockDIPs()
	a.ach.SetEligible(ok, why)
	if a.tr.Active {
		a.checkAchievements()
	} else {
		a.run = achRun{}
	}
	a.ach.Frame()
}

// drawAchievements adds the unlock pop-up to the picture and, between
// games, why achievements are off (at the foot of the play field).
func (a *Cabinet) drawAchievements(img *image.RGBA, wide bool) {
	x0 := 0
	if wide {
		x0 = video.SideW
	}
	if s := a.ach.Status(); s != "" && !a.tr.Active {
		w := stats.TextWidth(s, 1)
		stats.DrawText(img, x0+(video.ScreenW-w)/2, img.Bounds().Dy()-8, s, stats.ColDim, 1)
	}
	a.ach.DrawToast(img, x0, video.ScreenW)
}
