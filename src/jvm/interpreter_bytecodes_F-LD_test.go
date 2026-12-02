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

	"jacobin/src/classloader"
	"jacobin/src/frames"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/opcodes"
	"jacobin/src/statics"
	"jacobin/src/stringPool"
	"jacobin/src/trace"
	"jacobin/src/types"
)

func flNewFrame(opcode byte) *frames.Frame {
	return adNewFrame(opcode)
}

func flRunHandler(fr *frames.Frame, handler func(*frames.Frame, int64) int) int {
	return handler(fr, 0)
}

func flFieldFrame(opcode byte, className, fieldName, fieldType string) *frames.Frame {
	fr := flNewFrame(opcode)
	fr.Meth = []byte{opcode, 0, 1}
	fr.CP = &classloader.CPool{
		CpIndex:   []classloader.CpEntry{{}, {Type: classloader.FieldRef, Slot: 0}},
		FieldRefs: []classloader.ResolvedFieldEntry{{ClName: className, FldName: fieldName, FldType: fieldType}},
	}
	return fr
}

func flAssertTop(t *testing.T, fr *frames.Frame, want frames.Operand) {
	t.Helper()
	if fr.TOS != 0 || fr.OpStack[0] != want {
		t.Fatalf("top operand = %#v (TOS %d), want %#v", fr.OpStack[0], fr.TOS, want)
	}
}

func flLdcFrame(opcode byte, width int, entry classloader.CpEntry, cp *classloader.CPool) *frames.Frame {
	fr := flNewFrame(opcode)
	if width == 1 {
		fr.Meth = []byte{opcode, 1}
	} else {
		fr.Meth = []byte{opcode, 0, 1}
	}
	fr.CP = cp
	cp.CpIndex[1] = entry
	return fr
}

func TestBcFL_ConstantsAndLocals(t *testing.T) {
	globals.InitGlobals("test")
	for _, tc := range []struct {
		name string
		h    func(*frames.Frame, int64) int
		want frames.Operand
	}{
		{"ICONST_M1", doIconstM1, frames.SetOpInt64(-1)},
		{"ICONST_0", doIconst0, frames.SetOpInt64(0)},
		{"ICONST_1", doIconst1, frames.SetOpInt64(1)},
		{"ICONST_2", doIconst2, frames.SetOpInt64(2)},
		{"ICONST_3", doIconst3, frames.SetOpInt64(3)},
		{"ICONST_4", doIconst4, frames.SetOpInt64(4)},
		{"ICONST_5", doIconst5, frames.SetOpInt64(5)},
		{"LCONST_0", doLconst0, frames.SetOpInt64(0)},
		{"LCONST_1", doLconst1, frames.SetOpInt64(1)},
		{"FCONST_0", doFconst0, frames.SetOpFloat64(0)},
		{"FCONST_1", doFconst1, frames.SetOpFloat64(1)},
		{"FCONST_2", doFconst2, frames.SetOpFloat64(2)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := flNewFrame(0)
			if got := flRunHandler(fr, tc.h); got != 1 {
				t.Fatalf("handler return = %d, want 1", got)
			}
			flAssertTop(t, fr, tc.want)
		})
	}
	for _, tc := range []struct {
		name string
		op   byte
		val  frames.Operand
	}{
		{"ILOAD_0", opcodes.ILOAD_0, frames.SetOpInt(10)},
		{"ILOAD_1", opcodes.ILOAD_1, frames.SetOpInt(11)},
		{"ILOAD_2", opcodes.ILOAD_2, frames.SetOpInt(12)},
		{"ILOAD_3", opcodes.ILOAD_3, frames.SetOpInt(13)},
		{"FLOAD_0", opcodes.FLOAD_0, frames.SetOpFloat(1.25)},
		{"FLOAD_1", opcodes.FLOAD_1, frames.SetOpFloat(2.25)},
		{"FLOAD_2", opcodes.FLOAD_2, frames.SetOpFloat(3.25)},
		{"FLOAD_3", opcodes.FLOAD_3, frames.SetOpFloat(4.25)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := flNewFrame(tc.op)
			fr.Locals = make([]frames.Operand, 4)
			index := 0
			if tc.op >= opcodes.FLOAD_0 {
				index = int(tc.op - opcodes.FLOAD_0)
			} else {
				index = int(tc.op - opcodes.ILOAD_0)
			}
			fr.Locals[index] = tc.val
			adRunFrame(fr)
			flAssertTop(t, fr, tc.val)
		})
	}

	for _, tc := range []struct {
		name string
		op   byte
		val  frames.Operand
	}{
		{"ISTORE_0", opcodes.ISTORE_0, frames.SetOpInt(20)},
		{"ISTORE_1", opcodes.ISTORE_1, frames.SetOpInt(21)},
		{"ISTORE_2", opcodes.ISTORE_2, frames.SetOpInt(22)},
		{"ISTORE_3", opcodes.ISTORE_3, frames.SetOpInt(23)},
		{"FSTORE_0", opcodes.FSTORE_0, frames.SetOpFloat(5.5)},
		{"FSTORE_1", opcodes.FSTORE_1, frames.SetOpFloat(6.5)},
		{"FSTORE_2", opcodes.FSTORE_2, frames.SetOpFloat(7.5)},
		{"FSTORE_3", opcodes.FSTORE_3, frames.SetOpFloat(8.5)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := flNewFrame(tc.op)
			fr.Locals = make([]frames.Operand, 4)
			index := int(tc.op - opcodes.ISTORE_0)
			if tc.op >= opcodes.FSTORE_0 {
				index = int(tc.op - opcodes.FSTORE_0)
			}
			push(fr, tc.val)
			adRunFrame(fr)
			want := tc.val
			if tc.op >= opcodes.ISTORE_0 && tc.op <= opcodes.ISTORE_3 {
				want = frames.SetOpLong(tc.val.Int)
			}
			if fr.Locals[index] != want || fr.TOS != -1 {
				t.Fatalf("local[%d] = %#v, TOS=%d; want %#v and -1", index, fr.Locals[index], fr.TOS, want)
			}
		})
	}

	for _, tc := range []struct {
		name string
		op   byte
		val  frames.Operand
	}{
		{"ILOAD normal", opcodes.ILOAD, frames.SetOpInt(31)},
		{"FLOAD normal", opcodes.FLOAD, frames.SetOpFloat(3.75)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := flNewFrame(tc.op)
			fr.Meth = []byte{tc.op, 5}
			fr.Locals = make([]frames.Operand, 6)
			fr.Locals[5] = tc.val
			adRunFrame(fr)
			flAssertTop(t, fr, tc.val)
		})
	}
	for _, tc := range []struct {
		name string
		op   byte
		val  frames.Operand
	}{
		{"ILOAD WIDE", opcodes.ILOAD, frames.SetOpInt(41)},
		{"FLOAD WIDE", opcodes.FLOAD, frames.SetOpFloat(4.75)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := flNewFrame(opcodes.WIDE)
			fr.Meth = []byte{opcodes.WIDE, tc.op, 1, 4}
			fr.Locals = make([]frames.Operand, 261)
			fr.Locals[260] = tc.val
			adRunFrame(fr)
			if fr.PC != 4 || fr.WideInEffect {
				t.Fatalf("wide load state: PC=%d WideInEffect=%v", fr.PC, fr.WideInEffect)
			}
			flAssertTop(t, fr, tc.val)
		})
	}
	for _, tc := range []struct {
		name string
		op   byte
		wide bool
		val  frames.Operand
	}{
		{"ISTORE normal", opcodes.ISTORE, false, frames.SetOpInt(51)},
		{"FSTORE normal", opcodes.FSTORE, false, frames.SetOpFloat(5.75)},
		{"ISTORE WIDE", opcodes.ISTORE, true, frames.SetOpInt(61)},
		{"FSTORE WIDE", opcodes.FSTORE, true, frames.SetOpFloat(6.75)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := flNewFrame(tc.op)
			index := 5
			if tc.wide {
				index = 260
				fr.Meth = []byte{opcodes.WIDE, tc.op, 1, 4}
			} else {
				fr.Meth = []byte{tc.op, byte(index)}
			}
			fr.Locals = make([]frames.Operand, index+1)
			push(fr, tc.val)
			adRunFrame(fr)
			want := tc.val
			if fr.Locals[index] != want || fr.TOS != -1 || fr.WideInEffect {
				t.Fatalf("store state: local[%d]=%#v want=%#v TOS=%d wide=%v", index, fr.Locals[index], want, fr.TOS, fr.WideInEffect)
			}
		})
	}
}

