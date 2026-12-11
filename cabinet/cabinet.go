// Package cabinet is Phoenix as an ebiten.Game that other programs can run:
// the standalone phoenix command and the MonroeWorld's Arcade++ collection
// both use it. Update returns ebiten.Termination when the player quits (in a
// host, Esc first ends a game in progress, back to the title screen).
//
// Phoenix - Amstar and Centuri's 1980 arcade game, running natively in Go in a widescreen
// layout, with the Phoenix+ statistics and the PCB's DIP switches on screen.
//
// The game needs the original ROM set (phoenix.zip) for its program, graphics,
// sound program and colour PROMs; none of the original data is bundled with this
// program.
//
// Controls: left / right move, Z / Space / Left Ctrl fire, X / Left Alt /
// Down shield, 5 coin, 1 / 2 start, L widescreen / original upright,
// P Phoenix+ panels, Tab DIP switches, F3 reset, F11 full screen, Esc quit.
package cabinet

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/darkuni/phoenix-arcade-recomp/internal/hiscore"
	"image"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/darkuni/phoenix-arcade-recomp/internal/achieve"
	"github.com/darkuni/phoenix-arcade-recomp/internal/assets"
	"github.com/darkuni/phoenix-arcade-recomp/internal/board"
	"github.com/darkuni/phoenix-arcade-recomp/internal/dipui"
	"github.com/darkuni/phoenix-arcade-recomp/internal/stats"
	"github.com/darkuni/phoenix-arcade-recomp/internal/video"
)

// Name is the game's title; ROMZips the MAME sets it can use.
const Name = "Phoenix"

var ROMZips = []string{"phoenix.zip"}

// Cabinet is the game, ready for ebiten.RunGame.
type Cabinet struct {
	b      *board.Board
	gfx    *board.Gfx
	raw    *image.RGBA
	up     *image.RGBA
	hud    *image.RGBA
	dipImg *image.RGBA // the DIP switch screen has its own 384 x 216 canvas
	land   *image.RGBA
	screen *ebiten.Image
	coin   int
	view   int // 0 widescreen, 1 original upright
	plus   bool
	pad    padTracker
	ring   *ring
	tr     *stats.Tracker
	hi     *hiscore.Table // the high-score table, kept between sessions
	ach    *achieve.Engine
	run    achRun // this game's achievement progress
	frames int
	toast  string
	toastT int

	// DIP switch screen
	dip      *dipui.Screen
	hoverBtn bool
	prevNav  [5]bool
	dipMX    int
	dipMY    int

	// where the last picture went on the window, for mouse clicks
	k, ox, oy float64
	mouseX    int
	mouseY    int
	idle      int
	player    *audio.Player
	// embedded: running inside a host program (Arcade++)
	embedded bool
}

// ring is a small stereo sample FIFO between the emulation and the audio device.
type ring struct {
	mu  sync.Mutex
	buf []float32
	max int
}

func (r *ring) write(s []float32) {
	r.mu.Lock()
	r.buf = append(r.buf, s...)
	if over := len(r.buf) - r.max; over > 0 { // keep latency under 250 ms
		r.buf = r.buf[over&^1:]
	}
	r.mu.Unlock()
}

// Read streams the FIFO as 16-bit stereo little-endian samples.
func (r *ring) Read(out []byte) (int, error) {
	n := len(out) / 4
	r.mu.Lock()
	for i := 0; i < n; i++ {
		var lv, rv float32
		if len(r.buf) >= 2 {
			lv, rv = r.buf[0], r.buf[1]
			r.buf = r.buf[2:]
		}
		l, rr := int16(lv*30000), int16(rv*30000)
		out[4*i], out[4*i+1] = byte(l), byte(uint16(l)>>8)
		out[4*i+2], out[4*i+3] = byte(rr), byte(uint16(rr)>>8)
	}
	r.mu.Unlock()
	return n * 4, nil
}

func (a *Cabinet) say(s string) { a.toast, a.toastT = s, 120 }

