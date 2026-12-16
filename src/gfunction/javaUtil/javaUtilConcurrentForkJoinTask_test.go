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
	"jacobin/src/stringPool"
	"jacobin/src/types"
	"sync/atomic"
	"testing"
	"time"
)

func makeTestForkJoinTask(t *testing.T) *object.Object {
	t.Helper()
	obj := object.MakeEmptyObjectWithClassName(&forkJoinTaskClassName)
	if ret := forkJoinTaskInit([]interface{}{obj}); ret != nil {
		t.Fatalf("forkJoinTaskInit failed: %v", ret)
	}
	return obj
}

func makeTestFrameStack(tid int) *list.List {
	fs := frames.CreateFrameStack()
	fr := frames.CreateFrame(8)
	fr.Thread = tid
	fr.ClName = forkJoinTaskClassName
	fr.MethName = "test"
	fr.MethType = "()V"
	_ = frames.PushFrame(fs, fr)
	return fs
}

func registerTestThread(tid int, interrupted bool) *object.Object {
	thClass := "java/lang/Thread"
	thObj := object.MakeEmptyObjectWithClassName(&thClass)
	flag := types.JavaBoolFalse
	if interrupted {
		flag = types.JavaBoolTrue
	}
	thObj.FieldTable["interrupted"] = object.Field{Ftype: types.Int, Fvalue: flag}
	gr := globals.GetGlobalRef()
	gr.ThreadLock.Lock()
	gr.Threads[tid] = thObj
	gr.ThreadLock.Unlock()
	return thObj
}

func unregisterTestThread(tid int) {
	gr := globals.GetGlobalRef()
	gr.ThreadLock.Lock()
	delete(gr.Threads, tid)
	gr.ThreadLock.Unlock()
}

func resetCommonPoolForTest() {
	fjpCommonMu.Lock()
	st := fjpCommonState
	fjpCommonPoolObj = nil
	fjpCommonState = nil
	fjpCommonMu.Unlock()
	if st == nil {
		return
	}
	st.mu.Lock()
	st.shutdown = true
	st.cond.Broadcast()
	for st.poolSize > 0 {
		st.cond.Wait()
	}
	st.mu.Unlock()
}

func assertGErrBlk(t *testing.T, res interface{}, expectedExc int, context string) {
	t.Helper()
	errBlk, ok := res.(*ghelpers.GErrBlk)
	if !ok {
		t.Fatalf("%s: expected *ghelpers.GErrBlk(%d), got %T (%v)", context, expectedExc, res, res)
	}
	if errBlk.ExceptionType != expectedExc {
		t.Fatalf("%s: expected exception %d, got %d (%s)", context, expectedExc, errBlk.ExceptionType, errBlk.ErrMsg)
	}
}

func TestForkJoinTaskMethodSignaturesRegistered(t *testing.T) {
	initFJPTestEnv()

	expected := []struct {
		sig          string
		paramSlots   int
		needsContext bool
	}{
		{"java/util/concurrent/ForkJoinTask.<clinit>()V", 0, false},
		{"java/util/concurrent/ForkJoinTask.<init>()V", 0, false},
		{"java/util/concurrent/ForkJoinTask.fork()Ljava/util/concurrent/ForkJoinTask;", 0, true},
		{"java/util/concurrent/ForkJoinTask.join()Ljava/lang/Object;", 0, true},
		{"java/util/concurrent/ForkJoinTask.invoke()Ljava/lang/Object;", 0, true},
		{"java/util/concurrent/ForkJoinTask.invokeAll(Ljava/util/concurrent/ForkJoinTask;Ljava/util/concurrent/ForkJoinTask;)V", 2, true},
		{"java/util/concurrent/ForkJoinTask.invokeAll([Ljava/util/concurrent/ForkJoinTask;)V", 1, true},
		{"java/util/concurrent/ForkJoinTask.invokeAll(Ljava/util/Collection;)Ljava/util/Collection;", 1, true},
		{"java/util/concurrent/ForkJoinTask.cancel(Z)Z", 1, false},
		{"java/util/concurrent/ForkJoinTask.isDone()Z", 0, false},
		{"java/util/concurrent/ForkJoinTask.isCancelled()Z", 0, false},
		{"java/util/concurrent/ForkJoinTask.isCompletedAbnormally()Z", 0, false},
		{"java/util/concurrent/ForkJoinTask.isCompletedNormally()Z", 0, false},
		{"java/util/concurrent/ForkJoinTask.getException()Ljava/lang/Throwable;", 0, false},
		{"java/util/concurrent/ForkJoinTask.exceptionNow()Ljava/lang/Throwable;", 0, false},
		{"java/util/concurrent/ForkJoinTask.resultNow()Ljava/lang/Object;", 0, false},
		{"java/util/concurrent/ForkJoinTask.complete(Ljava/lang/Object;)V", 1, false},
		{"java/util/concurrent/ForkJoinTask.completeExceptionally(Ljava/lang/Throwable;)V", 1, false},
		{"java/util/concurrent/ForkJoinTask.quietlyComplete()V", 0, false},
		{"java/util/concurrent/ForkJoinTask.get()Ljava/lang/Object;", 0, true},
		{"java/util/concurrent/ForkJoinTask.get(JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;", 2, true},
		{"java/util/concurrent/ForkJoinTask.quietlyJoin()V", 0, true},
		{"java/util/concurrent/ForkJoinTask.quietlyInvoke()V", 0, true},
		{"java/util/concurrent/ForkJoinTask.quietlyJoin(JLjava/util/concurrent/TimeUnit;)Z", 2, true},
		{"java/util/concurrent/ForkJoinTask.quietlyJoinUninterruptibly(JLjava/util/concurrent/TimeUnit;)Z", 2, true},
		{"java/util/concurrent/ForkJoinTask.helpQuiesce()V", 0, true},
		{"java/util/concurrent/ForkJoinTask.reinitialize()V", 0, false},
		{"java/util/concurrent/ForkJoinTask.getPool()Ljava/util/concurrent/ForkJoinPool;", 0, true},
		{"java/util/concurrent/ForkJoinTask.inForkJoinPool()Z", 0, true},
		{"java/util/concurrent/ForkJoinTask.tryUnfork()Z", 0, false},
		{"java/util/concurrent/ForkJoinTask.getQueuedTaskCount()I", 0, true},
		{"java/util/concurrent/ForkJoinTask.getSurplusQueuedTaskCount()I", 0, true},
		{"java/util/concurrent/ForkJoinTask.peekNextLocalTask()Ljava/util/concurrent/ForkJoinTask;", 0, true},
		{"java/util/concurrent/ForkJoinTask.pollNextLocalTask()Ljava/util/concurrent/ForkJoinTask;", 0, true},
		{"java/util/concurrent/ForkJoinTask.pollTask()Ljava/util/concurrent/ForkJoinTask;", 0, true},
		{"java/util/concurrent/ForkJoinTask.pollSubmission()Ljava/util/concurrent/ForkJoinTask;", 0, true},
		{"java/util/concurrent/ForkJoinTask.getForkJoinTaskTag()S", 0, false},
		{"java/util/concurrent/ForkJoinTask.setForkJoinTaskTag(S)S", 1, false},
		{"java/util/concurrent/ForkJoinTask.compareAndSetForkJoinTaskTag(SS)Z", 2, false},
		{"java/util/concurrent/ForkJoinTask.adapt(Ljava/lang/Runnable;)Ljava/util/concurrent/ForkJoinTask;", 1, false},
		{"java/util/concurrent/ForkJoinTask.adapt(Ljava/lang/Runnable;Ljava/lang/Object;)Ljava/util/concurrent/ForkJoinTask;", 2, false},
		{"java/util/concurrent/ForkJoinTask.adapt(Ljava/util/concurrent/Callable;)Ljava/util/concurrent/ForkJoinTask;", 1, false},
		{"java/util/concurrent/ForkJoinTask.adaptInterruptible(Ljava/util/concurrent/Callable;)Ljava/util/concurrent/ForkJoinTask;", 1, false},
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
		if gm.GFunction == nil {
			t.Errorf("%s: GFunction is nil", tc.sig)
		}
	}
}

