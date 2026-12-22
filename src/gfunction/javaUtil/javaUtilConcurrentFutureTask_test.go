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
	"testing"
)

func TestFutureTaskMethodSignatures(t *testing.T) {
	globals.InitGlobals("test")
	Load_Util_Concurrent_FutureTask()

	expected := []struct {
		sig          string
		paramSlots   int
		needsContext bool
	}{
		{"java/util/concurrent/FutureTask.<clinit>()V", 0, false},
		{"java/util/concurrent/FutureTask.<init>(Ljava/lang/Runnable;Ljava/lang/Object;)V", 2, false},
		{"java/util/concurrent/FutureTask.<init>(Ljava/util/concurrent/Callable;)V", 1, false},
		{"java/util/concurrent/FutureTask.cancel(Z)Z", 1, false},
		{"java/util/concurrent/FutureTask.exceptionNow()Ljava/lang/Throwable;", 0, false},
		{"java/util/concurrent/FutureTask.get()Ljava/lang/Object;", 0, true},
		{"java/util/concurrent/FutureTask.get(JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;", 2, true},
		{"java/util/concurrent/FutureTask.isCancelled()Z", 0, false},
		{"java/util/concurrent/FutureTask.isDone()Z", 0, false},
		{"java/util/concurrent/FutureTask.resultNow()Ljava/lang/Object;", 0, false},
		{"java/util/concurrent/FutureTask.run()V", 0, true},
		{"java/util/concurrent/FutureTask.state()Ljava/util/concurrent/Future$State;", 0, false},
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

func TestFutureTaskConstructorsRunAndCancel(t *testing.T) {
	initESTestEnv()

	runClass := "java/lang/Runnable"
	r := object.MakeEmptyObjectWithClassName(&runClass)
	val := object.StringObjectFromGoString("task-done")

	// FutureTask(Runnable, V) -> run() -> get()
	ft := object.MakeEmptyObjectWithClassName(&futureTaskClassName)
	if res := futureTaskInitRunnableResult([]interface{}{ft, r, val}); res != nil {
		t.Fatalf("FutureTask(Runnable, V) failed: %v", res)
	}
	if got := executorFutureIsDone([]interface{}{ft}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected isDone=false before run")
	}
	if res := futureTaskRun([]interface{}{ft}); res != nil {
		t.Fatalf("FutureTask.run() failed: %v", res)
	}
	if got := executorFutureIsDone([]interface{}{ft}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected isDone=true after run")
	}
	if got := executorFutureGet([]interface{}{ft}); got != val {
		t.Fatalf("FutureTask.get() expected %v, got %v", val, got)
	}

	// FutureTask(Callable) -> run() -> get()
	cVal := object.StringObjectFromGoString("callable-done")
	cObj := executorsCallableRunnableResult([]interface{}{r, cVal}).(*object.Object)
	ftCallable := object.MakeEmptyObjectWithClassName(&futureTaskClassName)
	if res := futureTaskInitCallable([]interface{}{ftCallable, cObj}); res != nil {
		t.Fatalf("FutureTask(Callable) failed: %v", res)
	}
	if res := futureTaskRun([]interface{}{ftCallable}); res != nil {
		t.Fatalf("FutureTask(Callable).run() failed: %v", res)
	}
	if got := executorFutureGet([]interface{}{ftCallable}); got != cVal {
		t.Fatalf("FutureTask(Callable).get() expected %v, got %v", cVal, got)
	}

	// Cancel before run prevents execution
	ftCancel := object.MakeEmptyObjectWithClassName(&futureTaskClassName)
	futureTaskInitRunnableResult([]interface{}{ftCancel, r, val})
	if got := executorFutureCancel([]interface{}{ftCancel, types.JavaBoolTrue}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected cancel=true on unstarted FutureTask")
	}
	futureTaskRun([]interface{}{ftCancel})
	if errBlk, ok := executorFutureGet([]interface{}{ftCancel}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.CancellationException {
		t.Fatalf("expected CancellationException after cancel, got %v", errBlk)
	}

	// Error cases
	if errBlk, ok := futureTaskInitCallable([]interface{}{ft, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for FutureTask(null Callable)")
	}
	if errBlk, ok := futureTaskInitRunnableResult([]interface{}{ft, object.Null, val}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for FutureTask(null Runnable, V)")
	}
	if errBlk, ok := futureTaskRun([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for FutureTask.run(null)")
	}
}
