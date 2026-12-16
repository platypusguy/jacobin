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
	"testing"
)

func makeTestRecursiveAction(t *testing.T) *object.Object {
	t.Helper()
	obj := object.MakeEmptyObjectWithClassName(&recursiveActionClassName)
	if ret := recursiveActionInit([]interface{}{obj}); ret != nil {
		t.Fatalf("recursiveActionInit failed: %v", ret)
	}
	return obj
}

func TestRecursiveActionRawResultAndExec(t *testing.T) {
	initFJPTestEnv()

	action := makeTestRecursiveAction(t)

	// getRawResult returns null for Void
	if res := recursiveActionGetRawResult([]interface{}{action}); res != object.Null {
		t.Fatalf("expected null getRawResult, got %v", res)
	}

	// setRawResult is a no-op returning nil
	if res := recursiveActionSetRawResult([]interface{}{action, object.Null}); res != nil {
		t.Fatalf("expected nil from setRawResult, got %v", res)
	}

	// exec() returns JavaBoolTrue
	if res := recursiveActionExec([]interface{}{action}); res != types.JavaBoolTrue {
		t.Fatalf("expected JavaBoolTrue from exec(), got %v", res)
	}
}

func TestForkJoinTaskLifecycleAndCompletion(t *testing.T) {
	initFJPTestEnv()

	action := makeTestRecursiveAction(t)

	if forkJoinTaskIsDone([]interface{}{action}).(int64) != types.JavaBoolFalse {
		t.Fatalf("new task should not be done")
	}
	if forkJoinTaskIsCancelled([]interface{}{action}).(int64) != types.JavaBoolFalse {
		t.Fatalf("new task should not be cancelled")
	}
	if forkJoinTaskIsCompletedNormally([]interface{}{action}).(int64) != types.JavaBoolFalse {
		t.Fatalf("new task should not be completed normally")
	}
	if forkJoinTaskIsCompletedAbnormally([]interface{}{action}).(int64) != types.JavaBoolFalse {
		t.Fatalf("new task should not be completed abnormally")
	}

	// resultNow / exceptionNow before completion throw IllegalStateException
	if errBlk, ok := forkJoinTaskResultNow([]interface{}{action}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalStateException {
		t.Fatalf("expected IllegalStateException from resultNow on incomplete task, got %v", errBlk)
	}
	if errBlk, ok := forkJoinTaskExceptionNow([]interface{}{action}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalStateException {
		t.Fatalf("expected IllegalStateException from exceptionNow on incomplete task, got %v", errBlk)
	}

	// complete(value)
	val := object.StringObjectFromGoString("done-value")
	forkJoinTaskComplete([]interface{}{action, val})
	if forkJoinTaskIsDone([]interface{}{action}).(int64) != types.JavaBoolTrue {
		t.Fatalf("expected task done after complete")
	}
	if forkJoinTaskIsCompletedNormally([]interface{}{action}).(int64) != types.JavaBoolTrue {
		t.Fatalf("expected task completed normally")
	}
	if got := forkJoinTaskResultNow([]interface{}{action}); got != val {
		t.Fatalf("expected resultNow=%v, got %v", val, got)
	}
	if got := forkJoinTaskJoin([]interface{}{action}); got != val {
		t.Fatalf("expected join=%v, got %v", val, got)
	}
	if got := forkJoinTaskGet([]interface{}{action}); got != val {
		t.Fatalf("expected get=%v, got %v", val, got)
	}

	// cancel on already-completed task returns false
	if got := forkJoinTaskCancel([]interface{}{action, types.JavaBoolTrue}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected cancel on completed task to return false")
	}

	// reinitialize resets status
	forkJoinTaskReinitialize([]interface{}{action})
	if forkJoinTaskIsDone([]interface{}{action}).(int64) != types.JavaBoolFalse {
		t.Fatalf("expected task not done after reinitialize")
	}
}

func TestForkJoinTaskCancelAndExceptionalCompletion(t *testing.T) {
	initFJPTestEnv()

	// Cancellation
	t1 := makeTestRecursiveAction(t)
	if got := forkJoinTaskCancel([]interface{}{t1, types.JavaBoolFalse}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected cancel to return true")
	}
	if forkJoinTaskIsDone([]interface{}{t1}).(int64) != types.JavaBoolTrue ||
		forkJoinTaskIsCancelled([]interface{}{t1}).(int64) != types.JavaBoolTrue ||
		forkJoinTaskIsCompletedAbnormally([]interface{}{t1}).(int64) != types.JavaBoolTrue {
		t.Fatalf("unexpected flags on cancelled task")
	}
	if errBlk, ok := forkJoinTaskJoin([]interface{}{t1}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.CancellationException {
		t.Fatalf("expected CancellationException from join(), got %v", errBlk)
	}
	if errBlk, ok := forkJoinTaskGet([]interface{}{t1}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.CancellationException {
		t.Fatalf("expected CancellationException from get(), got %v", errBlk)
	}

	// completeExceptionally
	t2 := makeTestRecursiveAction(t)
	exName := "java/lang/RuntimeException"
	exObj := object.MakeEmptyObjectWithClassName(&exName)
	forkJoinTaskCompleteExceptionally([]interface{}{t2, exObj})
	if forkJoinTaskIsCompletedAbnormally([]interface{}{t2}).(int64) != types.JavaBoolTrue {
		t.Fatalf("expected isCompletedAbnormally=true")
	}
	if got := forkJoinTaskGetException([]interface{}{t2}); got != exObj {
		t.Fatalf("expected getException=%v, got %v", exObj, got)
	}
	if got := forkJoinTaskExceptionNow([]interface{}{t2}); got != exObj {
		t.Fatalf("expected exceptionNow=%v, got %v", exObj, got)
	}
	if errBlk, ok := forkJoinTaskGet([]interface{}{t2}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.ExecutionException {
		t.Fatalf("expected ExecutionException from get(), got %v", errBlk)
	}
	if errBlk, ok := forkJoinTaskJoin([]interface{}{t2}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.CompletionException {
		t.Fatalf("expected CompletionException from join(), got %v", errBlk)
	}
}

func TestForkJoinTaskTags(t *testing.T) {
	initFJPTestEnv()

	action := makeTestRecursiveAction(t)
	if got := forkJoinTaskGetTag([]interface{}{action}).(int64); got != 0 {
		t.Fatalf("expected initial tag 0, got %d", got)
	}

	// 16-bit signed truncation check
	old := forkJoinTaskSetTag([]interface{}{action, int64(32768)}).(int64)
	if old != 0 {
		t.Fatalf("expected old tag 0, got %d", old)
	}
	if got := forkJoinTaskGetTag([]interface{}{action}).(int64); got != -32768 {
		t.Fatalf("expected wrapped short tag -32768, got %d", got)
	}

	// CAS failure and success
	if got := forkJoinTaskCompareAndSetTag([]interface{}{action, int64(1), int64(2)}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected CAS to fail on mismatch")
	}
	if got := forkJoinTaskCompareAndSetTag([]interface{}{action, int64(-32768), int64(77)}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected CAS to succeed")
	}
	if got := forkJoinTaskGetTag([]interface{}{action}).(int64); got != 77 {
		t.Fatalf("expected tag 77, got %d", got)
	}
}

func TestForkJoinTaskInvokeAllAndAdapt(t *testing.T) {
	initFJPTestEnv()
	defer resetCommonPoolForTest()

	// invokeAll(t1, t2)
	a1 := makeTestRecursiveAction(t)
	a2 := makeTestRecursiveAction(t)
	if res := forkJoinTaskInvokeAllTwo([]interface{}{a1, a2}); res != nil {
		t.Fatalf("invokeAll(a1, a2) failed: %v", res)
	}
	if forkJoinTaskIsDone([]interface{}{a1}).(int64) != types.JavaBoolTrue ||
		forkJoinTaskIsDone([]interface{}{a2}).(int64) != types.JavaBoolTrue {
		t.Fatalf("expected both tasks done after invokeAll")
	}

	// invokeAll with null task -> NullPointerException
	if errBlk, ok := forkJoinTaskInvokeAllTwo([]interface{}{a1, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException, got %v", errBlk)
	}

	// invokeAll(array)
	a3 := makeTestRecursiveAction(t)
	a4 := makeTestRecursiveAction(t)
	arrObj := object.Make1DimRefArray(forkJoinTaskClassName, 2)
	arrObj.FieldTable["value"] = object.Field{Ftype: types.RefArray, Fvalue: []*object.Object{a3, a4}}
	if res := forkJoinTaskInvokeAllArray([]interface{}{arrObj}); res != nil {
		t.Fatalf("invokeAll(array) failed: %v", res)
	}
	if forkJoinTaskIsDone([]interface{}{a3}).(int64) != types.JavaBoolTrue ||
		forkJoinTaskIsDone([]interface{}{a4}).(int64) != types.JavaBoolTrue {
		t.Fatalf("expected array tasks done")
	}

	// adapt(Runnable, result)
	runnableClass := "java/lang/Object"
	runnableObj := object.MakeEmptyObjectWithClassName(&runnableClass)
	expectedVal := object.StringObjectFromGoString("adapted-ok")
	adapted := forkJoinTaskAdaptRunnableResult([]interface{}{runnableObj, expectedVal}).(*object.Object)
	if got := forkJoinTaskInvoke([]interface{}{adapted}); got != expectedVal {
		t.Fatalf("expected adapted result %v, got %v", expectedVal, got)
	}

	// adapt(null) -> NullPointerException
	if errBlk, ok := forkJoinTaskAdaptRunnable([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException for adapt(null), got %v", errBlk)
	}
	if errBlk, ok := forkJoinTaskAdaptCallable([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException for adapt(null callable), got %v", errBlk)
	}
}