func TestForkJoinTaskHelpers(t *testing.T) {
	initFJPTestEnv()

	// fjtExtractFsAndArgs
	fs := makeTestFrameStack(777)
	gotFs, gotArgs := fjtExtractFsAndArgs([]interface{}{fs, "a", "b"})
	if gotFs != fs || len(gotArgs) != 2 || gotArgs[0] != "a" || gotArgs[1] != "b" {
		t.Fatalf("fjtExtractFsAndArgs with fs failed: fs=%v args=%v", gotFs, gotArgs)
	}
	gotFs, gotArgs = fjtExtractFsAndArgs([]interface{}{"only"})
	if gotFs != nil || len(gotArgs) != 1 || gotArgs[0] != "only" {
		t.Fatalf("fjtExtractFsAndArgs without fs failed: fs=%v args=%v", gotFs, gotArgs)
	}
	gotFs, gotArgs = fjtExtractFsAndArgs(nil)
	if gotFs != nil || len(gotArgs) != 0 {
		t.Fatalf("fjtExtractFsAndArgs(nil) failed: fs=%v args=%v", gotFs, gotArgs)
	}

	// fjtCurrentThreadID
	if _, ok := fjtCurrentThreadID(nil); ok {
		t.Fatalf("expected false for nil fs")
	}
	emptyFs := frames.CreateFrameStack()
	if _, ok := fjtCurrentThreadID(emptyFs); ok {
		t.Fatalf("expected false for empty fs")
	}
	badFs := list.New()
	badFs.PushFront("not-a-frame")
	if _, ok := fjtCurrentThreadID(badFs); ok {
		t.Fatalf("expected false for non-frame front element")
	}
	if tid, ok := fjtCurrentThreadID(fs); !ok || tid != 777 {
		t.Fatalf("expected tid=777, got %d (ok=%v)", tid, ok)
	}

	// getOrInitForkJoinTaskState
	if _, err := getOrInitForkJoinTaskState(nil); err == nil {
		t.Fatalf("expected NPE for nil object")
	}
	if _, err := getOrInitForkJoinTaskState(object.Null); err == nil {
		t.Fatalf("expected NPE for object.Null")
	}
	obj := object.MakeEmptyObjectWithClassName(&forkJoinTaskClassName)
	st1, err := getOrInitForkJoinTaskState(obj)
	if err != nil || st1 == nil {
		t.Fatalf("getOrInitForkJoinTaskState failed: %v", err)
	}
	st2, err := getOrInitForkJoinTaskState(obj)
	if err != nil || st2 != st1 {
		t.Fatalf("expected idempotent state pointer")
	}
}

func TestForkJoinTaskInitAndNullSelfValidation(t *testing.T) {
	initFJPTestEnv()

	assertGErrBlk(t, forkJoinTaskInit(nil), excNames.NullPointerException, "init(nil)")
	assertGErrBlk(t, forkJoinTaskInit([]interface{}{object.Null}), excNames.NullPointerException, "init(null)")
	assertGErrBlk(t, forkJoinTaskInit([]interface{}{int64(5)}), excNames.NullPointerException, "init(non-obj)")

	assertGErrBlk(t, forkJoinTaskFork(nil), excNames.NullPointerException, "fork(nil)")
	assertGErrBlk(t, forkJoinTaskFork([]interface{}{object.Null}), excNames.NullPointerException, "fork(null)")

	assertGErrBlk(t, forkJoinTaskJoin(nil), excNames.NullPointerException, "join(nil)")
	assertGErrBlk(t, forkJoinTaskJoin([]interface{}{object.Null}), excNames.NullPointerException, "join(null)")

	assertGErrBlk(t, forkJoinTaskInvoke(nil), excNames.NullPointerException, "invoke(nil)")
	assertGErrBlk(t, forkJoinTaskInvoke([]interface{}{object.Null}), excNames.NullPointerException, "invoke(null)")

	assertGErrBlk(t, forkJoinTaskCancel(nil), excNames.NullPointerException, "cancel(nil)")
	assertGErrBlk(t, forkJoinTaskCancel([]interface{}{object.Null, types.JavaBoolTrue}), excNames.NullPointerException, "cancel(null)")

	assertGErrBlk(t, forkJoinTaskIsDone(nil), excNames.NullPointerException, "isDone(nil)")
	assertGErrBlk(t, forkJoinTaskIsDone([]interface{}{object.Null}), excNames.NullPointerException, "isDone(null)")

	assertGErrBlk(t, forkJoinTaskIsCancelled(nil), excNames.NullPointerException, "isCancelled(nil)")
	assertGErrBlk(t, forkJoinTaskIsCancelled([]interface{}{object.Null}), excNames.NullPointerException, "isCancelled(null)")

	assertGErrBlk(t, forkJoinTaskIsCompletedAbnormally(nil), excNames.NullPointerException, "isCompletedAbnormally(nil)")
	assertGErrBlk(t, forkJoinTaskIsCompletedAbnormally([]interface{}{object.Null}), excNames.NullPointerException, "isCompletedAbnormally(null)")

	assertGErrBlk(t, forkJoinTaskIsCompletedNormally(nil), excNames.NullPointerException, "isCompletedNormally(nil)")
	assertGErrBlk(t, forkJoinTaskIsCompletedNormally([]interface{}{object.Null}), excNames.NullPointerException, "isCompletedNormally(null)")

	assertGErrBlk(t, forkJoinTaskGetException(nil), excNames.NullPointerException, "getException(nil)")
	assertGErrBlk(t, forkJoinTaskGetException([]interface{}{object.Null}), excNames.NullPointerException, "getException(null)")

	assertGErrBlk(t, forkJoinTaskExceptionNow(nil), excNames.NullPointerException, "exceptionNow(nil)")
	assertGErrBlk(t, forkJoinTaskExceptionNow([]interface{}{object.Null}), excNames.NullPointerException, "exceptionNow(null)")

	assertGErrBlk(t, forkJoinTaskResultNow(nil), excNames.NullPointerException, "resultNow(nil)")
	assertGErrBlk(t, forkJoinTaskResultNow([]interface{}{object.Null}), excNames.NullPointerException, "resultNow(null)")

	assertGErrBlk(t, forkJoinTaskComplete([]interface{}{object.Null}), excNames.IllegalArgumentException, "complete(1 arg)")
	assertGErrBlk(t, forkJoinTaskComplete([]interface{}{object.Null, object.Null}), excNames.NullPointerException, "complete(null self)")

	assertGErrBlk(t, forkJoinTaskCompleteExceptionally([]interface{}{object.Null}), excNames.IllegalArgumentException, "completeExceptionally(1 arg)")
	assertGErrBlk(t, forkJoinTaskCompleteExceptionally([]interface{}{object.Null, object.Null}), excNames.NullPointerException, "completeExceptionally(null self)")

	assertGErrBlk(t, forkJoinTaskQuietlyComplete(nil), excNames.NullPointerException, "quietlyComplete(nil)")
	assertGErrBlk(t, forkJoinTaskQuietlyComplete([]interface{}{object.Null}), excNames.NullPointerException, "quietlyComplete(null)")

	assertGErrBlk(t, forkJoinTaskGet(nil), excNames.NullPointerException, "get(nil)")
	assertGErrBlk(t, forkJoinTaskGet([]interface{}{object.Null}), excNames.NullPointerException, "get(null)")

	assertGErrBlk(t, forkJoinTaskQuietlyJoin(nil), excNames.NullPointerException, "quietlyJoin(nil)")
	assertGErrBlk(t, forkJoinTaskQuietlyJoin([]interface{}{object.Null}), excNames.NullPointerException, "quietlyJoin(null)")

	assertGErrBlk(t, forkJoinTaskQuietlyInvoke(nil), excNames.NullPointerException, "quietlyInvoke(nil)")
	assertGErrBlk(t, forkJoinTaskQuietlyInvoke([]interface{}{object.Null}), excNames.NullPointerException, "quietlyInvoke(null)")

	assertGErrBlk(t, forkJoinTaskReinitialize(nil), excNames.NullPointerException, "reinitialize(nil)")
	assertGErrBlk(t, forkJoinTaskReinitialize([]interface{}{object.Null}), excNames.NullPointerException, "reinitialize(null)")

	assertGErrBlk(t, forkJoinTaskTryUnfork(nil), excNames.NullPointerException, "tryUnfork(nil)")
	assertGErrBlk(t, forkJoinTaskTryUnfork([]interface{}{object.Null}), excNames.NullPointerException, "tryUnfork(null)")

	assertGErrBlk(t, forkJoinTaskGetTag(nil), excNames.NullPointerException, "getTag(nil)")
	assertGErrBlk(t, forkJoinTaskGetTag([]interface{}{object.Null}), excNames.NullPointerException, "getTag(null)")

	assertGErrBlk(t, forkJoinTaskSetTag([]interface{}{object.Null}), excNames.IllegalArgumentException, "setTag(1 arg)")
	assertGErrBlk(t, forkJoinTaskSetTag([]interface{}{object.Null, int64(1)}), excNames.NullPointerException, "setTag(null self)")
	task := makeTestForkJoinTask(t)
	assertGErrBlk(t, forkJoinTaskSetTag([]interface{}{task, "bad"}), excNames.IllegalArgumentException, "setTag(invalid tag)")

	assertGErrBlk(t, forkJoinTaskCompareAndSetTag([]interface{}{task, int64(0)}), excNames.IllegalArgumentException, "casTag(2 args)")
	assertGErrBlk(t, forkJoinTaskCompareAndSetTag([]interface{}{object.Null, int64(0), int64(1)}), excNames.NullPointerException, "casTag(null self)")
	assertGErrBlk(t, forkJoinTaskCompareAndSetTag([]interface{}{task, "bad", int64(1)}), excNames.IllegalArgumentException, "casTag(invalid expect)")
	assertGErrBlk(t, forkJoinTaskCompareAndSetTag([]interface{}{task, int64(0), "bad"}), excNames.IllegalArgumentException, "casTag(invalid update)")
}

