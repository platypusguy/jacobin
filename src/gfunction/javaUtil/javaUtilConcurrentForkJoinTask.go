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
	"sync"
	"time"
)

const (
	fjtStatusNew         = 0
	fjtStatusRunning     = 1
	fjtStatusNormal      = 2
	fjtStatusCancelled   = 3
	fjtStatusExceptional = 4
)

const (
	fjtAdaptedNone     = 0
	fjtAdaptedRunnable = 1
	fjtAdaptedCallable = 2
	fjtAdaptedGoFunc   = 3
)

var (
	forkJoinTaskClassName    = "java/util/concurrent/ForkJoinTask"
	recursiveActionClassName = "java/util/concurrent/RecursiveAction"
	forkJoinPoolClassName    = "java/util/concurrent/ForkJoinPool"
)

type forkJoinTaskState struct {
	mu            sync.Mutex
	status        int
	done          chan struct{}
	result        interface{}
	exception     *object.Object
	tag           int16
	pool          *forkJoinPoolState
	adaptedKind   int
	adaptedTarget *object.Object
	adaptedResult interface{}
	goFn          func(fs *list.List)
}

func newForkJoinTaskState() *forkJoinTaskState {
	return &forkJoinTaskState{
		status: fjtStatusNew,
		done:   make(chan struct{}),
		result: object.Null,
	}
}

func getOrInitForkJoinTaskState(self *object.Object) (*forkJoinTaskState, interface{}) {
	if self == nil || object.IsNull(self) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask: task is null")
	}
	self.ThMutex.Lock()
	defer self.ThMutex.Unlock()
	if field, exists := self.FieldTable["fjtState"]; exists {
		if state, ok := field.Fvalue.(*forkJoinTaskState); ok && state != nil {
			return state, nil
		}
	}
	state := newForkJoinTaskState()
	self.FieldTable["fjtState"] = object.Field{Ftype: types.Ref, Fvalue: state}
	return state, nil
}

// Load_Util_Concurrent_ForkJoinTask registers all java.util.concurrent.ForkJoinTask methods.
func Load_Util_Concurrent_ForkJoinTask() {
	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.<init>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinTaskInit}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.fork()Ljava/util/concurrent/ForkJoinTask;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: forkJoinTaskFork}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.join()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: forkJoinTaskJoin}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.invoke()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: forkJoinTaskInvoke}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.invokeAll(Ljava/util/concurrent/ForkJoinTask;Ljava/util/concurrent/ForkJoinTask;)V"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: forkJoinTaskInvokeAllTwo}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.invokeAll([Ljava/util/concurrent/ForkJoinTask;)V"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: forkJoinTaskInvokeAllArray}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.invokeAll(Ljava/util/Collection;)Ljava/util/Collection;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: forkJoinTaskInvokeAllCollection}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.cancel(Z)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: forkJoinTaskCancel}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.isDone()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinTaskIsDone}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.isCancelled()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinTaskIsCancelled}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.isCompletedAbnormally()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinTaskIsCompletedAbnormally}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.isCompletedNormally()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinTaskIsCompletedNormally}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.getException()Ljava/lang/Throwable;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinTaskGetException}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.exceptionNow()Ljava/lang/Throwable;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinTaskExceptionNow}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.resultNow()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinTaskResultNow}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.complete(Ljava/lang/Object;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: forkJoinTaskComplete}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.completeExceptionally(Ljava/lang/Throwable;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: forkJoinTaskCompleteExceptionally}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.quietlyComplete()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinTaskQuietlyComplete}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.get()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: forkJoinTaskGet}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.get(JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: forkJoinTaskGetTimeout}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.quietlyJoin()V"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: forkJoinTaskQuietlyJoin}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.quietlyInvoke()V"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: forkJoinTaskQuietlyInvoke}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.quietlyJoin(JLjava/util/concurrent/TimeUnit;)Z"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: forkJoinTaskQuietlyJoinTimeout}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.quietlyJoinUninterruptibly(JLjava/util/concurrent/TimeUnit;)Z"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: forkJoinTaskQuietlyJoinUninterruptibly}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.helpQuiesce()V"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: forkJoinTaskHelpQuiesce}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.reinitialize()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinTaskReinitialize}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.getPool()Ljava/util/concurrent/ForkJoinPool;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: forkJoinTaskGetPool}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.inForkJoinPool()Z"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: forkJoinTaskInForkJoinPool}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.tryUnfork()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinTaskTryUnfork}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.getQueuedTaskCount()I"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: forkJoinTaskGetQueuedTaskCount}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.getSurplusQueuedTaskCount()I"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: forkJoinTaskGetSurplusQueuedTaskCount}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.peekNextLocalTask()Ljava/util/concurrent/ForkJoinTask;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: forkJoinTaskPeekNextLocalTask}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.pollNextLocalTask()Ljava/util/concurrent/ForkJoinTask;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: forkJoinTaskPollNextLocalTask}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.pollTask()Ljava/util/concurrent/ForkJoinTask;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: forkJoinTaskPollTask}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.pollSubmission()Ljava/util/concurrent/ForkJoinTask;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: forkJoinTaskPollSubmission}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.getForkJoinTaskTag()S"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinTaskGetTag}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.setForkJoinTaskTag(S)S"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: forkJoinTaskSetTag}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.compareAndSetForkJoinTaskTag(SS)Z"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: forkJoinTaskCompareAndSetTag}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.adapt(Ljava/lang/Runnable;)Ljava/util/concurrent/ForkJoinTask;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: forkJoinTaskAdaptRunnable}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.adapt(Ljava/lang/Runnable;Ljava/lang/Object;)Ljava/util/concurrent/ForkJoinTask;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: forkJoinTaskAdaptRunnableResult}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.adapt(Ljava/util/concurrent/Callable;)Ljava/util/concurrent/ForkJoinTask;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: forkJoinTaskAdaptCallable}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinTask.adaptInterruptible(Ljava/util/concurrent/Callable;)Ljava/util/concurrent/ForkJoinTask;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: forkJoinTaskAdaptCallable}
}

