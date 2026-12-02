/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) Consult jacobin.org.
 */

package jvm

import (
	"container/list"
	"io"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"

	"jacobin/src/classloader"
	"jacobin/src/frames"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/opcodes"
	"jacobin/src/stringPool"
	"jacobin/src/trace"
	"jacobin/src/types"
)

// Test all the interpreter's bytecode processing. The tests are in alpha order by the
// name of the bytecode instruction from ACONST_NULL to DUP2_X2. The other bytecodes
// are tested in similarly named files.

func adNewFrame(opcode byte) *frames.Frame {
	fr := frames.CreateFrame(64)
	fr.Ftype = 'J'
	fr.ClName = "test/ad/Bytecodes"
	fr.MethName = "run"
	fr.MethType = "()V"
	fr.Meth = []byte{opcode}
	return fr
}

func newFrame(opcode byte) *frames.Frame {
	return adNewFrame(opcode)
}

func adRunFrame(fr *frames.Frame) *list.List {
	fs := frames.CreateFrameStack()
	fs.PushFront(fr)
	fr.FrameStack = fs
	interpret(fs)
	return fs
}

func adInitRuntime(t *testing.T) {
	t.Helper()
	globals.InitGlobals("test")
	trace.Init()
	if err := classloader.Init(); err != nil {
		t.Fatalf("classloader.Init: %v", err)
	}
}

func adCaptureStderr(t *testing.T, run func()) string {
	t.Helper()
	oldStderr := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stderr = w
	defer func() { os.Stderr = oldStderr }()
	run()
	if err := w.Close(); err != nil {
		t.Fatalf("closing stderr pipe: %v", err)
	}
	msg, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("reading stderr pipe: %v", err)
	}
	if err := r.Close(); err != nil {
		t.Fatalf("closing stderr reader: %v", err)
	}
	return string(msg)
}

func adAssertStack(t *testing.T, fr *frames.Frame, want []frames.Operand) {
	t.Helper()
	if fr.TOS != len(want)-1 {
		t.Fatalf("TOS = %d, want %d", fr.TOS, len(want)-1)
	}
	got := fr.OpStack[:fr.TOS+1]
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("operand stack = %#v, want %#v", got, want)
	}
}

func adSetCPClassRef(fr *frames.Frame, className string) {
	fr.Meth = []byte{opcodes.CHECKCAST, 0, 1}
	idx := stringPool.GetStringIndex(&className)
	cp := &classloader.CPool{
		CpIndex:   make([]classloader.CpEntry, 2),
		ClassRefs: []uint32{idx},
	}
	cp.CpIndex[1] = classloader.CpEntry{Type: classloader.ClassRef, Slot: 0}
	fr.CP = cp
}

func adPutClass(name string, isInterface bool) {
	nameIndex := stringPool.GetStringIndex(&name)
	objectName := "java/lang/Object"
	classloader.MethAreaInsert(name, &classloader.Klass{
		Loader: "bootstrap",
		Status: 'X',
		Data: &classloader.ClData{
			Name:            name,
			NameIndex:       nameIndex,
			SuperclassIndex: stringPool.GetStringIndex(&objectName),
			Access:          classloader.AccessFlags{ClassIsInterface: isInterface},
		},
	})
}

func adRegisterMethod(fr *frames.Frame, exceptions []classloader.CodeException) {
	key := fr.ClName + "." + fr.MethName + fr.MethType
	classloader.AddEntry(&classloader.MTable, key, classloader.MTentry{
		Meth:  classloader.JmEntry{Code: fr.Meth, Exceptions: exceptions},
		MType: 'J',
	})
}

func adSTE(className, methodName, fileName, sourceLine string) *object.Object {
	ste := object.MakeEmptyObject()
	ste.FieldTable["declaringClass"] = object.Field{Ftype: types.StringClassName, Fvalue: className}
	ste.FieldTable["methodName"] = object.Field{Ftype: types.StringClassName, Fvalue: methodName}
	ste.FieldTable["fileName"] = object.Field{Ftype: types.StringClassName, Fvalue: fileName}
	ste.FieldTable["sourceLine"] = object.Field{Ftype: types.StringClassName, Fvalue: sourceLine}
	return ste
}

func adStackTrace(entries ...*object.Object) *object.Object {
	arr := object.MakeEmptyObject()
	arr.FieldTable["value"] = object.Field{Ftype: "[Ljava/lang/Object;", Fvalue: entries}
	return arr
}

func adThrowable(className string, detailMessage any, includeDetail bool, entries ...*object.Object) *object.Object {
	ex := object.MakeEmptyObject()
	ex.KlassName = stringPool.GetStringIndex(&className)
	if includeDetail {
		ex.FieldTable["detailMessage"] = object.Field{Ftype: types.StringClassName, Fvalue: detailMessage}
	}
	ex.FieldTable["stackTrace"] = object.Field{Ftype: "[Ljava/lang/Object;", Fvalue: adStackTrace(entries...)}
	return ex
}

func TestBc_AconstNullAndBipush(t *testing.T) {
	globals.InitGlobals("test")

	nullFrame := adNewFrame(opcodes.ACONST_NULL)
	adRunFrame(nullFrame)
	if nullFrame.PC != 1 {
		t.Fatalf("ACONST_NULL PC = %d, want 1", nullFrame.PC)
	}
	adAssertStack(t, nullFrame, []frames.Operand{frames.SetOpRef(object.Null)})

	nullFrame.Locals = make([]frames.Operand, 1)
	doAstore0(nullFrame, 0)
	if nullFrame.Locals[0] != frames.SetOpRef(object.Null) {
		t.Fatalf("ASTORE_0 stored %#v, want null reference", nullFrame.Locals[0])
	}
	doAload0(nullFrame, 0)
	adAssertStack(t, nullFrame, []frames.Operand{frames.SetOpRef(object.Null)})

	for _, tc := range []struct {
		name  string
		value byte
		want  int64
	}{
		{name: "positive", value: 0x7f, want: 127},
		{name: "negative", value: 0xfb, want: -5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := adNewFrame(opcodes.BIPUSH)
			fr.Meth = []byte{opcodes.BIPUSH, tc.value}
			adRunFrame(fr)
			if fr.PC != 2 || fr.TOS != 0 || fr.OpStack[0].Int != tc.want {
				t.Fatalf("BIPUSH state: PC=%d TOS=%d top=%#v, want PC=2 TOS=0 Int=%d", fr.PC, fr.TOS, fr.OpStack[0], tc.want)
			}
		})
	}
}

