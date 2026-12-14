/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) Consult jacobin.org.
 */

package jvm

import (
	"errors"
	"io"
	"jacobin/src/classloader"
	"jacobin/src/frames"
	"jacobin/src/gfunction"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/opcodes"
	"jacobin/src/stringPool"
	"os"
	"strings"
	"testing"
)

// Helper: build a minimal CP with a single InterfaceRef entry at slot 1.
func buildInvokeInterfaceCP(interfaceName, methodName, methodType string) *classloader.CPool {
	CP := &classloader.CPool{}
	CP.CpIndex = make([]classloader.CpEntry, 10)
	CP.CpIndex[0] = classloader.CpEntry{Type: 0, Slot: 0}
	CP.CpIndex[1] = classloader.CpEntry{Type: classloader.Interface, Slot: 0}

	CP.InterfaceRefs = []classloader.InterfaceRefEntry{
		{ClassIndex: 2, NameAndType: 3},
	}

	CP.CpIndex[2] = classloader.CpEntry{Type: classloader.ClassRef, Slot: 0}
	CP.ClassRefs = []uint32{stringPool.GetStringIndex(&interfaceName)}

	CP.CpIndex[3] = classloader.CpEntry{Type: classloader.NameAndType, Slot: 0}
	CP.NameAndTypes = []classloader.NameAndTypeEntry{
		{NameIndex: 4, DescIndex: 5},
	}

	CP.CpIndex[4] = classloader.CpEntry{Type: classloader.UTF8, Slot: 0}
	CP.CpIndex[5] = classloader.CpEntry{Type: classloader.UTF8, Slot: 1}
	CP.Utf8Refs = []string{methodName, methodType}

	return CP
}

// Helper: register a synthetic class or interface in MethArea.
func registerSyntheticKlass(
	name string,
	superName string,
	isInterface bool,
	interfaces []string,
	methods map[string]*classloader.Method,
) *classloader.Klass {
	var ifaceIdxs []uint16
	for _, iname := range interfaces {
		n := iname
		ifaceIdxs = append(ifaceIdxs, uint16(stringPool.GetStringIndex(&n)))
	}
	var superIdx uint32
	if superName != "" {
		s := superName
		superIdx = stringPool.GetStringIndex(&s)
	}
	if methods == nil {
		methods = make(map[string]*classloader.Method)
	}
	clData := classloader.ClData{
		Name:            name,
		NameIndex:       stringPool.GetStringIndex(&name),
		SuperclassIndex: superIdx,
		Interfaces:      ifaceIdxs,
		MethodTable:     methods,
		CP:              classloader.CPool{},
	}
	clData.Access.ClassIsInterface = isInterface
	k := &classloader.Klass{
		Status: 'X',
		Loader: "bootstrap",
		Data:   &clData,
	}
	classloader.MethAreaInsert(name, k)
	return k
}

