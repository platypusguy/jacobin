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
	"jacobin/src/frames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/javaLang"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/statics"
	"jacobin/src/types"
	"sync"
	"sync/atomic"
	"time"
)

var (
	executorServiceClassName = "java/util/concurrent/ExecutorService"
	executorClassName        = "java/util/concurrent/Executor"
	futureClassName          = "java/util/concurrent/Future"
	futureTaskClassName      = "java/util/concurrent/FutureTask"
	callableClassName        = "java/util/concurrent/Callable"
	threadFactoryClassName   = "java/util/concurrent/ThreadFactory"
)

var (
	esNextPoolID    atomic.Int64
	esSyntheticTID  atomic.Int64
	tfNextPoolID    atomic.Int64
)

func init() {
	esSyntheticTID.Store(200000)
}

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
)

const (
	esModeFixed         = 0
	esModeCached        = 1
	esModeThreadPerTask = 2
)

const (
	callableKindRunnable                  = 1
	callableKindPrivilegedAction          = 2
	callableKindPrivilegedExceptionAction = 3
	callableKindDelegate                  = 4
)

type executorFutureState struct {
	mu           sync.Mutex
	status       int
	done         chan struct{}
	kind         int
	target       *object.Object
	presetResult interface{}
	result       interface{}
	exception    *object.Object
	runnerThread *object.Object
	pool         *executorServiceState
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

type executorServiceState struct {
	mu             sync.Mutex
	cond           *sync.Cond
	poolID         int64
	mode           int
	maxWorkers     int32 // 0 means unbounded (cached or thread-per-task)
	keepAlive      time.Duration
	threadFactory  *object.Object
	shutdown       bool
	terminated     bool
	queue          []*object.Object // queued FutureTask objects
	poolSize       int32
	activeWorkers  int32
	idleWorkers    int32
	workerSeq      int64
	completedTasks int64
	activeThreads  map[*object.Object]struct{}
	delegateFJP    *object.Object // optional ForkJoinPool delegate for unconfigurableExecutorService
}

func newExecutorServiceState(mode int, maxWorkers int32, keepAlive time.Duration, tf *object.Object) *executorServiceState {
	st := &executorServiceState{
		poolID:        esNextPoolID.Add(1),
		mode:          mode,
		maxWorkers:    maxWorkers,
		keepAlive:     keepAlive,
		threadFactory: tf,
		activeThreads: make(map[*object.Object]struct{}),
	}
	st.cond = sync.NewCond(&st.mu)
	return st
}

func makeExecutorServiceObject(mode int, maxWorkers int32, keepAlive time.Duration, tf *object.Object) *object.Object {
	esObj := object.MakeEmptyObjectWithClassName(&executorServiceClassName)
	st := newExecutorServiceState(mode, maxWorkers, keepAlive, tf)
	esObj.FieldTable["esState"] = object.Field{Ftype: types.Ref, Fvalue: st}
	return esObj
}

func getExecutorServiceState(self *object.Object) (*executorServiceState, interface{}) {
	if self == nil || object.IsNull(self) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService: object is null")
	}
	self.ThMutex.RLock()
	field, exists := self.FieldTable["esState"]
	self.ThMutex.RUnlock()
	if !exists {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService: not initialized")
	}
	st, ok := field.Fvalue.(*executorServiceState)
	if !ok || st == nil {
		return nil, ghelpers.GetGErrBlk(excNames.VirtualMachineError, "ExecutorService: invalid state storage")
	}
	return st, nil
}

type callableAdapterState struct {
	kind   int
	target *object.Object
	result interface{}
}

type threadFactoryState struct {
	poolNum   int64
	threadSeq atomic.Int64
}

