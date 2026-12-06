/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) Consult jacobin.org.
 */

package jvm

import (
	"bytes"
	"io"
	"jacobin/src/classloader"
	"jacobin/src/frames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/jacobinSrc"
	"jacobin/src/gfunction/javaIo"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/opcodes"
	"jacobin/src/stringPool"
	"jacobin/src/types"
	"os"
	"strings"
	"testing"
)

// This file contains unit tests for doInvokeVirtual.go (opcode 0xB6 INVOKEVIRTUAL).

// helper: build a minimal CP with a single MethodRef entry pointing at
// className.methodName.methodType, plus the surrounding ClassRef/NameAndType/UTF8 entries.
func buildInvokeVirtualCP(t *testing.T, className, methodName, methodType string) *classloader.CPool {
	CP := &classloader.CPool{}
	CP.CpIndex = make([]classloader.CpEntry, 10)
	CP.CpIndex[0] = classloader.CpEntry{Type: 0, Slot: 0}
	CP.CpIndex[1] = classloader.CpEntry{Type: classloader.MethodRef, Slot: 0}

	CP.MethodRefs = make([]classloader.MethodRefEntry, 1)
	CP.MethodRefs[0] = classloader.MethodRefEntry{ClassIndex: 2, NameAndType: 3}

	CP.CpIndex[2] = classloader.CpEntry{Type: classloader.ClassRef, Slot: 0}
	CP.ClassRefs = make([]uint32, 4)
	CP.ClassRefs[0] = stringPool.GetStringIndex(&className)

	CP.CpIndex[3] = classloader.CpEntry{Type: classloader.NameAndType, Slot: 0}
	CP.NameAndTypes = make([]classloader.NameAndTypeEntry, 4)
	CP.NameAndTypes[0] = classloader.NameAndTypeEntry{NameIndex: 4, DescIndex: 5}

	CP.CpIndex[4] = classloader.CpEntry{Type: classloader.UTF8, Slot: 0}
	CP.CpIndex[5] = classloader.CpEntry{Type: classloader.UTF8, Slot: 1}
	CP.Utf8Refs = make([]string, 4)
	CP.Utf8Refs[0] = methodName
	CP.Utf8Refs[1] = methodType

	err := classloader.ResolveCPmethRefs(CP)
	if err != nil {
		t.Fatal(err)
	}
	return CP
}

// INVOKEVIRTUAL: method not found anywhere -> NoSuchMethodError
// The class must have at least one interface entry so the code enters the
// interface-search block and ultimately throws NoSuchMethodError.
func TestDoInvokeVirtual_MethodNotFound(t *testing.T) {
	globals.InitGlobals("test")

	normalStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	err := classloader.Init()
	if err != nil {
		t.Fatalf("Failure to load classes: %s", err.Error())
	}

	// Register a class that has one (dummy) interface so the interface-search
	// block is entered and NoSuchMethodError is thrown when the method is absent.
	ifaceName := "jacobin/src/test/IFace"
	className := "jacobin/src/test/WithIface"
	clData := classloader.ClData{
		Name:            className,
		NameIndex:       stringPool.GetStringIndex(&className),
		SuperclassIndex: 0,
		Interfaces:      []uint16{uint16(stringPool.GetStringIndex(&ifaceName))},
		MethodTable:     make(map[string]*classloader.Method),
		CP:              classloader.CPool{},
	}
	k := classloader.Klass{
		Status: 'X',
		Loader: "bootstrap",
		Data:   &clData,
	}
	classloader.MethAreaInsert(className, &k)

	f := newFrame(opcodes.INVOKEVIRTUAL)
	f.Meth = append(f.Meth, 0x00, 0x01)

	CP := buildInvokeVirtualCP(t, className, "noSuchMethodAtAll", "()V")
	f.CP = CP

	recvObj := object.MakeEmptyObject()
	recvObj.KlassName = stringPool.GetStringIndex(&className)
	push(f, frames.SetOpRef(recvObj))

	fs := frames.CreateFrameStack()
	fs.PushFront(f)
	interpret(fs)

	_ = w.Close()
	msg, _ := io.ReadAll(r)
	os.Stderr = normalStderr

	errMsg := string(msg)
	if !strings.Contains(errMsg, "INVOKEVIRTUAL") {
		t.Errorf("Expected INVOKEVIRTUAL error for missing method, got: %s", errMsg)
	}
}

