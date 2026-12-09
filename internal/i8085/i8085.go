// Package i8085 is an Intel 8085A interpreter (the 8080 instruction set
// plus RIM / SIM), with the 8085's cycle counts. Interrupts are not wired:
// the boards it runs here poll their inputs.
package i8085

import "math/bits"

// Bus is the CPU's view of memory and I/O.
type Bus interface {
	Read(a uint16) byte
	Write(a uint16, v byte)
	In(p byte) byte
	Out(p byte, v byte)
}

// Flags.
const (
	FS  = 0x80
	FZ  = 0x40
	FK  = 0x20 // undocumented X5
	FH  = 0x10 // auxiliary carry
	FP  = 0x04
	FV  = 0x02 // undocumented overflow
	FC  = 0x01
	f_1 = 0x00
)

// CPU is the register file.
type CPU struct {
	A, F, B, C, D, E, H, L byte
	SP, PC                 uint16
	IE                     bool
	IM                     byte // SIM mask bits
	Halted                 bool
	Cycles                 uint64
	Bus                    Bus
	// I8080 makes the flags behave as on an 8080 (for the CPU tests).
	I8080 bool
}

var cycles = [256]byte{
	4, 10, 7, 6, 4, 4, 7, 4, 10, 10, 7, 6, 4, 4, 7, 4,
	7, 10, 7, 6, 4, 4, 7, 4, 10, 10, 7, 6, 4, 4, 7, 4,
	4, 10, 16, 6, 4, 4, 7, 4, 10, 10, 16, 6, 4, 4, 7, 4,
	4, 10, 13, 6, 10, 10, 10, 4, 10, 10, 13, 6, 4, 4, 7, 4,
	4, 4, 4, 4, 4, 4, 7, 4, 4, 4, 4, 4, 4, 4, 7, 4,
	4, 4, 4, 4, 4, 4, 7, 4, 4, 4, 4, 4, 4, 4, 7, 4,
	4, 4, 4, 4, 4, 4, 7, 4, 4, 4, 4, 4, 4, 4, 7, 4,
	7, 7, 7, 7, 7, 7, 5, 7, 4, 4, 4, 4, 4, 4, 7, 4,
	4, 4, 4, 4, 4, 4, 7, 4, 4, 4, 4, 4, 4, 4, 7, 4,
	4, 4, 4, 4, 4, 4, 7, 4, 4, 4, 4, 4, 4, 4, 7, 4,
	4, 4, 4, 4, 4, 4, 7, 4, 4, 4, 4, 4, 4, 4, 7, 4,
	4, 4, 4, 4, 4, 4, 7, 4, 4, 4, 4, 4, 4, 4, 7, 4,
	6, 10, 7, 7, 9, 12, 7, 12, 6, 10, 7, 6, 9, 9, 7, 12,
	6, 10, 7, 10, 9, 12, 7, 12, 6, 10, 7, 10, 9, 7, 7, 12,
	6, 10, 7, 16, 9, 12, 7, 12, 6, 6, 7, 4, 9, 10, 7, 12,
	6, 10, 7, 4, 9, 12, 7, 12, 6, 6, 7, 4, 9, 7, 7, 12,
}

var zsp [256]byte

func init() {
	for i := 0; i < 256; i++ {
		v := byte(0)
		if i == 0 {
			v |= FZ
		}
		if i&0x80 != 0 {
			v |= FS
		}
		if bits.OnesCount8(byte(i))&1 == 0 {
			v |= FP
		}
		zsp[i] = v
	}
}

// Reset starts the CPU at address 0 with interrupts off.
func (c *CPU) Reset() {
	c.PC = 0
	c.IE = false
	c.Halted = false
	c.IM = 0x07
}