func TestBc_LoadBytecodesAndWidePaths(t *testing.T) {
	globals.InitGlobals("test")

	for _, tc := range []struct {
		name string
		op   byte
		val  frames.Operand
	}{
		{name: "ALOAD", op: opcodes.ALOAD, val: frames.SetOpRef(object.MakeEmptyObject())},
		{name: "DLOAD", op: opcodes.DLOAD, val: frames.SetOpDouble(42.25)},
	} {
		t.Run(tc.name+" normal", func(t *testing.T) {
			fr := adNewFrame(tc.op)
			fr.Meth = []byte{tc.op, 4}
			fr.Locals = make([]frames.Operand, 5)
			fr.Locals[4] = tc.val
			adRunFrame(fr)
			if fr.PC != 2 {
				t.Fatalf("PC = %d, want 2", fr.PC)
			}
			adAssertStack(t, fr, []frames.Operand{tc.val})
		})

		t.Run(tc.name+" WIDE", func(t *testing.T) {
			fr := adNewFrame(opcodes.WIDE)
			fr.Meth = []byte{opcodes.WIDE, tc.op, 1, 4}
			fr.Locals = make([]frames.Operand, 261)
			fr.Locals[260] = tc.val
			adRunFrame(fr)
			if fr.PC != 4 || fr.WideInEffect {
				t.Fatalf("wide load state: PC=%d WideInEffect=%v, want 4/false", fr.PC, fr.WideInEffect)
			}
			adAssertStack(t, fr, []frames.Operand{tc.val})
		})
	}

	for _, tc := range []struct {
		name string
		op   byte
		val  frames.Operand
	}{
		{name: "ALOAD_0", op: opcodes.ALOAD_0, val: frames.SetOpRef(object.MakeEmptyObject())},
		{name: "ALOAD_1", op: opcodes.ALOAD_1, val: frames.SetOpRef(object.MakeEmptyObject())},
		{name: "ALOAD_2", op: opcodes.ALOAD_2, val: frames.SetOpRef(object.MakeEmptyObject())},
		{name: "ALOAD_3", op: opcodes.ALOAD_3, val: frames.SetOpRef(object.MakeEmptyObject())},
		{name: "DLOAD_0", op: opcodes.DLOAD_0, val: frames.SetOpDouble(10)},
		{name: "DLOAD_1", op: opcodes.DLOAD_1, val: frames.SetOpDouble(11)},
		{name: "DLOAD_2", op: opcodes.DLOAD_2, val: frames.SetOpDouble(12)},
		{name: "DLOAD_3", op: opcodes.DLOAD_3, val: frames.SetOpDouble(13)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := adNewFrame(tc.op)
			fr.Locals = make([]frames.Operand, 4)
			idx := int(tc.op)
			if tc.name[:1] == "A" {
				idx = int(tc.op - opcodes.ALOAD_0)
			} else {
				idx = int(tc.op - opcodes.DLOAD_0)
			}
			fr.Locals[idx] = tc.val
			adRunFrame(fr)
			adAssertStack(t, fr, []frames.Operand{tc.val})
		})
	}
}

func TestBc_StoreBytecodesAndWidePaths(t *testing.T) {
	globals.InitGlobals("test")

	for _, tc := range []struct {
		name string
		op   byte
		val  frames.Operand
	}{
		{name: "ASTORE", op: opcodes.ASTORE, val: frames.SetOpRef(object.MakeEmptyObject())},
		{name: "DSTORE", op: opcodes.DSTORE, val: frames.SetOpDouble(72.5)},
	} {
		for _, wide := range []bool{false, true} {
			wide := wide
			t.Run(tc.name+map[bool]string{false: " normal", true: " WIDE"}[wide], func(t *testing.T) {
				fr := adNewFrame(tc.op)
				index := 4
				if wide {
					index = 260
					fr.Meth = []byte{opcodes.WIDE, tc.op, 1, 4}
				} else {
					fr.Meth = []byte{tc.op, 4}
				}
				fr.Locals = make([]frames.Operand, index+1)
				push(fr, tc.val)
				adRunFrame(fr)
				wantPC := 2
				if wide {
					wantPC = 4
				}
				if fr.PC != wantPC || fr.WideInEffect || fr.TOS != -1 {
					t.Fatalf("store state: PC=%d WideInEffect=%v TOS=%d", fr.PC, fr.WideInEffect, fr.TOS)
				}
				if fr.Locals[index] != tc.val {
					t.Fatalf("local[%d] = %#v, want %#v", index, fr.Locals[index], tc.val)
				}
			})
		}
	}

	for _, tc := range []struct {
		name string
		op   byte
		val  frames.Operand
	}{
		{name: "ASTORE_0", op: opcodes.ASTORE_0, val: frames.SetOpRef(object.MakeEmptyObject())},
		{name: "ASTORE_1", op: opcodes.ASTORE_1, val: frames.SetOpRef(object.MakeEmptyObject())},
		{name: "ASTORE_2", op: opcodes.ASTORE_2, val: frames.SetOpRef(object.MakeEmptyObject())},
		{name: "ASTORE_3", op: opcodes.ASTORE_3, val: frames.SetOpRef(object.MakeEmptyObject())},
		{name: "DSTORE_0", op: opcodes.DSTORE_0, val: frames.SetOpDouble(10)},
		{name: "DSTORE_1", op: opcodes.DSTORE_1, val: frames.SetOpDouble(11)},
		{name: "DSTORE_2", op: opcodes.DSTORE_2, val: frames.SetOpDouble(12)},
		{name: "DSTORE_3", op: opcodes.DSTORE_3, val: frames.SetOpDouble(13)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := adNewFrame(tc.op)
			fr.Locals = make([]frames.Operand, 4)
			idx := 0
			if tc.name[:1] == "A" {
				idx = int(tc.op - opcodes.ASTORE_0)
			} else {
				idx = int(tc.op - opcodes.DSTORE_0)
			}
			push(fr, tc.val)
			adRunFrame(fr)
			if fr.Locals[idx] != tc.val || fr.TOS != -1 {
				t.Fatalf("store state: local[%d]=%#v TOS=%d, want %#v/-1", idx, fr.Locals[idx], fr.TOS, tc.val)
			}
		})
	}
}

