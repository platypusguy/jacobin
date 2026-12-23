/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaUtil

import (
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
	"math"
)

var linkedBlockingQueueClassName = "java/util/concurrent/LinkedBlockingQueue"

// Load_Util_Concurrent_LinkedBlockingQueue registers java.util.concurrent.LinkedBlockingQueue G-functions.
func Load_Util_Concurrent_LinkedBlockingQueue() {
	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	// Constructors
	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.<init>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: linkedBlockingQueueInitDefault}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.<init>(I)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: linkedBlockingQueueInitCapacity}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.<init>(Ljava/util/Collection;)V"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: linkedBlockingQueueInitCollection}

	// Core Queue / BlockingQueue operations
	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.add(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: bqAdd}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.offer(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: bqOffer}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.put(Ljava/lang/Object;)V"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: bqPut}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.offer(Ljava/lang/Object;JLjava/util/concurrent/TimeUnit;)Z"] =
		ghelpers.GMeth{ParamSlots: 3, NeedsContext: true, GFunction: bqOfferTimeout}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.poll()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: bqPoll}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.take()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: bqTake}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.poll(JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: bqPollTimeout}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.peek()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: bqPeek}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.element()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: bqElement}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.remove()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: bqRemoveHead}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.size()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: bqSize}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.isEmpty()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: bqIsEmpty}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.remainingCapacity()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: bqRemainingCapacity}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.remove(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: bqRemoveObject}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.contains(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: bqContains}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.toArray()[Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: bqToArray}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.toArray([Ljava/lang/Object;)[Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: bqToArrayTyped}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: bqToString}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.clear()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: bqClear}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.drainTo(Ljava/util/Collection;)I"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: bqDrainTo}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.drainTo(Ljava/util/Collection;I)I"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: bqDrainToMax}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.iterator()Ljava/util/Iterator;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: bqIterator}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.spliterator()Ljava/util/Spliterator;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.TrapFunction}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.addAll(Ljava/util/Collection;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: bqAddAll}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.containsAll(Ljava/util/Collection;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: bqContainsAll}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.removeAll(Ljava/util/Collection;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: bqRemoveAll}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.retainAll(Ljava/util/Collection;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: bqRetainAll}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.forEach(Ljava/util/function/Consumer;)V"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: bqForEach}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.removeIf(Ljava/util/function/Predicate;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: bqRemoveIf}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.stream()Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: collectionStream}

	ghelpers.MethodSignatures["java/util/concurrent/LinkedBlockingQueue.parallelStream()Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: collectionParallelStream}
}

func makeLinkedBlockingQueueObject(capacity int) *object.Object {
	qObj := object.MakeEmptyObjectWithClassName(&linkedBlockingQueueClassName)
	st := newBlockingQueueState(capacity, false)
	qObj.FieldTable["bqState"] = object.Field{Ftype: types.Ref, Fvalue: st}
	return qObj
}

func linkedBlockingQueueInitDefault(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LinkedBlockingQueue.<init>: null self")
	}
	return linkedBlockingQueueInitCapacity([]interface{}{params[0], int64(math.MaxInt32)})
}

func linkedBlockingQueueInitCapacity(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "LinkedBlockingQueue.<init>: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LinkedBlockingQueue.<init>: null self")
	}
	capVal, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "LinkedBlockingQueue.<init>: invalid capacity")
	}
	capacity := int(int32(capVal))
	if capacity <= 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("LinkedBlockingQueue.<init>: capacity must be positive, got %d", capacity))
	}

	st := newBlockingQueueState(capacity, false)
	object.ClearFieldTable(self)
	self.ThMutex.Lock()
	self.FieldTable["bqState"] = object.Field{Ftype: types.Ref, Fvalue: st}
	self.ThMutex.Unlock()
	return nil
}

func linkedBlockingQueueInitCollection(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "LinkedBlockingQueue.<init>: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LinkedBlockingQueue.<init>: null self")
	}
	if err := linkedBlockingQueueInitCapacity([]interface{}{self, int64(math.MaxInt32)}); err != nil {
		return err
	}
	collObj, ok := args[1].(*object.Object)
	if !ok || object.IsNull(collObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LinkedBlockingQueue.<init>: collection is null")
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
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "LinkedBlockingQueue.<init>: collection contains null element")
		}
		if st.items.Len() >= st.capacity {
			return ghelpers.GetGErrBlk(excNames.IllegalStateException, "LinkedBlockingQueue.<init>: queue full")
		}
		st.items.PushBack(e)
	}
	return nil
}
