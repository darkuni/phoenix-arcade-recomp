package cabinet

import (
	"github.com/darkuni/phoenix-arcade-recomp/internal/achieve"
	"github.com/darkuni/phoenix-arcade-recomp/internal/board"
)

// Phoenix's achievements mirror the RetroAchievements arcade set (7
// achievements, 63 points), which plays on default settings. Two of its
// descriptions could not be read when this was written: "Advanced Pilot" and
// "Another Chance" are filled in to fit the set and its points total.
const achievementGame = "phoenix"

var achievementList = []achieve.Def{
	{ID: 1, Title: "Flying Journey Has Started", Desc: "Defeat the boss and complete loop 1", Points: 5, Kind: "progression"},
	{ID: 2, Title: "Advanced Pilot", Desc: "Defeat the boss and complete loop 3", Points: 25},
	{ID: 3, Title: "Mediocre Pilot", Desc: "Defeat the boss and complete loop 5", Points: 10},
	{ID: 4, Title: "Another Chance", Desc: "Earn a bonus ship", Points: 5},
	{ID: 5, Title: "Simple Score", Desc: "Hold 20,000 or more points", Points: 3},
	{ID: 6, Title: "Pew Pew Points", Desc: "Hold 100,000 or more points", Points: 5},
	{ID: 7, Title: "Shot Enthusiast", Desc: "Hold 200,000 or more points", Points: 10},
}

// achRun is what the checks remember during one game.
type achRun struct {
	frames int
	lives  int
}

// stockDIPs: lives and bonus-ship switches at the factory setting (coinage
// doesn't change the game).
func (a *Cabinet) stockDIPs() (bool, string) {
	if a.b.DSW0&0x0f != board.DefaultDSW0&0x0f {
		return false, "ACHIEVEMENTS NEED FACTORY DIP SWITCHES"
	}
	return true, ""
}

func (a *Cabinet) checkAchievements() {
	// reserve ships: a rise of one, once the game is under way, is a
	// bonus ship
	lives := int(a.b.VRAM[0][0x390])
	if a.run.frames > 120 && lives == a.run.lives+1 {
		a.ach.Unlock(4)
	}
	a.run.lives = lives
	a.run.frames++
	loops := a.tr.Game.Motherships
	if loops >= 1 {
		a.ach.Unlock(1)
	}
	if loops >= 3 {
		a.ach.Unlock(2)
	}
	if loops >= 5 {
		a.ach.Unlock(3)
	}
	switch s := a.tr.Score; {
	case s >= 200000:
		a.ach.Unlock(7)
		fallthrough
	case s >= 100000:
		a.ach.Unlock(6)
		fallthrough
	case s >= 20000:
		a.ach.Unlock(5)
	}
}