// Load_Util_Concurrent_ExecutorService registers java.util.concurrent.ExecutorService,
// Executor, Future, FutureTask, Callable, and ThreadFactory G-functions.
func Load_Util_Concurrent_ExecutorService() {
	// java/util/concurrent/Executor
	ghelpers.MethodSignatures["java/util/concurrent/Executor.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/util/concurrent/Executor.execute(Ljava/lang/Runnable;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: executorServiceExecute}

	// java/util/concurrent/ExecutorService
	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.execute(Ljava/lang/Runnable;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: executorServiceExecute}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.shutdown()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorServiceShutdown}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.shutdownNow()Ljava/util/List;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorServiceShutdownNow}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.isShutdown()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorServiceIsShutdown}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.isTerminated()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorServiceIsTerminated}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.awaitTermination(JLjava/util/concurrent/TimeUnit;)Z"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: executorServiceAwaitTermination}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.submit(Ljava/util/concurrent/Callable;)Ljava/util/concurrent/Future;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: executorServiceSubmitCallable}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.submit(Ljava/lang/Runnable;Ljava/lang/Object;)Ljava/util/concurrent/Future;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: executorServiceSubmitRunnableResult}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.submit(Ljava/lang/Runnable;)Ljava/util/concurrent/Future;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: executorServiceSubmitRunnable}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.invokeAll(Ljava/util/Collection;)Ljava/util/List;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: executorServiceInvokeAll}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.invokeAll(Ljava/util/Collection;JLjava/util/concurrent/TimeUnit;)Ljava/util/List;"] =
		ghelpers.GMeth{ParamSlots: 3, NeedsContext: true, GFunction: executorServiceInvokeAllTimeout}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.invokeAny(Ljava/util/Collection;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: executorServiceInvokeAny}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.invokeAny(Ljava/util/Collection;JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 3, NeedsContext: true, GFunction: executorServiceInvokeAnyTimeout}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.close()V"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: executorServiceClose}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorServiceToString}

	// java/util/concurrent/Future
	ghelpers.MethodSignatures["java/util/concurrent/Future.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/util/concurrent/Future.cancel(Z)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: executorFutureCancel}

	ghelpers.MethodSignatures["java/util/concurrent/Future.isCancelled()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorFutureIsCancelled}

	ghelpers.MethodSignatures["java/util/concurrent/Future.isDone()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorFutureIsDone}

	ghelpers.MethodSignatures["java/util/concurrent/Future.get()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: executorFutureGet}

	ghelpers.MethodSignatures["java/util/concurrent/Future.get(JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: executorFutureGetTimeout}

	ghelpers.MethodSignatures["java/util/concurrent/Future.resultNow()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorFutureResultNow}

	ghelpers.MethodSignatures["java/util/concurrent/Future.exceptionNow()Ljava/lang/Throwable;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorFutureExceptionNow}

	// java/util/concurrent/FutureTask
	ghelpers.MethodSignatures["java/util/concurrent/FutureTask.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/util/concurrent/FutureTask.<init>(Ljava/util/concurrent/Callable;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: futureTaskInitCallable}

	ghelpers.MethodSignatures["java/util/concurrent/FutureTask.<init>(Ljava/lang/Runnable;Ljava/lang/Object;)V"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: futureTaskInitRunnableResult}

	ghelpers.MethodSignatures["java/util/concurrent/FutureTask.cancel(Z)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: executorFutureCancel}

	ghelpers.MethodSignatures["java/util/concurrent/FutureTask.isCancelled()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorFutureIsCancelled}

	ghelpers.MethodSignatures["java/util/concurrent/FutureTask.isDone()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorFutureIsDone}

	ghelpers.MethodSignatures["java/util/concurrent/FutureTask.get()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: executorFutureGet}

	ghelpers.MethodSignatures["java/util/concurrent/FutureTask.get(JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: executorFutureGetTimeout}

	ghelpers.MethodSignatures["java/util/concurrent/FutureTask.resultNow()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorFutureResultNow}

	ghelpers.MethodSignatures["java/util/concurrent/FutureTask.exceptionNow()Ljava/lang/Throwable;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorFutureExceptionNow}

	ghelpers.MethodSignatures["java/util/concurrent/FutureTask.run()V"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: futureTaskRun}

	// java/util/concurrent/Callable (for Executors.callable adapters)
	ghelpers.MethodSignatures["java/util/concurrent/Callable.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/util/concurrent/Callable.call()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: callableAdapterCall}

	// java/util/concurrent/ThreadFactory (for Executors.defaultThreadFactory)
	ghelpers.MethodSignatures["java/util/concurrent/ThreadFactory.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/util/concurrent/ThreadFactory.newThread(Ljava/lang/Runnable;)Ljava/lang/Thread;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: defaultThreadFactoryNewThread}
}

func createExecutorWorkerThreadAndFrameStack(poolID, workerNum int64) (*object.Object, int, *list.List) {
	workerName := fmt.Sprintf("pool-%d-thread-%d", poolID, workerNum)
	gr := globals.GetGlobalRef()
	canCreateFullThread := false
	if gr != nil {
		gr.TGLock.RLock()
		_, hasMainTG := gr.ThreadGroups["main"].(*object.Object)
		gr.TGLock.RUnlock()
		if hasMainTG {
			if v := statics.GetStaticValue("java/lang/Thread", "NORM_PRIORITY"); v != nil {
				if _, ok := v.(int64); ok {
					canCreateFullThread = true
				}
			}
		}
	}

	var thObj *object.Object
	var tid int
	if canCreateFullThread {
		thObj = javaLang.ThreadCreateObject(nil).(*object.Object)
		thObj.ThMutex.Lock()
		tid = int(thObj.FieldTable["ID"].Fvalue.(int64))
		thObj.FieldTable["name"] = object.Field{Ftype: types.JavaByteArray, Fvalue: object.StringObjectFromGoString(workerName)}
		thObj.FieldTable["daemon"] = object.Field{Ftype: types.Int, Fvalue: types.JavaBoolFalse}
		thObj.ThMutex.Unlock()
		_, _ = javaLang.SetThreadState(thObj, javaLang.RUNNABLE)
		javaLang.RegisterThread(thObj)
	} else {
		tid = int(esSyntheticTID.Add(1))
	}

	fs := frames.CreateFrameStack()
	baseFrame := frames.CreateFrame(4)
	baseFrame.Thread = tid
	baseFrame.ClName = executorServiceClassName
	baseFrame.MethName = "runWorker"
	baseFrame.MethType = "()V"
	_ = frames.PushFrame(fs, baseFrame)

	if thObj != nil {
		thObj.ThMutex.Lock()
		thObj.FieldTable["frame"] = object.Field{Ftype: types.Ref, Fvalue: baseFrame}
		thObj.FieldTable["framestack"] = object.Field{Ftype: types.LinkedList, Fvalue: fs}
		thObj.ThMutex.Unlock()
	}

	return thObj, tid, fs
}

func invokeCallableTarget(fs *list.List, target *object.Object) interface{} {
	if target == nil || object.IsNull(target) {
		return object.Null
	}
	// Check if target is an Executors.callable(...) adapter.
	target.ThMutex.RLock()
	fld, isAdapter := target.FieldTable["callableAdapter"]
	target.ThMutex.RUnlock()
	if isAdapter {
		if adapter, ok := fld.Fvalue.(*callableAdapterState); ok && adapter != nil {
			switch adapter.kind {
			case callableKindRunnable:
				if adapter.target != nil && !object.IsNull(adapter.target) {
					fjtInvokeUserJavaMethod(fs, adapter.target, "run", "()V")
				}
				if adapter.result == nil {
					return object.Null
				}
				return adapter.result
			case callableKindPrivilegedAction, callableKindPrivilegedExceptionAction:
				if adapter.target != nil && !object.IsNull(adapter.target) {
					if res, ok := fjtInvokeUserJavaMethod(fs, adapter.target, "run", "()Ljava/lang/Object;"); ok && res != nil {
						return res
					}
				}
				return object.Null
			case callableKindDelegate:
				return invokeCallableTarget(fs, adapter.target)
			}
		}
	}

	// Otherwise invoke user Java Callable.call()Ljava/lang/Object;
	if res, ok := fjtInvokeUserJavaMethod(fs, target, "call", "()Ljava/lang/Object;"); ok && res != nil {
		return res
	}
	return object.Null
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
	st.mu.Unlock()

	defer func() {
		if recovered := recover(); recovered != nil {
			st.mu.Lock()
			st.runnerThread = nil
			if st.status == esTaskStatusRunning {
				st.exception = executorFutureExceptionFromPanic(recovered)
				st.status = esTaskStatusExceptional
				close(st.done)
			}
			st.mu.Unlock()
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
	}

	st.mu.Lock()
	st.runnerThread = nil
	if st.status == esTaskStatusRunning {
		st.result = result
		st.status = esTaskStatusNormal
		close(st.done)
	}
	st.mu.Unlock()
}

func (p *executorServiceState) enqueueFuture(futObj *object.Object) interface{} {
	p.mu.Lock()
	if p.shutdown {
		p.mu.Unlock()
		return ghelpers.GetGErrBlk(excNames.RejectedExecutionException, "ExecutorService is shut down")
	}

	if p.mode == esModeThreadPerTask {
		p.poolSize++
		p.activeWorkers++
		p.workerSeq++
		workerNum := p.workerSeq
		p.mu.Unlock()
		go p.runSingleTaskWorker(workerNum, futObj)
		return nil
	}

	p.queue = append(p.queue, futObj)
	shouldSpawn := false
	if p.mode == esModeCached {
		if int32(len(p.queue)) > p.idleWorkers {
			shouldSpawn = true
		}
	} else {
		// Fixed or single-thread pool
		needWorkers := p.activeWorkers + int32(len(p.queue))
		if p.poolSize < p.maxWorkers && p.poolSize < needWorkers {
			shouldSpawn = true
		}
	}
	if shouldSpawn {
		p.poolSize++
		p.workerSeq++
		workerNum := p.workerSeq
		go p.runWorker(workerNum)
	}
	p.cond.Signal()
	p.mu.Unlock()
	return nil
}

func (p *executorServiceState) popTaskLocked() *object.Object {
	if len(p.queue) == 0 {
		return nil
	}
	task := p.queue[0]
	copy(p.queue[0:], p.queue[1:])
	p.queue[len(p.queue)-1] = nil
	p.queue = p.queue[:len(p.queue)-1]
	return task
}

func (p *executorServiceState) removeTask(target *object.Object) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i := 0; i < len(p.queue); i++ {
		if p.queue[i] == target {
			copy(p.queue[i:], p.queue[i+1:])
			p.queue[len(p.queue)-1] = nil
			p.queue = p.queue[:len(p.queue)-1]
			return true
		}
	}
	return false
}

func (p *executorServiceState) runSingleTaskWorker(workerNum int64, futObj *object.Object) {
	thObj, _, fs := createExecutorWorkerThreadAndFrameStack(p.poolID, workerNum)
	p.mu.Lock()
	if thObj != nil {
		p.activeThreads[thObj] = struct{}{}
	}
	p.mu.Unlock()

	defer func() {
		if thObj != nil {
			_, _ = javaLang.SetThreadState(thObj, javaLang.TERMINATED)
		}
		p.mu.Lock()
		if thObj != nil {
			delete(p.activeThreads, thObj)
		}
		p.activeWorkers--
		p.poolSize--
		p.completedTasks++
		if p.shutdown && p.poolSize == 0 && len(p.queue) == 0 {
			p.terminated = true
		}
		p.cond.Broadcast()
		p.mu.Unlock()
	}()

	executeExecutorFuture(fs, futObj, thObj)
}

func (p *executorServiceState) runWorker(workerNum int64) {
	thObj, _, fs := createExecutorWorkerThreadAndFrameStack(p.poolID, workerNum)
	exitedIdle := false

	defer func() {
		if thObj != nil {
			_, _ = javaLang.SetThreadState(thObj, javaLang.TERMINATED)
		}
		p.mu.Lock()
		if thObj != nil {
			delete(p.activeThreads, thObj)
		}
		if !exitedIdle {
			p.poolSize--
		}
		if p.shutdown && p.poolSize == 0 && len(p.queue) == 0 {
			p.terminated = true
		}
		p.cond.Broadcast()
		p.mu.Unlock()
	}()

	for {
		p.mu.Lock()
		for len(p.queue) == 0 && !p.shutdown {
			p.idleWorkers++
			if p.mode == esModeCached && p.keepAlive > 0 {
				ka := p.keepAlive
				idleTimer := time.AfterFunc(ka, func() {
					p.mu.Lock()
					p.cond.Broadcast()
					p.mu.Unlock()
				})
				startWait := time.Now()
				p.cond.Wait()
				idleTimer.Stop()
				p.idleWorkers--
				if len(p.queue) == 0 && !p.shutdown && time.Since(startWait) >= ka-50*time.Millisecond {
					p.poolSize--
					exitedIdle = true
					p.cond.Broadcast()
					p.mu.Unlock()
					return
				}
			} else {
				p.cond.Wait()
				p.idleWorkers--
			}
		}

		if len(p.queue) == 0 && p.shutdown {
			p.mu.Unlock()
			return
		}

		task := p.popTaskLocked()
		if task == nil {
			p.mu.Unlock()
			continue
		}
		p.activeWorkers++
		if thObj != nil {
			p.activeThreads[thObj] = struct{}{}
		}
		p.mu.Unlock()

		executeExecutorFuture(fs, task, thObj)

		p.mu.Lock()
		if thObj != nil {
			delete(p.activeThreads, thObj)
		}
		p.activeWorkers--
		p.completedTasks++
		p.cond.Broadcast()
		p.mu.Unlock()
	}
}

func executorServiceExecute(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ExecutorService.execute: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.execute: null self")
	}
	cmd, ok := params[1].(*object.Object)
	if !ok || object.IsNull(cmd) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.execute: null command")
	}
	pool, err := getExecutorServiceState(self)
	if err != nil {
		return err
	}
	if pool.delegateFJP != nil {
		return forkJoinPoolExecuteRunnable([]interface{}{pool.delegateFJP, cmd})
	}
	futObj, _ := makeExecutorFutureObject(esTaskKindRunnable, cmd, object.Null, pool)
	return pool.enqueueFuture(futObj)
}

func executorServiceSubmitRunnable(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ExecutorService.submit: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.submit: null self")
	}
	task, ok := params[1].(*object.Object)
	if !ok || object.IsNull(task) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.submit: null task")
	}
	pool, err := getExecutorServiceState(self)
	if err != nil {
		return err
	}
	if pool.delegateFJP != nil {
		return forkJoinPoolSubmitRunnable([]interface{}{pool.delegateFJP, task})
	}
	futObj, _ := makeExecutorFutureObject(esTaskKindRunnable, task, object.Null, pool)
	if enqErr := pool.enqueueFuture(futObj); enqErr != nil {
		return enqErr
	}
	return futObj
}

func executorServiceSubmitRunnableResult(params []interface{}) interface{} {
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ExecutorService.submit: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.submit: null self")
	}
	task, ok := params[1].(*object.Object)
	if !ok || object.IsNull(task) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.submit: null task")
	}
	pool, err := getExecutorServiceState(self)
	if err != nil {
		return err
	}
	if pool.delegateFJP != nil {
		return forkJoinPoolSubmitRunnableResult([]interface{}{pool.delegateFJP, task, params[2]})
	}
	futObj, _ := makeExecutorFutureObject(esTaskKindRunnable, task, params[2], pool)
	if enqErr := pool.enqueueFuture(futObj); enqErr != nil {
		return enqErr
	}
	return futObj
}

func executorServiceSubmitCallable(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ExecutorService.submit: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.submit: null self")
	}
	task, ok := params[1].(*object.Object)
	if !ok || object.IsNull(task) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.submit: null task")
	}
	pool, err := getExecutorServiceState(self)
	if err != nil {
		return err
	}
	if pool.delegateFJP != nil {
		return forkJoinPoolSubmitCallable([]interface{}{pool.delegateFJP, task})
	}
	futObj, _ := makeExecutorFutureObject(esTaskKindCallable, task, object.Null, pool)
	if enqErr := pool.enqueueFuture(futObj); enqErr != nil {
		return enqErr
	}
	return futObj
}

func executorServiceShutdown(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.shutdown: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.shutdown: null self")
	}
	pool, err := getExecutorServiceState(self)
	if err != nil {
		return err
	}
	if pool.delegateFJP != nil {
		return forkJoinPoolShutdown([]interface{}{pool.delegateFJP})
	}
	pool.mu.Lock()
	pool.shutdown = true
	if pool.poolSize == 0 && len(pool.queue) == 0 {
		pool.terminated = true
	}
	pool.cond.Broadcast()
	pool.mu.Unlock()
	return nil
}

func interruptThreadObject(th *object.Object) {
	if th == nil || object.IsNull(th) {
		return
	}
	th.ThMutex.Lock()
	th.FieldTable["interrupted"] = object.Field{Ftype: types.Int, Fvalue: types.JavaBoolTrue}
	th.ThMutex.Unlock()
}

func executorServiceShutdownNow(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.shutdownNow: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.shutdownNow: null self")
	}
	pool, err := getExecutorServiceState(self)
	if err != nil {
		return err
	}
	if pool.delegateFJP != nil {
		return forkJoinPoolShutdownNow([]interface{}{pool.delegateFJP})
	}

	pool.mu.Lock()
	pool.shutdown = true
	remaining := make([]interface{}, len(pool.queue))
	for i, t := range pool.queue {
		remaining[i] = t
	}
	pool.queue = nil
	activeThreads := make([]*object.Object, 0, len(pool.activeThreads))
	for th := range pool.activeThreads {
		activeThreads = append(activeThreads, th)
	}
	if pool.poolSize == 0 {
		pool.terminated = true
	}
	pool.cond.Broadcast()
	pool.mu.Unlock()

	for _, th := range activeThreads {
		interruptThreadObject(th)
	}

	listObj := object.MakeEmptyObjectWithClassName(&classNameArrayList)
	listObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: remaining}
	return listObj
}

func executorServiceIsShutdown(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.isShutdown: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.isShutdown: null self")
	}
	pool, err := getExecutorServiceState(self)
	if err != nil {
		return err
	}
	if pool.delegateFJP != nil {
		return forkJoinPoolIsShutdown([]interface{}{pool.delegateFJP})
	}
	pool.mu.Lock()
	sd := pool.shutdown
	pool.mu.Unlock()
	if sd {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func executorServiceIsTerminated(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.isTerminated: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.isTerminated: null self")
	}
	pool, err := getExecutorServiceState(self)
	if err != nil {
		return err
	}
	if pool.delegateFJP != nil {
		return forkJoinPoolIsTerminated([]interface{}{pool.delegateFJP})
	}
	pool.mu.Lock()
	term := pool.terminated
	pool.mu.Unlock()
	if term {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func executorServiceAwaitTermination(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ExecutorService.awaitTermination: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.awaitTermination: null self")
	}
	pool, err := getExecutorServiceState(self)
	if err != nil {
		return err
	}
	if pool.delegateFJP != nil {
		return forkJoinPoolAwaitTermination([]interface{}{fs, pool.delegateFJP, args[1], args[2]})
	}
	timeout, ok := ghelpers.GetInt64Val(args[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ExecutorService.awaitTermination: invalid timeout")
	}
	unitName, _, gerr := parseTimeUnit(args[2])
	if gerr != nil {
		return gerr
	}
	currentThread := extractCurrentThread(fs)
	if isThreadInterrupted(currentThread) {
		clearThreadInterrupted(currentThread)
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "ExecutorService.awaitTermination: thread interrupted")
	}

	pool.mu.Lock()
	if pool.terminated {
		pool.mu.Unlock()
		return types.JavaBoolTrue
	}
	pool.mu.Unlock()

	if timeout <= 0 {
		return types.JavaBoolFalse
	}
	nanos := ConvertTimeUnit(timeout, unitName, NANOSECONDS)
	if nanos <= 0 {
		return types.JavaBoolFalse
	}

	deadline := time.Now().Add(time.Duration(nanos))
	for {
		pool.mu.Lock()
		term := pool.terminated
		pool.mu.Unlock()
		if term {
			return types.JavaBoolTrue
		}
		if isThreadInterrupted(currentThread) {
			clearThreadInterrupted(currentThread)
			return ghelpers.GetGErrBlk(excNames.InterruptedException, "ExecutorService.awaitTermination: thread interrupted")
		}
		rem := time.Until(deadline)
		if rem <= 0 {
			pool.mu.Lock()
			term = pool.terminated
			pool.mu.Unlock()
			if term {
				return types.JavaBoolTrue
			}
			return types.JavaBoolFalse
		}
		sleepDur := rem
		if sleepDur > 5*time.Millisecond {
			sleepDur = 5 * time.Millisecond
		}
		time.Sleep(sleepDur)
	}
}

func executorServiceClose(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.close: null self")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.close: null self")
	}
	pool, err := getExecutorServiceState(self)
	if err != nil {
		return err
	}
	if pool.delegateFJP != nil {
		return forkJoinPoolClose([]interface{}{fs, pool.delegateFJP})
	}
	pool.mu.Lock()
	alreadyTerminated := pool.terminated
	pool.mu.Unlock()
	if alreadyTerminated {
		return nil
	}

	executorServiceShutdown([]interface{}{self})
	currentThread := extractCurrentThread(fs)
	interrupted := false
	for {
		pool.mu.Lock()
		term := pool.terminated
		pool.mu.Unlock()
		if term {
			break
		}
		if isThreadInterrupted(currentThread) {
			clearThreadInterrupted(currentThread)
			if !interrupted {
				interrupted = true
				executorServiceShutdownNow([]interface{}{self})
			}
		}
		time.Sleep(2 * time.Millisecond)
	}
	if interrupted && currentThread != nil {
		interruptThreadObject(currentThread)
	}
	return nil
}

func executorServiceToString(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.toString: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.toString: null self")
	}
	pool, err := getExecutorServiceState(self)
	if err != nil {
		return err
	}
	if pool.delegateFJP != nil {
		return forkJoinPoolToString([]interface{}{pool.delegateFJP})
	}
	pool.mu.Lock()
	stateStr := "Running"
	if pool.terminated {
		stateStr = "Terminated"
	} else if pool.shutdown {
		stateStr = "Shutting down"
	}
	s := fmt.Sprintf("java.util.concurrent.ExecutorService@%x[%s, pool size = %d, active threads = %d, queued tasks = %d, completed tasks = %d]",
		pool.poolID, stateStr, pool.poolSize, pool.activeWorkers, len(pool.queue), pool.completedTasks)
	pool.mu.Unlock()
	return object.StringObjectFromGoString(s)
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

func executorServiceInvokeAll(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ExecutorService.invokeAll: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.invokeAll: null self")
	}
	collObj, ok := args[1].(*object.Object)
	if !ok || object.IsNull(collObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.invokeAll: null tasks collection")
	}
	pool, err := getExecutorServiceState(self)
	if err != nil {
		return err
	}
	if pool.delegateFJP != nil {
		return forkJoinPoolInvokeAll([]interface{}{fs, pool.delegateFJP, collObj})
	}
	elements, elemErr := extractCollectionElements(collObj)
	if elemErr != nil {
		return elemErr
	}
	currentThread := extractCurrentThread(fs)
	if isThreadInterrupted(currentThread) {
		clearThreadInterrupted(currentThread)
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "ExecutorService.invokeAll: thread interrupted")
	}

	// Validate all elements before enqueuing.
	callables := make([]*object.Object, len(elements))
	for i, el := range elements {
		cObj, ok := el.(*object.Object)
		if !ok || object.IsNull(cObj) {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.invokeAll: null callable")
		}
		callables[i] = cObj
	}

	futures := make([]interface{}, 0, len(callables))
	for _, cObj := range callables {
		futObj, _ := makeExecutorFutureObject(esTaskKindCallable, cObj, object.Null, pool)
		if enqErr := pool.enqueueFuture(futObj); enqErr != nil {
			for _, f := range futures {
				executorFutureCancel([]interface{}{f, types.JavaBoolTrue})
			}
			return enqErr
		}
		futures = append(futures, futObj)
	}

	for _, f := range futures {
		futObj := f.(*object.Object)
		st, _ := getExecutorFutureState(futObj)
		if interrupted := awaitExecutorFuture(st, currentThread); interrupted {
			for _, f2 := range futures {
				executorFutureCancel([]interface{}{f2, types.JavaBoolTrue})
			}
			return ghelpers.GetGErrBlk(excNames.InterruptedException, "ExecutorService.invokeAll: interrupted")
		}
	}

	listObj := object.MakeEmptyObjectWithClassName(&classNameArrayList)
	listObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: futures}
	return listObj
}

func executorServiceInvokeAllTimeout(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ExecutorService.invokeAll: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.invokeAll: null self")
	}
	collObj, ok := args[1].(*object.Object)
	if !ok || object.IsNull(collObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.invokeAll: null tasks collection")
	}
	timeout, ok := ghelpers.GetInt64Val(args[2])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ExecutorService.invokeAll: invalid timeout")
	}
	unitName, _, gerr := parseTimeUnit(args[3])
	if gerr != nil {
		return gerr
	}
	pool, err := getExecutorServiceState(self)
	if err != nil {
		return err
	}
	if pool.delegateFJP != nil {
		return forkJoinPoolInvokeAllTimeout([]interface{}{fs, pool.delegateFJP, collObj, args[2], args[3]})
	}
	elements, elemErr := extractCollectionElements(collObj)
	if elemErr != nil {
		return elemErr
	}
	currentThread := extractCurrentThread(fs)
	if isThreadInterrupted(currentThread) {
		clearThreadInterrupted(currentThread)
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "ExecutorService.invokeAll: thread interrupted")
	}

	callables := make([]*object.Object, len(elements))
	for i, el := range elements {
		cObj, ok := el.(*object.Object)
		if !ok || object.IsNull(cObj) {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.invokeAll: null callable")
		}
		callables[i] = cObj
	}

	nanos := ConvertTimeUnit(timeout, unitName, NANOSECONDS)
	deadline := time.Now().Add(time.Duration(nanos))

	futures := make([]interface{}, 0, len(callables))
	for _, cObj := range callables {
		futObj, _ := makeExecutorFutureObject(esTaskKindCallable, cObj, object.Null, pool)
		if enqErr := pool.enqueueFuture(futObj); enqErr != nil {
			for _, f := range futures {
				executorFutureCancel([]interface{}{f, types.JavaBoolTrue})
			}
			return enqErr
		}
		futures = append(futures, futObj)
	}

	for _, f := range futures {
		futObj := f.(*object.Object)
		st, _ := getExecutorFutureState(futObj)
		if time.Until(deadline) <= 0 {
			executorFutureCancel([]interface{}{futObj, types.JavaBoolTrue})
			continue
		}
		done, interrupted := awaitExecutorFutureWithTimeout(st, deadline, currentThread)
		if interrupted {
			for _, f2 := range futures {
				executorFutureCancel([]interface{}{f2, types.JavaBoolTrue})
			}
			return ghelpers.GetGErrBlk(excNames.InterruptedException, "ExecutorService.invokeAll: interrupted")
		}
		if !done {
			executorFutureCancel([]interface{}{futObj, types.JavaBoolTrue})
		}
	}

	listObj := object.MakeEmptyObjectWithClassName(&classNameArrayList)
	listObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: futures}
	return listObj
}

