#!/bin/sh
# Build the raw ET-SoC-1 Maxion image (M-mode, no OpenSBI) for the SP boot
# stub: et-maxion boot kotama-maxion.bin@BASE --entry ENTRY --harts 0xf
#
# The image is linked at the bottom of the Maxion RAM, right above the card
# firmware area (0x80_0800_0000), the heap then covers the rest of the DRAM.
set -e
: ${TAMAGO:?}
GOOS=tamago GOARCH=riscv64 GOOSPKG=github.com/usbarmory/tamago $TAMAGO build -trimpath \
	-tags maxion,linkcpuinit${TAGS:+,$TAGS} -ldflags "-T 0x8008010000 -R 0x1000" -o kotama-maxion.elf main.go
python3 tools/elf2raw.py kotama-maxion.elf kotama-maxion.bin
