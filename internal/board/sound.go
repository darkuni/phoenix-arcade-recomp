package board

import "math"

// The Phoenix sound board, modelled at component level.
//
// Two latches drive it. Latch A (0x6000): bits 0-3 preset the effect 2
// counter, bits 4-5 pick effect 2's timing capacitors, bit 6 and bit 7
// shape the two noise envelopes (C24, C25). Latch B (0x6800): bits 0-3
// preset the effect 1 counter, bit 4 swings effect 1's 555 control voltage,
// bit 5 switches in its low-pass filter, bits 6-7 pick the MM6221AA tune.
//
//   Effect 1 (shield, bird explosion, the siren on the Phoenix waves, the
//   mothership): an RC network on an op-amp sets the control voltage of a
//   555 (47k / 47k / 1n); its falling edges clock a 4-bit preset counter
//   and a toggle, so the pitch is the 555 rate / ((16 - preset) * 2).
//
//   Effect 2 (the birds' flapping, hits): a slow 555 (47k / 100k, 0.01 uF
//   plus 0.47 and 1 uF by latch bits) and a very slow one (510k / 510k /
//   1 uF) are mixed through resistors and a 100 uF capacitor into the
//   control voltage of a third 555 (20k / 20k / 1n), which clocks the
//   second preset counter. The big birds' flapping is that slow 555
//   wobbling the pitch with the large capacitors switched in.
//
//   Noise (laser, explosions): a 555 whose rate the two envelope
//   capacitors set (about 590 Hz to 6.9 kHz) clocks an 18-bit shift
//   register; one envelope gates it straight (effect 3, through 0.1 uF),
//   the other gates a slower, darker copy (effect 4).
//
//   All four go through series capacitors and resistors into one summing
//   node (with the 10k volume pot), and on through a coupling capacitor to
//   the amplifier. The MM6221AA melody chip plays its tunes on top.
//
// The 555s are solved exactly (the time to each threshold crossing is
// computed, not stepped), at four times the output rate, and the square
// waves are integrated over each step, so nothing aliases. Component values
// and the network come from MAME's phoenix_a.cpp (Derrick Renaud's
// discrete model, checked against real boards) and its noise model.

// SampleRate is the default output rate; SetRate changes it.
const SampleRate = 48000

const (
	over   = 4   // internal steps per output sample
	ttl1   = 3.4 // TTL logic 1
	vmax   = 1.0 // envelope full scale
	vccSnd = 5.0
)

// osc555 is a 555 astable with its control pin driven: the capacitor
// charges through ra + rb from cv/2 to cv and discharges through rb.
type osc555 struct {
	ra, rb, c float64
	v         float64 // capacitor voltage
	high      bool    // output
}

// run advances the 555 by dt with control voltage cv. It returns the time
// the output was high and calls fall at each falling edge (time from the
// start of the step).
func (o *osc555) run(dt, cv float64, fall func(t float64)) float64 {
	if cv > vccSnd-0.05 {
		cv = vccSnd - 0.05
	}
	if cv < 0.05 {
		cv = 0.05
	}
	t, hi := 0.0, 0.0
	for t < dt {
		if o.high {
			tau := (o.ra + o.rb) * o.c
			var tc float64
			if o.v >= cv {
				tc = 0
			} else {
				tc = tau * math.Log((vccSnd-o.v)/(vccSnd-cv))
			}
			if t+tc <= dt {
				t += tc
				hi += tc
				o.v = cv
				o.high = false
				if fall != nil {
					fall(t)
				}
				continue
			}
			r := dt - t
			o.v = vccSnd + (o.v-vccSnd)*math.Exp(-r/tau)
			hi += r
			t = dt
		} else {
			tau := o.rb * o.c
			thr := cv / 2
			var tc float64
			if o.v <= thr {
				tc = 0
			} else {
				tc = tau * math.Log(o.v/thr)
			}
			if t+tc <= dt {
				t += tc
				o.v = thr
				o.high = true
				continue
			}
			o.v *= math.Exp(-(dt - t) / tau)
			t = dt
		}
	}
	return hi
}

// note is the preset counter and toggle a 555 clocks (an LS163 and half
// an LS74): the toggle flips every (16 - preset) clocks.
type note struct {
	data   byte
	count  byte
	out    bool
	toggle []float64 // toggle times in the current step
}

func (n *note) clock(t float64) {
	if n.data == 15 {
		return
	}
	n.count++
	if n.count > 15 {
		n.count = n.data
		n.out = !n.out
		n.toggle = append(n.toggle, t)
	}
}