// canvas converts a window position to canvas pixels.
func (a *Cabinet) canvas(x, y int) (int, int) {
	if a.k == 0 {
		return -1, -1
	}
	return int((float64(x) - a.ox) / a.k), int((float64(y) - a.oy) / a.k)
}

func (a *Cabinet) updateDips(pd padState) {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyTab) || pd.dips || pd.b {
		a.dip.Open = false
		return
	}
	cx, cy := ebiten.CursorPosition()
	mx, my := a.canvas(cx, cy)
	if cx != a.dipMX || cy != a.dipMY {
		a.dipMX, a.dipMY = cx, cy
		a.dip.Hover(mx, my)
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		a.dip.ClickAt(mx, my)
	}
	for _, id := range inpututil.AppendJustPressedTouchIDs(nil) {
		a.dip.ClickAt(a.canvas(ebiten.TouchPosition(id)))
	}
	k := inpututil.IsKeyJustPressed
	nav := [5]bool{pd.left, pd.right, pd.up, pd.down, pd.a}
	edge := func(i int) bool { return nav[i] && !a.prevNav[i] }
	switch {
	case k(ebiten.KeyLeft) || k(ebiten.KeyUp) || edge(0) || edge(2):
		a.dip.Move(-1)
	case k(ebiten.KeyRight) || k(ebiten.KeyDown) || edge(1) || edge(3):
		a.dip.Move(1)
	}
	if k(ebiten.KeyEnter) || k(ebiten.KeySpace) || edge(4) {
		a.dip.Activate()
	}
	a.prevNav = nav
}

func (a *Cabinet) Update() error {
	pd := a.pad.poll()
	if pd.quit {
		return a.quit()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF3) || pd.reset {
		a.dip.Reset()
	}
	// show the mouse pointer only while it is being used
	cx, cy := ebiten.CursorPosition()
	if cx != a.mouseX || cy != a.mouseY || a.dip.Open || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		a.idle = 0
	} else {
		a.idle++
	}
	a.mouseX, a.mouseY = cx, cy
	if a.idle > 120 {
		ebiten.SetCursorMode(ebiten.CursorModeHidden)
	} else {
		ebiten.SetCursorMode(ebiten.CursorModeVisible)
	}

	in := byte(0xff)
	if a.dip.Open {
		a.updateDips(pd)
	} else {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			return a.quit()
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyTab) || pd.dips {
			a.dip.Open, a.dip.Focus = true, -1
			if pd.dips {
				a.dip.Focus = 0
			}
			a.prevNav = [5]bool{pd.left, pd.right, pd.up, pd.down, pd.a}
		}
		a.hoverBtn = false
		if a.view == 0 {
			mx, my := a.canvas(cx, cy)
			on := dipui.In(DipButton, mx, my) && !a.tr.Active
			a.hoverBtn = on && a.idle < 120
			if on && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
				a.dip.Open, a.dip.Focus = true, -1
			}
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyL) || pd.view {
			a.view = (a.view + 1) % 2
			a.saveSettings()
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyP) || pd.plus {
			a.plus = !a.plus
			if a.plus {
				a.say("PHOENIX+ ON")
			} else {
				a.say("PHOENIX+ OFF")
			}
			a.saveSettings()
		}
		down := ebiten.IsKeyPressed
		// 2-way stick: left wins a tie
		switch {
		case down(ebiten.KeyLeft) || pd.left:
			in &^= board.InLeft
		case down(ebiten.KeyRight) || pd.right:
			in &^= board.InRight
		}
		if down(ebiten.KeyZ) || down(ebiten.KeySpace) || down(ebiten.KeyControlLeft) || pd.fire {
			in &^= board.InFire
		}
		if down(ebiten.KeyX) || down(ebiten.KeyAltLeft) || down(ebiten.KeyDown) || pd.bomb || pd.down {
			in &^= board.InShield
		}
		if down(ebiten.Key1) || pd.start1 {
			in &^= board.InStart1
		}
		if down(ebiten.Key2) || pd.start2 {
			in &^= board.InStart2
		}
		if inpututil.IsKeyJustPressed(ebiten.Key5) || pd.coin {
			a.coin = 4
		}
		if a.coin > 0 {
			in &^= board.InCoin
			a.coin--
		}
	}
	a.b.In0 = in

	a.b.RunFrame()
	a.ring.write(a.b.DrainSamples())
	a.tr.Frame()
	a.updateAchievements()
	a.hi.Frame()
	a.frames++
	if a.toastT > 0 {
		a.toastT--
	}
	if a.frames%600 == 0 {
		a.saveStats()
	}
	return nil
}