func (c *CPU) rd(a uint16) byte    { return c.Bus.Read(a) }
func (c *CPU) wr(a uint16, v byte) { c.Bus.Write(a, v) }
func (c *CPU) fetch() byte         { v := c.rd(c.PC); c.PC++; return v }
func (c *CPU) fetch16() uint16     { l := c.fetch(); return uint16(l) | uint16(c.fetch())<<8 }
func (c *CPU) BC() uint16          { return uint16(c.B)<<8 | uint16(c.C) }
func (c *CPU) DE() uint16          { return uint16(c.D)<<8 | uint16(c.E) }
func (c *CPU) HL() uint16          { return uint16(c.H)<<8 | uint16(c.L) }
func (c *CPU) setBC(v uint16)      { c.B, c.C = byte(v>>8), byte(v) }
func (c *CPU) setDE(v uint16)      { c.D, c.E = byte(v>>8), byte(v) }
func (c *CPU) setHL(v uint16)      { c.H, c.L = byte(v>>8), byte(v) }
func (c *CPU) push(v uint16)       { c.SP--; c.wr(c.SP, byte(v>>8)); c.SP--; c.wr(c.SP, byte(v)) }
func (c *CPU) pop() uint16 {
	l := c.rd(c.SP)
	c.SP++
	h := c.rd(c.SP)
	c.SP++
	return uint16(l) | uint16(h)<<8
}
func (c *CPU) rd16(a uint16) uint16 { return uint16(c.rd(a)) | uint16(c.rd(a+1))<<8 }

func (c *CPU) reg(i byte) byte {
	switch i & 7 {
	case 0:
		return c.B
	case 1:
		return c.C
	case 2:
		return c.D
	case 3:
		return c.E
	case 4:
		return c.H
	case 5:
		return c.L
	case 6:
		return c.rd(c.HL())
	}
	return c.A
}

func (c *CPU) setReg(i, v byte) {
	switch i & 7 {
	case 0:
		c.B = v
	case 1:
		c.C = v
	case 2:
		c.D = v
	case 3:
		c.E = v
	case 4:
		c.H = v
	case 5:
		c.L = v
	case 6:
		c.wr(c.HL(), v)
	default:
		c.A = v
	}
}

func (c *CPU) cond(i byte) bool {
	switch i & 7 {
	case 0:
		return c.F&FZ == 0
	case 1:
		return c.F&FZ != 0
	case 2:
		return c.F&FC == 0
	case 3:
		return c.F&FC != 0
	case 4:
		return c.F&FP == 0
	case 5:
		return c.F&FP != 0
	case 6:
		return c.F&FS == 0
	}
	return c.F&FS != 0
}

// add is ADD / ADC (carry 0 or 1).
func (c *CPU) add(v, carry byte) {
	r := uint16(c.A) + uint16(v) + uint16(carry)
	h := (c.A ^ v ^ byte(r)) & FH
	ov := byte(0)
	if (c.A^byte(r))&(v^byte(r))&0x80 != 0 {
		ov = FV
	}
	f := zsp[byte(r)] | h | ov
	if r > 0xff {
		f |= FC
	}
	c.A = byte(r)
	c.F = f | c.k(f)
}

// sub is SUB / SBB / CMP (keep false leaves A alone).
func (c *CPU) sub(v, carry byte, store bool) {
	r := uint16(c.A) - uint16(v) - uint16(carry)
	h := ^(c.A ^ v ^ byte(r)) & FH // the 8085 sets AC as a borrow-less add
	ov := byte(0)
	if (c.A^v)&(c.A^byte(r))&0x80 != 0 {
		ov = FV
	}
	f := zsp[byte(r)] | h | ov
	if r > 0xff {
		f |= FC
	}
	if store {
		c.A = byte(r)
	}
	c.F = f | c.k(f)
}

// k is the 8085's undocumented X5 flag: V xor S (signed compare).
func (c *CPU) k(f byte) byte {
	if (f&FV != 0) != (f&FS != 0) {
		return FK
	}
	return 0
}

func (c *CPU) alu(op, v byte) {
	switch op & 7 {
	case 0:
		c.add(v, 0)
	case 1:
		c.add(v, c.F&FC)
	case 2:
		c.sub(v, 0, true)
	case 3:
		c.sub(v, c.F&FC, true)
	case 4:
		h := byte(FH)
		if c.I8080 {
			h = ((c.A | v) << 1) & FH
		}
		c.A &= v
		c.F = zsp[c.A] | h
	case 5:
		c.A ^= v
		c.F = zsp[c.A]
	case 6:
		c.A |= v
		c.F = zsp[c.A]
	case 7:
		c.sub(v, 0, false)
	}
}

