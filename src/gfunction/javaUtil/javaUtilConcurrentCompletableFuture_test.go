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
