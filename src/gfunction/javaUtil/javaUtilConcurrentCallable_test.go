/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaUtil

import (
	"container/list"
	"jacobin/src/classloader"
	"jacobin/src/excNames"
	"jacobin/src/frames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"sync/atomic"
	"testing"
)

func TestCallableMethodSignatures(t *testing.T) {
	globals.InitGlobals("test")
	Load_Util_Concurrent_Callable()

	expected := []struct {
		sig          string
		paramSlots   int
		needsContext bool
	}{
		{"java/util/concurrent/Callable.<clinit>()V", 0, false},
		{"java/util/concurrent/Callable.call()Ljava/lang/Object;", 0, true},
	}

	for _, tc := range expected {
		gm, exists := ghelpers.MethodSignatures[tc.sig]
		if !exists {
			t.Errorf("missing method signature: %s", tc.sig)
			continue
		}
		if gm.ParamSlots != tc.paramSlots {
			t.Errorf("%s: expected ParamSlots=%d, got %d", tc.sig, tc.paramSlots, gm.ParamSlots)
		}
		if gm.NeedsContext != tc.needsContext {
			t.Errorf("%s: expected NeedsContext=%v, got %v", tc.sig, tc.needsContext, gm.NeedsContext)
		}
	}
}

func TestCallableAdapterCallAndErrors(t *testing.T) {
	initESTestEnv()

	// Null / missing self -> NPE
	if errBlk, ok := callableAdapterCall([]interface{}{}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for empty params, got %v", errBlk)
	}
	if errBlk, ok := callableAdapterCall([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null self, got %v", errBlk)
	}

	// Runnable adapter returning null
	runClass := "java/lang/Runnable"
	r := object.MakeEmptyObjectWithClassName(&runClass)
	c1 := executorsCallableRunnable([]interface{}{r}).(*object.Object)
	if got := callableAdapterCall([]interface{}{c1}); got != object.Null {
		t.Fatalf("expected Null from callable(Runnable), got %v", got)
	}

	// Runnable + preset result adapter
	val := object.StringObjectFromGoString("callable-result")
	c2 := executorsCallableRunnableResult([]interface{}{r, val}).(*object.Object)
	if got := callableAdapterCall([]interface{}{c2}); got != val {
		t.Fatalf("expected %v from callable(Runnable, T), got %v", val, got)
	}

	// Delegate adapter via privilegedCallable
	c3 := executorsPrivilegedCallable([]interface{}{c2}).(*object.Object)
	if got := callableAdapterCall([]interface{}{c3}); got != val {
		t.Fatalf("expected %v from privilegedCallable, got %v", val, got)
	}

	// User Java Callable callback invocation
	var calls atomic.Int32
	gr := globals.GetGlobalRef()
	prev := gr.FuncRunJavaFromG
	defer func() { gr.FuncRunJavaFromG = prev }()

	customClass := "TestCallableDirect"
	classloader.MTable[customClass+".call()Ljava/lang/Object;"] = classloader.MTentry{
		MType: 'J',
		Meth:  classloader.JmEntry{},
	}
	gr.FuncRunJavaFromG = func(fs *list.List, clName, methName, methType string, args ...any) {
		calls.Add(1)
		if fs != nil && fs.Front() != nil {
			fr := fs.Front().Value.(*frames.Frame)
			fr.TOS++
			fr.OpStack[fr.TOS] = frames.SetOpRef(object.StringObjectFromGoString("direct-ok"))
		}
	}

	fs := frames.CreateFrameStack()
	baseFrame := frames.CreateFrame(4)
	_ = frames.PushFrame(fs, baseFrame)

	userCallable := object.MakeEmptyObjectWithClassName(&customClass)
	res := callableAdapterCall([]interface{}{fs, userCallable})
	strObj, ok := res.(*object.Object)
	if !ok || object.GoStringFromStringObject(strObj) != "direct-ok" {
		t.Fatalf("expected 'direct-ok' from custom Callable, got %v", res)
	}
	if calls.Load() != 1 {
		t.Fatalf("expected 1 callback invocation, got %d", calls.Load())
	}
}
