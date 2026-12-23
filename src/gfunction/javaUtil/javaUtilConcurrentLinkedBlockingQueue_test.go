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
	"math"
	"sync"
	"testing"
	"time"
)

func makeLinkedBlockingQueueTestObj(t *testing.T, capacity int64) *object.Object {
	t.Helper()
	q := object.MakeEmptyObjectWithClassName(&linkedBlockingQueueClassName)
	var err interface{}
	if capacity < 0 {
		err = linkedBlockingQueueInitDefault([]interface{}{q})
	} else {
		err = linkedBlockingQueueInitCapacity([]interface{}{q, capacity})
	}
	if err != nil {
		t.Fatalf("LinkedBlockingQueue init failed: %v", err)
	}
	return q
}

func TestLinkedBlockingQueueMethodSignatures(t *testing.T) {
	initBQTestEnv()

	expected := []struct {
		sig          string
		paramSlots   int
		needsContext bool
	}{
		{"java/util/concurrent/LinkedBlockingQueue.<clinit>()V", 0, false},
		{"java/util/concurrent/LinkedBlockingQueue.<init>()V", 0, false},
		{"java/util/concurrent/LinkedBlockingQueue.<init>(I)V", 1, false},
		{"java/util/concurrent/LinkedBlockingQueue.<init>(Ljava/util/Collection;)V", 1, true},
		{"java/util/concurrent/LinkedBlockingQueue.add(Ljava/lang/Object;)Z", 1, false},
		{"java/util/concurrent/LinkedBlockingQueue.offer(Ljava/lang/Object;)Z", 1, false},
		{"java/util/concurrent/LinkedBlockingQueue.put(Ljava/lang/Object;)V", 1, true},
		{"java/util/concurrent/LinkedBlockingQueue.offer(Ljava/lang/Object;JLjava/util/concurrent/TimeUnit;)Z", 3, true},
		{"java/util/concurrent/LinkedBlockingQueue.poll()Ljava/lang/Object;", 0, false},
		{"java/util/concurrent/LinkedBlockingQueue.take()Ljava/lang/Object;", 0, true},
		{"java/util/concurrent/LinkedBlockingQueue.poll(JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;", 2, true},
		{"java/util/concurrent/LinkedBlockingQueue.peek()Ljava/lang/Object;", 0, false},
		{"java/util/concurrent/LinkedBlockingQueue.element()Ljava/lang/Object;", 0, false},
		{"java/util/concurrent/LinkedBlockingQueue.remove()Ljava/lang/Object;", 0, false},
		{"java/util/concurrent/LinkedBlockingQueue.size()I", 0, false},
		{"java/util/concurrent/LinkedBlockingQueue.isEmpty()Z", 0, false},
		{"java/util/concurrent/LinkedBlockingQueue.remainingCapacity()I", 0, false},
		{"java/util/concurrent/LinkedBlockingQueue.remove(Ljava/lang/Object;)Z", 1, true},
		{"java/util/concurrent/LinkedBlockingQueue.contains(Ljava/lang/Object;)Z", 1, true},
		{"java/util/concurrent/LinkedBlockingQueue.toArray()[Ljava/lang/Object;", 0, false},
		{"java/util/concurrent/LinkedBlockingQueue.toArray([Ljava/lang/Object;)[Ljava/lang/Object;", 1, false},
		{"java/util/concurrent/LinkedBlockingQueue.toString()Ljava/lang/String;", 0, true},
		{"java/util/concurrent/LinkedBlockingQueue.clear()V", 0, false},
		{"java/util/concurrent/LinkedBlockingQueue.drainTo(Ljava/util/Collection;)I", 1, true},
		{"java/util/concurrent/LinkedBlockingQueue.drainTo(Ljava/util/Collection;I)I", 2, true},
		{"java/util/concurrent/LinkedBlockingQueue.iterator()Ljava/util/Iterator;", 0, false},
		{"java/util/concurrent/LinkedBlockingQueue.addAll(Ljava/util/Collection;)Z", 1, true},
		{"java/util/concurrent/LinkedBlockingQueue.containsAll(Ljava/util/Collection;)Z", 1, true},
		{"java/util/concurrent/LinkedBlockingQueue.removeAll(Ljava/util/Collection;)Z", 1, true},
		{"java/util/concurrent/LinkedBlockingQueue.retainAll(Ljava/util/Collection;)Z", 1, true},
		{"java/util/concurrent/LinkedBlockingQueue.forEach(Ljava/util/function/Consumer;)V", 1, true},
		{"java/util/concurrent/LinkedBlockingQueue.removeIf(Ljava/util/function/Predicate;)Z", 1, true},
		{"java/util/concurrent/LinkedBlockingQueue.stream()Ljava/util/stream/Stream;", 0, true},
		{"java/util/concurrent/LinkedBlockingQueue.parallelStream()Ljava/util/stream/Stream;", 0, true},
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

func TestLinkedBlockingQueueConstructors(t *testing.T) {
	initBQTestEnv()

	// Default constructor has Integer.MAX_VALUE capacity
	qDef := makeLinkedBlockingQueueTestObj(t, -1)
	if got := bqRemainingCapacity([]interface{}{qDef}).(int64); got != math.MaxInt32 {
		t.Fatalf("expected default remainingCapacity=%d, got %d", math.MaxInt32, got)
	}
	bqAdd([]interface{}{qDef, object.StringObjectFromGoString("x")})
	if got := bqRemainingCapacity([]interface{}{qDef}).(int64); got != math.MaxInt32-1 {
		t.Fatalf("expected remainingCapacity=%d after 1 add, got %d", math.MaxInt32-1, got)
	}

	// Capacity <= 0 -> IllegalArgumentException
	for _, capVal := range []int64{0, -5} {
		q := object.MakeEmptyObjectWithClassName(&linkedBlockingQueueClassName)
		if errBlk, ok := linkedBlockingQueueInitCapacity([]interface{}{q, capVal}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
			t.Fatalf("expected IllegalArgumentException for capacity=%d, got %v", capVal, errBlk)
		}
	}

	// Collection constructor
	src := object.MakeEmptyObjectWithClassName(&classNameArrayList)
	arraylistInit([]interface{}{src})
	arraylistAdd([]interface{}{src, object.StringObjectFromGoString("alpha")})
	arraylistAdd([]interface{}{src, object.StringObjectFromGoString("beta")})

	qColl := object.MakeEmptyObjectWithClassName(&linkedBlockingQueueClassName)
	if err := linkedBlockingQueueInitCollection([]interface{}{qColl, src}); err != nil {
		t.Fatalf("collection init failed: %v", err)
	}
	if got := bqSize([]interface{}{qColl}).(int64); got != 2 {
		t.Fatalf("expected size=2, got %d", got)
	}
	if got := object.GoStringFromStringObject(bqToString([]interface{}{qColl}).(*object.Object)); got != "[alpha, beta]" {
		t.Fatalf("expected '[alpha, beta]', got %q", got)
	}

	// Null collection -> NullPointerException
	qNull := object.MakeEmptyObjectWithClassName(&linkedBlockingQueueClassName)
	if errBlk, ok := linkedBlockingQueueInitCollection([]interface{}{qNull, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException for null collection")
	}

	// Collection with null element -> NullPointerException
	arraylistAdd([]interface{}{src, object.Null})
	qNullElem := object.MakeEmptyObjectWithClassName(&linkedBlockingQueueClassName)
	if errBlk, ok := linkedBlockingQueueInitCollection([]interface{}{qNullElem, src}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException for null element in collection")
	}
}

func TestLinkedBlockingQueueBoundedProducerConsumerAndDrainRollback(t *testing.T) {
	initBQTestEnv()

	// Bounded LinkedBlockingQueue producer/consumer stress test
	q := makeLinkedBlockingQueueTestObj(t, 2)
	const total = 20
	var produced, consumed []int64
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 0; i < total; i++ {
			if err := bqPut([]interface{}{q, object.StringObjectFromGoString("item-" + string(rune('a'+i)))}); err != nil {
				t.Errorf("put failed at %d: %v", i, err)
				return
			}
			produced = append(produced, int64(i))
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < total; i++ {
			v := bqTake([]interface{}{q})
			if _, isErr := v.(*ghelpers.GErrBlk); isErr {
				t.Errorf("take failed at %d: %v", i, v)
				return
			}
			consumed = append(consumed, int64(i))
		}
	}()

	wg.Wait()
	if len(produced) != total || len(consumed) != total {
		t.Fatalf("expected %d produced and consumed, got %d/%d", total, len(produced), len(consumed))
	}
	if got := bqIsEmpty([]interface{}{q}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected queue empty after producer/consumer test")
	}

	// Drain into a bounded ArrayBlockingQueue that is smaller -> IllegalStateException and undrained items preserved
	srcQ := makeLinkedBlockingQueueTestObj(t, 5)
	s1 := object.StringObjectFromGoString("1")
	s2 := object.StringObjectFromGoString("2")
	s3 := object.StringObjectFromGoString("3")
	bqAdd([]interface{}{srcQ, s1})
	bqAdd([]interface{}{srcQ, s2})
	bqAdd([]interface{}{srcQ, s3})

	smallDst := makeArrayBlockingQueueTestObj(t, 2, false)
	if errBlk, ok := bqDrainTo([]interface{}{srcQ, smallDst}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalStateException {
		t.Fatalf("expected IllegalStateException draining into smaller bounded queue, got %v", errBlk)
	}
	if got := bqSize([]interface{}{smallDst}).(int64); got != 2 {
		t.Fatalf("expected smallDst to have 2 items, got %d", got)
	}
	if got := bqSize([]interface{}{srcQ}).(int64); got != 1 {
		t.Fatalf("expected srcQ to preserve 1 undrained item, got %d", got)
	}
	if got := bqPeek([]interface{}{srcQ}); got != s3 {
		t.Fatalf("expected remaining item in srcQ to be s3, got %v", got)
	}
}

func TestLinkedBlockingQueueStreamAndTimedOffer(t *testing.T) {
	initBQTestEnv()

	q := makeLinkedBlockingQueueTestObj(t, 1)
	msUnit := getTestTimeUnit(t, MILLISECONDS)
	s1 := object.StringObjectFromGoString("only")
	s2 := object.StringObjectFromGoString("next")

	if got := bqOfferTimeout([]interface{}{q, s1, int64(0), msUnit}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected offer(s1, 0, ms) on empty queue to succeed")
	}

	// Timed offer succeeds when consumer removes element before timeout
	go func() {
		time.Sleep(20 * time.Millisecond)
		bqPoll([]interface{}{q})
	}()
	if got := bqOfferTimeout([]interface{}{q, s2, int64(500), msUnit}).(int64); got != types.JavaBoolTrue {
		t.Fatalf("expected timed offer to succeed once space opens")
	}

	// Stream extraction works on LinkedBlockingQueue
	streamObj := collectionStream([]interface{}{q}).(*object.Object)
	_, elems, parallel, gerr := getStreamElements(streamObj)
	if gerr != nil {
		t.Fatalf("stream() failed: %v", gerr)
	}
	if parallel || len(elems) != 1 || elems[0] != s2 {
		t.Fatalf("unexpected stream elements: parallel=%v elems=%v", parallel, elems)
	}
}
