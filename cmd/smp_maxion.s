// Copyright (c) The kotama Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build maxion

#include "textflag.h"

// Raw SMP workloads, register convention of maxion.PostTask:
// A0 = address, A1 = iterations, result in A0, A0-A7 clobbered only.

// atomic add: A1 x amoadd.d 1 to (A0), returns 0
TEXT ·smpAmoadd(SB),NOSPLIT|NOFRAME,$0
	MOV	$1, A2
loop:
	BEQ	A1, ZERO, done
	AMOADDD	A2, (A0), A3
	SUB	$1, A1, A1
	JMP	loop
done:
	MOV	ZERO, A0
	RET

// LR/SC increment of (A0), returns the SC failures
TEXT ·smpLRSC(SB),NOSPLIT|NOFRAME,$0
	MOV	ZERO, A5
loop:
	BEQ	A1, ZERO, done
retry:
	LRD	(A0), A3
	ADD	$1, A3, A3
	SCD	A3, (A0), A4
	BEQ	A4, ZERO, ok
	ADD	$1, A5, A5
	JMP	retry
ok:
	SUB	$1, A1, A1
	JMP	loop
done:
	MOV	A5, A0
	RET

// spinlock (amoswap.w at 0(A0)) protected plain increment of 64(A0),
// returns the lock spins
TEXT ·smpLock(SB),NOSPLIT|NOFRAME,$0
	MOV	ZERO, A5
	MOV	$1, A2
loop:
	BEQ	A1, ZERO, done
acquire:
	AMOSWAPW	A2, (A0), A3
	BEQ	A3, ZERO, locked
spin:
	ADD	$1, A5, A5
	MOVW	(A0), A3
	BNE	A3, ZERO, spin
	JMP	acquire
locked:
	FENCE
	MOV	64(A0), A3
	ADD	$1, A3, A3
	MOV	A3, 64(A0)
	FENCE
	MOVW	ZERO, (A0)
	SUB	$1, A1, A1
	JMP	loop
done:
	MOV	A5, A0
	RET

// RTLMAX-635 probe: LR.D (A0) (installs the line in E state, reservation
// discarded), then a plain increment of (A0); each hart owns its word, the
// line is shared with the other harts words (probes on the same set)
TEXT ·smpLRSt(SB),NOSPLIT|NOFRAME,$0
loop:
	BEQ	A1, ZERO, done
	LRD	(A0), A3
	MOV	(A0), A3
	ADD	$1, A3, A3
	MOV	A3, (A0)
	SUB	$1, A1, A1
	JMP	loop
done:
	MOV	(A0), A0
	RET

// plain increment of (A0), own word in a shared line (control for smpLRSt)
TEXT ·smpSt(SB),NOSPLIT|NOFRAME,$0
loop:
	BEQ	A1, ZERO, done
	MOV	(A0), A3
	ADD	$1, A3, A3
	MOV	A3, (A0)
	SUB	$1, A1, A1
	JMP	loop
done:
	MOV	(A0), A0
	RET

// RTLMAX-635 set conflict probe: own line X = A0 (256 KiB aligned region,
// hart lines 64 KiB apart, so same L1/L2 set), shared line Y = region +
// 256 KiB (same set): LR X (E state), plain increment of X, then amoadd Y,
// so that the other harts amoadd on Y probe a line in the set of X
TEXT ·smpLRSet(SB),NOSPLIT|NOFRAME,$0
	MOV	$0x3ffff, A6
	XOR	$-1, A6, A6
	AND	A0, A6, A6
	MOV	$0x40000, A7
	ADD	A7, A6, A6		// A6 = Y
	MOV	$1, A4
loop:
	BEQ	A1, ZERO, done
	LRD	(A0), A3
	MOV	(A0), A3
	ADD	$1, A3, A3
	MOV	A3, (A0)
	AMOADDD	A4, (A6), A5
	SUB	$1, A1, A1
	JMP	loop
done:
	MOV	(A0), A0
	RET

// control for smpLRSet: the same accesses without LR
TEXT ·smpSet(SB),NOSPLIT|NOFRAME,$0
	MOV	$0x3ffff, A6
	XOR	$-1, A6, A6
	AND	A0, A6, A6
	MOV	$0x40000, A7
	ADD	A7, A6, A6		// A6 = Y
	MOV	$1, A4
loop:
	BEQ	A1, ZERO, done
	MOV	(A0), A3
	ADD	$1, A3, A3
	MOV	A3, (A0)
	AMOADDD	A4, (A6), A5
	SUB	$1, A1, A1
	JMP	loop
done:
	MOV	(A0), A0
	RET

// func smpPC(i int) uintptr
TEXT ·smpPC(SB),NOSPLIT,$0-16
	MOV	i+0(FP), A0
	MOV	$·smpAmoadd(SB), A1
	BEQ	A0, ZERO, ret
	MOV	$·smpLRSC(SB), A1
	MOV	$1, A2
	BEQ	A0, A2, ret
	MOV	$·smpLock(SB), A1
	MOV	$2, A2
	BEQ	A0, A2, ret
	MOV	$·smpLRSt(SB), A1
	MOV	$3, A2
	BEQ	A0, A2, ret
	MOV	$·smpSt(SB), A1
	MOV	$4, A2
	BEQ	A0, A2, ret
	MOV	$·smpLRSet(SB), A1
	MOV	$5, A2
	BEQ	A0, A2, ret
	MOV	$·smpSet(SB), A1
ret:
	MOV	A1, ret+8(FP)
	RET

// func smpCall(pc uintptr, a0 uint64, a1 uint64) uint64
TEXT ·smpCall(SB),NOSPLIT,$0-32
	MOV	pc+0(FP), T0
	MOV	a0+8(FP), A0
	MOV	a1+16(FP), A1
	JALR	RA, 0(T0)
	MOV	A0, ret+24(FP)
	RET
