/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) Consult jacobin.org.
 */

package jvm

import (
	"math"
	"strings"
	"testing"
	"unsafe"

	"jacobin/src/classloader"
	"jacobin/src/frames"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/opcodes"
	"jacobin/src/statics"
	"jacobin/src/stringPool"
	"jacobin/src/types"
)

// Tests for interpreter.go bytecodes whose names start after LD through the end
// of the alphabet, in strict alphabetical order:
// LLOAD, LMUL, LNEG, LOOKUPSWITCH, LOR, LREM, LRETURN, LSHL, LSHR, LSTORE,
// LSUB, LUSHR, LXOR, MONITORENTER, MONITOREXIT, MULTIANEWARRAY, NEW, NEWARRAY,
// NOP, POP, POP2, PUTFIELD, PUTSTATIC, RET, RETURN, SALOAD, SASTORE, SIPUSH,
// SWAP, TABLESWITCH, WIDE.

func llNewFrame(opcode byte) *frames.Frame {
	return adNewFrame(opcode)
}

func llRunHandler(fr *frames.Frame, handler func(*frames.Frame, int64) int) int {
	return handler(fr, 0)
}

func llFieldFrame(opcode byte, className, fieldName, fieldType string) *frames.Frame {
	fr := llNewFrame(opcode)
	fr.Meth = []byte{opcode, 0, 1}
	fr.CP = &classloader.CPool{
		CpIndex:   []classloader.CpEntry{{}, {Type: classloader.FieldRef, Slot: 0}},
		FieldRefs: []classloader.ResolvedFieldEntry{{ClName: className, FldName: fieldName, FldType: fieldType}},
	}
	return fr
}

func llAssertTop(t *testing.T, fr *frames.Frame, want frames.Operand) {
	t.Helper()
	if fr.TOS != 0 || fr.OpStack[0] != want {
		t.Fatalf("top operand = %#v (TOS %d), want %#v", fr.OpStack[0], fr.TOS, want)
	}
}

// 1. LLOAD (and LLOAD_0 .. LLOAD_3)
func TestBcLL_LLOAD(t *testing.T) {
	globals.InitGlobals("test")

	t.Run("LLOAD normal", func(t *testing.T) {
		fr := llNewFrame(opcodes.LLOAD)
		fr.Meth = []byte{opcodes.LLOAD, 4}
		fr.Locals = make([]frames.Operand, 5)
		val := frames.SetOpLong(0x123456789abcdef0)
		fr.Locals[4] = val
		adRunFrame(fr)
		if fr.PC != 2 {
			t.Fatalf("PC = %d, want 2", fr.PC)
		}
		llAssertTop(t, fr, val)
	})

	t.Run("LLOAD WIDE", func(t *testing.T) {
		fr := llNewFrame(opcodes.WIDE)
		fr.Meth = []byte{opcodes.WIDE, opcodes.LLOAD, 1, 4}
		fr.Locals = make([]frames.Operand, 261)
		val := frames.SetOpLong(0x42)
		fr.Locals[260] = val
		adRunFrame(fr)
		if fr.PC != 4 || fr.WideInEffect {
			t.Fatalf("wide state: PC=%d WideInEffect=%v", fr.PC, fr.WideInEffect)
		}
		llAssertTop(t, fr, val)
	})

	for _, tc := range []struct {
		name string
		op   byte
		idx  int
		val  int64
	}{
		{"LLOAD_0", opcodes.LLOAD_0, 0, 0x12345678},
		{"LLOAD_1", opcodes.LLOAD_1, 1, 0x23456789},
		{"LLOAD_2", opcodes.LLOAD_2, 2, 0x3456789a},
		{"LLOAD_3", opcodes.LLOAD_3, 3, 0x456789ab},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := llNewFrame(tc.op)
			fr.Locals = make([]frames.Operand, tc.idx+1)
			opVal := frames.SetOpLong(tc.val)
			fr.Locals[tc.idx] = opVal
			adRunFrame(fr)
			if fr.PC != 1 {
				t.Fatalf("PC = %d, want 1", fr.PC)
			}
			llAssertTop(t, fr, opVal)
		})
	}
}

// 2. LMUL
func TestBcLL_LMUL(t *testing.T) {
	globals.InitGlobals("test")

	for _, tc := range []struct {
		name string
		a, b int64
		want int64
	}{
		{"normal positive", 10, 7, 70},
		{"positive negative", -8, 9, -72},
		{"negative negative", -5, -6, 30},
		{"multiply by zero", 100, 0, 0},
		{"overflow wrap", math.MaxInt64, 2, -2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := llNewFrame(opcodes.LMUL)
			push(fr, frames.SetOpLong(tc.a))
			push(fr, frames.SetOpLong(tc.b))
			if got := llRunHandler(fr, doLmul); got != 1 {
				t.Fatalf("doLmul returned %d, want 1", got)
			}
			llAssertTop(t, fr, frames.SetOpLong(tc.want))
		})
	}
}

// 3. LNEG
func TestBcLL_LNEG(t *testing.T) {
	globals.InitGlobals("test")

	for _, tc := range []struct {
		name string
		in   int64
		want int64
	}{
		{"positive to negative", 42, -42},
		{"negative to positive", -99, 99},
		{"zero", 0, 0},
		{"min int64 wrap", math.MinInt64, math.MinInt64},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := llNewFrame(opcodes.LNEG)
			push(fr, frames.SetOpLong(tc.in))
			if got := llRunHandler(fr, doLneg); got != 1 {
				t.Fatalf("doLneg returned %d, want 1", got)
			}
			llAssertTop(t, fr, frames.SetOpLong(tc.want))
		})
	}
}

// 4. LOOKUPSWITCH
func TestBcLL_LOOKUPSWITCH(t *testing.T) {
	globals.InitGlobals("test")

	t.Run("match case", func(t *testing.T) {
		fr := llNewFrame(opcodes.LOOKUPSWITCH)
		push(fr, frames.SetOpLong(10))
		// PC=0: padding is 3 bytes (0, 0, 0)
		fr.Meth = append(fr.Meth, 0, 0, 0)
		// default jump (4 bytes) = 100
		fr.Meth = append(fr.Meth, 0, 0, 0, 100)
		// npairs (4 bytes) = 2
		fr.Meth = append(fr.Meth, 0, 0, 0, 2)
		// pair 1: key 5, offset 20
		fr.Meth = append(fr.Meth, 0, 0, 0, 5, 0, 0, 0, 20)
		// pair 2: key 10, offset 30
		fr.Meth = append(fr.Meth, 0, 0, 0, 10, 0, 0, 0, 30)

		adRunFrame(fr)
		if fr.PC != 30 {
			t.Fatalf("PC = %d, want 30", fr.PC)
		}
		if fr.TOS != -1 {
			t.Fatalf("TOS = %d, want -1", fr.TOS)
		}
	})

	t.Run("default no match", func(t *testing.T) {
		fr := llNewFrame(opcodes.LOOKUPSWITCH)
		push(fr, frames.SetOpLong(99))
		fr.Meth = append(fr.Meth, 0, 0, 0)
		fr.Meth = append(fr.Meth, 0, 0, 0, 100)
		fr.Meth = append(fr.Meth, 0, 0, 0, 2)
		fr.Meth = append(fr.Meth, 0, 0, 0, 5, 0, 0, 0, 20)
		fr.Meth = append(fr.Meth, 0, 0, 0, 10, 0, 0, 0, 30)

		adRunFrame(fr)
		if fr.PC != 100 {
			t.Fatalf("PC = %d, want 100", fr.PC)
		}
		if fr.TOS != -1 {
			t.Fatalf("TOS = %d, want -1", fr.TOS)
		}
	})

	t.Run("zero pairs default", func(t *testing.T) {
		fr := llNewFrame(opcodes.LOOKUPSWITCH)
		push(fr, frames.SetOpLong(12345))
		fr.Meth = append(fr.Meth, 0, 0, 0)
		fr.Meth = append(fr.Meth, 0, 0, 0, 42)
		fr.Meth = append(fr.Meth, 0, 0, 0, 0) // npairs = 0

		adRunFrame(fr)
		if fr.PC != 42 {
			t.Fatalf("PC = %d, want 42", fr.PC)
		}
	})

	t.Run("negative jump impossible", func(t *testing.T) {
		fr := llNewFrame(opcodes.LOOKUPSWITCH)
		push(fr, frames.SetOpLong(1))
		fr.Meth = append(fr.Meth, 0, 0, 0)
		fr.Meth = append(fr.Meth, 0, 0, 0, 20)
		fr.Meth = append(fr.Meth, 0, 0, 0, 1)
		// pair 1: key 1, offset -5 (0xFFFFFFFB)
		fr.Meth = append(fr.Meth, 0, 0, 0, 1, 0xFF, 0xFF, 0xFF, 0xFB)

		out := adCaptureStderr(t, func() {
			adRunFrame(fr)
		})
		if !strings.Contains(out, "impossible jump") {
			t.Fatalf("expected impossible jump error, got: %s", out)
		}
	})

	t.Run("alignment padding variants", func(t *testing.T) {
		for pad := 0; pad < 4; pad++ {
			fr := llNewFrame(opcodes.NOP)
			prefix := make([]byte, pad)
			for i := range prefix {
				prefix[i] = opcodes.NOP
			}
			fr.Meth = append(prefix, opcodes.LOOKUPSWITCH)
			push(fr, frames.SetOpLong(5))
			fr.PC = pad // point directly to LOOKUPSWITCH

			expectedPadding := 4 - ((fr.PC + 1) % 4)
			if expectedPadding == 4 {
				expectedPadding = 0
			}
			fr.Meth = append(fr.Meth, make([]byte, expectedPadding)...)
			fr.Meth = append(fr.Meth, 0, 0, 0, 80) // default 80
			fr.Meth = append(fr.Meth, 0, 0, 0, 1)  // npairs 1
			fr.Meth = append(fr.Meth, 0, 0, 0, 5, 0, 0, 0, 25)

			got := llRunHandler(fr, doLookupswitch)
			if got != 25 {
				t.Fatalf("padding %d: got jump %d, want 25", pad, got)
			}
		}
	})
}

// 5. LOR
func TestBcLL_LOR(t *testing.T) {
	globals.InitGlobals("test")

	for _, tc := range []struct {
		name string
		a, b int64
		want int64
	}{
		{"simple", 21, 22, 23},
		{"bit patterns", 0x5555555555555555, -0x5555555555555556, -1},
		{"zeros", 0, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := llNewFrame(opcodes.LOR)
			push(fr, frames.SetOpLong(tc.a))
			push(fr, frames.SetOpLong(tc.b))
			if got := llRunHandler(fr, doLor); got != 1 {
				t.Fatalf("doLor returned %d, want 1", got)
			}
			llAssertTop(t, fr, frames.SetOpLong(tc.want))
		})
	}
}

// 6. LREM
func TestBcLL_LREM(t *testing.T) {
	globals.InitGlobals("test")

	t.Run("normal remainder", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			a, b int64
			want int64
		}{
			{"positive", 74, 6, 2},
			{"negative dividend", -17, 5, -2},
			{"negative divisor", 17, -5, 2},
		} {
			t.Run(tc.name, func(t *testing.T) {
				fr := llNewFrame(opcodes.LREM)
				push(fr, frames.SetOpLong(tc.a))
				push(fr, frames.SetOpLong(tc.b))
				if got := llRunHandler(fr, doLrem); got != 1 {
					t.Fatalf("doLrem returned %d, want 1", got)
				}
				llAssertTop(t, fr, frames.SetOpLong(tc.want))
			})
		}
	})

	for _, tc := range []struct {
		name   string
		strict bool
		msg    string
	}{
		{"divide by zero Jacobin", false, "division by zero"},
		{"divide by zero StrictJDK", true, "/ by zero"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			globals.InitGlobals("test")
			globals.GetGlobalRef().StrictJDK = tc.strict
			fr := llNewFrame(opcodes.LREM)
			push(fr, frames.SetOpLong(6))
			push(fr, frames.SetOpLong(0))
			out := adCaptureStderr(t, func() {
				if got := llRunHandler(fr, doLrem); got != ERROR_OCCURRED {
					t.Fatalf("handler returned %d, want ERROR_OCCURRED", got)
				}
			})
			if !strings.Contains(out, tc.msg) {
				t.Fatalf("expected %q in stderr, got: %s", tc.msg, out)
			}
		})
	}
}

// 7. LRETURN
func TestBcLL_LRETURN(t *testing.T) {
	globals.InitGlobals("test")

	t.Run("normal return", func(t *testing.T) {
		caller := llNewFrame(opcodes.NOP)
		push(caller, frames.SetOpInt(99))
		callee := llNewFrame(opcodes.LRETURN)
		push(callee, frames.SetOpLong(0x12345678))

		fs := frames.CreateFrameStack()
		fs.PushFront(caller)
		fs.PushFront(callee)
		callee.FrameStack = fs
		interpret(fs)

		if fs.Len() != 1 || fs.Front().Value != caller {
			t.Fatalf("expected 1 frame remaining on stack, got %d", fs.Len())
		}
		adAssertStack(t, caller, []frames.Operand{frames.SetOpInt(99), frames.SetOpLong(0x12345678)})
	})

	t.Run("synchronized return unlocks object", func(t *testing.T) {
		for _, traceOn := range []bool{false, true} {
			globals.TraceInst = traceOn
			caller := llNewFrame(opcodes.NOP)
			callee := llNewFrame(opcodes.LRETURN)
			callee.Thread = 1
			obj := object.MakeEmptyObject()
			if err := obj.ObjLock(int32(callee.Thread)); err != nil {
				t.Fatalf("ObjLock: %v", err)
			}
			callee.ObjSync = obj
			push(callee, frames.SetOpLong(42))

			fs := frames.CreateFrameStack()
			fs.PushFront(caller)
			fs.PushFront(callee)
			callee.FrameStack = fs
			interpret(fs)

			if object.IsObjectLocked(obj) {
				t.Fatalf("traceOn=%v: expected object to be unlocked", traceOn)
			}
			globals.TraceInst = false
		}
	})
}