func fjtExtractFsAndArgs(params []interface{}) (*list.List, []interface{}) {
	if len(params) > 0 {
		if fs, ok := params[0].(*list.List); ok {
			return fs, params[1:]
		}
	}
	return nil, params
}

func fjtCurrentThreadID(fs *list.List) (int, bool) {
	if fs == nil || fs.Front() == nil {
		return 0, false
	}
	fr, ok := fs.Front().Value.(*frames.Frame)
	if !ok || fr == nil {
		return 0, false
	}
	return fr.Thread, true
}

// fjtInvokeUserJavaMethod dynamically dispatches methodName/methodType on obj's
// concrete class (and its superclasses) when a Java bytecode (MType == 'J')
// implementation exists.
func fjtInvokeUserJavaMethod(fs *list.List, obj *object.Object, methodName, methodType string, args ...interface{}) (interface{}, bool) {
	if fs == nil || obj == nil || object.IsNull(obj) {
		return nil, false
	}
	global := globals.GetGlobalRef()
	if global == nil || global.FuncRunJavaFromG == nil || classloader.MethArea == nil {
		return nil, false
	}

	currClass := object.GoStringFromStringPoolIndex(obj.KlassName)
	for currClass != "" {
		specificFQN := currClass + "." + methodName + methodType

		mtEntry := classloader.GetMtableEntry(specificFQN)
		if mtEntry.Meth == nil {
			mtEntry, _ = classloader.FetchMethodAndCP(currClass, methodName, methodType)
		}

		if mtEntry.Meth != nil {
			if mtEntry.MType != 'J' {
				return nil, false
			}
			global := globals.GetGlobalRef()
			front := fs.Front()
			if global == nil || global.FuncRunJavaFromG == nil || front == nil {
				return nil, false
			}
			callerFrame, ok := front.Value.(*frames.Frame)
			if !ok || callerFrame == nil {
				return nil, false
			}
			callerTOS := callerFrame.TOS

			callArgs := make([]interface{}, 0, len(args)+1)
			callArgs = append(callArgs, obj)
			callArgs = append(callArgs, args...)
			global.FuncRunJavaFromG(fs, currClass, methodName, methodType, callArgs...)

			front = fs.Front()
			if front == nil {
				return nil, true
			}
			fr, ok := front.Value.(*frames.Frame)
			if !ok || fr == nil || fr != callerFrame || fr.TOS <= callerTOS || fr.TOS < 0 || fr.TOS >= len(fr.OpStack) {
				return nil, true
			}
			res := fr.OpStack[fr.TOS]
			fr.TOS--
			switch res.Cat {
			case frames.OpBool, frames.OpByte, frames.OpChar, frames.OpInt, frames.OpLong, frames.OpShort:
				return res.Int, true
			case frames.OpFloat, frames.OpDouble:
				return res.Flt, true
			case frames.OpRef:
				return res.Ref, true
			default:
				return nil, true
			}
		}

		klass := classloader.MethAreaFetch(currClass)
		if klass == nil || klass.Data.SuperclassIndex == types.InvalidStringIndex {
			break
		}
		currClass = *stringPool.GetStringPointer(uint32(klass.Data.SuperclassIndex))
	}
	return nil, false
}

