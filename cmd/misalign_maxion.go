// Copyright (c) The kotama Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build maxion

package cmd

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"unsafe"

	"github.com/usbarmory/tamago-example/shell"

	soc "github.com/usbarmory/tamago/soc/aifoundry/etsoc1/maxion"
)

var misMem [64]byte

func init() {
	shell.Add(shell.Cmd{
		Name: "misalign",
		Help: "misaligned load/store emulation self-test",
		Fn:   misalignCmd,
	})
}

type misLoad struct {
	name   string
	width  int
	signed bool
	fn     func(uintptr) uint64
}

type misStore struct {
	name  string
	width int
	fn    func(uintptr, uint64)
}

func misalignCmd(_ *shell.Interface, _ []string) (string, error) {
	var res bytes.Buffer

	loads := []misLoad{
		{"c.ld", 8, false, misLDC}, {"ld", 8, false, misLD},
		{"c.lw", 4, true, misLWC}, {"lw", 4, true, misLW},
		{"lwu(c)", 4, false, misLWUC}, {"lwu", 4, false, misLWU},
		{"lh(c)", 2, true, misLHC}, {"lh", 2, true, misLH},
		{"lhu(c)", 2, false, misLHUC}, {"lhu", 2, false, misLHU},
	}
	stores := []misStore{
		{"c.sd", 8, misSDC}, {"sd", 8, misSD},
		{"c.sw", 4, misSWC}, {"sw", 4, misSW},
		{"sh(c)", 2, misSHC}, {"sh", 2, misSH},
	}

	base := uintptr(unsafe.Pointer(&misMem[0]))
	base = (base + 15) &^ 15
	off0 := int(base - uintptr(unsafe.Pointer(&misMem[0])))

	n0 := soc.Misaligned()
	ops, fail := 0, 0

	for _, l := range loads {
		for off := 0; off < 8; off++ {
			for i := range misMem {
				misMem[i] = byte(0x80 + i*7)
			}
			b := misMem[off0+off : off0+off+8]
			var want uint64
			switch l.width {
			case 8:
				want = binary.LittleEndian.Uint64(b)
			case 4:
				want = uint64(binary.LittleEndian.Uint32(b))
				if l.signed {
					want = uint64(int64(int32(want)))
				}
			case 2:
				want = uint64(binary.LittleEndian.Uint16(b))
				if l.signed {
					want = uint64(int64(int16(want)))
				}
			}
			got := l.fn(base + uintptr(off))
			ops++
			if got != want {
				fail++
				fmt.Fprintf(&res, "FAIL %-6s +%d got %#x want %#x\n", l.name, off, got, want)
			}
		}
	}

	for _, s := range stores {
		for off := 0; off < 8; off++ {
			for i := range misMem {
				misMem[i] = 0xee
			}
			v := uint64(0x8877665544332211)
			s.fn(base+uintptr(off), v)
			ops++
			for i := 0; i < 16; i++ {
				want := byte(0xee)
				if i >= off && i < off+s.width {
					want = byte(v >> (8 * (i - off)))
				}
				if misMem[off0+i] != want {
					fail++
					fmt.Fprintf(&res, "FAIL %-6s +%d byte %d = %#x want %#x\n", s.name, off, i, misMem[off0+i], want)
					break
				}
			}
		}
	}

	fmt.Fprintf(&res, "misalign: %d ops, %d failures, %d emulated (trap layer total %d)\n", ops, fail, soc.Misaligned()-n0, soc.Misaligned())

	return res.String(), nil
}