func TestBc_ReturnBytecodes(t *testing.T) {
	globals.InitGlobals("test")
	for _, tc := range []struct {
		name  string
		op    byte
		value frames.Operand
		lock  bool
		trace bool
	}{
		{name: "ARETURN", op: opcodes.ARETURN, value: frames.SetOpRef(object.MakeEmptyObject())},
		{name: "DRETURN traced unlock", op: opcodes.DRETURN, value: frames.SetOpDouble(19.25), lock: true, trace: true},
		{name: "DRETURN quiet unlock", op: opcodes.DRETURN, value: frames.SetOpDouble(19.25), lock: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			globals.TraceInst = tc.trace
			caller := adNewFrame(opcodes.NOP)
			push(caller, frames.SetOpInt(123))
			current := adNewFrame(tc.op)
			current.Thread = 7
			push(current, tc.value)
			if tc.lock {
				lockName := "test/ad/Lock"
				lockObject := object.MakeEmptyObject()
				lockObject.KlassName = stringPool.GetStringIndex(&lockName)
				if err := lockObject.ObjLock(int32(current.Thread)); err != nil {
					t.Fatalf("ObjLock: %v", err)
				}
				current.ObjSync = lockObject
			}
			fs := frames.CreateFrameStack()
			fs.PushFront(caller)
			fs.PushFront(current)
			current.FrameStack = fs
			adCaptureStderr(t, func() { interpret(fs) })
			if fs.Len() != 1 || fs.Front().Value != caller {
				t.Fatalf("return left frame stack length %d, want caller only", fs.Len())
			}
			adAssertStack(t, caller, []frames.Operand{frames.SetOpInt(123), tc.value})
			if tc.lock && current.ObjSync.GetMonitorOwner() != object.MONITOR_OWNER_NONE {
				t.Fatalf("synchronized return did not release its monitor")
			}
		})
	}
}

func TestBc_BaloadBytecode(t *testing.T) {
	globals.InitGlobals("test")
	trace.Init()

	t.Run("byte array values", func(t *testing.T) {
		arrObj := object.Make1DimArray(object.T_BYTE, 6)
		arrObj.FieldTable["value"] = object.Field{
			Ftype:  types.JavaByteArray,
			Fvalue: []types.JavaByte{0, 1, 100, 127, -1, -128},
		}
		for _, tc := range []struct {
			name  string
			index int32
			want  int64
		}{
			{name: "zero", index: 0, want: 0},
			{name: "one", index: 1, want: 1},
			{name: "positive", index: 2, want: 100},
			{name: "max byte", index: 3, want: 127},
			{name: "negative one", index: 4, want: -1},
			{name: "min byte", index: 5, want: -128},
		} {
			t.Run(tc.name, func(t *testing.T) {
				fr := adNewFrame(opcodes.BALOAD)
				push(fr, frames.SetOpRef(arrObj))
				push(fr, frames.SetOpInt(tc.index))
				adRunFrame(fr)
				if fr.PC != 1 {
					t.Fatalf("BALOAD PC = %d, want 1", fr.PC)
				}
				adAssertStack(t, fr, []frames.Operand{frames.SetOpInt64(tc.want)})
			})
		}
	})

	t.Run("boolean array values", func(t *testing.T) {
		arrObj := object.Make1DimArray(object.T_BOOLEAN, 2)
		arrObj.FieldTable["value"] = object.Field{
			Ftype:  types.BoolArray,
			Fvalue: []types.JavaByte{0, 1},
		}
		for _, tc := range []struct {
			name  string
			index int32
			want  int64
		}{
			{name: "false", index: 0, want: 0},
			{name: "true", index: 1, want: 1},
		} {
			t.Run(tc.name, func(t *testing.T) {
				fr := adNewFrame(opcodes.BALOAD)
				push(fr, frames.SetOpRef(arrObj))
				push(fr, frames.SetOpInt(tc.index))
				adRunFrame(fr)
				if fr.PC != 1 {
					t.Fatalf("BALOAD PC = %d, want 1", fr.PC)
				}
				adAssertStack(t, fr, []frames.Operand{frames.SetOpInt64(tc.want)})
			})
		}
	})

	t.Run("go byte slice values", func(t *testing.T) {
		arrObj := object.MakeEmptyObject()
		arrObj.FieldTable["value"] = object.Field{
			Ftype:  types.JavaByteArray,
			Fvalue: []byte{0x00, 0x2a, 0x7f, 0x80, 0xff},
		}
		for _, tc := range []struct {
			name  string
			index int32
			want  int64
		}{
			{name: "zero", index: 0, want: 0},
			{name: "positive", index: 1, want: 42},
			{name: "max signed byte", index: 2, want: 127},
			{name: "min signed byte", index: 3, want: -128},
			{name: "negative one", index: 4, want: -1},
		} {
			t.Run(tc.name, func(t *testing.T) {
				fr := adNewFrame(opcodes.BALOAD)
				push(fr, frames.SetOpRef(arrObj))
				push(fr, frames.SetOpInt(tc.index))
				adRunFrame(fr)
				if fr.PC != 1 {
					t.Fatalf("BALOAD PC = %d, want 1", fr.PC)
				}
				adAssertStack(t, fr, []frames.Operand{frames.SetOpInt64(tc.want)})
			})
		}
	})

	t.Run("preserves lower stack elements", func(t *testing.T) {
		arrObj := object.Make1DimArray(object.T_BYTE, 2)
		arrObj.FieldTable["value"] = object.Field{
			Ftype:  types.JavaByteArray,
			Fvalue: []types.JavaByte{11, -22},
		}
		fr := adNewFrame(opcodes.BALOAD)
		sentinel := frames.SetOpInt(999)
		push(fr, sentinel)
		push(fr, frames.SetOpRef(arrObj))
		push(fr, frames.SetOpInt(1))
		adRunFrame(fr)
		adAssertStack(t, fr, []frames.Operand{sentinel, frames.SetOpInt64(-22)})
	})

	t.Run("null array reference", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			ref  *object.Object
		}{
			{name: "nil", ref: nil},
			{name: "object.Null", ref: object.Null},
		} {
			t.Run(tc.name, func(t *testing.T) {
				fr := adNewFrame(opcodes.BALOAD)
				push(fr, frames.SetOpRef(tc.ref))
				push(fr, frames.SetOpInt(0))
				out := adCaptureStderr(t, func() {
					if got := doBaload(fr, 0); got != ERROR_OCCURRED {
						t.Errorf("null BALOAD return = %d, want ERROR_OCCURRED", got)
					}
				})
				if fr.TOS != -1 || !strings.Contains(out, "NullPointerException") || !strings.Contains(out, "BALOAD: Invalid (null) reference to an array") {
					t.Fatalf("null BALOAD state/output: TOS=%d stderr=%q", fr.TOS, out)
				}
			})
		}
	})

	t.Run("index out of bounds", func(t *testing.T) {
		emptyByteArr := object.Make1DimArray(object.T_BYTE, 0)
		sizedByteArr := object.Make1DimArray(object.T_BYTE, 3)
		goByteArr := object.MakeEmptyObject()
		goByteArr.FieldTable["value"] = object.Field{
			Ftype:  types.JavaByteArray,
			Fvalue: []byte{1, 2},
		}

		for _, tc := range []struct {
			name    string
			arrObj  *object.Object
			index   int32
			wantMsg string
		}{
			{name: "empty JavaByte array index 0", arrObj: emptyByteArr, index: 0, wantMsg: "BALOAD: array size is 0 but array index is 0"},
			{name: "JavaByte array negative index", arrObj: sizedByteArr, index: -1, wantMsg: "BALOAD: array size is 3 but array index is -1"},
			{name: "JavaByte array index equals length", arrObj: sizedByteArr, index: 3, wantMsg: "BALOAD: array size is 3 but array index is 3"},
			{name: "JavaByte array index past length", arrObj: sizedByteArr, index: 200, wantMsg: "BALOAD: array size is 3 but array index is 200"},
			{name: "Go byte slice negative index", arrObj: goByteArr, index: -1, wantMsg: "BALOAD: array size is 2 but array index is -1"},
			{name: "Go byte slice index equals length", arrObj: goByteArr, index: 2, wantMsg: "BALOAD: array size is 2 but array index is 2"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				fr := adNewFrame(opcodes.BALOAD)
				push(fr, frames.SetOpRef(tc.arrObj))
				push(fr, frames.SetOpInt(tc.index))
				out := adCaptureStderr(t, func() {
					if got := doBaload(fr, 0); got != ERROR_OCCURRED {
						t.Errorf("out-of-bounds BALOAD return = %d, want ERROR_OCCURRED", got)
					}
				})
				if fr.TOS != -1 || !strings.Contains(out, "ArrayIndexOutOfBoundsException") || !strings.Contains(out, tc.wantMsg) {
					t.Fatalf("out-of-bounds BALOAD state/output: TOS=%d stderr=%q", fr.TOS, out)
				}
			})
		}
	})
}