// executeForkJoinTask atomically claims and runs taskObj on fs (if not already started or done).
func executeForkJoinTask(fs *list.List, taskObj *object.Object) {
	if taskObj == nil || object.IsNull(taskObj) {
		return
	}
	state, err := getOrInitForkJoinTaskState(taskObj)
	if err != nil {
		return
	}

	state.mu.Lock()
	if state.status != fjtStatusNew {
		state.mu.Unlock()
		return
	}
	state.status = fjtStatusRunning
	adaptedKind := state.adaptedKind
	adaptedTarget := state.adaptedTarget
	adaptedResult := state.adaptedResult
	goFn := state.goFn
	pool := state.pool
	state.mu.Unlock()

	if pool != nil {
		if tid, ok := fjtCurrentThreadID(fs); ok {
			prevPool := lookupPoolForThread(tid)
			if prevPool != pool {
				registerThreadPool(tid, pool)
				defer func() {
					if prevPool != nil {
						registerThreadPool(tid, prevPool)
					} else {
						unregisterThreadPool(tid)
					}
				}()
			}
		}
	}

	var result interface{} = object.Null
	completed := true

	switch adaptedKind {
	case fjtAdaptedRunnable:
		if adaptedTarget != nil && !object.IsNull(adaptedTarget) {
			fjtInvokeUserJavaMethod(fs, adaptedTarget, "run", "()V")
		}
		if adaptedResult != nil {
			result = adaptedResult
		}
	case fjtAdaptedCallable:
		if adaptedTarget != nil && !object.IsNull(adaptedTarget) {
			result = invokeCallableTarget(fs, adaptedTarget)
		}
	case fjtAdaptedGoFunc:
		if goFn != nil {
			goFn(fs)
		}
	default:
		// Check if concrete subclass overrides exec()Z in Java bytecode.
		if res, ok := fjtInvokeUserJavaMethod(fs, taskObj, "exec", "()Z"); ok {
			if b, ok2 := ghelpers.GetInt64Val(res); ok2 && b == types.JavaBoolFalse {
				completed = false
			}
			// If getRawResult() is overridden in Java bytecode, fetch its result.
			if raw, ok3 := fjtInvokeUserJavaMethod(fs, taskObj, "getRawResult", "()Ljava/lang/Object;"); ok3 && raw != nil {
				result = raw
			}
		} else {
			// RecursiveAction (or subclass whose exec() is our G-function): invoke compute()V.
			fjtInvokeUserJavaMethod(fs, taskObj, "compute", "()V")
		}
	}

	if completed {
		state.mu.Lock()
		if state.status == fjtStatusRunning {
			state.result = result
			state.status = fjtStatusNormal
			close(state.done)
		}
		state.mu.Unlock()
	}

	if pool != nil {
		pool.notifyWaiters()
	}
}

