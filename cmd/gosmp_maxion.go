// Copyright (c) The kotama Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build maxion

package cmd

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"regexp"
	"runtime"
	"runtime/goos"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/usbarmory/tamago-example/shell"

	soc "github.com/usbarmory/tamago/soc/aifoundry/etsoc1/maxion"
)

func init() {
	shell.Add(shell.Cmd{
		Name:    "gomaxprocs",
		Args:    1,
		Pattern: regexp.MustCompile(`^gomaxprocs(?: (-?\d+))?$`),
		Syntax:  "(n)",
		Help:    "enable SMP over the parked harts (n<0: all), show GOMAXPROCS",
		Fn:      gomaxprocsCmd,
	})

	shell.Add(shell.Cmd{
		Name:    "smp",
		Args:    1,
		Pattern: regexp.MustCompile(`^smp (\d+)$`),
		Syntax:  "<goroutines>",
		Help:    "run goroutines, show which harts ran them",
		Fn:      gosmpCmd,
	})

	shell.Add(shell.Cmd{
		Name:    "stress",
		Args:    2,
		Pattern: regexp.MustCompile(`^stress (\d+)(?: (\d+))?$`),
		Syntax:  "<seconds> (workers per kind)",
		Help:    "verifying SMP runtime stress (mutex, CAS, channels, allocation + GC, hashing)",
		Fn:      stressCmd,
	})
}

func gomaxprocsCmd(_ *shell.Interface, arg []string) (string, error) {
	if arg[0] != "" {
		n, _ := strconv.Atoi(arg[0])
		soc.InitSMP(n)
	}

	return fmt.Sprintf("GOMAXPROCS %d, harts running Ms %d\n", runtime.GOMAXPROCS(-1), soc.SMPHarts()), nil
}

func procID() uint64 {
	if goos.ProcID == nil {
		return soc.ProcID()
	}
	return goos.ProcID()
}

func gosmpCmd(_ *shell.Interface, arg []string) (string, error) {
	var res bytes.Buffer
	var wg sync.WaitGroup
	var per [4]atomic.Int64

	n, _ := strconv.Atoi(arg[0])
	start := time.Now()

	for i := 0; i < n; i++ {
		wg.Go(func() {
			// enough work to be spread
			x := uint64(i)
			for j := 0; j < 200000; j++ {
				x = x*6364136223846793005 + 1442695040888963407
			}
			if x == 0 {
				fmt.Print("")
			}
			per[procID()&3].Add(1)
		})
	}

	wg.Wait()
	el := time.Since(start)

	total := int64(0)
	for h := range per {
		c := per[h].Load()
		total += c
		fmt.Fprintf(&res, "hart%d %4d %s\n", h, c, strings.Repeat("#", int(c*40/int64(max(n, 1)))))
	}

	fmt.Fprintf(&res, "total %d of %d (%v, GOMAXPROCS %d)\n", total, n, el, runtime.GOMAXPROCS(-1))

	return res.String(), nil
}

type stressResult struct {
	ops  atomic.Uint64
	errs atomic.Uint64
}