func (a *Cabinet) Draw(screen *ebiten.Image) {
	var img *image.RGBA
	switch {
	case a.dip.Open:
		a.dip.Frames = a.frames
		a.dip.Draw(a.dipImg)
		img = a.dipImg
	case a.view == 0:
		a.b.RenderField(a.gfx, a.raw)
		board.Rotate(a.raw, a.up)
		a.b.RenderHUD(a.gfx, a.raw)
		board.Rotate(a.raw, a.hud)
		video.Landscape(a.land, a.up, a.hud)
		if a.plus {
			stats.DrawPanels(a.land, a.tr)
		}
		a.dip.DrawButton(a.land, DipButton, a.hoverBtn, a.tr.Active)
		a.drawAchievements(a.land, true)
		img = a.land
	default:
		a.b.Render(a.gfx, a.raw)
		board.Rotate(a.raw, a.up)
		a.drawAchievements(a.up, false)
		img = a.up
	}
	if a.toastT > 0 {
		stats.DrawToast(img, a.toast)
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if a.screen == nil || a.screen.Bounds().Dx() != w || a.screen.Bounds().Dy() != h {
		a.screen = ebiten.NewImage(w, h)
	}
	a.screen.WritePixels(img.Pix)
	sw, sh := screen.Bounds().Dx(), screen.Bounds().Dy()
	k := min(float64(sw)/float64(w), float64(sh)/float64(h))
	if k >= 1 {
		k = float64(int(k))
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(k, k)
	a.ox, a.oy = (float64(sw)-k*float64(w))/2, (float64(sh)-k*float64(h))/2
	a.k = k
	op.GeoM.Translate(a.ox, a.oy)
	screen.DrawImage(a.screen, op)
}

func (a *Cabinet) Layout(outW, outH int) (int, int) {
	// work in device pixels so the picture can be scaled by whole numbers
	s := ebiten.Monitor().DeviceScaleFactor()
	return int(float64(outW) * s), int(float64(outH) * s)
}

// DipButton is where the DIP SWITCHES button sits in the left bar.
var DipButton = dipui.Rect{X: 3, Y: video.LandH - 19, W: video.SideW - 7, H: 16}

// ---- settings ----------------------------------------------------------------

type settings struct {
	View int
	Plus bool
	DSW0 *int
}

func configFile(name string) string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "phoenix", name)
}

func (a *Cabinet) saveSettings() {
	f := configFile("settings.json")
	if f == "" {
		return
	}
	d0 := int(a.b.DSW0)
	d, _ := json.MarshalIndent(settings{View: a.view, Plus: a.plus, DSW0: &d0}, "", " ")
	_ = os.MkdirAll(filepath.Dir(f), 0o755)
	_ = os.WriteFile(f, d, 0o644)
}

func loadSettings() settings {
	s := settings{View: 0, Plus: true}
	if f := configFile("settings.json"); f != "" {
		if d, err := os.ReadFile(f); err == nil {
			_ = json.Unmarshal(d, &s)
		}
	}
	if s.View < 0 || s.View > 1 {
		s.View = 0
	}
	return s
}

func (a *Cabinet) saveStats() {
	if f := configFile("stats.json"); f != "" && a.tr.Dirty {
		_ = os.MkdirAll(filepath.Dir(f), 0o755)
		_ = a.tr.Save(f)
	}
}

// ---- ROM lookup ------------------------------------------------------------------

