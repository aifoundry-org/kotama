// Copyright (c) The kotama Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build maxion

package cmd

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/usbarmory/tamago-example/shell"

	soc "github.com/usbarmory/tamago/soc/aifoundry/etsoc1/maxion"
)

func smpPC(i int) uintptr
func smpCall(pc uintptr, a0 uint64, a1 uint64) uint64

// shared test area: lock word, counter on the next cache line
var setArea []uint64

var smpArea struct {
	_    [64]byte
	lock uint32
	_    [60]byte
	ctr  uint64
	_    [56]byte
	own  [8]uint64 // one shared line, a word per hart
	_    [64]byte
}

func init() {
	shell.Add(shell.Cmd{
		Name:    "smptest",
		Args:    3,
		Pattern: regexp.MustCompile(`^smptest (amoadd|lrsc|lock|lrst|st|lrset|set) (\d+) (\d+)$`),
		Syntax:  "<amoadd|lrsc|lock|lrst|st|lrset|set> <harts> <iterations>",
		Help:    "raw multi-hart atomics test on parked harts (+ hart 0)",
		Fn:      smptestCmd,
	})
}

func smptestCmd(_ *shell.Interface, arg []string) (string, error) {
	var res bytes.Buffer

	harts, _ := strconv.Atoi(arg[1])
	n, _ := strconv.ParseUint(arg[2], 10, 64)

	if harts < 1 || harts > 4 {
		return "", fmt.Errorf("harts must be 1-4")
	}

	pc := smpPC(map[string]int{"amoadd": 0, "lrsc": 1, "lock": 2, "lrst": 3, "st": 4, "lrset": 5, "set": 6}[arg[0]])

	addr := uint64(uintptr(unsafe.Pointer(&smpArea.ctr)))
	if arg[0] == "lock" {
		addr = uint64(uintptr(unsafe.Pointer(&smpArea.lock)))
	}

	atomic.StoreUint32(&smpArea.lock, 0)
	atomic.StoreUint64(&smpArea.ctr, 0)

	own := arg[0] == "lrst" || arg[0] == "st"
	set := arg[0] == "lrset" || arg[0] == "set"

	if set && setArea == nil {
		setArea = make([]uint64, (1<<20)/8)
	}

	setBase := uintptr(0)
	if set {
		setBase = (uintptr(unsafe.Pointer(&setArea[0])) + 0x3ffff) &^ 0x3ffff
	}

	setWord := func(off uintptr) *uint64 { return (*uint64)(unsafe.Pointer(setBase + off)) }

	hartAddr := func(h int) uint64 {
		if set {
			atomic.StoreUint64(setWord(uintptr(h)*0x10000), 0)
			atomic.StoreUint64(setWord(0x40000), 0)
			return uint64(setBase + uintptr(h)*0x10000)
		}
		if own {
			atomic.StoreUint64(&smpArea.own[h], 0)
			return uint64(uintptr(unsafe.Pointer(&smpArea.own[h])))
		}
		return addr
	}


	// all addresses (and test words reset) before any hart starts
	addrs := make([]uint64, harts)
	for h := range addrs {
		addrs[h] = hartAddr(h)
	}

	seq := make([]uint64, harts)
	start := time.Now()

	for h := 1; h < harts; h++ {
		s, err := soc.PostTask(h, pc, addrs[h], n)

		if err != nil {
			return "", fmt.Errorf("hart %d: %v", h, err)
		}

		seq[h] = s
	}

	r0 := smpCall(pc, addrs[0], n)
	t0 := time.Since(start)

	fmt.Fprintf(&res, "hart 0: result %d (%v)\n", r0, t0)

	for h := 1; h < harts; h++ {
		r, err := soc.WaitTask(h, seq[h], 60*time.Second)
		fmt.Fprintf(&res, "hart %d: result %d %v\n", h, r, err)
	}

	el := time.Since(start)
	got := atomic.LoadUint64(&smpArea.ctr)

	if set {
		got = 0
		for h := 0; h < harts; h++ {
			got += atomic.LoadUint64(setWord(uintptr(h) * 0x10000))
		}
		y := atomic.LoadUint64(setWord(0x40000))
		fmt.Fprintf(&res, "own X total %d, shared Y %d (want %d each)\n", got, y, uint64(harts)*n)
		if y != uint64(harts)*n {
			got = 0
		}
	}

	if own {
		got = 0
		for h := 0; h < harts; h++ {
			got += atomic.LoadUint64(&smpArea.own[h])
		}
	}
	want := uint64(harts) * n

	fmt.Fprintf(&res, "%s %d harts x %d: counter %d, want %d, lost %d: %s (%v, %.1f ns/op/hart)\n",
		arg[0], harts, n, got, want, int64(want)-int64(got),
		map[bool]string{true: "PASS", false: "FAIL"}[got == want], el, float64(el.Nanoseconds())/float64(n))

	return res.String(), nil
}

func b2u(b bool) uint64 {
	if b {
		return 1
	}
	return 0
}