// INVOKEVIRTUAL: method is native -> UnsupportedOperationException
func TestDoInvokeVirtual_NativeMethod(t *testing.T) {
	globals.InitGlobals("test")

	normalStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	err := classloader.Init()
	if err != nil {
		t.Fatalf("Failure to load classes: %s", err.Error())
	}
	jacobinSrc.CheckTestGfunctionsLoaded()

	methName := "nativeVirtualMethod"
	methType := "()V"
	fqn := "jacobin/src/test/Object." + methName + methType
	classloader.AddEntry(&classloader.MTable, fqn, classloader.MTentry{
		MType: 'J',
		Meth: classloader.JmEntry{
			AccessFlags: classloader.ACC_NATIVE,
			Code:        []byte{opcodes.RETURN},
		},
	})

	f := newFrame(opcodes.INVOKEVIRTUAL)
	f.Meth = append(f.Meth, 0x00, 0x01)

	CP := buildInvokeVirtualCP(t, "jacobin/src/test/Object", methName, methType)
	f.CP = CP

	className := "jacobin/src/test/Object"
	recvObj := object.MakeEmptyObject()
	recvObj.KlassName = stringPool.GetStringIndex(&className)
	push(f, frames.SetOpRef(recvObj))

	fs := frames.CreateFrameStack()
	fs.PushFront(f)
	interpret(fs)

	_ = w.Close()
	msg, _ := io.ReadAll(r)
	os.Stderr = normalStderr

	errMsg := string(msg)
	if !strings.Contains(errMsg, "INVOKEVIRTUAL: Native method requested") {
		t.Errorf("Expected UnsupportedOperationException for native method, got: %s", errMsg)
	}
}

// INVOKEVIRTUAL: method has empty code (abstract) -> AbstractMethodError
func TestDoInvokeVirtual_AbstractMethod(t *testing.T) {
	globals.InitGlobals("test")

	normalStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	err := classloader.Init()
	if err != nil {
		t.Fatalf("Failure to load classes: %s", err.Error())
	}
	jacobinSrc.CheckTestGfunctionsLoaded()

	methName := "abstractVirtualMethod"
	methType := "()V"
	fqn := "jacobin/src/test/Object." + methName + methType
	classloader.AddEntry(&classloader.MTable, fqn, classloader.MTentry{
		MType: 'J',
		Meth: classloader.JmEntry{
			AccessFlags: 0,
			Code:        []byte{}, // empty code => abstract
		},
	})

	f := newFrame(opcodes.INVOKEVIRTUAL)
	f.Meth = append(f.Meth, 0x00, 0x01)

	CP := buildInvokeVirtualCP(t, "jacobin/src/test/Object", methName, methType)
	f.CP = CP

	className := "jacobin/src/test/Object"
	recvObj := object.MakeEmptyObject()
	recvObj.KlassName = stringPool.GetStringIndex(&className)
	push(f, frames.SetOpRef(recvObj))

	fs := frames.CreateFrameStack()
	fs.PushFront(f)
	interpret(fs)

	_ = w.Close()
	msg, _ := io.ReadAll(r)
	os.Stderr = normalStderr

	errMsg := string(msg)
	if !strings.Contains(errMsg, "INVOKEVIRTUAL: Empty code segment") {
		t.Errorf("Expected AbstractMethodError, got: %s", errMsg)
	}
}