func TestBc_CheckcastBytecode(t *testing.T) {
	adInitRuntime(t)

	// Register common JDK interfaces/classes in MethArea for deterministic offline testing
	adPutClass("java/lang/Object", false)
	adPutClass("java/lang/Cloneable", true)
	adPutClass("java/io/Serializable", true)

	for _, tc := range []struct {
		name string
		op   frames.Operand
	}{
		{name: "nil ref", op: frames.SetOpRef(nil)},
		{name: "object.Null", op: frames.SetOpRef(object.Null)},
		{name: "OpNil empty slot", op: frames.SetOpEmpty()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := adNewFrame(opcodes.CHECKCAST)
			// Target class intentionally does not exist: JVMS §6.5 requires null checkcast
			// to succeed without resolving the CP target class.
			adSetCPClassRef(fr, "test/ad/UnusedNonExistent")
			push(fr, tc.op)
			if got := doCheckcast(fr, 0); got != 3 || fr.TOS != 0 || fr.OpStack[0] != tc.op {
				t.Fatalf("null CHECKCAST: ret=%d TOS=%d top=%#v", got, fr.TOS, fr.OpStack[0])
			}
		})
	}

	t.Run("stack underflow", func(t *testing.T) {
		fr := adNewFrame(opcodes.CHECKCAST)
		adSetCPClassRef(fr, "java/lang/Object")
		out := adCaptureStderr(t, func() {
			if got := doCheckcast(fr, 0); got != ERROR_OCCURRED {
				t.Errorf("underflow CHECKCAST return = %d, want ERROR_OCCURRED", got)
			}
		})
		if !strings.Contains(out, "stack underflow") {
			t.Fatalf("underflow CHECKCAST stderr = %q", out)
		}
	})

	t.Run("non-reference primitive operand fails", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			op   frames.Operand
		}{
			{name: "int", op: frames.SetOpInt(42)},
			{name: "long", op: frames.SetOpLong(99)},
			{name: "float", op: frames.SetOpFloat(1.5)},
			{name: "double", op: frames.SetOpDouble(2.5)},
			{name: "bool", op: frames.SetOpBool(types.JavaBoolTrue)},
		} {
			t.Run(tc.name, func(t *testing.T) {
				fr := adNewFrame(opcodes.CHECKCAST)
				adSetCPClassRef(fr, "java/lang/Object")
				push(fr, tc.op)
				out := adCaptureStderr(t, func() {
					if got := doCheckcast(fr, 0); got != ERROR_OCCURRED {
						t.Errorf("primitive CHECKCAST return = %d, want ERROR_OCCURRED", got)
					}
				})
				if !strings.Contains(out, "ClassCastException") || fr.TOS != 0 {
					t.Fatalf("primitive CHECKCAST stderr=%q TOS=%d", out, fr.TOS)
				}
			})
		}
	})

	t.Run("invalid CP entry throws VerifyError", func(t *testing.T) {
		name := "test/ad/SameClass"
		adPutClass(name, false)
		fr := adNewFrame(opcodes.CHECKCAST)
		fr.Meth = []byte{opcodes.CHECKCAST, 0, 1}
		fr.CP = &classloader.CPool{CpIndex: make([]classloader.CpEntry, 2)} // slot 1 is empty/invalid
		obj := object.MakeEmptyObject()
		obj.KlassName = stringPool.GetStringIndex(&name)
		push(fr, frames.SetOpRef(obj))
		out := adCaptureStderr(t, func() {
			if got := doCheckcast(fr, 0); got != ERROR_OCCURRED {
				t.Errorf("invalid CP CHECKCAST return = %d, want ERROR_OCCURRED", got)
			}
		})
		if !strings.Contains(out, "VerifyError") {
			t.Fatalf("invalid CP CHECKCAST stderr = %q", out)
		}
	})

	t.Run("missing target class throws NoClassDefFoundError", func(t *testing.T) {
		name := "test/ad/SameClass"
		adPutClass(name, false)
		fr := adNewFrame(opcodes.CHECKCAST)
		adSetCPClassRef(fr, "test/ad/DoesNotExistAtAll")
		obj := object.MakeEmptyObject()
		obj.KlassName = stringPool.GetStringIndex(&name)
		push(fr, frames.SetOpRef(obj))
		out := adCaptureStderr(t, func() {
			if got := doCheckcast(fr, 0); got != ERROR_OCCURRED {
				t.Errorf("missing target CHECKCAST return = %d, want ERROR_OCCURRED", got)
			}
		})
		if !strings.Contains(out, "NoClassDefFoundError") {
			t.Fatalf("missing target CHECKCAST stderr = %q", out)
		}
	})

	t.Run("non-array same class and hierarchy", func(t *testing.T) {
		baseName := "test/ad/BaseClass"
		subName := "test/ad/SubClass"
		ifaceName := "test/ad/ImplIface"
		adPutClass(baseName, false)
		adPutClass(ifaceName, true)
		subIdx := stringPool.GetStringIndex(&subName)
		baseIdx := stringPool.GetStringIndex(&baseName)
		ifaceIdx := stringPool.GetStringIndex(&ifaceName)
		classloader.MethAreaInsert(subName, &classloader.Klass{
			Loader: "bootstrap",
			Status: 'X',
			Data: &classloader.ClData{
				Name:            subName,
				NameIndex:       subIdx,
				SuperclassIndex: baseIdx,
				Interfaces:      []uint16{uint16(ifaceIdx)},
			},
		})

		obj := object.MakeEmptyObject()
		obj.KlassName = subIdx

		for _, target := range []string{subName, baseName, ifaceName, "java/lang/Object"} {
			fr := adNewFrame(opcodes.CHECKCAST)
			adSetCPClassRef(fr, target)
			push(fr, frames.SetOpRef(obj))
			if got := doCheckcast(fr, 0); got != 3 || fr.OpStack[0].Ref != obj {
				t.Fatalf("CHECKCAST %s -> %s: ret=%d top=%p, want 3 and %p", subName, target, got, fr.OpStack[0].Ref, obj)
			}
		}

		// Non-array object cannot be cast to an array type
		fr := adNewFrame(opcodes.CHECKCAST)
		adSetCPClassRef(fr, "[I")
		push(fr, frames.SetOpRef(obj))
		out := adCaptureStderr(t, func() {
			if got := doCheckcast(fr, 0); got != ERROR_OCCURRED {
				t.Errorf("non-array -> array CHECKCAST return = %d, want ERROR_OCCURRED", got)
			}
		})
		if !strings.Contains(out, "ClassCastException") {
			t.Fatalf("non-array -> array CHECKCAST stderr = %q", out)
		}
	})

	t.Run("interface object cast rules and immutability", func(t *testing.T) {
		superIface := "test/ad/SuperInterface"
		subIface := "test/ad/SubInterface"
		unrelatedIface := "test/ad/UnrelatedInterface"
		unrelatedClass := "test/ad/UnrelatedClass"
		adPutClass(superIface, true)
		adPutClass(unrelatedIface, true)
		adPutClass(unrelatedClass, false)
		subIdx := stringPool.GetStringIndex(&subIface)
		superIdx := stringPool.GetStringIndex(&superIface)
		objectName := "java/lang/Object"
		classloader.MethAreaInsert(subIface, &classloader.Klass{
			Loader: "bootstrap",
			Status: 'X',
			Data: &classloader.ClData{
				Name:            subIface,
				NameIndex:       subIdx,
				SuperclassIndex: stringPool.GetStringIndex(&objectName),
				Interfaces:      []uint16{uint16(superIdx)},
				Access:          classloader.AccessFlags{ClassIsInterface: true},
			},
		})

		obj := object.MakeEmptyObject()
		obj.KlassName = subIdx

		// Valid targets: self, superinterface, java/lang/Object — obj.KlassName must NOT be mutated
		for _, target := range []string{subIface, superIface, "java/lang/Object"} {
			fr := adNewFrame(opcodes.CHECKCAST)
			adSetCPClassRef(fr, target)
			push(fr, frames.SetOpRef(obj))
			if got := doCheckcast(fr, 0); got != 3 || fr.OpStack[0].Ref != obj {
				t.Fatalf("interface CHECKCAST %s -> %s: ret=%d", subIface, target, got)
			}
			if got := *stringPool.GetStringPointer(obj.KlassName); got != subIface {
				t.Fatalf("interface CHECKCAST mutated obj.KlassName to %q, want %q", got, subIface)
			}
		}

		// Invalid targets: unrelated interface, non-Object class, array
		for _, target := range []string{unrelatedIface, unrelatedClass, "[I"} {
			fr := adNewFrame(opcodes.CHECKCAST)
			adSetCPClassRef(fr, target)
			push(fr, frames.SetOpRef(obj))
			out := adCaptureStderr(t, func() {
				if got := doCheckcast(fr, 0); got != ERROR_OCCURRED {
					t.Errorf("interface CHECKCAST %s -> %s: ret=%d, want ERROR_OCCURRED", subIface, target, got)
				}
			})
			if !strings.Contains(out, "ClassCastException") {
				t.Fatalf("interface CHECKCAST %s -> %s stderr=%q", subIface, target, out)
			}
		}
	})

	t.Run("non-array incompatible class", func(t *testing.T) {
		sourceName := "test/ad/IncompatibleSource"
		targetName := "test/ad/IncompatibleTarget"
		adPutClass(sourceName, false)
		adPutClass(targetName, false)
		fr := adNewFrame(opcodes.CHECKCAST)
		adSetCPClassRef(fr, targetName)
		obj := object.MakeEmptyObject()
		obj.KlassName = stringPool.GetStringIndex(&sourceName)
		push(fr, frames.SetOpRef(obj))
		out := adCaptureStderr(t, func() {
			if got := doCheckcast(fr, 0); got != ERROR_OCCURRED {
				t.Errorf("incompatible CHECKCAST return = %d, want ERROR_OCCURRED", got)
			}
		})
		if !strings.Contains(out, "ClassCastException") || fr.TOS != 0 {
			t.Fatalf("incompatible CHECKCAST output/state: %q, TOS=%d", out, fr.TOS)
		}
	})

	t.Run("array success and failure", func(t *testing.T) {
		baseName := "test/ad/ArrBase"
		subName := "test/ad/ArrSub"
		ifaceName := "test/ad/ArrIface"
		otherName := "test/ad/ArrOther"
		adPutClass(baseName, false)
		adPutClass(ifaceName, true)
		adPutClass(otherName, false)
		subIdx := stringPool.GetStringIndex(&subName)
		baseIdx := stringPool.GetStringIndex(&baseName)
		ifaceIdx := stringPool.GetStringIndex(&ifaceName)
		classloader.MethAreaInsert(subName, &classloader.Klass{
			Loader: "bootstrap",
			Status: 'X',
			Data: &classloader.ClData{
				Name:            subName,
				NameIndex:       subIdx,
				SuperclassIndex: baseIdx,
				Interfaces:      []uint16{uint16(ifaceIdx)},
			},
		})

		for _, tc := range []struct {
			name       string
			sourceType string
			targetType string
			success    bool
		}{
			{name: "same primitive array", sourceType: "[I", targetType: "[I", success: true},
			{name: "char array Jacobin [R to JVM [C", sourceType: "[R", targetType: "[C", success: true},
			{name: "different primitive array", sourceType: "[I", targetType: "[J", success: false},
			{name: "array to Object", sourceType: "[I", targetType: "java/lang/Object", success: true},
			{name: "array to Cloneable", sourceType: "[I", targetType: "java/lang/Cloneable", success: true},
			{name: "array to Serializable", sourceType: "[I", targetType: "java/io/Serializable", success: true},
			{name: "array to unrelated class", sourceType: "[I", targetType: otherName, success: false},
			{name: "primitive array to Object[]", sourceType: "[I", targetType: "[Ljava/lang/Object;", success: false},
			{name: "2D primitive array to 1D primitive array", sourceType: "[[I", targetType: "[I", success: false},
			{name: "1D primitive array to 2D primitive array", sourceType: "[I", targetType: "[[I", success: false},
			{name: "2D primitive array to 2D same", sourceType: "[[I", targetType: "[[I", success: true},
			{name: "2D primitive array to Object[]", sourceType: "[[I", targetType: "[Ljava/lang/Object;", success: true},
			{name: "2D primitive array to Cloneable[]", sourceType: "[[I", targetType: "[Ljava/lang/Cloneable;", success: true},
			{name: "2D primitive array to Serializable[]", sourceType: "[[I", targetType: "[Ljava/io/Serializable;", success: true},
			{name: "sub[] to base[]", sourceType: "[L" + subName + ";", targetType: "[L" + baseName + ";", success: true},
			{name: "sub[] to iface[]", sourceType: "[L" + subName + ";", targetType: "[L" + ifaceName + ";", success: true},
			{name: "sub[] to Object[]", sourceType: "[L" + subName + ";", targetType: "[Ljava/lang/Object;", success: true},
			{name: "sub[] to other[]", sourceType: "[L" + subName + ";", targetType: "[L" + otherName + ";", success: false},
			{name: "2D ref array to 1D same ref array", sourceType: "[[L" + subName + ";", targetType: "[L" + subName + ";", success: false},
			{name: "1D ref array to 2D Object array", sourceType: "[L" + subName + ";", targetType: "[[Ljava/lang/Object;", success: false},
			{name: "2D ref array to 1D Object array", sourceType: "[[L" + subName + ";", targetType: "[Ljava/lang/Object;", success: true},
			{name: "2D ref array to 2D base array", sourceType: "[[L" + subName + ";", targetType: "[[L" + baseName + ";", success: true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				fr := adNewFrame(opcodes.CHECKCAST)
				adSetCPClassRef(fr, tc.targetType)
				obj := object.MakeEmptyObject()
				obj.KlassName = stringPool.GetStringIndex(&tc.sourceType)
				push(fr, frames.SetOpRef(obj))
				var ret int
				var out string
				if tc.success {
					ret = doCheckcast(fr, 0)
				} else {
					out = adCaptureStderr(t, func() { ret = doCheckcast(fr, 0) })
				}
				if tc.success && (ret != 3 || fr.OpStack[0].Ref != obj) {
					t.Fatalf("successful array cast %s -> %s: ret=%d top=%p", tc.sourceType, tc.targetType, ret, fr.OpStack[0].Ref)
				}
				if !tc.success && (ret != ERROR_OCCURRED || !strings.Contains(out, "ClassCastException")) {
					t.Fatalf("failed array cast %s -> %s: ret=%d stderr=%q", tc.sourceType, tc.targetType, ret, out)
				}
			})
		}
	})
}

