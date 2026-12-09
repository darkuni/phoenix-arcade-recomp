// Package stats is Phoenix+: it watches the game and keeps statistics for
// the widescreen side bars (this game and all time).
package stats

import (
	"encoding/json"
	"os"

	"github.com/darkuni/phoenix-arcade-recomp/internal/board"
)

// RAM the tracker reads, in video RAM page 0 (player 1's page).
const (
	ramGame  = 0x3a2 // 1 from a paid start until the attract mode returns
	ramScore = 0x381 // player 1 score, 3 bytes BCD, high byte first
	ramLives = 0x390 // ships in reserve
)

// Counts are totals for this game or for all time.
type Counts struct {
	Games       int
	Shots       int
	Hits        int // score awards
	Shields     int
	Motherships int
	ShipsLost   int
	BestScore   int
}

// Tracker follows the game.
type Tracker struct {
	b      *board.Board
	Active bool // a real (not attract-mode) game is running
	Game   Counts
	Life   Counts
	Score  int
	Dirty  bool // Life changed and should be saved
	prevIn byte
	lives  int
	tune   byte
}

// New makes a tracker.
func New() *Tracker { return &Tracker{} }

// Attach hooks the tracker onto a board (again after a new board).
func (t *Tracker) Attach(b *board.Board) { t.b = b }

func bcd(b byte) int { return int(b>>4)*10 + int(b&15) }

func (t *Tracker) add(f func(c *Counts)) {
	f(&t.Game)
	f(&t.Life)
	t.Dirty = true
}

// Frame updates the tracker once per frame, after the board ran it.
func (t *Tracker) Frame() {
	if t.b == nil {
		return
	}
	r := &t.b.VRAM[0]
	playing := r[ramGame] == 1
	if playing && !t.Active {
		t.Game = Counts{}
		t.Score = bcd(r[ramScore])*10000 + bcd(r[ramScore+1])*100 + bcd(r[ramScore+2])
		t.lives = int(r[ramLives])
		t.tune = t.b.Snd.B >> 6
		t.Life.Games++
		t.Dirty = true
	}
	t.Active = playing
	in := t.b.In0
	pressed := t.prevIn &^ in
	t.prevIn = in
	if !playing {
		return
	}
	if pressed&board.InFire != 0 {
		t.add(func(c *Counts) { c.Shots++ })
	}
	if pressed&board.InShield != 0 {
		t.add(func(c *Counts) { c.Shields++ })
	}
	if tune := t.b.Snd.B >> 6; tune != t.tune {
		t.tune = tune
		if tune == 2 { // Fur Elise: a mothership destroyed
			t.add(func(c *Counts) { c.Motherships++ })
		}
	}
	if l := int(r[ramLives]); l < t.lives {
		t.add(func(c *Counts) { c.ShipsLost += t.lives - l })
		t.lives = l
	} else {
		t.lives = l
	}
	score := bcd(r[ramScore])*10000 + bcd(r[ramScore+1])*100 + bcd(r[ramScore+2])
	if d := score - t.Score; d > 0 && d < 10000 {
		t.add(func(c *Counts) { c.Hits++ })
	}
	t.Score = score
	if t.Score > t.Game.BestScore {
		t.Game.BestScore = t.Score
	}
	if t.Score > t.Life.BestScore {
		t.Life.BestScore = t.Score
		t.Dirty = true
	}
}

// HitRate is hits per shot, per mille.
func HitRate(c Counts) int {
	if c.Shots > 0 {
		return min(1000, c.Hits*1000/c.Shots)
	}
	return 0
}

// Save writes the all-time counts.
func (t *Tracker) Save(file string) error {
	d, err := json.MarshalIndent(t.Life, "", " ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(file, d, 0o644); err != nil {
		return err
	}
	t.Dirty = false
	return nil
}

// Load reads the all-time counts.
func (t *Tracker) Load(file string) {
	if d, err := os.ReadFile(file); err == nil {
		_ = json.Unmarshal(d, &t.Life)
	}
}