// 8. LSHL
func TestBcLL_LSHL(t *testing.T) {
	globals.InitGlobals("test")

	for _, tc := range []struct {
		name    string
		val     int64
		shiftBy int64
		want    int64
	}{
		{"normal shift", 22, 3, 176},
		{"masked shift (67 & 63 = 3)", 22, 67, 176},
		{"zero shift", 42, 0, 42},
		{"large shift 62", 1, 62, 1 << 62},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := llNewFrame(opcodes.LSHL)
			push(fr, frames.SetOpLong(tc.val))
			push(fr, frames.SetOpLong(tc.shiftBy))
			if got := llRunHandler(fr, doLshl); got != 1 {
				t.Fatalf("doLshl returned %d, want 1", got)
			}
			llAssertTop(t, fr, frames.SetOpLong(tc.want))
		})
	}
}

// 9. LSHR
func TestBcLL_LSHR(t *testing.T) {
	globals.InitGlobals("test")

	for _, tc := range []struct {
		name    string
		val     int64
		shiftBy int64
		want    int64
	}{
		{"normal signed shift", 200, 3, 25},
		{"negative preserves sign", -16, 2, -4},
		{"masked shift (66 & 63 = 2)", -16, 66, -4},
		{"zero shift", -10, 0, -10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := llNewFrame(opcodes.LSHR)
			push(fr, frames.SetOpLong(tc.val))
			push(fr, frames.SetOpLong(tc.shiftBy))
			if got := llRunHandler(fr, doLshr); got != 1 {
				t.Fatalf("doLshr returned %d, want 1", got)
			}
			llAssertTop(t, fr, frames.SetOpLong(tc.want))
		})
	}
}

// 10. LSTORE (and LSTORE_0 .. LSTORE_3)
func TestBcLL_LSTORE(t *testing.T) {
	globals.InitGlobals("test")

	t.Run("LSTORE normal", func(t *testing.T) {
		fr := llNewFrame(opcodes.LSTORE)
		fr.Meth = []byte{opcodes.LSTORE, 2}
		fr.Locals = make([]frames.Operand, 3)
		val := frames.SetOpLong(0x22223)
		push(fr, val)
		adRunFrame(fr)
		if fr.Locals[2] != val || fr.TOS != -1 {
			t.Fatalf("local[2]=%#v TOS=%d, want %#v TOS=-1", fr.Locals[2], fr.TOS, val)
		}
	})

	t.Run("LSTORE WIDE", func(t *testing.T) {
		fr := llNewFrame(opcodes.WIDE)
		fr.Meth = []byte{opcodes.WIDE, opcodes.LSTORE, 1, 4} // index 260
		fr.Locals = make([]frames.Operand, 261)
		val := frames.SetOpLong(0x9999)
		push(fr, val)
		adRunFrame(fr)
		if fr.Locals[260] != val || fr.TOS != -1 || fr.WideInEffect {
			t.Fatalf("wide store state: local[260]=%#v TOS=%d WideInEffect=%v", fr.Locals[260], fr.TOS, fr.WideInEffect)
		}
	})

	for _, tc := range []struct {
		name string
		op   byte
		idx  int
		val  int64
	}{
		{"LSTORE_0", opcodes.LSTORE_0, 0, 0x12345678},
		{"LSTORE_1", opcodes.LSTORE_1, 1, 0x23456789},
		{"LSTORE_2", opcodes.LSTORE_2, 2, 0x3456789a},
		{"LSTORE_3", opcodes.LSTORE_3, 3, 0x456789ab},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := llNewFrame(tc.op)
			fr.Locals = make([]frames.Operand, tc.idx+1)
			opVal := frames.SetOpLong(tc.val)
			push(fr, opVal)
			adRunFrame(fr)
			if fr.Locals[tc.idx] != opVal || fr.TOS != -1 {
				t.Fatalf("local[%d]=%#v TOS=%d, want %#v TOS=-1", tc.idx, fr.Locals[tc.idx], fr.TOS, opVal)
			}
		})
	}
}

// 11. LSUB
func TestBcLL_LSUB(t *testing.T) {
	globals.InitGlobals("test")

	for _, tc := range []struct {
		name string
		a, b int64
		want int64
	}{
		{"normal", 10, 7, 3},
		{"negative result", 7, 10, -3},
		{"overflow wrap", math.MinInt64, 1, math.MaxInt64},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := llNewFrame(opcodes.LSUB)
			push(fr, frames.SetOpLong(tc.a))
			push(fr, frames.SetOpLong(tc.b))
			if got := llRunHandler(fr, doLsub); got != 1 {
				t.Fatalf("doLsub returned %d, want 1", got)
			}
			llAssertTop(t, fr, frames.SetOpLong(tc.want))
		})
	}
}

// 12. LUSHR
func TestBcLL_LUSHR(t *testing.T) {
	globals.InitGlobals("test")

	for _, tc := range []struct {
		name    string
		val     int64
		shiftBy int64
		want    int64
	}{
		{"positive", 200, 3, 25},
		{"negative unsigned shift", -1, 1, math.MaxInt64},
		{"masked shift (65 & 63 = 1)", -1, 65, math.MaxInt64},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := llNewFrame(opcodes.LUSHR)
			push(fr, frames.SetOpLong(tc.val))
			push(fr, frames.SetOpLong(tc.shiftBy))
			if got := llRunHandler(fr, doLushr); got != 1 {
				t.Fatalf("doLushr returned %d, want 1", got)
			}
			llAssertTop(t, fr, frames.SetOpLong(tc.want))
		})
	}
}

// 13. LXOR
func TestBcLL_LXOR(t *testing.T) {
	globals.InitGlobals("test")

	for _, tc := range []struct {
		name string
		a, b int64
		want int64
	}{
		{"simple", 21, 22, 3},
		{"bitwise patterns", 0xFF00, 0xFFFF, 0x00FF},
		{"same value zero", 42, 42, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := llNewFrame(opcodes.LXOR)
			push(fr, frames.SetOpLong(tc.a))
			push(fr, frames.SetOpLong(tc.b))
			if got := llRunHandler(fr, doLxor); got != 1 {
				t.Fatalf("doLxor returned %d, want 1", got)
			}
			llAssertTop(t, fr, frames.SetOpLong(tc.want))
		})
	}
}

// 14. MONITORENTER
func TestBcLL_MONITORENTER(t *testing.T) {
	globals.InitGlobals("test")

	t.Run("success locks object", func(t *testing.T) {
		fr := llNewFrame(opcodes.MONITORENTER)
		obj := object.MakeEmptyObject()
		push(fr, frames.SetOpRef(obj))
		adRunFrame(fr)
		if fr.TOS != -1 {
			t.Fatalf("TOS = %d, want -1", fr.TOS)
		}
		if !object.IsObjectLocked(obj) {
			t.Fatalf("expected object to be locked")
		}
	})

	t.Run("debug mode thin and fat locks", func(t *testing.T) {
		oldDebug := mtrdebug
		mtrdebug = true
		defer func() { mtrdebug = oldDebug }()

		// Thin lock
		fr := llNewFrame(opcodes.MONITORENTER)
		obj := object.MakeEmptyObject()
		push(fr, frames.SetOpRef(obj))
		if got := llRunHandler(fr, doMonitorenter); got != 1 {
			t.Fatalf("thin enter return = %d", got)
		}

		// Fat lock
		fr2 := llNewFrame(opcodes.MONITORENTER)
		obj2 := object.MakeEmptyObject()
		object.SetObjectFatLocked(obj2)
		obj2.Monitor = unsafe.Pointer(&object.ObjectMonitor{Owner: int32(fr2.Thread), Recursion: 1})
		push(fr2, frames.SetOpRef(obj2))
		if got := llRunHandler(fr2, doMonitorenter); got != 1 {
			t.Fatalf("fat enter return = %d", got)
		}
	})

	t.Run("stack underflow error", func(t *testing.T) {
		fr := llNewFrame(opcodes.MONITORENTER)
		out := adCaptureStderr(t, func() {
			adRunFrame(fr)
		})
		if !strings.Contains(out, "MONITORENTRY: stack underflow") {
			t.Fatalf("expected stack underflow, got: %s", out)
		}
	})

	t.Run("lock error GC marked", func(t *testing.T) {
		fr := llNewFrame(opcodes.MONITORENTER)
		obj := object.MakeEmptyObject()
		object.SetLockState(obj, 0b11)
		push(fr, frames.SetOpRef(obj))
		out := adCaptureStderr(t, func() {
			adRunFrame(fr)
		})
		if !strings.Contains(out, "object in GC-marked state") {
			t.Fatalf("expected GC-marked error, got: %s", out)
		}
	})
}

// 15. MONITOREXIT
func TestBcLL_MONITOREXIT(t *testing.T) {
	globals.InitGlobals("test")

	t.Run("success unlocks object", func(t *testing.T) {
		fr := llNewFrame(opcodes.MONITOREXIT)
		fr.Thread = 7
		obj := object.MakeEmptyObject()
		if err := obj.ObjLock(int32(fr.Thread)); err != nil {
			t.Fatalf("ObjLock: %v", err)
		}
		push(fr, frames.SetOpRef(obj))
		adRunFrame(fr)
		if fr.TOS != -1 {
			t.Fatalf("TOS = %d, want -1", fr.TOS)
		}
		if object.IsObjectLocked(obj) {
			t.Fatalf("expected object to be unlocked")
		}
	})

	t.Run("debug mode thin and fat locks", func(t *testing.T) {
		oldDebug := mtrdebug
		mtrdebug = true
		defer func() { mtrdebug = oldDebug }()

		fr := llNewFrame(opcodes.MONITOREXIT)
		fr.Thread = 5
		obj := object.MakeEmptyObject()
		if err := obj.ObjLock(int32(fr.Thread)); err != nil {
			t.Fatalf("ObjLock: %v", err)
		}
		push(fr, frames.SetOpRef(obj))
		if got := llRunHandler(fr, doMonitorexit); got != 1 {
			t.Fatalf("thin exit return = %d", got)
		}

		fr2 := llNewFrame(opcodes.MONITOREXIT)
		fr2.Thread = 6
		obj2 := object.MakeEmptyObject()
		object.SetObjectFatLocked(obj2)
		fatMon := &object.ObjectMonitor{Owner: int32(fr2.Thread), Recursion: 1}
		fatMon.Mutex.Lock()
		obj2.Monitor = unsafe.Pointer(fatMon)
		push(fr2, frames.SetOpRef(obj2))
		if got := llRunHandler(fr2, doMonitorexit); got != 1 {
			t.Fatalf("fat exit return = %d", got)
		}
	})

	t.Run("stack underflow error", func(t *testing.T) {
		fr := llNewFrame(opcodes.MONITOREXIT)
		out := adCaptureStderr(t, func() {
			adRunFrame(fr)
		})
		if !strings.Contains(out, "MONITOREXIT: stack underflow") {
			t.Fatalf("expected stack underflow, got: %s", out)
		}
	})

	t.Run("already unlocked error", func(t *testing.T) {
		fr := llNewFrame(opcodes.MONITOREXIT)
		obj := object.MakeEmptyObject()
		push(fr, frames.SetOpRef(obj))
		out := adCaptureStderr(t, func() {
			adRunFrame(fr)
		})
		if !strings.Contains(out, "object is already unlocked") {
			t.Fatalf("expected already unlocked, got: %s", out)
		}
	})

	t.Run("fat lock with nil monitor error", func(t *testing.T) {
		fr := llNewFrame(opcodes.MONITOREXIT)
		obj := object.MakeEmptyObject()
		object.SetObjectFatLocked(obj)
		push(fr, frames.SetOpRef(obj))
		out := adCaptureStderr(t, func() {
			adRunFrame(fr)
		})
		if !strings.Contains(out, "fat lock exists but monitor is nil") {
			t.Fatalf("expected fat lock nil monitor error, got: %s", out)
		}
	})
}