// INVOKEVIRTUAL: successful dispatch of a J method -> new frame is pushed and runs,
// returning control to the caller frame without error.
func TestDoInvokeVirtual_SuccessfulJMethod(t *testing.T) {
	globals.InitGlobals("test")

	normalStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	err := classloader.Init()
	if err != nil {
		t.Fatalf("Failure to load classes: %s", err.Error())
	}
	jacobinSrc.CheckTestGfunctionsLoaded()

	methName := "simpleVirtualVoidMethod"
	methType := "()V"
	fqn := "jacobin/src/test/Object." + methName + methType
	classloader.AddEntry(&classloader.MTable, fqn, classloader.MTentry{
		MType: 'J',
		Meth: classloader.JmEntry{
			AccessFlags: 0,
			MaxStack:    2,
			MaxLocals:   1,
			Code:        []byte{opcodes.RETURN},
		},
	})

	f := newFrame(opcodes.INVOKEVIRTUAL)
	f.Meth = append(f.Meth, 0x00, 0x01)

	CP := buildInvokeVirtualCP(t, "jacobin/src/test/Object", methName, methType)
	f.CP = CP

	className := "jacobin/src/test/Object"
	recvObj := object.MakeEmptyObject()
	recvObj.KlassName = stringPool.GetStringIndex(&className)
	push(f, frames.SetOpRef(recvObj))

	fs := frames.CreateFrameStack()
	fs.PushFront(f)
	interpret(fs)

	_ = w.Close()
	msg, _ := io.ReadAll(r)
	os.Stderr = normalStderr

	errMsg := string(msg)
	if errMsg != "" {
		t.Errorf("Expected no error for successful J method invocation, got: %s", errMsg)
	}

	if f.TOS != -1 {
		t.Errorf("Expected op stack empty (TOS -1) after invocation, got: %d", f.TOS)
	}
}

// INVOKEVIRTUAL: successful dispatch of a G function
func TestDoInvokeVirtual_GFunction(t *testing.T) {
	globals.InitGlobals("test")

	normalStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	err := classloader.Init()
	if err != nil {
		t.Fatalf("Failure to load classes: %s", err.Error())
	}
	jacobinSrc.CheckTestGfunctionsLoaded()

	f := newFrame(opcodes.INVOKEVIRTUAL)
	f.Meth = append(f.Meth, 0x00, 0x01)

	// "test" is a G function registered by CheckTestGfunctionsLoaded
	CP := buildInvokeVirtualCP(t, "jacobin/src/test/Object", "test", "()Ljava/lang/Object;")
	f.CP = CP

	className := "jacobin/src/test/Object"
	recvObj := object.MakeEmptyObject()
	recvObj.KlassName = stringPool.GetStringIndex(&className)
	push(f, frames.SetOpRef(recvObj))

	fs := frames.CreateFrameStack()
	fs.PushFront(f)
	interpret(fs)

	_ = w.Close()
	msg, _ := io.ReadAll(r)
	os.Stderr = normalStderr

	errMsg := string(msg)
	if errMsg != "" {
		t.Errorf("Expected no error for G function invocation, got: %s", errMsg)
	}
}

