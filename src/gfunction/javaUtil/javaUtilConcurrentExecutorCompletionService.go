/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaUtil

import (
	"container/list"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
	"math"
)

var executorCompletionServiceClassName = "java/util/concurrent/ExecutorCompletionService"

// Load_Util_Concurrent_ExecutorCompletionService registers java.util.concurrent.ExecutorCompletionService G-functions.
func Load_Util_Concurrent_ExecutorCompletionService() {
	ghelpers.MethodSignatures["java/util/concurrent/ExecutorCompletionService.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorCompletionService.<init>(Ljava/util/concurrent/Executor;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: ecsInitExecutor}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorCompletionService.<init>(Ljava/util/concurrent/Executor;Ljava/util/concurrent/BlockingQueue;)V"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: ecsInitExecutorQueue}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorCompletionService.submit(Ljava/util/concurrent/Callable;)Ljava/util/concurrent/Future;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: ecsSubmitCallable}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorCompletionService.submit(Ljava/lang/Runnable;Ljava/lang/Object;)Ljava/util/concurrent/Future;"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: ecsSubmitRunnableResult}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorCompletionService.take()Ljava/util/concurrent/Future;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: ecsTake}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorCompletionService.poll()Ljava/util/concurrent/Future;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: ecsPoll}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorCompletionService.poll(JLjava/util/concurrent/TimeUnit;)Ljava/util/concurrent/Future;"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: ecsPollTimeout}
}

type executorCompletionServiceState struct {
	executor        *object.Object
	completionQueue *object.Object
}

func getExecutorCompletionServiceState(self *object.Object) (*executorCompletionServiceState, interface{}) {
	if self == nil || object.IsNull(self) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorCompletionService: object is null")
	}
	self.ThMutex.RLock()
	field, exists := self.FieldTable["ecsState"]
	self.ThMutex.RUnlock()
	if !exists {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorCompletionService: not initialized")
	}
	st, ok := field.Fvalue.(*executorCompletionServiceState)
	if !ok || st == nil {
		return nil, ghelpers.GetGErrBlk(excNames.VirtualMachineError, "ExecutorCompletionService: invalid state storage")
	}
	return st, nil
}

func ecsInitExecutor(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ExecutorCompletionService.<init>: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorCompletionService.<init>: null self")
	}
	executor, ok := params[1].(*object.Object)
	if !ok || object.IsNull(executor) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorCompletionService.<init>: null executor")
	}
	completionQueue := makeLinkedBlockingQueueObject(math.MaxInt32)
	return ecsInitExecutorQueue([]interface{}{self, executor, completionQueue})
}

func ecsInitExecutorQueue(params []interface{}) interface{} {
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ExecutorCompletionService.<init>: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorCompletionService.<init>: null self")
	}
	executor, ok := params[1].(*object.Object)
	if !ok || object.IsNull(executor) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorCompletionService.<init>: null executor")
	}
	completionQueue, ok := params[2].(*object.Object)
	if !ok || object.IsNull(completionQueue) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorCompletionService.<init>: null completionQueue")
	}
	st := &executorCompletionServiceState{
		executor:        executor,
		completionQueue: completionQueue,
	}
	object.ClearFieldTable(self)
	self.ThMutex.Lock()
	self.FieldTable["ecsState"] = object.Field{Ftype: types.Ref, Fvalue: st}
	self.ThMutex.Unlock()
	return nil
}

func ecsAddCompletedFuture(completionQueue *object.Object, futObj *object.Object, fs *list.List) {
	if completionQueue == nil || object.IsNull(completionQueue) || futObj == nil {
		return
	}
	completionQueue.ThMutex.RLock()
	bqFld, hasBQ := completionQueue.FieldTable["bqState"]
	completionQueue.ThMutex.RUnlock()
	if hasBQ {
		if q, ok := bqFld.Fvalue.(*blockingQueueState); ok && q != nil {
			if gerr := q.putBlocking(futObj, nil); gerr != nil {
				_ = q.offerDirect(futObj)
			}
			return
		}
	}
	_, _ = invokeFunctionalInterface(fs, completionQueue, "add", "(Ljava/lang/Object;)Z", futObj)
}