func TestForkJoinTaskCompletionEdgeCases(t *testing.T) {
	initFJPTestEnv()

	// quietlyComplete marks done with null result; repeated calls are safe no-ops
	t1 := makeTestForkJoinTask(t)
	if res := forkJoinTaskQuietlyComplete([]interface{}{t1}); res != nil {
		t.Fatalf("quietlyComplete failed: %v", res)
	}
	if forkJoinTaskIsCompletedNormally([]interface{}{t1}).(int64) != types.JavaBoolTrue {
		t.Fatalf("expected task completed normally after quietlyComplete")
	}
	if got := forkJoinTaskResultNow([]interface{}{t1}); got != object.Null {
		t.Fatalf("expected object.Null resultNow, got %v", got)
	}
	if got := forkJoinTaskGetException([]interface{}{t1}); got != object.Null {
		t.Fatalf("expected object.Null getException on normal task, got %v", got)
	}
	// Second complete / completeExceptionally / quietlyComplete must not overwrite or panic
	forkJoinTaskComplete([]interface{}{t1, object.StringObjectFromGoString("ignored")})
	forkJoinTaskCompleteExceptionally([]interface{}{t1, object.Null})
	forkJoinTaskQuietlyComplete([]interface{}{t1})
	if got := forkJoinTaskResultNow([]interface{}{t1}); got != object.Null {
		t.Fatalf("expected original null result preserved, got %v", got)
	}

	// complete with Go nil normalizes to object.Null in resultNow and join
	t2 := makeTestForkJoinTask(t)
	forkJoinTaskComplete([]interface{}{t2, nil})
	if got := forkJoinTaskResultNow([]interface{}{t2}); got != object.Null {
		t.Fatalf("expected object.Null for nil result, got %v", got)
	}
	if got := forkJoinTaskJoin([]interface{}{t2}); got != object.Null {
		t.Fatalf("expected object.Null from join for nil result, got %v", got)
	}

	// cancel twice returns true both times; getException returns CancellationException object
	t3 := makeTestForkJoinTask(t)
	if forkJoinTaskCancel([]interface{}{t3, types.JavaBoolFalse}).(int64) != types.JavaBoolTrue {
		t.Fatalf("first cancel should return true")
	}
	if forkJoinTaskCancel([]interface{}{t3, types.JavaBoolTrue}).(int64) != types.JavaBoolTrue {
		t.Fatalf("second cancel on cancelled task should return true")
	}
	exObj, ok := forkJoinTaskGetException([]interface{}{t3}).(*object.Object)
	if !ok || object.IsNull(exObj) {
		t.Fatalf("expected non-null CancellationException object from getException")
	}
	if cls := object.GoStringFromStringPoolIndex(exObj.KlassName); cls != "java/util/concurrent/CancellationException" {
		t.Fatalf("expected CancellationException class, got %s", cls)
	}
	assertGErrBlk(t, forkJoinTaskResultNow([]interface{}{t3}), excNames.IllegalStateException, "resultNow on cancelled")
	assertGErrBlk(t, forkJoinTaskExceptionNow([]interface{}{t3}), excNames.IllegalStateException, "exceptionNow on cancelled")

	// quietlyJoin and quietlyInvoke on cancelled and exceptional tasks do not return errors
	if res := forkJoinTaskQuietlyJoin([]interface{}{t3}); res != nil {
		t.Fatalf("quietlyJoin on cancelled task should return nil, got %v", res)
	}
	if res := forkJoinTaskQuietlyInvoke([]interface{}{t3}); res != nil {
		t.Fatalf("quietlyInvoke on cancelled task should return nil, got %v", res)
	}

	// completeExceptionally with nil exception object
	t4 := makeTestForkJoinTask(t)
	forkJoinTaskCompleteExceptionally([]interface{}{t4, nil})
	if forkJoinTaskCancel([]interface{}{t4, types.JavaBoolFalse}).(int64) != types.JavaBoolFalse {
		t.Fatalf("cancel on exceptionally completed task should return false")
	}
	if got := forkJoinTaskGetException([]interface{}{t4}); got != object.Null {
		t.Fatalf("expected object.Null from getException when exception is nil, got %v", got)
	}
	if got := forkJoinTaskExceptionNow([]interface{}{t4}); got != object.Null {
		t.Fatalf("expected object.Null from exceptionNow when exception is nil, got %v", got)
	}
	assertGErrBlk(t, forkJoinTaskResultNow([]interface{}{t4}), excNames.IllegalStateException, "resultNow on exceptional")
	assertGErrBlk(t, forkJoinTaskJoin([]interface{}{t4}), excNames.CompletionException, "join on exceptional")
	assertGErrBlk(t, forkJoinTaskGet([]interface{}{t4}), excNames.ExecutionException, "get on exceptional")
	if res := forkJoinTaskQuietlyJoin([]interface{}{t4}); res != nil {
		t.Fatalf("quietlyJoin on exceptional task should return nil, got %v", res)
	}

	// reinitialize from exceptional state allows normal completion afterward
	forkJoinTaskReinitialize([]interface{}{t4})
	if forkJoinTaskIsDone([]interface{}{t4}).(int64) != types.JavaBoolFalse ||
		forkJoinTaskIsCompletedAbnormally([]interface{}{t4}).(int64) != types.JavaBoolFalse ||
		forkJoinTaskGetException([]interface{}{t4}) != object.Null {
		t.Fatalf("reinitialize did not fully reset task state")
	}
	val := object.StringObjectFromGoString("after-reinit")
	forkJoinTaskComplete([]interface{}{t4, val})
	if got := forkJoinTaskResultNow([]interface{}{t4}); got != val {
		t.Fatalf("expected %v after reinit+complete, got %v", val, got)
	}
}