func TestBc_AthrowNullAndCaught(t *testing.T) {
	adInitRuntime(t)
	fr := adNewFrame(opcodes.ATHROW)
	fs := frames.CreateFrameStack()
	fs.PushFront(fr)
	fr.FrameStack = fs
	push(fr, frames.SetOpRef(object.Null))
	out := adCaptureStderr(t, func() {
		if got := doAthrow(fr, 0); got != ERROR_OCCURRED {
			t.Errorf("null ATHROW return = %d, want ERROR_OCCURRED", got)
		}
	})
	if !strings.Contains(out, "NullPointerException") || !strings.Contains(out, "ATHROW: Invalid (null) reference") {
		t.Fatalf("null ATHROW output = %q", out)
	}

	t.Run("caught exception", func(t *testing.T) {
		adInitRuntime(t)
		fr := adNewFrame(opcodes.ATHROW)
		fr.Meth = []byte{opcodes.ATHROW, 0, 0, 0, 0, 0}
		fr.ExceptionPC = 0
		className := "java/lang/RuntimeException"
		classIndex := stringPool.GetStringIndex(&className)
		cp := &classloader.CPool{CpIndex: make([]classloader.CpEntry, 2), ClassRefs: []uint32{classIndex}}
		cp.CpIndex[1] = classloader.CpEntry{Type: classloader.ClassRef, Slot: 0}
		fr.CP = cp
		fr.ClName = "test/ad/CaughtAthrow"
		fr.MethName = "run"
		fr.MethType = "()V"
		classloader.AddEntry(&classloader.MTable, fr.ClName+"."+fr.MethName+fr.MethType, classloader.MTentry{
			Meth: classloader.JmEntry{
				Code: fr.Meth,
				Exceptions: []classloader.CodeException{{
					StartPc: 0, EndPc: 1, HandlerPc: 5, CatchType: 1,
				}},
			},
			MType: 'J',
		})
		caught := adThrowable(className, nil, false)
		push(fr, frames.SetOpRef(caught))
		fs := frames.CreateFrameStack()
		fs.PushFront(fr)
		fr.FrameStack = fs
		if got := doAthrow(fr, 0); got != 0 || fr.PC != 5 || fr.TOS != 0 || fr.OpStack[0].Ref != caught {
			t.Fatalf("caught ATHROW state: ret=%d PC=%d TOS=%d exception=%p", got, fr.PC, fr.TOS, fr.OpStack[0].Ref)
		}
	})
}

