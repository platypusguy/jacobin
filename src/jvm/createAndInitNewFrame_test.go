/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)
 */

package jvm

import (
	"jacobin/src/classloader"
	"jacobin/src/frames"
	"jacobin/src/globals"
	"jacobin/src/object"
	"strings"
	"testing"
)

func newTestCallerFrame(stackSize, thread, pc int) *frames.Frame {
	fr := frames.CreateFrame(stackSize)
	fr.Thread = thread
	fr.FrameStack = frames.CreateFrameStack()
	fr.PC = pc
	return fr
}

func TestCreateAndInitNewFrame_RejectsJDKClasses(t *testing.T) {
	globals.InitGlobals("test")
	classloader.InitMethodArea()

	jdkClasses := []string{
		"java/lang/String",
		"javax/crypto/Cipher",
		"sun/misc/Unsafe",
		"jdk/internal/misc/Unsafe",
		"com/sun/net/httpserver/HttpServer",
		"org/w3c/dom/Document",
	}

	for _, cls := range jdkClasses {
		t.Run(cls, func(t *testing.T) {
			jme := buildJmEntry(0, 4, 2)
			curFr := newTestCallerFrame(4, 1, 42)
			push(curFr, frames.SetOpInt64(99))
			origTOS := curFr.TOS

			newFr, err := createAndInitNewFrame(cls, "foo", "(I)V", jme, false, curFr)
			if err == nil {
				t.Fatalf("expected error for JDK class %s, got nil", cls)
			}
			if newFr != nil {
				t.Errorf("expected nil frame on error, got %+v", newFr)
			}
			if !strings.Contains(err.Error(), "JDK library function was requested") {
				t.Errorf("unexpected error message: %v", err)
			}
			if !strings.Contains(err.Error(), "PC: 42") {
				t.Errorf("expected caller PC 42 in error message, got: %v", err)
			}
			if curFr.TOS != origTOS {
				t.Errorf("expected caller TOS to remain %d, got %d", origTOS, curFr.TOS)
			}
		})
	}
}

func TestCreateAndInitNewFrame_AllowsUserAndThirdPartyClasses(t *testing.T) {
	globals.InitGlobals("test")
	classloader.InitMethodArea()

	allowedClasses := []string{
		"com/example/MyClass",
		"org/apache/commons/MathUtil",
		"javax/servlet/http/HttpServlet",
		"MyDefaultPkgClass",
	}

	for _, cls := range allowedClasses {
		t.Run(cls, func(t *testing.T) {
			jme := buildJmEntry(0, 2, 1)
			curFr := newTestCallerFrame(4, 1, 7)

			newFr, err := createAndInitNewFrame(cls, "run", "()V", jme, false, curFr)
			if err != nil {
				t.Fatalf("expected class %s to be allowed, got error: %v", cls, err)
			}
			if newFr == nil {
				t.Fatalf("expected non-nil frame for %s", cls)
			}
		})
	}
}