func executorServiceInvokeAnyCommon(fs *list.List, pool *executorServiceState, collObj *object.Object, timed bool, timeout int64, unitObj interface{}) interface{} {
	if collObj == nil || object.IsNull(collObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.invokeAny: null tasks collection")
	}
	var deadline time.Time
	if timed {
		unitName, _, gerr := parseTimeUnit(unitObj)
		if gerr != nil {
			return gerr
		}
		nanos := ConvertTimeUnit(timeout, unitName, NANOSECONDS)
		deadline = time.Now().Add(time.Duration(nanos))
	}

	elements, elemErr := extractCollectionElements(collObj)
	if elemErr != nil {
		return elemErr
	}
	if len(elements) == 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ExecutorService.invokeAny: empty tasks collection")
	}

	callables := make([]*object.Object, len(elements))
	for i, el := range elements {
		cObj, ok := el.(*object.Object)
		if !ok || object.IsNull(cObj) {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.invokeAny: null callable")
		}
		callables[i] = cObj
	}

	currentThread := extractCurrentThread(fs)
	if isThreadInterrupted(currentThread) {
		clearThreadInterrupted(currentThread)
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "ExecutorService.invokeAny: thread interrupted")
	}

	futures := make([]*object.Object, 0, len(callables))
	states := make([]*executorFutureState, 0, len(callables))
	for _, cObj := range callables {
		futObj, st := makeExecutorFutureObject(esTaskKindCallable, cObj, object.Null, pool)
		if enqErr := pool.enqueueFuture(futObj); enqErr != nil {
			for _, f := range futures {
				executorFutureCancel([]interface{}{f, types.JavaBoolTrue})
			}
			return enqErr
		}
		futures = append(futures, futObj)
		states = append(states, st)
	}

	cancelAll := func() {
		for _, f := range futures {
			executorFutureCancel([]interface{}{f, types.JavaBoolTrue})
		}
	}

	for {
		allDone := true
		for _, st := range states {
			st.mu.Lock()
			status := st.status
			res := st.result
			st.mu.Unlock()
			if status == esTaskStatusNormal {
				cancelAll()
				if res == nil {
					return object.Null
				}
				return res
			}
			if status < esTaskStatusNormal {
				allDone = false
			}
		}
		if allDone {
			return ghelpers.GetGErrBlk(excNames.ExecutionException, "ExecutorService.invokeAny: no task completed successfully")
		}
		if isThreadInterrupted(currentThread) {
			clearThreadInterrupted(currentThread)
			cancelAll()
			return ghelpers.GetGErrBlk(excNames.InterruptedException, "ExecutorService.invokeAny: thread interrupted")
		}
		if timed && time.Until(deadline) <= 0 {
			cancelAll()
			return ghelpers.GetGErrBlk(excNames.TimeoutException, "ExecutorService.invokeAny: timed out")
		}
		sleepDur := 2 * time.Millisecond
		if timed {
			if rem := time.Until(deadline); rem < sleepDur && rem > 0 {
				sleepDur = rem
			}
		}
		time.Sleep(sleepDur)
	}
}