// Step runs one instruction and returns its cycles.
func (c *CPU) Step() int {
	if c.Halted {
		c.Cycles += 4
		return 4
	}
	op := c.fetch()
	n := int(cycles[op])
	switch {
	case op == 0x76:
		c.Halted = true
	case op >= 0x40 && op < 0x80:
		c.setReg(op>>3, c.reg(op))
	case op >= 0x80 && op < 0xc0:
		c.alu(op>>3, c.reg(op))
	default:
		n += c.misc(op)
	}
	c.Cycles += uint64(n)
	return n
}

func (c *CPU) misc(op byte) int {
	switch op {
	case 0x00, 0x08, 0x10, 0x18, 0x28, 0x38, 0xcb, 0xd9, 0xdd, 0xed, 0xfd:
		// NOP, and the undocumented 8085 ops treated as such except the
		// ones below
		switch op {
		case 0x08: // DSUB
			r := uint32(c.HL()) - uint32(c.BC())
			c.F = c.F &^ (FC | FZ)
			if r > 0xffff {
				c.F |= FC
			}
			if uint16(r) == 0 {
				c.F |= FZ
			}
			c.setHL(uint16(r))
		case 0x10: // ARHL
			c.F = c.F&^FC | c.L&1
			c.setHL(uint16(int16(c.HL()) >> 1))
		case 0x18: // RDEL
			v := c.DE()
			c.setDE(v<<1 | uint16(c.F&FC))
			c.F = c.F&^FC | byte(v>>15)
		case 0x28: // LDHI
			c.setDE(c.HL() + uint16(c.fetch()))
		case 0x38: // LDSI
			c.setDE(c.SP + uint16(c.fetch()))
		case 0xd9: // SHLX
			a := c.DE()
			c.wr(a, c.L)
			c.wr(a+1, c.H)
		case 0xed: // LHLX
			c.setHL(c.rd16(c.DE()))
		case 0xdd, 0xfd: // JNX5 / JX5
			a := c.fetch16()
			if (c.F&FK != 0) == (op == 0xfd) {
				c.PC = a
				return 3
			}
		}
	case 0x01:
		c.setBC(c.fetch16())
	case 0x11:
		c.setDE(c.fetch16())
	case 0x21:
		c.setHL(c.fetch16())
	case 0x31:
		c.SP = c.fetch16()
	case 0x02:
		c.wr(c.BC(), c.A)
	case 0x12:
		c.wr(c.DE(), c.A)
	case 0x0a:
		c.A = c.rd(c.BC())
	case 0x1a:
		c.A = c.rd(c.DE())
	case 0x22:
		a := c.fetch16()
		c.wr(a, c.L)
		c.wr(a+1, c.H)
	case 0x2a:
		c.setHL(c.rd16(c.fetch16()))
	case 0x32:
		c.wr(c.fetch16(), c.A)
	case 0x3a:
		c.A = c.rd(c.fetch16())
	case 0x03:
		c.setBC(c.BC() + 1)
	case 0x13:
		c.setDE(c.DE() + 1)
	case 0x23:
		c.setHL(c.HL() + 1)
	case 0x33:
		c.SP++
	case 0x0b:
		c.setBC(c.BC() - 1)
	case 0x1b:
		c.setDE(c.DE() - 1)
	case 0x2b:
		c.setHL(c.HL() - 1)
	case 0x3b:
		c.SP--
	case 0x09, 0x19, 0x29, 0x39:
		var v uint16
		switch op {
		case 0x09:
			v = c.BC()
		case 0x19:
			v = c.DE()
		case 0x29:
			v = c.HL()
		default:
			v = c.SP
		}
		r := uint32(c.HL()) + uint32(v)
		c.F &^= FC
		if r > 0xffff {
			c.F |= FC
		}
		c.setHL(uint16(r))
	case 0x04, 0x0c, 0x14, 0x1c, 0x24, 0x2c, 0x34, 0x3c:
		v := c.reg(op>>3) + 1
		c.setReg(op>>3, v)
		f := c.F&FC | zsp[v]
		if v&0x0f == 0 {
			f |= FH
		}
		if v == 0x80 {
			f |= FV
		}
		c.F = f | c.k(f)
	case 0x05, 0x0d, 0x15, 0x1d, 0x25, 0x2d, 0x35, 0x3d:
		v := c.reg(op>>3) - 1
		c.setReg(op>>3, v)
		f := c.F&FC | zsp[v]
		if v&0x0f != 0x0f {
			f |= FH
		}
		if v == 0x7f {
			f |= FV
		}
		c.F = f | c.k(f)
	case 0x06, 0x0e, 0x16, 0x1e, 0x26, 0x2e, 0x36, 0x3e:
		c.setReg(op>>3, c.fetch())
	case 0x07: // RLC
		c.A = c.A<<1 | c.A>>7
		c.F = c.F&^FC | c.A&1
	case 0x0f: // RRC
		c.F = c.F&^FC | c.A&1
		c.A = c.A>>1 | c.A<<7
	case 0x17: // RAL
		cy := c.A >> 7
		c.A = c.A<<1 | c.F&FC
		c.F = c.F&^FC | cy
	case 0x1f: // RAR
		cy := c.A & 1
		c.A = c.A>>1 | (c.F&FC)<<7
		c.F = c.F&^FC | cy
	case 0x20: // RIM
		c.A = c.IM & 0x0f
		if c.IE {
			c.A |= 0x08
		}
	case 0x30: // SIM
		if c.A&0x08 != 0 {
			c.IM = c.IM&^0x07 | c.A&0x07
		}
	case 0x27: // DAA
		a := c.A
		add := byte(0)
		cy := c.F & FC
		if c.F&FH != 0 || a&0x0f > 9 {
			add = 0x06
		}
		if cy != 0 || a > 0x99 {
			add |= 0x60
			cy = FC
		}
		r := a + add
		f := zsp[r] | cy
		if (a^add^r)&0x10 != 0 {
			f |= FH
		}
		c.A = r
		c.F = f | c.F&(FV|FK)
	case 0x2f: // CMA
		c.A = ^c.A
	case 0x37: // STC
		c.F |= FC
	case 0x3f: // CMC
		c.F ^= FC
	case 0xc3:
		c.PC = c.fetch16()
	case 0xc2, 0xca, 0xd2, 0xda, 0xe2, 0xea, 0xf2, 0xfa:
		a := c.fetch16()
		if c.cond(op >> 3) {
			c.PC = a
			return 3
		}
	case 0xcd:
		a := c.fetch16()
		c.push(c.PC)
		c.PC = a
	case 0xc4, 0xcc, 0xd4, 0xdc, 0xe4, 0xec, 0xf4, 0xfc:
		a := c.fetch16()
		if c.cond(op >> 3) {
			c.push(c.PC)
			c.PC = a
			return 9
		}
	case 0xc9:
		c.PC = c.pop()
	case 0xc0, 0xc8, 0xd0, 0xd8, 0xe0, 0xe8, 0xf0, 0xf8:
		if c.cond(op >> 3) {
			c.PC = c.pop()
			return 6
		}
	case 0xc7, 0xcf, 0xd7, 0xdf, 0xe7, 0xef, 0xf7, 0xff:
		c.push(c.PC)
		c.PC = uint16(op & 0x38)
	case 0xc1:
		c.setBC(c.pop())
	case 0xd1:
		c.setDE(c.pop())
	case 0xe1:
		c.setHL(c.pop())
	case 0xf1:
		v := c.pop()
		c.A, c.F = byte(v>>8), byte(v)
	case 0xc5:
		c.push(c.BC())
	case 0xd5:
		c.push(c.DE())
	case 0xe5:
		c.push(c.HL())
	case 0xf5:
		f := c.F
		if c.I8080 {
			f = f&0xd5 | 0x02
		}
		c.push(uint16(c.A)<<8 | uint16(f))
	case 0xc6, 0xce, 0xd6, 0xde, 0xe6, 0xee, 0xf6, 0xfe:
		c.alu(op>>3, c.fetch())
	case 0xd3:
		c.Bus.Out(c.fetch(), c.A)
	case 0xdb:
		c.A = c.Bus.In(c.fetch())
	case 0xe3: // XTHL
		v := c.rd16(c.SP)
		c.wr(c.SP, c.L)
		c.wr(c.SP+1, c.H)
		c.setHL(v)
	case 0xe9:
		c.PC = c.HL()
	case 0xeb:
		c.D, c.E, c.H, c.L = c.H, c.L, c.D, c.E
	case 0xf3:
		c.IE = false
	case 0xfb:
		c.IE = true
	case 0xf9:
		c.SP = c.HL()
	}
	return 0
}
