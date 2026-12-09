package i8085

import (
	"os"
	"strings"
	"testing"
)

type ram struct{ m [65536]byte }

func (r *ram) Read(a uint16) byte     { return r.m[a] }
func (r *ram) Write(a uint16, v byte) { r.m[a] = v }
func (r *ram) In(byte) byte           { return 0 }
func (r *ram) Out(byte, byte)         {}

func runCPM(t *testing.T, name string, limit uint64) string {
	d, err := os.ReadFile("/tmp/tests8080/cpu_tests/" + name)
	if err != nil {
		t.Skip(err)
	}
	m := &ram{}
	copy(m.m[0x100:], d)
	m.m[5] = 0xc9
	c := &CPU{Bus: m, I8080: true}
	c.PC = 0x100
	var out strings.Builder
	for c.Cycles < limit {
		if c.PC == 5 {
			switch c.C {
			case 2:
				out.WriteByte(c.E)
			case 9:
				for a := c.DE(); m.m[a] != '$'; a++ {
					out.WriteByte(m.m[a])
				}
			}
		}
		if c.PC == 0 {
			break
		}
		c.Step()
	}
	return out.String()
}

func TestTST8080(t *testing.T) { t.Log(runCPM(t, "TST8080.COM", 1e8)) }
func TestPRE(t *testing.T)     { t.Log(runCPM(t, "8080PRE.COM", 1e8)) }
func TestCPUTEST(t *testing.T) { t.Log(runCPM(t, "CPUTEST.COM", 1e10)) }
func TestEXM(t *testing.T) {
	if os.Getenv("EXM") == "" {
		t.Skip("slow")
	}
	t.Log(runCPM(t, "8080EXM.COM", 1e11))
}