func executorServiceInvokeAny(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ExecutorService.invokeAny: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.invokeAny: null self")
	}
	collObj, ok := args[1].(*object.Object)
	if !ok || object.IsNull(collObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.invokeAny: null tasks collection")
	}
	pool, err := getExecutorServiceState(self)
	if err != nil {
		return err
	}
	if pool.delegateFJP != nil {
		return forkJoinPoolInvokeAny([]interface{}{fs, pool.delegateFJP, collObj})
	}
	return executorServiceInvokeAnyCommon(fs, pool, collObj, false, 0, nil)
}

func executorServiceInvokeAnyTimeout(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ExecutorService.invokeAny: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.invokeAny: null self")
	}
	collObj, ok := args[1].(*object.Object)
	if !ok || object.IsNull(collObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ExecutorService.invokeAny: null tasks collection")
	}
	timeout, ok := ghelpers.GetInt64Val(args[2])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ExecutorService.invokeAny: invalid timeout")
	}
	pool, err := getExecutorServiceState(self)
	if err != nil {
		return err
	}
	if pool.delegateFJP != nil {
		return forkJoinPoolInvokeAnyTimeout([]interface{}{fs, pool.delegateFJP, collObj, args[2], args[3]})
	}
	return executorServiceInvokeAnyCommon(fs, pool, collObj, true, timeout, args[3])
}