// stressCmd workers yield explicitly: tamago has no sysmon, hence no
// goroutine preemption, and a busy worker would otherwise starve the timer.
func stressCmd(console *shell.Interface, arg []string) (string, error) {
	var res bytes.Buffer
	var wg sync.WaitGroup
	var stop atomic.Bool
	var harts [4]atomic.Uint64

	secs, _ := strconv.Atoi(arg[0])
	k := 2

	if arg[1] != "" {
		k, _ = strconv.Atoi(arg[1])
	}

	kinds := []string{"mutex", "cas", "chan", "alloc", "hash", "map"}
	r := make([]stressResult, len(kinds))

	var mu sync.Mutex
	var muCount, muWant uint64
	var cas atomic.Uint32
	var casWant atomic.Uint64
	var cas64 atomic.Uint64

	seen := func() { harts[procID()&3].Add(1) }

	var ms0 runtime.MemStats
	runtime.ReadMemStats(&ms0)
	start := time.Now()

	for w := 0; w < k; w++ {
		// mutex protected plain counter
		wg.Go(func() {
			for i := uint64(0); !stop.Load(); i++ {
				mu.Lock()
				muCount++
				muWant++
				mu.Unlock()
				r[0].ops.Add(1)
				if i&1023 == 0 {
					seen()
					runtime.Gosched()
				}
			}
		})

		// CAS loops (32-bit and 64-bit, compiler intrinsic LR/SC)
		wg.Go(func() {
			for i := uint64(0); !stop.Load(); i++ {
				for {
					v := cas.Load()
					if cas.CompareAndSwap(v, v+1) {
						break
					}
				}
				for {
					v := cas64.Load()
					if cas64.CompareAndSwap(v, v+3) {
						break
					}
				}
				casWant.Add(1)
				r[1].ops.Add(1)
				if i&1023 == 0 {
					seen()
					runtime.Gosched()
				}
			}
		})

		// channel ping-pong with sequence check
		wg.Go(func() {
			a, b := make(chan uint64), make(chan uint64)
			done := make(chan struct{})
			go func() {
				for v := range a {
					b <- v + 1
				}
				close(done)
			}()
			for i := uint64(0); !stop.Load(); i++ {
				a <- i
				if v := <-b; v != i+1 {
					r[2].errs.Add(1)
				}
				r[2].ops.Add(1)
				if i&255 == 0 {
					seen()
					runtime.Gosched()
				}
			}
			close(a)
			<-done
		})

		// allocation heavy: build and verify linked lists and slices (GC)
		wg.Go(func() {
			type node struct {
				v    uint64
				next *node
				pad  [6]uint64
			}
			for i := uint64(0); !stop.Load(); i++ {
				var head *node
				for j := uint64(0); j < 1000; j++ {
					head = &node{v: j ^ i, next: head}
				}
				s := make([]byte, 64<<10)
				for j := range s {
					s[j] = byte(j) ^ byte(i)
				}
				j := uint64(1000)
				for n := head; n != nil; n = n.next {
					j--
					if n.v != j^i {
						r[3].errs.Add(1)
					}
				}
				for j := range s {
					if s[j] != byte(j)^byte(i) {
						r[3].errs.Add(1)
						break
					}
				}
				r[3].ops.Add(1)
				if i&15 == 0 {
					seen()
					runtime.Gosched()
				}
			}
		})

		// hashing: recompute a known digest
		wg.Go(func() {
			buf := make([]byte, 16<<10)
			for j := range buf {
				buf[j] = byte(j * 7)
			}
			want := sha256.Sum256(buf)
			for i := uint64(0); !stop.Load(); i++ {
				if sha256.Sum256(buf) != want {
					r[4].errs.Add(1)
				}
				r[4].ops.Add(1)
				if i&63 == 0 {
					seen()
					runtime.Gosched()
				}
			}
		})

		// maps with string keys (allocation, hashing, growth)
		wg.Go(func() {
			for i := uint64(0); !stop.Load(); i++ {
				m := make(map[string]uint64)
				for j := uint64(0); j < 2000; j++ {
					m[strconv.FormatUint(j, 16)] = j * i
				}
				for j := uint64(0); j < 2000; j++ {
					if m[strconv.FormatUint(j, 16)] != j*i {
						r[5].errs.Add(1)
					}
				}
				r[5].ops.Add(1)
				if i&7 == 0 {
					seen()
					runtime.Gosched()
				}
			}
		})
	}

	// progress every 60 s
	for t := 0; t < secs; t++ {
		time.Sleep(time.Second)
		if t > 0 && t%60 == 0 {
			fmt.Fprintf(console.Output, "stress %ds: mutex %d cas %d chan %d alloc %d hash %d map %d errors %d\n", t,
				r[0].ops.Load(), r[1].ops.Load(), r[2].ops.Load(), r[3].ops.Load(), r[4].ops.Load(), r[5].ops.Load(),
				r[0].errs.Load()+r[1].errs.Load()+r[2].errs.Load()+r[3].errs.Load()+r[4].errs.Load()+r[5].errs.Load())
		}
	}

	stop.Store(true)
	wg.Wait()
	el := time.Since(start)

	var ms1 runtime.MemStats
	runtime.ReadMemStats(&ms1)

	errs := uint64(0)

	if muCount != muWant {
		fmt.Fprintf(&res, "mutex counter %d != %d\n", muCount, muWant)
		errs++
	}

	if uint64(cas.Load()) != casWant.Load()&0xffffffff || cas64.Load() != 3*casWant.Load() {
		fmt.Fprintf(&res, "cas %d / %d, want %d / %d\n", cas.Load(), cas64.Load(), casWant.Load(), 3*casWant.Load())
		errs++
	}

	for i, kind := range kinds {
		e := r[i].errs.Load()
		errs += e
		fmt.Fprintf(&res, "%-6s %12d ops %d errors\n", kind, r[i].ops.Load(), e)
	}

	var hs []string
	for h := range harts {
		hs = append(hs, fmt.Sprintf("hart%d %d", h, harts[h].Load()))
	}
	sort.Strings(hs)

	fmt.Fprintf(&res, "samples by hart: %s\n", strings.Join(hs, ", "))
	fmt.Fprintf(&res, "GC cycles %d, total alloc %d MiB, heap %d MiB, GOMAXPROCS %d\n",
		ms1.NumGC-ms0.NumGC, (ms1.TotalAlloc-ms0.TotalAlloc)>>20, ms1.HeapAlloc>>20, runtime.GOMAXPROCS(-1))
	fmt.Fprintf(&res, "stress %v x %d workers per kind: %d errors: %s\n", el.Round(time.Millisecond), k, errs,
		map[bool]string{true: "PASS", false: "FAIL"}[errs == 0])

	return res.String(), nil
}