// 16. MULTIANEWARRAY
func TestBcLL_MULTIANEWARRAY(t *testing.T) {
	adInitRuntime(t)

	t.Run("2 dimensions int array", func(t *testing.T) {
		fr := llNewFrame(opcodes.MULTIANEWARRAY)
		adSetCPClassRef(fr, "[[I")
		fr.Meth = []byte{opcodes.MULTIANEWARRAY, 0, 1, 2}
		push(fr, frames.SetOpInt(3)) // dim 0
		push(fr, frames.SetOpInt(4)) // dim 1

		if got := llRunHandler(fr, doMultinewarray); got != 4 {
			t.Fatalf("doMultinewarray returned %d, want 4", got)
		}
		res := fr.OpStack[0].Ref
		if res == nil {
			t.Fatalf("expected non-nil array ref")
		}
	})

	t.Run("3 dimensions float array", func(t *testing.T) {
		fr := llNewFrame(opcodes.MULTIANEWARRAY)
		adSetCPClassRef(fr, "[[[F")
		fr.Meth = []byte{opcodes.MULTIANEWARRAY, 0, 1, 3}
		push(fr, frames.SetOpInt(2))
		push(fr, frames.SetOpInt(3))
		push(fr, frames.SetOpInt(4))

		if got := llRunHandler(fr, doMultinewarray); got != 4 {
			t.Fatalf("doMultinewarray returned %d, want 4", got)
		}
		if fr.OpStack[0].Ref == nil {
			t.Fatalf("expected non-nil array ref")
		}
	})

	t.Run("collapsed zero dimension", func(t *testing.T) {
		fr := llNewFrame(opcodes.MULTIANEWARRAY)
		adSetCPClassRef(fr, "[[I")
		fr.Meth = []byte{opcodes.MULTIANEWARRAY, 0, 1, 2}
		push(fr, frames.SetOpInt(3))
		push(fr, frames.SetOpInt(0))

		out := adCaptureStderr(t, func() {
			if got := llRunHandler(fr, doMultinewarray); got != 4 {
				t.Fatalf("doMultinewarray returned %d, want 4", got)
			}
		})
		if !strings.Contains(out, "dimension of size 0") {
			t.Fatalf("expected warning for dim size 0, got: %s", out)
		}
		if fr.OpStack[0].Ref == nil {
			t.Fatalf("expected non-nil array ref")
		}
	})

	t.Run("negative dimension size", func(t *testing.T) {
		fr := llNewFrame(opcodes.MULTIANEWARRAY)
		adSetCPClassRef(fr, "[[I")
		fr.Meth = []byte{opcodes.MULTIANEWARRAY, 0, 1, 2}
		push(fr, frames.SetOpInt(3))
		push(fr, frames.SetOpInt(-1))

		out := adCaptureStderr(t, func() {
			if got := llRunHandler(fr, doMultinewarray); got != ERROR_OCCURRED {
				t.Fatalf("handler returned %d, want ERROR_OCCURRED", got)
			}
		})
		if !strings.Contains(out, "NegativeArraySizeException") {
			t.Fatalf("expected NegativeArraySizeException, got: %s", out)
		}
	})

	t.Run("dimension count greater than 3", func(t *testing.T) {
		fr := llNewFrame(opcodes.MULTIANEWARRAY)
		adSetCPClassRef(fr, "[[[[I")
		fr.Meth = []byte{opcodes.MULTIANEWARRAY, 0, 1, 4}
		push(fr, frames.SetOpInt(2))
		push(fr, frames.SetOpInt(2))
		push(fr, frames.SetOpInt(2))
		push(fr, frames.SetOpInt(2))

		out := adCaptureStderr(t, func() {
			if got := llRunHandler(fr, doMultinewarray); got != ERROR_OCCURRED {
				t.Fatalf("handler returned %d, want ERROR_OCCURRED", got)
			}
		})
		if !strings.Contains(out, "supports arrays only up to three dimensions") {
			t.Fatalf("expected max 3 dimensions error, got: %s", out)
		}
	})

	t.Run("all raw array types", func(t *testing.T) {
		for _, typeChar := range []string{"Z", "B", "C", "D", "F", "I", "J", "S", "L"} {
			desc := "[[" + typeChar
			if typeChar == "L" {
				desc = "[[Ljava/lang/String;"
			}
			fr := llNewFrame(opcodes.MULTIANEWARRAY)
			adSetCPClassRef(fr, desc)
			fr.Meth = []byte{opcodes.MULTIANEWARRAY, 0, 1, 2}
			push(fr, frames.SetOpInt(2))
			push(fr, frames.SetOpInt(2))
			if got := llRunHandler(fr, doMultinewarray); got != 4 {
				t.Fatalf("type %s: return = %d, want 4", typeChar, got)
			}
			if fr.OpStack[0].Ref == nil {
				t.Fatalf("type %s: expected non-nil ref", typeChar)
			}
		}
	})

	t.Run("unexpected raw array type", func(t *testing.T) {
		fr := llNewFrame(opcodes.MULTIANEWARRAY)
		adSetCPClassRef(fr, "[[X")
		fr.Meth = []byte{opcodes.MULTIANEWARRAY, 0, 1, 2}
		push(fr, frames.SetOpInt(2))
		push(fr, frames.SetOpInt(2))

		out := adCaptureStderr(t, func() {
			if got := llRunHandler(fr, doMultinewarray); got != ERROR_OCCURRED {
				t.Fatalf("handler returned %d, want ERROR_OCCURRED", got)
			}
		})
		if !strings.Contains(out, "Unexpected raw array type") {
			t.Fatalf("expected Unexpected raw array type, got: %s", out)
		}
	})
}

// 17. NEW
func TestBcLL_NEW(t *testing.T) {
	adInitRuntime(t)

	t.Run("instantiate registered class", func(t *testing.T) {
		className := "test/ll/NewTarget"
		adPutClass(className, false)
		fr := llNewFrame(opcodes.NEW)
		adSetCPClassRef(fr, className)
		fr.Meth[0] = opcodes.NEW

		if got := llRunHandler(fr, doNew); got != 3 {
			t.Fatalf("doNew returned %d, want 3", got)
		}
		obj := fr.OpStack[0].Ref
		if obj == nil {
			t.Fatalf("expected created object on stack")
		}
		if obj.KlassName != stringPool.GetStringIndex(&className) {
			t.Fatalf("obj KlassName = %d, want %d", obj.KlassName, stringPool.GetStringIndex(&className))
		}
	})

	t.Run("missing class error", func(t *testing.T) {
		fr := llNewFrame(opcodes.NEW)
		adSetCPClassRef(fr, "test/ll/NoSuchNewClass")
		fr.Meth[0] = opcodes.NEW

		out := adCaptureStderr(t, func() {
			if got := llRunHandler(fr, doNew); got != ERROR_OCCURRED {
				t.Fatalf("doNew returned %d, want ERROR_OCCURRED", got)
			}
		})
		if !strings.Contains(out, "ClassNotLoadedException") {
			t.Fatalf("expected ClassNotLoadedException, got: %s", out)
		}
	})
}

// 18. NEWARRAY
func TestBcLL_NEWARRAY(t *testing.T) {
	globals.InitGlobals("test")

	for _, tc := range []struct {
		name      string
		arrayType byte
	}{
		{"T_BOOLEAN", object.T_BOOLEAN},
		{"T_CHAR", object.T_CHAR},
		{"T_FLOAT", object.T_FLOAT},
		{"T_DOUBLE", object.T_DOUBLE},
		{"T_BYTE", object.T_BYTE},
		{"T_SHORT", object.T_SHORT},
		{"T_INT", object.T_INT},
		{"T_LONG", object.T_LONG},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := llNewFrame(opcodes.NEWARRAY)
			fr.Meth = []byte{opcodes.NEWARRAY, tc.arrayType}
			push(fr, frames.SetOpInt(5))
			if got := llRunHandler(fr, doNewarray); got != 2 {
				t.Fatalf("doNewarray returned %d, want 2", got)
			}
			if fr.OpStack[0].Ref == nil {
				t.Fatalf("expected non-nil array ref on stack")
			}
		})
	}

	t.Run("negative size error", func(t *testing.T) {
		fr := llNewFrame(opcodes.NEWARRAY)
		fr.Meth = []byte{opcodes.NEWARRAY, object.T_INT}
		push(fr, frames.SetOpInt(-5))
		out := adCaptureStderr(t, func() {
			if got := llRunHandler(fr, doNewarray); got != ERROR_OCCURRED {
				t.Fatalf("handler returned %d, want ERROR_OCCURRED", got)
			}
		})
		if !strings.Contains(out, "NegativeArraySizeException") {
			t.Fatalf("expected NegativeArraySizeException, got: %s", out)
		}
	})
}

// 19. NOP
func TestBcLL_NOP(t *testing.T) {
	globals.InitGlobals("test")

	fr := llNewFrame(opcodes.NOP)
	push(fr, frames.SetOpInt(123))
	adRunFrame(fr)
	if fr.PC != 1 {
		t.Fatalf("PC = %d, want 1", fr.PC)
	}
	llAssertTop(t, fr, frames.SetOpInt(123))
}

// 20. POP
func TestBcLL_POP(t *testing.T) {
	globals.InitGlobals("test")

	t.Run("normal pop", func(t *testing.T) {
		fr := llNewFrame(opcodes.POP)
		push(fr, frames.SetOpInt(34))
		push(fr, frames.SetOpInt(21))
		push(fr, frames.SetOpInt(0))
		adRunFrame(fr)
		if fr.TOS != 1 || fr.OpStack[1] != frames.SetOpInt(21) {
			t.Fatalf("TOS = %d, top = %#v", fr.TOS, fr.OpStack[fr.TOS])
		}
	})

	t.Run("pop with tracing", func(t *testing.T) {
		globals.TraceInst = true
		fr := llNewFrame(opcodes.POP)
		push(fr, frames.SetOpInt(1))
		push(fr, frames.SetOpInt(2))
		adRunFrame(fr)
		if fr.TOS != 0 || fr.OpStack[0] != frames.SetOpInt(1) {
			t.Fatalf("TOS = %d, top = %#v", fr.TOS, fr.OpStack[fr.TOS])
		}
		globals.TraceInst = false
	})

	t.Run("stack underflow error", func(t *testing.T) {
		fr := llNewFrame(opcodes.POP)
		out := adCaptureStderr(t, func() {
			adRunFrame(fr)
		})
		if !strings.Contains(out, "stack underflow in POP") {
			t.Fatalf("expected stack underflow, got: %s", out)
		}
	})
}

// 21. POP2
func TestBcLL_POP2(t *testing.T) {
	globals.InitGlobals("test")

	t.Run("normal pop2", func(t *testing.T) {
		fr := llNewFrame(opcodes.POP2)
		push(fr, frames.SetOpLong(34))
		push(fr, frames.SetOpLong(21))
		push(fr, frames.SetOpLong(10))
		adRunFrame(fr)
		if fr.TOS != 1 || fr.OpStack[1] != frames.SetOpLong(21) {
			t.Fatalf("TOS = %d, top = %#v", fr.TOS, fr.OpStack[fr.TOS])
		}
	})

	t.Run("pop2 with tracing", func(t *testing.T) {
		globals.TraceInst = true
		fr := llNewFrame(opcodes.POP2)
		push(fr, frames.SetOpLong(1))
		push(fr, frames.SetOpLong(2))
		adRunFrame(fr)
		if fr.TOS != 0 || fr.OpStack[0] != frames.SetOpLong(1) {
			t.Fatalf("TOS = %d, top = %#v", fr.TOS, fr.OpStack[fr.TOS])
		}
		globals.TraceInst = false
	})

	t.Run("stack underflow error", func(t *testing.T) {
		fr := llNewFrame(opcodes.POP2)
		out := adCaptureStderr(t, func() {
			adRunFrame(fr)
		})
		if !strings.Contains(out, "stack underflow in POP") {
			t.Fatalf("expected stack underflow, got: %s", out)
		}
	})
}

// 22. PUTFIELD
func TestBcLL_PUTFIELD(t *testing.T) {
	globals.InitGlobals("test")

	t.Run("field types", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			fldType string
			val     frames.Operand
			wantVal any
		}{
			{"Int", types.Int, frames.SetOpInt(26), int64(26)},
			{"Long", types.Long, frames.SetOpLong(0x1234567890abcdef), int64(0x1234567890abcdef)},
			{"Byte", types.Byte, frames.SetOpByte(127), int64(127)},
			{"Short", types.Short, frames.SetOpShort(32000), int64(32000)},
			{"Float", types.Float, frames.SetOpFloat(3.14), float64(float32(3.14))},
			{"Double", types.Double, frames.SetOpDouble(2.71828), 2.71828},
		} {
			t.Run(tc.name, func(t *testing.T) {
				fr := llFieldFrame(opcodes.PUTFIELD, "test/ll/PutTarget", "value", tc.fldType)
				obj := object.MakeEmptyObject()
				obj.FieldTable["value"] = object.Field{Ftype: tc.fldType, Fvalue: int64(0)}
				push(fr, frames.SetOpRef(obj))
				push(fr, tc.val)
				if got := llRunHandler(fr, doPutfield); got != 3 {
					t.Fatalf("doPutfield returned %d, want 3", got)
				}
				if obj.FieldTable["value"].Fvalue != tc.wantVal {
					t.Fatalf("field value = %#v, want %#v", obj.FieldTable["value"].Fvalue, tc.wantVal)
				}
			})
		}
	})

	t.Run("reference and array field", func(t *testing.T) {
		fr := llFieldFrame(opcodes.PUTFIELD, "test/ll/PutTarget", "refVal", "Ljava/lang/Object;")
		obj := object.MakeEmptyObject()
		refTarget := object.MakeEmptyObject()
		obj.FieldTable["refVal"] = object.Field{Ftype: "Ljava/lang/Object;", Fvalue: nil}
		push(fr, frames.SetOpRef(obj))
		push(fr, frames.SetOpRef(refTarget))
		if got := llRunHandler(fr, doPutfield); got != 3 {
			t.Fatalf("doPutfield returned %d, want 3", got)
		}
		if obj.FieldTable["refVal"].Fvalue != refTarget {
			t.Fatalf("expected refTarget in fieldTable")
		}

		// Array object unwrapping
		fr2 := llFieldFrame(opcodes.PUTFIELD, "test/ll/PutTarget", "arrVal", "[I")
		arrObj := object.Make1DimArray(object.T_INT, 5)
		obj.FieldTable["arrVal"] = object.Field{Ftype: "[I", Fvalue: nil}
		push(fr2, frames.SetOpRef(obj))
		push(fr2, frames.SetOpRef(arrObj))
		if got := llRunHandler(fr2, doPutfield); got != 3 {
			t.Fatalf("doPutfield returned %d, want 3", got)
		}
	})

	t.Run("empty field table error", func(t *testing.T) {
		fr := llFieldFrame(opcodes.PUTFIELD, "test/ll/PutTarget", "missing", types.Int)
		obj := object.MakeEmptyObject() // empty field table
		push(fr, frames.SetOpRef(obj))
		push(fr, frames.SetOpInt(42))
		out := adCaptureStderr(t, func() {
			if got := llRunHandler(fr, doPutfield); got != ERROR_OCCURRED {
				t.Fatalf("handler returned %d, want ERROR_OCCURRED", got)
			}
		})
		if !strings.Contains(out, "NoSuchFieldException") {
			t.Fatalf("expected NoSuchFieldException, got: %s", out)
		}
	})

	t.Run("field not present error", func(t *testing.T) {
		fr := llFieldFrame(opcodes.PUTFIELD, "test/ll/PutTarget", "missing", types.Int)
		obj := object.MakeEmptyObject()
		obj.FieldTable["other"] = object.Field{Ftype: types.Int, Fvalue: int64(1)}
		push(fr, frames.SetOpRef(obj))
		push(fr, frames.SetOpInt(42))
		out := adCaptureStderr(t, func() {
			if got := llRunHandler(fr, doPutfield); got != ERROR_OCCURRED {
				t.Fatalf("handler returned %d, want ERROR_OCCURRED", got)
			}
		})
		if !strings.Contains(out, "NoSuchFieldException") {
			t.Fatalf("expected NoSuchFieldException, got: %s", out)
		}
	})

	t.Run("attempt to update static field error", func(t *testing.T) {
		fr := llFieldFrame(opcodes.PUTFIELD, "test/ll/PutTarget", "staticFld", types.Static+types.Int)
		obj := object.MakeEmptyObject()
		obj.FieldTable["staticFld"] = object.Field{Ftype: types.Static + types.Int, Fvalue: int64(10)}
		push(fr, frames.SetOpRef(obj))
		push(fr, frames.SetOpInt(42))
		out := adCaptureStderr(t, func() {
			if got := llRunHandler(fr, doPutfield); got != ERROR_OCCURRED {
				t.Fatalf("handler returned %d, want ERROR_OCCURRED", got)
			}
		})
		if !strings.Contains(out, "invalid attempt to update a static variable") {
			t.Fatalf("expected static error, got: %s", out)
		}
	})

	t.Run("verbose tracing", func(t *testing.T) {
		globals.TraceVerbose = true
		fr := llFieldFrame(opcodes.PUTFIELD, "test/ll/PutTarget", "val", types.Int)
		obj := object.MakeEmptyObject()
		obj.FieldTable["val"] = object.Field{Ftype: types.Int, Fvalue: int64(0)}
		push(fr, frames.SetOpRef(obj))
		push(fr, frames.SetOpInt(10))
		if got := llRunHandler(fr, doPutfield); got != 3 {
			t.Fatalf("doPutfield returned %d, want 3", got)
		}
		globals.TraceVerbose = false
	})
}