// --- Future / FutureTask methods ---

func futureTaskInitCallable(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "FutureTask.<init>: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "FutureTask.<init>: null self")
	}
	callable, ok := params[1].(*object.Object)
	if !ok || object.IsNull(callable) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "FutureTask.<init>: null callable")
	}
	st := newExecutorFutureState(esTaskKindCallable, callable, object.Null, nil)
	self.ThMutex.Lock()
	self.FieldTable["esFutureState"] = object.Field{Ftype: types.Ref, Fvalue: st}
	self.ThMutex.Unlock()
	return nil
}

func futureTaskInitRunnableResult(params []interface{}) interface{} {
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "FutureTask.<init>: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "FutureTask.<init>: null self")
	}
	runnable, ok := params[1].(*object.Object)
	if !ok || object.IsNull(runnable) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "FutureTask.<init>: null runnable")
	}
	st := newExecutorFutureState(esTaskKindRunnable, runnable, params[2], nil)
	self.ThMutex.Lock()
	self.FieldTable["esFutureState"] = object.Field{Ftype: types.Ref, Fvalue: st}
	self.ThMutex.Unlock()
	return nil
}

func futureTaskRun(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "FutureTask.run: null self")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "FutureTask.run: null self")
	}
	executeExecutorFuture(fs, self, extractCurrentThread(fs))
	return nil
}