// awaitTaskCompletion waits for taskObj to complete, helping execute queued pool tasks
// on fs while waiting so recursive fork/join cannot deadlock even at parallelism=1.
func awaitTaskCompletion(fs *list.List, taskObj *object.Object, state *forkJoinTaskState) {
	state.mu.Lock()
	status := state.status
	doneCh := state.done
	pool := state.pool
	state.mu.Unlock()

	if status >= fjtStatusNormal {
		return
	}

	// If still unstarted, try to remove from pool queue and run inline immediately.
	if status == fjtStatusNew {
		if pool != nil {
			pool.removeTask(taskObj)
		}
		executeForkJoinTask(fs, taskObj)
		state.mu.Lock()
		status = state.status
		doneCh = state.done
		state.mu.Unlock()
		if status >= fjtStatusNormal {
			return
		}
	}

	// Determine a pool to help if available.
	if pool == nil {
		if tid, ok := fjtCurrentThreadID(fs); ok {
			pool = lookupPoolForThread(tid)
		}
	}

	// Cooperative work-helping loop while waiting for doneCh.
	for {
		select {
		case <-doneCh:
			return
		default:
		}

		if pool != nil && fs != nil {
			if helped := pool.tryPopTask(); helped != nil {
				executeForkJoinTask(fs, helped)
				continue
			}
		}

		// Wait briefly for either task completion or a short poll interval to check for more work.
		timer := time.NewTimer(2 * time.Millisecond)
		select {
		case <-doneCh:
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func fjtReturnResultOrError(state *forkJoinTaskState, wrapExecutionException bool) interface{} {
	state.mu.Lock()
	status := state.status
	res := state.result
	ex := state.exception
	state.mu.Unlock()

	if status == fjtStatusCancelled {
		return ghelpers.GetGErrBlk(excNames.CancellationException, "ForkJoinTask was cancelled")
	}
	if status == fjtStatusExceptional {
		msg := "ForkJoinTask completed exceptionally"
		if ex != nil && !object.IsNull(ex) {
			msg = "ForkJoinTask completed exceptionally: " + object.GoStringFromStringPoolIndex(ex.KlassName)
		}
		if wrapExecutionException {
			return ghelpers.GetGErrBlk(excNames.ExecutionException, msg)
		}
		return ghelpers.GetGErrBlk(excNames.CompletionException, msg)
	}
	if res == nil {
		return object.Null
	}
	return res
}

func forkJoinTaskInit(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.<init>: null parameters")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.<init>: self is null")
	}
	_, err := getOrInitForkJoinTaskState(self)
	return err
}

func forkJoinTaskFork(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.fork: null self")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.fork: null self")
	}
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}

	// Determine target pool: current worker's pool, or commonPool().
	var pool *forkJoinPoolState
	if tid, ok := fjtCurrentThreadID(fs); ok {
		pool = lookupPoolForThread(tid)
	}
	if pool == nil {
		pool = getOrInitCommonPoolState()
	}

	state.mu.Lock()
	state.pool = pool
	state.mu.Unlock()

	if gerr := pool.enqueueTask(self); gerr != nil {
		return gerr
	}
	return self
}

func forkJoinTaskJoin(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.join: null self")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.join: null self")
	}
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}
	awaitTaskCompletion(fs, self, state)
	return fjtReturnResultOrError(state, false)
}

func forkJoinTaskInvoke(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.invoke: null self")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.invoke: null self")
	}
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}
	executeForkJoinTask(fs, self)
	awaitTaskCompletion(fs, self, state)
	return fjtReturnResultOrError(state, false)
}

func forkJoinTaskInvokeAllTwo(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinTask.invokeAll: insufficient arguments")
	}
	t1, ok1 := args[0].(*object.Object)
	t2, ok2 := args[1].(*object.Object)
	if !ok1 || object.IsNull(t1) || !ok2 || object.IsNull(t2) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.invokeAll: null task")
	}

	// Fork t2, run t1 on current thread, then join t2 (matches JDK ForkJoinTask.invokeAll).
	if res := forkJoinTaskFork([]interface{}{fs, t2}); res != nil {
		if gerr, isErr := res.(*ghelpers.GErrBlk); isErr {
			return gerr
		}
	}
	res1 := forkJoinTaskInvoke([]interface{}{fs, t1})
	if gerr, isErr := res1.(*ghelpers.GErrBlk); isErr {
		forkJoinTaskCancel([]interface{}{t2, types.JavaBoolFalse})
		return gerr
	}
	res2 := forkJoinTaskJoin([]interface{}{fs, t2})
	if gerr, isErr := res2.(*ghelpers.GErrBlk); isErr {
		return gerr
	}
	return nil
}

func forkJoinTaskInvokeAllArray(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.invokeAll: null tasks array")
	}
	arrObj, ok := args[0].(*object.Object)
	if !ok || object.IsNull(arrObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.invokeAll: null tasks array")
	}
	arrObj.ThMutex.RLock()
	fld, exists := arrObj.FieldTable["value"]
	arrObj.ThMutex.RUnlock()
	if !exists {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.invokeAll: invalid tasks array")
	}
	tasks, ok := fld.Fvalue.([]*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinTask.invokeAll: invalid tasks array type")
	}
	return invokeAllTaskSlice(fs, tasks)
}

func forkJoinTaskInvokeAllCollection(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.invokeAll: null collection")
	}
	collObj, ok := args[0].(*object.Object)
	if !ok || object.IsNull(collObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.invokeAll: null collection")
	}
	elements, gerr := extractCollectionElements(collObj)
	if gerr != nil {
		return gerr
	}
	tasks := make([]*object.Object, len(elements))
	for i, el := range elements {
		tObj, ok := el.(*object.Object)
		if !ok || object.IsNull(tObj) {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.invokeAll: null task in collection")
		}
		tasks[i] = tObj
	}
	if err := invokeAllTaskSlice(fs, tasks); err != nil {
		return err
	}
	return collObj
}

