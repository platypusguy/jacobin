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
	"time"
)

func initECSTestEnv() {
	globals.InitGlobals("test")
	classloader.InitMethodArea()
	Load_Util_ArrayList()
	Load_Util_LinkedList()
	Load_Util_Iterator()
	Load_Util_Concurrent_TimeUnit()
	Load_Util_Concurrent_ArrayBlockingQueue()
	Load_Util_Concurrent_LinkedBlockingQueue()
	Load_Util_Concurrent_ForkJoinTask()
	Load_Util_Concurrent_ForkJoinPool()
	Load_Util_Concurrent_Callable()
	Load_Util_Concurrent_Executor()
	Load_Util_Concurrent_ExecutorService()
	Load_Util_Concurrent_Future()
	Load_Util_Concurrent_Future_State()
	Load_Util_Concurrent_FutureTask()
	Load_Util_Concurrent_ThreadFactory()
	Load_Util_Concurrent_ScheduledExecutorService()
	Load_Util_Concurrent_Executors()
	Load_Util_Concurrent_ExecutorCompletionService()
	timeUnitClinit(nil)
}

func TestExecutorCompletionServiceMethodSignatures(t *testing.T) {
	initECSTestEnv()

	expected := []struct {
		sig          string
		paramSlots   int
		needsContext bool
	}{
		{"java/util/concurrent/ExecutorCompletionService.<clinit>()V", 0, false},
		{"java/util/concurrent/ExecutorCompletionService.<init>(Ljava/util/concurrent/Executor;)V", 1, false},
		{"java/util/concurrent/ExecutorCompletionService.<init>(Ljava/util/concurrent/Executor;Ljava/util/concurrent/BlockingQueue;)V", 2, false},
		{"java/util/concurrent/ExecutorCompletionService.submit(Ljava/util/concurrent/Callable;)Ljava/util/concurrent/Future;", 1, true},
		{"java/util/concurrent/ExecutorCompletionService.submit(Ljava/lang/Runnable;Ljava/lang/Object;)Ljava/util/concurrent/Future;", 2, true},
		{"java/util/concurrent/ExecutorCompletionService.take()Ljava/util/concurrent/Future;", 0, true},
		{"java/util/concurrent/ExecutorCompletionService.poll()Ljava/util/concurrent/Future;", 0, true},
		{"java/util/concurrent/ExecutorCompletionService.poll(JLjava/util/concurrent/TimeUnit;)Ljava/util/concurrent/Future;", 2, true},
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

func TestExecutorCompletionServiceConstructorsAndNullChecks(t *testing.T) {
	initECSTestEnv()

	es := executorsNewFixedThreadPool([]interface{}{int64(2)}).(*object.Object)
	defer executorServiceClose([]interface{}{es})
	q := makeArrayBlockingQueueTestObj(t, 4, false)

	// Null executor -> NullPointerException
	ecs1 := object.MakeEmptyObjectWithClassName(&executorCompletionServiceClassName)
	if errBlk, ok := ecsInitExecutor([]interface{}{ecs1, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException for null executor, got %v", errBlk)
	}

	// Null queue -> NullPointerException
	ecs2 := object.MakeEmptyObjectWithClassName(&executorCompletionServiceClassName)
	if errBlk, ok := ecsInitExecutorQueue([]interface{}{ecs2, es, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException for null completionQueue, got %v", errBlk)
	}

	// Null executor with valid queue -> NullPointerException
	ecs3 := object.MakeEmptyObjectWithClassName(&executorCompletionServiceClassName)
	if errBlk, ok := ecsInitExecutorQueue([]interface{}{ecs3, object.Null, q}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException for null executor with queue, got %v", errBlk)
	}

	// Valid init, then null task checks
	ecs := object.MakeEmptyObjectWithClassName(&executorCompletionServiceClassName)
	if err := ecsInitExecutor([]interface{}{ecs, es}); err != nil {
		t.Fatalf("ecsInitExecutor failed: %v", err)
	}
	if errBlk, ok := ecsSubmitCallable([]interface{}{ecs, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException on submit(null Callable)")
	}
	if errBlk, ok := ecsSubmitRunnableResult([]interface{}{ecs, object.Null, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException on submit(null Runnable, V)")
	}
}

func TestExecutorCompletionServiceSubmitTakePollAndCustomQueue(t *testing.T) {
	initECSTestEnv()

	es := executorsNewFixedThreadPool([]interface{}{int64(3)}).(*object.Object)
	defer executorServiceClose([]interface{}{es})

	customQ := makeArrayBlockingQueueTestObj(t, 8, false)
	ecs := object.MakeEmptyObjectWithClassName(&executorCompletionServiceClassName)
	if err := ecsInitExecutorQueue([]interface{}{ecs, es, customQ}); err != nil {
		t.Fatalf("ecsInitExecutorQueue failed: %v", err)
	}

	msUnit := getTestTimeUnit(t, MILLISECONDS)

	// Initially empty
	if got := ecsPoll([]interface{}{ecs}); got != object.Null {
		t.Fatalf("expected poll()=Null when no tasks submitted, got %v", got)
	}
	if got := ecsPollTimeout([]interface{}{ecs, int64(20), msUnit}); got != object.Null {
		t.Fatalf("expected poll(timeout)=Null when no tasks submitted, got %v", got)
	}

	// Submit Callable and Runnable+result tasks
	runClass := "java/lang/Runnable"
	r := object.MakeEmptyObjectWithClassName(&runClass)

	v1 := object.StringObjectFromGoString("callable-1")
	v2 := object.StringObjectFromGoString("runnable-2")
	v3 := object.StringObjectFromGoString("callable-3")

	c1 := executorsCallableRunnableResult([]interface{}{r, v1}).(*object.Object)
	c3 := executorsCallableRunnableResult([]interface{}{r, v3}).(*object.Object)

	f1 := ecsSubmitCallable([]interface{}{ecs, c1}).(*object.Object)
	f2 := ecsSubmitRunnableResult([]interface{}{ecs, r, v2}).(*object.Object)
	f3 := ecsSubmitCallable([]interface{}{ecs, c3}).(*object.Object)

	// Take all 3 completed futures
	seen := make(map[string]bool)
	for i := 0; i < 3; i++ {
		fut := ecsTake([]interface{}{ecs}).(*object.Object)
		if got := executorFutureIsDone([]interface{}{fut}).(int64); got != types.JavaBoolTrue {
			t.Fatalf("future returned by take() must be done")
		}
		res := executorFutureGet([]interface{}{fut}).(*object.Object)
		seen[object.GoStringFromStringObject(res)] = true
	}

	if !seen["callable-1"] || !seen["runnable-2"] || !seen["callable-3"] {
		t.Fatalf("missing expected results, got %v", seen)
	}
	if f1 == nil || f2 == nil || f3 == nil {
		t.Fatalf("submitted futures must be non-nil")
	}

	// Custom queue should now be empty
	if got := bqIsEmpty([]interface{}{customQ}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected custom completion queue to be empty after taking all 3 futures")
	}

	// Poll with timeout succeeds when task completes
	v4 := object.StringObjectFromGoString("timed-4")
	_ = ecsSubmitRunnableResult([]interface{}{ecs, r, v4})
	f4 := ecsPollTimeout([]interface{}{ecs, int64(2000), msUnit}).(*object.Object)
	if f4 == object.Null {
		t.Fatalf("expected poll(timeout) to return completed future")
	}
	if got := executorFutureGet([]interface{}{f4}); got != v4 {
		t.Fatalf("expected result v4, got %v", got)
	}
}

func TestExecutorCompletionServiceShutdownRejectionCancelAndForkJoinPool(t *testing.T) {
	initECSTestEnv()

	// Test RejectedExecutionException after shutdown
	es := executorsNewSingleThreadExecutor(nil).(*object.Object)
	ecs := object.MakeEmptyObjectWithClassName(&executorCompletionServiceClassName)
	if err := ecsInitExecutor([]interface{}{ecs, es}); err != nil {
		t.Fatalf("init failed: %v", err)
	}
	executorServiceShutdown([]interface{}{es})

	runClass := "java/lang/Runnable"
	r := object.MakeEmptyObjectWithClassName(&runClass)
	c := executorsCallableRunnableResult([]interface{}{r, object.StringObjectFromGoString("nope")}).(*object.Object)
	if errBlk, ok := ecsSubmitCallable([]interface{}{ecs, c}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.RejectedExecutionException {
		t.Fatalf("expected RejectedExecutionException after shutdown, got %v", errBlk)
	}
	if got := ecsPoll([]interface{}{ecs}); got != object.Null {
		t.Fatalf("expected completion queue empty after rejected submission")
	}

	// Test cancellation enqueues cancelled future on completionQueue
	es2 := executorsNewSingleThreadExecutor(nil).(*object.Object)
	defer executorServiceClose([]interface{}{es2})
	ecs2 := object.MakeEmptyObjectWithClassName(&executorCompletionServiceClassName)
	ecsInitExecutor([]interface{}{ecs2, es2})

	// Block the single worker briefly so the second task can be cancelled while queued
	blockDone := make(chan struct{})
	poolState, _ := getExecutorServiceState(es2)
	blockerFut, blockerSt := makeExecutorFutureObject(esTaskKindGoFunc, nil, object.Null, poolState)
	blockerSt.goFn = func(_ *list.List) { <-blockDone }
	poolState.enqueueFuture(blockerFut)

	queuedFut := ecsSubmitRunnableResult([]interface{}{ecs2, r, object.StringObjectFromGoString("cancel-me")}).(*object.Object)
	if cancelled := executorFutureCancel([]interface{}{queuedFut, types.JavaBoolTrue}).(int64); cancelled != types.JavaBoolTrue {
		close(blockDone)
		t.Fatalf("expected cancel to return true")
	}
	close(blockDone)

	takenCancelled := ecsTake([]interface{}{ecs2}).(*object.Object)
	if takenCancelled != queuedFut {
		t.Fatalf("expected cancelled future to be enqueued into completionQueue")
	}
	if isCanc := executorFutureIsCancelled([]interface{}{takenCancelled}).(int64); isCanc != types.JavaBoolTrue {
		t.Fatalf("expected isCancelled=true on cancelled future")
	}

	// Test with ForkJoinPool as Executor
	fjp := object.MakeEmptyObjectWithClassName(&forkJoinPoolClassName)
	forkJoinPoolInitParallelism([]interface{}{fjp, int64(2)})
	defer forkJoinPoolClose([]interface{}{fjp})

	ecsFJP := object.MakeEmptyObjectWithClassName(&executorCompletionServiceClassName)
	if err := ecsInitExecutor([]interface{}{ecsFJP, fjp}); err != nil {
		t.Fatalf("ecs with ForkJoinPool init failed: %v", err)
	}
	expectedFJP := object.StringObjectFromGoString("fjp-done")
	_ = ecsSubmitRunnableResult([]interface{}{ecsFJP, r, expectedFJP})
	msUnit := getTestTimeUnit(t, MILLISECONDS)
	gotFJPFut := ecsPollTimeout([]interface{}{ecsFJP, int64(2000), msUnit}).(*object.Object)
	if gotFJPFut == object.Null {
		t.Fatalf("expected ForkJoinPool task to complete")
	}
	if got := executorFutureGet([]interface{}{gotFJPFut}); got != expectedFJP {
		t.Fatalf("expected %v from ForkJoinPool task, got %v", expectedFJP, got)
	}

	// Test take() interruption
	th, fs := makeTestThreadAndFS(9002)
	go func() {
		time.Sleep(20 * time.Millisecond)
		interruptThreadObject(th)
	}()
  if errBlk, ok := ecsTake([]interface{}{fs, ecsFJP}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.InterruptedException {
    t.Fatalf("expected InterruptedException on ecs.take(), got %v", errBlk)
  }
}

func TestExecutorFutureCancelPassesFrameStackToCustomCompletionQueue(t *testing.T) {
  initECSTestEnv()

  const customQueueClass = "TestCustomCompletionQueue"
  className := customQueueClass
  methodSig := customQueueClass + ".add(Ljava/lang/Object;)Z"
  var gotFS *list.List
  ghelpers.MethodSignatures[methodSig] = ghelpers.GMeth{
    ParamSlots:   1,
    NeedsContext: true,
    GFunction: func(params []interface{}) interface{} {
      gotFS, _ = params[0].(*list.List)
      return types.JavaBoolTrue
    },
  }
  defer delete(ghelpers.MethodSignatures, methodSig)

  queue := object.MakeEmptyObjectWithClassName(&className)
  fut, futState := makeExecutorFutureObject(esTaskKindRunnable, nil, object.Null, nil)
  futState.onDone = func(doneFS *list.List) {
    ecsAddCompletedFuture(queue, fut, doneFS)
  }
  fs := list.New()
  if got := executorFutureCancel([]interface{}{fs, fut, types.JavaBoolTrue}); got != types.JavaBoolTrue {
    t.Fatalf("expected cancel=true, got %v", got)
  }
  if gotFS != fs {
    t.Fatalf("custom completion queue received frame stack %p, expected %p", gotFS, fs)
  }
}
