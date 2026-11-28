// Copyright (c) The kotama Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build maxion

package cmd

import (
	"bytes"
	"fmt"
	"runtime"

	"github.com/usbarmory/tamago-example/shell"

	"github.com/usbarmory/tamago/board/aifoundry/maxion"
	soc "github.com/usbarmory/tamago/soc/aifoundry/etsoc1/maxion"
)

var RV64 = soc.RV64

func init() {
	Terminal = maxion.Console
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