func TestBcFL_IntegerAndLongArithmetic(t *testing.T) {
	globals.InitGlobals("test")
	for _, tc := range []struct {
		name string
		in   int64
		want int64
	}{
		{"INEG normal", 7, -7},
		{"INEG int32 wrap", math.MinInt32, math.MinInt32},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := flNewFrame(opcodes.INEG)
			push(fr, frames.SetOpLong(tc.in))
			if got := flRunHandler(fr, doIneg); got != 1 || fr.OpStack[0].Int != tc.want {
				t.Fatalf("INEG: ret=%d top=%#v, want %d", got, fr.OpStack[0], tc.want)
			}
		})
	}
	for _, tc := range []struct {
		name string
		h    func(*frames.Frame, int64) int
		a, b int64
		want int64
	}{
		{"IADD 32-bit wrap", doIadd, math.MaxInt32, 1, math.MinInt32},
		{"ISUB", doIsub, 9, 14, -5},
		{"IMUL", doImul, -7, 8, -56},
		{"IAND", doIand, 0x5a, 0x3c, 0x18},
		{"IOR", doIor, 0x50, 0x0f, 0x5f},
		{"IXOR", doIxor, 0x5a, 0x0f, 0x55},
		{"ISHL masked shift", doIshl, 3, 34, 12},
		{"ISHR signed", doIshr, -16, 2, -4},
		{"IUSHR", doIushr, -1, 1, math.MaxInt32},
		{"LADD", doLadd, math.MaxInt64, 1, math.MinInt64},
		{"LAND", doLand, 0x55, 0x0f, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := flNewFrame(0)
			push(fr, frames.SetOpLong(tc.a))
			push(fr, frames.SetOpLong(tc.b))
			if got := flRunHandler(fr, tc.h); got != 1 {
				t.Fatalf("return = %d, want 1", got)
			}
			if fr.OpStack[0].Int != tc.want || fr.TOS != 0 {
				t.Fatalf("result = %#v, want %d", fr.OpStack[0], tc.want)
			}
		})
	}
	for _, tc := range []struct {
		name string
		h    func(*frames.Frame, int64) int
		a, b int64
		want int64
	}{
		{"IDIV", doIdiv, -17, 5, -3},
		{"IREM signed remainder", doIrem, -17, 5, -2},
		{"LDIV", doLdiv, -42, 5, -8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := flNewFrame(0)
			push(fr, frames.SetOpLong(tc.a))
			push(fr, frames.SetOpLong(tc.b))
			flRunHandler(fr, tc.h)
			if fr.TOS != 0 || fr.OpStack[0].Int != tc.want {
				t.Fatalf("result = %#v, want %d", fr.OpStack[0], tc.want)
			}
		})
	}

	for _, tc := range []struct {
		name   string
		h      func(*frames.Frame, int64) int
		strict bool
	}{
		{"IDIV zero Jacobin", doIdiv, false},
		{"IDIV zero JDK", doIdiv, true},
		{"LDIV zero", doLdiv, false},
		{"IREM zero", doIrem, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			globals.InitGlobals("test")
			globals.GetGlobalRef().StrictJDK = tc.strict
			fr := flNewFrame(0)
			push(fr, frames.SetOpInt(12))
			push(fr, frames.SetOpInt(0))
			out := adCaptureStderr(t, func() {
				if got := flRunHandler(fr, tc.h); got != ERROR_OCCURRED {
					t.Errorf("zero-divisor handler return = %d, want ERROR_OCCURRED", got)
				}
			})
			if !strings.Contains(out, "ArithmeticException") {
				t.Fatalf("missing arithmetic exception output: %q", out)
			}
			if tc.strict && !strings.Contains(out, "/ by zero") {
				t.Fatalf("StrictJDK message missing: %q", out)
			}
			if !tc.strict && !strings.Contains(out, "division by zero") {
				t.Fatalf("Jacobin message missing: %q", out)
			}
		})
	}
}

