/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaUtil

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
	"strings"
	"testing"
)

func TestExecutorsMethodSignatures(t *testing.T) {
	initESTestEnv()

	expected := []struct {
		sig        string
		paramSlots int
	}{
		{"java/util/concurrent/Executors.newFixedThreadPool(I)Ljava/util/concurrent/ExecutorService;", 1},
		{"java/util/concurrent/Executors.newFixedThreadPool(ILjava/util/concurrent/ThreadFactory;)Ljava/util/concurrent/ExecutorService;", 2},
		{"java/util/concurrent/Executors.newWorkStealingPool()Ljava/util/concurrent/ExecutorService;", 0},
		{"java/util/concurrent/Executors.newWorkStealingPool(I)Ljava/util/concurrent/ExecutorService;", 1},
		{"java/util/concurrent/Executors.newSingleThreadExecutor()Ljava/util/concurrent/ExecutorService;", 0},
		{"java/util/concurrent/Executors.newSingleThreadExecutor(Ljava/util/concurrent/ThreadFactory;)Ljava/util/concurrent/ExecutorService;", 1},
		{"java/util/concurrent/Executors.newCachedThreadPool()Ljava/util/concurrent/ExecutorService;", 0},
		{"java/util/concurrent/Executors.newCachedThreadPool(Ljava/util/concurrent/ThreadFactory;)Ljava/util/concurrent/ExecutorService;", 1},
		{"java/util/concurrent/Executors.newThreadPerTaskExecutor(Ljava/util/concurrent/ThreadFactory;)Ljava/util/concurrent/ExecutorService;", 1},
		{"java/util/concurrent/Executors.newVirtualThreadPerTaskExecutor()Ljava/util/concurrent/ExecutorService;", 0},
		{"java/util/concurrent/Executors.unconfigurableExecutorService(Ljava/util/concurrent/ExecutorService;)Ljava/util/concurrent/ExecutorService;", 1},
		{"java/util/concurrent/Executors.defaultThreadFactory()Ljava/util/concurrent/ThreadFactory;", 0},
		{"java/util/concurrent/Executors.privilegedThreadFactory()Ljava/util/concurrent/ThreadFactory;", 0},
		{"java/util/concurrent/Executors.callable(Ljava/lang/Runnable;)Ljava/util/concurrent/Callable;", 1},
		{"java/util/concurrent/Executors.callable(Ljava/lang/Runnable;Ljava/lang/Object;)Ljava/util/concurrent/Callable;", 2},
		{"java/util/concurrent/Executors.callable(Ljava/security/PrivilegedAction;)Ljava/util/concurrent/Callable;", 1},
		{"java/util/concurrent/Executors.callable(Ljava/security/PrivilegedExceptionAction;)Ljava/util/concurrent/Callable;", 1},
		{"java/util/concurrent/Executors.privilegedCallable(Ljava/util/concurrent/Callable;)Ljava/util/concurrent/Callable;", 1},
		{"java/util/concurrent/Executors.privilegedCallableUsingCurrentClassLoader(Ljava/util/concurrent/Callable;)Ljava/util/concurrent/Callable;", 1},
		{"java/util/concurrent/Executors.newSingleThreadScheduledExecutor()Ljava/util/concurrent/ScheduledExecutorService;", 0},
		{"java/util/concurrent/Executors.newSingleThreadScheduledExecutor(Ljava/util/concurrent/ThreadFactory;)Ljava/util/concurrent/ScheduledExecutorService;", 1},
		{"java/util/concurrent/Executors.newScheduledThreadPool(I)Ljava/util/concurrent/ScheduledExecutorService;", 1},
		{"java/util/concurrent/Executors.newScheduledThreadPool(ILjava/util/concurrent/ThreadFactory;)Ljava/util/concurrent/ScheduledExecutorService;", 2},
		{"java/util/concurrent/Executors.unconfigurableScheduledExecutorService(Ljava/util/concurrent/ScheduledExecutorService;)Ljava/util/concurrent/ScheduledExecutorService;", 1},
	}

	for _, tc := range expected {
		gm, exists := ghelpers.MethodSignatures[tc.sig]
		if !exists {
			t.Errorf("missing Executors method signature: %s", tc.sig)
			continue
		}
		if gm.ParamSlots != tc.paramSlots {
			t.Errorf("%s: expected ParamSlots=%d, got %d", tc.sig, tc.paramSlots, gm.ParamSlots)
		}
	}
}

