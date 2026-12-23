/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaUtil

import (
	"container/list"
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
	"math"
	"strings"
	"sync"
	"time"
)

var arrayBlockingQueueClassName = "java/util/concurrent/ArrayBlockingQueue"

// Load_Util_Concurrent_ArrayBlockingQueue registers java.util.concurrent.ArrayBlockingQueue G-functions.
func Load_Util_Concurrent_ArrayBlockingQueue() {
	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	// Constructors
	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.<init>(I)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: arrayBlockingQueueInitCapacity}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.<init>(IZ)V"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: arrayBlockingQueueInitCapacityFair}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.<init>(IZLjava/util/Collection;)V"] =
		ghelpers.GMeth{ParamSlots: 3, NeedsContext: true, GFunction: arrayBlockingQueueInitCapacityFairCollection}

	// Core Queue / BlockingQueue operations
	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.add(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: bqAdd}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.offer(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: bqOffer}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.put(Ljava/lang/Object;)V"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: bqPut}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.offer(Ljava/lang/Object;JLjava/util/concurrent/TimeUnit;)Z"] =
		ghelpers.GMeth{ParamSlots: 3, NeedsContext: true, GFunction: bqOfferTimeout}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.poll()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: bqPoll}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.take()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: bqTake}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.poll(JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: bqPollTimeout}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.peek()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: bqPeek}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.element()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: bqElement}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.remove()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: bqRemoveHead}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.size()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: bqSize}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.isEmpty()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: bqIsEmpty}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.remainingCapacity()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: bqRemainingCapacity}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.remove(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: bqRemoveObject}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.contains(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: bqContains}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.toArray()[Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: bqToArray}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.toArray([Ljava/lang/Object;)[Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: bqToArrayTyped}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: bqToString}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.clear()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: bqClear}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.drainTo(Ljava/util/Collection;)I"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: bqDrainTo}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.drainTo(Ljava/util/Collection;I)I"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: bqDrainToMax}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.iterator()Ljava/util/Iterator;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: bqIterator}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.spliterator()Ljava/util/Spliterator;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.TrapFunction}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.addAll(Ljava/util/Collection;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: bqAddAll}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.containsAll(Ljava/util/Collection;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: bqContainsAll}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.removeAll(Ljava/util/Collection;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: bqRemoveAll}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.retainAll(Ljava/util/Collection;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: bqRetainAll}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.forEach(Ljava/util/function/Consumer;)V"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: bqForEach}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.removeIf(Ljava/util/function/Predicate;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: bqRemoveIf}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.stream()Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: collectionStream}

	ghelpers.MethodSignatures["java/util/concurrent/ArrayBlockingQueue.parallelStream()Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: collectionParallelStream}
}

// ---------- Shared BlockingQueue Core State & Operations ----------

type bqWaiter struct {
	ch chan struct{}
}

type blockingQueueState struct {
	mu             sync.Mutex
	capacity       int
	fair           bool
	items          *list.List
	notEmptyWaiter []*bqWaiter
	notFullWaiter  []*bqWaiter
}

func newBlockingQueueState(capacity int, fair bool) *blockingQueueState {
	return &blockingQueueState{
		capacity: capacity,
		fair:     fair,
		items:    list.New(),
	}
}

func getBlockingQueueState(self *object.Object) (*blockingQueueState, interface{}) {
	if self == nil || object.IsNull(self) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue: object is null")
	}
	self.ThMutex.RLock()
	field, exists := self.FieldTable["bqState"]
	self.ThMutex.RUnlock()
	if !exists {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue: not initialized")
	}
	st, ok := field.Fvalue.(*blockingQueueState)
	if !ok || st == nil {
		return nil, ghelpers.GetGErrBlk(excNames.VirtualMachineError, "BlockingQueue: invalid state storage")
	}
	return st, nil
}

func isNullArg(v interface{}) bool {
	if v == nil {
		return true
	}
	if obj, ok := v.(*object.Object); ok {
		return obj == nil || object.IsNull(obj)
	}
	return false
}

func (q *blockingQueueState) signalNotEmptyLocked() {
	if len(q.notEmptyWaiter) == 0 {
		return
	}
	w := q.notEmptyWaiter[0]
	copy(q.notEmptyWaiter[0:], q.notEmptyWaiter[1:])
	q.notEmptyWaiter[len(q.notEmptyWaiter)-1] = nil
	q.notEmptyWaiter = q.notEmptyWaiter[:len(q.notEmptyWaiter)-1]
	select {
	case w.ch <- struct{}{}:
	default:
	}
}

func (q *blockingQueueState) signalNotFullLocked() {
	if len(q.notFullWaiter) == 0 {
		return
	}
	w := q.notFullWaiter[0]
	copy(q.notFullWaiter[0:], q.notFullWaiter[1:])
	q.notFullWaiter[len(q.notFullWaiter)-1] = nil
	q.notFullWaiter = q.notFullWaiter[:len(q.notFullWaiter)-1]
	select {
	case w.ch <- struct{}{}:
	default:
	}
}

