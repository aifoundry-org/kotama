#!/usr/bin/env python3
"""elf2raw.py ELF RAW: flatten PT_LOAD segments into a raw image (BSS zero-filled).

Prints "base=0x.. entry=0x.. size=N" for et-maxion staging (IMAGE@base --entry entry).
"""
import struct, sys

def main(src, dst):
    d = open(src, 'rb').read()
    assert d[:4] == b'\x7fELF' and d[4] == 2 and d[5] == 1, 'need ELF64 LE'
    entry, phoff = struct.unpack_from('<QQ', d, 24)
    phentsize, phnum = struct.unpack_from('<HH', d, 54)
    segs = []
    for i in range(phnum):
        p_type, _, p_off, _, p_paddr, p_filesz, p_memsz, _ = struct.unpack_from('<IIQQQQQQ', d, phoff + i * phentsize)
        if p_type == 1 and p_memsz:
            segs.append((p_paddr, p_off, p_filesz, p_memsz))
    base = min(s[0] for s in segs)
    end = max(s[0] + s[3] for s in segs)
    out = bytearray(end - base)
    for paddr, off, filesz, memsz in segs:
        out[paddr - base:paddr - base + filesz] = d[off:off + filesz]
    assert base <= entry < end
    open(dst, 'wb').write(out)
    print(f'base=0x{base:x} entry=0x{entry:x} size={len(out)}')

if __name__ == '__main__':
    main(*sys.argv[1:3])