func invokeAllTaskSlice(fs *list.List, tasks []*object.Object) interface{} {
	n := len(tasks)
	if n == 0 {
		return nil
	}
	for i := 0; i < n; i++ {
		if tasks[i] == nil || object.IsNull(tasks[i]) {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.invokeAll: null task")
		}
	}
	// Fork tasks[1..n-1] in reverse order, invoke tasks[0] inline, then join tasks[1..n-1].
	for i := n - 1; i >= 1; i-- {
		res := forkJoinTaskFork([]interface{}{fs, tasks[i]})
		if gerr, isErr := res.(*ghelpers.GErrBlk); isErr {
			return gerr
		}
	}
	var firstErr interface{}
	if res := forkJoinTaskInvoke([]interface{}{fs, tasks[0]}); res != nil {
		if gerr, isErr := res.(*ghelpers.GErrBlk); isErr {
			firstErr = gerr
		}
	}
	for i := 1; i < n; i++ {
		res := forkJoinTaskJoin([]interface{}{fs, tasks[i]})
		if firstErr == nil {
			if gerr, isErr := res.(*ghelpers.GErrBlk); isErr {
				firstErr = gerr
			}
		}
	}
	return firstErr
}

func forkJoinTaskCancel(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.cancel: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.cancel: null self")
	}
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}
	state.mu.Lock()
	if state.status >= fjtStatusNormal {
		wasCancelled := state.status == fjtStatusCancelled
		state.mu.Unlock()
		if wasCancelled {
			return types.JavaBoolTrue
		}
		return types.JavaBoolFalse
	}
	pool := state.pool
	state.status = fjtStatusCancelled
	close(state.done)
	state.mu.Unlock()

	if pool != nil {
		pool.removeTask(self)
		pool.notifyWaiters()
	}
	return types.JavaBoolTrue
}

func forkJoinTaskIsDone(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.isDone: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.isDone: null self")
	}
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}
	state.mu.Lock()
	done := state.status >= fjtStatusNormal
	state.mu.Unlock()
	if done {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func forkJoinTaskIsCancelled(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.isCancelled: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.isCancelled: null self")
	}
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}
	state.mu.Lock()
	cancelled := state.status == fjtStatusCancelled
	state.mu.Unlock()
	if cancelled {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func forkJoinTaskIsCompletedAbnormally(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.isCompletedAbnormally: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.isCompletedAbnormally: null self")
	}
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}
	state.mu.Lock()
	abn := state.status == fjtStatusCancelled || state.status == fjtStatusExceptional
	state.mu.Unlock()
	if abn {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func forkJoinTaskIsCompletedNormally(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.isCompletedNormally: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.isCompletedNormally: null self")
	}
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}
	state.mu.Lock()
	normal := state.status == fjtStatusNormal
	state.mu.Unlock()
	if normal {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func forkJoinTaskGetException(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.getException: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.getException: null self")
	}
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}
	state.mu.Lock()
	status := state.status
	ex := state.exception
	state.mu.Unlock()
	if status == fjtStatusCancelled {
		cn := "java/util/concurrent/CancellationException"
		return object.MakeEmptyObjectWithClassName(&cn)
	}
	if status == fjtStatusExceptional && ex != nil && !object.IsNull(ex) {
		return ex
	}
	return object.Null
}

func forkJoinTaskExceptionNow(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.exceptionNow: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.exceptionNow: null self")
	}
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}
	state.mu.Lock()
	status := state.status
	ex := state.exception
	state.mu.Unlock()
	if status != fjtStatusExceptional {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "Task has not failed")
	}
	if ex == nil {
		return object.Null
	}
	return ex
}

func forkJoinTaskResultNow(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.resultNow: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.resultNow: null self")
	}
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}
	state.mu.Lock()
	status := state.status
	res := state.result
	state.mu.Unlock()
	if status != fjtStatusNormal {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "Task has not completed normally")
	}
	if res == nil {
		return object.Null
	}
	return res
}

func forkJoinTaskComplete(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinTask.complete: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.complete: null self")
	}
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}
	state.mu.Lock()
	pool := state.pool
	if state.status < fjtStatusNormal {
		state.result = params[1]
		state.status = fjtStatusNormal
		close(state.done)
	}
	state.mu.Unlock()
	if pool != nil {
		pool.notifyWaiters()
	}
	return nil
}