// 23. PUTSTATIC
func TestBcLL_PUTSTATIC(t *testing.T) {
	adInitRuntime(t)

	className := "test/ll/StaticTarget"
	adPutClass(className, false)
	staticClass := classloader.MethAreaFetch(className)
	staticClass.Data.ClInit = types.ClInitRun

	t.Run("static types", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			fldName string
			fldType string
			val     frames.Operand
			wantVal any
		}{
			{"Bool", "b", types.Bool, frames.SetOpBool(1), int64(1)},
			{"Int", "i", types.Int, frames.SetOpInt(123), int64(123)},
			{"Long", "l", types.Long, frames.SetOpLong(0x123456789a), int64(0x123456789a)},
			{"Char", "c", types.Char, frames.SetOpChar(65), int64(65)},
			{"Short", "s", types.Short, frames.SetOpShort(1234), int64(1234)},
			{"Byte", "by", types.Byte, frames.SetOpByte(55), int64(55)},
			{"Float", "f", types.Float, frames.SetOpFloat(2.5), float64(float32(2.5))},
			{"Double", "d", types.Double, frames.SetOpDouble(3.1415), 3.1415},
		} {
			t.Run(tc.name, func(t *testing.T) {
				fieldName := className + "." + tc.fldName
				_ = statics.AddStatic(fieldName, statics.Static{Type: tc.fldType, Value: int64(0)})
				fr := llFieldFrame(opcodes.PUTSTATIC, className, tc.fldName, tc.fldType)
				push(fr, tc.val)
				if got := llRunHandler(fr, doPutStatic); got != 3 {
					t.Fatalf("doPutStatic returned %d, want 3", got)
				}
				s, ok := statics.QueryStatic(className, tc.fldName)
				if !ok || s.Value != tc.wantVal {
					t.Fatalf("query static = %#v, want %#v", s.Value, tc.wantVal)
				}
			})
		}
	})

	t.Run("object reference and nil", func(t *testing.T) {
		obj := object.MakeEmptyObject()
		_ = statics.AddStatic(className+".objRef", statics.Static{Type: "Ljava/lang/Object;", Value: nil})
		fr := llFieldFrame(opcodes.PUTSTATIC, className, "objRef", "Ljava/lang/Object;")
		push(fr, frames.SetOpRef(obj))
		if got := llRunHandler(fr, doPutStatic); got != 3 {
			t.Fatalf("doPutStatic returned %d, want 3", got)
		}

		// Nil / empty reference
		fr2 := llFieldFrame(opcodes.PUTSTATIC, className, "objRef", "Ljava/lang/Object;")
		push(fr2, frames.SetOpRef(nil))
		if got := llRunHandler(fr2, doPutStatic); got != 3 {
			t.Fatalf("doPutStatic returned %d, want 3", got)
		}
	})

	t.Run("tracing enabled", func(t *testing.T) {
		globals.TraceInst = true
		_ = statics.AddStatic(className+".traced", statics.Static{Type: types.Int, Value: int64(0)})
		fr := llFieldFrame(opcodes.PUTSTATIC, className, "traced", types.Int)
		push(fr, frames.SetOpInt(99))
		if got := llRunHandler(fr, doPutStatic); got != 3 {
			t.Fatalf("doPutStatic returned %d, want 3", got)
		}
		globals.TraceInst = false
	})

	t.Run("missing static field error", func(t *testing.T) {
		fr := llFieldFrame(opcodes.PUTSTATIC, className, "nonExistentField", types.Int)
		push(fr, frames.SetOpInt(1))
		out := adCaptureStderr(t, func() {
			if got := llRunHandler(fr, doPutStatic); got != ERROR_OCCURRED {
				t.Fatalf("handler returned %d, want ERROR_OCCURRED", got)
			}
		})
		if !strings.Contains(out, "could not find static field") {
			t.Fatalf("expected missing static field error, got: %s", out)
		}
	})

	t.Run("missing class error", func(t *testing.T) {
		fr := llFieldFrame(opcodes.PUTSTATIC, "test/ll/NoSuchStaticClass", "missing", types.Int)
		push(fr, frames.SetOpInt(1))
		out := adCaptureStderr(t, func() {
			if got := llRunHandler(fr, doPutStatic); got != ERROR_OCCURRED {
				t.Fatalf("handler returned %d, want ERROR_OCCURRED", got)
			}
		})
		if !strings.Contains(out, "could not load class") {
			t.Fatalf("expected could not load class error, got: %s", out)
		}
	})
}

// 24. RET
func TestBcLL_RET(t *testing.T) {
	globals.InitGlobals("test")

	t.Run("normal RET", func(t *testing.T) {
		fr := llNewFrame(opcodes.RET)
		fr.Meth = []byte{opcodes.RET, 2}
		fr.Locals = make([]frames.Operand, 3)
		fr.Locals[2] = frames.SetOpInt64(456)
		got := llRunHandler(fr, doRet)
		if got != 456 {
			t.Fatalf("doRet returned %d, want 456", got)
		}
	})

	t.Run("WIDE RET", func(t *testing.T) {
		fr := llNewFrame(opcodes.WIDE)
		fr.Meth = []byte{opcodes.WIDE, opcodes.RET, 1, 4} // index 260
		fr.Locals = make([]frames.Operand, 261)
		fr.Locals[260] = frames.SetOpInt64(789)
		adRunFrame(fr)
		if fr.PC != 790 || fr.WideInEffect {
			t.Fatalf("PC = %d, WideInEffect = %v", fr.PC, fr.WideInEffect)
		}
	})
}

// 25. RETURN
func TestBcLL_RETURN(t *testing.T) {
	globals.InitGlobals("test")

	t.Run("normal return", func(t *testing.T) {
		caller := llNewFrame(opcodes.NOP)
		current := llNewFrame(opcodes.RETURN)
		fs := frames.CreateFrameStack()
		fs.PushFront(caller)
		fs.PushFront(current)
		current.FrameStack = fs
		interpret(fs)

		if fs.Len() != 1 || fs.Front().Value != caller {
			t.Fatalf("expected caller remaining on stack, got %d frames", fs.Len())
		}
	})

	t.Run("synchronized return unlocks object", func(t *testing.T) {
		for _, traceOn := range []bool{false, true} {
			globals.TraceInst = traceOn
			caller := llNewFrame(opcodes.NOP)
			current := llNewFrame(opcodes.RETURN)
			current.Thread = 2
			obj := object.MakeEmptyObject()
			if err := obj.ObjLock(int32(current.Thread)); err != nil {
				t.Fatalf("ObjLock: %v", err)
			}
			current.ObjSync = obj

			fs := frames.CreateFrameStack()
			fs.PushFront(caller)
			fs.PushFront(current)
			current.FrameStack = fs
			interpret(fs)

			if object.IsObjectLocked(obj) {
				t.Fatalf("traceOn=%v: expected object unlocked", traceOn)
			}
			globals.TraceInst = false
		}
	})
}

// 26. SALOAD
func TestBcLL_SALOAD(t *testing.T) {
	globals.InitGlobals("test")

	t.Run("normal load positive and negative", func(t *testing.T) {
		arrObj := object.Make1DimArray(object.T_SHORT, 2)
		arrObj.FieldTable["value"] = object.Field{
			Ftype:  types.ShortArray,
			Fvalue: []int64{500, -1000},
		}

		fr := llNewFrame(opcodes.SALOAD)
		push(fr, frames.SetOpRef(arrObj))
		push(fr, frames.SetOpInt(0))
		if got := llRunHandler(fr, doIaload); got != 1 || fr.OpStack[0].Int != 500 {
			t.Fatalf("index 0: ret=%d top=%#v, want 500", got, fr.OpStack[0])
		}

		fr = llNewFrame(opcodes.SALOAD)
		push(fr, frames.SetOpRef(arrObj))
		push(fr, frames.SetOpInt(1))
		if got := llRunHandler(fr, doIaload); got != 1 || fr.OpStack[0].Int != -1000 {
			t.Fatalf("index 1: ret=%d top=%#v, want -1000", got, fr.OpStack[0])
		}
	})

	t.Run("null pointer error", func(t *testing.T) {
		fr := llNewFrame(opcodes.SALOAD)
		push(fr, frames.SetOpRef(nil))
		push(fr, frames.SetOpInt(0))
		out := adCaptureStderr(t, func() {
			if got := llRunHandler(fr, doIaload); got != ERROR_OCCURRED {
				t.Fatalf("handler returned %d, want ERROR_OCCURRED", got)
			}
		})
		if !strings.Contains(out, "NullPointerException") {
			t.Fatalf("expected NullPointerException, got: %s", out)
		}
	})

	t.Run("index out of bounds errors", func(t *testing.T) {
		arrObj := object.Make1DimArray(object.T_SHORT, 2)
		for _, idx := range []int32{-1, 2} {
			fr := llNewFrame(opcodes.SALOAD)
			push(fr, frames.SetOpRef(arrObj))
			push(fr, frames.SetOpInt(idx))
			out := adCaptureStderr(t, func() {
				if got := llRunHandler(fr, doIaload); got != ERROR_OCCURRED {
					t.Fatalf("handler returned %d, want ERROR_OCCURRED", got)
				}
			})
			if !strings.Contains(out, "ArrayIndexOutOfBoundsException") {
				t.Fatalf("expected ArrayIndexOutOfBoundsException, got: %s", out)
			}
		}
	})
}

// 27. SASTORE
func TestBcLL_SASTORE(t *testing.T) {
	globals.InitGlobals("test")

	t.Run("normal store", func(t *testing.T) {
		arrObj := object.Make1DimArray(object.T_SHORT, 3)
		fr := llNewFrame(opcodes.SASTORE)
		push(fr, frames.SetOpRef(arrObj))
		push(fr, frames.SetOpInt(1))
		push(fr, frames.SetOpShort(300))

		if got := llRunHandler(fr, doIastore); got != 1 {
			t.Fatalf("doIastore returned %d, want 1", got)
		}
		arr := arrObj.FieldTable["value"].Fvalue.([]int64)
		if arr[1] != 300 {
			t.Fatalf("stored value = %d, want 300", arr[1])
		}
	})

	t.Run("null pointer error", func(t *testing.T) {
		fr := llNewFrame(opcodes.SASTORE)
		push(fr, frames.SetOpRef(nil))
		push(fr, frames.SetOpInt(0))
		push(fr, frames.SetOpShort(10))
		out := adCaptureStderr(t, func() {
			if got := llRunHandler(fr, doIastore); got != ERROR_OCCURRED {
				t.Fatalf("handler returned %d, want ERROR_OCCURRED", got)
			}
		})
		if !strings.Contains(out, "NullPointerException") {
			t.Fatalf("expected NullPointerException, got: %s", out)
		}
	})

	t.Run("invalid array field type error", func(t *testing.T) {
		obj := object.MakeEmptyObject()
		obj.FieldTable["value"] = object.Field{Ftype: "[Z", Fvalue: []int64{1, 2}}
		fr := llNewFrame(opcodes.SASTORE)
		push(fr, frames.SetOpRef(obj))
		push(fr, frames.SetOpInt(0))
		push(fr, frames.SetOpShort(10))
		out := adCaptureStderr(t, func() {
			if got := llRunHandler(fr, doIastore); got != ERROR_OCCURRED {
				t.Fatalf("handler returned %d, want ERROR_OCCURRED", got)
			}
		})
		if !strings.Contains(out, "ArrayStoreException") {
			t.Fatalf("expected ArrayStoreException, got: %s", out)
		}
	})

	t.Run("index out of bounds errors", func(t *testing.T) {
		arrObj := object.Make1DimArray(object.T_SHORT, 3)
		for _, idx := range []int32{-1, 3} {
			fr := llNewFrame(opcodes.SASTORE)
			push(fr, frames.SetOpRef(arrObj))
			push(fr, frames.SetOpInt(idx))
			push(fr, frames.SetOpShort(10))
			out := adCaptureStderr(t, func() {
				if got := llRunHandler(fr, doIastore); got != ERROR_OCCURRED {
					t.Fatalf("handler returned %d, want ERROR_OCCURRED", got)
				}
			})
			if !strings.Contains(out, "ArrayIndexOutOfBoundsException") {
				t.Fatalf("expected ArrayIndexOutOfBoundsException, got: %s", out)
			}
		}
	})
}

