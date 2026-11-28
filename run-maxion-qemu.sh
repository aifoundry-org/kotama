#!/bin/sh
# QEMU rehearsal of the Maxion no-OpenSBI boot contract: M-mode, -bios none,
# raw image (BSS deliberately garbage), every hart enters at the ELF entry.
set -e
: ${TAMAGO:?} ${QEMU:=qemu-system-riscv64}
GOOS=tamago GOARCH=riscv64 GOOSPKG=github.com/usbarmory/tamago $TAMAGO build -trimpath \
	-tags maxion,maxion_qemu,linkramstart,linkcpuinit -ldflags "-T 0x80010000 -R 0x1000" -o kotama-maxion-qemu.elf main.go
eval $(python3 tools/elf2raw.py kotama-maxion-qemu.elf kotama-maxion-qemu.bin | tr ' ' '\n' | sed -n 's/^\(base\|entry\)=/\1=/p')
BSS=0x$($TAMAGO tool nm kotama-maxion-qemu.elf | awk '$3=="runtime.bss"{print $1}')
END=0x$($TAMAGO tool nm kotama-maxion-qemu.elf | awk '$3=="runtime.enoptrbss"{print $1}')
head -c $((BSS-base)) kotama-maxion-qemu.bin > kq-nobss.bin
head -c $((END-BSS)) /dev/urandom > kq-garbage.bin
L=""; for c in 0 1 2 3; do L="$L -device loader,addr=$entry,cpu-num=$c"; done
exec $QEMU -M virt -m 8G -smp 4 -bios none -nographic -monitor none \
	-cpu rv64,sstc=false,svpbmt=false,zicbom=false,zicboz=false,zba=false,zbb=false,zbc=false,zbs=false,v=false,h=false \
	-device loader,file=kq-nobss.bin,addr=$base,force-raw=on \
	-device loader,file=kq-garbage.bin,addr=$BSS,force-raw=on $L "$@"
