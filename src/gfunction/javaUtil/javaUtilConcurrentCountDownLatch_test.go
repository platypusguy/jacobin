/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaUtil

import (
	"jacobin/src/excNames"
	"jacobin/src/frames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"strings"
	"sync"
	"testing"
	"time"
)

func newCountDownLatchObj() *object.Object {
	className := "java/util/concurrent/CountDownLatch"
	return object.MakeEmptyObjectWithClassName(&className)
}

func TestCountDownLatch_MethodSignatures(t *testing.T) {
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)

	Load_Util_Concurrent_CountDownLatch()

	tests := []struct {
		sig          string
		paramSlots   int
		needsContext bool
	}{
		{"java/util/concurrent/CountDownLatch.<clinit>()V", 0, false},
		{"java/util/concurrent/CountDownLatch.<init>(I)V", 1, false},
		{"java/util/concurrent/CountDownLatch.await()V", 0, true},
		{"java/util/concurrent/CountDownLatch.await(JLjava/util/concurrent/TimeUnit;)Z", 2, true},
		{"java/util/concurrent/CountDownLatch.countDown()V", 0, false},
		{"java/util/concurrent/CountDownLatch.getCount()J", 0, false},
		{"java/util/concurrent/CountDownLatch.toString()Ljava/lang/String;", 0, false},
	}

	for _, tc := range tests {
		gm, ok := ghelpers.MethodSignatures[tc.sig]
		if !ok {
			t.Fatalf("missing signature %s", tc.sig)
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

func TestCountDownLatch_BasicAndCountDownPastZero(t *testing.T) {
	globals.InitStringPool()
	latch := newCountDownLatchObj()

	if ret := countDownLatchInit([]interface{}{latch, int64(3)}); ret != nil {
		t.Fatalf("countDownLatchInit failed: %v", ret)
	}

	if got := countDownLatchGetCount([]interface{}{latch}).(int64); got != 3 {
		t.Fatalf("expected count 3, got %d", got)
	}

	countDownLatchCountDown([]interface{}{latch})
	if got := countDownLatchGetCount([]interface{}{latch}).(int64); got != 2 {
		t.Fatalf("expected count 2, got %d", got)
	}

	countDownLatchCountDown([]interface{}{latch})
	countDownLatchCountDown([]interface{}{latch})
	if got := countDownLatchGetCount([]interface{}{latch}).(int64); got != 0 {
		t.Fatalf("expected count 0, got %d", got)
	}

	// Extra countDown calls must be no-ops and not panic or go negative.
	if ret := countDownLatchCountDown([]interface{}{latch}); ret != nil {
		t.Fatalf("extra countDown returned error: %v", ret)
	}
	if got := countDownLatchGetCount([]interface{}{latch}).(int64); got != 0 {
		t.Fatalf("expected count to stay 0, got %d", got)
	}

	// await() should return immediately now.
	if ret := countDownLatchAwait([]interface{}{latch}); ret != nil {
		t.Fatalf("expected nil from await on zero latch, got %v", ret)
	}
}

func TestCountDownLatch_ZeroCountInit(t *testing.T) {
	globals.InitStringPool()
	latch := newCountDownLatchObj()

	if ret := countDownLatchInit([]interface{}{latch, int64(0)}); ret != nil {
		t.Fatalf("countDownLatchInit(0) failed: %v", ret)
	}
	if got := countDownLatchGetCount([]interface{}{latch}).(int64); got != 0 {
		t.Fatalf("expected count 0, got %d", got)
	}
	if ret := countDownLatchAwait([]interface{}{latch}); ret != nil {
		t.Fatalf("await() on zero latch failed: %v", ret)
	}

	msUnit := GetTimeUnitInstance(MILLISECONDS)
	// Even with timeout <= 0, await(timeout, unit) returns true if count is already 0.
	res := countDownLatchAwaitTimeout([]interface{}{latch, int64(0), msUnit})
	if b, ok := res.(int64); !ok || b != types.JavaBoolTrue {
		t.Fatalf("expected JavaBoolTrue for zero latch timed await, got %v", res)
	}
	resNeg := countDownLatchAwaitTimeout([]interface{}{latch, int64(-5), msUnit})
	if b, ok := resNeg.(int64); !ok || b != types.JavaBoolTrue {
		t.Fatalf("expected JavaBoolTrue for zero latch with negative timeout, got %v", resNeg)
	}
}

func TestCountDownLatch_ConcurrentAwaitRelease(t *testing.T) {
	globals.InitStringPool()
	latch := newCountDownLatchObj()
	if ret := countDownLatchInit([]interface{}{latch, int64(3)}); ret != nil {
		t.Fatalf("init failed: %v", ret)
	}

	const waiters = 4
	var wg sync.WaitGroup
	wg.Add(waiters)
	released := make(chan int, waiters)

	for i := 0; i < waiters; i++ {
		go func(id int) {
			defer wg.Done()
			res := countDownLatchAwait([]interface{}{latch})
			if res != nil {
				t.Errorf("waiter %d await returned unexpected error: %v", id, res)
				return
			}
			released <- id
		}(i)
	}

	// Count down twice; waiters should still be blocked.
	countDownLatchCountDown([]interface{}{latch})
	countDownLatchCountDown([]interface{}{latch})
	select {
	case id := <-released:
		t.Fatalf("waiter %d released prematurely while count=%d", id, countDownLatchGetCount([]interface{}{latch}).(int64))
	case <-time.After(15 * time.Millisecond):
	}

	// Final countDown releases all waiters.
	countDownLatchCountDown([]interface{}{latch})

	doneCh := make(chan struct{})
	go func() {
		wg.Wait()
		close(doneCh)
	}()

	select {
	case <-doneCh:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for waiters to release")
	}
	close(released)
	if len(released) != waiters {
		t.Fatalf("expected %d released waiters, got %d", waiters, len(released))
	}
}

func TestCountDownLatch_AwaitTimeout(t *testing.T) {
	globals.InitStringPool()
	msUnit := GetTimeUnitInstance(MILLISECONDS)

	// Case 1: timeout expires before count reaches 0
	latch1 := newCountDownLatchObj()
	countDownLatchInit([]interface{}{latch1, int64(1)})

	res := countDownLatchAwaitTimeout([]interface{}{latch1, int64(15), msUnit})
	if b, ok := res.(int64); !ok || b != types.JavaBoolFalse {
		t.Fatalf("expected JavaBoolFalse on timeout, got %v", res)
	}

	// Case 2: zero / negative timeout returns false immediately when count > 0
	resZero := countDownLatchAwaitTimeout([]interface{}{latch1, int64(0), msUnit})
	if b, ok := resZero.(int64); !ok || b != types.JavaBoolFalse {
		t.Fatalf("expected JavaBoolFalse on 0 timeout, got %v", resZero)
	}
	resNeg := countDownLatchAwaitTimeout([]interface{}{latch1, int64(-10), msUnit})
	if b, ok := resNeg.(int64); !ok || b != types.JavaBoolFalse {
		t.Fatalf("expected JavaBoolFalse on negative timeout, got %v", resNeg)
	}

	// Case 3: countDown happens before timeout expires -> returns true
	latch2 := newCountDownLatchObj()
	countDownLatchInit([]interface{}{latch2, int64(1)})

	go func() {
		time.Sleep(10 * time.Millisecond)
		countDownLatchCountDown([]interface{}{latch2})
	}()

	res2 := countDownLatchAwaitTimeout([]interface{}{latch2, int64(2), GetTimeUnitInstance(SECONDS)})
	if b, ok := res2.(int64); !ok || b != types.JavaBoolTrue {
		t.Fatalf("expected JavaBoolTrue when released before timeout, got %v", res2)
	}
}

func TestCountDownLatch_InterruptBeforeWait(t *testing.T) {
	globals.InitStringPool()
	latch := newCountDownLatchObj()
	countDownLatchInit([]interface{}{latch, int64(1)})

	th := object.MakeEmptyObject()
	th.FieldTable["interrupted"] = object.Field{Ftype: types.Int, Fvalue: types.JavaBoolTrue}

	res := countDownLatchAwait([]interface{}{latch, th})
	if err, ok := res.(*ghelpers.GErrBlk); !ok || err.ExceptionType != excNames.InterruptedException {
		t.Fatalf("expected InterruptedException from await, got %v", res)
	}
	if isThreadInterrupted(th) {
		t.Fatalf("expected interrupted flag to be cleared after InterruptedException")
	}

	// Also test timed await with pre-interrupted thread
	th.FieldTable["interrupted"] = object.Field{Ftype: types.Int, Fvalue: types.JavaBoolTrue}
	msUnit := GetTimeUnitInstance(MILLISECONDS)
	resTimed := countDownLatchAwaitTimeout([]interface{}{latch, int64(500), msUnit, th})
	if err, ok := resTimed.(*ghelpers.GErrBlk); !ok || err.ExceptionType != excNames.InterruptedException {
		t.Fatalf("expected InterruptedException from timed await, got %v", resTimed)
	}
	if isThreadInterrupted(th) {
		t.Fatalf("expected interrupted flag to be cleared after timed InterruptedException")
	}
}

func TestCountDownLatch_InterruptWhileWaiting(t *testing.T) {
	globals.InitStringPool()
	latch := newCountDownLatchObj()
	countDownLatchInit([]interface{}{latch, int64(1)})

	th := object.MakeEmptyObject()
	th.FieldTable["interrupted"] = object.Field{Ftype: types.Int, Fvalue: types.JavaBoolFalse}

	errCh := make(chan interface{}, 1)
	go func() {
		errCh <- countDownLatchAwait([]interface{}{latch, th})
	}()

	time.Sleep(15 * time.Millisecond)
	th.ThMutex.Lock()
	th.FieldTable["interrupted"] = object.Field{Ftype: types.Int, Fvalue: types.JavaBoolTrue}
	th.ThMutex.Unlock()

	select {
	case res := <-errCh:
		if err, ok := res.(*ghelpers.GErrBlk); !ok || err.ExceptionType != excNames.InterruptedException {
			t.Fatalf("expected InterruptedException while waiting, got %v", res)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for interrupted await to wake up")
	}
	if isThreadInterrupted(th) {
		t.Fatalf("expected interrupted flag to be cleared")
	}

	// Same check for timed await
	th.ThMutex.Lock()
	th.FieldTable["interrupted"] = object.Field{Ftype: types.Int, Fvalue: types.JavaBoolFalse}
	th.ThMutex.Unlock()

	errCh2 := make(chan interface{}, 1)
	go func() {
		errCh2 <- countDownLatchAwaitTimeout([]interface{}{latch, int64(5), GetTimeUnitInstance(SECONDS), th})
	}()

	time.Sleep(15 * time.Millisecond)
	th.ThMutex.Lock()
	th.FieldTable["interrupted"] = object.Field{Ftype: types.Int, Fvalue: types.JavaBoolTrue}
	th.ThMutex.Unlock()

	select {
	case res := <-errCh2:
		if err, ok := res.(*ghelpers.GErrBlk); !ok || err.ExceptionType != excNames.InterruptedException {
			t.Fatalf("expected InterruptedException during timed await, got %v", res)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for interrupted timed await to wake up")
	}
	if isThreadInterrupted(th) {
		t.Fatalf("expected interrupted flag to be cleared after timed await")
	}
}

func TestCountDownLatch_NeedsContext(t *testing.T) {
	globals.InitGlobals("test")
	globals.InitStringPool()

	th := object.MakeEmptyObject()
	th.FieldTable["interrupted"] = object.Field{Ftype: types.Int, Fvalue: types.JavaBoolFalse}

	thID := 77
	gr := globals.GetGlobalRef()
	gr.ThreadLock.Lock()
	gr.Threads[thID] = th
	gr.ThreadLock.Unlock()

	fs := frames.CreateFrameStack()
	f := frames.CreateFrame(0)
	f.Thread = thID
	_ = frames.PushFrame(fs, f)

	latch := newCountDownLatchObj()
	countDownLatchInit([]interface{}{latch, int64(0)})

	// await() with [fs, latch]
	if res := countDownLatchAwait([]interface{}{fs, latch}); res != nil {
		t.Fatalf("expected nil from NeedsContext await(), got %v", res)
	}

	// await(timeout, unit) with [fs, latch, timeout, unit]
	msUnit := GetTimeUnitInstance(MILLISECONDS)
	res := countDownLatchAwaitTimeout([]interface{}{fs, latch, int64(10), msUnit})
	if b, ok := res.(int64); !ok || b != types.JavaBoolTrue {
		t.Fatalf("expected JavaBoolTrue from NeedsContext await(timeout, unit), got %v", res)
	}
}

func TestCountDownLatch_ToString(t *testing.T) {
	globals.InitStringPool()
	latch := newCountDownLatchObj()
	countDownLatchInit([]interface{}{latch, int64(5)})

	sObj, ok := countDownLatchToString([]interface{}{latch}).(*object.Object)
	if !ok || !object.IsStringObject(sObj) {
		t.Fatalf("expected String object from toString")
	}
	s := object.GoStringFromStringObject(sObj)
	if !strings.HasPrefix(s, "java.util.concurrent.CountDownLatch@") || !strings.HasSuffix(s, "[Count = 5]") {
		t.Fatalf("unexpected toString format: %q", s)
	}

	countDownLatchCountDown([]interface{}{latch})
	sObj2 := countDownLatchToString([]interface{}{latch}).(*object.Object)
	s2 := object.GoStringFromStringObject(sObj2)
	if !strings.HasSuffix(s2, "[Count = 4]") {
		t.Fatalf("expected updated count in toString, got %q", s2)
	}
}

func TestCountDownLatch_DefensiveChecks(t *testing.T) {
	globals.InitStringPool()

	// Init errors
	if err, ok := countDownLatchInit(nil).(*ghelpers.GErrBlk); !ok || err.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE on nil params to init, got %v", err)
	}
	if err, ok := countDownLatchInit([]interface{}{object.Null, int64(1)}).(*ghelpers.GErrBlk); !ok || err.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE on null self to init, got %v", err)
	}
	latch := newCountDownLatchObj()
	if err, ok := countDownLatchInit([]interface{}{latch, int64(-1)}).(*ghelpers.GErrBlk); !ok || err.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException on negative count, got %v", err)
	}

	// Null TimeUnit -> NPE
	countDownLatchInit([]interface{}{latch, int64(1)})
	if err, ok := countDownLatchAwaitTimeout([]interface{}{latch, int64(10), object.Null}).(*ghelpers.GErrBlk); !ok || err.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE on null TimeUnit, got %v", err)
	}

	// Uninitialized latch on all methods -> NPE
	uninit := newCountDownLatchObj()
	if err, ok := countDownLatchAwait([]interface{}{uninit}).(*ghelpers.GErrBlk); !ok || err.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE on uninitialized await, got %v", err)
	}
	if err, ok := countDownLatchAwaitTimeout([]interface{}{uninit, int64(10), GetTimeUnitInstance(MILLISECONDS)}).(*ghelpers.GErrBlk); !ok || err.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE on uninitialized timed await, got %v", err)
	}
	if err, ok := countDownLatchCountDown([]interface{}{uninit}).(*ghelpers.GErrBlk); !ok || err.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE on uninitialized countDown, got %v", err)
	}
	if err, ok := countDownLatchGetCount([]interface{}{uninit}).(*ghelpers.GErrBlk); !ok || err.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE on uninitialized getCount, got %v", err)
	}
	if err, ok := countDownLatchToString([]interface{}{uninit}).(*ghelpers.GErrBlk); !ok || err.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE on uninitialized toString, got %v", err)
	}
}