// 28. SIPUSH
func TestBcLL_SIPUSH(t *testing.T) {
	globals.InitGlobals("test")

	t.Run("positive value", func(t *testing.T) {
		fr := llNewFrame(opcodes.SIPUSH)
		fr.Meth = []byte{opcodes.SIPUSH, 0x01, 0x02} // 258
		adRunFrame(fr)
		if fr.PC != 3 {
			t.Fatalf("PC = %d, want 3", fr.PC)
		}
		llAssertTop(t, fr, frames.SetOpInt64(258))
	})

	t.Run("negative value sign extension", func(t *testing.T) {
		fr := llNewFrame(opcodes.SIPUSH)
		fr.Meth = []byte{opcodes.SIPUSH, 0xFF, 0xFE} // -2
		adRunFrame(fr)
		if fr.PC != 3 {
			t.Fatalf("PC = %d, want 3", fr.PC)
		}
		llAssertTop(t, fr, frames.SetOpInt64(-2))
	})
}

// 29. SWAP
func TestBcLL_SWAP(t *testing.T) {
	globals.InitGlobals("test")

	fr := llNewFrame(opcodes.SWAP)
	push(fr, frames.SetOpInt(34))
	push(fr, frames.SetOpInt(21)) // TOS = 21
	adRunFrame(fr)
	if fr.TOS != 1 {
		t.Fatalf("TOS = %d, want 1", fr.TOS)
	}
	adAssertStack(t, fr, []frames.Operand{frames.SetOpInt(21), frames.SetOpInt(34)})
}

// 30. TABLESWITCH
func TestBcLL_TABLESWITCH(t *testing.T) {
	globals.InitGlobals("test")

	buildTableSwitchFrame := func(key int64) *frames.Frame {
		fr := llNewFrame(opcodes.TABLESWITCH)
		push(fr, frames.SetOpLong(key))
		// PC=0: padding is 3 bytes (0, 0, 0)
		fr.Meth = append(fr.Meth, 0, 0, 0)
		// default jump = 100
		fr.Meth = append(fr.Meth, 0, 0, 0, 100)
		// low = 5
		fr.Meth = append(fr.Meth, 0, 0, 0, 5)
		// high = 7
		fr.Meth = append(fr.Meth, 0, 0, 0, 7)
		// jump offsets for 5, 6, 7
		fr.Meth = append(fr.Meth, 0, 0, 0, 30) // case 5: 30
		fr.Meth = append(fr.Meth, 0, 0, 0, 40) // case 6: 40
		fr.Meth = append(fr.Meth, 0, 0, 0, 60) // case 7: 60
		return fr
	}

	t.Run("low match", func(t *testing.T) {
		fr := buildTableSwitchFrame(5)
		adRunFrame(fr)
		if fr.PC != 30 || fr.TOS != -1 {
			t.Fatalf("PC = %d, TOS = %d", fr.PC, fr.TOS)
		}
	})

	t.Run("middle match", func(t *testing.T) {
		fr := buildTableSwitchFrame(6)
		adRunFrame(fr)
		if fr.PC != 40 || fr.TOS != -1 {
			t.Fatalf("PC = %d, TOS = %d", fr.PC, fr.TOS)
		}
	})

	t.Run("high match", func(t *testing.T) {
		fr := buildTableSwitchFrame(7)
		adRunFrame(fr)
		if fr.PC != 60 || fr.TOS != -1 {
			t.Fatalf("PC = %d, TOS = %d", fr.PC, fr.TOS)
		}
	})

	t.Run("default below low", func(t *testing.T) {
		fr := buildTableSwitchFrame(3)
		adRunFrame(fr)
		if fr.PC != 100 || fr.TOS != -1 {
			t.Fatalf("PC = %d, TOS = %d", fr.PC, fr.TOS)
		}
	})

	t.Run("default above high", func(t *testing.T) {
		fr := buildTableSwitchFrame(10)
		adRunFrame(fr)
		if fr.PC != 100 || fr.TOS != -1 {
			t.Fatalf("PC = %d, TOS = %d", fr.PC, fr.TOS)
		}
	})

	t.Run("single case", func(t *testing.T) {
		fr := llNewFrame(opcodes.TABLESWITCH)
		push(fr, frames.SetOpLong(5))
		fr.Meth = append(fr.Meth, 0, 0, 0)
		fr.Meth = append(fr.Meth, 0, 0, 0, 100) // default 100
		fr.Meth = append(fr.Meth, 0, 0, 0, 5)   // low 5
		fr.Meth = append(fr.Meth, 0, 0, 0, 5)   // high 5
		fr.Meth = append(fr.Meth, 0, 0, 0, 42)  // case 5: 42
		adRunFrame(fr)
		if fr.PC != 42 || fr.TOS != -1 {
			t.Fatalf("PC = %d, TOS = %d", fr.PC, fr.TOS)
		}
	})

	t.Run("alignment padding variants", func(t *testing.T) {
		for pad := 0; pad < 4; pad++ {
			fr := llNewFrame(opcodes.NOP)
			prefix := make([]byte, pad)
			for i := range prefix {
				prefix[i] = opcodes.NOP
			}
			fr.Meth = append(prefix, opcodes.TABLESWITCH)
			push(fr, frames.SetOpLong(5))
			fr.PC = pad

			expectedPadding := 4 - ((fr.PC + 1) % 4)
			if expectedPadding == 4 {
				expectedPadding = 0
			}
			fr.Meth = append(fr.Meth, make([]byte, expectedPadding)...)
			fr.Meth = append(fr.Meth, 0, 0, 0, 80) // default 80
			fr.Meth = append(fr.Meth, 0, 0, 0, 5)  // low 5
			fr.Meth = append(fr.Meth, 0, 0, 0, 5)  // high 5
			fr.Meth = append(fr.Meth, 0, 0, 0, 25) // jump 25

			got := llRunHandler(fr, doTableswitch)
			if got != 25 {
				t.Fatalf("padding %d: got jump %d, want 25", pad, got)
			}
		}
	})
}

// XISUB

func TestXisub_OpcodeDefinition(t *testing.T) {
	if opcodes.XISUB != 0xE1 {
		t.Fatalf("expected opcodes.XISUB == 0xE1, got 0x%02X", opcodes.XISUB)
	}
	if int(opcodes.XISUB) >= len(opcodes.BytecodeNames) || opcodes.BytecodeNames[opcodes.XISUB] != "XISUB" {
		t.Fatalf("expected opcodes.BytecodeNames[0xE1] == \"XISUB\", got %q", opcodes.BytecodeNames[opcodes.XISUB])
	}
	if DispatchTable[opcodes.XISUB] == nil {
		t.Fatalf("expected DispatchTable[opcodes.XISUB] to be initialized")
	}
}

func TestXisub_FastSwitchPath(t *testing.T) {
	globals.InitGlobals("test")
	savedTrace := globals.TraceInst
	defer func() { globals.TraceInst = savedTrace }()
	globals.TraceInst = false

	tests := []struct {
		name   string
		locals []int32
		idx1   byte
		idx2   byte
		want   int64
	}{
		{"PositiveDiff", []int32{10, 3}, 0, 1, 7},
		{"NegativeDiffOrderMatters", []int32{10, 3}, 1, 0, -7},
		{"SameLocalYieldsZero", []int32{0, 42, 0, 0}, 1, 1, 0},
		{"SubtractNegative", []int32{5, -8}, 0, 1, 13},
		{"Int32UnderflowWrapsToMaxInt32", []int32{math.MinInt32, 1}, 0, 1, math.MaxInt32},
		{"Int32OverflowWrapsToMinInt32", []int32{math.MaxInt32, -1}, 0, 1, math.MinInt32},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fr := frames.CreateFrame(4)
			fr.ClName = "TestXisub"
			fr.MethName = tc.name
			fr.Meth = []byte{opcodes.XISUB, tc.idx1, tc.idx2}
			fr.Locals = make([]frames.Operand, len(tc.locals))
			for i, v := range tc.locals {
				fr.Locals[i] = frames.SetOpInt(v)
			}

			fs := frames.CreateFrameStack()
			_ = frames.PushFrame(fs, fr)
			interpret(fs)

			if fr.PC != 3 {
				t.Errorf("expected PC=3, got %d", fr.PC)
			}
			if fr.TOS != 0 {
				t.Fatalf("expected TOS=0, got %d", fr.TOS)
			}
			if fr.OpStack[0].Int != tc.want {
				t.Errorf("expected %d, got %d", tc.want, fr.OpStack[0].Int)
			}
			if fr.OpStack[0].Cat != frames.OpInt {
				t.Errorf("expected Cat=OpInt (%c), got %c", frames.OpInt, fr.OpStack[0].Cat)
			}
		})
	}

	t.Run("ChainedXisubAndFollowingInstruction", func(t *testing.T) {
		// (locals[3] - locals[1]) + (locals[2] - locals[0])
		// = (50 - 15) + (20 - 5) = 35 + 15 = 50
		fr := frames.CreateFrame(4)
		fr.ClName = "TestXisub"
		fr.MethName = "chained"
		fr.Meth = []byte{
			opcodes.XISUB, 3, 1,
			opcodes.XISUB, 2, 0,
			opcodes.IADD,
		}
		fr.Locals = []frames.Operand{
			frames.SetOpInt(5),
			frames.SetOpInt(15),
			frames.SetOpInt(20),
			frames.SetOpInt(50),
		}

		fs := frames.CreateFrameStack()
		_ = frames.PushFrame(fs, fr)
		interpret(fs)

		if fr.PC != 7 || fr.TOS != 0 || fr.OpStack[0].Int != 50 {
			t.Fatalf("unexpected state: PC=%d TOS=%d top=%d", fr.PC, fr.TOS, fr.OpStack[0].Int)
		}
	})
}

func TestXisub_TracingAndDispatchTablePath(t *testing.T) {
	globals.InitGlobals("test")
	savedTrace := globals.TraceInst
	savedStats := globals.TraceStats
	savedFreq := globals.XisubFrequency.Load()
	defer func() {
		globals.TraceInst = savedTrace
		globals.TraceStats = savedStats
		globals.XisubFrequency.Store(savedFreq)
	}()

	// Exercise the TraceInst loop -> EmitTraceData + DispatchTable[XISUB] -> doXisub
	globals.TraceInst = true
	globals.TraceStats = true
	globals.XisubFrequency.Store(0)

	fr := frames.CreateFrame(4)
	fr.ClName = "TestXisub"
	fr.MethName = "traced"
	fr.Meth = []byte{
		opcodes.XISUB, 0, 1, // 100 - 37 = 63
		opcodes.XISUB, 2, 3, // MinInt32 - 1 = MaxInt32
	}
	fr.Locals = []frames.Operand{
		frames.SetOpInt(100),
		frames.SetOpInt(37),
		frames.SetOpInt(math.MinInt32),
		frames.SetOpInt(1),
	}

	fs := frames.CreateFrameStack()
	_ = frames.PushFrame(fs, fr)
	interpret(fs)

	if fr.PC != 6 || fr.TOS != 1 {
		t.Fatalf("expected PC=6 TOS=1, got PC=%d TOS=%d", fr.PC, fr.TOS)
	}
	if fr.OpStack[0].Int != 63 || fr.OpStack[0].Cat != frames.OpInt {
		t.Errorf("OpStack[0]: got (%d, %c), want (63, I)", fr.OpStack[0].Int, fr.OpStack[0].Cat)
	}
	if fr.OpStack[1].Int != math.MaxInt32 || fr.OpStack[1].Cat != frames.OpInt {
		t.Errorf("OpStack[1]: got (%d, %c), want (%d, I)", fr.OpStack[1].Int, fr.OpStack[1].Cat, math.MaxInt32)
	}
	if globals.XisubFrequency.Load() != int64(2) {
		t.Errorf("expected XisubFrequency=2 with TraceStats=true, got %d", globals.XisubFrequency.Load())
	}

	// Direct doXisub with TraceStats == false should not increment XisubFrequency
	globals.TraceStats = false
	fr2 := frames.CreateFrame(4)
	fr2.Meth = []byte{opcodes.XISUB, 1, 0}
	fr2.Locals = []frames.Operand{frames.SetOpInt(4), frames.SetOpInt(9)}
	if ret := doXisub(fr2, 0); ret != 3 {
		t.Fatalf("expected doXisub ret=3, got %d", ret)
	}
	if fr2.OpStack[0].Int != 5 || fr2.OpStack[0].Cat != frames.OpInt {
		t.Errorf("expected (5, I), got (%d, %c)", fr2.OpStack[0].Int, fr2.OpStack[0].Cat)
	}
	if globals.XisubFrequency.Load() != int64(2) {
		t.Errorf("expected XisubFrequency unchanged (2) with TraceStats=false, got %d", globals.XisubFrequency.Load())
	}
}

