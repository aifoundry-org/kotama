#!/usr/bin/env python3
"""qemu-drive.py SECS CMD...: run ./run-maxion-qemu.sh, type each CMD at the shell, print the console."""
import os, select, subprocess, sys, time
secs = float(sys.argv[1]); cmds = sys.argv[2:]
p = subprocess.Popen(['./run-maxion-qemu.sh'], stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
out = b''; end = time.monotonic() + secs; t = time.monotonic() + 3
while time.monotonic() < end:
    r, _, _ = select.select([p.stdout], [], [], .1)
    if r: out += os.read(p.stdout.fileno(), 65536)
    if cmds and time.monotonic() > t:
        p.stdin.write((cmds.pop(0) + '\r').encode()); p.stdin.flush(); t = time.monotonic() + 2
p.kill()
sys.stdout.write(out.decode(errors='replace').replace('\r', ''))