func TestCreateAndInitNewFrame_FrameFieldsAndZeroCopyBytecode(t *testing.T) {
	globals.InitGlobals("test")
	classloader.InitMethodArea()

	code := []byte{0x03, 0x3c, 0xb1}
	cp := &classloader.CPool{}
	jme := &classloader.JmEntry{
		AccessFlags: classloader.ACC_PUBLIC,
		MaxStack:    5,
		MaxLocals:   4,
		Code:        code,
		Cp:          cp,
	}

	curFr := newTestCallerFrame(4, 7, 19)
	newFr, err := createAndInitNewFrame("com/example/App", "compute", "()V", jme, false, curFr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if newFr.Ftype != 'J' {
		t.Errorf("expected Ftype 'J', got %q", newFr.Ftype)
	}
	if newFr.TOS != -1 {
		t.Errorf("expected TOS -1, got %d", newFr.TOS)
	}
	if newFr.Thread != 7 {
		t.Errorf("expected Thread 7, got %d", newFr.Thread)
	}
	if newFr.FrameStack != curFr.FrameStack {
		t.Errorf("expected FrameStack pointer to match caller")
	}
	if newFr.CP != cp {
		t.Errorf("expected CP pointer to match jme.Cp")
	}
	if newFr.AccessFlags != classloader.ACC_PUBLIC {
		t.Errorf("expected AccessFlags %d, got %d", classloader.ACC_PUBLIC, newFr.AccessFlags)
	}
	if len(newFr.OpStack) != 5 {
		t.Errorf("expected OpStack len 5, got %d", len(newFr.OpStack))
	}
	if len(newFr.Locals) != 4 {
		t.Errorf("expected Locals len 4 (MaxLocals), got %d", len(newFr.Locals))
	}
	if len(newFr.Meth) != len(code) || &newFr.Meth[0] != &code[0] {
		t.Errorf("expected newFr.Meth to share backing slice with jme.Code without copying")
	}

	// Verify MaxStack < 1 defaults OpStack size to 2.
	jmeMinStack := buildJmEntry(0, 0, 0)
	newFr2, err := createAndInitNewFrame("com/example/App", "noop", "()V", jmeMinStack, false, curFr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(newFr2.OpStack) != 2 {
		t.Errorf("expected default OpStack len 2 when MaxStack==0, got %d", len(newFr2.OpStack))
	}
}

func TestCreateAndInitNewFrame_InstanceMethodWithParamsPreservesThis(t *testing.T) {
	globals.InitGlobals("test")
	classloader.InitMethodArea()

	className := "com/example/Widget"
	thisObj := object.MakeEmptyObjectWithClassName(&className)

	jme := buildJmEntry(0, 4, 6)
	curFr := newTestCallerFrame(8, 1, 12)
	// Push a sentinel value below the call arguments to verify it is untouched.
	push(curFr, frames.SetOpInt64(777))
	push(curFr, frames.SetOpRef(thisObj))
	push(curFr, frames.SetOpInt64(11))
	push(curFr, frames.SetOpInt64(22))

	newFr, err := createAndInitNewFrame(className, "add", "(II)I", jme, true, curFr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(newFr.Locals) != 6 {
		t.Fatalf("expected Locals len 6 (MaxLocals), got %d", len(newFr.Locals))
	}
	if frames.GetOpRef(newFr.Locals[0]) != thisObj {
		t.Errorf("expected Locals[0] to be thisObj")
	}
	if frames.GetOpInt(newFr.Locals[1]) != 11 {
		t.Errorf("expected Locals[1]==11, got %d", frames.GetOpInt(newFr.Locals[1]))
	}
	if frames.GetOpInt(newFr.Locals[2]) != 22 {
		t.Errorf("expected Locals[2]==22, got %d", frames.GetOpInt(newFr.Locals[2]))
	}
	if curFr.TOS != 0 || frames.GetOpInt(curFr.OpStack[0]) != 777 {
		t.Errorf("expected sentinel 777 to remain at caller TOS 0, got TOS=%d val=%v", curFr.TOS, curFr.OpStack[0])
	}
}

func TestCreateAndInitNewFrame_MixedTypesWideSlotsAndArrays(t *testing.T) {
	globals.InitGlobals("test")
	classloader.InitMethodArea()

	className := "com/example/Mixed"
	thisObj := object.MakeEmptyObjectWithClassName(&className)
	strObj := object.StringObjectFromGoString("hello")
	multiArrObj := object.MakeEmptyObject()

	// Descriptor: (I D J Ljava/lang/String; [D [[Ljava/lang/Object; B C F S Z)V
	// Expected local slots:
	//   0: this
	//   1: I
	//   2: D (3 empty)
	//   4: J (5 empty)
	//   6: String
	//   7: [D (null 1D array, 1 slot!)
	//   8: [[Ljava/lang/Object; (1 slot)
	//   9: B
	//  10: C
	//  11: F
	//  12: S
	//  13: Z
	// Total required slots = 14
	desc := "(IDJLjava/lang/String;[D[[Ljava/lang/Object;BCFSZ)V"
	jme := buildJmEntry(0, 4, 0) // undersized MaxLocals=0 should grow to 14

	curFr := newTestCallerFrame(16, 1, 55)
	push(curFr, frames.SetOpRef(thisObj))
	push(curFr, frames.SetOpInt64(101))
	push(curFr, frames.SetOpFloat64(3.25))
	push(curFr, frames.SetOpInt64(9000000000))
	push(curFr, frames.SetOpRef(strObj))
	push(curFr, frames.SetOpRef(object.Null)) // null 1D array
	push(curFr, frames.SetOpRef(multiArrObj))
	push(curFr, frames.SetOpInt64(7))
	push(curFr, frames.SetOpInt64('A'))
	push(curFr, frames.SetOpFloat64(1.5))
	push(curFr, frames.SetOpInt64(32000))
	push(curFr, frames.SetOpInt64(1))

	newFr, err := createAndInitNewFrame(className, "mixed", desc, jme, true, curFr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(newFr.Locals) != 14 {
		t.Fatalf("expected 14 locals, got %d", len(newFr.Locals))
	}
	if curFr.TOS != -1 {
		t.Errorf("expected caller stack empty (TOS=-1), got %d", curFr.TOS)
	}
	if frames.GetOpRef(newFr.Locals[0]) != thisObj {
		t.Errorf("slot 0: expected thisObj")
	}
	if frames.GetOpInt(newFr.Locals[1]) != 101 {
		t.Errorf("slot 1 (I): expected 101, got %d", frames.GetOpInt(newFr.Locals[1]))
	}
	if frames.GetOpDouble(newFr.Locals[2]) != 3.25 {
		t.Errorf("slot 2 (D): expected 3.25, got %v", frames.GetOpDouble(newFr.Locals[2]))
	}
	if newFr.Locals[3] != frames.SetOpEmpty() {
		t.Errorf("slot 3 (D dummy): expected empty operand, got %+v", newFr.Locals[3])
	}
	if frames.GetOpLong(newFr.Locals[4]) != 9000000000 {
		t.Errorf("slot 4 (J): expected 9000000000, got %d", frames.GetOpLong(newFr.Locals[4]))
	}
	if newFr.Locals[5] != frames.SetOpEmpty() {
		t.Errorf("slot 5 (J dummy): expected empty operand, got %+v", newFr.Locals[5])
	}
	if frames.GetOpRef(newFr.Locals[6]) != strObj {
		t.Errorf("slot 6 (String): expected strObj")
	}
	if !object.IsNull(frames.GetOpRef(newFr.Locals[7])) {
		t.Errorf("slot 7 ([D null): expected object.Null")
	}
	if frames.GetOpRef(newFr.Locals[8]) != multiArrObj {
		t.Errorf("slot 8 ([[Object): expected multiArrObj")
	}
	if frames.GetOpInt(newFr.Locals[9]) != 7 {
		t.Errorf("slot 9 (B): expected 7, got %d", frames.GetOpInt(newFr.Locals[9]))
	}
	if frames.GetOpInt(newFr.Locals[10]) != 'A' {
		t.Errorf("slot 10 (C): expected 'A', got %d", frames.GetOpInt(newFr.Locals[10]))
	}
	if frames.GetOpFloat(newFr.Locals[11]) != 1.5 {
		t.Errorf("slot 11 (F): expected 1.5, got %v", frames.GetOpFloat(newFr.Locals[11]))
	}
	if frames.GetOpInt(newFr.Locals[12]) != 32000 {
		t.Errorf("slot 12 (S): expected 32000, got %d", frames.GetOpInt(newFr.Locals[12]))
	}
	if frames.GetOpInt(newFr.Locals[13]) != 1 {
		t.Errorf("slot 13 (Z): expected 1, got %d", frames.GetOpInt(newFr.Locals[13]))
	}
}

func TestCreateAndInitNewFrame_StaticWideParamsWithUndersizedMaxLocals(t *testing.T) {
	globals.InitGlobals("test")
	classloader.InitMethodArea()

	jme := buildJmEntry(0, 4, 0) // MaxLocals=0, but (JJ)V needs 4 local slots
	curFr := newTestCallerFrame(4, 1, 10)
	push(curFr, frames.SetOpInt64(1000))
	push(curFr, frames.SetOpInt64(2000))

	newFr, err := createAndInitNewFrame("com/example/Math", "addLongs", "(JJ)J", jme, false, curFr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(newFr.Locals) != 4 {
		t.Fatalf("expected 4 locals for (JJ)J, got %d", len(newFr.Locals))
	}
	if frames.GetOpInt(newFr.Locals[0]) != 1000 || frames.GetOpInt(newFr.Locals[2]) != 2000 {
		t.Errorf("unexpected local values: [0]=%d [2]=%d", frames.GetOpInt(newFr.Locals[0]), frames.GetOpInt(newFr.Locals[2]))
	}
	if newFr.Locals[1] != frames.SetOpEmpty() || newFr.Locals[3] != frames.SetOpEmpty() {
		t.Errorf("expected dummy slots [1] and [3] to be empty")
	}
}

func TestCreateAndInitNewFrame_NullReceiverDoesNotMutateCallerStack(t *testing.T) {
	globals.InitGlobals("test")
	classloader.InitMethodArea()

	for _, flags := range []int{0, classloader.ACC_SYNCHRONIZED} {
		jme := buildJmEntry(flags, 4, 2)
		curFr := newTestCallerFrame(4, 1, 33)
		push(curFr, frames.SetOpRef(object.Null))
		push(curFr, frames.SetOpInt64(5))
		origTOS := curFr.TOS

		newFr, err := createAndInitNewFrame("com/example/NullTest", "bar", "(I)V", jme, true, curFr)
		if err == nil {
			t.Fatalf("expected error for null receiver (flags=%d), got nil", flags)
		}
		if newFr != nil {
			t.Errorf("expected nil frame on null receiver")
		}
		if !strings.Contains(err.Error(), "null object reference") {
			t.Errorf("unexpected error message: %v", err)
		}
		if !strings.Contains(err.Error(), "PC: 33") {
			t.Errorf("expected caller PC 33 in error message, got: %v", err)
		}
		if curFr.TOS != origTOS {
			t.Errorf("expected caller TOS to remain %d, got %d", origTOS, curFr.TOS)
		}
	}
}

func TestCreateAndInitNewFrame_CallerStackUnderflow(t *testing.T) {
	globals.InitGlobals("test")
	classloader.InitMethodArea()

	tests := []struct {
		name             string
		desc             string
		includeObjectRef bool
		pushCount        int
	}{
		{"static missing one arg", "(II)V", false, 1},
		{"instance empty stack", "()V", true, 0},
		{"instance missing arg", "(I)V", true, 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			jme := buildJmEntry(0, 4, 2)
			curFr := newTestCallerFrame(4, 1, 88)
			for i := 0; i < tc.pushCount; i++ {
				push(curFr, frames.SetOpInt64(int64(i)))
			}
			origTOS := curFr.TOS

			newFr, err := createAndInitNewFrame("com/example/Underflow", "m", tc.desc, jme, tc.includeObjectRef, curFr)
			if err == nil {
				t.Fatalf("expected underflow error, got nil")
			}
			if newFr != nil {
				t.Errorf("expected nil frame on underflow")
			}
			if !strings.Contains(err.Error(), "caller TOS < count of required stack items") {
				t.Errorf("unexpected error message: %v", err)
			}
			if curFr.TOS != origTOS {
				t.Errorf("expected caller TOS to remain %d, got %d", origTOS, curFr.TOS)
			}
		})
	}
}

func TestCreateAndInitNewFrame_MalformedDescriptors(t *testing.T) {
	globals.InitGlobals("test")
	classloader.InitMethodArea()

	badDescriptors := []string{
		"",
		"V",
		"(I",
		"(V)V",
		"(L;)V",
		"(Ljava/lang/String)V",
		"([)V",
		"([V)V",
		"([L;)V",
		"([Ljava/lang/String)V",
		"(X)V",
	}

	for _, desc := range badDescriptors {
		t.Run("desc_"+desc, func(t *testing.T) {
			jme := buildJmEntry(0, 4, 2)
			curFr := newTestCallerFrame(4, 1, 21)
			push(curFr, frames.SetOpInt64(1))
			origTOS := curFr.TOS

			newFr, err := createAndInitNewFrame("com/example/BadDesc", "m", desc, jme, false, curFr)
			if err == nil {
				t.Fatalf("expected error for malformed descriptor %q, got nil", desc)
			}
			if newFr != nil {
				t.Errorf("expected nil frame for malformed descriptor %q", desc)
			}
			if !strings.Contains(err.Error(), "PC: 21") {
				t.Errorf("expected caller PC 21 in error message, got: %v", err)
			}
			if curFr.TOS != origTOS {
				t.Errorf("expected caller TOS to remain %d, got %d", origTOS, curFr.TOS)
			}
		})
	}
}

func TestCreateAndInitNewFrame_StaticSynchronizedErrorPaths(t *testing.T) {
	globals.InitGlobals("test")
	classloader.InitMethodArea()

	// 1. Class not in method area (cl == nil).
	t.Run("missing class in method area", func(t *testing.T) {
		jme := buildJmEntry(classloader.ACC_SYNCHRONIZED, 2, 1)
		curFr := newTestCallerFrame(4, 3, 64)
		push(curFr, frames.SetOpInt64(123))
		origTOS := curFr.TOS

		newFr, err := createAndInitNewFrame("com/example/MissingSync", "syncStatic", "(I)V", jme, false, curFr)
		if err == nil {
			t.Fatalf("expected error when class is missing from MethArea")
		}
		if newFr != nil {
			t.Errorf("expected nil frame on error")
		}
		if !strings.Contains(err.Error(), "PC: 64") {
			t.Errorf("expected caller PC 64 in error message, got: %v", err)
		}
		if curFr.TOS != origTOS {
			t.Errorf("expected caller TOS to remain %d, got %d", origTOS, curFr.TOS)
		}
	})

	// 2. Class exists but cl.Data == nil.
	t.Run("nil cl.Data", func(t *testing.T) {
		cls := "com/example/NilDataSync"
		classloader.MethAreaInsert(cls, &classloader.Klass{Status: 'L', Loader: "bootstrap", Data: nil})

		jme := buildJmEntry(classloader.ACC_SYNCHRONIZED, 2, 1)
		curFr := newTestCallerFrame(4, 3, 65)
		push(curFr, frames.SetOpInt64(123))
		origTOS := curFr.TOS

		newFr, err := createAndInitNewFrame(cls, "syncStatic", "(I)V", jme, false, curFr)
		if err == nil {
			t.Fatalf("expected error when cl.Data is nil")
		}
		if newFr != nil {
			t.Errorf("expected nil frame on error")
		}
		if !strings.Contains(err.Error(), "cl.Data") {
			t.Errorf("unexpected error message: %v", err)
		}
		if curFr.TOS != origTOS {
			t.Errorf("expected caller TOS to remain %d, got %d", origTOS, curFr.TOS)
		}
	})

	// 3. Class exists with cl.Data.ClassObject == nil.
	t.Run("nil ClassObject", func(t *testing.T) {
		cls := "com/example/NilClassObjSync"
		classloader.MethAreaInsert(cls, &classloader.Klass{
			Status: 'L',
			Loader: "bootstrap",
			Data:   &classloader.ClData{Name: cls, ClassObject: nil},
		})

		frame := frames.CreateFrame(2)
		frame.ClName = cls
		frame.MethName = "syncStatic"
		frame.MethType = "()V"
		frame.AccessFlags = classloader.ACC_SYNCHRONIZED
		frame.Thread = 3

		err := CkSyncStaticMeth(frame)
		if err == nil {
			t.Fatalf("expected error when ClassObject is nil")
		}
		if frame.ObjSync != nil {
			t.Errorf("expected frame.ObjSync to remain nil when ClassObject is null")
		}
	})
}

func TestCreateAndInitNewFrame_InstanceSynchronizedWithParams(t *testing.T) {
	globals.InitGlobals("test")
	classloader.InitMethodArea()

	className := "com/example/SyncWithArgs"
	obj := object.MakeEmptyObjectWithClassName(&className)
	jme := buildJmEntry(classloader.ACC_SYNCHRONIZED, 4, 3)

	curFr := newTestCallerFrame(4, 5, 9)
	push(curFr, frames.SetOpRef(obj))
	push(curFr, frames.SetOpInt64(42))

	newFr, err := createAndInitNewFrame(className, "doWork", "(I)V", jme, true, curFr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer func() { _ = obj.ObjUnlock(5) }()

	if newFr.ObjSync != obj {
		t.Errorf("expected newFr.ObjSync to point to receiver obj")
	}
	if obj.GetMonitorOwner() != 5 {
		t.Errorf("expected receiver obj locked by thread 5, got owner=%d", obj.GetMonitorOwner())
	}
	if frames.GetOpRef(newFr.Locals[0]) != obj {
		t.Errorf("expected Locals[0] to be receiver obj")
	}
	if frames.GetOpInt(newFr.Locals[1]) != 42 {
		t.Errorf("expected Locals[1] to be 42, got %d", frames.GetOpInt(newFr.Locals[1]))
	}
}