func forkJoinTaskCompleteExceptionally(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinTask.completeExceptionally: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.completeExceptionally: null self")
	}
	ex, _ := params[1].(*object.Object)
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}
	state.mu.Lock()
	pool := state.pool
	if state.status < fjtStatusNormal {
		state.exception = ex
		state.status = fjtStatusExceptional
		close(state.done)
	}
	state.mu.Unlock()
	if pool != nil {
		pool.notifyWaiters()
	}
	return nil
}

func forkJoinTaskQuietlyComplete(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.quietlyComplete: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.quietlyComplete: null self")
	}
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}
	state.mu.Lock()
	pool := state.pool
	if state.status < fjtStatusNormal {
		state.status = fjtStatusNormal
		close(state.done)
	}
	state.mu.Unlock()
	if pool != nil {
		pool.notifyWaiters()
	}
	return nil
}

func forkJoinTaskGet(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.get: null self")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.get: null self")
	}
	currentThread := extractCurrentThread(fs)
	if isThreadInterrupted(currentThread) {
		clearThreadInterrupted(currentThread)
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "ForkJoinTask.get: thread interrupted")
	}
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}
	awaitTaskCompletion(fs, self, state)
	return fjtReturnResultOrError(state, true)
}

func forkJoinTaskGetTimeout(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinTask.get: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.get: null self")
	}
	timeout, ok := ghelpers.GetInt64Val(args[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinTask.get: invalid timeout")
	}
	unitName, _, gerr := parseTimeUnit(args[2])
	if gerr != nil {
		return gerr
	}
	currentThread := extractCurrentThread(fs)
	if isThreadInterrupted(currentThread) {
		clearThreadInterrupted(currentThread)
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "ForkJoinTask.get: thread interrupted")
	}
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}
	completed, interrupted := awaitTaskWithTimeout(fs, self, state, timeout, unitName, currentThread, true)
	if interrupted {
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "ForkJoinTask.get: thread interrupted while waiting")
	}
	if !completed {
		return ghelpers.GetGErrBlk(excNames.TimeoutException, "ForkJoinTask.get: timed out")
	}
	return fjtReturnResultOrError(state, true)
}

func awaitTaskWithTimeout(fs *list.List, self *object.Object, state *forkJoinTaskState, timeout int64, unitName string, currentThread *object.Object, checkInterrupt bool) (completed bool, interrupted bool) {
	state.mu.Lock()
	status := state.status
	doneCh := state.done
	pool := state.pool
	state.mu.Unlock()

	if status >= fjtStatusNormal {
		return true, false
	}

	if timeout <= 0 {
		return false, false
	}

	nanos := ConvertTimeUnit(timeout, unitName, NANOSECONDS)
	if nanos <= 0 {
		return false, false
	}

	// If still unstarted, run inline if we have a frame stack.
	if status == fjtStatusNew && fs != nil {
		if pool != nil {
			pool.removeTask(self)
		}
		executeForkJoinTask(fs, self)
		state.mu.Lock()
		done := state.status >= fjtStatusNormal
		state.mu.Unlock()
		if done {
			return true, false
		}
	}

	deadline := time.Now().Add(time.Duration(nanos))
	for {
		select {
		case <-doneCh:
			return true, false
		default:
		}
		if checkInterrupt && isThreadInterrupted(currentThread) {
			clearThreadInterrupted(currentThread)
			return false, true
		}
		rem := time.Until(deadline)
		if rem <= 0 {
			select {
			case <-doneCh:
				return true, false
			default:
				return false, false
			}
		}
		waitDur := rem
		if waitDur > 5*time.Millisecond {
			waitDur = 5 * time.Millisecond
		}
		timer := time.NewTimer(waitDur)
		select {
		case <-doneCh:
			timer.Stop()
			return true, false
		case <-timer.C:
		}
	}
}

func forkJoinTaskQuietlyJoin(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.quietlyJoin: null self")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.quietlyJoin: null self")
	}
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}
	awaitTaskCompletion(fs, self, state)
	return nil
}

func forkJoinTaskQuietlyInvoke(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.quietlyInvoke: null self")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.quietlyInvoke: null self")
	}
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}
	executeForkJoinTask(fs, self)
	awaitTaskCompletion(fs, self, state)
	return nil
}

