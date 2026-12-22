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
	"jacobin/src/statics"
	"jacobin/src/types"
	"testing"
)

func TestFutureStateMethodSignatures(t *testing.T) {
	globals.InitGlobals("test")
	Load_Util_Concurrent_Future_State()

	expected := []struct {
		sig          string
		paramSlots   int
		needsContext bool
	}{
		{"java/util/concurrent/Future$State.<clinit>()V", 0, false},
		{"java/util/concurrent/Future$State.compareTo(Ljava/lang/Enum;)I", 1, false},
		{"java/util/concurrent/Future$State.compareTo(Ljava/lang/Object;)I", 1, false},
		{"java/util/concurrent/Future$State.equals(Ljava/lang/Object;)Z", 1, false},
		{"java/util/concurrent/Future$State.hashCode()I", 0, false},
		{"java/util/concurrent/Future$State.name()Ljava/lang/String;", 0, false},
		{"java/util/concurrent/Future$State.ordinal()I", 0, false},
		{"java/util/concurrent/Future$State.toString()Ljava/lang/String;", 0, false},
		{"java/util/concurrent/Future$State.valueOf(Ljava/lang/String;)Ljava/util/concurrent/Future$State;", 1, false},
		{"java/util/concurrent/Future$State.values()[Ljava/util/concurrent/Future$State;", 0, false},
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

func TestFutureStateEnumOperations(t *testing.T) {
	globals.InitGlobals("test")
	Load_Util_Concurrent_Future_State()
	futureStateClinit(nil)

	// values() returns 4 constants in declaration order
	arrObj := futureStateValues(nil).(*object.Object)
	vals := arrObj.FieldTable["value"].Fvalue.([]*object.Object)
	wantNames := []string{"RUNNING", "SUCCESS", "FAILED", "CANCELLED"}
	if len(vals) != len(wantNames) {
		t.Fatalf("expected %d Future.State values, got %d", len(wantNames), len(vals))
	}

	for i, want := range wantNames {
		v := vals[i]
		gotName := object.GoStringFromStringObject(futureStateName([]interface{}{v}).(*object.Object))
		if gotName != want {
			t.Fatalf("values()[%d].name(): expected %q, got %q", i, want, gotName)
		}
		gotOrd := futureStateOrdinal([]interface{}{v}).(int64)
		if gotOrd != int64(i) {
			t.Fatalf("values()[%d].ordinal(): expected %d, got %d", i, i, gotOrd)
		}
		gotHash := futureStateHashCode([]interface{}{v}).(int64)
		if gotHash != int64(i) {
			t.Fatalf("values()[%d].hashCode(): expected %d, got %d", i, i, gotHash)
		}
		// Static field matches
		if sv := statics.GetStaticValue(futureStateClassName, want); sv != v {
			t.Fatalf("static %s.%s mismatch", futureStateClassName, want)
		}
		// valueOf matches
		vo := futureStateValueOf([]interface{}{object.StringObjectFromGoString(want)}).(*object.Object)
		if vo != v {
			t.Fatalf("valueOf(%q) did not return canonical constant", want)
		}
	}

	// equals and compareTo
	running := vals[0]
	success := vals[1]
	if got := futureStateEquals([]interface{}{running, running}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected RUNNING.equals(RUNNING) == true")
	}
	if got := futureStateEquals([]interface{}{running, success}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected RUNNING.equals(SUCCESS) == false")
	}
	if got := futureStateEquals([]interface{}{running, object.Null}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected RUNNING.equals(null) == false")
	}
	if cmp := futureStateCompareTo([]interface{}{running, success}).(int64); cmp >= 0 {
		t.Fatalf("expected RUNNING.compareTo(SUCCESS) < 0, got %d", cmp)
	}
	if cmp := futureStateCompareTo([]interface{}{success, running}).(int64); cmp <= 0 {
		t.Fatalf("expected SUCCESS.compareTo(RUNNING) > 0, got %d", cmp)
	}
	if cmp := futureStateCompareTo([]interface{}{success, success}).(int64); cmp != 0 {
		t.Fatalf("expected SUCCESS.compareTo(SUCCESS) == 0, got %d", cmp)
	}

	// Error cases
	if errBlk, ok := futureStateValueOf([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for valueOf(null), got %v", errBlk)
	}
	if errBlk, ok := futureStateValueOf([]interface{}{object.StringObjectFromGoString("UNKNOWN")}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IAE for valueOf(UNKNOWN), got %v", errBlk)
	}
	if errBlk, ok := futureStateName([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for name(null), got %v", errBlk)
	}
	if errBlk, ok := futureStateOrdinal([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for ordinal(null), got %v", errBlk)
	}
	if errBlk, ok := futureStateCompareTo([]interface{}{running, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for compareTo(null), got %v", errBlk)
	}
	otherObj := object.StringObjectFromGoString("not-a-state")
	if errBlk, ok := futureStateCompareTo([]interface{}{running, otherObj}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.ClassCastException {
		t.Fatalf("expected ClassCastException for compareTo(String), got %v", errBlk)
	}
}
