// Copyright (c) The kotama Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package cmd

import (
	"bytes"
	"fmt"
	"log"
	"regexp"
	"runtime"
	"runtime/debug"
	"strconv"
	"time"
	"unsafe"

	"github.com/usbarmory/tamago-example/shell"
)

const (
	memtestChunk  = 64 << 20
	memtestSmall  = 4 << 20
	memtestMargin = 32 << 20 // left free below the initial stack
)

func init() {
	shell.Add(shell.Cmd{
		Name:    "memtest",
		Args:    1,
		Pattern: regexp.MustCompile(`^memtest(?: (\d+|all))?$`),
		Syntax:  "(<MiB>|all)",
		Help:    "Go heap fill test (address patterns, verified after all writes)",
		Fn:      memtestCmd,
	})
}

func fillWords(b []uint64, seed uint64) {
	a := uint64(uintptr(unsafe.Pointer(&b[0])))

	for i := range b {
		b[i] = (a + uint64(i)*8) ^ seed
	}
}

func checkWords(b []uint64, seed uint64, res *bytes.Buffer, errs *int) {
	a := uint64(uintptr(unsafe.Pointer(&b[0])))

	for i := range b {
		if want := (a + uint64(i)*8) ^ seed; b[i] != want {
			if *errs < 8 {
				fmt.Fprintf(res, "  error @%#x: %#016x != %#016x\n", a+uint64(i)*8, b[i], want)
			}
			*errs += 1
		}
	}
}

func memtestCmd(_ *shell.Interface, arg []string) (string, error) {
	var res bytes.Buffer
	var limit uint64
	var chunks [][]uint64
	var total uint64
	var lo, hi uintptr
	var ms runtime.MemStats

	if arg[0] != "" && arg[0] != "all" {
		n, err := strconv.ParseUint(arg[0], 10, 32)

		if err != nil {
			return "", err
		}

		limit = n << 20
	}

	ramStart, ramEnd := runtime.MemRegion()
	_, dataEnd := runtime.DataRegion()

	gc := debug.SetGCPercent(-1)
	defer debug.SetGCPercent(gc)

	start := time.Now()

	for limit == 0 || total < limit {
		size := uintptr(memtestChunk)

		if limit != 0 && limit-total < uint64(size) {
			size = uintptr(limit - total)
		}

		if hi != 0 && uint64(hi+size+memtestMargin) > ramEnd {
			size = memtestSmall
		}

		if hi != 0 && uint64(hi+size+memtestMargin) > ramEnd {
			break
		}

		b := make([]uint64, size/8)
		p := uintptr(unsafe.Pointer(&b[0]))

		if lo == 0 || p < lo {
			lo = p
		}

		if p+size > hi {
			hi = p + size
		}

		chunks = append(chunks, b)
		total += uint64(size)

		if total%(4<<30) == 0 {
			log.Printf("memtest: allocated %d MiB, top %#x", total>>20, hi)
		}
	}

	alloc := time.Since(start)
	runtime.ReadMemStats(&ms)

	fmt.Fprintf(&res, "RAM %#x-%#x (%d MiB), image end %#x\n", ramStart, ramEnd, (ramEnd-ramStart)>>20, dataEnd)
	fmt.Fprintf(&res, "allocated %d MiB in %d chunks, %#x-%#x (%v)\n", total>>20, len(chunks), lo, hi, alloc)
	fmt.Fprintf(&res, "heap sys %d MiB, runtime sys %d MiB, RAM above top %d MiB\n", ms.HeapSys>>20, ms.Sys>>20, (ramEnd-uint64(hi))>>20)
	fmt.Fprintf(&res, "tested %.2f%% of RAM, %.2f%% of RAM above the image\n",
		100*float64(total)/float64(ramEnd-ramStart), 100*float64(total)/float64(ramEnd-dataEnd))

	errs := 0

	for _, seed := range []uint64{0, ^uint64(0)} {
		t := time.Now()

		for i, b := range chunks {
			fillWords(b, seed)

			if (i+1)%64 == 0 {
				log.Printf("memtest: seed %#x wrote %d MiB", seed, uint64(i+1)*memtestChunk>>20)
			}
		}

		w := time.Since(t)
		t = time.Now()

		for _, b := range chunks {
			checkWords(b, seed, &res, &errs)
		}

		r := time.Since(t)

		fmt.Fprintf(&res, "seed %#016x: write %v (%.0f MB/s), verify %v (%.0f MB/s), errors %d\n",
			seed, w, float64(total)/w.Seconds()/1e6, r, float64(total)/r.Seconds()/1e6, errs)
	}

	chunks = nil
	runtime.GC()

	fmt.Fprintf(&res, "memtest %s: %d MiB, %d errors (%v)\n", map[bool]string{true: "PASS", false: "FAIL"}[errs == 0], total>>20, errs, time.Since(start))

	return res.String(), nil
}
