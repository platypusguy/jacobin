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
	"sync"
	"testing"
	"time"
)

func initBQTestEnv() {
	globals.InitGlobals("test")
	classloader.InitMethodArea()
	Load_Util_ArrayList()
	Load_Util_LinkedList()
	Load_Util_Iterator()
	Load_Util_Stream_Stream()
	Load_Util_Concurrent_TimeUnit()
	Load_Util_Concurrent_ArrayBlockingQueue()
	Load_Util_Concurrent_LinkedBlockingQueue()
	timeUnitClinit(nil)
}

func makeArrayBlockingQueueTestObj(t *testing.T, capacity int64, fair bool) *object.Object {
	t.Helper()
	q := object.MakeEmptyObjectWithClassName(&arrayBlockingQueueClassName)
	fairVal := types.JavaBoolFalse
	if fair {
		fairVal = types.JavaBoolTrue
	}
	if err := arrayBlockingQueueInitCapacityFair([]interface{}{q, capacity, fairVal}); err != nil {
		t.Fatalf("ArrayBlockingQueue init failed: %v", err)
	}
	return q
}

func makeTestThreadAndFS(tid int) (*object.Object, *list.List) {
	thClass := "java/lang/Thread"
	th := object.MakeEmptyObjectWithClassName(&thClass)
	th.FieldTable["ID"] = object.Field{Ftype: types.Int, Fvalue: int64(tid)}
	th.FieldTable["interrupted"] = object.Field{Ftype: types.Int, Fvalue: types.JavaBoolFalse}

	gr := globals.GetGlobalRef()
	gr.ThreadLock.Lock()
	gr.Threads[tid] = th
	gr.ThreadLock.Unlock()

	fs := frames.CreateFrameStack()
	fr := frames.CreateFrame(4)
	fr.Thread = tid
	_ = frames.PushFrame(fs, fr)
	return th, fs
}

