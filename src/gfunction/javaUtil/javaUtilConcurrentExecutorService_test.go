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
	"jacobin/src/types"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func initESTestEnv() {
	globals.InitGlobals("test")
	classloader.InitMethodArea()
	Load_Util_Concurrent_TimeUnit()
	Load_Util_Concurrent_ForkJoinTask()
	Load_Util_Concurrent_ForkJoinPool()
	Load_Util_Concurrent_ExecutorService()
	Load_Util_Concurrent_Executors()
	timeUnitClinit(nil)
}

func TestExecutorServiceMethodSignatures(t *testing.T) {
	initESTestEnv()

	expected := []struct {
		sig          string
		paramSlots   int
		needsContext bool
	}{
		{"java/util/concurrent/Executor.execute(Ljava/lang/Runnable;)V", 1, false},
		{"java/util/concurrent/ExecutorService.execute(Ljava/lang/Runnable;)V", 1, false},
		{"java/util/concurrent/ExecutorService.shutdown()V", 0, false},
		{"java/util/concurrent/ExecutorService.shutdownNow()Ljava/util/List;", 0, false},
		{"java/util/concurrent/ExecutorService.isShutdown()Z", 0, false},
		{"java/util/concurrent/ExecutorService.isTerminated()Z", 0, false},
		{"java/util/concurrent/ExecutorService.awaitTermination(JLjava/util/concurrent/TimeUnit;)Z", 2, true},
		{"java/util/concurrent/ExecutorService.submit(Ljava/util/concurrent/Callable;)Ljava/util/concurrent/Future;", 1, false},
		{"java/util/concurrent/ExecutorService.submit(Ljava/lang/Runnable;Ljava/lang/Object;)Ljava/util/concurrent/Future;", 2, false},
		{"java/util/concurrent/ExecutorService.submit(Ljava/lang/Runnable;)Ljava/util/concurrent/Future;", 1, false},
		{"java/util/concurrent/ExecutorService.invokeAll(Ljava/util/Collection;)Ljava/util/List;", 1, true},
		{"java/util/concurrent/ExecutorService.invokeAll(Ljava/util/Collection;JLjava/util/concurrent/TimeUnit;)Ljava/util/List;", 3, true},
		{"java/util/concurrent/ExecutorService.invokeAny(Ljava/util/Collection;)Ljava/lang/Object;", 1, true},
		{"java/util/concurrent/ExecutorService.invokeAny(Ljava/util/Collection;JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;", 3, true},
		{"java/util/concurrent/ExecutorService.close()V", 0, true},
		{"java/util/concurrent/ExecutorService.toString()Ljava/lang/String;", 0, false},
		{"java/util/concurrent/Future.cancel(Z)Z", 1, false},
		{"java/util/concurrent/Future.isCancelled()Z", 0, false},
		{"java/util/concurrent/Future.isDone()Z", 0, false},
		{"java/util/concurrent/Future.get()Ljava/lang/Object;", 0, true},
		{"java/util/concurrent/Future.get(JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;", 2, true},
		{"java/util/concurrent/Future.resultNow()Ljava/lang/Object;", 0, false},
		{"java/util/concurrent/Future.exceptionNow()Ljava/lang/Throwable;", 0, false},
		{"java/util/concurrent/FutureTask.get(JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;", 2, true},
		{"java/util/concurrent/FutureTask.run()V", 0, true},
		{"java/util/concurrent/Callable.call()Ljava/lang/Object;", 0, true},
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

func TestExecutorServiceSubmitExecuteAndShutdown(t *testing.T) {
	initESTestEnv()

	es := executorsNewFixedThreadPool([]interface{}{int64(2)}).(*object.Object)
	if got := executorServiceIsShutdown([]interface{}{es}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected isShutdown=false initially")
	}
	if got := executorServiceIsTerminated([]interface{}{es}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected isTerminated=false initially")
	}

	// execute(Runnable)
	runClass := "java/lang/Runnable"
	r1 := object.MakeEmptyObjectWithClassName(&runClass)
	if res := executorServiceExecute([]interface{}{es, r1}); res != nil {
		t.Fatalf("execute failed: %v", res)
	}

	// submit(Runnable)
	f1 := executorServiceSubmitRunnable([]interface{}{es, r1}).(*object.Object)
	if got := executorFutureGet([]interface{}{f1}); got != object.Null {
		t.Fatalf("submit(Runnable).get() expected Null, got %v", got)
	}
	if got := executorFutureIsDone([]interface{}{f1}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected f1.isDone() == true")
	}
	if got := executorFutureIsCancelled([]interface{}{f1}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected f1.isCancelled() == false")
	}

	// submit(Runnable, T)
	expectedStr := object.StringObjectFromGoString("result-val")
	f2 := executorServiceSubmitRunnableResult([]interface{}{es, r1, expectedStr}).(*object.Object)
	if got := executorFutureGet([]interface{}{f2}); got != expectedStr {
		t.Fatalf("submit(Runnable, T).get() expected %v, got %v", expectedStr, got)
	}
	if got := executorFutureResultNow([]interface{}{f2}); got != expectedStr {
		t.Fatalf("resultNow expected %v, got %v", expectedStr, got)
	}

	// submit(Callable) using Executors.callable(Runnable, T)
	cResult := object.StringObjectFromGoString("callable-val")
	cObj := executorsCallableRunnableResult([]interface{}{r1, cResult}).(*object.Object)
	f3 := executorServiceSubmitCallable([]interface{}{es, cObj}).(*object.Object)
	if got := executorFutureGet([]interface{}{f3}); got != cResult {
		t.Fatalf("submit(Callable).get() expected %v, got %v", cResult, got)
	}

	// toString while running
	ts := object.GoStringFromStringObject(executorServiceToString([]interface{}{es}).(*object.Object))
	if !strings.Contains(ts, "Running") {
		t.Fatalf("expected toString to contain Running, got %q", ts)
	}

	// shutdown and awaitTermination
	if res := executorServiceShutdown([]interface{}{es}); res != nil {
		t.Fatalf("shutdown failed: %v", res)
	}
	if got := executorServiceIsShutdown([]interface{}{es}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected isShutdown=true after shutdown")
	}

	secUnit := getTestTimeUnit(t, SECONDS)
	if got := executorServiceAwaitTermination([]interface{}{es, int64(5), secUnit}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected awaitTermination=true")
	}
	if got := executorServiceIsTerminated([]interface{}{es}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected isTerminated=true after termination")
	}

	tsTerm := object.GoStringFromStringObject(executorServiceToString([]interface{}{es}).(*object.Object))
	if !strings.Contains(tsTerm, "Terminated") {
		t.Fatalf("expected toString to contain Terminated, got %q", tsTerm)
	}

	// Submissions after shutdown must throw RejectedExecutionException
	if errBlk, ok := executorServiceExecute([]interface{}{es, r1}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.RejectedExecutionException {
		t.Fatalf("expected RejectedExecutionException on execute after shutdown, got %v", errBlk)
	}
	if errBlk, ok := executorServiceSubmitRunnable([]interface{}{es, r1}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.RejectedExecutionException {
		t.Fatalf("expected RejectedExecutionException on submit(Runnable) after shutdown, got %v", errBlk)
	}
	if errBlk, ok := executorServiceSubmitCallable([]interface{}{es, cObj}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.RejectedExecutionException {
		t.Fatalf("expected RejectedExecutionException on submit(Callable) after shutdown, got %v", errBlk)
	}
}

func TestExecutorServiceInvokeAllAndInvokeAny(t *testing.T) {
	initESTestEnv()

	es := executorsNewFixedThreadPool([]interface{}{int64(3)}).(*object.Object)
	defer executorServiceClose([]interface{}{es})

	runClass := "java/lang/Runnable"
	r := object.MakeEmptyObjectWithClassName(&runClass)
	v1 := object.StringObjectFromGoString("one")
	v2 := object.StringObjectFromGoString("two")
	v3 := object.StringObjectFromGoString("three")

	c1 := executorsCallableRunnableResult([]interface{}{r, v1}).(*object.Object)
	c2 := executorsCallableRunnableResult([]interface{}{r, v2}).(*object.Object)
	c3 := executorsCallableRunnableResult([]interface{}{r, v3}).(*object.Object)

	coll := object.MakeEmptyObjectWithClassName(&classNameArrayList)
	coll.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: []interface{}{c1, c2, c3}}

	// invokeAll
	listRes := executorServiceInvokeAll([]interface{}{es, coll}).(*object.Object)
	elems := listRes.FieldTable["value"].Fvalue.([]interface{})
	if len(elems) != 3 {
		t.Fatalf("invokeAll expected 3 futures, got %d", len(elems))
	}
	want := []*object.Object{v1, v2, v3}
	for i, el := range elems {
		f := el.(*object.Object)
		if got := executorFutureGet([]interface{}{f}); got != want[i] {
			t.Fatalf("invokeAll[%d]: expected %v, got %v", i, want[i], got)
		}
	}

	// invokeAll with timeout
	secUnit := getTestTimeUnit(t, SECONDS)
	listResT := executorServiceInvokeAllTimeout([]interface{}{es, coll, int64(5), secUnit}).(*object.Object)
	elemsT := listResT.FieldTable["value"].Fvalue.([]interface{})
	if len(elemsT) != 3 {
		t.Fatalf("invokeAll(timeout) expected 3 futures, got %d", len(elemsT))
	}

	// invokeAny
	anyRes := executorServiceInvokeAny([]interface{}{es, coll})
	if anyRes != v1 && anyRes != v2 && anyRes != v3 {
		t.Fatalf("invokeAny returned unexpected value: %v", anyRes)
	}

	// invokeAny with timeout
	anyResT := executorServiceInvokeAnyTimeout([]interface{}{es, coll, int64(5), secUnit})
	if anyResT != v1 && anyResT != v2 && anyResT != v3 {
		t.Fatalf("invokeAny(timeout) returned unexpected value: %v", anyResT)
	}

	// invokeAny with empty collection -> IllegalArgumentException
	emptyColl := object.MakeEmptyObjectWithClassName(&classNameArrayList)
	emptyColl.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: []interface{}{}}
	if errBlk, ok := executorServiceInvokeAny([]interface{}{es, emptyColl}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for empty invokeAny, got %v", errBlk)
	}
}

func TestExecutorServiceNullAndErrorCases(t *testing.T) {
	initESTestEnv()

	es := executorsNewSingleThreadExecutor(nil).(*object.Object)
	defer executorServiceClose([]interface{}{es})

	// Null task checks
	if errBlk, ok := executorServiceExecute([]interface{}{es, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for execute(null)")
	}
	if errBlk, ok := executorServiceSubmitRunnable([]interface{}{es, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for submit(null Runnable)")
	}
	if errBlk, ok := executorServiceSubmitRunnableResult([]interface{}{es, object.Null, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for submit(null Runnable, T)")
	}
	if errBlk, ok := executorServiceSubmitCallable([]interface{}{es, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for submit(null Callable)")
	}
	if errBlk, ok := executorServiceInvokeAll([]interface{}{es, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for invokeAll(null)")
	}
	if errBlk, ok := executorServiceInvokeAny([]interface{}{es, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for invokeAny(null)")
	}
	if errBlk, ok := executorServiceAwaitTermination([]interface{}{es, int64(1), object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for awaitTermination with null TimeUnit")
	}

	// Collection containing null callable -> NPE
	badColl := object.MakeEmptyObjectWithClassName(&classNameArrayList)
	badColl.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: []interface{}{object.Null}}
	if errBlk, ok := executorServiceInvokeAll([]interface{}{es, badColl}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for invokeAll with null element")
	}
	if errBlk, ok := executorServiceInvokeAny([]interface{}{es, badColl}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for invokeAny with null element")
	}

	// awaitTermination when not shut down with short timeout returns false
	msUnit := getTestTimeUnit(t, MILLISECONDS)
	if got := executorServiceAwaitTermination([]interface{}{es, int64(10), msUnit}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected awaitTermination=false while running")
	}
	if got := executorServiceAwaitTermination([]interface{}{es, int64(0), msUnit}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected awaitTermination(0)=false while running")
	}
}

func TestExecutorFutureCancelTimeoutAndState(t *testing.T) {
	initESTestEnv()

	runClass := "java/lang/Runnable"
	r := object.MakeEmptyObjectWithClassName(&runClass)

	// Unstarted FutureTask
	ft := object.MakeEmptyObjectWithClassName(&futureTaskClassName)
	val := object.StringObjectFromGoString("done")
	if res := futureTaskInitRunnableResult([]interface{}{ft, r, val}); res != nil {
		t.Fatalf("FutureTask.<init> failed: %v", res)
	}
	if got := executorFutureIsDone([]interface{}{ft}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected isDone=false before run")
	}
	if errBlk, ok := executorFutureResultNow([]interface{}{ft}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalStateException {
		t.Fatalf("expected IllegalStateException for resultNow before completion")
	}
	if errBlk, ok := executorFutureExceptionNow([]interface{}{ft}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalStateException {
		t.Fatalf("expected IllegalStateException for exceptionNow before completion")
	}

	// Timed get before run -> TimeoutException
	msUnit := getTestTimeUnit(t, MILLISECONDS)
	if errBlk, ok := executorFutureGetTimeout([]interface{}{ft, int64(15), msUnit}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.TimeoutException {
		t.Fatalf("expected TimeoutException, got %v", errBlk)
	}

	// Cancel unstarted FutureTask
	if got := executorFutureCancel([]interface{}{ft, types.JavaBoolTrue}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected cancel=true on unstarted FutureTask")
	}
	if got := executorFutureCancel([]interface{}{ft, types.JavaBoolTrue}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected second cancel=false on already-cancelled FutureTask")
	}
	if got := executorFutureIsCancelled([]interface{}{ft}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected isCancelled=true")
	}
	if got := executorFutureIsDone([]interface{}{ft}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected isDone=true after cancel")
	}
	if errBlk, ok := executorFutureGet([]interface{}{ft}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.CancellationException {
		t.Fatalf("expected CancellationException on get() after cancel, got %v", errBlk)
	}

	// Run a fresh FutureTask directly
	ft2 := object.MakeEmptyObjectWithClassName(&futureTaskClassName)
	futureTaskInitRunnableResult([]interface{}{ft2, r, val})
	futureTaskRun([]interface{}{ft2})
	if got := executorFutureGet([]interface{}{ft2}); got != val {
		t.Fatalf("FutureTask.get() expected %v, got %v", val, got)
	}
	if got := executorFutureCancel([]interface{}{ft2, types.JavaBoolTrue}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected cancel=false on completed FutureTask")
	}
}

func TestExecutorServiceShutdownNowAndClose(t *testing.T) {
	initESTestEnv()

	es := executorsNewFixedThreadPool([]interface{}{int64(1)}).(*object.Object)
	// Shutdown immediately with shutdownNow on empty pool -> returns empty list and terminates
	remList := executorServiceShutdownNow([]interface{}{es}).(*object.Object)
	if elems, ok := remList.FieldTable["value"].Fvalue.([]interface{}); !ok || len(elems) != 0 {
		t.Fatalf("expected empty remaining list, got %v", remList.FieldTable["value"].Fvalue)
	}
	if got := executorServiceIsShutdown([]interface{}{es}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected isShutdown=true after shutdownNow")
	}
	if got := executorServiceIsTerminated([]interface{}{es}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected isTerminated=true after shutdownNow on idle pool")
	}

	// close() shuts down and waits for termination
	es2 := executorsNewCachedThreadPool(nil).(*object.Object)
	runClass := "java/lang/Runnable"
	r := object.MakeEmptyObjectWithClassName(&runClass)
	executorServiceExecute([]interface{}{es2, r})
	if res := executorServiceClose([]interface{}{es2}); res != nil {
		t.Fatalf("close() returned error: %v", res)
	}
	if got := executorServiceIsTerminated([]interface{}{es2}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected isTerminated=true after close()")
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
	exception, ok := executorFutureExceptionNow([]interface{}{future}).(*object.Object)
	if !ok || object.GoStringFromStringPoolIndex(exception.KlassName) != "java/lang/RuntimeException" {
		t.Fatalf("expected RuntimeException from exceptionNow, got %v", exception)
	}
	message, ok := exception.FieldTable["detailMessage"].Fvalue.(*object.Object)
	if !ok || object.GoStringFromStringObject(message) != "task failed" {
		t.Fatalf("expected preserved task panic message, got %v", exception.FieldTable["detailMessage"].Fvalue)
	}
}

func TestExecutorServiceJavaCallbackExecution(t *testing.T) {
	initESTestEnv()

	// Verify FuncRunJavaFromG invocation through ExecutorService worker goroutines.
	var calls atomic.Int32
	gr := globals.GetGlobalRef()
	prev := gr.FuncRunJavaFromG
	defer func() { gr.FuncRunJavaFromG = prev }()

	customClass := "TestCustomCallable"
	classloader.MTable[customClass+".call()Ljava/lang/Object;"] = classloader.MTentry{
		MType: 'J',
		Meth:  classloader.JmEntry{},
	}
	gr.FuncRunJavaFromG = func(fs *list.List, clName, methName, methType string, args ...any) {
		n := calls.Add(1)
		if fs != nil && fs.Front() != nil {
			fr := fs.Front().Value.(*frames.Frame)
			fr.TOS++
			fr.OpStack[fr.TOS] = frames.SetOpRef(object.StringObjectFromGoString("ok"))
		}
		_ = n
	}

	es := executorsNewFixedThreadPool([]interface{}{int64(2)}).(*object.Object)
	defer executorServiceClose([]interface{}{es})

	cObj := object.MakeEmptyObjectWithClassName(&customClass)
	f := executorServiceSubmitCallable([]interface{}{es, cObj}).(*object.Object)
	res := executorFutureGet([]interface{}{f})
	strObj, ok := res.(*object.Object)
	if !ok || object.GoStringFromStringObject(strObj) != "ok" {
		t.Fatalf("expected 'ok' from callback, got %v", res)
	}
	if calls.Load() != 1 {
		t.Fatalf("expected 1 callback invocation, got %d", calls.Load())
	}

	// Verify ForkJoinPool.invokeAny as well
	fjp := executorsNewWorkStealingPool([]interface{}{int64(2)}).(*object.Object)
	defer forkJoinPoolClose([]interface{}{fjp})

	coll := object.MakeEmptyObjectWithClassName(&classNameArrayList)
	coll.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: []interface{}{cObj}}
	anyRes := forkJoinPoolInvokeAny([]interface{}{fjp, coll})
	if obj, ok := anyRes.(*object.Object); !ok || object.GoStringFromStringObject(obj) != "ok" {
		t.Fatalf("ForkJoinPool.invokeAny expected 'ok', got %v", anyRes)
	}
	msUnit := getTestTimeUnit(t, SECONDS)
	anyResT := forkJoinPoolInvokeAnyTimeout([]interface{}{fjp, coll, int64(2), msUnit})
	if obj, ok := anyResT.(*object.Object); !ok || object.GoStringFromStringObject(obj) != "ok" {
		t.Fatalf("ForkJoinPool.invokeAny(timeout) expected 'ok', got %v", anyResT)
	}
	_ = time.Millisecond
}
