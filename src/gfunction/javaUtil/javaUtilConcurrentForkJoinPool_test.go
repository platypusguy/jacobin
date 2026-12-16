/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaUtil

import (
	"jacobin/src/classloader"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"runtime"
	"strings"
	"testing"
)

func initFJPTestEnv() {
	resetCommonPoolForTest()
	globals.InitGlobals("test")
	classloader.InitMethodArea()
	Load_Util_Concurrent_TimeUnit()
	Load_Util_Concurrent_ForkJoinTask()
	Load_Util_Concurrent_RecursiveAction()
	Load_Util_Concurrent_ForkJoinPool()
	timeUnitClinit(nil)
}

func makeTestForkJoinPool(t *testing.T, parallelism int64) *object.Object {
	t.Helper()
	poolObj := object.MakeEmptyObjectWithClassName(&forkJoinPoolClassName)
	var ret interface{}
	if parallelism <= 0 {
		ret = forkJoinPoolInitDefault([]interface{}{poolObj})
	} else {
		ret = forkJoinPoolInitParallelism([]interface{}{poolObj, parallelism})
	}
	if ret != nil {
		t.Fatalf("unexpected error initializing ForkJoinPool: %v", ret)
	}
	return poolObj
}

func getTestTimeUnit(t *testing.T, name string) *object.Object {
	t.Helper()
	res := timeUnitValueOfString([]interface{}{object.StringObjectFromGoString(name)})
	obj, ok := res.(*object.Object)
	if !ok || object.IsNull(obj) {
		t.Fatalf("failed to get TimeUnit.%s: %v", name, res)
	}
	return obj
}

func TestForkJoinPoolConstructorsAndParallelism(t *testing.T) {
	initFJPTestEnv()

	// Default constructor
	pDefault := makeTestForkJoinPool(t, 0)
	defer forkJoinPoolShutdown([]interface{}{pDefault})
	expectedDefault := int64(runtime.NumCPU())
	if expectedDefault < 1 {
		expectedDefault = 1
	}
	if got := forkJoinPoolGetParallelism([]interface{}{pDefault}).(int64); got != expectedDefault {
		t.Fatalf("default parallelism: expected %d, got %d", expectedDefault, got)
	}
	if got := forkJoinPoolGetAsyncMode([]interface{}{pDefault}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected default asyncMode false, got %d", got)
	}

	// Explicit parallelism constructor
	p4 := makeTestForkJoinPool(t, 4)
	defer forkJoinPoolShutdown([]interface{}{p4})
	if got := forkJoinPoolGetParallelism([]interface{}{p4}).(int64); got != 4 {
		t.Fatalf("expected parallelism 4, got %d", got)
	}

	// setParallelism
	old := forkJoinPoolSetParallelism([]interface{}{p4, int64(8)}).(int64)
	if old != 4 {
		t.Fatalf("setParallelism expected old=4, got %d", old)
	}
	if got := forkJoinPoolGetParallelism([]interface{}{p4}).(int64); got != 8 {
		t.Fatalf("expected updated parallelism 8, got %d", got)
	}

	// Invalid parallelism values
	for _, bad := range []int64{0, -1, 32768} {
		badObj := object.MakeEmptyObjectWithClassName(&forkJoinPoolClassName)
		res := forkJoinPoolInitParallelism([]interface{}{badObj, bad})
		errBlk, ok := res.(*ghelpers.GErrBlk)
		if !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
			t.Fatalf("expected IllegalArgumentException for parallelism %d, got %v", bad, res)
		}
		resSet := forkJoinPoolSetParallelism([]interface{}{p4, bad})
		errSet, ok := resSet.(*ghelpers.GErrBlk)
		if !ok || errSet.ExceptionType != excNames.IllegalArgumentException {
			t.Fatalf("expected IllegalArgumentException for setParallelism(%d), got %v", bad, resSet)
		}
	}

	// 4-arg constructor with asyncMode = true
	pAsync := object.MakeEmptyObjectWithClassName(&forkJoinPoolClassName)
	if res := forkJoinPoolInitFourArgs([]interface{}{pAsync, int64(2), object.Null, object.Null, types.JavaBoolTrue}); res != nil {
		t.Fatalf("4-arg init failed: %v", res)
	}
	defer forkJoinPoolShutdown([]interface{}{pAsync})
	if got := forkJoinPoolGetAsyncMode([]interface{}{pAsync}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected asyncMode true, got %d", got)
	}
	if got := forkJoinPoolGetFactory([]interface{}{pAsync}); got != object.Null {
		t.Fatalf("expected null factory, got %v", got)
	}
	if got := forkJoinPoolGetUncaughtExceptionHandler([]interface{}{pAsync}); got != object.Null {
		t.Fatalf("expected null handler, got %v", got)
	}

	// 10-arg constructor validation
	secUnit := getTestTimeUnit(t, "SECONDS")
	pTen := object.MakeEmptyObjectWithClassName(&forkJoinPoolClassName)
	if res := forkJoinPoolInitTenArgs([]interface{}{pTen, int64(3), object.Null, object.Null, types.JavaBoolFalse, int64(0), int64(10), int64(1), object.Null, int64(60), secUnit}); res != nil {
		t.Fatalf("10-arg init failed: %v", res)
	}
	defer forkJoinPoolShutdown([]interface{}{pTen})
	if got := forkJoinPoolGetParallelism([]interface{}{pTen}).(int64); got != 3 {
		t.Fatalf("expected parallelism 3, got %d", got)
	}
	// Invalid keepAliveTime <= 0
	pTenBad := object.MakeEmptyObjectWithClassName(&forkJoinPoolClassName)
	resTenBad := forkJoinPoolInitTenArgs([]interface{}{pTenBad, int64(2), object.Null, object.Null, types.JavaBoolFalse, int64(0), int64(10), int64(1), object.Null, int64(0), secUnit})
	if errBlk, ok := resTenBad.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for keepAliveTime=0, got %v", resTenBad)
	}
}