func (q *blockingQueueState) signalAllNotFullLocked() {
	for len(q.notFullWaiter) > 0 {
		q.signalNotFullLocked()
	}
}

func removeBqWaiter(list []*bqWaiter, target *bqWaiter) []*bqWaiter {
	for i, w := range list {
		if w == target {
			copy(list[i:], list[i+1:])
			list[len(list)-1] = nil
			return list[:len(list)-1]
		}
	}
	return list
}

func (q *blockingQueueState) snapshotElements() []interface{} {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := make([]interface{}, 0, q.items.Len())
	for e := q.items.Front(); e != nil; e = e.Next() {
		out = append(out, e.Value)
	}
	return out
}

func (q *blockingQueueState) offerDirect(elem interface{}) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.items.Len() >= q.capacity {
		return false
	}
	q.items.PushBack(elem)
	q.signalNotEmptyLocked()
	return true
}

func (q *blockingQueueState) pollDirect() interface{} {
	q.mu.Lock()
	defer q.mu.Unlock()
	front := q.items.Front()
	if front == nil {
		return object.Null
	}
	val := front.Value
	q.items.Remove(front)
	q.signalNotFullLocked()
	return val
}

func (q *blockingQueueState) takeBlocking(currentThread *object.Object) (interface{}, *ghelpers.GErrBlk) {
	if isThreadInterrupted(currentThread) {
		clearThreadInterrupted(currentThread)
		return nil, ghelpers.GetGErrBlk(excNames.InterruptedException, "BlockingQueue.take: thread interrupted")
	}

	q.mu.Lock()
	for q.items.Len() == 0 {
		if isThreadInterrupted(currentThread) {
			clearThreadInterrupted(currentThread)
			q.mu.Unlock()
			return nil, ghelpers.GetGErrBlk(excNames.InterruptedException, "BlockingQueue.take: thread interrupted")
		}
		w := &bqWaiter{ch: make(chan struct{}, 1)}
		q.notEmptyWaiter = append(q.notEmptyWaiter, w)
		q.mu.Unlock()

		timer := time.NewTimer(5 * time.Millisecond)
		select {
		case <-w.ch:
			timer.Stop()
		case <-timer.C:
		}

		q.mu.Lock()
		q.notEmptyWaiter = removeBqWaiter(q.notEmptyWaiter, w)
		if isThreadInterrupted(currentThread) {
			clearThreadInterrupted(currentThread)
			if q.items.Len() > 0 {
				q.signalNotEmptyLocked()
			}
			q.mu.Unlock()
			return nil, ghelpers.GetGErrBlk(excNames.InterruptedException, "BlockingQueue.take: thread interrupted while waiting")
		}
	}

	front := q.items.Front()
	val := front.Value
	q.items.Remove(front)
	q.signalNotFullLocked()
	q.mu.Unlock()
	return val, nil
}

func (q *blockingQueueState) pollTimed(timeout int64, unitName string, currentThread *object.Object) (interface{}, *ghelpers.GErrBlk) {
	if isThreadInterrupted(currentThread) {
		clearThreadInterrupted(currentThread)
		return nil, ghelpers.GetGErrBlk(excNames.InterruptedException, "BlockingQueue.poll: thread interrupted")
	}

	nanos := ConvertTimeUnit(timeout, unitName, NANOSECONDS)
	var deadline time.Time
	if nanos > 0 {
		deadline = time.Now().Add(time.Duration(nanos))
	}

	q.mu.Lock()
	for q.items.Len() == 0 {
		if isThreadInterrupted(currentThread) {
			clearThreadInterrupted(currentThread)
			q.mu.Unlock()
			return nil, ghelpers.GetGErrBlk(excNames.InterruptedException, "BlockingQueue.poll: thread interrupted")
		}
		if nanos <= 0 {
			q.mu.Unlock()
			return object.Null, nil
		}
		rem := time.Until(deadline)
		if rem <= 0 {
			q.mu.Unlock()
			return object.Null, nil
		}
		waitDur := rem
		if waitDur > 5*time.Millisecond {
			waitDur = 5 * time.Millisecond
		}
		w := &bqWaiter{ch: make(chan struct{}, 1)}
		q.notEmptyWaiter = append(q.notEmptyWaiter, w)
		q.mu.Unlock()

		timer := time.NewTimer(waitDur)
		select {
		case <-w.ch:
			timer.Stop()
		case <-timer.C:
		}

		q.mu.Lock()
		q.notEmptyWaiter = removeBqWaiter(q.notEmptyWaiter, w)
		if isThreadInterrupted(currentThread) {
			clearThreadInterrupted(currentThread)
			if q.items.Len() > 0 {
				q.signalNotEmptyLocked()
			}
			q.mu.Unlock()
			return nil, ghelpers.GetGErrBlk(excNames.InterruptedException, "BlockingQueue.poll: thread interrupted while waiting")
		}
	}

	front := q.items.Front()
	val := front.Value
	q.items.Remove(front)
	q.signalNotFullLocked()
	q.mu.Unlock()
	return val, nil
}