func executorFutureCancel(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Future.cancel: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Future.cancel: null self")
	}
	mayInterruptVal, ok := ghelpers.GetInt64Val(params[1])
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

// --- Callable adapter and ThreadFactory methods ---

func callableAdapterCall(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Callable.call: null self")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Callable.call: null self")
	}
	return invokeCallableTarget(fs, self)
}

func defaultThreadFactoryNewThread(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ThreadFactory.newThread: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ThreadFactory.newThread: null self")
	}
	self.ThMutex.RLock()
	fld, exists := self.FieldTable["tfState"]
	self.ThMutex.RUnlock()
	if !exists {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ThreadFactory.newThread: uninitialized ThreadFactory")
	}
	tfState, ok := fld.Fvalue.(*threadFactoryState)
	if !ok || tfState == nil {
		return ghelpers.GetGErrBlk(excNames.VirtualMachineError, "ThreadFactory.newThread: invalid ThreadFactory storage")
	}

	threadNum := tfState.threadSeq.Add(1)
	name := fmt.Sprintf("pool-%d-thread-%d", tfState.poolNum, threadNum)

	var runnable *object.Object
	if r, ok := params[1].(*object.Object); ok && !object.IsNull(r) {
		runnable = r
	}

	gr := globals.GetGlobalRef()
	canCreateFullThread := false
	if gr != nil {
		gr.TGLock.RLock()
		_, hasMainTG := gr.ThreadGroups["main"].(*object.Object)
		gr.TGLock.RUnlock()
		if hasMainTG {
			if v := statics.GetStaticValue("java/lang/Thread", "NORM_PRIORITY"); v != nil {
				if _, ok := v.(int64); ok {
					canCreateFullThread = true
				}
			}
		}
	}

	var thObj *object.Object
	if canCreateFullThread {
		thObj = javaLang.ThreadCreateObject(nil).(*object.Object)
	} else {
		thObj = object.MakeEmptyObjectWithClassName(&types.ClassNameThread)
		thObj.FieldTable["priority"] = object.Field{Ftype: types.Int, Fvalue: int64(5)}
	}
	thObj.ThMutex.Lock()
	thObj.FieldTable["name"] = object.Field{Ftype: types.JavaByteArray, Fvalue: object.StringObjectFromGoString(name)}
	thObj.FieldTable["daemon"] = object.Field{Ftype: types.Int, Fvalue: types.JavaBoolFalse}
	if runnable != nil {
		runClassName := object.GoStringFromStringPoolIndex(runnable.KlassName)
		runnable.ThMutex.Lock()
		runnable.FieldTable["clName"] = object.Field{Ftype: types.JavaByteArray, Fvalue: object.JavaByteArrayFromGoString(runClassName)}
		runnable.FieldTable["methName"] = object.Field{Ftype: types.JavaByteArray, Fvalue: object.JavaByteArrayFromGoString("run")}
		runnable.FieldTable["methType"] = object.Field{Ftype: types.JavaByteArray, Fvalue: object.JavaByteArrayFromGoString("()V")}
		runnable.ThMutex.Unlock()
		thObj.FieldTable["target"] = object.Field{Ftype: types.Ref, Fvalue: runnable}
	}
	thObj.ThMutex.Unlock()
	return thObj
}
