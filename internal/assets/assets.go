// Package assets loads Phoenix's ROM set (MAME "phoenix") from the player's
// own zip files. None of Amstar's / Centuri's data is part of this program.
package assets

import (
	"archive/zip"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"
)

// ROMs is the board's ROM content, laid out the way the hardware sees it.
type ROMs struct {
	Main [0x4000]byte // ic45..ic52
	BG   [0x1000]byte // ic23 ic24
	FG   [0x1000]byte // ic39 ic40
	PROM [0x200]byte  // palette low bits, high bits
}

type part struct {
	names []string // first match wins; names are compared without dashes
	dst   func(r *ROMs) []byte
	size  int
}

func main(at int) func(r *ROMs) []byte { return func(r *ROMs) []byte { return r.Main[at:] } }

var parts = []part{
	{[]string{"ic45"}, main(0x0000), 0x800},
	{[]string{"ic46"}, main(0x0800), 0x800},
	{[]string{"ic47"}, main(0x1000), 0x800},
	{[]string{"ic48"}, main(0x1800), 0x800},
	{[]string{"h5ic49.5a"}, main(0x2000), 0x800},
	{[]string{"h6ic50.6a"}, main(0x2800), 0x800},
	{[]string{"h7ic51.7a"}, main(0x3000), 0x800},
	{[]string{"h8ic52.8a"}, main(0x3800), 0x800},
	{[]string{"ic23.3d"}, func(r *ROMs) []byte { return r.BG[0x000:] }, 0x800},
	{[]string{"ic24.4d"}, func(r *ROMs) []byte { return r.BG[0x800:] }, 0x800},
	{[]string{"b1ic39.3b"}, func(r *ROMs) []byte { return r.FG[0x000:] }, 0x800},
	{[]string{"b2ic40.4b"}, func(r *ROMs) []byte { return r.FG[0x800:] }, 0x800},
	{[]string{"mmi6301.ic40"}, func(r *ROMs) []byte { return r.PROM[0x000:] }, 0x100},
	{[]string{"mmi6301.ic41"}, func(r *ROMs) []byte { return r.PROM[0x100:] }, 0x100},
}

// MissingError lists the ROM files that could not be found.
type MissingError struct{ Missing []string }

func (e *MissingError) Error() string {
	return "missing ROM files: " + strings.Join(e.Missing, " ")
}

// Load reads the ROMs from one or more zips; files are matched by name, so a
// set can be spread over several zips.
func Load(paths ...string) (*ROMs, error) {
	files := map[string][]byte{}
	for _, p := range paths {
		zr, err := zip.OpenReader(p)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(p), err)
		}
		for _, f := range zr.File {
			rc, err := f.Open()
			if err != nil {
				continue
			}
			b, err := io.ReadAll(rc)
			rc.Close()
			if err == nil {
				files[strings.ReplaceAll(strings.ToLower(filepath.Base(f.Name)), "-", "")] = b
			}
		}
		zr.Close()
	}
	r := &ROMs{}
	var missing []string
	for _, pt := range parts {
		var b []byte
		for _, n := range pt.names {
			if f, ok := files[n]; ok && len(f) >= pt.size {
				b = f
				break
			}
		}
		if b == nil {
			missing = append(missing, pt.names[0])
			continue
		}
		copy(pt.dst(r)[:pt.size], b[:pt.size])
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return nil, &MissingError{missing}
	}
	return r, nil
}