func (q *blockingQueueState) putBlocking(elem interface{}, currentThread *object.Object) *ghelpers.GErrBlk {
	if isThreadInterrupted(currentThread) {
		clearThreadInterrupted(currentThread)
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "BlockingQueue.put: thread interrupted")
	}

	q.mu.Lock()
	for q.items.Len() >= q.capacity {
		if isThreadInterrupted(currentThread) {
			clearThreadInterrupted(currentThread)
			q.mu.Unlock()
			return ghelpers.GetGErrBlk(excNames.InterruptedException, "BlockingQueue.put: thread interrupted")
		}
		w := &bqWaiter{ch: make(chan struct{}, 1)}
		q.notFullWaiter = append(q.notFullWaiter, w)
		q.mu.Unlock()

		timer := time.NewTimer(5 * time.Millisecond)
		select {
		case <-w.ch:
			timer.Stop()
		case <-timer.C:
		}

		q.mu.Lock()
		q.notFullWaiter = removeBqWaiter(q.notFullWaiter, w)
		if isThreadInterrupted(currentThread) {
			clearThreadInterrupted(currentThread)
			if q.items.Len() < q.capacity {
				q.signalNotFullLocked()
			}
			q.mu.Unlock()
			return ghelpers.GetGErrBlk(excNames.InterruptedException, "BlockingQueue.put: thread interrupted while waiting")
		}
	}

	q.items.PushBack(elem)
	q.signalNotEmptyLocked()
	q.mu.Unlock()
	return nil
}

func (q *blockingQueueState) offerTimed(elem interface{}, timeout int64, unitName string, currentThread *object.Object) (bool, *ghelpers.GErrBlk) {
	if isThreadInterrupted(currentThread) {
		clearThreadInterrupted(currentThread)
		return false, ghelpers.GetGErrBlk(excNames.InterruptedException, "BlockingQueue.offer: thread interrupted")
	}

	nanos := ConvertTimeUnit(timeout, unitName, NANOSECONDS)
	var deadline time.Time
	if nanos > 0 {
		deadline = time.Now().Add(time.Duration(nanos))
	}

	q.mu.Lock()
	for q.items.Len() >= q.capacity {
		if isThreadInterrupted(currentThread) {
			clearThreadInterrupted(currentThread)
			q.mu.Unlock()
			return false, ghelpers.GetGErrBlk(excNames.InterruptedException, "BlockingQueue.offer: thread interrupted")
		}
		if nanos <= 0 {
			q.mu.Unlock()
			return false, nil
		}
		rem := time.Until(deadline)
		if rem <= 0 {
			q.mu.Unlock()
			return false, nil
		}
		waitDur := rem
		if waitDur > 5*time.Millisecond {
			waitDur = 5 * time.Millisecond
		}
		w := &bqWaiter{ch: make(chan struct{}, 1)}
		q.notFullWaiter = append(q.notFullWaiter, w)
		q.mu.Unlock()

		timer := time.NewTimer(waitDur)
		select {
		case <-w.ch:
			timer.Stop()
		case <-timer.C:
		}

		q.mu.Lock()
		q.notFullWaiter = removeBqWaiter(q.notFullWaiter, w)
		if isThreadInterrupted(currentThread) {
			clearThreadInterrupted(currentThread)
			if q.items.Len() < q.capacity {
				q.signalNotFullLocked()
			}
			q.mu.Unlock()
			return false, ghelpers.GetGErrBlk(excNames.InterruptedException, "BlockingQueue.offer: thread interrupted while waiting")
		}
	}

	q.items.PushBack(elem)
	q.signalNotEmptyLocked()
	q.mu.Unlock()
	return true, nil
}

// bqElementsEqual compares two elements using Java equality semantics.
func bqElementsEqual(argA, argB interface{}, fs *list.List) (bool, *ghelpers.GErrBlk) {
	if isNullArg(argA) || isNullArg(argB) {
		return isNullArg(argA) && isNullArg(argB), nil
	}
	if aObj, ok := argA.(*object.Object); ok {
		bObj, ok2 := argB.(*object.Object)
		if !ok2 {
			return false, nil
		}
		if aObj == bObj {
			return true, nil
		}
		if object.IsStringObject(aObj) && object.IsStringObject(bObj) {
			return object.EqualStringObjects(aObj, bObj), nil
		}
		if res, invoked := invokeFunctionalInterface(fs, aObj, "equals", "(Ljava/lang/Object;)Z", bObj); invoked {
			if gerr, ok := res.(*ghelpers.GErrBlk); ok {
				return false, gerr
			}
			if bVal, ok := ghelpers.GetInt64Val(res); ok {
				return bVal != types.JavaBoolFalse, nil
			}
		}
		return listElementsEqual(argA, argB, fs)
	}
	return listElementsEqual(argA, argB, fs)
}