func TestBc_AthrowUncaughtFormattingPaths(t *testing.T) {
	for _, tc := range []struct {
		name      string
		detail    func() any
		include   bool
		want      string
		thread    int
		strictJDK bool
	}{
		{name: "JavaByte slice", detail: func() any { return []types.JavaByte{'b', 'y', 't', 'e', 's'} }, include: true, want: ": bytes", thread: 1},
		{name: "string object byte slice", detail: func() any {
			o := object.MakeEmptyObject()
			o.FieldTable["value"] = object.Field{Ftype: types.JavaByteArray, Fvalue: []byte("text")}
			return o
		}, include: true, want: ": text", thread: 1},
		{name: "string object JavaByte slice", detail: func() any {
			o := object.MakeEmptyObject()
			o.FieldTable["value"] = object.Field{Ftype: types.JavaByteArray, Fvalue: []types.JavaByte{'j', 'b'}}
			return o
		}, include: true, want: ": jb", thread: 1},
		{name: "string pool index", detail: func() any {
			s := "pool text"
			o := object.MakeEmptyObject()
			o.FieldTable["value"] = object.Field{Ftype: types.GolangString, Fvalue: stringPool.GetStringIndex(&s)}
			return o
		}, include: true, want: ": pool text", thread: 1},
		{name: "missing string value", detail: func() any { return object.MakeEmptyObject() }, include: true, want: ": <default value> <missing>", thread: 1},
		{name: "other string value", detail: func() any {
			o := object.MakeEmptyObject()
			o.FieldTable["value"] = object.Field{Ftype: types.JavaByteArray, Fvalue: int64(17)}
			return o
		}, include: true, want: ": <default value> 17", thread: 1},
		{name: "other detail value", detail: func() any { return int64(9) }, include: true, want: ": objectRef.FieldTable[\"detailMessage\"] is object.Null", thread: 2},
		{name: "nil detail value", detail: func() any { return nil }, include: true, want: "Exception in thread \"main\" java.lang.IllegalStateException", thread: 1},
		{name: "null detail value", detail: func() any { return object.Null }, include: true, want: "Exception in thread \"main\" java.lang.IllegalStateException", thread: 1},
		{name: "absent detail field", include: false, want: "Exception in thread \"main\" java.lang.IllegalStateException", thread: 1},
		{name: "strict jdk suppresses Jacobin frames", detail: func() any { return []types.JavaByte{'x'} }, include: true, want: ": x", thread: 2, strictJDK: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			adInitRuntime(t)
			globals.GetGlobalRef().StrictJDK = tc.strictJDK
			fr := adNewFrame(opcodes.ATHROW)
			fr.ClName = "test/ad/AthrowMarker"
			fr.Thread = tc.thread
			adRegisterMethod(fr, nil)
			filtered := []*object.Object{
				adSTE("java/lang/Throwable", "filtered", "Throwable.java", "1"),
				adSTE("java/lang/Error", "filtered", "Error.java", "2"),
				adSTE("java/lang/AssertionError", "filtered", "Assertion.java", "3"),
				adSTE("test/ad/Hidden", "<init>", "Hidden.java", "4"),
			}
			filtered = append(filtered,
				adSTE("test/ad/Shown", "withLine", "Shown.java", "41"),
				adSTE("test/ad/Shown", "withoutLine", "Shown.java", ""),
			)
			var detail any
			if tc.detail != nil {
				detail = tc.detail()
			}
			ex := adThrowable("java/lang/IllegalStateException", detail, tc.include, filtered...)
			push(fr, frames.SetOpRef(ex))
			fs := frames.CreateFrameStack()
			fs.PushFront(fr)
			fr.FrameStack = fs
			out := adCaptureStderr(t, func() { doAthrow(fr, 0) })
			if !strings.Contains(out, tc.want) {
				t.Fatalf("ATHROW output missing %q:\n%s", tc.want, out)
			}
			if !strings.Contains(out, "test.ad.Shown.withLine(Shown.java:41)") || !strings.Contains(out, "test.ad.Shown.withoutLine(Shown.java)") {
				t.Fatalf("ATHROW did not print both visible STE forms:\n%s", out)
			}
			for _, hidden := range []string{"java.lang.Throwable.filtered", "java.lang.Error.filtered", "java.lang.AssertionError.filtered", "test.ad.Hidden.<init>"} {
				if strings.Contains(out, hidden) {
					t.Errorf("ATHROW printed filtered frame %q:\n%s", hidden, out)
				}
			}
			if tc.thread == 1 && !strings.Contains(out, "Exception in thread \"main\"") {
				t.Errorf("main-thread exception header missing:\n%s", out)
			}
			if tc.thread != 1 && !strings.Contains(out, "Exception in thread 2 ") {
				t.Errorf("numbered-thread exception header missing:\n%s", out)
			}
			vmFrame := "test/ad/AthrowMarker.run"
			if !tc.strictJDK && !strings.Contains(out, vmFrame) {
				t.Errorf("non-strict ATHROW did not include Jacobin frame data:\n%s", out)
			}
			if tc.strictJDK && strings.Contains(out, vmFrame) {
				t.Errorf("strict ATHROW included Jacobin frame data:\n%s", out)
			}
		})
	}
}