func TestDoInvokeVirtual_PrintNullAndValues(t *testing.T) {
	globals.InitGlobals("test")
	className := "java/io/PrintStream"
	methodName := "println"
	for _, tc := range []struct {
		name       string
		descriptor string
		pushValue  func(*frames.Frame)
		print      func([]any) any
		want       string
	}{
		{"null object", "(Ljava/lang/Object;)V", func(fr *frames.Frame) { doAconstNull(fr, 0) }, javaIo.PrintlnObject, "null\n"},
		{"null string", "(Ljava/lang/String;)V", func(fr *frames.Frame) { doAconstNull(fr, 0) }, javaIo.PrintlnString, "null\n"},
		{"integer zero", "(I)V", func(fr *frames.Frame) { doIconst0(fr, 0) }, javaIo.PrintlnBIS, "0\n"},
		{"non-null object", "(Ljava/lang/Object;)V", func(fr *frames.Frame) { push(fr, frames.SetOpRef(object.StringObjectFromGoString("hello"))) }, javaIo.PrintlnObject, "hello\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			buf := new(bytes.Buffer)
			receiver := object.MakeEmptyObjectWithClassName(&className)
			receiver.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: buf}
			mt := classloader.MTentry{
				MethClass: stringPool.GetStringIndex(&className),
				MethName:  stringPool.GetStringIndex(&methodName),
				MethType:  stringPool.GetStringIndex(&tc.descriptor),
				MType:     'G',
				Meth:      ghelpers.GMeth{ParamSlots: 1, GFunction: tc.print},
			}
			fr := newFrame(opcodes.INVOKEVIRTUAL)
			fr.Meth = []byte{opcodes.INVOKEVIRTUAL, 0, 1}
			fs := frames.CreateFrameStack()
			fs.PushFront(fr)
			fr.FrameStack = fs
			push(fr, frames.SetOpRef(receiver))
			tc.pushValue(fr)
			if status := invokevirtualGfunction(fr, mt, className, methodName, tc.descriptor); status != 3 {
				t.Fatalf("invokevirtual status = %d, want 3", status)
			}
			if got := buf.String(); got != tc.want || fr.TOS != -1 {
				t.Fatalf("output = %q, TOS = %d, want %q and -1", got, fr.TOS, tc.want)
			}
		})
	}
}

func TestDoInvokeVirtual_ByteGFunctionToStaticJavaFrame(t *testing.T) {
	globals.InitGlobals("test")
	if err := classloader.Init(); err != nil {
		t.Fatalf("Failure to load classes: %s", err.Error())
	}

	staticClassName := "jacobin/src/test/ByteResult"
	staticMethodName := "consumeShort"
	staticMethodType := "(S)V"
	ensureInvokeStaticTestClass(staticClassName, map[string]*classloader.Method{
		staticMethodName + staticMethodType: {
			AccessFlags: classloader.ACC_PUBLIC | classloader.ACC_STATIC,
			CodeAttr: classloader.CodeAttrib{
				MaxLocals: 1,
				Code:      []byte{opcodes.RETURN},
			},
		},
	})

	byteClassName := "jacobin/src/test/ByteValue"
	byteMethodName := "byteValue"
	byteMethodType := "()B"
	byteValue := classloader.MTentry{
		MethClass: stringPool.GetStringIndex(&byteClassName),
		MethName:  stringPool.GetStringIndex(&byteMethodName),
		MethType:  stringPool.GetStringIndex(&byteMethodType),
		MType:     'G',
		Meth: ghelpers.GMeth{GFunction: func([]interface{}) interface{} {
			return int64(0x1FFFF)
		}},
	}

	fr := newFrame(opcodes.INVOKEVIRTUAL)
	fr.Meth = []byte{opcodes.INVOKEVIRTUAL, 0, 1}
	fr.CP = buildInvokeVirtualCP(t, byteClassName, byteMethodName, byteMethodType)
	receiver := object.MakeEmptyObject()
	receiver.KlassName = stringPool.GetStringIndex(&byteClassName)
	push(fr, frames.SetOpInt(42))
	push(fr, frames.SetOpRef(receiver))

	fs := frames.CreateFrameStack()
	fs.PushFront(fr)
	fr.FrameStack = fs

	if status := invokevirtualGfunction(fr, byteValue, byteClassName, byteMethodName, byteMethodType); status != 3 {
		t.Fatalf("byte-returning virtual G-function status = %d, want 3", status)
	}
	if fr.TOS != 1 || fr.OpStack[fr.TOS] != frames.SetOpByte(-1) {
		t.Fatalf("byte G-function result on caller stack = %#v (TOS %d), want preexisting 42 and signed byte -1", fr.OpStack[:fr.TOS+1], fr.TOS)
	}

	doI2s(fr, 0)
	if fr.TOS != 1 || fr.OpStack[fr.TOS] != frames.SetOpShort(-1) {
		t.Fatalf("i2s result on caller stack = %#v (TOS %d), want preexisting 42 and signed short -1", fr.OpStack[:fr.TOS+1], fr.TOS)
	}

	fr.Meth = []byte{opcodes.INVOKESTATIC, 0, 1}
	fr.PC = 0
	fr.CP = buildInvokeStaticCP(t, staticClassName, staticMethodName, staticMethodType, false)
	if status := doInvokeStatic(fr, 0); status != 0 {
		t.Fatalf("invokestatic status = %d, want 0", status)
	}
	if fr.TOS != 0 || fr.OpStack[fr.TOS] != frames.SetOpInt(42) {
		t.Fatalf("caller stack after argument transfer = %#v (TOS %d), want only preexisting int 42", fr.OpStack[:fr.TOS+1], fr.TOS)
	}
	staticFrame, ok := fs.Front().Value.(*frames.Frame)
	if !ok || staticFrame == fr {
		t.Fatalf("invokestatic did not push a Java frame: top frame is %T", fs.Front().Value)
	}
	if len(staticFrame.Locals) == 0 || staticFrame.Locals[0] != frames.SetOpShort(-1) {
		t.Fatalf("Java static frame local 0 = %#v, want signed short -1", staticFrame.Locals)
	}
}

