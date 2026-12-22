/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaUtil

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"strings"
	"testing"
)

func TestThreadFactoryMethodSignatures(t *testing.T) {
	globals.InitGlobals("test")
	Load_Util_Concurrent_ThreadFactory()

	expected := []struct {
		sig          string
		paramSlots   int
		needsContext bool
	}{
		{"java/util/concurrent/ThreadFactory.<clinit>()V", 0, false},
		{"java/util/concurrent/ThreadFactory.newThread(Ljava/lang/Runnable;)Ljava/lang/Thread;", 1, false},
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

func TestThreadFactoryNewThreadAndErrors(t *testing.T) {
	initESTestEnv()

	tf := executorsDefaultThreadFactory(nil).(*object.Object)
	runClass := "java/lang/Runnable"
	r := object.MakeEmptyObjectWithClassName(&runClass)

	th1 := defaultThreadFactoryNewThread([]interface{}{tf, r}).(*object.Object)
	th2 := defaultThreadFactoryNewThread([]interface{}{tf, object.Null}).(*object.Object)

	name1 := object.GoStringFromJavaByteArray(th1.FieldTable["name"].Fvalue.([]types.JavaByte))
	name2 := object.GoStringFromJavaByteArray(th2.FieldTable["name"].Fvalue.([]types.JavaByte))
	if !strings.Contains(name1, "-thread-1") || !strings.Contains(name2, "-thread-2") {
		t.Fatalf("unexpected thread names: %q, %q", name1, name2)
	}
	if th1.FieldTable["daemon"].Fvalue.(int64) != types.JavaBoolFalse {
		t.Fatalf("expected non-daemon thread from defaultThreadFactory")
	}
	if th1.FieldTable["target"].Fvalue != r {
		t.Fatalf("expected runnable target to be attached to created thread")
	}
	if _, hasTarget := th2.FieldTable["target"]; hasTarget {
		t.Fatalf("expected no target field when runnable is null")
	}

	// Error cases
	if errBlk, ok := defaultThreadFactoryNewThread([]interface{}{tf}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IAE for insufficient arguments, got %v", errBlk)
	}
	if errBlk, ok := defaultThreadFactoryNewThread([]interface{}{object.Null, r}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null ThreadFactory, got %v", errBlk)
	}
	uninitTF := object.MakeEmptyObjectWithClassName(&threadFactoryClassName)
	if errBlk, ok := defaultThreadFactoryNewThread([]interface{}{uninitTF, r}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for uninitialized ThreadFactory, got %v", errBlk)
	}
}