func TestForkJoinTaskForkJoinAndShutdownPool(t *testing.T) {
	initFJPTestEnv()
	defer resetCommonPoolForTest()

	// Fork outside a worker thread uses commonPool and returns self
	t1 := makeTestForkJoinTask(t)
	if res := forkJoinTaskFork([]interface{}{t1}); res != t1 {
		t.Fatalf("fork() expected self, got %v", res)
	}
	if got := forkJoinTaskJoin([]interface{}{t1}); got != object.Null {
		t.Fatalf("join() expected object.Null, got %v", got)
	}
	if forkJoinTaskIsCompletedNormally([]interface{}{t1}).(int64) != types.JavaBoolTrue {
		t.Fatalf("expected forked+joined task completed normally")
	}

	// Fork inside a worker thread whose pool is shut down -> RejectedExecutionException
	poolObj := makeTestForkJoinPool(t, 2)
	poolState, _ := getForkJoinPoolState(poolObj)
	forkJoinPoolShutdown([]interface{}{poolObj})

	tid := 91001
	fs := makeTestFrameStack(tid)
	registerThreadPool(tid, poolState)
	defer unregisterThreadPool(tid)

	t2 := makeTestForkJoinTask(t)
	assertGErrBlk(t, forkJoinTaskFork([]interface{}{fs, t2}), excNames.RejectedExecutionException, "fork on shutdown pool")

	// invokeAll(t1, t2) on shutdown pool also propagates RejectedExecutionException
	t3 := makeTestForkJoinTask(t)
	assertGErrBlk(t, forkJoinTaskInvokeAllTwo([]interface{}{fs, t2, t3}), excNames.RejectedExecutionException, "invokeAllTwo on shutdown pool")
}