// INVOKEVIRTUAL: cached method fast path (CachedMeth CP entry) -> succeeds without re-lookup
func TestDoInvokeVirtual_CachedMethFastPath(t *testing.T) {
	globals.InitGlobals("test")
	globals.CacheMeths = true

	normalStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	err := classloader.Init()
	if err != nil {
		t.Fatalf("Failure to load classes: %s", err.Error())
	}
	jacobinSrc.CheckTestGfunctionsLoaded()

	methName := "cachedVirtualMethod"
	methType := "()V"
	fqn := "jacobin/src/test/Object." + methName + methType
	classloader.AddEntry(&classloader.MTable, fqn, classloader.MTentry{
		MType: 'J',
		Meth: classloader.JmEntry{
			AccessFlags: 0,
			Code:        []byte{opcodes.RETURN},
		},
	})

	f := newFrame(opcodes.INVOKEVIRTUAL)
	f.Meth = append(f.Meth, 0x00, 0x01)

	CP := buildInvokeVirtualCP(t, "jacobin/src/test/Object", methName, methType)

	// Pre-populate the CachedMethods slot and mark CP.CpIndex[1] as CachedMeth,
	// simulating a previous resolution for this call site.
	className := "jacobin/src/test/Object"
	cachedEntry := classloader.MTentry{
		MType:     'J',
		Meth:      classloader.JmEntry{AccessFlags: 0, Code: []byte{opcodes.RETURN}},
		MethClass: stringPool.GetStringIndex(&className),
		MethName:  stringPool.GetStringIndex(&methName),
		MethType:  stringPool.GetStringIndex(&methType),
	}
	CP.CachedMethods = append(CP.CachedMethods, cachedEntry)
	CP.CpIndex[1] = classloader.CpEntry{Type: classloader.CachedMeth, Slot: uint16(len(CP.CachedMethods) - 1)}

	f.CP = CP

	recvObj2 := object.MakeEmptyObject()
	recvObj2.KlassName = stringPool.GetStringIndex(&className)
	push(f, frames.SetOpRef(recvObj2))

	fs := frames.CreateFrameStack()
	fs.PushFront(f)
	interpret(fs)

	_ = w.Close()
	msg, _ := io.ReadAll(r)
	os.Stderr = normalStderr

	errMsg := string(msg)
	if errMsg != "" {
		t.Errorf("Expected no error for cached-method fast path, got: %s", errMsg)
	}
}

