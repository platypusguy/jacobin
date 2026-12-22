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

// Load_Util_Concurrent_ExecutorService registers java.util.concurrent.ExecutorService G-functions.
func Load_Util_Concurrent_ExecutorService() {
	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.awaitTermination(JLjava/util/concurrent/TimeUnit;)Z"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: executorServiceAwaitTermination}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.close()V"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: executorServiceClose}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.execute(Ljava/lang/Runnable;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: executorServiceExecute}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.invokeAll(Ljava/util/Collection;)Ljava/util/List;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: executorServiceInvokeAll}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.invokeAll(Ljava/util/Collection;JLjava/util/concurrent/TimeUnit;)Ljava/util/List;"] =
		ghelpers.GMeth{ParamSlots: 3, NeedsContext: true, GFunction: executorServiceInvokeAllTimeout}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.invokeAny(Ljava/util/Collection;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: executorServiceInvokeAny}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.invokeAny(Ljava/util/Collection;JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 3, NeedsContext: true, GFunction: executorServiceInvokeAnyTimeout}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.isShutdown()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorServiceIsShutdown}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.isTerminated()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorServiceIsTerminated}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.runWorker()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.JustReturn}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.shutdown()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorServiceShutdown}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.shutdownNow()Ljava/util/List;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorServiceShutdownNow}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.submit(Ljava/lang/Runnable;)Ljava/util/concurrent/Future;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: executorServiceSubmitRunnable}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.submit(Ljava/lang/Runnable;Ljava/lang/Object;)Ljava/util/concurrent/Future;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: executorServiceSubmitRunnableResult}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.submit(Ljava/util/concurrent/Callable;)Ljava/util/concurrent/Future;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: executorServiceSubmitCallable}

	ghelpers.MethodSignatures["java/util/concurrent/ExecutorService.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorServiceToString}
}

var executorServiceClassName = "java/util/concurrent/ExecutorService"

var (
	esNextPoolID   atomic.Int64
	esSyntheticTID atomic.Int64
)

func init() {
	esSyntheticTID.Store(200000)
}

const (
	esModeFixed         = 0
	esModeCached        = 1
	esModeThreadPerTask = 2
)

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
	delegateSES    *object.Object // optional ScheduledExecutorService delegate for unconfigurableExecutorService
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
	if pool.delegateSES != nil {
		return scheduledExecutorServiceExecute([]interface{}{pool.delegateSES, cmd})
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
	if pool.delegateSES != nil {
		return scheduledExecutorServiceSubmitRunnable([]interface{}{pool.delegateSES, task})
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
	if pool.delegateSES != nil {
		return scheduledExecutorServiceSubmitRunnableResult([]interface{}{pool.delegateSES, task, params[2]})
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
	if pool.delegateSES != nil {
		return scheduledExecutorServiceSubmitCallable([]interface{}{pool.delegateSES, task})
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
	if pool.delegateSES != nil {
		return scheduledExecutorServiceShutdown([]interface{}{pool.delegateSES})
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
	if pool.delegateSES != nil {
		return scheduledExecutorServiceShutdownNow([]interface{}{pool.delegateSES})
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
	if pool.delegateSES != nil {
		return scheduledExecutorServiceIsShutdown([]interface{}{pool.delegateSES})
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
	if pool.delegateSES != nil {
		return scheduledExecutorServiceIsTerminated([]interface{}{pool.delegateSES})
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
	if pool.delegateSES != nil {
		return scheduledExecutorServiceAwaitTermination([]interface{}{fs, pool.delegateSES, args[1], args[2]})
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
	if pool.delegateSES != nil {
		return scheduledExecutorServiceClose([]interface{}{fs, pool.delegateSES})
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
	if pool.delegateSES != nil {
		return scheduledExecutorServiceToString([]interface{}{pool.delegateSES})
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
	if pool.delegateSES != nil {
		return scheduledExecutorServiceInvokeAll([]interface{}{fs, pool.delegateSES, collObj})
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
	if pool.delegateSES != nil {
		return scheduledExecutorServiceInvokeAllTimeout([]interface{}{fs, pool.delegateSES, collObj, args[2], args[3]})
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
	if pool.delegateSES != nil {
		return scheduledExecutorServiceInvokeAny([]interface{}{fs, pool.delegateSES, collObj})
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
	if pool.delegateSES != nil {
		return scheduledExecutorServiceInvokeAnyTimeout([]interface{}{fs, pool.delegateSES, collObj, args[2], args[3]})
	}
	return executorServiceInvokeAnyCommon(fs, pool, collObj, true, timeout, args[3])
}
