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
	"sync/atomic"
	"testing"
	"time"
)

func initCompletableFutureTestEnv() {
	globals.InitGlobals("test")
	classloader.InitMethodArea()
	Load_Util_Concurrent_CompletableFuture()
	Load_Util_Concurrent_Future_State()
	Load_Util_Concurrent_TimeUnit()
	futureStateClinit(nil)
}

func TestCompletableFuture_Registration(t *testing.T) {
	initCompletableFutureTestEnv()

	sigs := []string{
		"java/util/concurrent/CompletableFuture.<clinit>()V",
		"java/util/concurrent/CompletableFuture.<init>()V",
		"java/util/concurrent/CompletableFuture$AltResult.<init>(Ljava/lang/Throwable;)V",
		"java/util/concurrent/CompletableFuture.completedFuture(Ljava/lang/Object;)Ljava/util/concurrent/CompletableFuture;",
		"java/util/concurrent/CompletableFuture.failedFuture(Ljava/lang/Throwable;)Ljava/util/concurrent/CompletableFuture;",
		"java/util/concurrent/CompletableFuture.supplyAsync(Ljava/util/function/Supplier;)Ljava/util/concurrent/CompletableFuture;",
		"java/util/concurrent/CompletableFuture.supplyAsync(Ljava/util/function/Supplier;Ljava/util/concurrent/Executor;)Ljava/util/concurrent/CompletableFuture;",
		"java/util/concurrent/CompletableFuture.runAsync(Ljava/lang/Runnable;)Ljava/util/concurrent/CompletableFuture;",
		"java/util/concurrent/CompletableFuture.join()Ljava/lang/Object;",
		"java/util/concurrent/CompletableFuture.get()Ljava/lang/Object;",
		"java/util/concurrent/CompletableFuture.get(JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;",
		"java/util/concurrent/CompletableFuture.getNow(Ljava/lang/Object;)Ljava/lang/Object;",
		"java/util/concurrent/CompletableFuture.complete(Ljava/lang/Object;)Z",
		"java/util/concurrent/CompletableFuture.completeExceptionally(Ljava/lang/Throwable;)Z",
		"java/util/concurrent/CompletableFuture.cancel(Z)Z",
		"java/util/concurrent/CompletableFuture.isDone()Z",
		"java/util/concurrent/CompletableFuture.isCancelled()Z",
		"java/util/concurrent/CompletableFuture.isCompletedExceptionally()Z",
		"java/util/concurrent/CompletableFuture.thenApply(Ljava/util/function/Function;)Ljava/util/concurrent/CompletableFuture;",
		"java/util/concurrent/CompletableFuture.allOf([Ljava/util/concurrent/CompletableFuture;)Ljava/util/concurrent/CompletableFuture;",
		"java/util/concurrent/CompletableFuture.anyOf([Ljava/util/concurrent/CompletableFuture;)Ljava/util/concurrent/CompletableFuture;",
	}

	for _, sig := range sigs {
		if _, ok := ghelpers.MethodSignatures[sig]; !ok {
			t.Errorf("missing CompletableFuture signature: %s", sig)
		}
	}
}

func TestCompletableFuture_BasicCompletionAndJoin(t *testing.T) {
	initCompletableFutureTestEnv()

	cls := completableFutureClassName
	cf := object.MakeEmptyObjectWithClassName(&cls)
	if res := cfInit([]interface{}{cf}); res != nil {
		t.Fatalf("cfInit failed: %v", res)
	}

	if cfIsDone([]interface{}{cf}).(int64) != types.JavaBoolFalse {
		t.Fatalf("expected new CompletableFuture not done")
	}
	fallback := object.StringObjectFromGoString("fallback")
	if got := cfGetNow([]interface{}{cf, fallback}); got != fallback {
		t.Fatalf("expected fallback from getNow while pending")
	}

	val := object.StringObjectFromGoString("hello-cf")
	if cfComplete([]interface{}{cf, val}).(int64) != types.JavaBoolTrue {
		t.Fatalf("expected first complete() to return true")
	}
	if cfComplete([]interface{}{cf, object.StringObjectFromGoString("ignored")}).(int64) != types.JavaBoolFalse {
		t.Fatalf("expected second complete() to return false")
	}
	if cfIsDone([]interface{}{cf}).(int64) != types.JavaBoolTrue {
		t.Fatalf("expected isDone() == true")
	}
	if cfIsCancelled([]interface{}{cf}).(int64) != types.JavaBoolFalse {
		t.Fatalf("expected isCancelled() == false")
	}
	if cfIsCompletedExceptionally([]interface{}{cf}).(int64) != types.JavaBoolFalse {
		t.Fatalf("expected isCompletedExceptionally() == false")
	}

	gotJoin := cfJoin([]interface{}{cf})
	if gotJoin != val {
		t.Fatalf("join() mismatch: got %v, want %v", gotJoin, val)
	}
	gotGet := cfGet([]interface{}{cf})
	if gotGet != val {
		t.Fatalf("get() mismatch: got %v, want %v", gotGet, val)
	}
	gotNow := cfResultNow([]interface{}{cf})
	if gotNow != val {
		t.Fatalf("resultNow() mismatch: got %v, want %v", gotNow, val)
	}
}

