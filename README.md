# Phoenix+

Amstar / Centuri's 1980 **Phoenix**, running natively in Go - not an
emulator front end: the board (8085 CPU, the two tile layers, colour PROMs)
is rebuilt in this program, with a widescreen layout and the **Phoenix+**
statistics in the side bars. Press P for the plain original, L for the
original upright picture.

Part of [MonroeWorld's Arcade++](https://github.com/darkuni/monroeworld-arcade-plus-plus).

## The sound

Phoenix has no sound chip for its effects: they come from 555 timers,
counters, RC networks and a noise shift register, plus an MM6221AA melody
chip for the two tunes. Phoenix+ models that board at component level
rather than playing samples:

- **Effect 1** (shield, bird explosions, the siren on the Phoenix waves, the
  mothership): an op-amp RC network swings the control voltage of a 555
  whose edges clock a preset counter.
- **Effect 2** (the birds' flapping, hits): two slow 555s and a 100 uF
  capacitor wobble the control voltage of a third. On the egg / big-bird
  waves the game switches in the large timing capacitors, which gives
  those waves their slow, heavy flapping.
- **Noise** (laser, explosions): two envelope capacitors set the rate of a
  555 that clocks an 18-bit shift register.
- Everything meets in the board's resistor / capacitor mixer before the
  amplifier, and the melody chip plays the theme and Fur Elise on top.

The 555 timings are solved exactly (each threshold crossing is computed,
not stepped) at four times the output rate, so the pitch glides and
warbles come through clean. Component values follow MAME's discrete model
of the board, which was checked against real PCBs.

## ROMs

None of the original data is included. Put your own `phoenix.zip` (MAME's
`phoenix` set) next to the program, in a `roms` folder there, or drag it
onto the exe.

## Phoenix+

- **This game:** score, shots, hits, hit rate, shields used, motherships
  destroyed and ships lost.
- **All time:** games, best score and the same totals.
- **DIP switches** on screen (Tab, the button in the left bar, or the left
  stick click), with the settings from MAME's driver; saved with your
  settings.

## Controls

| | Keyboard | Gamepad |
| --- | --- | --- |
| Move | Left / Right | D-pad / left stick |
| Fire | Z / Space / Left Ctrl | A |
| Shield | X / Left Alt / Down | B or down |
| Coin | 5 | Select |
| Start | 1 / 2 | Start / X or Y |
| Phoenix+ on / off | P | Left bumper |
| View | L | Right bumper |
| DIP switches | Tab | Left stick click |
| Reset | F3 | Right stick click |
| Full screen | F11 | |
| Quit | Esc | Hold Select + Start |

## Building

`go build ./cmd/phoenix` (Linux needs `libgl1-mesa-dev xorg-dev
libasound2-dev`). Publishing a GitHub release builds Windows, Linux (SteamOS)
and macOS and attaches them.