func TestBcFL_FloatArithmeticAndComparisons(t *testing.T) {
	globals.InitGlobals("test")
	for _, tc := range []struct {
		name string
		in   float32
		want float32
	}{
		{"FNEG positive", 3.5, -3.5},
		{"FNEG negative", -3.5, 3.5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := flNewFrame(opcodes.FNEG)
			push(fr, frames.SetOpFloat(tc.in))
			if got := flRunHandler(fr, doFneg); got != 1 || fr.OpStack[0].Flt != float64(tc.want) {
				t.Fatalf("FNEG: ret=%d top=%#v, want %v", got, fr.OpStack[0], tc.want)
			}
		})
	}
	for _, tc := range []struct {
		name string
		h    func(*frames.Frame, int64) int
		a, b float64
		want float64
	}{
		{"FADD float32 precision", doFadd, 1.25, 2.5, 3.75},
		{"FSUB", doFsub, 1.25, 2.5, -1.25},
		{"FMUL", doFmul, -2, 4.5, -9},
		{"FDIV", doFdiv, 9, 2, 4.5},
		{"FREM", doFrem, 17, 5, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := flNewFrame(0)
			push(fr, frames.SetOpFloat(float32(tc.a)))
			push(fr, frames.SetOpFloat(float32(tc.b)))
			flRunHandler(fr, tc.h)
			if fr.TOS != 0 || fr.OpStack[0].Flt != tc.want {
				t.Fatalf("float result = %#v, want %v", fr.OpStack[0], tc.want)
			}
		})
	}

	for _, tc := range []struct {
		name string
		h    func(*frames.Frame, int64) int
		a, b float64
		want int64
	}{
		{"FCMPL NaN", doFcmpl, math.NaN(), 1, -1},
		{"FCMPG NaN", doFcmpg, 1, math.NaN(), 1},
		{"FCMPL greater", doFcmpl, 4, 3, 1},
		{"FCMPG less", doFcmpg, 2, 3, -1},
		{"FCMPL equal", doFcmpl, 2, 2, 0},
		{"FCMPG equal", doFcmpg, 2, 2, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := flNewFrame(0)
			push(fr, frames.SetOpFloat(float32(tc.a)))
			push(fr, frames.SetOpFloat(float32(tc.b)))
			flRunHandler(fr, tc.h)
			if fr.OpStack[0].Int != tc.want {
				t.Fatalf("compare result = %d, want %d", fr.OpStack[0].Int, tc.want)
			}
		})
	}

	for _, tc := range []struct {
		a, b int64
		want int64
	}{
		{3, 2, 1}, {2, 3, -1}, {2, 2, 0},
	} {
		fr := flNewFrame(opcodes.LCMP)
		push(fr, frames.SetOpLong(tc.a))
		push(fr, frames.SetOpLong(tc.b))
		flRunHandler(fr, doLcmp)
		if fr.OpStack[0].Int != tc.want {
			t.Errorf("LCMP(%d,%d) = %d, want %d", tc.a, tc.b, fr.OpStack[0].Int, tc.want)
		}
	}
}

func TestBcFL_ConversionsAndIinc(t *testing.T) {
	globals.InitGlobals("test")
	for _, tc := range []struct {
		name string
		h    func(*frames.Frame, int64) int
		in   frames.Operand
		want frames.Operand
	}{
		{"I2B", doI2b, frames.SetOpInt(0x1234), frames.SetOpByte(int8(0x34))},
		{"I2C unsigned", doI2c, frames.SetOpInt(-1), frames.SetOpChar(0xffff)},
		{"I2S signed", doI2s, frames.SetOpInt(0x8001), frames.SetOpShort(-32767)},
		{"I2D", doI2d, frames.SetOpInt(7), frames.SetOpDouble(7)},
		{"I2F", doI2f, frames.SetOpInt(7), frames.SetOpFloat(7)},
		{"L2D", doL2d, frames.SetOpLong(-11), frames.SetOpDouble(-11)},
		{"L2F", doL2f, frames.SetOpLong(-11), frames.SetOpFloat(-11)},
		{"F2D", doF2d, frames.SetOpFloat(1.1), frames.SetOpDouble(float64(float32(1.1)))},
		{"F2I normal", doF2i, frames.SetOpFloat(-12.75), frames.SetOpInt(-12)},
		{"F2L normal", doF2l, frames.SetOpFloat(12.75), frames.SetOpLong(12)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := flNewFrame(0)
			push(fr, tc.in)
			flRunHandler(fr, tc.h)
			flAssertTop(t, fr, tc.want)
		})
	}
	for _, tc := range []struct {
		name     string
		value    float64
		wantInt  int64
		wantLong int64
	}{
		{"NaN", math.NaN(), 0, 0},
		{"positive infinity", math.Inf(1), math.MaxInt32, math.MaxInt64},
		{"negative infinity", math.Inf(-1), math.MinInt32, math.MinInt64},
	} {
		t.Run("F2I/F2L "+tc.name, func(t *testing.T) {
			for _, conv := range []struct {
				h    func(*frames.Frame, int64) int
				want int64
			}{{doF2i, tc.wantInt}, {doF2l, tc.wantLong}} {
				fr := flNewFrame(0)
				push(fr, frames.SetOpFloat(float32(tc.value)))
				flRunHandler(fr, conv.h)
				if fr.OpStack[0].Int != conv.want {
					t.Errorf("converted %v to %d, want %d", tc.value, fr.OpStack[0].Int, conv.want)
				}
			}
		})
	}
	// L2I is currently dispatched to doNothing; preserve and document that
	// existing dispatch path without pretending it performs the JVM conversion.
	fr := flNewFrame(opcodes.L2I)
	push(fr, frames.SetOpLong(math.MaxInt32+1))
	adRunFrame(fr)
	if fr.PC != 1 || fr.TOS != 0 || fr.OpStack[0].Int != math.MaxInt32+1 {
		t.Fatalf("L2I dispatch state: PC=%d TOS=%d top=%#v", fr.PC, fr.TOS, fr.OpStack[0])
	}

	fr = flNewFrame(opcodes.IINC)
	fr.Meth = []byte{opcodes.IINC, 3, 0xfd}
	fr.Locals = make([]frames.Operand, 4)
	fr.Locals[3] = frames.SetOpInt(9)
	if got := flRunHandler(fr, doIinc); got != 3 || fr.Locals[3].Int != 6 {
		t.Fatalf("IINC normal: ret=%d local=%d, want 3/6", got, fr.Locals[3].Int)
	}
	fr = flNewFrame(opcodes.WIDE)
	fr.Meth = []byte{opcodes.WIDE, opcodes.IINC, 1, 4, 0, 7}
	fr.PC = 1
	fr.Locals = make([]frames.Operand, 261)
	fr.Locals[260] = frames.SetOpInt(5)
	fr.WideInEffect = true
	if got := flRunHandler(fr, doIinc); got != 5 || fr.Locals[260].Int != 12 || fr.WideInEffect {
		t.Fatalf("IINC WIDE: ret=%d local=%d wide=%v, want 5/12/false", got, fr.Locals[260].Int, fr.WideInEffect)
	}
}

