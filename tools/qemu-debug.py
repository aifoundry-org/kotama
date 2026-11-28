#!/usr/bin/env python3
"""qemu-debug.py SECS CMD...: like qemu-drive.py, then dump every hart pc/ra/sp
(QEMU monitor) and symbolize them against kotama-maxion-qemu.elf."""
import os, re, select, socket, subprocess, sys, time
secs = float(sys.argv[1]); cmds = sys.argv[2:]
sock = '/tmp/kq-mon.sock'
p = subprocess.Popen(['./run-maxion-qemu.sh', '-monitor', f'unix:{sock},server,nowait'],
                     stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
out = b''; end = time.monotonic() + secs; t = time.monotonic() + 3
while time.monotonic() < end:
    r, _, _ = select.select([p.stdout], [], [], .1)
    if r: out += os.read(p.stdout.fileno(), 65536)
    if cmds and time.monotonic() > t:
        p.stdin.write((cmds.pop(0) + '\r').encode()); p.stdin.flush(); t = time.monotonic() + 2
sys.stdout.write(out.decode(errors='replace').replace('\r', ''))
s = socket.socket(socket.AF_UNIX); s.connect(sock); s.settimeout(2)
def mon(c):
    s.sendall((c + '\n').encode()); time.sleep(.5); b = b''
    try:
        while True: b += s.recv(65536)
    except socket.timeout: pass
    return b.decode(errors='replace')
mon('')
addrs = []
for cpu in range(4):
    mon(f'cpu {cpu}')
    r = mon('info registers')
    vals = {}
    for k in ('pc', 'x1/ra', 'x2/sp', 'x27/s11', 'mcause', 'mepc', 'mstatus', 'mie', 'mip'):
        m = re.search(r'\b' + re.escape(k) + r'\s+([0-9a-f]+)', r)
        vals[k] = m.group(1) if m else '?'
    print(f'hart{cpu}', ' '.join(f'{k}={v}' for k, v in vals.items()))
    addrs += [vals['pc'], vals['x1/ra']]
p.kill()
tamago = os.environ['TAMAGO']
r = subprocess.run([tamago, 'tool', 'addr2line', 'kotama-maxion-qemu.elf'], input='\n'.join('0x' + a for a in addrs) + '\n',
                   capture_output=True, text=True)
lines = r.stdout.split('\n')
for i, a in enumerate(addrs):
    print(f'{"pc" if i % 2 == 0 else "ra"} hart{i // 2} {a}: {lines[2 * i] if 2 * i < len(lines) else ""} {lines[2 * i + 1] if 2 * i + 1 < len(lines) else ""}')