func bqElementToString(self *object.Object, elem interface{}, fs *list.List) string {
	if elem == self {
		return "(this Collection)"
	}
	if isNullArg(elem) {
		return "null"
	}
	if obj, ok := elem.(*object.Object); ok {
		if object.IsStringObject(obj) {
			return object.GoStringFromStringObject(obj)
		}
		if res, invoked := invokeFunctionalInterface(fs, obj, "toString", "()Ljava/lang/String;"); invoked {
			if sObj, ok := res.(*object.Object); ok && sObj != nil && object.IsStringObject(sObj) {
				return object.GoStringFromStringObject(sObj)
			}
		}
	}
	return object.StringifyAnythingGo(elem)
}

// bqExtractCollectionElements extracts elements from any supported Collection,
// including blocking queues, standard JavaUtil collections, or custom Java Collections via iterator().
func bqExtractCollectionElements(coll *object.Object, fs *list.List) ([]interface{}, *ghelpers.GErrBlk) {
	if coll == nil || object.IsNull(coll) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue: collection argument is null")
	}
	// Fast path: another BlockingQueue
	coll.ThMutex.RLock()
	bqFld, hasBQ := coll.FieldTable["bqState"]
	coll.ThMutex.RUnlock()
	if hasBQ {
		if st, ok := bqFld.Fvalue.(*blockingQueueState); ok && st != nil {
			return st.snapshotElements(), nil
		}
	}

	// Standard Jacobin collections (ArrayList, LinkedList, Vector, HashSet, TreeSet, etc.)
	if elems, gerr := listExtractCollectionElements(coll, fs); gerr == nil {
		return elems, nil
	}

	// Fallback: custom Java Collection via iterator()
	if iterRes, invoked := invokeFunctionalInterface(fs, coll, "iterator", "()Ljava/util/Iterator;"); invoked {
		if gerr, ok := iterRes.(*ghelpers.GErrBlk); ok {
			return nil, gerr
		}
		if iterObj, ok := iterRes.(*object.Object); ok && iterObj != nil && !object.IsNull(iterObj) {
			var out []interface{}
			for {
				hasRes, ok := invokeFunctionalInterface(fs, iterObj, "hasNext", "()Z")
				if !ok {
					break
				}
				if gerr, ok := hasRes.(*ghelpers.GErrBlk); ok {
					return nil, gerr
				}
				bVal, ok := ghelpers.GetInt64Val(hasRes)
				if !ok || bVal == types.JavaBoolFalse {
					break
				}
				nextRes, ok := invokeFunctionalInterface(fs, iterObj, "next", "()Ljava/lang/Object;")
				if !ok {
					break
				}
				if gerr, ok := nextRes.(*ghelpers.GErrBlk); ok {
					return nil, gerr
				}
				out = append(out, nextRes)
			}
			return out, nil
		}
	}

	return nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BlockingQueue: unsupported Collection representation")
}

// bqAddToCollection adds an element to a destination Collection (used by drainTo).
func bqAddToCollection(coll *object.Object, elem interface{}, fs *list.List) *ghelpers.GErrBlk {
	if coll == nil || object.IsNull(coll) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.drainTo: null collection")
	}

	// BlockingQueue destination
	coll.ThMutex.RLock()
	bqFld, hasBQ := coll.FieldTable["bqState"]
	coll.ThMutex.RUnlock()
	if hasBQ {
		if dstQ, ok := bqFld.Fvalue.(*blockingQueueState); ok && dstQ != nil {
			if !dstQ.offerDirect(elem) {
				return ghelpers.GetGErrBlk(excNames.IllegalStateException, "Queue full")
			}
			return nil
		}
	}

	// Fast paths for standard Jacobin collections
	className := object.GoStringFromStringPoolIndex(coll.KlassName)
	switch className {
	case "java/util/ArrayList":
		res := arraylistAdd([]interface{}{coll, elem})
		if gerr, ok := res.(*ghelpers.GErrBlk); ok {
			return gerr
		}
		return nil
	case "java/util/LinkedList":
		res := linkedlistAddLastRetBool([]interface{}{coll, elem})
		if gerr, ok := res.(*ghelpers.GErrBlk); ok {
			return gerr
		}
		return nil
	case "java/util/Vector":
		res := vectorAdd([]interface{}{coll, elem})
		if gerr, ok := res.(*ghelpers.GErrBlk); ok {
			return gerr
		}
		return nil
	case "java/util/HashSet":
		res := hashsetAdd([]interface{}{coll, elem})
		if gerr, ok := res.(*ghelpers.GErrBlk); ok {
			return gerr
		}
		return nil
	case "java/util/TreeSet":
		res := treeSetAdd([]interface{}{fs, coll, elem})
		if gerr, ok := res.(*ghelpers.GErrBlk); ok {
			return gerr
		}
		return nil
	}

	// Dynamic dispatch to Collection.add(Object)Z
	if res, invoked := invokeFunctionalInterface(fs, coll, "add", "(Ljava/lang/Object;)Z", elem); invoked {
		if gerr, ok := res.(*ghelpers.GErrBlk); ok {
			return gerr
		}
		return nil
	}

	return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, fmt.Sprintf("BlockingQueue.drainTo: unsupported destination collection %s", className))
}