func TestForkJoinTaskInvokeAllVariantsAndErrors(t *testing.T) {
	initFJPTestEnv()

	// invokeAllTwo: insufficient args & null tasks
	assertGErrBlk(t, forkJoinTaskInvokeAllTwo([]interface{}{makeTestForkJoinTask(t)}), excNames.IllegalArgumentException, "invokeAllTwo(1 arg)")
	assertGErrBlk(t, forkJoinTaskInvokeAllTwo([]interface{}{object.Null, makeTestForkJoinTask(t)}), excNames.NullPointerException, "invokeAllTwo(null, t2)")
	assertGErrBlk(t, forkJoinTaskInvokeAllTwo([]interface{}{makeTestForkJoinTask(t), object.Null}), excNames.NullPointerException, "invokeAllTwo(t1, null)")

	// invokeAllTwo: t1 fails exceptionally -> cancels t2 and returns error
	t1Fail := makeTestForkJoinTask(t)
	exName := "java/lang/IllegalStateException"
	forkJoinTaskCompleteExceptionally([]interface{}{t1Fail, object.MakeEmptyObjectWithClassName(&exName)})
	t2Peer := makeTestForkJoinTask(t)
	// Put t2Peer in a non-worker pool queue so worker doesn't race to finish it before cancel
	poolObj := object.MakeEmptyObjectWithClassName(&forkJoinPoolClassName)
	manualPool := newForkJoinPoolState(poolObj, 1, false, false, object.Null, object.Null)
	tid := 91002
	fs := makeTestFrameStack(tid)
	registerThreadPool(tid, manualPool)
	defer func() {
		unregisterThreadPool(tid)
		manualPool.mu.Lock()
		manualPool.shutdown = true
		manualPool.cond.Broadcast()
		manualPool.mu.Unlock()
	}()
	// Pre-set poolSize == parallelism so enqueueTask won't spawn a background goroutine
	manualPool.mu.Lock()
	manualPool.poolSize = manualPool.parallelism
	manualPool.mu.Unlock()

	assertGErrBlk(t, forkJoinTaskInvokeAllTwo([]interface{}{fs, t1Fail, t2Peer}), excNames.CompletionException, "invokeAllTwo with failed t1")
	if forkJoinTaskIsCancelled([]interface{}{t2Peer}).(int64) != types.JavaBoolTrue {
		t.Fatalf("expected t2Peer to be cancelled when t1 fails")
	}

	// invokeAllTwo: t2 already cancelled -> returns CancellationException
	t1Ok := makeTestForkJoinTask(t)
	t2Cancelled := makeTestForkJoinTask(t)
	forkJoinTaskCancel([]interface{}{t2Cancelled, types.JavaBoolFalse})
	assertGErrBlk(t, forkJoinTaskInvokeAllTwo([]interface{}{fs, t1Ok, t2Cancelled}), excNames.CancellationException, "invokeAllTwo with cancelled t2")

	// invokeAllArray: error paths and empty array
	assertGErrBlk(t, forkJoinTaskInvokeAllArray(nil), excNames.NullPointerException, "invokeAllArray(nil)")
	assertGErrBlk(t, forkJoinTaskInvokeAllArray([]interface{}{object.Null}), excNames.NullPointerException, "invokeAllArray(null)")
	badArrNoVal := object.MakeEmptyObjectWithClassName(&forkJoinTaskClassName)
	assertGErrBlk(t, forkJoinTaskInvokeAllArray([]interface{}{badArrNoVal}), excNames.NullPointerException, "invokeAllArray(no value field)")
	badArrType := object.MakeEmptyObjectWithClassName(&forkJoinTaskClassName)
	badArrType.FieldTable["value"] = object.Field{Ftype: types.Int, Fvalue: int64(123)}
	assertGErrBlk(t, forkJoinTaskInvokeAllArray([]interface{}{badArrType}), excNames.IllegalArgumentException, "invokeAllArray(bad value type)")

	emptyArr := object.Make1DimRefArray(forkJoinTaskClassName, 0)
	emptyArr.FieldTable["value"] = object.Field{Ftype: types.RefArray, Fvalue: []*object.Object{}}
	if res := forkJoinTaskInvokeAllArray([]interface{}{emptyArr}); res != nil {
		t.Fatalf("invokeAllArray(empty) expected nil, got %v", res)
	}

	arrWithNull := object.Make1DimRefArray(forkJoinTaskClassName, 2)
	arrWithNull.FieldTable["value"] = object.Field{Ftype: types.RefArray, Fvalue: []*object.Object{makeTestForkJoinTask(t), object.Null}}
	assertGErrBlk(t, forkJoinTaskInvokeAllArray([]interface{}{arrWithNull}), excNames.NullPointerException, "invokeAllArray(contains null)")

	// invokeAllArray with one cancelled task propagates error
	aOk := makeTestForkJoinTask(t)
	aCancel := makeTestForkJoinTask(t)
	forkJoinTaskCancel([]interface{}{aCancel, types.JavaBoolFalse})
	arrCancel := object.Make1DimRefArray(forkJoinTaskClassName, 2)
	arrCancel.FieldTable["value"] = object.Field{Ftype: types.RefArray, Fvalue: []*object.Object{aOk, aCancel}}
	assertGErrBlk(t, forkJoinTaskInvokeAllArray([]interface{}{fs, arrCancel}), excNames.CancellationException, "invokeAllArray(cancelled element)")

	// invokeAllCollection: error paths
	assertGErrBlk(t, forkJoinTaskInvokeAllCollection(nil), excNames.NullPointerException, "invokeAllCollection(nil)")
	assertGErrBlk(t, forkJoinTaskInvokeAllCollection([]interface{}{object.Null}), excNames.NullPointerException, "invokeAllCollection(null)")
	collNoVal := object.MakeEmptyObjectWithClassName(&forkJoinTaskClassName)
	assertGErrBlk(t, forkJoinTaskInvokeAllCollection([]interface{}{collNoVal}), excNames.IllegalArgumentException, "invokeAllCollection(no value)")
	collBadVal := object.MakeEmptyObjectWithClassName(&forkJoinTaskClassName)
	collBadVal.FieldTable["value"] = object.Field{Ftype: types.Int, Fvalue: int64(42)}
	assertGErrBlk(t, forkJoinTaskInvokeAllCollection([]interface{}{collBadVal}), excNames.IllegalArgumentException, "invokeAllCollection(bad storage)")

	// invokeAllCollection with []interface{}, []*object.Object, and *list.List
	listClass := "java/util/ArrayList"
	c1, c2 := makeTestForkJoinTask(t), makeTestForkJoinTask(t)
	collIface := object.MakeEmptyObjectWithClassName(&listClass)
	collIface.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: []interface{}{c1, c2}}
	if res := forkJoinTaskInvokeAllCollection([]interface{}{fs, collIface}); res != collIface {
		t.Fatalf("invokeAllCollection([]interface{}) expected collObj, got %v", res)
	}
	if forkJoinTaskIsDone([]interface{}{c1}).(int64) != types.JavaBoolTrue ||
		forkJoinTaskIsDone([]interface{}{c2}).(int64) != types.JavaBoolTrue {
		t.Fatalf("expected tasks in []interface{} collection done")
	}

	c3, c4 := makeTestForkJoinTask(t), makeTestForkJoinTask(t)
	collObjSlice := object.MakeEmptyObjectWithClassName(&listClass)
	collObjSlice.FieldTable["value"] = object.Field{Ftype: types.RefArray, Fvalue: []*object.Object{c3, c4}}
	if res := forkJoinTaskInvokeAllCollection([]interface{}{fs, collObjSlice}); res != collObjSlice {
		t.Fatalf("invokeAllCollection([]*object.Object) expected collObj, got %v", res)
	}
	if forkJoinTaskIsDone([]interface{}{c3}).(int64) != types.JavaBoolTrue ||
		forkJoinTaskIsDone([]interface{}{c4}).(int64) != types.JavaBoolTrue {
		t.Fatalf("expected tasks in []*object.Object collection done")
	}

	c5, c6 := makeTestForkJoinTask(t), makeTestForkJoinTask(t)
	ll := list.New()
	ll.PushBack(c5)
	ll.PushBack(c6)
	collList := object.MakeEmptyObjectWithClassName(&listClass)
	collList.FieldTable["value"] = object.Field{Ftype: types.LinkedList, Fvalue: ll}
	if res := forkJoinTaskInvokeAllCollection([]interface{}{fs, collList}); res != collList {
		t.Fatalf("invokeAllCollection(*list.List) expected collObj, got %v", res)
	}
	if forkJoinTaskIsDone([]interface{}{c5}).(int64) != types.JavaBoolTrue ||
		forkJoinTaskIsDone([]interface{}{c6}).(int64) != types.JavaBoolTrue {
		t.Fatalf("expected tasks in *list.List collection done")
	}

	// Collection with a null element -> NullPointerException
	collWithNull := object.MakeEmptyObjectWithClassName(&listClass)
	collWithNull.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: []interface{}{makeTestForkJoinTask(t), object.Null}}
	assertGErrBlk(t, forkJoinTaskInvokeAllCollection([]interface{}{collWithNull}), excNames.NullPointerException, "invokeAllCollection(null element)")
}