func TestXisub_EndToEndCodeCheckAndInterpretParity(t *testing.T) {
	globals.InitGlobals("test")
	savedXisub := globals.Xisub
	savedTrace := globals.TraceInst
	defer func() {
		globals.Xisub = savedXisub
		globals.TraceInst = savedTrace
	}()
	globals.TraceInst = false

	origCode := []byte{
		opcodes.ILOAD_2,
		opcodes.ILOAD_1,
		opcodes.ISUB,
		opcodes.ISTORE_3,
	}
	fusedCode := append([]byte(nil), origCode...)

	cp := &classloader.CPool{CpIndex: make([]classloader.CpEntry, 2)}
	globals.Xiadd = true
	if err := classloader.CheckCodeValidity(&fusedCode, cp, 4, 4, classloader.AccessFlags{}, nil); err != nil {
		t.Fatalf("CheckCodeValidity failed: %v", err)
	}
	if fusedCode[0] != opcodes.XISUB || fusedCode[1] != 2 || fusedCode[2] != 1 {
		t.Fatalf("expected XISUB fusion [E1 02 01 ...], got % X", fusedCode)
	}

	runCode := func(code []byte) *frames.Frame {
		fr := frames.CreateFrame(4)
		fr.ClName = "TestXisub"
		fr.MethName = "e2e"
		fr.Meth = code
		fr.Locals = []frames.Operand{
			frames.SetOpInt(0),
			frames.SetOpInt(17),
			frames.SetOpInt(42),
			frames.SetOpInt(0),
		}
		fs := frames.CreateFrameStack()
		_ = frames.PushFrame(fs, fr)
		interpret(fs)
		return fr
	}

	frOrig := runCode(origCode)
	frFused := runCode(fusedCode)

	if frFused.Locals[3].Int != 25 || frOrig.Locals[3].Int != 25 {
		t.Fatalf("expected locals[3]=25, got fused=%d orig=%d", frFused.Locals[3].Int, frOrig.Locals[3].Int)
	}
	if frFused.PC != frOrig.PC || frFused.TOS != frOrig.TOS {
		t.Fatalf("PC/TOS mismatch: fused=(%d,%d) orig=(%d,%d)", frFused.PC, frFused.TOS, frOrig.PC, frOrig.TOS)
	}
}

// XIMULT
func TestXimult_OpcodeDefinition(t *testing.T) {
	if opcodes.XIMULT != 0xE2 {
		t.Fatalf("expected opcodes.XIMULT == 0xE2, got 0x%02X", opcodes.XIMULT)
	}
	if int(opcodes.XIMULT) >= len(opcodes.BytecodeNames) || opcodes.BytecodeNames[opcodes.XIMULT] != "XIMULT" {
		t.Fatalf("expected opcodes.BytecodeNames[0xE2] == \"XIMULT\", got %q", opcodes.BytecodeNames[opcodes.XIMULT])
	}
	if DispatchTable[opcodes.XIMULT] == nil {
		t.Fatalf("expected DispatchTable[opcodes.XIMULT] to be initialized")
	}
}

func TestXimult_FastSwitchPath(t *testing.T) {
	globals.InitGlobals("test")
	savedTrace := globals.TraceInst
	savedStats := globals.TraceStats
	savedFreq := globals.XimultFrequency.Load()
	defer func() {
		globals.TraceInst = savedTrace
		globals.TraceStats = savedStats
		globals.XimultFrequency.Store(savedFreq)
	}()
	globals.TraceInst = false
	globals.TraceStats = false
	globals.XimultFrequency.Store(0)

	tests := []struct {
		name   string
		locals []int32
		idx1   byte
		idx2   byte
		want   int64
	}{
		{"PositiveProduct", []int32{6, 7}, 0, 1, 42},
		{"NegativeTimesPositive", []int32{-6, 7}, 0, 1, -42},
		{"NegativeTimesNegative", []int32{-6, -7}, 0, 1, 42},
		{"MultiplyByZero", []int32{12345, 0}, 0, 1, 0},
		{"SquareSameLocal", []int32{0, 12, 0, 0}, 1, 1, 144},
		{"Int32OverflowWrapsToZero", []int32{0x10000, 0x10000}, 0, 1, 0},
		{"Int32OverflowMaxTimesTwo", []int32{math.MaxInt32, 2}, 0, 1, -2},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fr := frames.CreateFrame(4)
			fr.ClName = "TestXimult"
			fr.MethName = tc.name
			fr.Meth = []byte{opcodes.XIMULT, tc.idx1, tc.idx2}
			fr.Locals = make([]frames.Operand, len(tc.locals))
			for i, v := range tc.locals {
				fr.Locals[i] = frames.SetOpInt(v)
			}

			fs := frames.CreateFrameStack()
			_ = frames.PushFrame(fs, fr)
			interpret(fs)

			if fr.PC != 3 {
				t.Errorf("expected PC=3, got %d", fr.PC)
			}
			if fr.TOS != 0 {
				t.Fatalf("expected TOS=0, got %d", fr.TOS)
			}
			if fr.OpStack[0].Int != tc.want {
				t.Errorf("expected %d, got %d", tc.want, fr.OpStack[0].Int)
			}
			if fr.OpStack[0].Cat != frames.OpInt {
				t.Errorf("expected Cat=OpInt (%c), got %c", frames.OpInt, fr.OpStack[0].Cat)
			}
		})
	}

	if globals.XimultFrequency.Load() != 0 {
		t.Errorf("expected XimultFrequency=0 when TraceStats=false, got %d", globals.XimultFrequency.Load())
	}

	t.Run("ChainedXimultWithTraceStats", func(t *testing.T) {
		// (locals[3] * locals[1]) + (locals[2] * locals[0]) = (5*4) + (3*2) = 26
		globals.TraceStats = true
		globals.XimultFrequency.Store(0)

		fr := frames.CreateFrame(4)
		fr.ClName = "TestXimult"
		fr.MethName = "chained"
		fr.Meth = []byte{
			opcodes.XIMULT, 3, 1,
			opcodes.XIMULT, 2, 0,
			opcodes.IADD,
		}
		fr.Locals = []frames.Operand{
			frames.SetOpInt(2),
			frames.SetOpInt(4),
			frames.SetOpInt(3),
			frames.SetOpInt(5),
		}

		fs := frames.CreateFrameStack()
		_ = frames.PushFrame(fs, fr)
		interpret(fs)

		if fr.PC != 7 || fr.TOS != 0 || fr.OpStack[0].Int != 26 {
			t.Fatalf("unexpected state: PC=%d TOS=%d top=%d", fr.PC, fr.TOS, fr.OpStack[0].Int)
		}
		if globals.XimultFrequency.Load() != 2 {
			t.Errorf("expected XimultFrequency=2 with TraceStats=true, got %d", globals.XimultFrequency.Load())
		}
	})
}

func TestXimult_TracingAndDispatchTablePath(t *testing.T) {
	globals.InitGlobals("test")
	savedTrace := globals.TraceInst
	savedStats := globals.TraceStats
	savedFreq := globals.XimultFrequency.Load()
	defer func() {
		globals.TraceInst = savedTrace
		globals.TraceStats = savedStats
		globals.XimultFrequency.Store(savedFreq)
	}()

	// Exercise the TraceInst loop -> EmitTraceData + DispatchTable[XIMULT] -> doXimult
	globals.TraceInst = true
	globals.TraceStats = true
	globals.XimultFrequency.Store(0)

	fr := frames.CreateFrame(4)
	fr.ClName = "TestXimult"
	fr.MethName = "traced"
	fr.Meth = []byte{
		opcodes.XIMULT, 0, 1, // 9 * 8 = 72
		opcodes.XIMULT, 2, 3, // MaxInt32 * 2 = -2
	}
	fr.Locals = []frames.Operand{
		frames.SetOpInt(9),
		frames.SetOpInt(8),
		frames.SetOpInt(math.MaxInt32),
		frames.SetOpInt(2),
	}

	fs := frames.CreateFrameStack()
	_ = frames.PushFrame(fs, fr)
	interpret(fs)

	if fr.PC != 6 || fr.TOS != 1 {
		t.Fatalf("expected PC=6 TOS=1, got PC=%d TOS=%d", fr.PC, fr.TOS)
	}
	if fr.OpStack[0].Int != 72 || fr.OpStack[0].Cat != frames.OpInt {
		t.Errorf("OpStack[0]: got (%d, %c), want (72, I)", fr.OpStack[0].Int, fr.OpStack[0].Cat)
	}
	if fr.OpStack[1].Int != -2 || fr.OpStack[1].Cat != frames.OpInt {
		t.Errorf("OpStack[1]: got (%d, %c), want (-2, I)", fr.OpStack[1].Int, fr.OpStack[1].Cat)
	}
	if globals.XimultFrequency.Load() != 2 {
		t.Errorf("expected XimultFrequency=2 with TraceStats=true, got %d", globals.XimultFrequency.Load())
	}

	// Direct doXimult with TraceStats == false should not increment XimultFrequency
	globals.TraceStats = false
	fr2 := frames.CreateFrame(4)
	fr2.Meth = []byte{opcodes.XIMULT, 1, 0}
	fr2.Locals = []frames.Operand{frames.SetOpInt(4), frames.SetOpInt(9)}
	if ret := doXimult(fr2, 0); ret != 3 {
		t.Fatalf("expected doXimult ret=3, got %d", ret)
	}
	if fr2.OpStack[0].Int != 36 || fr2.OpStack[0].Cat != frames.OpInt {
		t.Errorf("expected (36, I), got (%d, %c)", fr2.OpStack[0].Int, fr2.OpStack[0].Cat)
	}
	if globals.XimultFrequency.Load() != 2 {
		t.Errorf("expected XimultFrequency unchanged (2) with TraceStats=false, got %d", globals.XimultFrequency.Load())
	}
}

func TestXimult_EndToEndCodeCheckAndInterpretParity(t *testing.T) {
	globals.InitGlobals("test")
	savedXimult := globals.Ximult
	savedTrace := globals.TraceInst
	defer func() {
		globals.Ximult = savedXimult
		globals.TraceInst = savedTrace
	}()
	globals.TraceInst = false

	origCode := []byte{
		opcodes.ILOAD_2,
		opcodes.ILOAD_1,
		opcodes.IMUL,
		opcodes.ISTORE_3,
	}
	fusedCode := append([]byte(nil), origCode...)

	cp := &classloader.CPool{CpIndex: make([]classloader.CpEntry, 2)}
	globals.Ximult = true
	if err := classloader.CheckCodeValidity(&fusedCode, cp, 4, 4, classloader.AccessFlags{}, nil); err != nil {
		t.Fatalf("CheckCodeValidity failed: %v", err)
	}
	if fusedCode[0] != opcodes.XIMULT || fusedCode[1] != 2 || fusedCode[2] != 1 {
		t.Fatalf("expected XIMULT fusion [E2 02 01 ...], got % X", fusedCode)
	}

	runCode := func(code []byte) *frames.Frame {
		fr := frames.CreateFrame(4)
		fr.ClName = "TestXimult"
		fr.MethName = "e2e"
		fr.Meth = code
		fr.Locals = []frames.Operand{
			frames.SetOpInt(0),
			frames.SetOpInt(7),
			frames.SetOpInt(6),
			frames.SetOpInt(0),
		}
		fs := frames.CreateFrameStack()
		_ = frames.PushFrame(fs, fr)
		interpret(fs)
		return fr
	}

	frOrig := runCode(origCode)
	frFused := runCode(fusedCode)

	if frFused.Locals[3].Int != 42 || frOrig.Locals[3].Int != 42 {
		t.Fatalf("expected locals[3]=42, got fused=%d orig=%d", frFused.Locals[3].Int, frOrig.Locals[3].Int)
	}
	if frFused.PC != frOrig.PC || frFused.TOS != frOrig.TOS {
		t.Fatalf("PC/TOS mismatch: fused=(%d,%d) orig=(%d,%d)", frFused.PC, frFused.TOS, frOrig.PC, frOrig.TOS)
	}
}

