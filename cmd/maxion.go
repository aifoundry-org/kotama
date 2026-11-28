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
	"runtime"
	"time"

	"github.com/usbarmory/tamago-example/shell"

	"github.com/usbarmory/tamago/board/aifoundry/maxion"
	soc "github.com/usbarmory/tamago/soc/aifoundry/etsoc1/maxion"
)

var RV64 = soc.RV64

func init() {
	Terminal = maxion.Console

	shell.Add(shell.Cmd{
		Name: "harts",
		Help: "parked secondary harts msip wake counts",
		Fn:   hartsCmd,
	})

	shell.Add(shell.Cmd{
		Name:    "pmp",
		Args:    1,
		Pattern: regexp.MustCompile(`^pmp(?: (null))?$`),
		Syntax:  "(null)",
		Help:    "PMP entries and granularity, null: install the nil guard",
		Fn:      pmpCmd,
	})

	shell.Add(shell.Cmd{
		Name: "idle",
		Help: "idle governor statistics (wfi until the next timer)",
		Fn:   idleCmd,
	})

	shell.Add(shell.Cmd{
		Name: "fw",
		Help: "firmware trap layer (rdtime emulation) check",
		Fn:   fwCmd,
	})
}

func fwCmd(_ *shell.Interface, _ []string) (string, error) {
	var res bytes.Buffer

	mtvec, fw, chain := soc.TrapLayer()
	n0 := soc.Emulated()
	m0 := soc.CLINT.Mtime()
	t := soc.ReadTime()
	m1 := soc.CLINT.Mtime()

	fmt.Fprintf(&res, "mtvec %#x fwTrap %#x chain %#x\n", mtvec, fw, chain)
	fmt.Fprintf(&res, "rdtime %d (mtime %d..%d, in window %v)\n", t, m0, m1, m0 <= t && t <= m1)
	fmt.Fprintf(&res, "emulated %d -> %d, misaligned %d\n", n0, soc.Emulated(), soc.Misaligned())
	ms, frames, rt, mis := soc.TrapStats()
	fmt.Fprintf(&res, "sscratch %#x frames %#x\nrdtime %v misaligned %v\n", ms, frames, rt, mis)

	return res.String(), nil
}

func infoCmd(_ *shell.Interface, _ []string) (string, error) {
	var res bytes.Buffer

	ramStart, ramEnd := runtime.MemRegion()
	txtStart, txtEnd := runtime.TextRegion()
	datStart, datEnd := runtime.DataRegion()

	name, _ := Target()
	features := soc.RV64.Features()

	fmt.Fprintf(&res, "SoC ..........: %s (rv64%s)\n", name, features.Extensions)
	fmt.Fprintf(&res, "Runtime ......: %s %s/%s hart %d\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, soc.RV64.ID())
	fmt.Fprintf(&res, "RAM ..........: %#08x-%#08x (%d MiB)\n", ramStart, ramEnd, (ramEnd-ramStart)/(1024*1024))
	fmt.Fprintf(&res, "Text .........: %#08x-%#08x (%d KiB)\n", txtStart, txtEnd, (txtEnd-txtStart)/(1024))
	fmt.Fprintf(&res, "Data .........: %#08x-%#08x (%d KiB)\n", datStart, datEnd, (datEnd-datStart)/(1024))
	fmt.Fprintf(&res, "Timebase .....: %d Hz (CLINT mtime %d)\n", soc.RTCCLK, soc.CLINT.Mtime())

	return res.String(), nil
}

func Target() (name string, freq uint32) {
	return soc.Model(), 0
}

// Mark writes a bring-up progress marker to the SP mailbox.
func Mark(v uint32) { soc.Mark(v) }

func hartsCmd(_ *shell.Interface, _ []string) (string, error) {
	var res bytes.Buffer

	fmt.Fprintf(&res, "parked wakes: hart1 %d hart2 %d hart3 %d\n", soc.Parked(1), soc.Parked(2), soc.Parked(3))
	fmt.Fprintf(&res, "GOMAXPROCS %d, harts running Ms %d\n", runtime.GOMAXPROCS(-1), soc.SMPHarts())

	for h := 0; h < 4; h++ {
		w, ns := soc.HartIdleStats(h)
		fmt.Fprintf(&res, "hart%d idle: %d waits, %v, wakes sent %d\n", h, w, time.Duration(ns), soc.Wakes(h))
	}

	return res.String(), nil
}

func pmpCmd(_ *shell.Interface, arg []string) (string, error) {
	var res bytes.Buffer

	if arg[0] == "null" {
		if err := soc.GuardNull(); err != nil {
			return "", err
		}
	}

	for i, e := range soc.PMP() {
		fmt.Fprintf(&res, "pmp%d %s\n", i, e)
	}

	g, a, err := soc.PMPGranularity()
	fmt.Fprintf(&res, "granularity %d bytes, pmpaddr all-ones reads %#x (%v)\n", g, a, err)

	return res.String(), nil
}

func idleCmd(_ *shell.Interface, _ []string) (string, error) {
	w0, ns0 := soc.IdleStats()
	t0 := time.Now()
	time.Sleep(1 * time.Second)
	el := time.Since(t0)
	w1, ns1 := soc.IdleStats()

	return fmt.Sprintf("1s sleep took %v: %d wfi waits, idle %.2f%% (total %d waits, %v idle)\n",
		el, w1-w0, 100*float64(ns1-ns0)/float64(el.Nanoseconds()), w1, time.Duration(ns1)), nil
}