// Bug #7: Out-of-bounds CPslot / interfaceRef / nAndTindex throw IncompatibleClassChangeError instead of panicking.
func TestDoInvokeInterface_CPBoundsChecks(t *testing.T) {
	globals.InitGlobals("test")
	_ = classloader.Init()

	t.Run("CPslot out of bounds", func(t *testing.T) {
		normalStderr := os.Stderr
		r, w, _ := os.Pipe()
		os.Stderr = w

		fr := newFrame(opcodes.INVOKEINTERFACE)
		fr.Meth = append(fr.Meth, 0x00, 0x99, 0x01, 0x00) // CPslot = 0x99
		CP := &classloader.CPool{CpIndex: make([]classloader.CpEntry, 2)}
		fr.CP = CP
		fs := frames.CreateFrameStack()
		fs.PushFront(fr)
		fr.FrameStack = fs

		ret := doInvokeInterface(fr, 0)

		_ = w.Close()
		msg, _ := io.ReadAll(r)
		os.Stderr = normalStderr

		if ret != ERROR_OCCURRED {
			t.Fatalf("expected ERROR_OCCURRED, got %d", ret)
		}
		if !strings.Contains(string(msg), "CP slot") {
			t.Fatalf("expected CP slot out-of-bounds message, got: %s", string(msg))
		}
	})

	t.Run("interfaceRef out of bounds", func(t *testing.T) {
		normalStderr := os.Stderr
		r, w, _ := os.Pipe()
		os.Stderr = w

		fr := newFrame(opcodes.INVOKEINTERFACE)
		fr.Meth = append(fr.Meth, 0x00, 0x01, 0x01, 0x00)
		CP := &classloader.CPool{
			CpIndex:       []classloader.CpEntry{{}, {Type: classloader.Interface, Slot: 0}},
			InterfaceRefs: []classloader.InterfaceRefEntry{{ClassIndex: 99, NameAndType: 1}},
		}
		fr.CP = CP
		fs := frames.CreateFrameStack()
		fs.PushFront(fr)
		fr.FrameStack = fs

		ret := doInvokeInterface(fr, 0)

		_ = w.Close()
		msg, _ := io.ReadAll(r)
		os.Stderr = normalStderr

		if ret != ERROR_OCCURRED {
			t.Fatalf("expected ERROR_OCCURRED, got %d", ret)
		}
		if !strings.Contains(string(msg), "interfaceRef") {
			t.Fatalf("expected interfaceRef out-of-bounds message, got: %s", string(msg))
		}
	})

	t.Run("nAndTindex out of bounds", func(t *testing.T) {
		normalStderr := os.Stderr
		r, w, _ := os.Pipe()
		os.Stderr = w

		iface := "test/BoundsIface"
		fr := newFrame(opcodes.INVOKEINTERFACE)
		fr.Meth = append(fr.Meth, 0x00, 0x01, 0x01, 0x00)
		CP := &classloader.CPool{
			CpIndex: []classloader.CpEntry{
				{},
				{Type: classloader.Interface, Slot: 0},
				{Type: classloader.ClassRef, Slot: 0},
			},
			InterfaceRefs: []classloader.InterfaceRefEntry{{ClassIndex: 2, NameAndType: 99}},
			ClassRefs:     []uint32{stringPool.GetStringIndex(&iface)},
		}
		fr.CP = CP
		fs := frames.CreateFrameStack()
		fs.PushFront(fr)
		fr.FrameStack = fs

		ret := doInvokeInterface(fr, 0)

		_ = w.Close()
		msg, _ := io.ReadAll(r)
		os.Stderr = normalStderr

		if ret != ERROR_OCCURRED {
			t.Fatalf("expected ERROR_OCCURRED, got %d", ret)
		}
		if !strings.Contains(string(msg), "nAndTindex") {
			t.Fatalf("expected nAndTindex out-of-bounds message, got: %s", string(msg))
		}
	})
}

// Bug #3: CaughtGfunctionException returns RESUME_HERE; other errors return ERROR_OCCURRED (never fall through to 5).
func TestDoInvokeInterface_GFunctionErrorReturns(t *testing.T) {
	globals.InitGlobals("test")
	_ = classloader.Init()

	ifaceName := "test/GfuncErrIface"
	clsName := "test/GfuncErrImpl"
	methName := "run"
	methType := "()V"

	registerSyntheticKlass(ifaceName, "java/lang/Object", true, nil, map[string]*classloader.Method{
		methName + methType: {AccessFlags: classloader.ACC_PUBLIC | classloader.ACC_ABSTRACT},
	})
	registerSyntheticKlass(clsName, "java/lang/Object", false, []string{ifaceName}, nil)

	// Register a G-function on clsName that returns a non-caught error.
	fqn := clsName + "." + methName + methType
	classloader.AddEntry(&classloader.MTable, fqn, classloader.MTentry{
		MType: 'G',
		Meth: ghelpers.GMeth{
			ParamSlots: 0,
			GFunction: func(params []any) any {
				return errors.New("boom")
			},
		},
	})

	// Simulate non-test runtime mode so we exercise the non-test error branch in doInvokeInterface.
	globals.GetGlobalRef().JacobinName = "jacobin"
	defer func() { globals.GetGlobalRef().JacobinName = "test" }()

	fr := newFrame(opcodes.INVOKEINTERFACE)
	fr.Meth = append(fr.Meth, 0x00, 0x01, 0x01, 0x00)
	fr.CP = buildInvokeInterfaceCP(ifaceName, methName, methType)
	obj := object.MakeEmptyObjectWithClassName(&clsName)
	push(fr, frames.SetOpRef(obj))
	fs := frames.CreateFrameStack()
	fs.PushFront(fr)
	fr.FrameStack = fs

	ret := doInvokeInterface(fr, 0)
	if ret != ERROR_OCCURRED {
		t.Fatalf("expected ERROR_OCCURRED for unhandled G-function error, got %d", ret)
	}

	// Now test CaughtGfunctionException -> must return RESUME_HERE.
	classloader.AddEntry(&classloader.MTable, fqn, classloader.MTentry{
		MType: 'G',
		Meth: ghelpers.GMeth{
			ParamSlots: 0,
			GFunction: func(params []any) any {
				return gfunction.CaughtGfunctionException
			},
		},
	})

	fr2 := newFrame(opcodes.INVOKEINTERFACE)
	fr2.Meth = append(fr2.Meth, 0x00, 0x01, 0x01, 0x00)
	fr2.CP = buildInvokeInterfaceCP(ifaceName, methName, methType)
	push(fr2, frames.SetOpRef(obj))
	fs2 := frames.CreateFrameStack()
	fs2.PushFront(fr2)
	fr2.FrameStack = fs2

	ret2 := doInvokeInterface(fr2, 0)
	if ret2 != RESUME_HERE {
		t.Fatalf("expected RESUME_HERE for CaughtGfunctionException, got %d", ret2)
	}
}