func TestFusedIntBinOps_InlineNopSkipAndHighLocals(t *testing.T) {
	globals.InitGlobals("test")
	savedTrace := globals.TraceInst
	savedStats := globals.TraceStats
	savedAdd := globals.XiaddFrequency.Load()
	savedSub := globals.XisubFrequency.Load()
	savedMul := globals.XimultFrequency.Load()
	defer func() {
		globals.TraceInst = savedTrace
		globals.TraceStats = savedStats
		globals.XiaddFrequency.Store(savedAdd)
		globals.XisubFrequency.Store(savedSub)
		globals.XimultFrequency.Store(savedMul)
	}()

	locals := make([]frames.Operand, 256)
	locals[0] = frames.SetOpInt(10)
	locals[2] = frames.SetOpInt(3)
	locals[5] = frames.SetOpInt(20)
	locals[7] = frames.SetOpInt(6)
	locals[255] = frames.SetOpInt(4)

	ops := []struct {
		name  string
		op    byte
		idx1  byte
		idx2  byte
		want  int64
		doFn  func(*frames.Frame, int64) int
		getCt func() int64
		rstCt func()
	}{
		{
			name:  "XIADD",
			op:    opcodes.XIADD,
			idx1:  5,
			idx2:  255,
			want:  24,
			doFn:  doXiadd,
			getCt: func() int64 { return globals.XiaddFrequency.Load() },
			rstCt: func() { globals.XiaddFrequency.Store(0) },
		},
		{
			name:  "XISUB",
			op:    opcodes.XISUB,
			idx1:  5,
			idx2:  7,
			want:  14,
			doFn:  doXisub,
			getCt: func() int64 { return globals.XisubFrequency.Load() },
			rstCt: func() { globals.XisubFrequency.Store(0) },
		},
		{
			name:  "XIMULT",
			op:    opcodes.XIMULT,
			idx1:  7,
			idx2:  255,
			want:  24,
			doFn:  doXimult,
			getCt: func() int64 { return globals.XimultFrequency.Load() },
			rstCt: func() { globals.XimultFrequency.Store(0) },
		},
	}

	// Test both fast switch loop (TraceInst=false) and DispatchTable path (TraceInst=true)
	for _, traceMode := range []bool{false, true} {
		modeName := "FastSwitch"
		if traceMode {
			modeName = "DispatchTable"
		}
		t.Run(modeName, func(t *testing.T) {
			globals.TraceInst = traceMode
			globals.TraceStats = true

			for _, op := range ops {
				for _, nopCount := range []int{0, 1, 2, 3} {
					for _, hasFollowing := range []bool{false, true} {
						tcName := op.name + "_" + string(rune('0'+nopCount)) + "NOP"
						if hasFollowing {
							tcName += "_Followed"
						}
						t.Run(tcName, func(t *testing.T) {
							op.rstCt()
							meth := []byte{op.op, op.idx1, op.idx2}
							for i := 0; i < nopCount; i++ {
								meth = append(meth, opcodes.NOP)
							}
							if hasFollowing {
								meth = append(meth, opcodes.ICONST_5)
							}

							fr := frames.CreateFrame(4)
							fr.ClName = "TestFusedNopSkip"
							fr.MethName = tcName
							fr.Meth = meth
							fr.Locals = append([]frames.Operand(nil), locals...)

							fs := frames.CreateFrameStack()
							_ = frames.PushFrame(fs, fr)
							interpret(fs)

							if fr.PC != len(meth) {
								t.Fatalf("expected PC=%d, got %d", len(meth), fr.PC)
							}
							wantTOS := 0
							if hasFollowing {
								wantTOS = 1
							}
							if fr.TOS != wantTOS {
								t.Fatalf("expected TOS=%d, got %d", wantTOS, fr.TOS)
							}
							if fr.OpStack[0].Int != op.want || fr.OpStack[0].Cat != frames.OpInt {
								t.Errorf("OpStack[0]: got (%d, %c), want (%d, I)",
									fr.OpStack[0].Int, fr.OpStack[0].Cat, op.want)
							}
							if hasFollowing && fr.OpStack[1].Int != 5 {
								t.Errorf("OpStack[1]: got %d, want 5", fr.OpStack[1].Int)
							}
							if op.getCt() != 1 {
								t.Errorf("expected frequency=1, got %d", op.getCt())
							}
						})
					}
				}
			}
		})
	}

	// Verify direct doX* return values (3, 4, 5, and capped at 5 when 3 NOPs follow)
	globals.TraceInst = false
	globals.TraceStats = false
	for _, op := range ops {
		for _, tc := range []struct {
			nops    int
			wantRet int
		}{
			{0, 3},
			{1, 4},
			{2, 5},
			{3, 5}, // inline skip handles at most 2 padding NOPs
		} {
			fr := frames.CreateFrame(4)
			fr.Meth = []byte{op.op, op.idx1, op.idx2}
			for i := 0; i < tc.nops; i++ {
				fr.Meth = append(fr.Meth, opcodes.NOP)
			}
			fr.Locals = append([]frames.Operand(nil), locals...)
			if got := op.doFn(fr, 0); got != tc.wantRet {
				t.Errorf("%s with %d trailing NOPs: doFn returned %d, want %d", op.name, tc.nops, got, tc.wantRet)
			}
		}
	}
}

func TestFusedIntBinOps_ILOADEndToEndParity(t *testing.T) {
	globals.InitGlobals("test")
	savedXiadd := globals.Xiadd
	savedXisub := globals.Xisub
	savedXimult := globals.Ximult
	savedTrace := globals.TraceInst
	defer func() {
		globals.Xiadd = savedXiadd
		globals.Xisub = savedXisub
		globals.Ximult = savedXimult
		globals.TraceInst = savedTrace
	}()
	globals.Xiadd = true
	globals.Xisub = true
	globals.Ximult = true
	globals.TraceInst = false

	// Compute:
	//   locals[8] = (locals[4] + locals[5])   [5B: ILOAD 4, ILOAD 5, IADD]
	//   locals[9] = (locals[8] - locals[1])   [4B: ILOAD 8, ILOAD_1, ISUB]
	//   locals[10] = (locals[2] * locals[9])  [4B: ILOAD_2, ILOAD 9, IMUL]
	// Repeat in a 3-iteration loop (backward GOTO/IFNE verifying jump offsets remain intact).
	origCode := []byte{
		// PC 0 (loop target): NOP so loop target is outside fused sequence
		opcodes.NOP, // 0
		// PC 1..5: locals[8] = locals[4] + locals[5]
		opcodes.ILOAD, 4, // 1..2
		opcodes.ILOAD, 5, // 3..4
		opcodes.IADD,      // 5
		opcodes.ISTORE, 8, // 6..7
		// PC 8..11: locals[9] = locals[8] - locals[1]
		opcodes.ILOAD, 8,  // 8..9
		opcodes.ILOAD_1,   // 10
		opcodes.ISUB,      // 11
		opcodes.ISTORE, 9, // 12..13
		// PC 14..17: locals[10] = locals[2] * locals[9]
		opcodes.ILOAD_2,    // 14
		opcodes.ILOAD, 9,   // 15..16
		opcodes.IMUL,       // 17
		opcodes.ISTORE, 10, // 18..19
		// PC 20..22: locals[4] += 1
		opcodes.IINC, 4, 1, // 20..22
		// PC 23..25: locals[3] -= 1 (loop counter)
		opcodes.IINC, 3, 0xFF, // 23..25
		// PC 26..29: if locals[3] != 0 goto PC 0 (offset = -27 = 0xFFE5)
		opcodes.ILOAD_3,             // 26
		opcodes.IFNE, 0xFF, 0xE5,    // 27..29 -> 27 - 27 = 0
	}

	fusedCode := append([]byte(nil), origCode...)
	cp := &classloader.CPool{CpIndex: make([]classloader.CpEntry, 2)}
	if err := classloader.CheckCodeValidity(&fusedCode, cp, 6, 12, classloader.AccessFlags{}, nil); err != nil {
		t.Fatalf("CheckCodeValidity failed: %v", err)
	}

	// Verify all three ILOAD-based fusions took place with NOP padding
	if fusedCode[1] != opcodes.XIADD || fusedCode[2] != 4 || fusedCode[3] != 5 ||
		fusedCode[4] != opcodes.NOP || fusedCode[5] != opcodes.NOP {
		t.Fatalf("expected 5B XIADD fusion at PC 1..5, got % X", fusedCode[1:6])
	}
	if fusedCode[8] != opcodes.XISUB || fusedCode[9] != 8 || fusedCode[10] != 1 || fusedCode[11] != opcodes.NOP {
		t.Fatalf("expected 4B XISUB fusion at PC 8..11, got % X", fusedCode[8:12])
	}
	if fusedCode[14] != opcodes.XIMULT || fusedCode[15] != 2 || fusedCode[16] != 9 || fusedCode[17] != opcodes.NOP {
		t.Fatalf("expected 4B XIMULT fusion at PC 14..17, got % X", fusedCode[14:18])
	}

	run := func(code []byte) *frames.Frame {
		fr := frames.CreateFrame(6)
		fr.ClName = "TestILOADParity"
		fr.MethName = "loop"
		fr.Meth = code
		fr.Locals = make([]frames.Operand, 12)
		fr.Locals[1] = frames.SetOpInt(2)  // subtracted
		fr.Locals[2] = frames.SetOpInt(3)  // multiplier
		fr.Locals[3] = frames.SetOpInt(3)  // loop count
		fr.Locals[4] = frames.SetOpInt(10) // incremented each iteration: 10, 11, 12
		fr.Locals[5] = frames.SetOpInt(5)
		fs := frames.CreateFrameStack()
		_ = frames.PushFrame(fs, fr)
		interpret(fs)
		return fr
	}

	frOrig := run(origCode)
	frFused := run(fusedCode)

	// Final iteration (locals[4]=12): locals[8]=17, locals[9]=15, locals[10]=45, locals[4]=13, locals[3]=0
	for _, idx := range []int{3, 4, 8, 9, 10} {
		if frFused.Locals[idx].Int != frOrig.Locals[idx].Int {
			t.Errorf("locals[%d]: fused=%d, orig=%d", idx, frFused.Locals[idx].Int, frOrig.Locals[idx].Int)
		}
	}
	if frFused.Locals[10].Int != 45 {
		t.Errorf("expected locals[10]=45, got %d", frFused.Locals[10].Int)
	}
	if frFused.PC != frOrig.PC || frFused.TOS != frOrig.TOS {
		t.Errorf("PC/TOS mismatch: fused=(%d,%d) orig=(%d,%d)", frFused.PC, frFused.TOS, frOrig.PC, frOrig.TOS)
	}
}

func TestXiadd_Int32OverflowWrap(t *testing.T) {
	globals.InitGlobals("test")
	savedTrace := globals.TraceInst
	defer func() { globals.TraceInst = savedTrace }()

	cases := []struct {
		name string
		a, b int32
		want int64
	}{
		{"MaxInt32Plus1", math.MaxInt32, 1, math.MinInt32},
		{"MinInt32PlusNeg1", math.MinInt32, -1, math.MaxInt32},
		{"MaxInt32PlusMaxInt32", math.MaxInt32, math.MaxInt32, -2},
		{"MinInt32PlusMinInt32", math.MinInt32, math.MinInt32, 0},
	}

	for _, traceMode := range []bool{false, true} {
		modeName := "FastSwitch"
		if traceMode {
			modeName = "DispatchTable"
		}
		t.Run(modeName, func(t *testing.T) {
			globals.TraceInst = traceMode
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					fr := frames.CreateFrame(4)
					fr.ClName = "TestXiaddOverflow"
					fr.MethName = tc.name
					fr.Meth = []byte{opcodes.XIADD, 5, 6, opcodes.NOP, opcodes.NOP}
					fr.Locals = make([]frames.Operand, 7)
					fr.Locals[5] = frames.SetOpInt(tc.a)
					fr.Locals[6] = frames.SetOpInt(tc.b)

					fs := frames.CreateFrameStack()
					_ = frames.PushFrame(fs, fr)
					interpret(fs)

					if fr.PC != 5 || fr.TOS != 0 {
						t.Fatalf("expected PC=5 TOS=0, got PC=%d TOS=%d", fr.PC, fr.TOS)
					}
					if fr.OpStack[0].Int != tc.want || fr.OpStack[0].Cat != frames.OpInt {
						t.Errorf("got (%d, %c), want (%d, I)", fr.OpStack[0].Int, fr.OpStack[0].Cat, tc.want)
					}
				})
			}
		})
	}
}