// ---------- ArrayBlockingQueue Constructors ----------

func arrayBlockingQueueInitCapacity(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ArrayBlockingQueue.<init>: insufficient arguments")
	}
	return arrayBlockingQueueInitCapacityFair([]interface{}{params[0], params[1], types.JavaBoolFalse})
}

func arrayBlockingQueueInitCapacityFair(params []interface{}) interface{} {
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ArrayBlockingQueue.<init>: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ArrayBlockingQueue.<init>: null self")
	}
	capVal, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ArrayBlockingQueue.<init>: invalid capacity")
	}
	capacity := int(int32(capVal))
	if capacity <= 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("ArrayBlockingQueue.<init>: capacity must be positive, got %d", capacity))
	}
	fairVal, ok := ghelpers.GetInt64Val(params[2])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ArrayBlockingQueue.<init>: invalid fair flag")
	}
	fair := fairVal != types.JavaBoolFalse

	st := newBlockingQueueState(capacity, fair)
	object.ClearFieldTable(self)
	self.ThMutex.Lock()
	self.FieldTable["bqState"] = object.Field{Ftype: types.Ref, Fvalue: st}
	self.ThMutex.Unlock()
	return nil
}

func arrayBlockingQueueInitCapacityFairCollection(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ArrayBlockingQueue.<init>: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ArrayBlockingQueue.<init>: null self")
	}
	if err := arrayBlockingQueueInitCapacityFair([]interface{}{self, args[1], args[2]}); err != nil {
		return err
	}
	collObj, ok := args[3].(*object.Object)
	if !ok || object.IsNull(collObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ArrayBlockingQueue.<init>: collection is null")
	}
	elems, gerr := bqExtractCollectionElements(collObj, fs)
	if gerr != nil {
		return gerr
	}

	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	for _, e := range elems {
		if isNullArg(e) {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "ArrayBlockingQueue.<init>: collection contains null element")
		}
		if st.items.Len() >= st.capacity {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ArrayBlockingQueue.<init>: collection exceeds capacity")
		}
		st.items.PushBack(e)
	}
	return nil
}

// ---------- Shared BlockingQueue G-Functions ----------

func bqAdd(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BlockingQueue.add: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.add: null self")
	}
	if isNullArg(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.add: null element")
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}
	if !st.offerDirect(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "Queue full")
	}
	return types.JavaBoolTrue
}

func bqOffer(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BlockingQueue.offer: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.offer: null self")
	}
	if isNullArg(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.offer: null element")
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}
	if st.offerDirect(params[1]) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func bqPut(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BlockingQueue.put: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.put: null self")
	}
	if isNullArg(args[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.put: null element")
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}
	currentThread := extractCurrentThread(fs)
	if gerr := st.putBlocking(args[1], currentThread); gerr != nil {
		return gerr
	}
	return nil
}

func bqOfferTimeout(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BlockingQueue.offer: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.offer: null self")
	}
	if isNullArg(args[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.offer: null element")
	}
	timeout, ok := ghelpers.GetInt64Val(args[2])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BlockingQueue.offer: invalid timeout")
	}
	unitName, _, gerr := parseTimeUnit(args[3])
	if gerr != nil {
		return gerr
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}
	currentThread := extractCurrentThread(fs)
	inserted, gerr := st.offerTimed(args[1], timeout, unitName, currentThread)
	if gerr != nil {
		return gerr
	}
	if inserted {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func bqPoll(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.poll: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.poll: null self")
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}
	return st.pollDirect()
}

func bqTake(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.take: null self")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.take: null self")
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}
	currentThread := extractCurrentThread(fs)
	val, gerr := st.takeBlocking(currentThread)
	if gerr != nil {
		return gerr
	}
	return val
}

