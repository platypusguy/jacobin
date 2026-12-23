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
	"sync"
	"time"
)

// Load_Util_Concurrent_Future registers java.util.concurrent.Future G-functions.
func Load_Util_Concurrent_Future() {
	ghelpers.MethodSignatures["java/util/concurrent/Future.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/util/concurrent/Future.cancel(Z)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: executorFutureCancel}

	ghelpers.MethodSignatures["java/util/concurrent/Future.exceptionNow()Ljava/lang/Throwable;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorFutureExceptionNow}

	ghelpers.MethodSignatures["java/util/concurrent/Future.get()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: executorFutureGet}

	ghelpers.MethodSignatures["java/util/concurrent/Future.get(JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: executorFutureGetTimeout}

	ghelpers.MethodSignatures["java/util/concurrent/Future.isCancelled()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorFutureIsCancelled}

	ghelpers.MethodSignatures["java/util/concurrent/Future.isDone()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorFutureIsDone}

	ghelpers.MethodSignatures["java/util/concurrent/Future.resultNow()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorFutureResultNow}

	ghelpers.MethodSignatures["java/util/concurrent/Future.state()Ljava/util/concurrent/Future$State;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorFutureStateMethod}
}

var futureClassName = "java/util/concurrent/Future"

const (
	esTaskStatusNew         = 0
	esTaskStatusRunning     = 1
	esTaskStatusNormal      = 2
	esTaskStatusCancelled   = 3
	esTaskStatusExceptional = 4
)

const (
	esTaskKindRunnable = 1
	esTaskKindCallable = 2
	esTaskKindGoFunc   = 3
)

type executorFutureState struct {
	mu           sync.Mutex
	status       int
	done         chan struct{}
	kind         int
	target       *object.Object
	presetResult interface{}
	goFn         func(fs *list.List)
	result       interface{}
	exception    *object.Object
	runnerThread *object.Object
	pool         *executorServiceState
	onDone       func(fs *list.List)
	onDoneOnce   sync.Once
}

func (st *executorFutureState) triggerOnDone(fs *list.List) {
	st.mu.Lock()
	fn := st.onDone
	st.mu.Unlock()
	if fn != nil {
		st.onDoneOnce.Do(func() {
			fn(fs)
		})
	}
}

func newExecutorFutureState(kind int, target *object.Object, presetResult interface{}, pool *executorServiceState) *executorFutureState {
	if presetResult == nil {
		presetResult = object.Null
	}
	return &executorFutureState{
		status:       esTaskStatusNew,
		done:         make(chan struct{}),
		kind:         kind,
		target:       target,
		presetResult: presetResult,
		result:       object.Null,
		pool:         pool,
	}
}

func makeExecutorFutureObject(kind int, target *object.Object, presetResult interface{}, pool *executorServiceState) (*object.Object, *executorFutureState) {
	futObj := object.MakeEmptyObjectWithClassName(&futureTaskClassName)
	st := newExecutorFutureState(kind, target, presetResult, pool)
	futObj.FieldTable["esFutureState"] = object.Field{Ftype: types.Ref, Fvalue: st}
	return futObj, st
}

func getExecutorFutureState(self *object.Object) (*executorFutureState, interface{}) {
	if self == nil || object.IsNull(self) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "Future: object is null")
	}
	self.ThMutex.RLock()
	field, exists := self.FieldTable["esFutureState"]
	self.ThMutex.RUnlock()
	if !exists {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "Future: not initialized")
	}
	st, ok := field.Fvalue.(*executorFutureState)
	if !ok || st == nil {
		return nil, ghelpers.GetGErrBlk(excNames.VirtualMachineError, "Future: invalid state storage")
	}
	return st, nil
}

func executorFutureExceptionFromPanic(value interface{}) *object.Object {
	if ex, ok := value.(*object.Object); ok && ex != nil && !object.IsNull(ex) {
		return ex
	}

	className := "java/lang/RuntimeException"
	ex := object.MakeEmptyObjectWithClassName(&className)
	ex.FieldTable["detailMessage"] = object.Field{
		Ftype:  types.StringClassName,
		Fvalue: object.StringObjectFromGoString(fmt.Sprint(value)),
	}
	return ex
}

func executeExecutorFuture(fs *list.List, futObj *object.Object, workerThread *object.Object) {
	if futObj == nil || object.IsNull(futObj) {
		return
	}
	st, err := getExecutorFutureState(futObj)
	if err != nil {
		return
	}

	st.mu.Lock()
	if st.status != esTaskStatusNew {
		st.mu.Unlock()
		return
	}
	st.status = esTaskStatusRunning
	st.runnerThread = workerThread
	kind := st.kind
	target := st.target
	presetResult := st.presetResult
	goFn := st.goFn
	st.mu.Unlock()

	defer func() {
		if recovered := recover(); recovered != nil {
			var shouldTrigger bool
			st.mu.Lock()
			st.runnerThread = nil
			if st.status == esTaskStatusRunning {
				st.exception = executorFutureExceptionFromPanic(recovered)
				st.status = esTaskStatusExceptional
				close(st.done)
				shouldTrigger = true
			}
			st.mu.Unlock()
			if shouldTrigger {
				st.triggerOnDone(fs)
			}
		}
	}()

	var result interface{} = object.Null
	switch kind {
	case esTaskKindRunnable:
		if target != nil && !object.IsNull(target) {
			fjtInvokeUserJavaMethod(fs, target, "run", "()V")
		}
		if presetResult != nil {
			result = presetResult
		}
	case esTaskKindCallable:
		result = invokeCallableTarget(fs, target)
	case esTaskKindGoFunc:
		if goFn != nil {
			goFn(fs)
		}
	}

	var shouldTrigger bool
	st.mu.Lock()
	st.runnerThread = nil
	if st.status == esTaskStatusRunning {
		st.result = result
		st.status = esTaskStatusNormal
		close(st.done)
		shouldTrigger = true
	}
	st.mu.Unlock()
	if shouldTrigger {
		st.triggerOnDone(fs)
	}
}

func awaitExecutorFuture(st *executorFutureState, currentThread *object.Object) (interrupted bool) {
	st.mu.Lock()
	if st.status >= esTaskStatusNormal {
		st.mu.Unlock()
		return false
	}
	doneCh := st.done
	st.mu.Unlock()

	for {
		select {
		case <-doneCh:
			return false
		default:
		}
		if isThreadInterrupted(currentThread) {
			clearThreadInterrupted(currentThread)
			return true
		}
		timer := time.NewTimer(5 * time.Millisecond)
		select {
		case <-doneCh:
			timer.Stop()
			return false
		case <-timer.C:
		}
	}
}

func awaitExecutorFutureWithTimeout(st *executorFutureState, deadline time.Time, currentThread *object.Object) (completed bool, interrupted bool) {
	st.mu.Lock()
	if st.status >= esTaskStatusNormal {
		st.mu.Unlock()
		return true, false
	}
	doneCh := st.done
	st.mu.Unlock()

	for {
		select {
		case <-doneCh:
			return true, false
		default:
		}
		if isThreadInterrupted(currentThread) {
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

func executorFutureCancel(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Future.cancel: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Future.cancel: null self")
	}
	mayInterruptVal, ok := ghelpers.GetInt64Val(args[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Future.cancel: invalid boolean")
	}
	mayInterrupt := mayInterruptVal != types.JavaBoolFalse

	st, err := getExecutorFutureState(self)
	if err != nil {
		return err
	}

	st.mu.Lock()
	if st.status >= esTaskStatusNormal {
		st.mu.Unlock()
		return types.JavaBoolFalse
	}
	pool := st.pool
	runner := st.runnerThread
	st.status = esTaskStatusCancelled
	close(st.done)
	st.mu.Unlock()

	if mayInterrupt && runner != nil {
		interruptThreadObject(runner)
	}
	if pool != nil {
		pool.removeTask(self)
	}
	self.ThMutex.RLock()
	sfFld, hasSf := self.FieldTable["sfState"]
	self.ThMutex.RUnlock()
	if hasSf {
		if sfTask, ok := sfFld.Fvalue.(*scheduledTaskState); ok && sfTask != nil && sfTask.pool != nil {
			sfTask.pool.removeScheduledTask(sfTask)
		}
	}
	st.triggerOnDone(fs)
	return types.JavaBoolTrue
}

func executorFutureIsCancelled(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Future.isCancelled: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Future.isCancelled: null self")
	}
	st, err := getExecutorFutureState(self)
	if err != nil {
		return err
	}
	st.mu.Lock()
	cancelled := st.status == esTaskStatusCancelled
	st.mu.Unlock()
	if cancelled {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func executorFutureIsDone(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Future.isDone: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Future.isDone: null self")
	}
	st, err := getExecutorFutureState(self)
	if err != nil {
		return err
	}
	st.mu.Lock()
	done := st.status >= esTaskStatusNormal
	st.mu.Unlock()
	if done {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func executorFutureReturnResultOrError(st *executorFutureState) interface{} {
	st.mu.Lock()
	status := st.status
	res := st.result
	ex := st.exception
	st.mu.Unlock()

	if status == esTaskStatusCancelled {
		return ghelpers.GetGErrBlk(excNames.CancellationException, "Future was cancelled")
	}
	if status == esTaskStatusExceptional {
		msg := "Future completed exceptionally"
		if ex != nil && !object.IsNull(ex) {
			msg = "Future completed exceptionally: " + object.GoStringFromStringPoolIndex(ex.KlassName)
		}
		return ghelpers.GetGErrBlk(excNames.ExecutionException, msg)
	}
	if res == nil {
		return object.Null
	}
	return res
}

func executorFutureGet(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Future.get: null self")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Future.get: null self")
	}
	st, err := getExecutorFutureState(self)
	if err != nil {
		return err
	}
	currentThread := extractCurrentThread(fs)
	if isThreadInterrupted(currentThread) {
		clearThreadInterrupted(currentThread)
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "Future.get: thread interrupted")
	}
	if interrupted := awaitExecutorFuture(st, currentThread); interrupted {
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "Future.get: thread interrupted while waiting")
	}
	return executorFutureReturnResultOrError(st)
}

func executorFutureGetTimeout(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Future.get: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Future.get: null self")
	}
	timeout, ok := ghelpers.GetInt64Val(args[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Future.get: invalid timeout")
	}
	unitName, _, gerr := parseTimeUnit(args[2])
	if gerr != nil {
		return gerr
	}
	st, err := getExecutorFutureState(self)
	if err != nil {
		return err
	}
	currentThread := extractCurrentThread(fs)
	if isThreadInterrupted(currentThread) {
		clearThreadInterrupted(currentThread)
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "Future.get: thread interrupted")
	}

	st.mu.Lock()
	alreadyDone := st.status >= esTaskStatusNormal
	st.mu.Unlock()
	if alreadyDone {
		return executorFutureReturnResultOrError(st)
	}

	if timeout <= 0 {
		return ghelpers.GetGErrBlk(excNames.TimeoutException, "Future.get: timed out")
	}
	nanos := ConvertTimeUnit(timeout, unitName, NANOSECONDS)
	if nanos <= 0 {
		return ghelpers.GetGErrBlk(excNames.TimeoutException, "Future.get: timed out")
	}
	deadline := time.Now().Add(time.Duration(nanos))
	completed, interrupted := awaitExecutorFutureWithTimeout(st, deadline, currentThread)
	if interrupted {
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "Future.get: thread interrupted while waiting")
	}
	if !completed {
		return ghelpers.GetGErrBlk(excNames.TimeoutException, "Future.get: timed out")
	}
	return executorFutureReturnResultOrError(st)
}

func executorFutureResultNow(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Future.resultNow: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Future.resultNow: null self")
	}
	st, err := getExecutorFutureState(self)
	if err != nil {
		return err
	}
	st.mu.Lock()
	status := st.status
	res := st.result
	st.mu.Unlock()
	if status != esTaskStatusNormal {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "Task has not completed normally")
	}
	if res == nil {
		return object.Null
	}
	return res
}

func executorFutureExceptionNow(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Future.exceptionNow: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Future.exceptionNow: null self")
	}
	st, err := getExecutorFutureState(self)
	if err != nil {
		return err
	}
	st.mu.Lock()
	status := st.status
	ex := st.exception
	st.mu.Unlock()
	if status != esTaskStatusExceptional {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "Task has not failed")
	}
	if ex == nil {
		return object.Null
	}
	return ex
}

func executorFutureStateMethod(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Future.state: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Future.state: null self")
	}
	st, err := getExecutorFutureState(self)
	if err != nil {
		return err
	}
	st.mu.Lock()
	status := st.status
	st.mu.Unlock()
	switch status {
	case esTaskStatusNormal:
		return getFutureStateByOrdinal(1) // SUCCESS
	case esTaskStatusExceptional:
		return getFutureStateByOrdinal(2) // FAILED
	case esTaskStatusCancelled:
		return getFutureStateByOrdinal(3) // CANCELLED
	default:
		return getFutureStateByOrdinal(0) // RUNNING
	}
}