func TestXiaddcAndXimultc_FastSwitchAndDispatchTable(t *testing.T) {
	globals.InitGlobals("test")
	savedTrace := globals.TraceInst
	savedStats := globals.TraceStats
	savedAddc := globals.XiaddcFrequency.Load()
	savedMultc := globals.XimultcFrequency.Load()
	defer func() {
		globals.TraceInst = savedTrace
		globals.TraceStats = savedStats
		globals.XiaddcFrequency.Store(savedAddc)
		globals.XimultcFrequency.Store(savedMultc)
	}()

	if opcodes.XIADDC != 0xE3 || opcodes.BytecodeNames[opcodes.XIADDC] != "XIADDC" || DispatchTable[opcodes.XIADDC] == nil {
		t.Fatalf("XIADDC opcode/name/dispatch not properly initialized")
	}
	if opcodes.XIMULTC != 0xE4 || opcodes.BytecodeNames[opcodes.XIMULTC] != "XIMULTC" || DispatchTable[opcodes.XIMULTC] == nil {
		t.Fatalf("XIMULTC opcode/name/dispatch not properly initialized")
	}

	cases := []struct {
		name  string
		op    byte
		idx   byte
		val   int32
		c     int8
		want  int64
		nops  int
		isMul bool
	}{
		{"XIADDC_Pos_0NOP", opcodes.XIADDC, 0, 100, 27, 127, 0, false},
		{"XIADDC_Neg_1NOP", opcodes.XIADDC, 5, 100, -13, 87, 1, false},
		{"XIADDC_MinInt8_2NOP", opcodes.XIADDC, 255, 200, -128, 72, 2, false},
		{"XIADDC_OverflowWrap", opcodes.XIADDC, 4, math.MaxInt32, 1, math.MinInt32, 1, false},
		{"XIADDC_UnderflowWrap", opcodes.XIADDC, 4, math.MinInt32, -1, math.MaxInt32, 2, false},
		{"XIADDC_3NOP_CapAt2", opcodes.XIADDC, 1, 10, 5, 15, 3, false},
		{"XIMULTC_Pos_0NOP", opcodes.XIMULTC, 2, 11, 3, 33, 0, true},
		{"XIMULTC_Neg_1NOP", opcodes.XIMULTC, 6, 17, -5, -85, 1, true},
		{"XIMULTC_MinInt8_2NOP", opcodes.XIMULTC, 255, -2, -128, 256, 2, true},
		{"XIMULTC_Zero_1NOP", opcodes.XIMULTC, 3, 99999, 0, 0, 1, true},
		{"XIMULTC_OverflowWrap", opcodes.XIMULTC, 4, math.MaxInt32, 2, -2, 0, true},
		{"XIMULTC_MinInt32TimesNeg1", opcodes.XIMULTC, 4, math.MinInt32, -1, math.MinInt32, 2, true},
		{"XIMULTC_3NOP_CapAt2", opcodes.XIMULTC, 1, 9, 7, 63, 3, true},
	}

	for _, traceMode := range []bool{false, true} {
		modeName := "FastSwitch"
		if traceMode {
			modeName = "DispatchTable"
		}
		t.Run(modeName, func(t *testing.T) {
			globals.TraceInst = traceMode
			globals.TraceStats = true

			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					globals.XiaddcFrequency.Store(0)
					globals.XimultcFrequency.Store(0)

					meth := []byte{tc.op, tc.idx, byte(tc.c)}
					for i := 0; i < tc.nops; i++ {
						meth = append(meth, opcodes.NOP)
					}
					meth = append(meth, opcodes.ICONST_4)

					fr := frames.CreateFrame(4)
					fr.ClName = "TestConstFusion"
					fr.MethName = tc.name
					fr.Meth = meth
					fr.Locals = make([]frames.Operand, 256)
					fr.Locals[tc.idx] = frames.SetOpInt(tc.val)

					fs := frames.CreateFrameStack()
					_ = frames.PushFrame(fs, fr)
					interpret(fs)

					if fr.PC != len(meth) || fr.TOS != 1 {
						t.Fatalf("expected PC=%d TOS=1, got PC=%d TOS=%d", len(meth), fr.PC, fr.TOS)
					}
					if fr.OpStack[0].Int != tc.want || fr.OpStack[0].Cat != frames.OpInt {
						t.Errorf("OpStack[0]: got (%d, %c), want (%d, I)", fr.OpStack[0].Int, fr.OpStack[0].Cat, tc.want)
					}
					if fr.OpStack[1].Int != 4 {
						t.Errorf("following ICONST_4: got %d, want 4", fr.OpStack[1].Int)
					}
					if tc.isMul {
						if globals.XimultcFrequency.Load() != 1 || globals.XiaddcFrequency.Load() != 0 {
							t.Errorf("unexpected counters: addc=%d multc=%d",
								globals.XiaddcFrequency.Load(), globals.XimultcFrequency.Load())
						}
					} else {
						if globals.XiaddcFrequency.Load() != 1 || globals.XimultcFrequency.Load() != 0 {
							t.Errorf("unexpected counters: addc=%d multc=%d",
								globals.XiaddcFrequency.Load(), globals.XimultcFrequency.Load())
						}
					}
				})
			}
		})
	}

	// Direct doXiaddc / doXimultc return-length check (0, 1, 2, 3 trailing NOPs -> 3, 4, 5, 5)
	globals.TraceInst = false
	globals.TraceStats = false
	for _, fn := range []struct {
		name string
		op   byte
		doFn func(*frames.Frame, int64) int
	}{
		{"doXiaddc", opcodes.XIADDC, doXiaddc},
		{"doXimultc", opcodes.XIMULTC, doXimultc},
	} {
		for _, tc := range []struct{ nops, wantRet int }{{0, 3}, {1, 4}, {2, 5}, {3, 5}} {
			fr := frames.CreateFrame(4)
			fr.Meth = []byte{fn.op, 4, 7}
			for i := 0; i < tc.nops; i++ {
				fr.Meth = append(fr.Meth, opcodes.NOP)
			}
			fr.Locals = make([]frames.Operand, 8)
			fr.Locals[4] = frames.SetOpInt(10)
			if got := fn.doFn(fr, 0); got != tc.wantRet {
				t.Errorf("%s with %d NOPs returned %d, want %d", fn.name, tc.nops, got, tc.wantRet)
			}
		}
	}
}

func TestXiaddcAndXimultc_EndToEndParityWithSlowDoHandlers(t *testing.T) {
	globals.InitGlobals("test")
	savedXiadd := globals.Xiadd
	savedXisub := globals.Xisub
	savedXimult := globals.Ximult
	savedXiaddc := globals.Xiaddc
	savedXimultc := globals.Ximultc
	savedTrace := globals.TraceInst
	defer func() {
		globals.Xiadd = savedXiadd
		globals.Xisub = savedXisub
		globals.Ximult = savedXimult
		globals.Xiaddc = savedXiaddc
		globals.Ximultc = savedXimultc
		globals.TraceInst = savedTrace
	}()
	globals.Xiadd = true
	globals.Xisub = true
	globals.Ximult = true
	globals.Xiaddc = true
	globals.Ximultc = true
	globals.TraceInst = false

	// Exercises all constant fusion shapes + reversed commutative order + ISUB sign reversal
	// + unfused ISUB -128 + unfused (const - local) + overflow wraparound in a 4-iteration loop.
	origCode := []byte{
		opcodes.NOP, // 0 (loop target)
		// 1..3: locals[2] = locals[2] + 5 (3B -> XIADDC 2 5)
		opcodes.ILOAD_2, opcodes.ICONST_5, opcodes.IADD, opcodes.ISTORE_2, // 1..4
		// 5..9: locals[4] = locals[4] - 13 (5B -> XIADDC 4 -13 NOP NOP)
		opcodes.ILOAD, 4, opcodes.BIPUSH, 13, opcodes.ISUB, opcodes.ISTORE, 4, // 5..11
		// 12..16: locals[5] = 31 * locals[5] (5B reversed -> XIMULTC 5 31 NOP NOP)
		opcodes.BIPUSH, 31, opcodes.ILOAD, 5, opcodes.IMUL, opcodes.ISTORE, 5, // 12..18
		// 19..22: locals[6] = locals[6] * 3 (4B -> XIMULTC 6 3 NOP)
		opcodes.ILOAD, 6, opcodes.ICONST_3, opcodes.IMUL, opcodes.ISTORE, 6, // 19..24
		// 25..28: locals[7] = locals[7] - (-128) (unfused edge case!)
		opcodes.ILOAD, 7, opcodes.BIPUSH, 0x80, opcodes.ISUB, opcodes.ISTORE, 7, // 25..31
		// 32..36: locals[8] = 100 - locals[8] (unfused non-commutative const - local!)
		opcodes.BIPUSH, 100, opcodes.ILOAD, 8, opcodes.ISUB, opcodes.ISTORE, 8, // 32..38
		// 39..42: locals[9] = locals[1] - 1 (3B -> XIADDC 1 -1, tests MinInt32 - 1 -> MaxInt32 wrap)
		opcodes.ILOAD_1, opcodes.ICONST_1, opcodes.ISUB, opcodes.ISTORE, 9, // 39..43
		// 44..47: locals[1] = locals[1] + (-128) (4B -> XIADDC 1 -128 NOP)
		opcodes.ILOAD_1, opcodes.BIPUSH, 0x80, opcodes.IADD, opcodes.ISTORE_1, // 44..48
		// 49..51: locals[3] -= 1
		opcodes.IINC, 3, 0xFF, // 49..51
		// 52..55: if locals[3] != 0 goto PC 0 (offset = -53 = 0xFFCB)
		opcodes.ILOAD_3, opcodes.IFNE, 0xFF, 0xCB, // 52..55
	}

	fusedCode := append([]byte(nil), origCode...)
	cp := &classloader.CPool{CpIndex: make([]classloader.CpEntry, 2)}
	if err := classloader.CheckCodeValidity(&fusedCode, cp, 8, 12, classloader.AccessFlags{}, nil); err != nil {
		t.Fatalf("CheckCodeValidity failed: %v", err)
	}

	// Spot-check that expected fusions occurred and edge cases stayed unfused
	if fusedCode[1] != opcodes.XIADDC || fusedCode[5] != opcodes.XIADDC ||
		fusedCode[12] != opcodes.XIMULTC || fusedCode[19] != opcodes.XIMULTC ||
		fusedCode[39] != opcodes.XIADDC || fusedCode[44] != opcodes.XIADDC {
		t.Fatalf("expected XIADDC/XIMULTC fusions did not all occur: % X", fusedCode)
	}
	if fusedCode[25] != opcodes.ILOAD || fusedCode[29] != opcodes.ISUB {
		t.Fatalf("expected ISUB -128 at PC 25..29 to remain unfused, got % X", fusedCode[25:30])
	}
	if fusedCode[32] != opcodes.BIPUSH || fusedCode[36] != opcodes.ISUB {
		t.Fatalf("expected (100 - local) at PC 32..36 to remain unfused, got % X", fusedCode[32:37])
	}

	run := func(code []byte, traceInst bool) *frames.Frame {
		globals.TraceInst = traceInst
		fr := frames.CreateFrame(8)
		fr.ClName = "TestConstParity"
		fr.MethName = "loop"
		fr.Meth = code
		fr.Locals = make([]frames.Operand, 12)
		fr.Locals[1] = frames.SetOpInt(math.MinInt32) // triggers underflow wrap on ISUB 1 and IADD -128
		fr.Locals[2] = frames.SetOpInt(math.MaxInt32 - 3)
		fr.Locals[3] = frames.SetOpInt(4) // 4 iterations
		fr.Locals[4] = frames.SetOpInt(50)
		fr.Locals[5] = frames.SetOpInt(100000) // triggers int32 overflow on * 31
		fr.Locals[6] = frames.SetOpInt(-7)
		fr.Locals[7] = frames.SetOpInt(10)
		fr.Locals[8] = frames.SetOpInt(35)
		fs := frames.CreateFrameStack()
		_ = frames.PushFrame(fs, fr)
		interpret(fs)
		return fr
	}

	// Compare:
	// 1. Unfused bytecode via slow DispatchTable (doIload/doBipush/doIadd/doIsub/doImul)
	// 2. Unfused bytecode via fast switch
	// 3. Fused bytecode via fast switch (XIADDC/XIMULTC)
	// 4. Fused bytecode via DispatchTable (doXiaddc/doXimultc)
	frSlowUnfused := run(origCode, true)
	frFastUnfused := run(origCode, false)
	frFastFused := run(fusedCode, false)
	frSlowFused := run(fusedCode, true)

	for _, idx := range []int{1, 2, 3, 4, 5, 6, 7, 8, 9} {
		want := frSlowUnfused.Locals[idx].Int
		if frFastUnfused.Locals[idx].Int != want {
			t.Errorf("locals[%d]: fastUnfused=%d != slowUnfused=%d", idx, frFastUnfused.Locals[idx].Int, want)
		}
		if frFastFused.Locals[idx].Int != want {
			t.Errorf("locals[%d]: fastFused=%d != slowUnfused=%d", idx, frFastFused.Locals[idx].Int, want)
		}
		if frSlowFused.Locals[idx].Int != want {
			t.Errorf("locals[%d]: slowFused=%d != slowUnfused=%d", idx, frSlowFused.Locals[idx].Int, want)
		}
	}
	if frFastFused.PC != frSlowUnfused.PC || frSlowFused.PC != frSlowUnfused.PC {
		t.Errorf("PC mismatch: fastFused=%d slowFused=%d slowUnfused=%d",
			frFastFused.PC, frSlowFused.PC, frSlowUnfused.PC)
	}
}

// 31. WIDE
func TestBcLL_WIDE(t *testing.T) {
	globals.InitGlobals("test")

	t.Run("doWide directly", func(t *testing.T) {
		fr := llNewFrame(opcodes.WIDE)
		if got := llRunHandler(fr, doWide); got != 1 || !fr.WideInEffect {
			t.Fatalf("doWide: got=%d WideInEffect=%v", got, fr.WideInEffect)
		}
	})

	t.Run("WIDE IINC", func(t *testing.T) {
		fr := llNewFrame(opcodes.WIDE)
		fr.Meth = []byte{opcodes.WIDE, opcodes.IINC, 0, 2, 0, 36}
		fr.Locals = make([]frames.Operand, 3)
		fr.Locals[2] = frames.SetOpInt(10)
		adRunFrame(fr)
		if fr.Locals[2].Int != 46 || fr.PC != 6 || fr.WideInEffect {
			t.Fatalf("local[2]=%d PC=%d WideInEffect=%v", fr.Locals[2].Int, fr.PC, fr.WideInEffect)
		}
	})

	t.Run("WIDE loads and stores", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			loadOp  byte
			storeOp byte
			val     frames.Operand
		}{
			{"ALOAD/ASTORE", opcodes.ALOAD, opcodes.ASTORE, frames.SetOpRef(object.MakeEmptyObject())},
			{"DLOAD/DSTORE", opcodes.DLOAD, opcodes.DSTORE, frames.SetOpDouble(42.5)},
			{"FLOAD/FSTORE", opcodes.FLOAD, opcodes.FSTORE, frames.SetOpFloat(12.25)},
			{"ILOAD/ISTORE", opcodes.ILOAD, opcodes.ISTORE, frames.SetOpInt(77)},
			{"LLOAD/LSTORE", opcodes.LLOAD, opcodes.LSTORE, frames.SetOpLong(0x123456789)},
		} {
			t.Run(tc.name, func(t *testing.T) {
				// Store
				frStore := llNewFrame(opcodes.WIDE)
				frStore.Meth = []byte{opcodes.WIDE, tc.storeOp, 1, 4} // index 260
				frStore.Locals = make([]frames.Operand, 261)
				push(frStore, tc.val)
				adRunFrame(frStore)
				if frStore.Locals[260] != tc.val || frStore.TOS != -1 {
					t.Fatalf("wide store: local[260]=%#v, want %#v", frStore.Locals[260], tc.val)
				}

				// Load
				frLoad := llNewFrame(opcodes.WIDE)
				frLoad.Meth = []byte{opcodes.WIDE, tc.loadOp, 1, 4}
				frLoad.Locals = make([]frames.Operand, 261)
				frLoad.Locals[260] = tc.val
				adRunFrame(frLoad)
				llAssertTop(t, frLoad, tc.val)
			})
		}
	})
}