func bqPollTimeout(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BlockingQueue.poll: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.poll: null self")
	}
	timeout, ok := ghelpers.GetInt64Val(args[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BlockingQueue.poll: invalid timeout")
	}
	unitName, _, gerr := parseTimeUnit(args[2])
	if gerr != nil {
		return gerr
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}
	currentThread := extractCurrentThread(fs)
	val, gerr := st.pollTimed(timeout, unitName, currentThread)
	if gerr != nil {
		return gerr
	}
	return val
}

func bqPeek(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.peek: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.peek: null self")
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	front := st.items.Front()
	if front == nil {
		return object.Null
	}
	return front.Value
}

func bqElement(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.element: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.element: null self")
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	front := st.items.Front()
	if front == nil {
		return ghelpers.GetGErrBlk(excNames.NoSuchElementException, "BlockingQueue.element: queue is empty")
	}
	return front.Value
}

func bqRemoveHead(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.remove: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.remove: null self")
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}
	val := st.pollDirect()
	if isNullArg(val) {
		return ghelpers.GetGErrBlk(excNames.NoSuchElementException, "BlockingQueue.remove: queue is empty")
	}
	return val
}

func bqSize(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.size: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.size: null self")
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}
	st.mu.Lock()
	n := st.items.Len()
	st.mu.Unlock()
	return int64(n)
}

func bqIsEmpty(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.isEmpty: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.isEmpty: null self")
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}
	st.mu.Lock()
	empty := st.items.Len() == 0
	st.mu.Unlock()
	if empty {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func bqRemainingCapacity(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.remainingCapacity: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.remainingCapacity: null self")
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}
	st.mu.Lock()
	rem := st.capacity - st.items.Len()
	st.mu.Unlock()
	if rem < 0 {
		rem = 0
	}
	return int64(rem)
}

func bqRemoveObject(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BlockingQueue.remove: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.remove: null self")
	}
	target := args[1]
	if isNullArg(target) {
		return types.JavaBoolFalse
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}

	// Snapshot elements outside lock for equals() invocation, then remove under lock.
	st.mu.Lock()
	type entry struct {
		el  *list.Element
		val interface{}
	}
	entries := make([]entry, 0, st.items.Len())
	for e := st.items.Front(); e != nil; e = e.Next() {
		entries = append(entries, entry{el: e, val: e.Value})
	}
	st.mu.Unlock()

	for _, ent := range entries {
		eq, gerr := bqElementsEqual(target, ent.val, fs)
		if gerr != nil {
			return gerr
		}
		if eq {
			st.mu.Lock()
			// Verify element is still in this list before removing
			for e := st.items.Front(); e != nil; e = e.Next() {
				if e == ent.el {
					st.items.Remove(e)
					st.signalNotFullLocked()
					st.mu.Unlock()
					return types.JavaBoolTrue
				}
			}
			st.mu.Unlock()
		}
	}
	return types.JavaBoolFalse
}

func bqContains(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BlockingQueue.contains: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.contains: null self")
	}
	target := args[1]
	if isNullArg(target) {
		return types.JavaBoolFalse
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}

	elems := st.snapshotElements()
	for _, val := range elems {
		eq, gerr := bqElementsEqual(target, val, fs)
		if gerr != nil {
			return gerr
		}
		if eq {
			return types.JavaBoolTrue
		}
	}
	return types.JavaBoolFalse
}

func bqToArray(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.toArray: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.toArray: null self")
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}
	elems := st.snapshotElements()
	arr := listToObjectSlice(elems)
	return object.MakePrimitiveObject(types.ObjectArrayClassName, types.ObjectArrayClassName, arr)
}

func bqToArrayTyped(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BlockingQueue.toArray: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.toArray: null self")
	}
	if isNullArg(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.toArray: target array is null")
	}
	targetArray, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BlockingQueue.toArray: invalid target array")
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}
	elems := st.snapshotElements()
	targetClassName := object.GoStringFromStringPoolIndex(targetArray.KlassName)
	if field, exists := targetArray.FieldTable["value"]; exists {
		switch dst := field.Fvalue.(type) {
		case []*object.Object:
			if len(dst) >= len(elems) {
				for i, e := range elems {
					if isNullArg(e) {
						dst[i] = object.Null
					} else if obj, ok := e.(*object.Object); ok {
						dst[i] = obj
					} else {
						dst[i] = object.Null
					}
				}
				if len(dst) > len(elems) {
					dst[len(elems)] = object.Null
				}
				return targetArray
			}
		case []interface{}:
			if len(dst) >= len(elems) {
				copy(dst, elems)
				if len(dst) > len(elems) {
					dst[len(elems)] = object.Null
				}
				return targetArray
			}
		}
	}
	arr := listToObjectSlice(elems)
	return object.MakePrimitiveObject(targetClassName, targetClassName, arr)
}