func TestBc_DoubleConstantsAndConversions(t *testing.T) {
	globals.InitGlobals("test")
	for _, tc := range []struct {
		name string
		op   byte
		want float64
	}{
		{name: "DCONST_0", op: opcodes.DCONST_0, want: 0},
		{name: "DCONST_1", op: opcodes.DCONST_1, want: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := adNewFrame(tc.op)
			adRunFrame(fr)
			if fr.TOS != 0 || fr.OpStack[0].Flt != tc.want || fr.OpStack[0].Cat != frames.OpDouble {
				t.Fatalf("%s operand = %#v", tc.name, fr.OpStack[0])
			}
		})
	}

	for _, tc := range []struct {
		name  string
		value float64
		want  float64
	}{
		{name: "positive precision", value: 1.0 / 3.0, want: float64(float32(1.0 / 3.0))},
		{name: "negative", value: -7.125, want: -7.125},
	} {
		t.Run("D2F "+tc.name, func(t *testing.T) {
			fr := adNewFrame(opcodes.D2F)
			push(fr, frames.SetOpDouble(tc.value))
			adRunFrame(fr)
			if fr.OpStack[0].Cat != frames.OpFloat || fr.OpStack[0].Flt != tc.want {
				t.Fatalf("D2F = %#v, want float %v", fr.OpStack[0], tc.want)
			}
		})
	}

	for _, tc := range []struct {
		name  string
		value float64
		want  int64
	}{
		{name: "NaN", value: math.NaN(), want: 0},
		{name: "positive infinity", value: math.Inf(1), want: math.MaxInt32},
		{name: "negative infinity", value: math.Inf(-1), want: math.MinInt32},
		{name: "positive truncation", value: 2.9, want: 2},
		{name: "negative truncation", value: -2.9, want: -2},
	} {
		t.Run("D2I "+tc.name, func(t *testing.T) {
			fr := adNewFrame(opcodes.D2I)
			push(fr, frames.SetOpDouble(tc.value))
			adRunFrame(fr)
			if fr.OpStack[0].Int != tc.want || fr.OpStack[0].Cat != frames.OpInt {
				t.Fatalf("D2I = %#v, want int %d", fr.OpStack[0], tc.want)
			}
		})
	}

	for _, tc := range []struct {
		name  string
		value float64
		want  int64
	}{
		{name: "NaN", value: math.NaN(), want: 0},
		{name: "positive infinity", value: math.Inf(1), want: math.MaxInt64},
		{name: "negative infinity", value: math.Inf(-1), want: math.MinInt64},
		{name: "positive truncation", value: 2.9, want: 2},
		{name: "negative truncation", value: -2.9, want: -2},
	} {
		t.Run("D2L "+tc.name, func(t *testing.T) {
			fr := adNewFrame(opcodes.D2L)
			push(fr, frames.SetOpDouble(tc.value))
			adRunFrame(fr)
			if fr.OpStack[0].Int != tc.want || fr.OpStack[0].Cat != frames.OpLong {
				t.Fatalf("D2L = %#v, want long %d", fr.OpStack[0], tc.want)
			}
		})
	}
}