func searchDirs() []string {
	dirs := []string{"."}
	if exe, err := os.Executable(); err == nil {
		d := filepath.Dir(exe)
		dirs = append(dirs, d, filepath.Join(d, "roms"), filepath.Join(d, "..", "Resources"), filepath.Join(d, "..", "..", ".."))
	}
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, home)
	}
	return dirs
}

// FindROMs returns the ROM sets it can find next to the program, in a
// "roms" folder there, the working directory or home.
func FindROMs() []string {
	var out []string
	seen := map[string]bool{}
	for _, d := range searchDirs() {
		for _, n := range ROMZips {
			c, _ := filepath.Abs(filepath.Join(d, n))
			if seen[c] {
				continue
			}
			if _, err := os.Stat(c); err == nil {
				seen[c] = true
				out = append(out, c)
			}
		}
	}
	return out
}

func romProblem(err error, paths []string) string {
	var me *assets.MissingError
	switch {
	case len(paths) == 0:
		return "ROM set not found.\n\nPut phoenix.zip next to\nphoenix.exe, or drag the zip\nonto the exe."
	case errors.As(err, &me):
		m := "Found:\n"
		for _, p := range paths {
			m += "  " + filepath.Base(p) + "\n"
		}
		m += "\nbut these files are missing:\n"
		for i, n := range me.Missing {
			m += " " + n
			if i%4 == 3 {
				m += "\n"
			}
		}
		return m
	}
	return fmt.Sprintf("Could not load the ROMs:\n%v", err)
}

// Options for New.
type Options struct {
	// ROMPaths are the ROM zips; empty searches the usual places (FindROMs).
	ROMPaths []string
	// Classic: the plain original, upright and no read-outs. Plus forces the
	// widescreen Phoenix+ view. Neither: the remembered view.
	Classic, Plus bool
	// Audio is the host's audio context. Nil makes one at board.SampleRate.
	Audio *audio.Context
	// Embedded means a host owns the window.
	Embedded bool
}