func bqToString(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.toString: null self")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.toString: null self")
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}
	elems := st.snapshotElements()
	if len(elems) == 0 {
		return object.StringObjectFromGoString("[]")
	}
	var sb strings.Builder
	sb.WriteByte('[')
	for i, e := range elems {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(bqElementToString(self, e, fs))
	}
	sb.WriteByte(']')
	return object.StringObjectFromGoString(sb.String())
}

func bqClear(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.clear: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.clear: null self")
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}
	st.mu.Lock()
	hadItems := st.items.Len() > 0
	st.items.Init()
	if hadItems {
		st.signalAllNotFullLocked()
	}
	st.mu.Unlock()
	return nil
}

func bqDrainTo(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BlockingQueue.drainTo: insufficient arguments")
	}
	return bqDrainToMax([]interface{}{fs, args[0], args[1], int64(math.MaxInt32)})
}

func bqDrainToMax(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BlockingQueue.drainTo: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.drainTo: null self")
	}
	dst, ok := args[1].(*object.Object)
	if !ok || object.IsNull(dst) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.drainTo: destination collection is null")
	}
	if dst == self {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BlockingQueue.drainTo: cannot drain queue into itself")
	}
	maxVal, ok := ghelpers.GetInt64Val(args[2])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BlockingQueue.drainTo: invalid maxElements")
	}
	maxElements := int(int32(maxVal))
	if maxElements <= 0 {
		return int64(0)
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}

	st.mu.Lock()
	n := st.items.Len()
	if maxElements < n {
		n = maxElements
	}
	drained := make([]interface{}, 0, n)
	for i := 0; i < n; i++ {
		front := st.items.Front()
		if front == nil {
			break
		}
		drained = append(drained, front.Value)
		st.items.Remove(front)
	}
	if len(drained) > 0 {
		st.signalAllNotFullLocked()
	}
	st.mu.Unlock()

	transferred := 0
	for i, elem := range drained {
		if gerr := bqAddToCollection(dst, elem, fs); gerr != nil {
			// Restore undrained elements to the front of the source queue
			st.mu.Lock()
			for j := len(drained) - 1; j >= i; j-- {
				st.items.PushFront(drained[j])
			}
			if st.items.Len() > 0 {
				st.signalNotEmptyLocked()
			}
			st.mu.Unlock()
			return gerr
		}
		transferred++
	}
	return int64(transferred)
}

func bqIterator(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.iterator: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.iterator: null self")
	}
	if _, err := getBlockingQueueState(self); err != nil {
		return err
	}
	return NewIterator(self)
}

func bqAddAll(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BlockingQueue.addAll: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.addAll: null self")
	}
	collObj, ok := args[1].(*object.Object)
	if !ok || object.IsNull(collObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.addAll: collection is null")
	}
	if collObj == self {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BlockingQueue.addAll: cannot add queue to itself")
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}
	elems, gerr := bqExtractCollectionElements(collObj, fs)
	if gerr != nil {
		return gerr
	}
	modified := false
	for _, e := range elems {
		if isNullArg(e) {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.addAll: null element")
		}
		if !st.offerDirect(e) {
			return ghelpers.GetGErrBlk(excNames.IllegalStateException, "Queue full")
		}
		modified = true
	}
	if modified {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func bqContainsAll(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BlockingQueue.containsAll: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.containsAll: null self")
	}
	collObj, ok := args[1].(*object.Object)
	if !ok || object.IsNull(collObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.containsAll: collection is null")
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}
	otherElems, gerr := bqExtractCollectionElements(collObj, fs)
	if gerr != nil {
		return gerr
	}
	myElems := st.snapshotElements()
	for _, target := range otherElems {
		if isNullArg(target) {
			return types.JavaBoolFalse
		}
		found := false
		for _, v := range myElems {
			eq, gerr := bqElementsEqual(target, v, fs)
			if gerr != nil {
				return gerr
			}
			if eq {
				found = true
				break
			}
		}
		if !found {
			return types.JavaBoolFalse
		}
	}
	return types.JavaBoolTrue
}