func forkJoinTaskQuietlyJoinTimeout(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinTask.quietlyJoin: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.quietlyJoin: null self")
	}
	timeout, ok := ghelpers.GetInt64Val(args[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinTask.quietlyJoin: invalid timeout")
	}
	unitName, _, gerr := parseTimeUnit(args[2])
	if gerr != nil {
		return gerr
	}
	currentThread := extractCurrentThread(fs)
	if isThreadInterrupted(currentThread) {
		clearThreadInterrupted(currentThread)
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "ForkJoinTask.quietlyJoin: thread interrupted")
	}
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}
	completed, interrupted := awaitTaskWithTimeout(fs, self, state, timeout, unitName, currentThread, true)
	if interrupted {
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "ForkJoinTask.quietlyJoin: thread interrupted while waiting")
	}
	if completed {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func forkJoinTaskQuietlyJoinUninterruptibly(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinTask.quietlyJoinUninterruptibly: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.quietlyJoinUninterruptibly: null self")
	}
	timeout, ok := ghelpers.GetInt64Val(args[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinTask.quietlyJoinUninterruptibly: invalid timeout")
	}
	unitName, _, gerr := parseTimeUnit(args[2])
	if gerr != nil {
		return gerr
	}
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}
	completed, _ := awaitTaskWithTimeout(fs, self, state, timeout, unitName, nil, false)
	if completed {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func forkJoinTaskHelpQuiesce(params []interface{}) interface{} {
	fs, _ := fjtExtractFsAndArgs(params)
	var pool *forkJoinPoolState
	if tid, ok := fjtCurrentThreadID(fs); ok {
		pool = lookupPoolForThread(tid)
	}
	if pool == nil {
		pool = getOrInitCommonPoolState()
	}
	for {
		task := pool.tryPopTask()
		if task == nil {
			break
		}
		executeForkJoinTask(fs, task)
	}
	return nil
}

func forkJoinTaskReinitialize(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.reinitialize: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.reinitialize: null self")
	}
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}
	state.mu.Lock()
	state.status = fjtStatusNew
	state.done = make(chan struct{})
	state.result = object.Null
	state.exception = nil
	state.mu.Unlock()
	return nil
}

func forkJoinTaskGetPool(params []interface{}) interface{} {
	fs, _ := fjtExtractFsAndArgs(params)
	if tid, ok := fjtCurrentThreadID(fs); ok {
		if pool := lookupPoolForThread(tid); pool != nil && pool.poolObj != nil {
			return pool.poolObj
		}
	}
	return object.Null
}

func forkJoinTaskInForkJoinPool(params []interface{}) interface{} {
	fs, _ := fjtExtractFsAndArgs(params)
	if tid, ok := fjtCurrentThreadID(fs); ok {
		if lookupPoolForThread(tid) != nil {
			return types.JavaBoolTrue
		}
	}
	return types.JavaBoolFalse
}

func forkJoinTaskTryUnfork(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.tryUnfork: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.tryUnfork: null self")
	}
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}
	state.mu.Lock()
	pool := state.pool
	status := state.status
	state.mu.Unlock()

	if status == fjtStatusNew && pool != nil && pool.removeTask(self) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func forkJoinTaskGetQueuedTaskCount(params []interface{}) interface{} {
	fs, _ := fjtExtractFsAndArgs(params)
	if tid, ok := fjtCurrentThreadID(fs); ok {
		if pool := lookupPoolForThread(tid); pool != nil {
			return int64(int32(pool.queuedTaskCount()))
		}
	}
	return int64(0)
}

func forkJoinTaskGetSurplusQueuedTaskCount(params []interface{}) interface{} {
	fs, _ := fjtExtractFsAndArgs(params)
	if tid, ok := fjtCurrentThreadID(fs); ok {
		if pool := lookupPoolForThread(tid); pool != nil {
			return int64(int32(pool.queuedTaskCount()))
		}
	}
	return int64(0)
}

func forkJoinTaskPeekNextLocalTask(params []interface{}) interface{} {
	fs, _ := fjtExtractFsAndArgs(params)
	if tid, ok := fjtCurrentThreadID(fs); ok {
		if pool := lookupPoolForThread(tid); pool != nil {
			if task := pool.peekTask(); task != nil {
				return task
			}
		}
	}
	return object.Null
}

func forkJoinTaskPollNextLocalTask(params []interface{}) interface{} {
	fs, _ := fjtExtractFsAndArgs(params)
	if tid, ok := fjtCurrentThreadID(fs); ok {
		if pool := lookupPoolForThread(tid); pool != nil {
			if task := pool.tryPopTask(); task != nil {
				return task
			}
		}
	}
	return object.Null
}

func forkJoinTaskPollTask(params []interface{}) interface{} {
	return forkJoinTaskPollNextLocalTask(params)
}