// level is the fraction of the step [0, dt) the toggle was high, from its
// state at the start and the toggle times.
func (n *note) level(dt float64) float64 {
	on := n.out
	if len(n.toggle)%2 == 1 {
		on = !on
	}
	start, acc := 0.0, 0.0
	for _, t := range n.toggle {
		if on {
			acc += t - start
		}
		on = !on
		start = t
	}
	if on {
		acc += dt - start
	}
	n.toggle = n.toggle[:0]
	return acc / dt
}

// rc moves v toward target with time constant tau over dt.
func rc(v, target, tau, dt float64) float64 {
	return target + (v-target)*math.Exp(-dt/tau)
}

type event struct {
	t   float64
	reg byte // 'A' or 'B'
	v   byte
}

// Sound is the whole sound board.
type Sound struct {
	A, B   byte // latches
	la, lb byte // the latches as the sound board has them so far

	rate    float64
	pending float64 // output samples owed (fractional)
	events  []event
	out     []float32

	// effect 1
	cv1   float64
	osc1  osc555
	note1 note
	filt1 float64
	// effect 2
	osc44, osc51, osc50 osc555
	c22                 float64
	note2               note
	// noise
	c24, c25   float64 // envelope levels (0..1), as MAME: C24 inverted
	noiseClk   float64 // phase of the noise 555
	lfsr       uint32
	noiseBit   bool
	slowPhase  float64
	slowBit    bool
	slowSmooth float64
	// mixer
	cap [4]float64 // series coupling capacitor voltages
	hp  float64    // output coupling (C32) state
	hpX float64
	// melody
	mel  melody
	acc  float64
	accN int
}

// NewSound powers the board up.
func NewSound() *Sound {
	s := &Sound{
		osc1:  osc555{ra: 47e3, rb: 47e3, c: 1e-9},
		osc44: osc555{ra: 47e3, rb: 100e3, c: 0.01e-6},
		osc51: osc555{ra: 510e3, rb: 510e3, c: 1e-6},
		osc50: osc555{ra: 20e3, rb: 20e3, c: 1e-9},
		lfsr:  0,
		c24:   vmax, // C24 charged (latch bit 6 low): effect 3 silent
	}
	s.note1.data, s.note2.data = 15, 15
	s.c22 = 2
	s.mel.init()
	s.SetRate(SampleRate)
	return s
}

// SetRate sets the output sample rate.
func (s *Sound) SetRate(r int) { s.rate = float64(r) }

// WriteA latches sound control A at time t into the current frame.
func (s *Sound) WriteA(t float64, v byte) {
	s.A = v
	s.events = append(s.events, event{t, 'A', v})
}

// WriteB latches sound control B.
func (s *Sound) WriteB(t float64, v byte) {
	s.B = v
	s.events = append(s.events, event{t, 'B', v})
}

func (s *Sound) apply(e event) {
	switch e.reg {
	case 'A':
		s.note2.data = e.v & 0x0f
		c := 0.01e-6
		if e.v&0x10 != 0 {
			c += 0.47e-6
		}
		if e.v&0x20 != 0 {
			c += 1e-6
		}
		s.osc44.c = c
		s.la = e.v
	case 'B':
		s.note1.data = e.v & 0x0f
		s.lb = e.v
		s.mel.tune(int(e.v >> 6))
	}
}

// Advance renders dt seconds of sound (one frame), applying the latch
// writes at the times they happened.
func (s *Sound) Advance(dt float64) {
	s.pending += dt * s.rate
	n := int(s.pending)
	s.pending -= float64(n)
	if n <= 0 {
		s.events = s.events[:0]
		return
	}
	step := dt / float64(n*over)
	ev := 0
	for i := 0; i < n*over; i++ {
		t := float64(i) * step
		for ev < len(s.events) && s.events[ev].t <= t {
			s.apply(s.events[ev])
			ev++
		}
		s.acc += s.tick(step)
		s.accN++
		if s.accN == over {
			v := s.acc / over
			s.acc, s.accN = 0, 0
			// output coupling: C32 into the amplifier, about 2 Hz
			y := v - s.hpX + 0.99974*s.hp
			s.hpX, s.hp = v, y
			s.out = append(s.out, float32(y), float32(y))
		}
	}
	for ; ev < len(s.events); ev++ {
		s.apply(s.events[ev])
	}
	s.events = s.events[:0]
}

// Drain returns the stereo samples made since the last call.
func (s *Sound) Drain() []float32 {
	o := s.out
	s.out = nil
	return o
}