func TestCompletableFuture_CompletedAndFailedFactories(t *testing.T) {
	initCompletableFutureTestEnv()

	v := object.StringObjectFromGoString("done-val")
	cf := cfCompletedFuture([]interface{}{v}).(*object.Object)
	if cfJoin([]interface{}{cf}) != v {
		t.Fatalf("completedFuture join mismatch")
	}

	exCls := "java/lang/IllegalStateException"
	ex := object.MakeEmptyObjectWithClassName(&exCls)
	failed := cfFailedFuture([]interface{}{ex}).(*object.Object)
	if cfIsCompletedExceptionally([]interface{}{failed}).(int64) != types.JavaBoolTrue {
		t.Fatalf("expected failedFuture to be completed exceptionally")
	}
	if gerr, ok := cfJoin([]interface{}{failed}).(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.CompletionException {
		t.Fatalf("expected CompletionException from join(), got %v", gerr)
	}
	if gerr, ok := cfGet([]interface{}{failed}).(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.ExecutionException {
		t.Fatalf("expected ExecutionException from get(), got %v", gerr)
	}
	if cfExceptionNow([]interface{}{failed}) != ex {
		t.Fatalf("expected exceptionNow() to return original exception")
	}

	// Null exception check
	if gerr, ok := cfFailedFuture([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for failedFuture(null), got %v", gerr)
	}
}

func TestCompletableFuture_CancelAndTimeout(t *testing.T) {
	initCompletableFutureTestEnv()

	cf, _ := makeCompletableFutureObject()
	if cfCancel([]interface{}{cf, types.JavaBoolTrue}).(int64) != types.JavaBoolTrue {
		t.Fatalf("expected cancel to return true")
	}
	if cfIsCancelled([]interface{}{cf}).(int64) != types.JavaBoolTrue {
		t.Fatalf("expected isCancelled true")
	}
	if gerr, ok := cfJoin([]interface{}{cf}).(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.CancellationException {
		t.Fatalf("expected CancellationException on join(), got %v", gerr)
	}

	// Timeout on pending future
	cf2, _ := makeCompletableFutureObject()
	msUnit := getTestTimeUnit(t, MILLISECONDS)
	if gerr, ok := cfGetTimeout([]interface{}{cf2, int64(5), msUnit}).(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.TimeoutException {
		t.Fatalf("expected TimeoutException, got %v", gerr)
	}
}

func TestCompletableFuture_SupplyAsyncAndThenApply(t *testing.T) {
	initCompletableFutureTestEnv()

	// Register mock Java Supplier and Function in MTable and hook FuncRunJavaFromG
	supplierCls := "test/CFMockSupplier"
	fnCls := "test/CFMockFunction"
	classloader.MTable[supplierCls+".get()Ljava/lang/Object;"] = classloader.MTentry{
		MType: 'J',
		Meth:  classloader.JmEntry{},
	}
	classloader.MTable[fnCls+".apply(Ljava/lang/Object;)Ljava/lang/Object;"] = classloader.MTentry{
		MType: 'J',
		Meth:  classloader.JmEntry{},
	}
	defer func() {
		delete(classloader.MTable, supplierCls+".get()Ljava/lang/Object;")
		delete(classloader.MTable, fnCls+".apply(Ljava/lang/Object;)Ljava/lang/Object;")
	}()

	var calls atomic.Int32
	gr := globals.GetGlobalRef()
	prev := gr.FuncRunJavaFromG
	defer func() { gr.FuncRunJavaFromG = prev }()
	gr.FuncRunJavaFromG = func(fs *list.List, clName, methName, methType string, args ...any) {
		calls.Add(1)
		fr := fs.Front().Value.(*frames.Frame)
		if clName == supplierCls && methName == "get" {
			time.Sleep(10 * time.Millisecond)
			fr.TOS++
			fr.OpStack[fr.TOS] = frames.GetOpFromAny(object.StringObjectFromGoString("async-result"))
		} else if clName == fnCls && methName == "apply" {
			in := object.GoStringFromStringObject(args[1].(*object.Object))
			fr.TOS++
			fr.OpStack[fr.TOS] = frames.GetOpFromAny(object.StringObjectFromGoString(in + "-mapped"))
		}
	}

	suppObj := object.MakeEmptyObjectWithClassName(&supplierCls)
	fnObj := object.MakeEmptyObjectWithClassName(&fnCls)

	cf1 := cfSupplyAsync([]interface{}{suppObj}).(*object.Object)
	cf2 := cfThenApply([]interface{}{cf1, fnObj}).(*object.Object)

	got := cfJoin([]interface{}{cf2})
	gotObj, ok := got.(*object.Object)
	if !ok || !object.IsStringObject(gotObj) {
		t.Fatalf("expected String result, got %T (%v)", got, got)
	}
	if s := object.GoStringFromStringObject(gotObj); s != "async-result-mapped" {
		t.Fatalf("unexpected chained result: got %q, want %q", s, "async-result-mapped")
	}
	if calls.Load() != 2 {
		t.Fatalf("expected 2 callback invocations, got %d", calls.Load())
	}

	// Null supplier
	if gerr, ok := cfSupplyAsync([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for supplyAsync(null), got %v", gerr)
	}
}

func TestCompletableFuture_SupplierDoesNotRecoverDependentPanic(t *testing.T) {
  initCompletableFutureTestEnv()

  supplierClass := "test/CFDependentPanicSupplier"
  signature := supplierClass + ".get()Ljava/lang/Object;"
  ghelpers.MethodSignatures[signature] = ghelpers.GMeth{GFunction: func([]interface{}) interface{} {
    return object.StringObjectFromGoString("supplier result")
  }}
  defer delete(ghelpers.MethodSignatures, signature)

  supplier := object.MakeEmptyObjectWithClassName(&supplierClass)
  future, state := makeCompletableFutureObject()
  state.addOrRunDependent(nil, func(*list.List) {
    panic("dependent panic")
  })

  var recovered interface{}
  func() {
    defer func() { recovered = recover() }()
    cfRunSupplierIntoFuture(nil, state, supplier)
  }()
  if recovered != "dependent panic" {
    t.Fatalf("dependent panic was swallowed by supplier recovery: got %v", recovered)
  }
  state.mu.Lock()
  status := state.status
  state.mu.Unlock()
  if status != cfStatusNormal || cfIsDone([]interface{}{future}) != types.JavaBoolTrue {
    t.Fatalf("supplier future should remain normally completed after dependent panic, status=%v", status)
  }
}

func TestCompletableFuture_AsyncDispatchFailureCompletesDependent(t *testing.T) {
	initCompletableFutureTestEnv()

	source := cfCompletedFuture(object.StringObjectFromGoString("source")).(*object.Object)
	functionClass := "test/CFRejectedFunction"
	function := object.MakeEmptyObjectWithClassName(&functionClass)
	executorClass := "test/CFRejectedExecutor"
	executor := object.MakeEmptyObjectWithClassName(&executorClass)
	pool := newExecutorServiceState(esModeFixed, 1, 0, nil)
	pool.mu.Lock()
	pool.shutdown = true
	pool.mu.Unlock()
	executor.FieldTable["esState"] = object.Field{Ftype: types.Ref, Fvalue: pool}

	dependent, ok := cfDoThenApply(nil, source, function, executor, true).(*object.Object)
	if !ok || dependent == nil {
		t.Fatalf("expected dependent CompletableFuture, got %T", dependent)
	}
	if cfIsDone([]interface{}{dependent}) != types.JavaBoolTrue {
		t.Fatal("rejected async dispatch left dependent future incomplete")
	}
	if cfIsCompletedExceptionally([]interface{}{dependent}) != types.JavaBoolTrue {
		t.Fatal("expected rejected async dispatch to complete exceptionally")
	}
	if gerr, ok := cfJoin([]interface{}{dependent}).(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.CompletionException {
		t.Fatalf("expected CompletionException from rejected dependent future, got %v", gerr)
	}
}

func TestCompletableFuture_BuiltInExecutorDispatchUsesPoolLifecycle(t *testing.T) {
	initCompletableFutureTestEnv()

	type executorCase struct {
		name       string
		executor   *object.Object
		snapshot   func() (poolSize, activeWorkers int32, terminated bool)
		shutdown   func() interface{}
	}

	esClass := "test/CFExecutorService"
	esObj := object.MakeEmptyObjectWithClassName(&esClass)
	esPool := newExecutorServiceState(esModeFixed, 1, 0, nil)
	esObj.FieldTable["esState"] = object.Field{Ftype: types.Ref, Fvalue: esPool}

	fjpClass := forkJoinPoolClassName
	fjpObj := object.MakeEmptyObjectWithClassName(&fjpClass)
	fjpPool := newForkJoinPoolState(fjpObj, 1, false, false, nil, nil)
	fjpObj.FieldTable["fjpState"] = object.Field{Ftype: types.Ref, Fvalue: fjpPool}

	sesClass := "java/util/concurrent/ScheduledThreadPoolExecutor"
	sesObj := object.MakeEmptyObjectWithClassName(&sesClass)
	sesPool := newScheduledExecutorServiceState(1, nil)
	sesObj.FieldTable["sesState"] = object.Field{Ftype: types.Ref, Fvalue: sesPool}

	cases := []executorCase{
		{
			name:     "ExecutorService",
			executor: esObj,
			snapshot: func() (int32, int32, bool) {
				esPool.mu.Lock()
				defer esPool.mu.Unlock()
				return esPool.poolSize, esPool.activeWorkers, esPool.terminated
			},
			shutdown: func() interface{} { return executorServiceShutdown([]interface{}{esObj}) },
		},
		{
			name:     "ForkJoinPool",
			executor: fjpObj,
			snapshot: func() (int32, int32, bool) {
				fjpPool.mu.Lock()
				defer fjpPool.mu.Unlock()
				return fjpPool.poolSize, fjpPool.activeWorkers, fjpPool.terminated
			},
			shutdown: func() interface{} { return forkJoinPoolShutdown([]interface{}{fjpObj}) },
		},
		{
			name:     "ScheduledExecutorService",
			executor: sesObj,
			snapshot: func() (int32, int32, bool) {
				sesPool.mu.Lock()
				defer sesPool.mu.Unlock()
				return sesPool.poolSize, sesPool.activeWorkers, sesPool.terminated
			},
			shutdown: func() interface{} { return scheduledExecutorServiceShutdown([]interface{}{sesObj}) },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			started := make(chan struct{})
			release := make(chan struct{})
			finished := make(chan struct{})
			if err := cfDispatchOnExecutor(nil, tc.executor, func(*list.List) {
				close(started)
				<-release
				close(finished)
			}); err != nil {
				t.Fatalf("dispatch rejected task: %v", err)
			}
			select {
			case <-started:
			case <-time.After(time.Second):
				t.Fatal("executor did not start dispatched task")
			}

			poolSize, activeWorkers, _ := tc.snapshot()
			if poolSize == 0 || activeWorkers == 0 {
				t.Fatalf("dispatched task is not tracked by pool lifecycle: poolSize=%d activeWorkers=%d", poolSize, activeWorkers)
			}
			if err := tc.shutdown(); err != nil {
				t.Fatalf("executor shutdown failed: %v", err)
			}
			if _, _, terminated := tc.snapshot(); terminated {
				t.Fatal("executor terminated before its dispatched task completed")
			}

			close(release)
			select {
			case <-finished:
			case <-time.After(time.Second):
				t.Fatal("dispatched task did not finish")
			}
			deadline := time.Now().Add(time.Second)
			var terminated bool
			for {
				poolSize, _, terminated = tc.snapshot()
				if terminated {
					if poolSize != 0 {
						t.Fatalf("executor terminated with %d workers still tracked", poolSize)
					}
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("executor did not terminate after dispatched task completed")
				}
				time.Sleep(time.Millisecond)
			}
		})
	}
}

func TestCompletableFuture_WorkerRecoversPanic(t *testing.T) {
	initCompletableFutureTestEnv()

	started := make(chan struct{})
	cfSpawnWorker(func(*list.List, *object.Object) {
		close(started)
		panic("test panic")
	})
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("worker did not start")
	}
}

func TestCompletableFuture_AllOfAndAnyOf(t *testing.T) {
	initCompletableFutureTestEnv()

	c1, s1 := makeCompletableFutureObject()
	c2, s2 := makeCompletableFutureObject()

	arrObj := object.Make1DimRefArray(completableFutureClassName, 2)
	arr := arrObj.FieldTable["value"].Fvalue.([]*object.Object)
	arr[0] = c1
	arr[1] = c2

	all := cfAllOf([]interface{}{arrObj}).(*object.Object)
	anyF := cfAnyOf([]interface{}{arrObj}).(*object.Object)

	go func() {
		time.Sleep(10 * time.Millisecond)
		s1.completeNormal(object.StringObjectFromGoString("first"), nil)
		time.Sleep(10 * time.Millisecond)
		s2.completeNormal(object.StringObjectFromGoString("second"), nil)
	}()

	anyRes := cfJoin([]interface{}{anyF}).(*object.Object)
	if got := object.GoStringFromStringObject(anyRes); got != "first" {
		t.Fatalf("anyOf mismatch: got %q, want %q", got, "first")
	}
	allRes := cfJoin([]interface{}{all})
	if allRes != object.Null {
		t.Fatalf("allOf should complete with null, got %v", allRes)
	}
}