func TestForkJoinTaskGetAndTimedWaits(t *testing.T) {
	initFJPTestEnv()

	msUnit := getTestTimeUnit(t, "MILLISECONDS")

	// Argument validation for get(timeout, unit), quietlyJoin(timeout, unit), quietlyJoinUninterruptibly(timeout, unit)
	task := makeTestForkJoinTask(t)
	assertGErrBlk(t, forkJoinTaskGetTimeout([]interface{}{task, int64(10)}), excNames.IllegalArgumentException, "getTimeout(2 args)")
	assertGErrBlk(t, forkJoinTaskGetTimeout([]interface{}{object.Null, int64(10), msUnit}), excNames.NullPointerException, "getTimeout(null self)")
	assertGErrBlk(t, forkJoinTaskGetTimeout([]interface{}{task, "bad", msUnit}), excNames.IllegalArgumentException, "getTimeout(bad timeout)")
	assertGErrBlk(t, forkJoinTaskGetTimeout([]interface{}{task, int64(10), object.Null}), excNames.NullPointerException, "getTimeout(null unit)")

	assertGErrBlk(t, forkJoinTaskQuietlyJoinTimeout([]interface{}{task, int64(10)}), excNames.IllegalArgumentException, "quietlyJoinTimeout(2 args)")
	assertGErrBlk(t, forkJoinTaskQuietlyJoinTimeout([]interface{}{object.Null, int64(10), msUnit}), excNames.NullPointerException, "quietlyJoinTimeout(null self)")
	assertGErrBlk(t, forkJoinTaskQuietlyJoinTimeout([]interface{}{task, "bad", msUnit}), excNames.IllegalArgumentException, "quietlyJoinTimeout(bad timeout)")
	assertGErrBlk(t, forkJoinTaskQuietlyJoinTimeout([]interface{}{task, int64(10), object.Null}), excNames.NullPointerException, "quietlyJoinTimeout(null unit)")

	assertGErrBlk(t, forkJoinTaskQuietlyJoinUninterruptibly([]interface{}{task, int64(10)}), excNames.IllegalArgumentException, "quietlyJoinUnint(2 args)")
	assertGErrBlk(t, forkJoinTaskQuietlyJoinUninterruptibly([]interface{}{object.Null, int64(10), msUnit}), excNames.NullPointerException, "quietlyJoinUnint(null self)")
	assertGErrBlk(t, forkJoinTaskQuietlyJoinUninterruptibly([]interface{}{task, "bad", msUnit}), excNames.IllegalArgumentException, "quietlyJoinUnint(bad timeout)")
	assertGErrBlk(t, forkJoinTaskQuietlyJoinUninterruptibly([]interface{}{task, int64(10), object.Null}), excNames.NullPointerException, "quietlyJoinUnint(null unit)")

	// Already completed task returns immediately even with timeout <= 0
	val := object.StringObjectFromGoString("ready")
	forkJoinTaskComplete([]interface{}{task, val})
	if got := forkJoinTaskGetTimeout([]interface{}{task, int64(0), msUnit}); got != val {
		t.Fatalf("expected immediate result %v, got %v", val, got)
	}
	if got := forkJoinTaskQuietlyJoinTimeout([]interface{}{task, int64(0), msUnit}); got != types.JavaBoolTrue {
		t.Fatalf("expected JavaBoolTrue on already completed task, got %v", got)
	}
	if got := forkJoinTaskQuietlyJoinUninterruptibly([]interface{}{task, int64(0), msUnit}); got != types.JavaBoolTrue {
		t.Fatalf("expected JavaBoolTrue on already completed task (uninterruptible), got %v", got)
	}

	// Running task that does not finish within timeout -> TimeoutException / JavaBoolFalse
	runningTask := makeTestForkJoinTask(t)
	st, _ := getOrInitForkJoinTaskState(runningTask)
	st.mu.Lock()
	st.status = fjtStatusRunning
	st.mu.Unlock()

	assertGErrBlk(t, forkJoinTaskGetTimeout([]interface{}{runningTask, int64(0), msUnit}), excNames.TimeoutException, "getTimeout(0ms)")
	assertGErrBlk(t, forkJoinTaskGetTimeout([]interface{}{runningTask, int64(15), msUnit}), excNames.TimeoutException, "getTimeout(15ms)")
	if got := forkJoinTaskQuietlyJoinTimeout([]interface{}{runningTask, int64(15), msUnit}); got != types.JavaBoolFalse {
		t.Fatalf("expected JavaBoolFalse on timeout, got %v", got)
	}
	if got := forkJoinTaskQuietlyJoinUninterruptibly([]interface{}{runningTask, int64(15), msUnit}); got != types.JavaBoolFalse {
		t.Fatalf("expected JavaBoolFalse on uninterruptible timeout, got %v", got)
	}

	// Running task completed asynchronously before timeout -> succeeds
	asyncTask := makeTestForkJoinTask(t)
	asyncState, _ := getOrInitForkJoinTaskState(asyncTask)
	asyncState.mu.Lock()
	asyncState.status = fjtStatusRunning
	asyncState.mu.Unlock()

	asyncVal := object.StringObjectFromGoString("async-result")
	go func() {
		time.Sleep(15 * time.Millisecond)
		forkJoinTaskComplete([]interface{}{asyncTask, asyncVal})
	}()
	if got := forkJoinTaskGetTimeout([]interface{}{asyncTask, int64(500), msUnit}); got != asyncVal {
		t.Fatalf("expected async result %v, got %v", asyncVal, got)
	}

	// Interrupted thread checks before wait
	tid := 91003
	fs := makeTestFrameStack(tid)
	thObj := registerTestThread(tid, true)
	defer unregisterTestThread(tid)

	assertGErrBlk(t, forkJoinTaskGet([]interface{}{fs, task}), excNames.InterruptedException, "get() while interrupted")
	if isThreadInterrupted(thObj) {
		t.Fatalf("expected interrupt flag to be cleared after get() InterruptedException")
	}

	thObj.FieldTable["interrupted"] = object.Field{Ftype: types.Int, Fvalue: types.JavaBoolTrue}
	assertGErrBlk(t, forkJoinTaskGetTimeout([]interface{}{fs, task, int64(50), msUnit}), excNames.InterruptedException, "get(timeout) while interrupted")
	if isThreadInterrupted(thObj) {
		t.Fatalf("expected interrupt flag to be cleared after get(timeout) InterruptedException")
	}

	thObj.FieldTable["interrupted"] = object.Field{Ftype: types.Int, Fvalue: types.JavaBoolTrue}
	assertGErrBlk(t, forkJoinTaskQuietlyJoinTimeout([]interface{}{fs, task, int64(50), msUnit}), excNames.InterruptedException, "quietlyJoin(timeout) while interrupted")
	if isThreadInterrupted(thObj) {
		t.Fatalf("expected interrupt flag to be cleared after quietlyJoin(timeout) InterruptedException")
	}

	// quietlyJoinUninterruptibly ignores thread interruption
	thObj.FieldTable["interrupted"] = object.Field{Ftype: types.Int, Fvalue: types.JavaBoolTrue}
	if got := forkJoinTaskQuietlyJoinUninterruptibly([]interface{}{fs, task, int64(50), msUnit}); got != types.JavaBoolTrue {
		t.Fatalf("quietlyJoinUninterruptibly should ignore interrupt and return true, got %v", got)
	}
	if !isThreadInterrupted(thObj) {
		t.Fatalf("quietlyJoinUninterruptibly should NOT clear interrupt flag")
	}

	// Interrupted while waiting inside awaitTaskWithTimeout
	clearThreadInterrupted(thObj)
	go func() {
		time.Sleep(15 * time.Millisecond)
		thObj.ThMutex.Lock()
		thObj.FieldTable["interrupted"] = object.Field{Ftype: types.Int, Fvalue: types.JavaBoolTrue}
		thObj.ThMutex.Unlock()
	}()
	assertGErrBlk(t, forkJoinTaskGetTimeout([]interface{}{fs, runningTask, int64(500), msUnit}), excNames.InterruptedException, "get(timeout) interrupted mid-wait")
}