// Bug #6: ACC_NATIVE throws UnsatisfiedLinkError, empty code throws AbstractMethodError,
// and default method frame uses declaring interface class name (mtEntry.MethClass).
func TestDoInvokeInterface_NativeAbstractAndDeclaringClass(t *testing.T) {
	globals.InitGlobals("test")
	_ = classloader.Init()

	t.Run("ACC_NATIVE throws UnsatisfiedLinkError", func(t *testing.T) {
		normalStderr := os.Stderr
		r, w, _ := os.Pipe()
		os.Stderr = w

		ifaceName := "test/NativeIface"
		clsName := "test/NativeImpl"
		methName := "nat"
		methType := "()V"

		registerSyntheticKlass(ifaceName, "java/lang/Object", true, nil, map[string]*classloader.Method{
			methName + methType: {AccessFlags: classloader.ACC_PUBLIC | classloader.ACC_ABSTRACT},
		})
		registerSyntheticKlass(clsName, "java/lang/Object", false, []string{ifaceName}, map[string]*classloader.Method{
			methName + methType: {AccessFlags: classloader.ACC_PUBLIC | classloader.ACC_NATIVE},
		})

		fr := newFrame(opcodes.INVOKEINTERFACE)
		fr.Meth = append(fr.Meth, 0x00, 0x01, 0x01, 0x00)
		fr.CP = buildInvokeInterfaceCP(ifaceName, methName, methType)
		obj := object.MakeEmptyObjectWithClassName(&clsName)
		push(fr, frames.SetOpRef(obj))
		fs := frames.CreateFrameStack()
		fs.PushFront(fr)
		fr.FrameStack = fs

		ret := doInvokeInterface(fr, 0)

		_ = w.Close()
		msg, _ := io.ReadAll(r)
		os.Stderr = normalStderr

		if ret != ERROR_OCCURRED {
			t.Fatalf("expected ERROR_OCCURRED, got %d", ret)
		}
		if !strings.Contains(string(msg), "Native method requested") {
			t.Fatalf("expected UnsatisfiedLinkError message, got: %s", string(msg))
		}
	})

	t.Run("Empty code throws AbstractMethodError", func(t *testing.T) {
		normalStderr := os.Stderr
		r, w, _ := os.Pipe()
		os.Stderr = w

		ifaceName := "test/AbsIface"
		clsName := "test/AbsImpl"
		methName := "abs"
		methType := "()V"

		registerSyntheticKlass(ifaceName, "java/lang/Object", true, nil, map[string]*classloader.Method{
			methName + methType: {AccessFlags: classloader.ACC_PUBLIC | classloader.ACC_ABSTRACT},
		})
		registerSyntheticKlass(clsName, "java/lang/Object", false, []string{ifaceName}, map[string]*classloader.Method{
			methName + methType: {AccessFlags: classloader.ACC_PUBLIC | classloader.ACC_ABSTRACT},
		})

		fr := newFrame(opcodes.INVOKEINTERFACE)
		fr.Meth = append(fr.Meth, 0x00, 0x01, 0x01, 0x00)
		fr.CP = buildInvokeInterfaceCP(ifaceName, methName, methType)
		obj := object.MakeEmptyObjectWithClassName(&clsName)
		push(fr, frames.SetOpRef(obj))
		fs := frames.CreateFrameStack()
		fs.PushFront(fr)
		fr.FrameStack = fs

		ret := doInvokeInterface(fr, 0)

		_ = w.Close()
		msg, _ := io.ReadAll(r)
		os.Stderr = normalStderr

		if ret != ERROR_OCCURRED {
			t.Fatalf("expected ERROR_OCCURRED, got %d", ret)
		}
		if !strings.Contains(string(msg), "Empty code segment") {
			t.Fatalf("expected AbstractMethodError message, got: %s", string(msg))
		}
	})

	t.Run("Default interface method uses declaring interface as frame className", func(t *testing.T) {
		ifaceName := "test/DefDeclIface"
		clsName := "test/DefDeclImpl"
		methName := "defMeth"
		methType := "()V"

		registerSyntheticKlass(ifaceName, "java/lang/Object", true, nil, map[string]*classloader.Method{
			methName + methType: {
				AccessFlags: classloader.ACC_PUBLIC,
				CodeAttr: classloader.CodeAttrib{
					MaxStack:  1,
					MaxLocals: 1,
					Code:      []byte{opcodes.RETURN},
				},
			},
		})
		registerSyntheticKlass(clsName, "java/lang/Object", false, []string{ifaceName}, nil)

		fr := newFrame(opcodes.INVOKEINTERFACE)
		fr.Meth = append(fr.Meth, 0x00, 0x01, 0x01, 0x00)
		fr.CP = buildInvokeInterfaceCP(ifaceName, methName, methType)
		obj := object.MakeEmptyObjectWithClassName(&clsName)
		push(fr, frames.SetOpRef(obj))
		fs := frames.CreateFrameStack()
		fs.PushFront(fr)
		fr.FrameStack = fs

		ret := doInvokeInterface(fr, 0)
		if ret != 0 {
			t.Fatalf("expected 0 (new frame pushed), got %d", ret)
		}
		newFr := fs.Front().Value.(*frames.Frame)
		if newFr.ClName != ifaceName {
			t.Fatalf("expected new frame ClName=%q (declaring interface), got %q", ifaceName, newFr.ClName)
		}
	})
}