func TestArrayBlockingQueueMethodSignatures(t *testing.T) {
	initBQTestEnv()

	expected := []struct {
		sig          string
		paramSlots   int
		needsContext bool
	}{
		{"java/util/concurrent/ArrayBlockingQueue.<clinit>()V", 0, false},
		{"java/util/concurrent/ArrayBlockingQueue.<init>(I)V", 1, false},
		{"java/util/concurrent/ArrayBlockingQueue.<init>(IZ)V", 2, false},
		{"java/util/concurrent/ArrayBlockingQueue.<init>(IZLjava/util/Collection;)V", 3, true},
		{"java/util/concurrent/ArrayBlockingQueue.add(Ljava/lang/Object;)Z", 1, false},
		{"java/util/concurrent/ArrayBlockingQueue.offer(Ljava/lang/Object;)Z", 1, false},
		{"java/util/concurrent/ArrayBlockingQueue.put(Ljava/lang/Object;)V", 1, true},
		{"java/util/concurrent/ArrayBlockingQueue.offer(Ljava/lang/Object;JLjava/util/concurrent/TimeUnit;)Z", 3, true},
		{"java/util/concurrent/ArrayBlockingQueue.poll()Ljava/lang/Object;", 0, false},
		{"java/util/concurrent/ArrayBlockingQueue.take()Ljava/lang/Object;", 0, true},
		{"java/util/concurrent/ArrayBlockingQueue.poll(JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;", 2, true},
		{"java/util/concurrent/ArrayBlockingQueue.peek()Ljava/lang/Object;", 0, false},
		{"java/util/concurrent/ArrayBlockingQueue.element()Ljava/lang/Object;", 0, false},
		{"java/util/concurrent/ArrayBlockingQueue.remove()Ljava/lang/Object;", 0, false},
		{"java/util/concurrent/ArrayBlockingQueue.size()I", 0, false},
		{"java/util/concurrent/ArrayBlockingQueue.isEmpty()Z", 0, false},
		{"java/util/concurrent/ArrayBlockingQueue.remainingCapacity()I", 0, false},
		{"java/util/concurrent/ArrayBlockingQueue.remove(Ljava/lang/Object;)Z", 1, true},
		{"java/util/concurrent/ArrayBlockingQueue.contains(Ljava/lang/Object;)Z", 1, true},
		{"java/util/concurrent/ArrayBlockingQueue.toArray()[Ljava/lang/Object;", 0, false},
		{"java/util/concurrent/ArrayBlockingQueue.toArray([Ljava/lang/Object;)[Ljava/lang/Object;", 1, false},
		{"java/util/concurrent/ArrayBlockingQueue.toString()Ljava/lang/String;", 0, true},
		{"java/util/concurrent/ArrayBlockingQueue.clear()V", 0, false},
		{"java/util/concurrent/ArrayBlockingQueue.drainTo(Ljava/util/Collection;)I", 1, true},
		{"java/util/concurrent/ArrayBlockingQueue.drainTo(Ljava/util/Collection;I)I", 2, true},
		{"java/util/concurrent/ArrayBlockingQueue.iterator()Ljava/util/Iterator;", 0, false},
		{"java/util/concurrent/ArrayBlockingQueue.addAll(Ljava/util/Collection;)Z", 1, true},
		{"java/util/concurrent/ArrayBlockingQueue.containsAll(Ljava/util/Collection;)Z", 1, true},
		{"java/util/concurrent/ArrayBlockingQueue.removeAll(Ljava/util/Collection;)Z", 1, true},
		{"java/util/concurrent/ArrayBlockingQueue.retainAll(Ljava/util/Collection;)Z", 1, true},
		{"java/util/concurrent/ArrayBlockingQueue.forEach(Ljava/util/function/Consumer;)V", 1, true},
		{"java/util/concurrent/ArrayBlockingQueue.removeIf(Ljava/util/function/Predicate;)Z", 1, true},
		{"java/util/concurrent/ArrayBlockingQueue.stream()Ljava/util/stream/Stream;", 0, true},
		{"java/util/concurrent/ArrayBlockingQueue.parallelStream()Ljava/util/stream/Stream;", 0, true},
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

func TestArrayBlockingQueueConstructorsAndErrors(t *testing.T) {
	initBQTestEnv()

	// capacity <= 0 -> IllegalArgumentException
	for _, capVal := range []int64{0, -1, -100} {
		q := object.MakeEmptyObjectWithClassName(&arrayBlockingQueueClassName)
		res := arrayBlockingQueueInitCapacity([]interface{}{q, capVal})
		errBlk, ok := res.(*ghelpers.GErrBlk)
		if !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
			t.Fatalf("expected IllegalArgumentException for capacity=%d, got %v", capVal, res)
		}
	}

	// Null collection -> NullPointerException
	qNullColl := object.MakeEmptyObjectWithClassName(&arrayBlockingQueueClassName)
	if errBlk, ok := arrayBlockingQueueInitCapacityFairCollection([]interface{}{qNullColl, int64(3), types.JavaBoolTrue, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException for null collection, got %v", errBlk)
	}

	// Collection with valid elements
	srcList := object.MakeEmptyObjectWithClassName(&classNameArrayList)
	arraylistInit([]interface{}{srcList})
	arraylistAdd([]interface{}{srcList, object.StringObjectFromGoString("a")})
	arraylistAdd([]interface{}{srcList, object.StringObjectFromGoString("b")})

	qColl := object.MakeEmptyObjectWithClassName(&arrayBlockingQueueClassName)
	if err := arrayBlockingQueueInitCapacityFairCollection([]interface{}{qColl, int64(3), types.JavaBoolTrue, srcList}); err != nil {
		t.Fatalf("init with collection failed: %v", err)
	}
	if got := bqSize([]interface{}{qColl}).(int64); got != 2 {
		t.Fatalf("expected size=2, got %d", got)
	}
	if got := bqRemainingCapacity([]interface{}{qColl}).(int64); got != 1 {
		t.Fatalf("expected remainingCapacity=1, got %d", got)
	}

	// Collection larger than capacity -> IllegalArgumentException
	qTooSmall := object.MakeEmptyObjectWithClassName(&arrayBlockingQueueClassName)
	if errBlk, ok := arrayBlockingQueueInitCapacityFairCollection([]interface{}{qTooSmall, int64(1), types.JavaBoolFalse, srcList}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException when collection exceeds capacity, got %v", errBlk)
	}

	// Collection containing null element -> NullPointerException
	srcWithNull := object.MakeEmptyObjectWithClassName(&classNameArrayList)
	arraylistInit([]interface{}{srcWithNull})
	arraylistAdd([]interface{}{srcWithNull, object.StringObjectFromGoString("ok")})
	arraylistAdd([]interface{}{srcWithNull, object.Null})
	qNullElem := object.MakeEmptyObjectWithClassName(&arrayBlockingQueueClassName)
	if errBlk, ok := arrayBlockingQueueInitCapacityFairCollection([]interface{}{qNullElem, int64(5), types.JavaBoolFalse, srcWithNull}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException when collection contains null, got %v", errBlk)
	}
}

func TestArrayBlockingQueueBasicOperations(t *testing.T) {
	initBQTestEnv()

	q := makeArrayBlockingQueueTestObj(t, 2, false)
	s1 := object.StringObjectFromGoString("one")
	s2 := object.StringObjectFromGoString("two")
	s3 := object.StringObjectFromGoString("three")

	// Empty queue checks
	if got := bqIsEmpty([]interface{}{q}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected isEmpty=true")
	}
	if got := bqSize([]interface{}{q}).(int64); got != 0 {
		t.Fatalf("expected size=0, got %d", got)
	}
	if got := bqRemainingCapacity([]interface{}{q}).(int64); got != 2 {
		t.Fatalf("expected remainingCapacity=2, got %d", got)
	}
	if got := bqPeek([]interface{}{q}); got != object.Null {
		t.Fatalf("expected peek=Null, got %v", got)
	}
	if got := bqPoll([]interface{}{q}); got != object.Null {
		t.Fatalf("expected poll=Null, got %v", got)
	}
	if errBlk, ok := bqElement([]interface{}{q}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NoSuchElementException {
		t.Fatalf("expected NoSuchElementException on element(), got %v", errBlk)
	}
	if errBlk, ok := bqRemoveHead([]interface{}{q}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NoSuchElementException {
		t.Fatalf("expected NoSuchElementException on remove(), got %v", errBlk)
	}

	// Null element rejection
	if errBlk, ok := bqAdd([]interface{}{q, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException on add(null)")
	}
	if errBlk, ok := bqOffer([]interface{}{q, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException on offer(null)")
	}
	if errBlk, ok := bqPut([]interface{}{q, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException on put(null)")
	}

	// Add / Offer up to capacity
	if got := bqAdd([]interface{}{q, s1}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("add(s1) failed")
	}
	if got := bqOffer([]interface{}{q, s2}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("offer(s2) failed")
	}
	if got := bqRemainingCapacity([]interface{}{q}).(int64); got != 0 {
		t.Fatalf("expected remainingCapacity=0, got %d", got)
	}

	// Queue full behavior
	if got := bqOffer([]interface{}{q, s3}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected offer on full queue to return false")
	}
	if errBlk, ok := bqAdd([]interface{}{q, s3}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalStateException {
		t.Fatalf("expected IllegalStateException on add to full queue, got %v", errBlk)
	}

	// peek, element, contains, toString
	if got := bqPeek([]interface{}{q}); got != s1 {
		t.Fatalf("expected peek=s1, got %v", got)
	}
	if got := bqElement([]interface{}{q}); got != s1 {
		t.Fatalf("expected element=s1, got %v", got)
	}
	if got := bqContains([]interface{}{q, object.StringObjectFromGoString("two")}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected contains('two')=true")
	}
	if got := bqContains([]interface{}{q, object.Null}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected contains(null)=false")
	}
	if got := object.GoStringFromStringObject(bqToString([]interface{}{q}).(*object.Object)); got != "[one, two]" {
		t.Fatalf("expected toString='[one, two]', got %q", got)
	}

	// FIFO poll / remove
	if got := bqPoll([]interface{}{q}); got != s1 {
		t.Fatalf("expected poll=s1, got %v", got)
	}
	if got := bqRemoveHead([]interface{}{q}); got != s2 {
		t.Fatalf("expected remove=s2, got %v", got)
	}
	if got := bqIsEmpty([]interface{}{q}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected isEmpty=true after draining")
	}
	if got := object.GoStringFromStringObject(bqToString([]interface{}{q}).(*object.Object)); got != "[]" {
		t.Fatalf("expected empty toString='[]', got %q", got)
	}
}

func TestArrayBlockingQueueBlockingPutTakeAndTimeouts(t *testing.T) {
	initBQTestEnv()

	q := makeArrayBlockingQueueTestObj(t, 1, true)
	msUnit := getTestTimeUnit(t, MILLISECONDS)

	// poll(timeout) on empty queue times out and returns Null
	if got := bqPollTimeout([]interface{}{q, int64(20), msUnit}); got != object.Null {
		t.Fatalf("expected timed poll on empty queue to return Null, got %v", got)
	}

	// poll(timeout, null) -> NullPointerException
	if errBlk, ok := bqPollTimeout([]interface{}{q, int64(10), object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException on null TimeUnit in poll, got %v", errBlk)
	}

	// put fills the queue; offer(timeout) times out and returns false
	s1 := object.StringObjectFromGoString("first")
	s2 := object.StringObjectFromGoString("second")
	if res := bqPut([]interface{}{q, s1}); res != nil {
		t.Fatalf("put(s1) failed: %v", res)
	}
	if got := bqOfferTimeout([]interface{}{q, s2, int64(20), msUnit}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected offer(timeout) on full queue to return false")
	}

	// Blocking put unblocks when another goroutine calls take
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		time.Sleep(25 * time.Millisecond)
		taken := bqTake([]interface{}{q})
		if taken != s1 {
			t.Errorf("expected take()=s1, got %v", taken)
		}
	}()
	if res := bqPut([]interface{}{q, s2}); res != nil {
		t.Fatalf("blocking put(s2) failed: %v", res)
	}
	wg.Wait()

	// Remaining item in queue must be s2; timed poll with timeout=0 still returns immediately when non-empty
	if got := bqPollTimeout([]interface{}{q, int64(0), msUnit}); got != s2 {
		t.Fatalf("expected poll(0) on non-empty queue to return s2, got %v", got)
	}

	// Blocking take unblocks when another goroutine puts
	s3 := object.StringObjectFromGoString("third")
	wg.Add(1)
	go func() {
		defer wg.Done()
		time.Sleep(25 * time.Millisecond)
		bqOffer([]interface{}{q, s3})
	}()
	if got := bqTake([]interface{}{q}); got != s3 {
		t.Fatalf("blocking take() expected s3, got %v", got)
	}
	wg.Wait()
}

func TestArrayBlockingQueueInterruption(t *testing.T) {
	initBQTestEnv()

	q := makeArrayBlockingQueueTestObj(t, 1, false)
	msUnit := getTestTimeUnit(t, MILLISECONDS)

	// Pre-interrupted thread on take() -> InterruptedException
	th, fs := makeTestThreadAndFS(9001)
	interruptThreadObject(th)
	if errBlk, ok := bqTake([]interface{}{fs, q}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.InterruptedException {
		t.Fatalf("expected InterruptedException on take(), got %v", errBlk)
	}

	// Interrupt while blocked in take()
	go func() {
		time.Sleep(20 * time.Millisecond)
		interruptThreadObject(th)
	}()
	if errBlk, ok := bqTake([]interface{}{fs, q}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.InterruptedException {
		t.Fatalf("expected InterruptedException when interrupted during take(), got %v", errBlk)
	}

	// Fill queue, then interrupt while blocked in put()
	bqOffer([]interface{}{q, object.StringObjectFromGoString("full")})
	go func() {
		time.Sleep(20 * time.Millisecond)
		interruptThreadObject(th)
	}()
	if errBlk, ok := bqPut([]interface{}{fs, q, object.StringObjectFromGoString("blocked")}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.InterruptedException {
		t.Fatalf("expected InterruptedException when interrupted during put(), got %v", errBlk)
	}

	// Pre-interrupted thread on offer(timeout) -> InterruptedException
	interruptThreadObject(th)
	if errBlk, ok := bqOfferTimeout([]interface{}{fs, q, object.StringObjectFromGoString("x"), int64(50), msUnit}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.InterruptedException {
		t.Fatalf("expected InterruptedException on offer(timeout), got %v", errBlk)
	}
}

func TestArrayBlockingQueueDrainToIteratorToArrayAndCollectionOps(t *testing.T) {
	initBQTestEnv()

	q := makeArrayBlockingQueueTestObj(t, 5, false)
	s1 := object.StringObjectFromGoString("a")
	s2 := object.StringObjectFromGoString("b")
	s3 := object.StringObjectFromGoString("c")
	s4 := object.StringObjectFromGoString("d")
	bqAdd([]interface{}{q, s1})
	bqAdd([]interface{}{q, s2})
	bqAdd([]interface{}{q, s3})
	bqAdd([]interface{}{q, s4})

	// remove(Object)
	if got := bqRemoveObject([]interface{}{q, object.StringObjectFromGoString("b")}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected remove('b')=true")
	}
	if got := bqRemoveObject([]interface{}{q, object.StringObjectFromGoString("missing")}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected remove('missing')=false")
	}
	if got := bqRemoveObject([]interface{}{q, object.Null}).(int64); got != types.JavaBoolFalse {
		t.Fatalf("expected remove(null)=false")
	}

	// toArray() and toArray(T[])
	arrObj := bqToArray([]interface{}{q}).(*object.Object)
	arrSlice := arrObj.FieldTable["value"].Fvalue.([]*object.Object)
	if len(arrSlice) != 3 || arrSlice[0] != s1 || arrSlice[1] != s3 || arrSlice[2] != s4 {
		t.Fatalf("unexpected toArray() result: %v", arrSlice)
	}

	// toArray(larger array) sets trailing Null sentinel
	bigBacking := []*object.Object{s1, s2, s3, s4, s1}
	bigArr := object.MakePrimitiveObject("[Ljava/lang/String;", "[Ljava/lang/String;", bigBacking)
	retArr := bqToArrayTyped([]interface{}{q, bigArr}).(*object.Object)
	if retArr != bigArr {
		t.Fatalf("expected toArray(larger) to reuse target array")
	}
	if bigBacking[0] != s1 || bigBacking[1] != s3 || bigBacking[2] != s4 || bigBacking[3] != object.Null {
		t.Fatalf("unexpected toArray(larger) contents: %v", bigBacking)
	}

	// iterator() with remove()
	iter := bqIterator([]interface{}{q}).(*object.Object)
	if errBlk, ok := iteratorRemove([]interface{}{iter}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalStateException {
		t.Fatalf("expected IllegalStateException on iterator.remove() before next()")
	}
	var seen []string
	for iteratorHasNext([]interface{}{iter}).(int64) == types.JavaBoolTrue {
		el := iteratorNext([]interface{}{iter}).(*object.Object)
		str := object.GoStringFromStringObject(el)
		seen = append(seen, str)
		if str == "c" {
			if res := iteratorRemove([]interface{}{iter}); res != nil {
				t.Fatalf("iterator.remove() failed: %v", res)
			}
		}
	}
	if len(seen) != 3 || seen[0] != "a" || seen[1] != "c" || seen[2] != "d" {
		t.Fatalf("unexpected iterator elements: %v", seen)
	}
	if got := bqSize([]interface{}{q}).(int64); got != 2 {
		t.Fatalf("expected size=2 after iterator.remove(), got %d", got)
	}

	// drainTo(c, maxElements) and drainTo(c)
	dst := object.MakeEmptyObjectWithClassName(&classNameArrayList)
	arraylistInit([]interface{}{dst})

	if errBlk, ok := bqDrainTo([]interface{}{q, q}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException on drainTo(self)")
	}
	if errBlk, ok := bqDrainTo([]interface{}{q, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException on drainTo(null)")
	}
	if got := bqDrainToMax([]interface{}{q, dst, int64(0)}).(int64); got != 0 {
		t.Fatalf("expected drainTo(dst, 0) == 0, got %d", got)
	}
	if got := bqDrainToMax([]interface{}{q, dst, int64(1)}).(int64); got != 1 {
		t.Fatalf("expected drainTo(dst, 1) == 1, got %d", got)
	}
	if got := bqDrainTo([]interface{}{q, dst}).(int64); got != 1 {
		t.Fatalf("expected drainTo(dst) == 1, got %d", got)
	}
	if got := bqIsEmpty([]interface{}{q}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected queue empty after drainTo")
	}
	if got := arraylistSize([]interface{}{dst}).(int64); got != 2 {
		t.Fatalf("expected dst size=2, got %d", got)
	}

	// addAll, containsAll, removeAll, retainAll, clear
	if got := bqAddAll([]interface{}{q, dst}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected addAll=true")
	}
	if got := bqContainsAll([]interface{}{q, dst}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected containsAll=true")
	}
	onlyA := object.MakeEmptyObjectWithClassName(&classNameArrayList)
	arraylistInit([]interface{}{onlyA})
	arraylistAdd([]interface{}{onlyA, object.StringObjectFromGoString("a")})
	if got := bqRetainAll([]interface{}{q, onlyA}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected retainAll=true")
	}
	if got := bqSize([]interface{}{q}).(int64); got != 1 {
		t.Fatalf("expected size=1 after retainAll, got %d", got)
	}
	if got := bqRemoveAll([]interface{}{q, onlyA}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected removeAll=true")
	}
	if got := bqIsEmpty([]interface{}{q}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected empty after removeAll")
	}

	bqAdd([]interface{}{q, s1})
	bqClear([]interface{}{q})
	if got := bqSize([]interface{}{q}).(int64); got != 0 {
		t.Fatalf("expected size=0 after clear()")
	}
}