func ecsDispatchFuture(callerFS *list.List, executor *object.Object, futObj *object.Object, futState *executorFutureState) interface{} {
	executor.ThMutex.RLock()
	esFld, hasES := executor.FieldTable["esState"]
	fjpFld, hasFJP := executor.FieldTable["fjpState"]
	sesFld, hasSES := executor.FieldTable["sesState"]
	executor.ThMutex.RUnlock()

	if hasES {
		if pool, ok := esFld.Fvalue.(*executorServiceState); ok && pool != nil {
			if pool.delegateFJP != nil {
				fjp, err := getForkJoinPoolState(pool.delegateFJP)
				if err != nil {
					return err
				}
				return cfEnqueueForkJoinPoolTask(fjp, func(workerFS *list.List) {
					executeExecutorFuture(workerFS, futObj, extractCurrentThread(workerFS))
				})
			}
			if pool.delegateSES != nil {
				ses, err := getScheduledExecutorServiceState(pool.delegateSES)
				if err != nil {
					return err
				}
				return cfEnqueueScheduledExecutorTask(ses, func(workerFS *list.List) {
					executeExecutorFuture(workerFS, futObj, extractCurrentThread(workerFS))
				})
			}
			futState.mu.Lock()
			futState.pool = pool
			futState.mu.Unlock()
			return pool.enqueueFuture(futObj)
		}
	}

	if hasFJP {
		if fjp, ok := fjpFld.Fvalue.(*forkJoinPoolState); ok && fjp != nil {
			return cfEnqueueForkJoinPoolTask(fjp, func(workerFS *list.List) {
				executeExecutorFuture(workerFS, futObj, extractCurrentThread(workerFS))
			})
		}
	}

	if hasSES {
		if ses, ok := sesFld.Fvalue.(*scheduledExecutorServiceState); ok && ses != nil {
			return cfEnqueueScheduledExecutorTask(ses, func(workerFS *list.List) {
				executeExecutorFuture(workerFS, futObj, extractCurrentThread(workerFS))
			})
		}
	}

	// Custom Java Executor implementation: invoke executor.execute(Runnable) with the FutureTask
	if res, invoked := invokeFunctionalInterface(callerFS, executor, "execute", "(Ljava/lang/Runnable;)V", futObj); invoked {
		if gerr, ok := res.(*ghelpers.GErrBlk); ok {
			return gerr
		}
		return nil
	}

	return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "ExecutorCompletionService.submit: unsupported Executor implementation")
}

func ecsSubmitCallable(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ExecutorCompletionService.submit: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorCompletionService.submit: null self")
	}
	task, ok := args[1].(*object.Object)
	if !ok || object.IsNull(task) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorCompletionService.submit: null task")
	}
	ecs, err := getExecutorCompletionServiceState(self)
	if err != nil {
		return err
	}

	futObj, futState := makeExecutorFutureObject(esTaskKindCallable, task, object.Null, nil)
	futState.onDone = func(doneFS *list.List) {
		ecsAddCompletedFuture(ecs.completionQueue, futObj, doneFS)
	}
	if dispatchErr := ecsDispatchFuture(fs, ecs.executor, futObj, futState); dispatchErr != nil {
		return dispatchErr
	}
	return futObj
}

func ecsSubmitRunnableResult(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ExecutorCompletionService.submit: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorCompletionService.submit: null self")
	}
	task, ok := args[1].(*object.Object)
	if !ok || object.IsNull(task) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorCompletionService.submit: null task")
	}
	ecs, err := getExecutorCompletionServiceState(self)
	if err != nil {
		return err
	}

	futObj, futState := makeExecutorFutureObject(esTaskKindRunnable, task, args[2], nil)
	futState.onDone = func(doneFS *list.List) {
		ecsAddCompletedFuture(ecs.completionQueue, futObj, doneFS)
	}
	if dispatchErr := ecsDispatchFuture(fs, ecs.executor, futObj, futState); dispatchErr != nil {
		return dispatchErr
	}
	return futObj
}

func ecsTake(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorCompletionService.take: null self")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorCompletionService.take: null self")
	}
	ecs, err := getExecutorCompletionServiceState(self)
	if err != nil {
		return err
	}
	ecs.completionQueue.ThMutex.RLock()
	_, hasBQ := ecs.completionQueue.FieldTable["bqState"]
	ecs.completionQueue.ThMutex.RUnlock()
	if hasBQ {
		return bqTake([]interface{}{fs, ecs.completionQueue})
	}
	if res, invoked := invokeFunctionalInterface(fs, ecs.completionQueue, "take", "()Ljava/lang/Object;"); invoked {
		return res
	}
	return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "ExecutorCompletionService.take: unsupported BlockingQueue")
}

func ecsPoll(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorCompletionService.poll: null self")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorCompletionService.poll: null self")
	}
	ecs, err := getExecutorCompletionServiceState(self)
	if err != nil {
		return err
	}
	ecs.completionQueue.ThMutex.RLock()
	_, hasBQ := ecs.completionQueue.FieldTable["bqState"]
	ecs.completionQueue.ThMutex.RUnlock()
	if hasBQ {
		return bqPoll([]interface{}{ecs.completionQueue})
	}
	if res, invoked := invokeFunctionalInterface(fs, ecs.completionQueue, "poll", "()Ljava/lang/Object;"); invoked {
		return res
	}
	return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "ExecutorCompletionService.poll: unsupported BlockingQueue")
}

func ecsPollTimeout(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ExecutorCompletionService.poll: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorCompletionService.poll: null self")
	}
	ecs, err := getExecutorCompletionServiceState(self)
	if err != nil {
		return err
	}
	ecs.completionQueue.ThMutex.RLock()
	_, hasBQ := ecs.completionQueue.FieldTable["bqState"]
	ecs.completionQueue.ThMutex.RUnlock()
	if hasBQ {
		return bqPollTimeout([]interface{}{fs, ecs.completionQueue, args[1], args[2]})
	}
	if res, invoked := invokeFunctionalInterface(fs, ecs.completionQueue, "poll", "(JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;", args[1], args[2]); invoked {
		return res
	}
	return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "ExecutorCompletionService.poll: unsupported BlockingQueue")
}