func bqRemoveAll(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BlockingQueue.removeAll: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.removeAll: null self")
	}
	collObj, ok := args[1].(*object.Object)
	if !ok || object.IsNull(collObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.removeAll: collection is null")
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}
	otherElems, gerr := bqExtractCollectionElements(collObj, fs)
	if gerr != nil {
		return gerr
	}
	if len(otherElems) == 0 {
		return types.JavaBoolFalse
	}

	st.mu.Lock()
	type entry struct {
		el  *list.Element
		val interface{}
	}
	entries := make([]entry, 0, st.items.Len())
	for e := st.items.Front(); e != nil; e = e.Next() {
		entries = append(entries, entry{el: e, val: e.Value})
	}
	st.mu.Unlock()

	var toRemove []*list.Element
	for _, ent := range entries {
		for _, target := range otherElems {
			if isNullArg(target) {
				continue
			}
			eq, gerr := bqElementsEqual(ent.val, target, fs)
			if gerr != nil {
				return gerr
			}
			if eq {
				toRemove = append(toRemove, ent.el)
				break
			}
		}
	}

	removed := false
	if len(toRemove) > 0 {
		removeSet := make(map[*list.Element]struct{}, len(toRemove))
		for _, el := range toRemove {
			removeSet[el] = struct{}{}
		}
		st.mu.Lock()
		for e := st.items.Front(); e != nil; {
			next := e.Next()
			if _, ok := removeSet[e]; ok {
				st.items.Remove(e)
				removed = true
			}
			e = next
		}
		if removed {
			st.signalAllNotFullLocked()
		}
		st.mu.Unlock()
	}
	if removed {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func bqRetainAll(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BlockingQueue.retainAll: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.retainAll: null self")
	}
	collObj, ok := args[1].(*object.Object)
	if !ok || object.IsNull(collObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.retainAll: collection is null")
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}
	otherElems, gerr := bqExtractCollectionElements(collObj, fs)
	if gerr != nil {
		return gerr
	}

	st.mu.Lock()
	type entry struct {
		el  *list.Element
		val interface{}
	}
	entries := make([]entry, 0, st.items.Len())
	for e := st.items.Front(); e != nil; e = e.Next() {
		entries = append(entries, entry{el: e, val: e.Value})
	}
	st.mu.Unlock()

	var toRemove []*list.Element
	for _, ent := range entries {
		keep := false
		for _, target := range otherElems {
			if isNullArg(target) {
				continue
			}
			eq, gerr := bqElementsEqual(ent.val, target, fs)
			if gerr != nil {
				return gerr
			}
			if eq {
				keep = true
				break
			}
		}
		if !keep {
			toRemove = append(toRemove, ent.el)
		}
	}

	removed := false
	if len(toRemove) > 0 {
		removeSet := make(map[*list.Element]struct{}, len(toRemove))
		for _, el := range toRemove {
			removeSet[el] = struct{}{}
		}
		st.mu.Lock()
		for e := st.items.Front(); e != nil; {
			next := e.Next()
			if _, ok := removeSet[e]; ok {
				st.items.Remove(e)
				removed = true
			}
			e = next
		}
		if removed {
			st.signalAllNotFullLocked()
		}
		st.mu.Unlock()
	}
	if removed {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func bqForEach(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BlockingQueue.forEach: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.forEach: null self")
	}
	action, ok := args[1].(*object.Object)
	if !ok || object.IsNull(action) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.forEach: action is null")
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}
	elems := st.snapshotElements()
	for _, e := range elems {
		res, invoked := invokeFunctionalInterface(fs, action, "accept", "(Ljava/lang/Object;)V", e)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "BlockingQueue.forEach: unable to invoke Consumer.accept")
		}
		if gerr, ok := res.(*ghelpers.GErrBlk); ok {
			return gerr
		}
	}
	return nil
}

func bqRemoveIf(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BlockingQueue.removeIf: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.removeIf: null self")
	}
	filter, ok := args[1].(*object.Object)
	if !ok || object.IsNull(filter) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BlockingQueue.removeIf: filter is null")
	}
	st, err := getBlockingQueueState(self)
	if err != nil {
		return err
	}

	st.mu.Lock()
	type entry struct {
		el  *list.Element
		val interface{}
	}
	entries := make([]entry, 0, st.items.Len())
	for e := st.items.Front(); e != nil; e = e.Next() {
		entries = append(entries, entry{el: e, val: e.Value})
	}
	st.mu.Unlock()

	var toRemove []*list.Element
	for _, ent := range entries {
		res, invoked := invokeFunctionalInterface(fs, filter, "test", "(Ljava/lang/Object;)Z", ent.val)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "BlockingQueue.removeIf: unable to invoke Predicate.test")
		}
		if gerr, ok := res.(*ghelpers.GErrBlk); ok {
			return gerr
		}
		if bVal, ok := ghelpers.GetInt64Val(res); ok && bVal != types.JavaBoolFalse {
			toRemove = append(toRemove, ent.el)
		}
	}

	removed := false
	if len(toRemove) > 0 {
		removeSet := make(map[*list.Element]struct{}, len(toRemove))
		for _, el := range toRemove {
			removeSet[el] = struct{}{}
		}
		st.mu.Lock()
		for e := st.items.Front(); e != nil; {
			next := e.Next()
			if _, ok := removeSet[e]; ok {
				st.items.Remove(e)
				removed = true
			}
			e = next
		}
		if removed {
			st.signalAllNotFullLocked()
		}
		st.mu.Unlock()
	}
	if removed {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}