func TestForkJoinPoolCommonPool(t *testing.T) {
	initFJPTestEnv()

	cp1 := forkJoinPoolCommonPool(nil).(*object.Object)
	cp2 := forkJoinPoolCommonPool(nil).(*object.Object)
	if cp1 != cp2 {
		t.Fatalf("commonPool() must return the same singleton instance")
	}

	cpPar := forkJoinPoolGetCommonPoolParallelism(nil).(int64)
	if cpPar < 1 {
		t.Fatalf("expected commonPool parallelism >= 1, got %d", cpPar)
	}

	// shutdown() and shutdownNow() must have no effect on commonPool
	forkJoinPoolShutdown([]interface{}{cp1})
	if got := forkJoinPoolIsShutdown([]interface{}{cp1}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("commonPool must not become shut down after shutdown()")
	}
	rem := forkJoinPoolShutdownNow([]interface{}{cp1}).(*object.Object)
	if got := forkJoinPoolIsShutdown([]interface{}{cp1}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("commonPool must not become shut down after shutdownNow()")
	}
	elems, err := GetArrayListFromObject(rem)
	if err != nil || len(elems) != 0 {
		t.Fatalf("expected empty list from commonPool.shutdownNow(), got %v, err=%v", elems, err)
	}
}

func TestForkJoinPoolLifecycleAndRejection(t *testing.T) {
	initFJPTestEnv()

	pool := makeTestForkJoinPool(t, 2)
	if got := forkJoinPoolIsShutdown([]interface{}{pool}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("new pool should not be shut down")
	}
	if got := forkJoinPoolIsTerminated([]interface{}{pool}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("new pool should not be terminated")
	}
	if got := forkJoinPoolIsQuiescent([]interface{}{pool}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("new idle pool should be quiescent")
	}

	// toString
	strObj := forkJoinPoolToString([]interface{}{pool}).(*object.Object)
	s := object.GoStringFromStringObject(strObj)
	if !strings.Contains(s, "ForkJoinPool") || !strings.Contains(s, "Running") || !strings.Contains(s, "parallelism = 2") {
		t.Fatalf("unexpected toString: %s", s)
	}

	// Submit and invoke a RecursiveAction
	taskObj := object.MakeEmptyObjectWithClassName(&recursiveActionClassName)
	recursiveActionInit([]interface{}{taskObj})
	res := forkJoinPoolInvoke([]interface{}{pool, taskObj})
	if res != object.Null {
		t.Fatalf("expected null result for RecursiveAction, got %v", res)
	}
	if got := forkJoinTaskIsDone([]interface{}{taskObj}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected task to be done")
	}

	// Shutdown and awaitTermination
	forkJoinPoolShutdown([]interface{}{pool})
	if got := forkJoinPoolIsShutdown([]interface{}{pool}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected pool to be shut down")
	}
	secUnit := getTestTimeUnit(t, "SECONDS")
	terminated := forkJoinPoolAwaitTermination([]interface{}{pool, int64(5), secUnit}).(int64)
	if terminated != types.JavaBoolTrue {
		t.Fatalf("expected awaitTermination to return true")
	}
	if got := forkJoinPoolIsTerminated([]interface{}{pool}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected pool to be terminated")
	}

	// Submitting after shutdown must throw RejectedExecutionException
	task2 := object.MakeEmptyObjectWithClassName(&recursiveActionClassName)
	recursiveActionInit([]interface{}{task2})
	rej := forkJoinPoolExecuteTask([]interface{}{pool, task2})
	errBlk, ok := rej.(*ghelpers.GErrBlk)
	if !ok || errBlk.ExceptionType != excNames.RejectedExecutionException {
		t.Fatalf("expected RejectedExecutionException after shutdown, got %v", rej)
	}

	// toString after termination
	strTerm := object.GoStringFromStringObject(forkJoinPoolToString([]interface{}{pool}).(*object.Object))
	if !strings.Contains(strTerm, "Terminated") {
		t.Fatalf("expected Terminated in toString, got %s", strTerm)
	}
}