func TestBcFL_ConditionalAndUnconditionalBranches(t *testing.T) {
	globals.InitGlobals("test")
	sharedRef := object.MakeEmptyObject()
	otherRef := object.MakeEmptyObject()
	for _, tc := range []struct {
		name   string
		op     byte
		h      func(*frames.Frame, int64) int
		values []frames.Operand
		taken  bool
	}{
		{"IFEQ taken", opcodes.IFEQ, doIfeq, []frames.Operand{frames.SetOpInt(0)}, true},
		{"IFEQ not taken", opcodes.IFEQ, doIfeq, []frames.Operand{frames.SetOpInt(1)}, false},
		{"IFNE taken", opcodes.IFNE, doIfne, []frames.Operand{frames.SetOpInt(1)}, true},
		{"IFNE not taken", opcodes.IFNE, doIfne, []frames.Operand{frames.SetOpInt(0)}, false},
		{"IFLT taken", opcodes.IFLT, doIflt, []frames.Operand{frames.SetOpInt(-1)}, true},
		{"IFLT not taken", opcodes.IFLT, doIflt, []frames.Operand{frames.SetOpInt(1)}, false},
		{"IFGE taken", opcodes.IFGE, doIfge, []frames.Operand{frames.SetOpInt(0)}, true},
		{"IFGE not taken", opcodes.IFGE, doIfge, []frames.Operand{frames.SetOpInt(-1)}, false},
		{"IFGT taken", opcodes.IFGT, doIfgt, []frames.Operand{frames.SetOpInt(1)}, true},
		{"IFGT not taken", opcodes.IFGT, doIfgt, []frames.Operand{frames.SetOpInt(0)}, false},
		{"IFLE taken", opcodes.IFLE, doIfle, []frames.Operand{frames.SetOpInt(0)}, true},
		{"IFLE not taken", opcodes.IFLE, doIfle, []frames.Operand{frames.SetOpInt(1)}, false},
		{"IF_ICMPEQ taken", opcodes.IF_ICMPEQ, doIficmpeq, []frames.Operand{frames.SetOpInt(4), frames.SetOpInt(4)}, true},
		{"IF_ICMPEQ not taken", opcodes.IF_ICMPEQ, doIficmpeq, []frames.Operand{frames.SetOpInt(4), frames.SetOpInt(5)}, false},
		{"IF_ICMPNE taken", opcodes.IF_ICMPNE, doIficmpne, []frames.Operand{frames.SetOpInt(4), frames.SetOpInt(5)}, true},
		{"IF_ICMPNE not taken", opcodes.IF_ICMPNE, doIficmpne, []frames.Operand{frames.SetOpInt(4), frames.SetOpInt(4)}, false},
		{"IF_ICMPLT taken", opcodes.IF_ICMPLT, doIficmplt, []frames.Operand{frames.SetOpInt(2), frames.SetOpInt(5)}, true},
		{"IF_ICMPLT not taken", opcodes.IF_ICMPLT, doIficmplt, []frames.Operand{frames.SetOpInt(6), frames.SetOpInt(5)}, false},
		{"IF_ICMPGE taken", opcodes.IF_ICMPGE, doIficmpge, []frames.Operand{frames.SetOpInt(5), frames.SetOpInt(5)}, true},
		{"IF_ICMPGE not taken", opcodes.IF_ICMPGE, doIficmpge, []frames.Operand{frames.SetOpInt(2), frames.SetOpInt(5)}, false},
		{"IF_ICMPGT taken", opcodes.IF_ICMPGT, doIficmpgt, []frames.Operand{frames.SetOpInt(6), frames.SetOpInt(5)}, true},
		{"IF_ICMPGT not taken", opcodes.IF_ICMPGT, doIficmpgt, []frames.Operand{frames.SetOpInt(5), frames.SetOpInt(5)}, false},
		{"IF_ICMPLE taken", opcodes.IF_ICMPLE, doIficmple, []frames.Operand{frames.SetOpInt(4), frames.SetOpInt(5)}, true},
		{"IF_ICMPLE not taken", opcodes.IF_ICMPLE, doIficmple, []frames.Operand{frames.SetOpInt(6), frames.SetOpInt(5)}, false},
		{"IF_ACMPEQ taken", opcodes.IF_ACMPEQ, doIfacmpeq, []frames.Operand{frames.SetOpRef(sharedRef), frames.SetOpRef(sharedRef)}, true},
		{"IF_ACMPEQ not taken", opcodes.IF_ACMPEQ, doIfacmpeq, []frames.Operand{frames.SetOpRef(sharedRef), frames.SetOpRef(otherRef)}, false},
		{"IF_ACMPNE taken", opcodes.IF_ACMPNE, doIfacmpne, []frames.Operand{frames.SetOpRef(sharedRef), frames.SetOpRef(otherRef)}, true},
		{"IF_ACMPNE not taken", opcodes.IF_ACMPNE, doIfacmpne, []frames.Operand{frames.SetOpRef(sharedRef), frames.SetOpRef(sharedRef)}, false},
		{"IFNULL nil", opcodes.IFNULL, doIfnull, []frames.Operand{frames.SetOpRef(nil)}, true},
		{"IFNULL object.Null", opcodes.IFNULL, doIfnull, []frames.Operand{frames.SetOpRef(object.Null)}, true},
		{"IFNULL object", opcodes.IFNULL, doIfnull, []frames.Operand{frames.SetOpRef(sharedRef)}, false},
		{"IFNONNULL object", opcodes.IFNONNULL, doIfnonnull, []frames.Operand{frames.SetOpRef(sharedRef)}, true},
		{"IFNONNULL nil", opcodes.IFNONNULL, doIfnonnull, []frames.Operand{frames.SetOpRef(nil)}, false},
		{"IFNONNULL object.Null", opcodes.IFNONNULL, doIfnonnull, []frames.Operand{frames.SetOpRef(object.Null)}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := flNewFrame(tc.op)
			fr.Meth = []byte{tc.op, 0, 5}
			for _, value := range tc.values {
				push(fr, value)
			}
			wantOffset := 3
			if tc.taken {
				wantOffset = 5
			}
			if got := flRunHandler(fr, tc.h); got != wantOffset || fr.TOS != -1 {
				t.Fatalf("branch state: offset=%d TOS=%d, want %d/-1", got, fr.TOS, wantOffset)
			}
		})
	}

	for _, tc := range []struct {
		name string
		fn   func(*frames.Frame, int64) int
		meth []byte
		want int
	}{
		{"GOTO forward", doGoto, []byte{opcodes.GOTO, 0, 7}, 7},
		{"GOTO backward", doGoto, []byte{opcodes.GOTO, 0xff, 0xfc}, -4},
		{"JSR", doJsr, []byte{opcodes.JSR, 0, 6}, 6},
		{"GOTO_W", doGotow, []byte{opcodes.GOTO_W, 0, 0, 1, 0}, 256},
		{"JSR_W", doJsrw, []byte{opcodes.JSR_W, 0xff, 0xff, 0xff, 0xfc}, -4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := flNewFrame(tc.meth[0])
			fr.Meth = tc.meth
			if got := flRunHandler(fr, tc.fn); got != tc.want {
				t.Fatalf("offset = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestBcFL_LdcAndLdc2w(t *testing.T) {
	globals.InitGlobals("test")
	for _, tc := range []struct {
		name  string
		op    byte
		width int
		h     func(*frames.Frame, int64) int
		entry classloader.CpEntry
		cp    *classloader.CPool
		want  frames.Operand
	}{
		{"LDC integer", opcodes.LDC, 1, doLdc, classloader.CpEntry{Type: classloader.IntConst, Slot: 0}, &classloader.CPool{CpIndex: make([]classloader.CpEntry, 2), IntConsts: []int32{123}}, frames.SetOpInt64(123)},
		{"LDC_W float", opcodes.LDC_W, 2, doLdcw, classloader.CpEntry{Type: classloader.FloatConst, Slot: 0}, &classloader.CPool{CpIndex: make([]classloader.CpEntry, 2), Floats: []float32{1.5}}, frames.SetOpFloat64(1.5)},
		{"LDC UTF8 string", opcodes.LDC, 1, doLdc, classloader.CpEntry{Type: classloader.StringConst, Slot: 2}, &classloader.CPool{CpIndex: []classloader.CpEntry{{}, {Type: classloader.StringConst, Slot: 2}, {Type: classloader.UTF8, Slot: 0}}, Utf8Refs: []string{"pool string"}}, frames.SetOpRef(object.StringObjectFromGoString("pool string"))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := flLdcFrame(tc.op, tc.width, tc.entry, tc.cp)
			if got := flRunHandler(fr, tc.h); got != tc.width+1 {
				t.Fatalf("LDC width result = %d, want %d", got, tc.width+1)
			}
			if tc.name == "LDC UTF8 string" {
				if fr.TOS != 0 || object.GoStringFromStringObject(fr.OpStack[0].Ref) != "pool string" {
					t.Fatalf("loaded string = %#v", fr.OpStack[0])
				}
			} else {
				flAssertTop(t, fr, tc.want)
			}
		})
	}

	adInitRuntime(t)
	className := "test/fl/LdcClass"
	classObj := object.MakeEmptyObject()
	adPutClass(className, false)
	klass := classloader.MethAreaFetch(className)
	klass.Data.ClassObject = classObj
	classIdx := stringPool.GetStringIndex(&className)
	cpClass := &classloader.CPool{CpIndex: []classloader.CpEntry{{}, {Type: classloader.ClassRef, Slot: 0}}, ClassRefs: []uint32{classIdx}}
	fr := flLdcFrame(opcodes.LDC, 1, classloader.CpEntry{Type: classloader.ClassRef, Slot: 0}, cpClass)
	if got := flRunHandler(fr, doLdc); got != 2 || fr.TOS != 0 || fr.OpStack[0].Ref != classObj {
		t.Fatalf("LDC class reference: ret=%d top=%#v", got, fr.OpStack[0])
	}

	t.Run("LDC dynamic structure", func(t *testing.T) {
		fr := flNewFrame(opcodes.LDC)
		fr.Meth = []byte{opcodes.LDC, 1}
		fr.CP = &classloader.CPool{
			CpIndex:  []classloader.CpEntry{{}, {Type: classloader.Dynamic, Slot: 0}},
			Dynamics: []classloader.DynamicEntry{{BootstrapIndex: 1, NameAndType: 2}},
		}
		out := adCaptureStderr(t, func() {
			if got := flRunHandler(fr, doLdc); got != 2 {
				t.Errorf("dynamic LDC return = %d, want 2", got)
			}
		})
		if !strings.Contains(out, "LDC: struct addr") || fr.TOS != -1 {
			t.Fatalf("dynamic LDC output/state: %q, TOS=%d", out, fr.TOS)
		}
	})

	t.Run("LDC class not found", func(t *testing.T) {
		missingName := "test/fl/NoSuchLdcClass"
		missingIndex := stringPool.GetStringIndex(&missingName)
		fr := flLdcFrame(opcodes.LDC, 1, classloader.CpEntry{Type: classloader.ClassRef, Slot: 0}, &classloader.CPool{
			CpIndex: []classloader.CpEntry{{}, {Type: classloader.ClassRef, Slot: 0}}, ClassRefs: []uint32{missingIndex},
		})
		out := adCaptureStderr(t, func() {
			if got := flRunHandler(fr, doLdc); got != ERROR_OCCURRED {
				t.Errorf("missing-class LDC return = %d", got)
			}
		})
		if !strings.Contains(out, "ClassFormatError") {
			t.Fatalf("missing-class LDC output = %q", out)
		}
	})

	for _, entryType := range []uint16{classloader.Dummy, classloader.LongConst, classloader.DoubleConst} {
		t.Run("invalid LDC entry", func(t *testing.T) {
			globals.InitGlobals("test")
			fr := flNewFrame(opcodes.LDC)
			fr.Meth = []byte{opcodes.LDC, 1}
			fr.CP = &classloader.CPool{CpIndex: []classloader.CpEntry{{}, {Type: entryType, Slot: 0}}, LongConsts: []int64{3}, Doubles: []float64{2}}
			out := adCaptureStderr(t, func() {
				if got := flRunHandler(fr, doLdc); got != ERROR_OCCURRED {
					t.Errorf("invalid LDC return = %d", got)
				}
			})
			if !strings.Contains(out, "ClassFormatError") {
				t.Fatalf("invalid LDC output = %q", out)
			}
		})
	}

	for _, tc := range []struct {
		name    string
		typ     uint16
		slot    uint16
		longs   []int64
		doubles []float64
		want    frames.Operand
	}{
		{"long", classloader.LongConst, 0, []int64{math.MinInt64}, nil, frames.SetOpLong(math.MinInt64)},
		{"double", classloader.DoubleConst, 0, nil, []float64{3.125}, frames.SetOpDouble(3.125)},
	} {
		t.Run("LDC2_W "+tc.name, func(t *testing.T) {
			fr := flNewFrame(opcodes.LDC2_W)
			fr.Meth = []byte{opcodes.LDC2_W, 0, 1}
			fr.CP = &classloader.CPool{CpIndex: []classloader.CpEntry{{}, {Type: tc.typ, Slot: tc.slot}}, LongConsts: tc.longs, Doubles: tc.doubles}
			if got := flRunHandler(fr, doLdc2w); got != 3 {
				t.Fatalf("LDC2_W return = %d, want 3", got)
			}
			flAssertTop(t, fr, tc.want)
		})
	}
	t.Run("LDC2_W invalid type", func(t *testing.T) {
		fr := flNewFrame(opcodes.LDC2_W)
		fr.Meth = []byte{opcodes.LDC2_W, 0, 1}
		fr.CP = &classloader.CPool{CpIndex: []classloader.CpEntry{{}, {Type: classloader.Dummy, Slot: 0}}}
		out := adCaptureStderr(t, func() {
			if got := flRunHandler(fr, doLdc2w); got != ERROR_OCCURRED {
				t.Errorf("invalid LDC2_W return = %d", got)
			}
		})
		if !strings.Contains(out, "ClassFormatError") {
			t.Fatalf("invalid LDC2_W output = %q", out)
		}
	})
}

func TestBcFL_GetfieldPrimitives(t *testing.T) {
	globals.InitGlobals("test")
	for _, tc := range []struct {
		typ   string
		value any
		want  frames.Operand
	}{
		{types.Bool, int64(1), frames.SetOpBool(1)},
		{types.Byte, int64(-2), frames.SetOpByte(-2)},
		{types.Char, int64(65535), frames.SetOpChar(65535)},
		{types.Short, int64(-123), frames.SetOpShort(-123)},
		{types.Int, int64(-123456), frames.SetOpInt(-123456)},
		{types.Long, int64(1 << 40), frames.SetOpLong(1 << 40)},
		{types.Float, float64(1.25), frames.SetOpFloat(1.25)},
		{types.Double, float64(2.5), frames.SetOpDouble(2.5)},
		{types.Byte, types.JavaByte(0), frames.SetOpByte(0)},
	} {

		t.Run(tc.typ, func(t *testing.T) {
			fr := flFieldFrame(opcodes.GETFIELD, "test/fl/Fields", "value", tc.typ)
			obj := object.MakeEmptyObject()
			obj.FieldTable["value"] = object.Field{Ftype: tc.typ, Fvalue: tc.value}
			push(fr, frames.SetOpRef(obj))
			if got := flRunHandler(fr, doGetfield); got != 3 || fr.TOS != 0 || fr.OpStack[0] != tc.want {
				t.Fatalf("GETFIELD: return=%d TOS=%d operand=%+v, want %+v", got, fr.TOS, fr.OpStack[0], tc.want)
			}
		})
	}
}

func TestBcFL_Getfield(t *testing.T) {
	globals.InitGlobals("test")
	objectField := object.MakeEmptyObject()
	for _, tc := range []struct {
		name  string
		typ   string
		value any
		check func(*testing.T, *frames.Frame)
	}{
		{"string index", types.StringIndex, func() any { text := "from pool"; return stringPool.GetStringIndex(&text) }(), func(t *testing.T, fr *frames.Frame) {
			if got := object.GoStringFromStringObject(fr.OpStack[0].Ref); got != "from pool" {
				t.Fatalf("string = %q", got)
			}
		}},
		{"string bytes", types.StringClassRef, []byte("bytes"), func(t *testing.T, fr *frames.Frame) {
			if got := object.GoStringFromStringObject(fr.OpStack[0].Ref); got != "bytes" {
				t.Fatalf("string = %q", got)
			}
		}},
		{"string JavaBytes", types.StringClassRef, []types.JavaByte{'j', 'b'}, func(t *testing.T, fr *frames.Frame) {
			if got := object.GoStringFromStringObject(fr.OpStack[0].Ref); got != "jb" {
				t.Fatalf("string = %q", got)
			}
		}},
		{"string object", types.StringClassRef, object.StringObjectFromGoString("object"), func(t *testing.T, fr *frames.Frame) {
			if got := object.GoStringFromStringObject(fr.OpStack[0].Ref); got != "object" {
				t.Fatalf("string = %q", got)
			}
		}},
		{"array field", types.IntArray, []int64{1, 2}, func(t *testing.T, fr *frames.Frame) {
			if fr.OpStack[0].Ref.FieldTable["value"].Ftype != types.IntArray {
				t.Fatalf("array wrapper = %#v", fr.OpStack[0].Ref)
			}
		}},
		{"Object int8 slice", "Ljava/lang/Object;", []int8{1, 2}, func(t *testing.T, fr *frames.Frame) {
			if fr.OpStack[0].Ref.FieldTable["value"].Ftype != types.JavaByteArray {
				t.Fatalf("object array wrapper = %#v", fr.OpStack[0].Ref)
			}
		}},
		{"Object int64 slice", "Ljava/lang/Object;", []int64{1, 2}, func(t *testing.T, fr *frames.Frame) {
			if fr.OpStack[0].Ref.FieldTable["value"].Ftype != types.IntArray {
				t.Fatalf("object array wrapper = %#v", fr.OpStack[0].Ref)
			}
		}},
		{"Object float64 slice", "Ljava/lang/Object;", []float64{1, 2}, func(t *testing.T, fr *frames.Frame) {
			if fr.OpStack[0].Ref.FieldTable["value"].Ftype != types.FloatArray {
				t.Fatalf("object array wrapper = %#v", fr.OpStack[0].Ref)
			}
		}},
		{"plain object reference", "Ltest/fl/Child;", object.MakeEmptyObject(), func(t *testing.T, fr *frames.Frame) {
			if fr.OpStack[0].Ref == nil {
				t.Fatal("nil object reference")
			}
		}},
		{"nil reference field", "Ltest/fl/Child;", nil, func(t *testing.T, fr *frames.Frame) {
			if !object.IsNull(fr.OpStack[0].Ref) {
				t.Fatalf("nil reference field = %p, want Java null", fr.OpStack[0].Ref)
			}
		}},
		{"explicit null reference field", "Ltest/fl/Child;", object.Null, func(t *testing.T, fr *frames.Frame) {
			if !object.IsNull(fr.OpStack[0].Ref) {
				t.Fatalf("explicit null reference field = %p, want Java null", fr.OpStack[0].Ref)
			}
		}},
		{"Object non-slice", "Ljava/lang/Object;", objectField, func(t *testing.T, fr *frames.Frame) {
			if fr.OpStack[0].Ref != objectField {
				t.Fatalf("non-slice Object field = %p, want original object %p", fr.OpStack[0].Ref, objectField)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := flFieldFrame(opcodes.GETFIELD, "test/fl/Fields", "value", tc.typ)
			obj := object.MakeEmptyObject()
			obj.FieldTable["value"] = object.Field{Ftype: tc.typ, Fvalue: tc.value}
			push(fr, frames.SetOpRef(obj))
			if got := flRunHandler(fr, doGetfield); got != 3 {
				t.Fatalf("GETFIELD return = %d, want 3", got)
			}
			tc.check(t, fr)
		})
	}
	globals.TraceVerbose = true
	trace.Init()
	fr := flFieldFrame(opcodes.GETFIELD, "test/fl/Fields", "child", "Ltest/fl/Child;")
	child := object.MakeEmptyObject()
	obj := object.MakeEmptyObject()
	obj.FieldTable["child"] = object.Field{Ftype: "Ltest/fl/Child;", Fvalue: child}
	push(fr, frames.SetOpRef(obj))
	if got := flRunHandler(fr, doGetfield); got != 3 || fr.OpStack[0].Ref != child {
		t.Fatalf("traced GETFIELD: ret=%d top=%p", got, fr.OpStack[0].Ref)
	}
	globals.TraceVerbose = false

	for _, tc := range []struct {
		name  string
		field bool
		typ   string
		value any
	}{
		{"null receiver", true, "I", nil},
		{"missing field", false, "I", nil},
		{"invalid string representation", true, types.StringClassRef, 123},
	} {
		t.Run(tc.name, func(t *testing.T) {
			globals.InitGlobals("test")
			fr := flFieldFrame(opcodes.GETFIELD, "test/fl/Fields", "absent", tc.typ)
			if tc.field {
				obj := object.MakeEmptyObject()
				if tc.name == "null receiver" {
					push(fr, frames.SetOpRef(object.Null))
				} else {
					obj.FieldTable["absent"] = object.Field{Ftype: tc.typ, Fvalue: tc.value}
					push(fr, frames.SetOpRef(obj))
				}
			} else {
				push(fr, frames.SetOpRef(object.MakeEmptyObject()))
			}
			out := adCaptureStderr(t, func() {
				if got := flRunHandler(fr, doGetfield); got != ERROR_OCCURRED {
					t.Errorf("GETFIELD error return = %d", got)
				}
			})
			if !strings.Contains(out, "Exception") {
				t.Fatalf("GETFIELD exception output = %q", out)
			}
		})
	}
}

func TestBcFL_GetstaticAndInstanceof(t *testing.T) {
	adInitRuntime(t)
	className := "test/fl/StaticOwner"
	fieldName := "count"
	adPutClass(className, false)
	staticClass := classloader.MethAreaFetch(className)
	staticClass.Data.ClInit = types.ClInitRun
	if err := statics.AddStatic(className+"."+fieldName, statics.Static{Type: types.Int, Value: int64(77)}); err != nil {
		t.Fatalf("AddStatic: %v", err)
	}
	fr := flFieldFrame(opcodes.GETSTATIC, className, fieldName, types.Int)
	globals.TraceInst = true
	if got := flRunHandler(fr, doGetStatic); got != 3 || fr.OpStack[0].Int != 77 {
		t.Fatalf("GETSTATIC: ret=%d stack=%#v", got, fr.OpStack[0])
	}
	globals.TraceInst = false

	fr = flFieldFrame(opcodes.GETSTATIC, className, "missing", types.Int)
	out := adCaptureStderr(t, func() {
		if got := flRunHandler(fr, doGetStatic); got != ERROR_OCCURRED {
			t.Errorf("missing GETSTATIC return = %d", got)
		}
	})
	if !strings.Contains(out, "NoSuchFieldException") {
		t.Fatalf("missing static output = %q", out)
	}

	fr = flFieldFrame(opcodes.GETSTATIC, "test/fl/NoSuchStaticOwner", "missing", types.Int)
	out = adCaptureStderr(t, func() {
		if got := flRunHandler(fr, doGetStatic); got != ERROR_OCCURRED {
			t.Errorf("missing-class GETSTATIC return = %d", got)
		}
	})
	if !strings.Contains(out, "ClassNotFoundException") {
		t.Fatalf("missing-class GETSTATIC output = %q", out)
	}

	adPutClass("java/lang/Object", false)
	adPutClass("java/lang/Cloneable", true)
	adPutClass("java/io/Serializable", true)
	source := "test/fl/InstanceSource"
	target := "test/fl/InstanceTarget"
	adPutClass(source, false)
	adPutClass(target, false)
	interfaceName := "test/fl/InterfaceSource"
	interfaceSuper := "test/fl/InterfaceSuper"
	interfaceTarget := "test/fl/InterfaceTarget"
	adPutClass(interfaceSuper, true)
	adPutClass(interfaceTarget, true)
	ifaceSrcIdx := stringPool.GetStringIndex(&interfaceName)
	ifaceSuperIdx := stringPool.GetStringIndex(&interfaceSuper)
	objName := "java/lang/Object"
	classloader.MethAreaInsert(interfaceName, &classloader.Klass{
		Loader: "bootstrap",
		Status: 'X',
		Data: &classloader.ClData{
			Name:            interfaceName,
			NameIndex:       ifaceSrcIdx,
			SuperclassIndex: stringPool.GetStringIndex(&objName),
			Interfaces:      []uint16{uint16(ifaceSuperIdx)},
			Access:          classloader.AccessFlags{ClassIsInterface: true},
		},
	})
	for _, tc := range []struct {
		name   string
		ref    *object.Object
		target string
		want   int64
	}{
		{"null", nil, target, types.JavaBoolFalse},
		{"object.Null", object.Null, target, types.JavaBoolFalse},
		{"same class", func() *object.Object {
			o := object.MakeEmptyObject()
			o.KlassName = stringPool.GetStringIndex(&source)
			return o
		}(), source, types.JavaBoolTrue},
		{"different class", func() *object.Object {
			o := object.MakeEmptyObject()
			o.KlassName = stringPool.GetStringIndex(&source)
			return o
		}(), target, types.JavaBoolFalse},
		{"array match", func() *object.Object {
			arr := "[I"
			o := object.MakeEmptyObject()
			o.KlassName = stringPool.GetStringIndex(&arr)
			return o
		}(), "[I", types.JavaBoolTrue},
		{"array mismatch", func() *object.Object {
			arr := "[I"
			o := object.MakeEmptyObject()
			o.KlassName = stringPool.GetStringIndex(&arr)
			return o
		}(), "[J", types.JavaBoolFalse},
		{"array to Cloneable", func() *object.Object {
			arr := "[I"
			o := object.MakeEmptyObject()
			o.KlassName = stringPool.GetStringIndex(&arr)
			return o
		}(), "java/lang/Cloneable", types.JavaBoolTrue},
		{"interface to superinterface", func() *object.Object {
			o := object.MakeEmptyObject()
			o.KlassName = ifaceSrcIdx
			return o
		}(), interfaceSuper, types.JavaBoolTrue},
		{"interface to unrelated interface", func() *object.Object {
			o := object.MakeEmptyObject()
			o.KlassName = ifaceSrcIdx
			return o
		}(), interfaceTarget, types.JavaBoolFalse},
	} {
		t.Run("INSTANCEOF "+tc.name, func(t *testing.T) {
			fr := flNewFrame(opcodes.INSTANCEOF)
			adSetCPClassRef(fr, tc.target)
			fr.Meth[0] = opcodes.INSTANCEOF
			push(fr, frames.SetOpRef(tc.ref))
			if got := flRunHandler(fr, doInstanceof); got != 3 || fr.OpStack[0].Int != tc.want {
				t.Fatalf("INSTANCEOF: ret=%d top=%#v want bool %d", got, fr.OpStack[0], tc.want)
			}
		})
	}
	t.Run("INSTANCEOF OpNil returns false", func(t *testing.T) {
		fr := flNewFrame(opcodes.INSTANCEOF)
		adSetCPClassRef(fr, target)
		fr.Meth[0] = opcodes.INSTANCEOF
		push(fr, frames.SetOpEmpty())
		if got := flRunHandler(fr, doInstanceof); got != 3 || fr.OpStack[0].Int != types.JavaBoolFalse {
			t.Fatalf("OpNil INSTANCEOF: ret=%d top=%#v", got, fr.OpStack[0])
		}
	})
	t.Run("INSTANCEOF primitive operand fails", func(t *testing.T) {
		fr := flNewFrame(opcodes.INSTANCEOF)
		adSetCPClassRef(fr, target)
		fr.Meth[0] = opcodes.INSTANCEOF
		push(fr, frames.SetOpInt(123))
		out := adCaptureStderr(t, func() {
			if got := flRunHandler(fr, doInstanceof); got != ERROR_OCCURRED {
				t.Errorf("primitive INSTANCEOF ret=%d, want ERROR_OCCURRED", got)
			}
		})
		if !strings.Contains(out, "InvalidTypeException") {
			t.Fatalf("primitive INSTANCEOF stderr=%q", out)
		}
	})
	t.Run("INSTANCEOF stack underflow", func(t *testing.T) {
		fr := flNewFrame(opcodes.INSTANCEOF)
		adSetCPClassRef(fr, target)
		fr.Meth[0] = opcodes.INSTANCEOF
		out := adCaptureStderr(t, func() {
			if got := flRunHandler(fr, doInstanceof); got != ERROR_OCCURRED {
				t.Errorf("underflow INSTANCEOF ret=%d, want ERROR_OCCURRED", got)
			}
		})
		if !strings.Contains(out, "stack underflow") {
			t.Fatalf("underflow INSTANCEOF stderr=%q", out)
		}
	})
	globals.TraceVerbose = true
	trace.Init()
	fr = flNewFrame(opcodes.INSTANCEOF)
	adSetCPClassRef(fr, target)
	fr.Meth[0] = opcodes.INSTANCEOF
	push(fr, frames.SetOpRef(nil))
	if got := flRunHandler(fr, doInstanceof); got != 3 || fr.OpStack[0].Int != types.JavaBoolFalse {
		t.Fatalf("verbose null INSTANCEOF: ret=%d top=%#v", got, fr.OpStack[0])
	}
	fr = flNewFrame(opcodes.INSTANCEOF)
	adSetCPClassRef(fr, target)
	fr.Meth[0] = opcodes.INSTANCEOF
	obj := object.MakeEmptyObject()
	obj.KlassName = stringPool.GetStringIndex(&source)
	push(fr, frames.SetOpRef(obj))
	if got := flRunHandler(fr, doInstanceof); got != 3 || fr.OpStack[0].Int != types.JavaBoolFalse {
		t.Fatalf("verbose non-null INSTANCEOF: ret=%d top=%#v", got, fr.OpStack[0])
	}
	globals.TraceVerbose = false
}

func TestBcFL_ReturnBytecodes(t *testing.T) {
	globals.InitGlobals("test")
	for _, tc := range []struct {
		name  string
		op    byte
		value frames.Operand
	}{
		{"IRETURN", opcodes.IRETURN, frames.SetOpInt(19)},
		{"FRETURN", opcodes.FRETURN, frames.SetOpFloat(2.25)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := flNewFrame(opcodes.NOP)
			push(caller, frames.SetOpInt(99))
			current := flNewFrame(tc.op)
			push(current, tc.value)
			fs := frames.CreateFrameStack()
			fs.PushFront(caller)
			fs.PushFront(current)
			current.FrameStack = fs
			interpret(fs)
			if fs.Len() != 1 || fs.Front().Value != caller {
				t.Fatalf("return left %d frames", fs.Len())
			}
			adAssertStack(t, caller, []frames.Operand{frames.SetOpInt(99), tc.value})
		})
	}
}