// INVOKEVIRTUAL: null receiver (non-*object.Object on stack) -> NullPointerException
func TestDoInvokeVirtual_NullReceiver(t *testing.T) {
	globals.InitGlobals("test")

	normalStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	err := classloader.Init()
	if err != nil {
		t.Fatalf("Failure to load classes: %s", err.Error())
	}
	jacobinSrc.CheckTestGfunctionsLoaded()

	methName := "nullReceiverMethod"
	methType := "()V"
	fqn := "jacobin/src/test/Object." + methName + methType
	classloader.AddEntry(&classloader.MTable, fqn, classloader.MTentry{
		MType: 'J',
		Meth: classloader.JmEntry{
			AccessFlags: 0,
			Code:        []byte{opcodes.RETURN},
		},
	})

	f := newFrame(opcodes.INVOKEVIRTUAL)
	f.Meth = append(f.Meth, 0x00, 0x01)

	CP := buildInvokeVirtualCP(t, "jacobin/src/test/Object", methName, methType)
	f.CP = CP

	// Push nil instead of a valid *object.Object
	nullObj := object.Null
	push(f, frames.SetOpRef(nullObj))

	fs := frames.CreateFrameStack()
	fs.PushFront(f)
	interpret(fs)

	_ = w.Close()
	msg, _ := io.ReadAll(r)
	os.Stderr = normalStderr

	errMsg := string(msg)
	if !strings.Contains(errMsg, "INVOKEVIRTUAL") {
		t.Errorf("Expected NullPointerException for nil receiver, got: %s", errMsg)
	}
}

// INVOKEVIRTUAL: null receiver for a G function -> NullPointerException
func TestDoInvokeVirtual_NullGFunctionReceiver(t *testing.T) {
	globals.InitGlobals("test")

	normalStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	if err := classloader.Init(); err != nil {
		t.Fatalf("Failure to load classes: %s", err.Error())
	}
	jacobinSrc.CheckTestGfunctionsLoaded()

	f := newFrame(opcodes.INVOKEVIRTUAL)
	f.Meth = append(f.Meth, 0x00, 0x01)
	f.CP = buildInvokeVirtualCP(t, "jacobin/src/test/Object", "test", "()Ljava/lang/Object;")

	push(f, frames.SetOpRef(object.Null))

	fs := frames.CreateFrameStack()
	fs.PushFront(f)
	interpret(fs)

	_ = w.Close()
	msg, _ := io.ReadAll(r)
	os.Stderr = normalStderr

	errMsg := string(msg)
	if !strings.Contains(errMsg, "NullPointerException") || !strings.Contains(errMsg, "Stack reference object is nil") {
		t.Errorf("Expected NullPointerException for nil G-function receiver, got: %s", errMsg)
	}
}

// INVOKEVIRTUAL: method caching is triggered on first call (shouldCacheMeth path)
func TestDoInvokeVirtual_MethodCachingOnFirstCall(t *testing.T) {
	globals.InitGlobals("test")
	globals.CacheMeths = true

	normalStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	err := classloader.Init()
	if err != nil {
		t.Fatalf("Failure to load classes: %s", err.Error())
	}
	jacobinSrc.CheckTestGfunctionsLoaded()

	methName := "firstCallCacheMethod"
	methType := "()V"
	fqn := "jacobin/src/test/Object." + methName + methType
	classloader.AddEntry(&classloader.MTable, fqn, classloader.MTentry{
		MType: 'J',
		Meth: classloader.JmEntry{
			AccessFlags: 0,
			MaxStack:    2,
			MaxLocals:   1,
			Code:        []byte{opcodes.RETURN},
		},
	})

	f := newFrame(opcodes.INVOKEVIRTUAL)
	f.Meth = append(f.Meth, 0x00, 0x01)

	// CP entry is a plain MethodRef (not CachedMeth), so shouldCacheMeth will be set true
	CP := buildInvokeVirtualCP(t, "jacobin/src/test/Object", methName, methType)
	f.CP = CP

	className := "jacobin/src/test/Object"
	recvObj := object.MakeEmptyObject()
	recvObj.KlassName = stringPool.GetStringIndex(&className)
	push(f, frames.SetOpRef(recvObj))

	fs := frames.CreateFrameStack()
	fs.PushFront(f)
	interpret(fs)

	_ = w.Close()
	msg, _ := io.ReadAll(r)
	os.Stderr = normalStderr

	errMsg := string(msg)
	if errMsg != "" {
		t.Errorf("Expected no error on first-call caching path, got: %s", errMsg)
	}

	// After the call, the CP entry should have been rewritten to CachedMeth
	CP2 := f.CP.(*classloader.CPool)
	CP2.Mutex.RLock()
	entryType := CP2.CpIndex[1].Type
	CP2.Mutex.RUnlock()
	if entryType != classloader.CachedMeth {
		t.Errorf("Expected CP entry to be rewritten to CachedMeth after first call, got type: %d", entryType)
	}
}