func TestExecutorsFactoriesAndValidation(t *testing.T) {
	initESTestEnv()

	tf := executorsDefaultThreadFactory(nil).(*object.Object)

	// newFixedThreadPool validation
	for _, bad := range []int64{0, -1, -100} {
		if errBlk, ok := executorsNewFixedThreadPool([]interface{}{bad}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
			t.Fatalf("expected IAE for newFixedThreadPool(%d), got %v", bad, errBlk)
		}
		if errBlk, ok := executorsNewFixedThreadPoolWithFactory([]interface{}{bad, tf}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
			t.Fatalf("expected IAE for newFixedThreadPool(%d, tf), got %v", bad, errBlk)
		}
	}
	if errBlk, ok := executorsNewFixedThreadPoolWithFactory([]interface{}{int64(2), object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for newFixedThreadPool(2, null)")
	}
	pFixed := executorsNewFixedThreadPoolWithFactory([]interface{}{int64(2), tf}).(*object.Object)
	executorServiceClose([]interface{}{pFixed})

	// newSingleThreadExecutor validation
	if errBlk, ok := executorsNewSingleThreadExecutorWithFactory([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for newSingleThreadExecutor(null)")
	}
	pSingle := executorsNewSingleThreadExecutorWithFactory([]interface{}{tf}).(*object.Object)
	executorServiceClose([]interface{}{pSingle})

	// newCachedThreadPool validation
	if errBlk, ok := executorsNewCachedThreadPoolWithFactory([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for newCachedThreadPool(null)")
	}
	pCached := executorsNewCachedThreadPoolWithFactory([]interface{}{tf}).(*object.Object)
	executorServiceClose([]interface{}{pCached})

	// newWorkStealingPool
	pWSPDef := executorsNewWorkStealingPoolDefault(nil).(*object.Object)
	if object.GoStringFromStringPoolIndex(pWSPDef.KlassName) != forkJoinPoolClassName {
		t.Fatalf("newWorkStealingPool() expected ForkJoinPool, got %s", object.GoStringFromStringPoolIndex(pWSPDef.KlassName))
	}
	if got := forkJoinPoolGetAsyncMode([]interface{}{pWSPDef}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("newWorkStealingPool() expected asyncMode=true")
	}
	forkJoinPoolClose([]interface{}{pWSPDef})

	pWSP4 := executorsNewWorkStealingPool([]interface{}{int64(4)}).(*object.Object)
	if got := forkJoinPoolGetParallelism([]interface{}{pWSP4}).(int64); got != 4 {
		t.Fatalf("newWorkStealingPool(4) expected parallelism=4, got %d", got)
	}
	forkJoinPoolClose([]interface{}{pWSP4})

	if errBlk, ok := executorsNewWorkStealingPool([]interface{}{int64(0)}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IAE for newWorkStealingPool(0)")
	}

	// newThreadPerTaskExecutor & newVirtualThreadPerTaskExecutor
	if errBlk, ok := executorsNewThreadPerTaskExecutor([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for newThreadPerTaskExecutor(null)")
	}
	pTPT := executorsNewThreadPerTaskExecutor([]interface{}{tf}).(*object.Object)
	runClass := "java/lang/Runnable"
	r := object.MakeEmptyObjectWithClassName(&runClass)
	val := object.StringObjectFromGoString("tpt-val")
	fTPT := executorServiceSubmitRunnableResult([]interface{}{pTPT, r, val}).(*object.Object)
	if got := executorFutureGet([]interface{}{fTPT}); got != val {
		t.Fatalf("newThreadPerTaskExecutor expected %v, got %v", val, got)
	}
	executorServiceClose([]interface{}{pTPT})

	pVTPT := executorsNewVirtualThreadPerTaskExecutor(nil).(*object.Object)
	fVTPT := executorServiceSubmitRunnableResult([]interface{}{pVTPT, r, val}).(*object.Object)
	if got := executorFutureGet([]interface{}{fVTPT}); got != val {
		t.Fatalf("newVirtualThreadPerTaskExecutor expected %v, got %v", val, got)
	}
	executorServiceClose([]interface{}{pVTPT})

	// ScheduledExecutorService factories & validation
	if errBlk, ok := executorsNewSingleThreadScheduledExecutorWithFactory([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for newSingleThreadScheduledExecutor(null)")
	}
	pSS := executorsNewSingleThreadScheduledExecutor(nil).(*object.Object)
	if object.GoStringFromStringPoolIndex(pSS.KlassName) != scheduledExecutorServiceClassName {
		t.Fatalf("newSingleThreadScheduledExecutor() expected ScheduledExecutorService, got %s", object.GoStringFromStringPoolIndex(pSS.KlassName))
	}
	scheduledExecutorServiceClose([]interface{}{pSS})

	pSSF := executorsNewSingleThreadScheduledExecutorWithFactory([]interface{}{tf}).(*object.Object)
	scheduledExecutorServiceClose([]interface{}{pSSF})

	for _, bad := range []int64{-1, -10} {
		if errBlk, ok := executorsNewScheduledThreadPool([]interface{}{bad}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
			t.Fatalf("expected IAE for newScheduledThreadPool(%d), got %v", bad, errBlk)
		}
		if errBlk, ok := executorsNewScheduledThreadPoolWithFactory([]interface{}{bad, tf}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
			t.Fatalf("expected IAE for newScheduledThreadPool(%d, tf), got %v", bad, errBlk)
		}
	}
	if errBlk, ok := executorsNewScheduledThreadPoolWithFactory([]interface{}{int64(2), object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for newScheduledThreadPool(2, null)")
	}
	// corePoolSize == 0 is valid per JDK ScheduledThreadPoolExecutor spec
	pSTP0 := executorsNewScheduledThreadPool([]interface{}{int64(0)}).(*object.Object)
	fSTP0 := scheduledExecutorServiceSubmitRunnableResult([]interface{}{pSTP0, r, val}).(*object.Object)
	if got := executorFutureGet([]interface{}{fSTP0}); got != val {
		t.Fatalf("newScheduledThreadPool(0) expected %v, got %v", val, got)
	}
	scheduledExecutorServiceClose([]interface{}{pSTP0})

	pSTPF := executorsNewScheduledThreadPoolWithFactory([]interface{}{int64(2), tf}).(*object.Object)
	scheduledExecutorServiceClose([]interface{}{pSTPF})

	// unconfigurableScheduledExecutorService
	if errBlk, ok := executorsUnconfigurableScheduledExecutorService([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for unconfigurableScheduledExecutorService(null)")
	}
	baseSES := executorsNewSingleThreadScheduledExecutor(nil).(*object.Object)
	unconfSES := executorsUnconfigurableScheduledExecutorService([]interface{}{baseSES}).(*object.Object)
	fUSES := scheduledExecutorServiceSubmitRunnableResult([]interface{}{unconfSES, r, val}).(*object.Object)
	if got := executorFutureGet([]interface{}{fUSES}); got != val {
		t.Fatalf("unconfigurableScheduledExecutorService expected %v, got %v", val, got)
	}
	scheduledExecutorServiceClose([]interface{}{unconfSES})
	if got := scheduledExecutorServiceIsTerminated([]interface{}{baseSES}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("closing unconfigurableScheduledExecutorService should terminate underlying pool")
	}

	// unconfigurableExecutorService wrapping ScheduledExecutorService
	baseSES2 := executorsNewSingleThreadScheduledExecutor(nil).(*object.Object)
	unconfESFromSES := executorsUnconfigurableExecutorService([]interface{}{baseSES2}).(*object.Object)
	fUES := executorServiceSubmitRunnableResult([]interface{}{unconfESFromSES, r, val}).(*object.Object)
	if got := executorFutureGet([]interface{}{fUES}); got != val {
		t.Fatalf("unconfigurableExecutorService(SES) expected %v, got %v", val, got)
	}
	executorServiceClose([]interface{}{unconfESFromSES})
	if got := scheduledExecutorServiceIsTerminated([]interface{}{baseSES2}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("closing unconfigurableExecutorService(SES) should terminate underlying SES")
	}
}

func TestExecutorsUnconfigurableAndHelpers(t *testing.T) {
	initESTestEnv()

	// unconfigurableExecutorService(null) -> NPE
	if errBlk, ok := executorsUnconfigurableExecutorService([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for unconfigurableExecutorService(null)")
	}

	// Wrap standard ExecutorService
	base := executorsNewSingleThreadExecutor(nil).(*object.Object)
	unconf := executorsUnconfigurableExecutorService([]interface{}{base}).(*object.Object)
	runClass := "java/lang/Runnable"
	r := object.MakeEmptyObjectWithClassName(&runClass)
	val := object.StringObjectFromGoString("wrapped")
	f := executorServiceSubmitRunnableResult([]interface{}{unconf, r, val}).(*object.Object)
	if got := executorFutureGet([]interface{}{f}); got != val {
		t.Fatalf("unconfigurableExecutorService expected %v, got %v", val, got)
	}
	executorServiceClose([]interface{}{unconf})
	if got := executorServiceIsTerminated([]interface{}{base}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("closing unconfigurable wrapper should terminate underlying pool")
	}

	// Wrap ForkJoinPool
	fjp := executorsNewWorkStealingPool([]interface{}{int64(2)}).(*object.Object)
	unconfFJP := executorsUnconfigurableExecutorService([]interface{}{fjp}).(*object.Object)
	f2 := executorServiceSubmitRunnableResult([]interface{}{unconfFJP, r, val}).(*object.Object)
	if got := forkJoinTaskGet([]interface{}{f2}); got != val {
		t.Fatalf("unconfigurableExecutorService(ForkJoinPool) expected %v, got %v", val, got)
	}
	executorServiceClose([]interface{}{unconfFJP})

	// defaultThreadFactory
	tf := executorsDefaultThreadFactory(nil).(*object.Object)
	t1 := defaultThreadFactoryNewThread([]interface{}{tf, r}).(*object.Object)
	t2 := defaultThreadFactoryNewThread([]interface{}{tf, object.Null}).(*object.Object)
	n1 := object.GoStringFromJavaByteArray(t1.FieldTable["name"].Fvalue.([]types.JavaByte))
	n2 := object.GoStringFromJavaByteArray(t2.FieldTable["name"].Fvalue.([]types.JavaByte))
	if !strings.Contains(n1, "-thread-1") || !strings.Contains(n2, "-thread-2") {
		t.Fatalf("unexpected thread names: %q, %q", n1, n2)
	}

	// callable adapters & null checks
	if errBlk, ok := executorsCallableRunnable([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for callable(null Runnable)")
	}
	if errBlk, ok := executorsCallableRunnableResult([]interface{}{object.Null, val}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for callable(null Runnable, T)")
	}
	if errBlk, ok := executorsCallablePrivilegedAction([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for callable(null PrivilegedAction)")
	}
	if errBlk, ok := executorsCallablePrivilegedExceptionAction([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for callable(null PrivilegedExceptionAction)")
	}
	if errBlk, ok := executorsPrivilegedCallable([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for privilegedCallable(null)")
	}

	cNull := executorsCallableRunnable([]interface{}{r}).(*object.Object)
	if got := callableAdapterCall([]interface{}{cNull}); got != object.Null {
		t.Fatalf("callable(Runnable).call() expected Null, got %v", got)
	}
	cVal := executorsCallableRunnableResult([]interface{}{r, val}).(*object.Object)
	if got := callableAdapterCall([]interface{}{cVal}); got != val {
		t.Fatalf("callable(Runnable, T).call() expected %v, got %v", val, got)
	}
	cPriv := executorsPrivilegedCallable([]interface{}{cVal}).(*object.Object)
	if got := callableAdapterCall([]interface{}{cPriv}); got != val {
		t.Fatalf("privilegedCallable.call() expected %v, got %v", val, got)
	}
}
