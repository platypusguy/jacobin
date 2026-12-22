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
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"testing"
)

func TestFutureMethodSignatures(t *testing.T) {
	globals.InitGlobals("test")
	Load_Util_Concurrent_Future()

	expected := []struct {
		sig          string
		paramSlots   int
		needsContext bool
	}{
		{"java/util/concurrent/Future.<clinit>()V", 0, false},
		{"java/util/concurrent/Future.cancel(Z)Z", 1, false},
		{"java/util/concurrent/Future.exceptionNow()Ljava/lang/Throwable;", 0, false},
		{"java/util/concurrent/Future.get()Ljava/lang/Object;", 0, true},
		{"java/util/concurrent/Future.get(JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;", 2, true},
		{"java/util/concurrent/Future.isCancelled()Z", 0, false},
		{"java/util/concurrent/Future.isDone()Z", 0, false},
		{"java/util/concurrent/Future.resultNow()Ljava/lang/Object;", 0, false},
		{"java/util/concurrent/Future.state()Ljava/util/concurrent/Future$State;", 0, false},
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

func TestFutureCancelTimeoutStateAndNullCases(t *testing.T) {
	initESTestEnv()

	runClass := "java/lang/Runnable"
	r := object.MakeEmptyObjectWithClassName(&runClass)
	val := object.StringObjectFromGoString("done")

	// Unstarted future
	fut, _ := makeExecutorFutureObject(esTaskKindRunnable, r, val, nil)
	if got := executorFutureIsDone([]interface{}{fut}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected isDone=false before completion")
	}
	if got := executorFutureIsCancelled([]interface{}{fut}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected isCancelled=false initially")
	}
	stObj := executorFutureStateMethod([]interface{}{fut}).(*object.Object)
	if got := object.GoStringFromStringObject(futureStateName([]interface{}{stObj}).(*object.Object)); got != "RUNNING" {
		t.Fatalf("expected RUNNING state, got %s", got)
	}
	if errBlk, ok := executorFutureResultNow([]interface{}{fut}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalStateException {
		t.Fatalf("expected IllegalStateException for resultNow before completion")
	}
	if errBlk, ok := executorFutureExceptionNow([]interface{}{fut}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalStateException {
		t.Fatalf("expected IllegalStateException for exceptionNow before completion")
	}

	// Timed get before completion -> TimeoutException
	msUnit := getTestTimeUnit(t, MILLISECONDS)
	if errBlk, ok := executorFutureGetTimeout([]interface{}{fut, int64(15), msUnit}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.TimeoutException {
		t.Fatalf("expected TimeoutException, got %v", errBlk)
	}

	// Cancel unstarted future
	if got := executorFutureCancel([]interface{}{fut, types.JavaBoolTrue}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected cancel=true on unstarted Future")
	}
	if got := executorFutureCancel([]interface{}{fut, types.JavaBoolTrue}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected second cancel=false on already-cancelled Future")
	}
	if got := executorFutureIsCancelled([]interface{}{fut}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected isCancelled=true")
	}
	if got := executorFutureIsDone([]interface{}{fut}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected isDone=true after cancel")
	}
	stObj = executorFutureStateMethod([]interface{}{fut}).(*object.Object)
	if got := object.GoStringFromStringObject(futureStateName([]interface{}{stObj}).(*object.Object)); got != "CANCELLED" {
		t.Fatalf("expected CANCELLED state, got %s", got)
	}
	if errBlk, ok := executorFutureGet([]interface{}{fut}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.CancellationException {
		t.Fatalf("expected CancellationException on get() after cancel, got %v", errBlk)
	}

	// Completed future -> SUCCESS state and resultNow
	fut2, _ := makeExecutorFutureObject(esTaskKindRunnable, r, val, nil)
	executeExecutorFuture(nil, fut2, nil)
	if got := executorFutureGet([]interface{}{fut2}); got != val {
		t.Fatalf("Future.get() expected %v, got %v", val, got)
	}
	if got := executorFutureResultNow([]interface{}{fut2}); got != val {
		t.Fatalf("Future.resultNow() expected %v, got %v", val, got)
	}
	stObj = executorFutureStateMethod([]interface{}{fut2}).(*object.Object)
	if got := object.GoStringFromStringObject(futureStateName([]interface{}{stObj}).(*object.Object)); got != "SUCCESS" {
		t.Fatalf("expected SUCCESS state, got %s", got)
	}
	if got := executorFutureCancel([]interface{}{fut2, types.JavaBoolTrue}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected cancel=false on completed Future")
	}

	// Null self checks
	if errBlk, ok := executorFutureCancel([]interface{}{object.Null, types.JavaBoolTrue}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for cancel(null)")
	}
	if errBlk, ok := executorFutureIsCancelled([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for isCancelled(null)")
	}
	if errBlk, ok := executorFutureIsDone([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for isDone(null)")
	}
	if errBlk, ok := executorFutureGet([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for get(null)")
	}
	if errBlk, ok := executorFutureResultNow([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for resultNow(null)")
	}
	if errBlk, ok := executorFutureExceptionNow([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for exceptionNow(null)")
	}
	if errBlk, ok := executorFutureStateMethod([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for state(null)")
	}
}

func TestExecutorFutureCompletesExceptionallyOnTaskPanic(t *testing.T) {
	initESTestEnv()

	gr := globals.GetGlobalRef()
	prev := gr.FuncRunJavaFromG
	defer func() { gr.FuncRunJavaFromG = prev }()

	customClass := "TestPanickingCallable"
	classloader.MTable[customClass+".call()Ljava/lang/Object;"] = classloader.MTentry{
		MType: 'J',
		Meth:  classloader.JmEntry{},
	}
	gr.FuncRunJavaFromG = func(*list.List, string, string, string, ...any) {
		panic("task failed")
	}

	es := executorsNewSingleThreadExecutor(nil).(*object.Object)
	defer executorServiceClose([]interface{}{es})

	task := object.MakeEmptyObjectWithClassName(&customClass)
	future := executorServiceSubmitCallable([]interface{}{es, task}).(*object.Object)
	if errBlk, ok := executorFutureGet([]interface{}{future}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.ExecutionException {
		t.Fatalf("expected ExecutionException for task panic, got %v", errBlk)
	}
	stObj := executorFutureStateMethod([]interface{}{future}).(*object.Object)
	if got := object.GoStringFromStringObject(futureStateName([]interface{}{stObj}).(*object.Object)); got != "FAILED" {
		t.Fatalf("expected FAILED state, got %s", got)
	}
	exception, ok := executorFutureExceptionNow([]interface{}{future}).(*object.Object)
	if !ok || object.GoStringFromStringPoolIndex(exception.KlassName) != "java/lang/RuntimeException" {
		t.Fatalf("expected RuntimeException from exceptionNow, got %v", exception)
	}
	message, ok := exception.FieldTable["detailMessage"].Fvalue.(*object.Object)
	if !ok || object.GoStringFromStringObject(message) != "task failed" {
		t.Fatalf("expected preserved task panic message, got %v", exception.FieldTable["detailMessage"].Fvalue)
	}
}