// New loads the ROMs, boots the machine and starts its sound. A ROM problem
// comes back as an error whose text explains it.
func New(opt Options) (*Cabinet, error) {
	paths := opt.ROMPaths
	if len(paths) == 0 {
		paths = FindROMs()
	}
	roms, err := assets.Load(paths...)
	if err != nil {
		return nil, errors.New(romProblem(err, paths))
	}
	ctx := opt.Audio
	if ctx == nil {
		ctx = audio.NewContext(board.SampleRate)
	}
	b := board.New(roms)
	// the board runs at 60.6 Hz and the window at 60: make the sound fill
	// exactly one window frame per board frame (a 1% slower, lower game,
	// with no gaps or overruns in the audio)
	b.SetRate(int(float64(ctx.SampleRate()) * board.FrameHz / 60))
	st := loadSettings()
	if opt.Classic {
		st.View, st.Plus = 1, false
	} else if opt.Plus {
		st.View, st.Plus = 0, true
	}
	if st.DSW0 != nil {
		b.DSW0 = byte(*st.DSW0)
	}
	a := &Cabinet{
		b:        b,
		gfx:      board.NewGfx(roms.BG[:], roms.FG[:], roms.PROM[:]),
		raw:      image.NewRGBA(image.Rect(0, 0, board.RawW, board.RawH)),
		up:       image.NewRGBA(image.Rect(0, 0, video.ScreenW, video.ScreenH)),
		hud:      image.NewRGBA(image.Rect(0, 0, video.ScreenW, video.ScreenH)),
		dipImg:   image.NewRGBA(image.Rect(0, 0, dipui.CanvasW, dipui.CanvasH)),
		land:     image.NewRGBA(image.Rect(0, 0, video.LandW, video.LandH)),
		ring:     &ring{max: ctx.SampleRate() / 2},
		view:     st.View,
		plus:     st.Plus,
		tr:       stats.New(),
		embedded: opt.Embedded,
	}
	a.ach = achieve.New(achievementGame, achievementList, ctx)
	{
		mem := a.b.VRAM[0][:] // MAME hiscore.dat's phoenix entry
		a.hi = hiscore.New("phoenix",
			hiscore.Region{Mem: mem, Off: 0x389, Len: 0x3, Start: 0x00, End: 0x00},
			hiscore.Region{Mem: mem, Off: 0x1e1, Len: 0x1, Start: 0x20, End: 0x20},
			hiscore.Region{Mem: mem, Off: 0x1c1, Len: 0x1, Start: 0x20, End: 0x20},
			hiscore.Region{Mem: mem, Off: 0x1a1, Len: 0x1, Start: 0x20, End: 0x20},
			hiscore.Region{Mem: mem, Off: 0x181, Len: 0x1, Start: 0x20, End: 0x20},
			hiscore.Region{Mem: mem, Off: 0x161, Len: 0x1, Start: 0x20, End: 0x20},
			hiscore.Region{Mem: mem, Off: 0x141, Len: 0x1, Start: 0x20, End: 0x20},
			hiscore.Region{Mem: mem, Off: 0x381, Len: 0x3, Start: 0x00, End: 0x00},
			hiscore.Region{Mem: mem, Off: 0x301, Len: 0x1, Start: 0x20, End: 0x20},
			hiscore.Region{Mem: mem, Off: 0x2e1, Len: 0x1, Start: 0x20, End: 0x20},
			hiscore.Region{Mem: mem, Off: 0x2c1, Len: 0x1, Start: 0x20, End: 0x20},
			hiscore.Region{Mem: mem, Off: 0x2a1, Len: 0x1, Start: 0x20, End: 0x20},
			hiscore.Region{Mem: mem, Off: 0x281, Len: 0x1, Start: 0x20, End: 0x20},
			hiscore.Region{Mem: mem, Off: 0x261, Len: 0x1, Start: 0x20, End: 0x20},
			hiscore.Region{Mem: mem, Off: 0x385, Len: 0x3, Start: 0x00, End: 0x00},
			hiscore.Region{Mem: mem, Off: 0x0c1, Len: 0x1, Start: 0x20, End: 0x20},
			hiscore.Region{Mem: mem, Off: 0x0a1, Len: 0x1, Start: 0x20, End: 0x20},
			hiscore.Region{Mem: mem, Off: 0x081, Len: 0x1, Start: 0x20, End: 0x20},
			hiscore.Region{Mem: mem, Off: 0x061, Len: 0x1, Start: 0x20, End: 0x20},
			hiscore.Region{Mem: mem, Off: 0x041, Len: 0x1, Start: 0x20, End: 0x20},
			hiscore.Region{Mem: mem, Off: 0x021, Len: 0x1, Start: 0x20, End: 0x20})
	}
	a.dip = dipui.New(board.DIPSpec, func(i int) byte {
		return b.DSW0
	}, func(i int, v byte) {
		b.DSW0 = v
	})
	a.dip.OnReset, a.dip.Changed, a.dip.Say = b.Reset, a.saveSettings, a.say
	if f := configFile("stats.json"); f != "" {
		a.tr.Load(f)
	}
	a.tr.Attach(b)
	a.player, err = ctx.NewPlayer(a.ring)
	if err != nil {
		return nil, err
	}
	a.player.SetBufferSize(70 * time.Millisecond)
	a.player.Play()
	return a, nil
}

// WindowSize is the window size the standalone program opens with.
func WindowSize() (int, int) { return video.LandW * 3, video.LandH * 3 }

// Close stops the sound and saves statistics and settings.
func (a *Cabinet) Close() {
	if a.player != nil {
		a.player.Pause()
		_ = a.player.Close()
		a.player = nil
	}
	a.saveStats()
	a.saveSettings()
}

// quit is Esc or the Select+Start hold. Standalone it closes the program. In
// a host it first ends a game in progress with a PCB reset, which brings the
// title screen back; from the title screen it hands control back to the host.
func (a *Cabinet) quit() error {
	if a.embedded && a.tr.Active {
		a.b.Reset()
		a.tr.Active = false
		return nil
	}
	return ebiten.Termination
}