func TestForkJoinTaskPoolContextQueueAndUnfork(t *testing.T) {
	initFJPTestEnv()

	// Outside any ForkJoinPool worker thread
	outsideFs := makeTestFrameStack(91010)
	if got := forkJoinTaskGetPool([]interface{}{outsideFs}); got != object.Null {
		t.Fatalf("expected object.Null getPool outside pool, got %v", got)
	}
	if got := forkJoinTaskInForkJoinPool([]interface{}{outsideFs}); got != types.JavaBoolFalse {
		t.Fatalf("expected false inForkJoinPool outside pool, got %v", got)
	}
	if got := forkJoinTaskGetQueuedTaskCount([]interface{}{outsideFs}); got != int64(0) {
		t.Fatalf("expected 0 queued tasks outside pool, got %v", got)
	}
	if got := forkJoinTaskGetSurplusQueuedTaskCount([]interface{}{outsideFs}); got != int64(0) {
		t.Fatalf("expected 0 surplus queued tasks outside pool, got %v", got)
	}
	if got := forkJoinTaskPeekNextLocalTask([]interface{}{outsideFs}); got != object.Null {
		t.Fatalf("expected object.Null peekNextLocalTask outside pool, got %v", got)
	}
	if got := forkJoinTaskPollNextLocalTask([]interface{}{outsideFs}); got != object.Null {
		t.Fatalf("expected object.Null pollNextLocalTask outside pool, got %v", got)
	}
	if got := forkJoinTaskPollTask([]interface{}{outsideFs}); got != object.Null {
		t.Fatalf("expected object.Null pollTask outside pool, got %v", got)
	}
	if got := forkJoinTaskPollSubmission([]interface{}{outsideFs}); got != object.Null {
		t.Fatalf("expected object.Null pollSubmission outside pool, got %v", got)
	}

	// Inside a registered worker thread with a deterministic manual pool (LIFO mode)
	poolObj := object.MakeEmptyObjectWithClassName(&forkJoinPoolClassName)
	manualPool := newForkJoinPoolState(poolObj, 2, false, false, object.Null, object.Null)
	tid := 91011
	fs := makeTestFrameStack(tid)
	registerThreadPool(tid, manualPool)
	defer unregisterThreadPool(tid)

	if got := forkJoinTaskGetPool([]interface{}{fs}); got != poolObj {
		t.Fatalf("expected poolObj from getPool, got %v", got)
	}
	if got := forkJoinTaskInForkJoinPool([]interface{}{fs}); got != types.JavaBoolTrue {
		t.Fatalf("expected true from inForkJoinPool, got %v", got)
	}

	// Manually enqueue 3 tasks without spawning background workers
	t1 := makeTestForkJoinTask(t)
	t2 := makeTestForkJoinTask(t)
	t3 := makeTestForkJoinTask(t)
	for _, tk := range []*object.Object{t1, t2, t3} {
		st, _ := getOrInitForkJoinTaskState(tk)
		st.pool = manualPool
		manualPool.queue = append(manualPool.queue, tk)
	}

	if got := forkJoinTaskGetQueuedTaskCount([]interface{}{fs}); got != int64(3) {
		t.Fatalf("expected queued count 3, got %v", got)
	}
	if got := forkJoinTaskGetSurplusQueuedTaskCount([]interface{}{fs}); got != int64(3) {
		t.Fatalf("expected surplus queued count 3, got %v", got)
	}
	// LIFO: top is t3
	if got := forkJoinTaskPeekNextLocalTask([]interface{}{fs}); got != t3 {
		t.Fatalf("expected peek t3, got %v", got)
	}
	// tryUnfork t2 removes it from the queue
	if got := forkJoinTaskTryUnfork([]interface{}{t2}); got != types.JavaBoolTrue {
		t.Fatalf("expected tryUnfork(t2) == true, got %v", got)
	}
	// Second tryUnfork on t2 returns false
	if got := forkJoinTaskTryUnfork([]interface{}{t2}); got != types.JavaBoolFalse {
		t.Fatalf("expected second tryUnfork(t2) == false, got %v", got)
	}
	if got := forkJoinTaskGetQueuedTaskCount([]interface{}{fs}); got != int64(2) {
		t.Fatalf("expected queued count 2 after unfork, got %v", got)
	}
	// pollNextLocalTask pops t3, pollTask pops t1, then pollSubmission returns object.Null
	if got := forkJoinTaskPollNextLocalTask([]interface{}{fs}); got != t3 {
		t.Fatalf("expected pollNextLocalTask == t3, got %v", got)
	}
	if got := forkJoinTaskPollTask([]interface{}{fs}); got != t1 {
		t.Fatalf("expected pollTask == t1, got %v", got)
	}
	if got := forkJoinTaskPollSubmission([]interface{}{fs}); got != object.Null {
		t.Fatalf("expected pollSubmission == object.Null on empty queue, got %v", got)
	}

	// helpQuiesce drains and executes all queued tasks in the current worker's pool
	q1 := makeTestForkJoinTask(t)
	q2 := makeTestForkJoinTask(t)
	manualPool.queue = append(manualPool.queue, q1, q2)
	if res := forkJoinTaskHelpQuiesce([]interface{}{fs}); res != nil {
		t.Fatalf("helpQuiesce returned error: %v", res)
	}
	if forkJoinTaskGetQueuedTaskCount([]interface{}{fs}) != int64(0) {
		t.Fatalf("expected empty queue after helpQuiesce")
	}
	if forkJoinTaskIsCompletedNormally([]interface{}{q1}).(int64) != types.JavaBoolTrue ||
		forkJoinTaskIsCompletedNormally([]interface{}{q2}).(int64) != types.JavaBoolTrue {
		t.Fatalf("expected both queued tasks completed by helpQuiesce")
	}
}

func TestForkJoinTaskAwaitWorkHelping(t *testing.T) {
	initFJPTestEnv()

	poolObj := object.MakeEmptyObjectWithClassName(&forkJoinPoolClassName)
	manualPool := newForkJoinPoolState(poolObj, 1, false, false, object.Null, object.Null)
	tid := 91012
	fs := makeTestFrameStack(tid)
	registerThreadPool(tid, manualPool)
	defer unregisterThreadPool(tid)

	// Target task is currently running and will complete after 20ms.
	target := makeTestForkJoinTask(t)
	targetState, _ := getOrInitForkJoinTaskState(target)
	targetState.mu.Lock()
	targetState.status = fjtStatusRunning
	targetState.pool = manualPool
	targetState.mu.Unlock()

	// Meanwhile, another task is sitting in the pool's queue waiting to be helped.
	queued := makeTestForkJoinTask(t)
	manualPool.queue = append(manualPool.queue, queued)

	go func() {
		time.Sleep(20 * time.Millisecond)
		forkJoinTaskComplete([]interface{}{target, object.StringObjectFromGoString("helped-done")})
	}()

	res := forkJoinTaskJoin([]interface{}{fs, target})
	if res == nil || object.GoStringFromStringObject(res.(*object.Object)) != "helped-done" {
		t.Fatalf("expected helped-done from join, got %v", res)
	}
	if forkJoinTaskIsCompletedNormally([]interface{}{queued}).(int64) != types.JavaBoolTrue {
		t.Fatalf("expected queued task to have been executed by work-helping during awaitTaskCompletion")
	}
}

