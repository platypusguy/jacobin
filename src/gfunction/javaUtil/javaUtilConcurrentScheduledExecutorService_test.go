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
	"jacobin/src/statics"
	"jacobin/src/types"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func initSESTestEnv() {
	initESTestEnv()
	Load_Util_Concurrent_ScheduledExecutorService()
	futureStateClinit(nil)
}

func TestScheduledExecutorServiceMethodSignatures(t *testing.T) {
	initSESTestEnv()

	expected := []struct {
		sig          string
		paramSlots   int
		needsContext bool
	}{
		{"java/util/concurrent/ScheduledExecutorService.schedule(Ljava/lang/Runnable;JLjava/util/concurrent/TimeUnit;)Ljava/util/concurrent/ScheduledFuture;", 3, false},
		{"java/util/concurrent/ScheduledExecutorService.schedule(Ljava/util/concurrent/Callable;JLjava/util/concurrent/TimeUnit;)Ljava/util/concurrent/ScheduledFuture;", 3, false},
		{"java/util/concurrent/ScheduledExecutorService.scheduleAtFixedRate(Ljava/lang/Runnable;JJLjava/util/concurrent/TimeUnit;)Ljava/util/concurrent/ScheduledFuture;", 4, false},
		{"java/util/concurrent/ScheduledExecutorService.scheduleWithFixedDelay(Ljava/lang/Runnable;JJLjava/util/concurrent/TimeUnit;)Ljava/util/concurrent/ScheduledFuture;", 4, false},
		{"java/util/concurrent/ScheduledExecutorService.execute(Ljava/lang/Runnable;)V", 1, false},
		{"java/util/concurrent/ScheduledExecutorService.shutdown()V", 0, false},
		{"java/util/concurrent/ScheduledExecutorService.shutdownNow()Ljava/util/List;", 0, false},
		{"java/util/concurrent/ScheduledExecutorService.isShutdown()Z", 0, false},
		{"java/util/concurrent/ScheduledExecutorService.isTerminated()Z", 0, false},
		{"java/util/concurrent/ScheduledExecutorService.awaitTermination(JLjava/util/concurrent/TimeUnit;)Z", 2, true},
		{"java/util/concurrent/ScheduledExecutorService.submit(Ljava/util/concurrent/Callable;)Ljava/util/concurrent/Future;", 1, false},
		{"java/util/concurrent/ScheduledExecutorService.submit(Ljava/lang/Runnable;Ljava/lang/Object;)Ljava/util/concurrent/Future;", 2, false},
		{"java/util/concurrent/ScheduledExecutorService.submit(Ljava/lang/Runnable;)Ljava/util/concurrent/Future;", 1, false},
		{"java/util/concurrent/ScheduledExecutorService.invokeAll(Ljava/util/Collection;)Ljava/util/List;", 1, true},
		{"java/util/concurrent/ScheduledExecutorService.invokeAll(Ljava/util/Collection;JLjava/util/concurrent/TimeUnit;)Ljava/util/List;", 3, true},
		{"java/util/concurrent/ScheduledExecutorService.invokeAny(Ljava/util/Collection;)Ljava/lang/Object;", 1, true},
		{"java/util/concurrent/ScheduledExecutorService.invokeAny(Ljava/util/Collection;JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;", 3, true},
		{"java/util/concurrent/ScheduledExecutorService.close()V", 0, true},
		{"java/util/concurrent/ScheduledExecutorService.toString()Ljava/lang/String;", 0, false},
		{"java/util/concurrent/Delayed.getDelay(Ljava/util/concurrent/TimeUnit;)J", 1, false},
		{"java/util/concurrent/Delayed.compareTo(Ljava/lang/Object;)I", 1, false},
		{"java/util/concurrent/Delayed.compareTo(Ljava/util/concurrent/Delayed;)I", 1, false},
		{"java/util/concurrent/ScheduledFuture.getDelay(Ljava/util/concurrent/TimeUnit;)J", 1, false},
		{"java/util/concurrent/ScheduledFuture.compareTo(Ljava/lang/Object;)I", 1, false},
		{"java/util/concurrent/ScheduledFuture.cancel(Z)Z", 1, false},
		{"java/util/concurrent/ScheduledFuture.isCancelled()Z", 0, false},
		{"java/util/concurrent/ScheduledFuture.isDone()Z", 0, false},
		{"java/util/concurrent/ScheduledFuture.get()Ljava/lang/Object;", 0, true},
		{"java/util/concurrent/ScheduledFuture.get(JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;", 2, true},
		{"java/util/concurrent/ScheduledFuture.resultNow()Ljava/lang/Object;", 0, false},
		{"java/util/concurrent/ScheduledFuture.exceptionNow()Ljava/lang/Throwable;", 0, false},
		{"java/util/concurrent/ScheduledFuture.state()Ljava/util/concurrent/Future$State;", 0, false},
		{"java/util/concurrent/Future.state()Ljava/util/concurrent/Future$State;", 0, false},
		{"java/util/concurrent/FutureTask.state()Ljava/util/concurrent/Future$State;", 0, false},
		{"java/util/concurrent/Future$State.values()[Ljava/util/concurrent/Future$State;", 0, false},
		{"java/util/concurrent/Future$State.valueOf(Ljava/lang/String;)Ljava/util/concurrent/Future$State;", 1, false},
		{"java/util/concurrent/Future$State.name()Ljava/lang/String;", 0, false},
		{"java/util/concurrent/Future$State.ordinal()I", 0, false},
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

func TestScheduledExecutorServiceOneShotRunnableAndCallable(t *testing.T) {
	initSESTestEnv()

	ses := executorsNewScheduledThreadPool([]interface{}{int64(2)}).(*object.Object)
	defer scheduledExecutorServiceClose([]interface{}{ses})

	msUnit := getTestTimeUnit(t, MILLISECONDS)
	nsUnit := getTestTimeUnit(t, NANOSECONDS)

	// Schedule a delayed Runnable
	runClass := "java/lang/Runnable"
	r := object.MakeEmptyObjectWithClassName(&runClass)

	start := time.Now()
	sfRun := scheduledExecutorServiceScheduleRunnable([]interface{}{ses, r, int64(30), msUnit}).(*object.Object)

	// Immediately after scheduling, getDelay should be > 0 and state should be RUNNING
	remNs := scheduledFutureGetDelay([]interface{}{sfRun, nsUnit}).(int64)
	if remNs <= 0 {
		t.Fatalf("expected positive remaining delay immediately after scheduling, got %d", remNs)
	}
	stObj := executorFutureStateMethod([]interface{}{sfRun}).(*object.Object)
	if got := object.GoStringFromStringObject(futureStateName([]interface{}{stObj}).(*object.Object)); got != "RUNNING" {
		t.Fatalf("expected Future.State.RUNNING, got %s", got)
	}

	if got := executorFutureGet([]interface{}{sfRun}); got != object.Null {
		t.Fatalf("schedule(Runnable).get() expected Null, got %v", got)
	}
	elapsed := time.Since(start)
	if elapsed < 20*time.Millisecond {
		t.Fatalf("expected delayed runnable to wait ~30ms, completed in %v", elapsed)
	}
	if got := executorFutureIsDone([]interface{}{sfRun}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected sfRun.isDone() == true")
	}
	stObjDone := executorFutureStateMethod([]interface{}{sfRun}).(*object.Object)
	if got := object.GoStringFromStringObject(futureStateName([]interface{}{stObjDone}).(*object.Object)); got != "SUCCESS" {
		t.Fatalf("expected Future.State.SUCCESS, got %s", got)
	}
	if remAfter := scheduledFutureGetDelay([]interface{}{sfRun, msUnit}).(int64); remAfter > 0 {
		t.Fatalf("expected remaining delay <= 0 after execution, got %d", remAfter)
	}

	// Schedule a Callable with zero/negative delay
	val := object.StringObjectFromGoString("scheduled-result")
	c := executorsCallableRunnableResult([]interface{}{r, val}).(*object.Object)
	sfCall := scheduledExecutorServiceScheduleCallable([]interface{}{ses, c, int64(-10), msUnit}).(*object.Object)
	if got := executorFutureGet([]interface{}{sfCall}); got != val {
		t.Fatalf("schedule(Callable).get() expected %v, got %v", val, got)
	}
	if got := executorFutureResultNow([]interface{}{sfCall}); got != val {
		t.Fatalf("schedule(Callable).resultNow() expected %v, got %v", val, got)
	}
}

func TestScheduledFutureDelayedCompareToAndCancel(t *testing.T) {
	initSESTestEnv()

	ses := executorsNewSingleThreadScheduledExecutor(nil).(*object.Object)
	defer func() {
		scheduledExecutorServiceShutdownNow([]interface{}{ses})
		scheduledExecutorServiceAwaitTermination([]interface{}{ses, int64(2), getTestTimeUnit(t, SECONDS)})
	}()

	secUnit := getTestTimeUnit(t, SECONDS)
	msUnit := getTestTimeUnit(t, MILLISECONDS)
	runClass := "java/lang/Runnable"
	r := object.MakeEmptyObjectWithClassName(&runClass)

	sfEarly := scheduledExecutorServiceScheduleRunnable([]interface{}{ses, r, int64(5), secUnit}).(*object.Object)
	sfLate := scheduledExecutorServiceScheduleRunnable([]interface{}{ses, r, int64(10), secUnit}).(*object.Object)

	// compareTo ordering
	if cmp := scheduledFutureCompareTo([]interface{}{sfEarly, sfLate}).(int64); cmp >= 0 {
		t.Fatalf("expected sfEarly < sfLate, got %d", cmp)
	}
	if cmp := scheduledFutureCompareTo([]interface{}{sfLate, sfEarly}).(int64); cmp <= 0 {
		t.Fatalf("expected sfLate > sfEarly, got %d", cmp)
	}
	if cmp := scheduledFutureCompareTo([]interface{}{sfEarly, sfEarly}).(int64); cmp != 0 {
		t.Fatalf("expected self compareTo == 0, got %d", cmp)
	}

	// getDelay in milliseconds should be roughly 4000..5000ms
	delayMs := scheduledFutureGetDelay([]interface{}{sfEarly, msUnit}).(int64)
	if delayMs <= 0 || delayMs > 5100 {
		t.Fatalf("unexpected getDelay(MILLISECONDS) for 5s task: %d", delayMs)
	}

	// Cancel delayed task before it runs
	if got := scheduledFutureCancel([]interface{}{sfEarly, types.JavaBoolFalse}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected cancel to return true")
	}
	if got := scheduledFutureCancel([]interface{}{sfEarly, types.JavaBoolFalse}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected second cancel to return false")
	}
	if got := executorFutureIsCancelled([]interface{}{sfEarly}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected isCancelled() == true")
	}
	if got := executorFutureIsDone([]interface{}{sfEarly}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected isDone() == true")
	}
	stObj := executorFutureStateMethod([]interface{}{sfEarly}).(*object.Object)
	if got := object.GoStringFromStringObject(futureStateName([]interface{}{stObj}).(*object.Object)); got != "CANCELLED" {
		t.Fatalf("expected Future.State.CANCELLED, got %s", got)
	}
	if errBlk, ok := executorFutureGet([]interface{}{sfEarly}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.CancellationException {
		t.Fatalf("expected CancellationException on cancelled ScheduledFuture.get(), got %v", errBlk)
	}
}

func TestScheduledExecutorServicePeriodicFixedRateAndFixedDelay(t *testing.T) {
	initSESTestEnv()

	var rateCount atomic.Int32
	var delayCount atomic.Int32

	gr := globals.GetGlobalRef()
	prev := gr.FuncRunJavaFromG
	defer func() { gr.FuncRunJavaFromG = prev }()

	rateClass := "TestFixedRateRunnable"
	delayClass := "TestFixedDelayRunnable"
	classloader.MTable[rateClass+".run()V"] = classloader.MTentry{MType: 'J', Meth: classloader.JmEntry{}}
	classloader.MTable[delayClass+".run()V"] = classloader.MTentry{MType: 'J', Meth: classloader.JmEntry{}}

	gr.FuncRunJavaFromG = func(fs *list.List, clName, methName, methType string, args ...any) {
		switch clName {
		case rateClass:
			rateCount.Add(1)
		case delayClass:
			time.Sleep(5 * time.Millisecond)
			delayCount.Add(1)
		}
	}

	ses := executorsNewScheduledThreadPool([]interface{}{int64(2)}).(*object.Object)
	defer scheduledExecutorServiceClose([]interface{}{ses})

	msUnit := getTestTimeUnit(t, MILLISECONDS)

	rRate := object.MakeEmptyObjectWithClassName(&rateClass)
	sfRate := scheduledExecutorServiceScheduleAtFixedRate([]interface{}{ses, rRate, int64(0), int64(15), msUnit}).(*object.Object)

	// Wait until fixed-rate runs at least 3 times
	deadline := time.Now().Add(500 * time.Millisecond)
	for rateCount.Load() < 3 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if rateCount.Load() < 3 {
		t.Fatalf("expected fixed-rate task to run >= 3 times, ran %d", rateCount.Load())
	}

	// While active, periodic future is not done and timed get() times out
	if got := executorFutureIsDone([]interface{}{sfRate}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected active periodic future isDone() == false")
	}
	if errBlk, ok := executorFutureGetTimeout([]interface{}{sfRate, int64(10), msUnit}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.TimeoutException {
		t.Fatalf("expected TimeoutException on active periodic future, got %v", errBlk)
	}

	// Cancel stops further runs
	if got := scheduledFutureCancel([]interface{}{sfRate, types.JavaBoolFalse}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected periodic cancel to return true")
	}
	time.Sleep(25 * time.Millisecond)
	countAfterCancel := rateCount.Load()
	time.Sleep(40 * time.Millisecond)
	if rateCount.Load() != countAfterCancel {
		t.Fatalf("periodic task kept running after cancel: %d -> %d", countAfterCancel, rateCount.Load())
	}

	// Fixed delay task
	rDelay := object.MakeEmptyObjectWithClassName(&delayClass)
	sfDelay := scheduledExecutorServiceScheduleWithFixedDelay([]interface{}{ses, rDelay, int64(0), int64(15), msUnit}).(*object.Object)

	deadline = time.Now().Add(500 * time.Millisecond)
	for delayCount.Load() < 3 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if delayCount.Load() < 3 {
		t.Fatalf("expected fixed-delay task to run >= 3 times, ran %d", delayCount.Load())
	}

	// Shutdown cancels queued periodic tasks and terminates cleanly
	scheduledExecutorServiceShutdown([]interface{}{ses})
	secUnit := getTestTimeUnit(t, SECONDS)
	if got := scheduledExecutorServiceAwaitTermination([]interface{}{ses, int64(2), secUnit}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected awaitTermination to return true after shutdown with periodic task")
	}
	if got := executorFutureIsDone([]interface{}{sfDelay}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected periodic task future to be done/cancelled after shutdown")
	}
}

func TestScheduledExecutorServicePeriodicSuppressesOnException(t *testing.T) {
	initSESTestEnv()

	var runs atomic.Int32
	gr := globals.GetGlobalRef()
	prev := gr.FuncRunJavaFromG
	defer func() { gr.FuncRunJavaFromG = prev }()

	failClass := "TestFailingPeriodicRunnable"
	classloader.MTable[failClass+".run()V"] = classloader.MTentry{MType: 'J', Meth: classloader.JmEntry{}}
	gr.FuncRunJavaFromG = func(fs *list.List, clName, methName, methType string, args ...any) {
		if runs.Add(1) == 2 {
			panic("boom on run 2")
		}
	}

	ses := executorsNewSingleThreadScheduledExecutor(nil).(*object.Object)
	defer scheduledExecutorServiceClose([]interface{}{ses})

	msUnit := getTestTimeUnit(t, MILLISECONDS)
	r := object.MakeEmptyObjectWithClassName(&failClass)
	sf := scheduledExecutorServiceScheduleAtFixedRate([]interface{}{ses, r, int64(0), int64(10), msUnit}).(*object.Object)

	// get() should return ExecutionException once run 2 panics
	if errBlk, ok := executorFutureGet([]interface{}{sf}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.ExecutionException {
		t.Fatalf("expected ExecutionException from failing periodic task, got %v", errBlk)
	}
	if got := executorFutureIsDone([]interface{}{sf}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected failing periodic future isDone() == true")
	}
	stObj := executorFutureStateMethod([]interface{}{sf}).(*object.Object)
	if got := object.GoStringFromStringObject(futureStateName([]interface{}{stObj}).(*object.Object)); got != "FAILED" {
		t.Fatalf("expected Future.State.FAILED, got %s", got)
	}
	if ex, ok := executorFutureExceptionNow([]interface{}{sf}).(*object.Object); !ok || object.IsNull(ex) {
		t.Fatalf("expected non-null exceptionNow, got %v", ex)
	}

	time.Sleep(40 * time.Millisecond)
	if runs.Load() != 2 {
		t.Fatalf("expected periodic task to stop after exception at run 2, ran %d times", runs.Load())
	}
}

func TestScheduledExecutorServiceInheritedMethodsAndLifecycle(t *testing.T) {
	initSESTestEnv()

	ses := executorsNewScheduledThreadPool([]interface{}{int64(2)}).(*object.Object)
	secUnit := getTestTimeUnit(t, SECONDS)

	if got := scheduledExecutorServiceIsShutdown([]interface{}{ses}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected isShutdown=false initially")
	}
	if got := scheduledExecutorServiceIsTerminated([]interface{}{ses}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected isTerminated=false initially")
	}

	runClass := "java/lang/Runnable"
	r := object.MakeEmptyObjectWithClassName(&runClass)

	// execute
	if res := scheduledExecutorServiceExecute([]interface{}{ses, r}); res != nil {
		t.Fatalf("execute failed: %v", res)
	}

	// submit(Runnable), submit(Runnable, T), submit(Callable)
	f1 := scheduledExecutorServiceSubmitRunnable([]interface{}{ses, r}).(*object.Object)
	if got := executorFutureGet([]interface{}{f1}); got != object.Null {
		t.Fatalf("submit(Runnable).get() expected Null, got %v", got)
	}

	v2 := object.StringObjectFromGoString("ses-res")
	f2 := scheduledExecutorServiceSubmitRunnableResult([]interface{}{ses, r, v2}).(*object.Object)
	if got := executorFutureGet([]interface{}{f2}); got != v2 {
		t.Fatalf("submit(Runnable, T).get() expected %v, got %v", v2, got)
	}

	c3 := executorsCallableRunnableResult([]interface{}{r, v2}).(*object.Object)
	f3 := scheduledExecutorServiceSubmitCallable([]interface{}{ses, c3}).(*object.Object)
	if got := executorFutureGet([]interface{}{f3}); got != v2 {
		t.Fatalf("submit(Callable).get() expected %v, got %v", v2, got)
	}

	// invokeAll & invokeAny
	vA := object.StringObjectFromGoString("A")
	vB := object.StringObjectFromGoString("B")
	cA := executorsCallableRunnableResult([]interface{}{r, vA}).(*object.Object)
	cB := executorsCallableRunnableResult([]interface{}{r, vB}).(*object.Object)
	coll := object.MakeEmptyObjectWithClassName(&classNameArrayList)
	coll.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: []interface{}{cA, cB}}

	allList := scheduledExecutorServiceInvokeAll([]interface{}{ses, coll}).(*object.Object)
	futs := allList.FieldTable["value"].Fvalue.([]interface{})
	if len(futs) != 2 {
		t.Fatalf("invokeAll expected 2 futures, got %d", len(futs))
	}
	if executorFutureGet([]interface{}{futs[0]}) != vA || executorFutureGet([]interface{}{futs[1]}) != vB {
		t.Fatalf("invokeAll results mismatch")
	}

	anyRes := scheduledExecutorServiceInvokeAny([]interface{}{ses, coll})
	if anyRes != vA && anyRes != vB {
		t.Fatalf("invokeAny unexpected result: %v", anyRes)
	}

	// toString
	tsObj := scheduledExecutorServiceToString([]interface{}{ses}).(*object.Object)
	ts := object.GoStringFromStringObject(tsObj)
	if !strings.Contains(ts, "ScheduledExecutorService") || !strings.Contains(ts, "Running") {
		t.Fatalf("unexpected toString: %s", ts)
	}

	// shutdownNow drains future delayed tasks
	fFar := scheduledExecutorServiceScheduleRunnable([]interface{}{ses, r, int64(60), secUnit}).(*object.Object)
	remList := scheduledExecutorServiceShutdownNow([]interface{}{ses}).(*object.Object)
	rem := remList.FieldTable["value"].Fvalue.([]interface{})
	if len(rem) != 1 || rem[0] != fFar {
		t.Fatalf("expected shutdownNow to drain the 60s delayed task, got %v", rem)
	}
	if got := scheduledExecutorServiceAwaitTermination([]interface{}{ses, int64(2), secUnit}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected awaitTermination == true after shutdownNow")
	}

	// Post-shutdown schedule rejected
	if errBlk, ok := scheduledExecutorServiceScheduleRunnable([]interface{}{ses, r, int64(1), secUnit}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.RejectedExecutionException {
		t.Fatalf("expected RejectedExecutionException after shutdown, got %v", errBlk)
	}
}

func TestScheduledExecutorServiceNullAndErrorCases(t *testing.T) {
	initSESTestEnv()

	ses := executorsNewSingleThreadScheduledExecutor(nil).(*object.Object)
	defer scheduledExecutorServiceClose([]interface{}{ses})

	msUnit := getTestTimeUnit(t, MILLISECONDS)
	runClass := "java/lang/Runnable"
	r := object.MakeEmptyObjectWithClassName(&runClass)

	// Null command / callable / unit
	if errBlk, ok := scheduledExecutorServiceScheduleRunnable([]interface{}{ses, object.Null, int64(1), msUnit}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for schedule(null Runnable)")
	}
	if errBlk, ok := scheduledExecutorServiceScheduleRunnable([]interface{}{ses, r, int64(1), object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for schedule(Runnable, 1, null)")
	}
	if errBlk, ok := scheduledExecutorServiceScheduleCallable([]interface{}{ses, object.Null, int64(1), msUnit}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for schedule(null Callable)")
	}
	if errBlk, ok := scheduledExecutorServiceScheduleCallable([]interface{}{ses, r, int64(1), object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for schedule(Callable, 1, null)")
	}

	// Non-positive period / delay for periodic methods -> IAE
	for _, bad := range []int64{0, -1, -100} {
		if errBlk, ok := scheduledExecutorServiceScheduleAtFixedRate([]interface{}{ses, r, int64(0), bad, msUnit}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
			t.Fatalf("expected IAE for scheduleAtFixedRate period=%d, got %v", bad, errBlk)
		}
		if errBlk, ok := scheduledExecutorServiceScheduleWithFixedDelay([]interface{}{ses, r, int64(0), bad, msUnit}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
			t.Fatalf("expected IAE for scheduleWithFixedDelay delay=%d, got %v", bad, errBlk)
		}
	}

	// Delayed getDelay(null) -> NPE, compareTo(null) -> NPE, compareTo(non-Delayed) -> CCE
	sf := scheduledExecutorServiceScheduleRunnable([]interface{}{ses, r, int64(10), getTestTimeUnit(t, SECONDS)}).(*object.Object)
	defer scheduledFutureCancel([]interface{}{sf, types.JavaBoolFalse})

	if errBlk, ok := scheduledFutureGetDelay([]interface{}{sf, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for getDelay(null)")
	}
	if errBlk, ok := scheduledFutureCompareTo([]interface{}{sf, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for compareTo(null)")
	}
	if errBlk, ok := scheduledFutureCompareTo([]interface{}{sf, object.StringObjectFromGoString("not-a-delayed")}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.ClassCastException {
		t.Fatalf("expected ClassCastException for compareTo(String), got %v", errBlk)
	}
}

func TestFutureStateEnum(t *testing.T) {
	initSESTestEnv()

	arrObj := futureStateValues(nil).(*object.Object)
	vals := arrObj.FieldTable["value"].Fvalue.([]*object.Object)
	expectedNames := []string{"RUNNING", "SUCCESS", "FAILED", "CANCELLED"}
	if len(vals) != len(expectedNames) {
		t.Fatalf("Future.State.values() expected %d constants, got %d", len(expectedNames), len(vals))
	}

	for i, nm := range expectedNames {
		gotName := object.GoStringFromStringObject(futureStateName([]interface{}{vals[i]}).(*object.Object))
		gotOrd := futureStateOrdinal([]interface{}{vals[i]}).(int64)
		if gotName != nm || gotOrd != int64(i) {
			t.Fatalf("Future.State[%d]: expected (%s, %d), got (%s, %d)", i, nm, i, gotName, gotOrd)
		}
		vo := futureStateValueOf([]interface{}{object.StringObjectFromGoString(nm)}).(*object.Object)
		if futureStateEquals([]interface{}{vals[i], vo}).(int64) != types.JavaBoolTrue {
			t.Fatalf("Future.State.valueOf(%s) did not equal values()[%d]", nm, i)
		}
		if statics.GetStaticValue(futureStateClassName, nm) == nil {
			t.Fatalf("missing static field Future$State.%s", nm)
		}
	}

	if cmp := futureStateCompareTo([]interface{}{vals[0], vals[3]}).(int64); cmp >= 0 {
		t.Fatalf("expected RUNNING < CANCELLED, got %d", cmp)
	}
	if errBlk, ok := futureStateValueOf([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for Future.State.valueOf(null)")
	}
	if errBlk, ok := futureStateValueOf([]interface{}{object.StringObjectFromGoString("INVALID")}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IAE for Future.State.valueOf(\"INVALID\")")
	}
}