// INVOKEVIRTUAL: dynamic dispatch to a more specific subclass G-function override
// must preserve MethName and MethType on mtEntry so RunGfunction wraps and pushes
// the return value onto the caller's operand stack (preventing underflow on the
// subsequent astore_3).
func TestDoInvokeVirtual_DynamicDispatchGFunctionOverride(t *testing.T) {
	globals.InitGlobals("test")

	if err := classloader.Init(); err != nil {
		t.Fatalf("Failure to load classes: %s", err.Error())
	}

	baseClass := "jacobin/src/test/DynBase"
	subClass := "jacobin/src/test/DynSub"
	methodName := "toString"
	methodType := "()Ljava/lang/String;"
	baseFQN := baseClass + "." + methodName + methodType
	subFQN := subClass + "." + methodName + methodType

	baseCalled := false
	subCalled := false

	classloader.AddEntry(&classloader.MTable, baseFQN, classloader.MTentry{
		MType: 'G',
		Meth: ghelpers.GMeth{
			ParamSlots: 0,
			GFunction: func(params []any) any {
				baseCalled = true
				return object.StringObjectFromGoString("base-toString")
			},
		},
	})

	ghelpers.MethodSignatures[subFQN] = ghelpers.GMeth{
		ParamSlots: 0,
		GFunction: func(params []any) any {
			subCalled = true
			return object.StringObjectFromGoString("sub-toString")
		},
	}
	defer delete(ghelpers.MethodSignatures, subFQN)

	normalStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	f := newFrame(opcodes.INVOKEVIRTUAL)
	f.Meth = []byte{
		opcodes.INVOKEVIRTUAL, 0x00, 0x01, // invoke DynBase.toString()Ljava/lang/String;
		opcodes.ASTORE_3, // store returned String into locals[3]
		opcodes.RETURN,
	}
	f.Locals = make([]frames.Operand, 4)
	f.CP = buildInvokeVirtualCP(t, baseClass, methodName, methodType)

	// Receiver has runtime class DynSub, which overrides toString() as a G-function.
	recvObj := object.MakeEmptyObjectWithClassName(&subClass)
	push(f, frames.SetOpRef(recvObj))

	fs := frames.CreateFrameStack()
	fs.PushFront(f)
	f.FrameStack = fs
	interpret(fs)

	_ = w.Close()
	msg, _ := io.ReadAll(r)
	os.Stderr = normalStderr

	if errMsg := string(msg); errMsg != "" {
		t.Fatalf("Expected no error during dynamic G-function dispatch, got: %s", errMsg)
	}
	if !subCalled {
		t.Errorf("Expected subclass override G-function %s to be called, but it was not", subFQN)
	}
	if baseCalled {
		t.Errorf("Expected base G-function %s not to be called when overridden by subclass", baseFQN)
	}
	if f.TOS != -1 {
		t.Errorf("Expected empty operand stack (TOS -1) after ASTORE_3, got TOS=%d", f.TOS)
	}
	if f.Locals[3].Cat != frames.OpRef {
		t.Fatalf("Expected locals[3] to hold an object reference, got category %c", f.Locals[3].Cat)
	}
	gotStr := object.GoStringFromStringObject(frames.GetOpRef(f.Locals[3]))
	if gotStr != "sub-toString" {
		t.Errorf("Expected locals[3] to contain %q, got %q", "sub-toString", gotStr)
	}
}
