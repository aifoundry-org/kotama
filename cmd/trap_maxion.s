//go:build maxion

#include "textflag.h"

TEXT ·ebreak(SB),NOSPLIT,$0
	WORD	$0x00100073
	RET

TEXT ·illegal(SB),NOSPLIT,$0
	WORD	$0x00000000
	RET

// func misLDC(p uintptr) uint64
TEXT ·misLDC(SB),NOSPLIT,$0-16
	MOV	p+0(FP), A0
	MOV	0(A0), A1
	MOV	A1, ret+8(FP)
	RET

// func misLWC(p uintptr) uint64
TEXT ·misLWC(SB),NOSPLIT,$0-16
	MOV	p+0(FP), A0
	MOVW	0(A0), A1
	MOV	A1, ret+8(FP)
	RET

// func misLWUC(p uintptr) uint64
TEXT ·misLWUC(SB),NOSPLIT,$0-16
	MOV	p+0(FP), A0
	MOVWU	0(A0), A1
	MOV	A1, ret+8(FP)
	RET

// func misLHC(p uintptr) uint64
TEXT ·misLHC(SB),NOSPLIT,$0-16
	MOV	p+0(FP), A0
	MOVH	0(A0), A1
	MOV	A1, ret+8(FP)
	RET

// func misLHUC(p uintptr) uint64
TEXT ·misLHUC(SB),NOSPLIT,$0-16
	MOV	p+0(FP), A0
	MOVHU	0(A0), A1
	MOV	A1, ret+8(FP)
	RET

// func misSDC(p uintptr, v uint64)
TEXT ·misSDC(SB),NOSPLIT,$0-16
	MOV	p+0(FP), A0
	MOV	v+8(FP), A1
	MOV	A1, 0(A0)
	RET

// func misSWC(p uintptr, v uint64)
TEXT ·misSWC(SB),NOSPLIT,$0-16
	MOV	p+0(FP), A0
	MOV	v+8(FP), A1
	MOVW	A1, 0(A0)
	RET

// func misSHC(p uintptr, v uint64)
TEXT ·misSHC(SB),NOSPLIT,$0-16
	MOV	p+0(FP), A0
	MOV	v+8(FP), A1
	MOVH	A1, 0(A0)
	RET

// func misLD(p uintptr) uint64
TEXT ·misLD(SB),NOSPLIT,$0-16
	MOV	p+0(FP), T3
	MOV	0(T3), T4
	MOV	T4, ret+8(FP)
	RET

// func misLW(p uintptr) uint64
TEXT ·misLW(SB),NOSPLIT,$0-16
	MOV	p+0(FP), T3
	MOVW	0(T3), T4
	MOV	T4, ret+8(FP)
	RET

// func misLWU(p uintptr) uint64
TEXT ·misLWU(SB),NOSPLIT,$0-16
	MOV	p+0(FP), T3
	MOVWU	0(T3), T4
	MOV	T4, ret+8(FP)
	RET

// func misLH(p uintptr) uint64
TEXT ·misLH(SB),NOSPLIT,$0-16
	MOV	p+0(FP), T3
	MOVH	0(T3), T4
	MOV	T4, ret+8(FP)
	RET

// func misLHU(p uintptr) uint64
TEXT ·misLHU(SB),NOSPLIT,$0-16
	MOV	p+0(FP), T3
	MOVHU	0(T3), T4
	MOV	T4, ret+8(FP)
	RET

// func misSD(p uintptr, v uint64)
TEXT ·misSD(SB),NOSPLIT,$0-16
	MOV	p+0(FP), T3
	MOV	v+8(FP), T4
	MOV	T4, 0(T3)
	RET

// func misSW(p uintptr, v uint64)
TEXT ·misSW(SB),NOSPLIT,$0-16
	MOV	p+0(FP), T3
	MOV	v+8(FP), T4
	MOVW	T4, 0(T3)
	RET

// func misSH(p uintptr, v uint64)
TEXT ·misSH(SB),NOSPLIT,$0-16
	MOV	p+0(FP), T3
	MOV	v+8(FP), T4
	MOVH	T4, 0(T3)
	RET