// tick runs the board for dt and returns the output.
func (s *Sound) tick(dt float64) float64 {
	// ---- effect 1 ----
	// RCDISC4 type 1: the op-amp settles to 0.55 V quickly (bit 4 high,
	// R22 470 ohm in) or 3.35 V slowly (R23 100k, R24 33k, C7 6.8 uF)
	if s.lb&0x10 != 0 {
		s.cv1 = rc(s.cv1, 0.5534, 461.3*6.8e-6, dt)
	} else {
		s.cv1 = rc(s.cv1, 3.3534, 24812*6.8e-6, dt)
	}
	s.osc1.run(dt, s.cv1, s.note1.clock)
	e1 := s.note1.level(dt)
	var v1 float64
	if s.lb&0x20 != 0 { // filtered, through R19 10k / R20 100k and C5
		s.filt1 = rc(s.filt1, e1*ttl1*100/110, 9091*0.047e-6, dt)
		v1 = s.filt1
	} else {
		s.filt1 = rc(s.filt1, 0, 9091*0.047e-6, dt) // R20 drains C5
		v1 = e1 * ttl1
	}

	// ---- effect 2 ----
	h44 := s.osc44.run(dt, 2.0/3*vccSnd, nil) / dt * 4.0
	h51 := s.osc51.run(dt, 2.0/3*vccSnd, nil) / dt * 4.0
	// junction of R42 / R46 (10k, 5.1k + 5.1k, the 555's 5k / 10k CV divider)
	v35 := (h44/10e3 + h51/10.2e3 + vccSnd/5e3) / (1/10e3 + 1/10.2e3 + 1/5e3 + 1/10e3)
	v36 := (h51 + v35) / 2
	s.c22 = rc(s.c22, v36, 3050.4*100e-6, dt)
	cv50 := (h44/10e3 + s.c22/5.1e3 + vccSnd/5e3) / (1/10e3 + 1/5.1e3 + 1/5e3 + 1/10e3)
	s.osc50.run(dt, cv50, s.note2.clock)
	e2 := s.note2.level(dt)
	lvl2 := ttl1
	if s.la&0x20 != 0 {
		lvl2 = ttl1 / 2
	}
	v2 := e2 * lvl2

	// ---- noise ----
	// C24: bit 6 low charges it through R49 + R51 (1k33), high lets R52
	// (20k) drain it; the effect is the complement. C25: bit 7 high charges
	// through R50 + R53, low drains through R54 (47k).
	if s.la&0x40 == 0 {
		s.c24 = rc(s.c24, vmax, 1330*6.8e-6, dt)
	} else {
		s.c24 = rc(s.c24, 0, 20e3*6.8e-6, dt)
	}
	if s.la&0x80 != 0 {
		s.c25 = rc(s.c25, vmax, 1330*6.8e-6, dt)
	} else {
		s.c25 = rc(s.c25, 0, 47e3*6.8e-6, dt)
	}
	vc24, vc25 := vmax-s.c24, s.c25
	freq := 588 + 6325*(vc24+vc25)/2
	s.noiseClk += freq * dt
	for s.noiseClk >= 1 {
		s.noiseClk--
		// 4006 chain with the XNOR of its last two stages fed back
		if (s.lfsr>>16)&1 == (s.lfsr>>17)&1 {
			s.lfsr = (s.lfsr<<1 | 1) & 0x3ffff
		} else {
			s.lfsr = (s.lfsr << 1) & 0x3ffff
		}
		s.noiseBit = s.lfsr&1 != 0
	}
	s.slowPhase += 400 * dt
	if s.slowPhase >= 1 {
		s.slowPhase -= math.Floor(s.slowPhase)
		s.slowBit = s.noiseBit
	}
	var g3, g4 float64
	if !s.noiseBit {
		g3 = vc24
	}
	if !s.slowBit {
		g4 = vc25
	}
	s.slowSmooth = rc(s.slowSmooth, g4, 1/(2*math.Pi*2500), dt)
	const noiseV = 1.37 // source level that matches MAME's noise mix
	v3, v4 := g3*noiseV, s.slowSmooth*noiseV

	// ---- mixer ----
	// R19 + R21 / C6, R38 + R47 / C31, R67 / C29, R68 / C30 into the node,
	// VR1 10k to ground
	src := [4]float64{v1, v2, v3, v4}
	res := [4]float64{57e3, 30e3, 20e3, 20e3}
	cp := [4]float64{10e-6, 10e-6, 0.1e-6, 10e-6}
	num, den := 0.0, 1/10e3
	for i := range src {
		num += (src[i] - s.cap[i]) / res[i]
		den += 1 / res[i]
	}
	node := num / den
	for i := range src {
		cur := (src[i] - s.cap[i] - node) / res[i]
		s.cap[i] += cur * dt / cp[i]
	}
	// MAME's scaling: node volts * 40000, discrete at 0.6, melody at 0.5
	out := node*40000*0.6/32768 + s.mel.tick(dt)*0.5
	return out * 1.4
}
