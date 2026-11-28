// Copyright (c) The kotama Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build maxion

package cmd

import (
	"fmt"
	"regexp"
	"unsafe"

	"github.com/usbarmory/tamago-example/shell"
)

func ebreak()
func illegal()

var misBuf [32]byte

// nil dereference target (offset 0x40, as a struct field would be)
var nilAddr uintptr = 0x40

func init() {
	shell.Add(shell.Cmd{
		Name:    "trap",
		Args:    1,
		Pattern: regexp.MustCompile(`^trap (ebreak|illegal|misld|missd|nil|nilsd)$`),
		Syntax:  "<ebreak|illegal|misld|missd|nil|nilsd>",
		Help:    "raise an exception / misaligned access (bring-up test)",
		Fn:      trapCmd,
	})
}

func trapCmd(_ *shell.Interface, arg []string) (string, error) {
	for i := range misBuf {
		misBuf[i] = byte(i)
	}

	p := unsafe.Pointer(uintptr(unsafe.Pointer(&misBuf[8])) + 1)

	switch arg[0] {
	case "ebreak":
		ebreak()
	case "illegal":
		illegal()
	case "misld":
		v := *(*uint64)(p)
		return fmt.Sprintf("misaligned ld @%p = %#016x (want 0x100f0e0d0c0b0a09)", p, v), nil
	case "nil", "nilsd":
		// address from a variable, so that the compiler can't tell
		q := (*uint64)(unsafe.Pointer(nilAddr))
		if arg[0] == "nilsd" {
			*q = 1
			return "nil store returned", nil
		}
		return fmt.Sprintf("nil load returned %#x", *q), nil
	case "missd":
		*(*uint64)(p) = 0x1122334455667788
		return fmt.Sprintf("misaligned sd @%p -> % x", p, misBuf[8:18]), nil
	}

	return "returned", nil
}