func forkJoinTaskPollSubmission(params []interface{}) interface{} {
	return forkJoinTaskPollNextLocalTask(params)
}

func forkJoinTaskGetTag(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.getForkJoinTaskTag: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.getForkJoinTaskTag: null self")
	}
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}
	state.mu.Lock()
	tag := state.tag
	state.mu.Unlock()
	return int64(tag)
}

func forkJoinTaskSetTag(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinTask.setForkJoinTaskTag: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.setForkJoinTaskTag: null self")
	}
	newTagVal, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinTask.setForkJoinTaskTag: invalid tag")
	}
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}
	state.mu.Lock()
	old := state.tag
	state.tag = int16(newTagVal)
	state.mu.Unlock()
	return int64(old)
}

func forkJoinTaskCompareAndSetTag(params []interface{}) interface{} {
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinTask.compareAndSetForkJoinTaskTag: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.compareAndSetForkJoinTaskTag: null self")
	}
	expectVal, ok1 := ghelpers.GetInt64Val(params[1])
	updateVal, ok2 := ghelpers.GetInt64Val(params[2])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinTask.compareAndSetForkJoinTaskTag: invalid tag")
	}
	state, err := getOrInitForkJoinTaskState(self)
	if err != nil {
		return err
	}
	state.mu.Lock()
	if state.tag == int16(expectVal) {
		state.tag = int16(updateVal)
		state.mu.Unlock()
		return types.JavaBoolTrue
	}
	state.mu.Unlock()
	return types.JavaBoolFalse
}

func makeAdaptedRunnableTask(runnable *object.Object, result interface{}) *object.Object {
	taskObj := object.MakeEmptyObjectWithClassName(&forkJoinTaskClassName)
	state := newForkJoinTaskState()
	state.adaptedKind = fjtAdaptedRunnable
	state.adaptedTarget = runnable
	if result == nil {
		state.adaptedResult = object.Null
	} else {
		state.adaptedResult = result
	}
	taskObj.FieldTable["fjtState"] = object.Field{Ftype: types.Ref, Fvalue: state}
	return taskObj
}

func makeAdaptedCallableTask(callable *object.Object) *object.Object {
	taskObj := object.MakeEmptyObjectWithClassName(&forkJoinTaskClassName)
	state := newForkJoinTaskState()
	state.adaptedKind = fjtAdaptedCallable
	state.adaptedTarget = callable
	taskObj.FieldTable["fjtState"] = object.Field{Ftype: types.Ref, Fvalue: state}
	return taskObj
}

func forkJoinTaskAdaptRunnable(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.adapt: null runnable")
	}
	runnable, ok := params[0].(*object.Object)
	if !ok || object.IsNull(runnable) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.adapt: null runnable")
	}
	return makeAdaptedRunnableTask(runnable, object.Null)
}

func forkJoinTaskAdaptRunnableResult(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinTask.adapt: insufficient arguments")
	}
	runnable, ok := params[0].(*object.Object)
	if !ok || object.IsNull(runnable) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.adapt: null runnable")
	}
	return makeAdaptedRunnableTask(runnable, params[1])
}

func forkJoinTaskAdaptCallable(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.adapt: null callable")
	}
	callable, ok := params[0].(*object.Object)
	if !ok || object.IsNull(callable) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinTask.adapt: null callable")
	}
	return makeAdaptedCallableTask(callable)
}

func extractCollectionElements(collObj *object.Object) ([]interface{}, interface{}) {
	collObj.ThMutex.RLock()
	bqField, hasBQ := collObj.FieldTable["bqState"]
	field, exists := collObj.FieldTable["value"]
	collObj.ThMutex.RUnlock()
	if hasBQ {
		if st, ok := bqField.Fvalue.(*blockingQueueState); ok && st != nil {
			return st.snapshotElements(), nil
		}
	}
	if !exists {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoin: unsupported or uninitialized Collection")
	}
	switch v := field.Fvalue.(type) {
	case []interface{}:
		out := make([]interface{}, len(v))
		copy(out, v)
		return out, nil
	case []*object.Object:
		out := make([]interface{}, len(v))
		for i, o := range v {
			out[i] = o
		}
		return out, nil
	case *list.List:
		out := make([]interface{}, 0, v.Len())
		for e := v.Front(); e != nil; e = e.Next() {
			out = append(out, e.Value)
		}
		return out, nil
	default:
		return nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoin: unsupported Collection storage")
	}
}