func TestForkJoinPoolNullChecks(t *testing.T) {
	initFJPTestEnv()

	pool := makeTestForkJoinPool(t, 2)
	defer forkJoinPoolShutdown([]interface{}{pool})

	cases := []struct {
		name string
		res  interface{}
	}{
		{"invoke null task", forkJoinPoolInvoke([]interface{}{pool, object.Null})},
		{"execute null task", forkJoinPoolExecuteTask([]interface{}{pool, object.Null})},
		{"execute null runnable", forkJoinPoolExecuteRunnable([]interface{}{pool, object.Null})},
		{"submit null runnable", forkJoinPoolSubmitRunnable([]interface{}{pool, object.Null})},
		{"submit null callable", forkJoinPoolSubmitCallable([]interface{}{pool, object.Null})},
		{"drainTasksTo null", forkJoinPoolDrainTasksTo([]interface{}{pool, object.Null})},
		{"getParallelism null self", forkJoinPoolGetParallelism([]interface{}{object.Null})},
		{"shutdown null self", forkJoinPoolShutdown([]interface{}{object.Null})},
	}

	for _, tc := range cases {
		errBlk, ok := tc.res.(*ghelpers.GErrBlk)
		if !ok || errBlk.ExceptionType != excNames.NullPointerException {
			t.Fatalf("%s: expected NullPointerException, got %v", tc.name, tc.res)
		}
	}
}

func TestForkJoinPoolAwaitQuiescenceAndClose(t *testing.T) {
	initFJPTestEnv()

	pool := makeTestForkJoinPool(t, 2)
	msUnit := getTestTimeUnit(t, "MILLISECONDS")
	if got := forkJoinPoolAwaitQuiescence([]interface{}{pool, int64(500), msUnit}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected idle pool awaitQuiescence=true, got %d", got)
	}

	if res := forkJoinPoolClose([]interface{}{pool}); res != nil {
		t.Fatalf("unexpected error from close(): %v", res)
	}
	if got := forkJoinPoolIsTerminated([]interface{}{pool}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected pool terminated after close()")
	}
}