// Bugs #8, #9, #10: searchForDefaultInterfaceFunction tests.
func TestSearchForDefaultInterfaceFunction_Fixes(t *testing.T) {
	globals.InitGlobals("test")
	_ = classloader.Init()

	t.Run("Bug #8: G-function interface method does not panic", func(t *testing.T) {
		ifaceName := "test/GfuncDefIface"
		clsName := "test/GfuncDefCls"
		methName := "gdef"
		methType := "()V"

		registerSyntheticKlass(ifaceName, "java/lang/Object", true, nil, nil)
		registerSyntheticKlass(clsName, "java/lang/Object", false, []string{ifaceName}, nil)
		classloader.AddEntry(&classloader.MTable, ifaceName+"."+methName+methType, classloader.MTentry{
			MType: 'G',
			Meth:  ghelpers.GMeth{ParamSlots: 0},
		})

		fr := newFrame(opcodes.INVOKEVIRTUAL)
		ret, mt := searchForDefaultInterfaceFunction(fr, clsName, methName, methType)
		if ret != ifaceName {
			t.Fatalf("expected %q, got %v", ifaceName, ret)
		}
		if mt.MType != 'G' {
			t.Fatalf("expected MType 'G', got %q", mt.MType)
		}
	})

	t.Run("Bug #8: Uncached default method in MethodTable is found", func(t *testing.T) {
		ifaceName := "test/UncachedDefIface"
		clsName := "test/UncachedDefCls"
		methName := "uncached"
		methType := "()V"

		registerSyntheticKlass(ifaceName, "java/lang/Object", true, nil, map[string]*classloader.Method{
			methName + methType: {
				AccessFlags: classloader.ACC_PUBLIC,
				CodeAttr:    classloader.CodeAttrib{Code: []byte{opcodes.RETURN}},
			},
		})
		registerSyntheticKlass(clsName, "java/lang/Object", false, []string{ifaceName}, nil)

		fr := newFrame(opcodes.INVOKEVIRTUAL)
		ret, mt := searchForDefaultInterfaceFunction(fr, clsName, methName, methType)
		if ret != ifaceName {
			t.Fatalf("expected %q, got %v", ifaceName, ret)
		}
		if mt.Meth == nil || mt.MType != 'J' {
			t.Fatalf("expected non-nil J MTentry, got %+v", mt)
		}
	})

	t.Run("Bug #9: Interface implemented by superclass is found", func(t *testing.T) {
		ifaceName := "test/SuperIface9"
		baseName := "test/BaseCls9"
		subName := "test/SubCls9"
		methName := "greet"
		methType := "()V"

		registerSyntheticKlass(ifaceName, "java/lang/Object", true, nil, map[string]*classloader.Method{
			methName + methType: {
				AccessFlags: classloader.ACC_PUBLIC,
				CodeAttr:    classloader.CodeAttrib{Code: []byte{opcodes.RETURN}},
			},
		})
		registerSyntheticKlass(baseName, "java/lang/Object", false, []string{ifaceName}, nil)
		registerSyntheticKlass(subName, baseName, false, nil, nil)

		fr := newFrame(opcodes.INVOKEVIRTUAL)
		ret, _ := searchForDefaultInterfaceFunction(fr, subName, methName, methType)
		if ret != ifaceName {
			t.Fatalf("expected %q via superclass, got %v", ifaceName, ret)
		}
	})

	t.Run("Bug #10: Subinterface override is maximally specific (no false ambiguity)", func(t *testing.T) {
		superI := "test/SuperOverrideI"
		subI := "test/SubOverrideI"
		clsName := "test/OverrideCls"
		methName := "m"
		methType := "()V"

		registerSyntheticKlass(superI, "java/lang/Object", true, nil, map[string]*classloader.Method{
			methName + methType: {
				AccessFlags: classloader.ACC_PUBLIC,
				CodeAttr:    classloader.CodeAttrib{Code: []byte{opcodes.RETURN}},
			},
		})
		registerSyntheticKlass(subI, "java/lang/Object", true, []string{superI}, map[string]*classloader.Method{
			methName + methType: {
				AccessFlags: classloader.ACC_PUBLIC,
				CodeAttr:    classloader.CodeAttrib{Code: []byte{opcodes.RETURN}},
			},
		})
		registerSyntheticKlass(clsName, "java/lang/Object", false, []string{superI, subI}, nil)

		fr := newFrame(opcodes.INVOKEVIRTUAL)
		ret, _ := searchForDefaultInterfaceFunction(fr, clsName, methName, methType)
		if ret != subI {
			t.Fatalf("expected subinterface %q to win, got %v", subI, ret)
		}
	})

	t.Run("Bug #10: Ambiguity within a single branch throws IncompatibleClassChangeError", func(t *testing.T) {
		normalStderr := os.Stderr
		r, w, _ := os.Pipe()
		os.Stderr = w

		jIface := "test/BranchJ"
		kIface := "test/BranchK"
		iIface := "test/BranchI"
		clsName := "test/BranchCls"
		methName := "conflict"
		methType := "()V"

		registerSyntheticKlass(jIface, "java/lang/Object", true, nil, map[string]*classloader.Method{
			methName + methType: {
				AccessFlags: classloader.ACC_PUBLIC,
				CodeAttr:    classloader.CodeAttrib{Code: []byte{opcodes.RETURN}},
			},
		})
		registerSyntheticKlass(kIface, "java/lang/Object", true, nil, map[string]*classloader.Method{
			methName + methType: {
				AccessFlags: classloader.ACC_PUBLIC,
				CodeAttr:    classloader.CodeAttrib{Code: []byte{opcodes.RETURN}},
			},
		})
		registerSyntheticKlass(iIface, "java/lang/Object", true, []string{jIface, kIface}, nil)
		registerSyntheticKlass(clsName, "java/lang/Object", false, []string{iIface}, nil)

		fr := newFrame(opcodes.INVOKEVIRTUAL)
		fs := frames.CreateFrameStack()
		fs.PushFront(fr)
		fr.FrameStack = fs

		ret, _ := searchForDefaultInterfaceFunction(fr, clsName, methName, methType)

		_ = w.Close()
		msg, _ := io.ReadAll(r)
		os.Stderr = normalStderr

		code, ok := ret.(defaultMethodException)
		if !ok || int(code) != ERROR_OCCURRED {
			t.Fatalf("expected defaultMethodException(ERROR_OCCURRED), got %T (%v)", ret, ret)
		}
		if !strings.Contains(string(msg), "Ambiguous default method") {
			t.Fatalf("expected Ambiguous default method error, got: %s", string(msg))
		}
	})

	t.Run("Bug #10: Private and static interface methods are ignored and no stale MTentry returned", func(t *testing.T) {
		privIface := "test/PrivStaticIface"
		clsName := "test/PrivStaticCls"
		methName := "helper"
		methType := "()V"

		registerSyntheticKlass(privIface, "java/lang/Object", true, nil, map[string]*classloader.Method{
			methName + methType: {
				AccessFlags: classloader.ACC_PRIVATE,
				CodeAttr:    classloader.CodeAttrib{Code: []byte{opcodes.RETURN}},
			},
		})
		registerSyntheticKlass(clsName, "java/lang/Object", false, []string{privIface}, nil)

		fr := newFrame(opcodes.INVOKEVIRTUAL)
		ret, mt := searchForDefaultInterfaceFunction(fr, clsName, methName, methType)
		if ret != nil || mt.Meth != nil {
			t.Fatalf("expected (nil, empty MTentry) for private interface method, got (%v, %+v)", ret, mt)
		}

		// Also test static method
		statIface := "test/StaticIface"
		statCls := "test/StaticCls"
		registerSyntheticKlass(statIface, "java/lang/Object", true, nil, map[string]*classloader.Method{
			methName + methType: {
				AccessFlags: classloader.ACC_PUBLIC | classloader.ACC_STATIC,
				CodeAttr:    classloader.CodeAttrib{Code: []byte{opcodes.RETURN}},
			},
		})
		registerSyntheticKlass(statCls, "java/lang/Object", false, []string{statIface}, nil)

		ret, mt = searchForDefaultInterfaceFunction(fr, statCls, methName, methType)
		if ret != nil || mt.Meth != nil {
			t.Fatalf("expected (nil, empty MTentry) for static interface method, got (%v, %+v)", ret, mt)
		}
	})

	t.Run("Bug #10: Subinterface re-abstraction shadows superinterface default method", func(t *testing.T) {
		superI := "test/ReAbsSuper"
		subI := "test/ReAbsSub"
		clsName := "test/ReAbsCls"
		methName := "m"
		methType := "()V"

		registerSyntheticKlass(superI, "java/lang/Object", true, nil, map[string]*classloader.Method{
			methName + methType: {
				AccessFlags: classloader.ACC_PUBLIC,
				CodeAttr:    classloader.CodeAttrib{Code: []byte{opcodes.RETURN}},
			},
		})
		registerSyntheticKlass(subI, "java/lang/Object", true, []string{superI}, map[string]*classloader.Method{
			methName + methType: {
				AccessFlags: classloader.ACC_PUBLIC | classloader.ACC_ABSTRACT,
			},
		})
		registerSyntheticKlass(clsName, "java/lang/Object", false, []string{subI}, nil)

		fr := newFrame(opcodes.INVOKEVIRTUAL)
		ret, mt := searchForDefaultInterfaceFunction(fr, clsName, methName, methType)
		if ret != nil || mt.Meth != nil {
			t.Fatalf("expected (nil, empty MTentry) when subinterface re-abstracts default method, got (%v, %+v)", ret, mt)
		}
	})
}
