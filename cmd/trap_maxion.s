//go:build maxion

#include "textflag.h"

TEXT ·ebreak(SB),NOSPLIT,$0
	WORD	$0x00100073
	RET

TEXT ·illegal(SB),NOSPLIT,$0
	WORD	$0x00000000
	RET