func TestBc_DoubleArithmetic(t *testing.T) {
	for _, tc := range []struct {
		name string
		op   byte
		lhs  float64
		rhs  float64
		want float64
	}{
		{name: "DADD", op: opcodes.DADD, lhs: 15.3, rhs: 22.1, want: 37.4},
		{name: "DSUB", op: opcodes.DSUB, lhs: 15.3, rhs: 22.1, want: -6.8},
		{name: "DMUL", op: opcodes.DMUL, lhs: -4, rhs: 2.5, want: -10},
		{name: "DDIV", op: opcodes.DDIV, lhs: 9, rhs: 3, want: 3},
		{name: "DREM", op: opcodes.DREM, lhs: 23.5, rhs: 3.3, want: math.Mod(23.5, 3.3)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := adNewFrame(tc.op)
			push(fr, frames.SetOpDouble(tc.lhs))
			push(fr, frames.SetOpDouble(tc.rhs))
			adRunFrame(fr)
			if fr.TOS != 0 || fr.OpStack[0].Cat != frames.OpDouble || math.Abs(fr.OpStack[0].Flt-tc.want) > 1e-12 {
				t.Fatalf("%s result = %#v, want %v", tc.name, fr.OpStack[0], tc.want)
			}
		})
	}

	for _, tc := range []struct {
		name string
		lhs  float64
		rhs  float64
		want float64
	}{
		{name: "nonzero divided by positive zero", lhs: 1, rhs: 0, want: math.Inf(1)},
		{name: "zero divided by zero", lhs: 0, rhs: 0, want: math.NaN()},
	} {
		t.Run("DDIV "+tc.name, func(t *testing.T) {
			fr := adNewFrame(opcodes.DDIV)
			push(fr, frames.SetOpDouble(tc.lhs))
			push(fr, frames.SetOpDouble(tc.rhs))
			adRunFrame(fr)
			got := fr.OpStack[0].Flt
			if math.IsNaN(tc.want) && !math.IsNaN(got) || math.IsInf(tc.want, 1) && !math.IsInf(got, 1) {
				t.Fatalf("DDIV result = %v, want %v", got, tc.want)
			}
		})
	}

	for _, tc := range []struct {
		name  string
		value float64
		want  float64
	}{
		{name: "positive", value: 3.25, want: -3.25},
		{name: "positive infinity", value: math.Inf(1), want: math.Inf(-1)},
		{name: "NaN", value: math.NaN(), want: math.NaN()},
	} {
		t.Run("DNEG "+tc.name, func(t *testing.T) {
			fr := adNewFrame(opcodes.DNEG)
			push(fr, frames.SetOpDouble(tc.value))
			adRunFrame(fr)
			got := fr.OpStack[0].Flt
			if math.IsNaN(tc.want) && !math.IsNaN(got) || !math.IsNaN(tc.want) && got != tc.want {
				t.Fatalf("DNEG result = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestBc_DoubleComparisons(t *testing.T) {
	for _, tc := range []struct {
		name    string
		lhs     float64
		rhs     float64
		cmpl    int64
		cmpg    int64
		cmplCat byte
	}{
		{name: "NaN", lhs: math.NaN(), rhs: 1, cmpl: -1, cmpg: 1, cmplCat: frames.OpLong},
		{name: "greater", lhs: 2, rhs: 1, cmpl: 1, cmpg: 1, cmplCat: frames.OpInt},
		{name: "less", lhs: 1, rhs: 2, cmpl: -1, cmpg: -1, cmplCat: frames.OpInt},
		{name: "equal", lhs: 1, rhs: 1, cmpl: 0, cmpg: 0, cmplCat: frames.OpInt},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, op := range []struct {
				name string
				code byte
				want int64
			}{
				{name: "DCMPL", code: opcodes.DCMPL, want: tc.cmpl},
				{name: "DCMPG", code: opcodes.DCMPG, want: tc.cmpg},
			} {
				fr := adNewFrame(op.code)
				push(fr, frames.SetOpDouble(tc.lhs))
				push(fr, frames.SetOpDouble(tc.rhs))
				adRunFrame(fr)
				wantCat := frames.OpInt
				if op.code == opcodes.DCMPL {
					wantCat = tc.cmplCat
				}
				if fr.TOS != 0 || fr.OpStack[0].Int != op.want || fr.OpStack[0].Cat != wantCat {
					t.Errorf("%s result = %#v, want %d/%c", op.name, fr.OpStack[0], op.want, wantCat)
				}
			}
		})
	}
}

func TestBc_DupFamilyStackOrders(t *testing.T) {
	for _, tc := range []struct {
		name string
		op   byte
		in   []frames.Operand
		want []frames.Operand
	}{
		{name: "DUP", op: opcodes.DUP, in: []frames.Operand{frames.SetOpInt(1)}, want: []frames.Operand{frames.SetOpInt(1), frames.SetOpInt(1)}},
		{name: "DUP_X1", op: opcodes.DUP_X1, in: []frames.Operand{frames.SetOpInt(1), frames.SetOpLong(2)}, want: []frames.Operand{frames.SetOpLong(2), frames.SetOpInt(1), frames.SetOpLong(2)}},
		{name: "DUP_X2", op: opcodes.DUP_X2, in: []frames.Operand{frames.SetOpInt(1), frames.SetOpLong(2), frames.SetOpDouble(3)}, want: []frames.Operand{frames.SetOpDouble(3), frames.SetOpInt(1), frames.SetOpLong(2), frames.SetOpDouble(3)}},
		{name: "DUP2", op: opcodes.DUP2, in: []frames.Operand{frames.SetOpInt(1), frames.SetOpLong(2)}, want: []frames.Operand{frames.SetOpInt(1), frames.SetOpLong(2), frames.SetOpInt(1), frames.SetOpLong(2)}},
		{name: "DUP2_X1", op: opcodes.DUP2_X1, in: []frames.Operand{frames.SetOpInt(1), frames.SetOpLong(2), frames.SetOpDouble(3)}, want: []frames.Operand{frames.SetOpLong(2), frames.SetOpDouble(3), frames.SetOpInt(1), frames.SetOpLong(2), frames.SetOpDouble(3)}},
		{name: "DUP2_X2", op: opcodes.DUP2_X2, in: []frames.Operand{frames.SetOpInt(1), frames.SetOpLong(2), frames.SetOpDouble(3), frames.SetOpRef(object.MakeEmptyObject())}, want: nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fr := adNewFrame(tc.op)
			for _, item := range tc.in {
				push(fr, item)
			}
			if tc.name == "DUP2_X2" {
				ref := tc.in[3]
				tc.want = []frames.Operand{frames.SetOpDouble(3), ref, frames.SetOpInt(1), frames.SetOpLong(2), frames.SetOpDouble(3), ref}
			}
			adRunFrame(fr)
			adAssertStack(t, fr, tc.want)
		})
	}
}