func TestForkJoinTaskAdaptAndExecuteWithMockJavaDispatch(t *testing.T) {
	initFJPTestEnv()

	// Null / insufficient argument checks for adapt variants
	assertGErrBlk(t, forkJoinTaskAdaptRunnable(nil), excNames.NullPointerException, "adapt(Runnable) nil")
	assertGErrBlk(t, forkJoinTaskAdaptRunnable([]interface{}{object.Null}), excNames.NullPointerException, "adapt(Runnable) null")
	assertGErrBlk(t, forkJoinTaskAdaptRunnableResult([]interface{}{object.Null}), excNames.IllegalArgumentException, "adapt(Runnable,T) 1 arg")
	assertGErrBlk(t, forkJoinTaskAdaptRunnableResult([]interface{}{object.Null, object.Null}), excNames.NullPointerException, "adapt(Runnable,T) null")
	assertGErrBlk(t, forkJoinTaskAdaptCallable(nil), excNames.NullPointerException, "adapt(Callable) nil")
	assertGErrBlk(t, forkJoinTaskAdaptCallable([]interface{}{object.Null}), excNames.NullPointerException, "adapt(Callable) null")

	// adapt(Runnable) with nil result normalizes to object.Null
	runnableClass := "test/MyRunnable"
	runnableObj := object.MakeEmptyObjectWithClassName(&runnableClass)
	adaptedRunNil := forkJoinTaskAdaptRunnableResult([]interface{}{runnableObj, nil}).(*object.Object)
	stNil, _ := getOrInitForkJoinTaskState(adaptedRunNil)
	if stNil.adaptedKind != fjtAdaptedRunnable || stNil.adaptedResult != object.Null {
		t.Fatalf("expected adaptedRunnable with object.Null result")
	}

	// Register mock Java ('J') methods in MTable and hook FuncRunJavaFromG to verify dispatch
	callableClass := "test/MyCallable"
	customTaskClass := "test/CustomForkJoinTask"
	incompleteTaskClass := "test/IncompleteForkJoinTask"
	subActionClass := "test/MyRecursiveAction"

	for _, fqn := range []string{
		runnableClass + ".run()V",
		callableClass + ".call()Ljava/lang/Object;",
		customTaskClass + ".exec()Z",
		customTaskClass + ".getRawResult()Ljava/lang/Object;",
		incompleteTaskClass + ".exec()Z",
		subActionClass + ".compute()V",
	} {
		classloader.AddEntry(&classloader.MTable, fqn, classloader.MTentry{
			Meth:  classloader.JmEntry{},
			MType: 'J',
		})
	}

	// Also register a superclass entry in MethArea to test superclass lookup in fjtInvokeUserJavaMethod
	childClass := "test/ChildRunnable"
	childKlass := &classloader.Klass{
		Status: 'I',
		Loader: "bootstrap",
		Data: &classloader.ClData{
			Name:            childClass,
			SuperclassIndex: stringPool.GetStringIndex(&runnableClass),
		},
	}
	classloader.MethAreaInsert(childClass, childKlass)

	var runCalls, callCalls, execCalls, rawResultCalls, computeCalls atomic.Int32
	expectedCallVal := object.StringObjectFromGoString("callable-value")
	expectedCustomVal := object.StringObjectFromGoString("custom-raw-result")

	gr := globals.GetGlobalRef()
	prevHook := gr.FuncRunJavaFromG
	gr.FuncRunJavaFromG = func(fs *list.List, className, methodName, methodType string, params ...interface{}) {
		fr := fs.Front().Value.(*frames.Frame)
		switch className + "." + methodName + methodType {
		case runnableClass + ".run()V":
			runCalls.Add(1)
		case callableClass + ".call()Ljava/lang/Object;":
			callCalls.Add(1)
			fr.TOS++
			fr.OpStack[fr.TOS] = frames.Operand{Cat: frames.OpRef, Ref: expectedCallVal}
		case customTaskClass + ".exec()Z":
			execCalls.Add(1)
			fr.TOS++
			fr.OpStack[fr.TOS] = frames.Operand{Cat: frames.OpBool, Int: types.JavaBoolTrue}
		case customTaskClass + ".getRawResult()Ljava/lang/Object;":
			rawResultCalls.Add(1)
			fr.TOS++
			fr.OpStack[fr.TOS] = frames.Operand{Cat: frames.OpRef, Ref: expectedCustomVal}
		case incompleteTaskClass + ".exec()Z":
			fr.TOS++
			fr.OpStack[fr.TOS] = frames.Operand{Cat: frames.OpBool, Int: types.JavaBoolFalse}
		case subActionClass + ".compute()V":
			computeCalls.Add(1)
		}
	}
	defer func() {
		gr.FuncRunJavaFromG = prevHook
	}()

	fs := makeTestFrameStack(91020)

	// 1. Adapted Runnable (via subclass inheriting run()V from superclass)
	childRunnable := object.MakeEmptyObjectWithClassName(&childClass)
	expectedRunVal := object.StringObjectFromGoString("run-ok")
	adaptedRun := forkJoinTaskAdaptRunnableResult([]interface{}{childRunnable, expectedRunVal}).(*object.Object)
	if got := forkJoinTaskInvoke([]interface{}{fs, adaptedRun}); got != expectedRunVal {
		t.Fatalf("adapted runnable expected %v, got %v", expectedRunVal, got)
	}
	if runCalls.Load() != 1 {
		t.Fatalf("expected run()V called once, got %d", runCalls.Load())
	}

	// 2. Adapted Callable
	callableObj := object.MakeEmptyObjectWithClassName(&callableClass)
	adaptedCall := forkJoinTaskAdaptCallable([]interface{}{callableObj}).(*object.Object)
	if got := forkJoinTaskInvoke([]interface{}{fs, adaptedCall}); got != expectedCallVal {
		t.Fatalf("adapted callable expected %v, got %v", expectedCallVal, got)
	}
	if callCalls.Load() != 1 {
		t.Fatalf("expected call() called once, got %d", callCalls.Load())
	}

	// 3. Custom ForkJoinTask subclass with exec()Z -> true and getRawResult()
	customTask := object.MakeEmptyObjectWithClassName(&customTaskClass)
	forkJoinTaskInit([]interface{}{customTask})
	if got := forkJoinTaskInvoke([]interface{}{fs, customTask}); got != expectedCustomVal {
		t.Fatalf("custom task expected %v, got %v", expectedCustomVal, got)
	}
	if execCalls.Load() != 1 || rawResultCalls.Load() != 1 {
		t.Fatalf("expected exec=1 rawResult=1, got %d %d", execCalls.Load(), rawResultCalls.Load())
	}

	// 4. Custom ForkJoinTask subclass with exec()Z -> false leaves task incomplete
	incompleteTask := object.MakeEmptyObjectWithClassName(&incompleteTaskClass)
	forkJoinTaskInit([]interface{}{incompleteTask})
	executeForkJoinTask(fs, incompleteTask)
	if forkJoinTaskIsDone([]interface{}{incompleteTask}).(int64) != types.JavaBoolFalse {
		t.Fatalf("expected task with exec()==false to remain incomplete")
	}

	// 5. RecursiveAction subclass invokes compute()V
	actionTask := object.MakeEmptyObjectWithClassName(&subActionClass)
	recursiveActionInit([]interface{}{actionTask})
	if got := forkJoinTaskInvoke([]interface{}{fs, actionTask}); got != object.Null {
		t.Fatalf("RecursiveAction invoke expected object.Null, got %v", got)
	}
	if computeCalls.Load() != 1 {
		t.Fatalf("expected compute()V called once, got %d", computeCalls.Load())
	}

	// 6. executeForkJoinTask on nil / object.Null / already-done task is a safe no-op
	executeForkJoinTask(fs, nil)
	executeForkJoinTask(fs, object.Null)
	executeForkJoinTask(fs, actionTask) // already done -> computeCalls stays 1
	if computeCalls.Load() != 1 {
		t.Fatalf("already-done task should not re-execute; computeCalls=%d", computeCalls.Load())
	}
}
