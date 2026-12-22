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
	"runtime"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"
)

const fjpMaxParallelism = 32767

var (
	fjpNextPoolID    atomic.Int64
	fjpSyntheticTID  atomic.Int64
	fjpCommonMu      sync.Mutex
	fjpCommonPoolObj *object.Object
	fjpCommonState   *forkJoinPoolState

	fjpThreadMapMu  sync.RWMutex
	fjpThreadToPool = map[int]*forkJoinPoolState{}
)

func init() {
	fjpSyntheticTID.Store(100000)
}

type forkJoinPoolState struct {
	mu            sync.Mutex
	cond          *sync.Cond
	poolObj       *object.Object
	poolID        int64
	parallelism   int32
	asyncMode     bool
	isCommon      bool
	shutdown      bool
	terminated    bool
	queue         []*object.Object
	activeWorkers int32
	poolSize      int32
	workerSeq     int64
	stealCount    int64
	factory       *object.Object
	handler       *object.Object
}

func newForkJoinPoolState(poolObj *object.Object, parallelism int32, asyncMode, isCommon bool, factory, handler *object.Object) *forkJoinPoolState {
	if parallelism < 1 {
		parallelism = 1
	}
	if parallelism > fjpMaxParallelism {
		parallelism = fjpMaxParallelism
	}
	st := &forkJoinPoolState{
		poolObj:     poolObj,
		poolID:      fjpNextPoolID.Add(1),
		parallelism: parallelism,
		asyncMode:   asyncMode,
		isCommon:    isCommon,
		factory:     factory,
		handler:     handler,
	}
	st.cond = sync.NewCond(&st.mu)
	return st
}

func lookupPoolForThread(threadID int) *forkJoinPoolState {
	fjpThreadMapMu.RLock()
	p := fjpThreadToPool[threadID]
	fjpThreadMapMu.RUnlock()
	return p
}

func registerThreadPool(threadID int, pool *forkJoinPoolState) {
	fjpThreadMapMu.Lock()
	fjpThreadToPool[threadID] = pool
	fjpThreadMapMu.Unlock()
}

func unregisterThreadPool(threadID int) {
	fjpThreadMapMu.Lock()
	delete(fjpThreadToPool, threadID)
	fjpThreadMapMu.Unlock()
}

func defaultCommonPoolParallelism() int32 {
	p := runtime.NumCPU() - 1
	if p < 1 {
		p = 1
	}
	if p > fjpMaxParallelism {
		p = fjpMaxParallelism
	}
	return int32(p)
}

func getOrInitCommonPool() (*object.Object, *forkJoinPoolState) {
	fjpCommonMu.Lock()
	defer fjpCommonMu.Unlock()
	if fjpCommonPoolObj == nil || fjpCommonState == nil {
		poolObj := object.MakeEmptyObjectWithClassName(&forkJoinPoolClassName)
		st := newForkJoinPoolState(poolObj, defaultCommonPoolParallelism(), false, true, object.Null, object.Null)
		poolObj.FieldTable["fjpState"] = object.Field{Ftype: types.Ref, Fvalue: st}
		fjpCommonPoolObj = poolObj
		fjpCommonState = st
	}
	return fjpCommonPoolObj, fjpCommonState
}

func getOrInitCommonPoolState() *forkJoinPoolState {
	_, st := getOrInitCommonPool()
	return st
}

func getForkJoinPoolState(self *object.Object) (*forkJoinPoolState, interface{}) {
	if self == nil || object.IsNull(self) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool: pool is null")
	}
	self.ThMutex.RLock()
	field, exists := self.FieldTable["fjpState"]
	self.ThMutex.RUnlock()
	if !exists {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool: pool not initialized")
	}
	st, ok := field.Fvalue.(*forkJoinPoolState)
	if !ok || st == nil {
		return nil, ghelpers.GetGErrBlk(excNames.VirtualMachineError, "ForkJoinPool: invalid pool storage")
	}
	return st, nil
}

func (p *forkJoinPoolState) enqueueTask(task *object.Object) interface{} {
	p.mu.Lock()
	if p.shutdown {
		p.mu.Unlock()
		return ghelpers.GetGErrBlk(excNames.RejectedExecutionException, "ForkJoinPool is shut down")
	}
	p.queue = append(p.queue, task)
	// Spawn a new worker goroutine lazily if needed and below parallelism limit.
	needWorkers := p.activeWorkers + int32(len(p.queue))
	if p.poolSize < p.parallelism && p.poolSize < needWorkers {
		p.poolSize++
		p.workerSeq++
		workerNum := p.workerSeq
		go p.runWorker(workerNum)
	}
	p.cond.Signal()
	p.mu.Unlock()
	return nil
}

func (p *forkJoinPoolState) popTaskLocked() *object.Object {
	n := len(p.queue)
	if n == 0 {
		return nil
	}
	var task *object.Object
	if p.asyncMode {
		// FIFO
		task = p.queue[0]
		copy(p.queue[0:], p.queue[1:])
		p.queue[n-1] = nil
		p.queue = p.queue[:n-1]
	} else {
		// LIFO
		task = p.queue[n-1]
		p.queue[n-1] = nil
		p.queue = p.queue[:n-1]
	}
	return task
}

func (p *forkJoinPoolState) tryPopTask() *object.Object {
	p.mu.Lock()
	task := p.popTaskLocked()
	p.mu.Unlock()
	return task
}

func (p *forkJoinPoolState) peekTask() *object.Object {
	p.mu.Lock()
	defer p.mu.Unlock()
	n := len(p.queue)
	if n == 0 {
		return nil
	}
	if p.asyncMode {
		return p.queue[0]
	}
	return p.queue[n-1]
}

func (p *forkJoinPoolState) removeTask(target *object.Object) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i := len(p.queue) - 1; i >= 0; i-- {
		if p.queue[i] == target {
			copy(p.queue[i:], p.queue[i+1:])
			p.queue[len(p.queue)-1] = nil
			p.queue = p.queue[:len(p.queue)-1]
			return true
		}
	}
	return false
}

func (p *forkJoinPoolState) queuedTaskCount() int64 {
	p.mu.Lock()
	n := int64(len(p.queue))
	p.mu.Unlock()
	return n
}

func (p *forkJoinPoolState) notifyWaiters() {
	p.mu.Lock()
	p.cond.Broadcast()
	p.mu.Unlock()
}

func createWorkerThreadAndFrameStack(poolID, workerNum int64) (*object.Object, int, *list.List) {
	workerName := fmt.Sprintf("ForkJoinPool-%d-worker-%d", poolID, workerNum)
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
		thObj.FieldTable["daemon"] = object.Field{Ftype: types.Int, Fvalue: types.JavaBoolTrue}
		thObj.ThMutex.Unlock()
		_, _ = javaLang.SetThreadState(thObj, javaLang.RUNNABLE)
		javaLang.RegisterThread(thObj)
	} else {
		tid = int(fjpSyntheticTID.Add(1))
	}

	fs := frames.CreateFrameStack()
	baseFrame := frames.CreateFrame(4)
	baseFrame.Thread = tid
	baseFrame.ClName = forkJoinPoolClassName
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

func (p *forkJoinPoolState) runWorker(workerNum int64) {
	thObj, tid, fs := createWorkerThreadAndFrameStack(p.poolID, workerNum)
	exitedIdle := false

	registerThreadPool(tid, p)
	defer func() {
		unregisterThreadPool(tid)
		if thObj != nil {
			_, _ = javaLang.SetThreadState(thObj, javaLang.TERMINATED)
		}
		p.mu.Lock()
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
			if p.isCommon {
				// Allow commonPool daemon workers to exit cleanly when idle so they don't leak.
				idleTimer := time.AfterFunc(2*time.Second, func() {
					p.mu.Lock()
					p.cond.Broadcast()
					p.mu.Unlock()
				})
				startWait := time.Now()
				p.cond.Wait()
				idleTimer.Stop()
				if len(p.queue) == 0 && !p.shutdown && time.Since(startWait) >= 1800*time.Millisecond {
					p.poolSize--
					exitedIdle = true
					p.cond.Broadcast()
					p.mu.Unlock()
					return
				}
			} else {
				p.cond.Wait()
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
		p.stealCount++
		p.mu.Unlock()

		executeForkJoinTask(fs, task)

		p.mu.Lock()
		p.activeWorkers--
		p.cond.Broadcast()
		p.mu.Unlock()
	}
}

// Load_Util_Concurrent_ForkJoinPool registers all java.util.concurrent.ForkJoinPool
// and java.util.concurrent.AbstractExecutorService methods.
func Load_Util_Concurrent_ForkJoinPool() {
	ghelpers.MethodSignatures["java/util/concurrent/AbstractExecutorService.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/util/concurrent/AbstractExecutorService.<init>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.JustReturn}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.<init>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinPoolInitDefault}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.<init>(I)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: forkJoinPoolInitParallelism}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.<init>(ILjava/util/concurrent/ForkJoinPool$ForkJoinWorkerThreadFactory;Ljava/lang/Thread$UncaughtExceptionHandler;Z)V"] =
		ghelpers.GMeth{ParamSlots: 4, GFunction: forkJoinPoolInitFourArgs}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.<init>(ILjava/util/concurrent/ForkJoinPool$ForkJoinWorkerThreadFactory;Ljava/lang/Thread$UncaughtExceptionHandler;ZIIILjava/util/function/Predicate;JLjava/util/concurrent/TimeUnit;)V"] =
		ghelpers.GMeth{ParamSlots: 10, GFunction: forkJoinPoolInitTenArgs}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.commonPool()Ljava/util/concurrent/ForkJoinPool;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinPoolCommonPool}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.getCommonPoolParallelism()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinPoolGetCommonPoolParallelism}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.invoke(Ljava/util/concurrent/ForkJoinTask;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: forkJoinPoolInvoke}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.execute(Ljava/util/concurrent/ForkJoinTask;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: forkJoinPoolExecuteTask}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.execute(Ljava/lang/Runnable;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: forkJoinPoolExecuteRunnable}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.submit(Ljava/util/concurrent/ForkJoinTask;)Ljava/util/concurrent/ForkJoinTask;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: forkJoinPoolSubmitTask}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.submit(Ljava/lang/Runnable;)Ljava/util/concurrent/ForkJoinTask;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: forkJoinPoolSubmitRunnable}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.submit(Ljava/lang/Runnable;Ljava/lang/Object;)Ljava/util/concurrent/ForkJoinTask;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: forkJoinPoolSubmitRunnableResult}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.submit(Ljava/util/concurrent/Callable;)Ljava/util/concurrent/ForkJoinTask;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: forkJoinPoolSubmitCallable}

	// Bridge methods for ExecutorService.submit(...) returning Future.
	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.submit(Ljava/lang/Runnable;)Ljava/util/concurrent/Future;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: forkJoinPoolSubmitRunnable}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.submit(Ljava/lang/Runnable;Ljava/lang/Object;)Ljava/util/concurrent/Future;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: forkJoinPoolSubmitRunnableResult}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.submit(Ljava/util/concurrent/Callable;)Ljava/util/concurrent/Future;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: forkJoinPoolSubmitCallable}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.externalSubmit(Ljava/util/concurrent/ForkJoinTask;)Ljava/util/concurrent/ForkJoinTask;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: forkJoinPoolSubmitTask}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.lazySubmit(Ljava/util/concurrent/ForkJoinTask;)Ljava/util/concurrent/ForkJoinTask;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: forkJoinPoolSubmitTask}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.invokeAll(Ljava/util/Collection;)Ljava/util/List;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: forkJoinPoolInvokeAll}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.invokeAll(Ljava/util/Collection;JLjava/util/concurrent/TimeUnit;)Ljava/util/List;"] =
		ghelpers.GMeth{ParamSlots: 3, NeedsContext: true, GFunction: forkJoinPoolInvokeAllTimeout}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.invokeAny(Ljava/util/Collection;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: forkJoinPoolInvokeAny}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.invokeAny(Ljava/util/Collection;JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 3, NeedsContext: true, GFunction: forkJoinPoolInvokeAnyTimeout}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.getParallelism()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinPoolGetParallelism}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.setParallelism(I)I"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: forkJoinPoolSetParallelism}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.getPoolSize()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinPoolGetPoolSize}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.getAsyncMode()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinPoolGetAsyncMode}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.getRunningThreadCount()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinPoolGetRunningThreadCount}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.getActiveThreadCount()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinPoolGetActiveThreadCount}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.isQuiescent()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinPoolIsQuiescent}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.getStealCount()J"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinPoolGetStealCount}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.getQueuedTaskCount()J"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinPoolGetQueuedTaskCount}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.getQueuedSubmissionCount()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinPoolGetQueuedSubmissionCount}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.hasQueuedSubmissions()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinPoolHasQueuedSubmissions}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.getFactory()Ljava/util/concurrent/ForkJoinPool$ForkJoinWorkerThreadFactory;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinPoolGetFactory}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.getUncaughtExceptionHandler()Ljava/lang/Thread$UncaughtExceptionHandler;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinPoolGetUncaughtExceptionHandler}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.pollSubmission()Ljava/util/concurrent/ForkJoinTask;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinPoolPollSubmission}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.drainTasksTo(Ljava/util/Collection;)I"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: forkJoinPoolDrainTasksTo}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.shutdown()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinPoolShutdown}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.shutdownNow()Ljava/util/List;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinPoolShutdownNow}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.isShutdown()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinPoolIsShutdown}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.isTerminating()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinPoolIsTerminating}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.isTerminated()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinPoolIsTerminated}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.awaitTermination(JLjava/util/concurrent/TimeUnit;)Z"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: forkJoinPoolAwaitTermination}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.awaitQuiescence(JLjava/util/concurrent/TimeUnit;)Z"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: forkJoinPoolAwaitQuiescence}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.close()V"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: forkJoinPoolClose}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: forkJoinPoolToString}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.managedBlock(Ljava/util/concurrent/ForkJoinPool$ManagedBlocker;)V"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: forkJoinPoolManagedBlock}

	ghelpers.MethodSignatures["java/util/concurrent/ForkJoinPool.runWorker()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.JustReturn}
}

func forkJoinPoolInitDefault(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.<init>: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.<init>: null self")
	}
	p := int32(runtime.NumCPU())
	if p < 1 {
		p = 1
	}
	if p > fjpMaxParallelism {
		p = fjpMaxParallelism
	}
	st := newForkJoinPoolState(self, p, false, false, object.Null, object.Null)
	self.ThMutex.Lock()
	self.FieldTable["fjpState"] = object.Field{Ftype: types.Ref, Fvalue: st}
	self.ThMutex.Unlock()
	return nil
}

func forkJoinPoolInitParallelism(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.<init>: missing parallelism")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.<init>: null self")
	}
	rawP, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.<init>: invalid parallelism")
	}
	p := int32(rawP)
	if p <= 0 || p > fjpMaxParallelism {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("ForkJoinPool.<init>: parallelism out of range: %d", p))
	}
	st := newForkJoinPoolState(self, p, false, false, object.Null, object.Null)
	self.ThMutex.Lock()
	self.FieldTable["fjpState"] = object.Field{Ftype: types.Ref, Fvalue: st}
	self.ThMutex.Unlock()
	return nil
}

func forkJoinPoolInitFourArgs(params []interface{}) interface{} {
	if len(params) < 5 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.<init>: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.<init>: null self")
	}
	rawP, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.<init>: invalid parallelism")
	}
	p := int32(rawP)
	if p <= 0 || p > fjpMaxParallelism {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("ForkJoinPool.<init>: parallelism out of range: %d", p))
	}
	factory, _ := params[2].(*object.Object)
	if factory == nil {
		factory = object.Null
	}
	handler, _ := params[3].(*object.Object)
	if handler == nil {
		handler = object.Null
	}
	asyncVal, _ := ghelpers.GetInt64Val(params[4])
	st := newForkJoinPoolState(self, p, asyncVal != types.JavaBoolFalse, false, factory, handler)
	self.ThMutex.Lock()
	self.FieldTable["fjpState"] = object.Field{Ftype: types.Ref, Fvalue: st}
	self.ThMutex.Unlock()
	return nil
}

func forkJoinPoolInitTenArgs(params []interface{}) interface{} {
	if len(params) < 11 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.<init>: insufficient arguments")
	}
	// Validate keepAliveTime and TimeUnit if provided.
	keepAlive, ok := ghelpers.GetInt64Val(params[9])
	if !ok || keepAlive <= 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.<init>: keepAliveTime <= 0")
	}
	if _, _, gerr := parseTimeUnit(params[10]); gerr != nil {
		return gerr
	}
	return forkJoinPoolInitFourArgs(params[:5])
}

func forkJoinPoolCommonPool(_ []interface{}) interface{} {
	poolObj, _ := getOrInitCommonPool()
	return poolObj
}

func forkJoinPoolGetCommonPoolParallelism(_ []interface{}) interface{} {
	st := getOrInitCommonPoolState()
	st.mu.Lock()
	p := st.parallelism
	st.mu.Unlock()
	return int64(p)
}

func forkJoinPoolInvoke(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.invoke: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.invoke: null self")
	}
	taskObj, ok := args[1].(*object.Object)
	if !ok || object.IsNull(taskObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.invoke: null task")
	}
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	taskState, err := getOrInitForkJoinTaskState(taskObj)
	if err != nil {
		return err
	}

	taskState.mu.Lock()
	taskState.pool = pool
	taskState.mu.Unlock()

	if gerr := pool.enqueueTask(taskObj); gerr != nil {
		return gerr
	}

	awaitTaskCompletion(fs, taskObj, taskState)
	return fjtReturnResultOrError(taskState, false)
}

func forkJoinPoolExecuteTask(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.execute: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.execute: null self")
	}
	taskObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(taskObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.execute: null task")
	}
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	taskState, err := getOrInitForkJoinTaskState(taskObj)
	if err != nil {
		return err
	}
	taskState.mu.Lock()
	taskState.pool = pool
	taskState.mu.Unlock()
	return pool.enqueueTask(taskObj)
}

func forkJoinPoolExecuteRunnable(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.execute: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.execute: null self")
	}
	runnable, ok := params[1].(*object.Object)
	if !ok || object.IsNull(runnable) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.execute: null runnable")
	}
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	taskObj := makeAdaptedRunnableTask(runnable, object.Null)
	taskState, _ := getOrInitForkJoinTaskState(taskObj)
	taskState.mu.Lock()
	taskState.pool = pool
	taskState.mu.Unlock()
	return pool.enqueueTask(taskObj)
}

func forkJoinPoolSubmitTask(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.submit: insufficient arguments")
	}
	if err := forkJoinPoolExecuteTask(params); err != nil {
		return err
	}
	return params[1]
}

func forkJoinPoolSubmitRunnable(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.submit: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.submit: null self")
	}
	runnable, ok := params[1].(*object.Object)
	if !ok || object.IsNull(runnable) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.submit: null runnable")
	}
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	taskObj := makeAdaptedRunnableTask(runnable, object.Null)
	taskState, _ := getOrInitForkJoinTaskState(taskObj)
	taskState.mu.Lock()
	taskState.pool = pool
	taskState.mu.Unlock()
	if gerr := pool.enqueueTask(taskObj); gerr != nil {
		return gerr
	}
	return taskObj
}

func forkJoinPoolSubmitRunnableResult(params []interface{}) interface{} {
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.submit: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.submit: null self")
	}
	runnable, ok := params[1].(*object.Object)
	if !ok || object.IsNull(runnable) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.submit: null runnable")
	}
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	taskObj := makeAdaptedRunnableTask(runnable, params[2])
	taskState, _ := getOrInitForkJoinTaskState(taskObj)
	taskState.mu.Lock()
	taskState.pool = pool
	taskState.mu.Unlock()
	if gerr := pool.enqueueTask(taskObj); gerr != nil {
		return gerr
	}
	return taskObj
}

func forkJoinPoolSubmitCallable(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.submit: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.submit: null self")
	}
	callable, ok := params[1].(*object.Object)
	if !ok || object.IsNull(callable) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.submit: null callable")
	}
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	taskObj := makeAdaptedCallableTask(callable)
	taskState, _ := getOrInitForkJoinTaskState(taskObj)
	taskState.mu.Lock()
	taskState.pool = pool
	taskState.mu.Unlock()
	if gerr := pool.enqueueTask(taskObj); gerr != nil {
		return gerr
	}
	return taskObj
}

func forkJoinPoolInvokeAll(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.invokeAll: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.invokeAll: null self")
	}
	collObj, ok := args[1].(*object.Object)
	if !ok || object.IsNull(collObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.invokeAll: null tasks collection")
	}
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	elements, elemErr := extractCollectionElements(collObj)
	if elemErr != nil {
		return elemErr
	}

	futures := make([]interface{}, 0, len(elements))
	for _, el := range elements {
		cObj, ok := el.(*object.Object)
		if !ok || object.IsNull(cObj) {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.invokeAll: null callable")
		}
		taskObj := makeAdaptedCallableTask(cObj)
		taskState, _ := getOrInitForkJoinTaskState(taskObj)
		taskState.mu.Lock()
		taskState.pool = pool
		taskState.mu.Unlock()
		if enqErr := pool.enqueueTask(taskObj); enqErr != nil {
			return enqErr
		}
		futures = append(futures, taskObj)
	}

	for _, f := range futures {
		taskObj := f.(*object.Object)
		taskState, _ := getOrInitForkJoinTaskState(taskObj)
		awaitTaskCompletion(fs, taskObj, taskState)
	}

	listObj := object.MakeEmptyObjectWithClassName(&classNameArrayList)
	listObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: futures}
	return listObj
}

func forkJoinPoolInvokeAllTimeout(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.invokeAll: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.invokeAll: null self")
	}
	collObj, ok := args[1].(*object.Object)
	if !ok || object.IsNull(collObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.invokeAll: null tasks collection")
	}
	timeout, ok := ghelpers.GetInt64Val(args[2])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.invokeAll: invalid timeout")
	}
	unitName, _, gerr := parseTimeUnit(args[3])
	if gerr != nil {
		return gerr
	}
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	elements, elemErr := extractCollectionElements(collObj)
	if elemErr != nil {
		return elemErr
	}
	currentThread := extractCurrentThread(fs)
	if isThreadInterrupted(currentThread) {
		clearThreadInterrupted(currentThread)
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "ForkJoinPool.invokeAll: thread interrupted")
	}

	nanos := ConvertTimeUnit(timeout, unitName, NANOSECONDS)
	deadline := time.Now().Add(time.Duration(nanos))

	futures := make([]interface{}, 0, len(elements))
	for _, el := range elements {
		cObj, ok := el.(*object.Object)
		if !ok || object.IsNull(cObj) {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.invokeAll: null callable")
		}
		taskObj := makeAdaptedCallableTask(cObj)
		taskState, _ := getOrInitForkJoinTaskState(taskObj)
		taskState.mu.Lock()
		taskState.pool = pool
		taskState.mu.Unlock()
		if enqErr := pool.enqueueTask(taskObj); enqErr != nil {
			return enqErr
		}
		futures = append(futures, taskObj)
	}

	for _, f := range futures {
		taskObj := f.(*object.Object)
		taskState, _ := getOrInitForkJoinTaskState(taskObj)
		rem := time.Until(deadline)
		if rem <= 0 {
			forkJoinTaskCancel([]interface{}{taskObj, types.JavaBoolTrue})
			continue
		}
		done, interrupted := awaitTaskWithTimeout(fs, taskObj, taskState, int64(rem), NANOSECONDS, currentThread, true)
		if interrupted {
			for _, f2 := range futures {
				forkJoinTaskCancel([]interface{}{f2, types.JavaBoolTrue})
			}
			return ghelpers.GetGErrBlk(excNames.InterruptedException, "ForkJoinPool.invokeAll: interrupted")
		}
		if !done {
			forkJoinTaskCancel([]interface{}{taskObj, types.JavaBoolTrue})
		}
	}

	listObj := object.MakeEmptyObjectWithClassName(&classNameArrayList)
	listObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: futures}
	return listObj
}

func forkJoinPoolInvokeAnyCommon(fs *list.List, pool *forkJoinPoolState, collObj *object.Object, timed bool, timeout int64, unitObj interface{}) interface{} {
	if collObj == nil || object.IsNull(collObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.invokeAny: null tasks collection")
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
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.invokeAny: empty tasks collection")
	}

	callables := make([]*object.Object, len(elements))
	for i, el := range elements {
		cObj, ok := el.(*object.Object)
		if !ok || object.IsNull(cObj) {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.invokeAny: null callable")
		}
		callables[i] = cObj
	}

	currentThread := extractCurrentThread(fs)
	if isThreadInterrupted(currentThread) {
		clearThreadInterrupted(currentThread)
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "ForkJoinPool.invokeAny: thread interrupted")
	}

	tasks := make([]*object.Object, 0, len(callables))
	states := make([]*forkJoinTaskState, 0, len(callables))
	for _, cObj := range callables {
		taskObj := makeAdaptedCallableTask(cObj)
		taskState, _ := getOrInitForkJoinTaskState(taskObj)
		taskState.mu.Lock()
		taskState.pool = pool
		taskState.mu.Unlock()
		if enqErr := pool.enqueueTask(taskObj); enqErr != nil {
			for _, t := range tasks {
				forkJoinTaskCancel([]interface{}{t, types.JavaBoolTrue})
			}
			return enqErr
		}
		tasks = append(tasks, taskObj)
		states = append(states, taskState)
	}

	cancelAll := func() {
		for _, t := range tasks {
			forkJoinTaskCancel([]interface{}{t, types.JavaBoolTrue})
		}
	}

	for {
		allDone := true
		for _, st := range states {
			st.mu.Lock()
			status := st.status
			res := st.result
			st.mu.Unlock()
			if status == fjtStatusNormal {
				cancelAll()
				if res == nil {
					return object.Null
				}
				return res
			}
			if status < fjtStatusNormal {
				allDone = false
			}
		}
		if allDone {
			return ghelpers.GetGErrBlk(excNames.ExecutionException, "ForkJoinPool.invokeAny: no task completed successfully")
		}
		if isThreadInterrupted(currentThread) {
			clearThreadInterrupted(currentThread)
			cancelAll()
			return ghelpers.GetGErrBlk(excNames.InterruptedException, "ForkJoinPool.invokeAny: thread interrupted")
		}
		if timed && time.Until(deadline) <= 0 {
			cancelAll()
			return ghelpers.GetGErrBlk(excNames.TimeoutException, "ForkJoinPool.invokeAny: timed out")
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

func forkJoinPoolInvokeAny(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.invokeAny: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.invokeAny: null self")
	}
	collObj, ok := args[1].(*object.Object)
	if !ok || object.IsNull(collObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.invokeAny: null tasks collection")
	}
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	return forkJoinPoolInvokeAnyCommon(fs, pool, collObj, false, 0, nil)
}

func forkJoinPoolInvokeAnyTimeout(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.invokeAny: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.invokeAny: null self")
	}
	collObj, ok := args[1].(*object.Object)
	if !ok || object.IsNull(collObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.invokeAny: null tasks collection")
	}
	timeout, ok := ghelpers.GetInt64Val(args[2])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.invokeAny: invalid timeout")
	}
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	return forkJoinPoolInvokeAnyCommon(fs, pool, collObj, true, timeout, args[3])
}

func forkJoinPoolGetParallelism(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.getParallelism: null self")
	}
	self, _ := params[0].(*object.Object)
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	pool.mu.Lock()
	p := pool.parallelism
	pool.mu.Unlock()
	return int64(p)
}

func forkJoinPoolSetParallelism(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.setParallelism: insufficient arguments")
	}
	self, _ := params[0].(*object.Object)
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	rawP, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.setParallelism: invalid parallelism")
	}
	p := int32(rawP)
	if p <= 0 || p > fjpMaxParallelism {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("ForkJoinPool.setParallelism: out of range: %d", p))
	}
	pool.mu.Lock()
	old := pool.parallelism
	pool.parallelism = p
	pool.mu.Unlock()
	return int64(old)
}

func forkJoinPoolGetPoolSize(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.getPoolSize: null self")
	}
	self, _ := params[0].(*object.Object)
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	pool.mu.Lock()
	n := pool.poolSize
	pool.mu.Unlock()
	return int64(n)
}

func forkJoinPoolGetAsyncMode(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.getAsyncMode: null self")
	}
	self, _ := params[0].(*object.Object)
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	pool.mu.Lock()
	async := pool.asyncMode
	pool.mu.Unlock()
	if async {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func forkJoinPoolGetRunningThreadCount(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.getRunningThreadCount: null self")
	}
	self, _ := params[0].(*object.Object)
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	pool.mu.Lock()
	n := pool.activeWorkers
	pool.mu.Unlock()
	return int64(n)
}

func forkJoinPoolGetActiveThreadCount(params []interface{}) interface{} {
	return forkJoinPoolGetRunningThreadCount(params)
}

func forkJoinPoolIsQuiescent(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.isQuiescent: null self")
	}
	self, _ := params[0].(*object.Object)
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	pool.mu.Lock()
	q := pool.activeWorkers == 0 && len(pool.queue) == 0
	pool.mu.Unlock()
	if q {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func forkJoinPoolGetStealCount(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.getStealCount: null self")
	}
	self, _ := params[0].(*object.Object)
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	pool.mu.Lock()
	s := pool.stealCount
	pool.mu.Unlock()
	return s
}

func forkJoinPoolGetQueuedTaskCount(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.getQueuedTaskCount: null self")
	}
	self, _ := params[0].(*object.Object)
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	return pool.queuedTaskCount()
}

func forkJoinPoolGetQueuedSubmissionCount(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.getQueuedSubmissionCount: null self")
	}
	self, _ := params[0].(*object.Object)
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	return int64(int32(pool.queuedTaskCount()))
}

func forkJoinPoolHasQueuedSubmissions(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.hasQueuedSubmissions: null self")
	}
	self, _ := params[0].(*object.Object)
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	if pool.queuedTaskCount() > 0 {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func forkJoinPoolGetFactory(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.getFactory: null self")
	}
	self, _ := params[0].(*object.Object)
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	pool.mu.Lock()
	f := pool.factory
	pool.mu.Unlock()
	if f == nil {
		return object.Null
	}
	return f
}

func forkJoinPoolGetUncaughtExceptionHandler(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.getUncaughtExceptionHandler: null self")
	}
	self, _ := params[0].(*object.Object)
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	pool.mu.Lock()
	h := pool.handler
	pool.mu.Unlock()
	if h == nil {
		return object.Null
	}
	return h
}

func forkJoinPoolPollSubmission(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.pollSubmission: null self")
	}
	self, _ := params[0].(*object.Object)
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	if task := pool.tryPopTask(); task != nil {
		return task
	}
	return object.Null
}

func forkJoinPoolDrainTasksTo(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.drainTasksTo: insufficient arguments")
	}
	self, _ := params[0].(*object.Object)
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	collObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(collObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.drainTasksTo: null collection")
	}

	pool.mu.Lock()
	drained := make([]*object.Object, len(pool.queue))
	copy(drained, pool.queue)
	pool.queue = nil
	pool.mu.Unlock()

	if len(drained) > 0 {
		collObj.ThMutex.Lock()
		if fld, exists := collObj.FieldTable["value"]; exists {
			if slice, ok := fld.Fvalue.([]interface{}); ok {
				for _, t := range drained {
					slice = append(slice, t)
				}
				collObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: slice}
			}
		}
		collObj.ThMutex.Unlock()
	}

	return int64(int32(len(drained)))
}

func forkJoinPoolShutdown(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.shutdown: null self")
	}
	self, _ := params[0].(*object.Object)
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	// Per JDK spec, shutdown() has no effect on commonPool().
	if pool.isCommon {
		return nil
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

func forkJoinPoolShutdownNow(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.shutdownNow: null self")
	}
	self, _ := params[0].(*object.Object)
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	listObj := object.MakeEmptyObjectWithClassName(&classNameArrayList)
	if pool.isCommon {
		listObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: make([]interface{}, 0)}
		return listObj
	}
	pool.mu.Lock()
	pool.shutdown = true
	remaining := make([]interface{}, len(pool.queue))
	for i, t := range pool.queue {
		remaining[i] = t
	}
	pool.queue = nil
	if pool.poolSize == 0 {
		pool.terminated = true
	}
	pool.cond.Broadcast()
	pool.mu.Unlock()

	for _, t := range remaining {
		if tObj, ok := t.(*object.Object); ok {
			forkJoinTaskCancel([]interface{}{tObj, types.JavaBoolTrue})
		}
	}

	listObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: remaining}
	return listObj
}

func forkJoinPoolIsShutdown(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.isShutdown: null self")
	}
	self, _ := params[0].(*object.Object)
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	pool.mu.Lock()
	sd := pool.shutdown
	pool.mu.Unlock()
	if sd {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func forkJoinPoolIsTerminating(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.isTerminating: null self")
	}
	self, _ := params[0].(*object.Object)
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	pool.mu.Lock()
	term := pool.shutdown && !pool.terminated
	pool.mu.Unlock()
	if term {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func forkJoinPoolIsTerminated(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.isTerminated: null self")
	}
	self, _ := params[0].(*object.Object)
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	pool.mu.Lock()
	term := pool.terminated
	pool.mu.Unlock()
	if term {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func forkJoinPoolAwaitTermination(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.awaitTermination: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.awaitTermination: null self")
	}
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	timeout, ok := ghelpers.GetInt64Val(args[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.awaitTermination: invalid timeout")
	}
	unitName, _, gerr := parseTimeUnit(args[2])
	if gerr != nil {
		return gerr
	}
	currentThread := extractCurrentThread(fs)
	if isThreadInterrupted(currentThread) {
		clearThreadInterrupted(currentThread)
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "ForkJoinPool.awaitTermination: thread interrupted")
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
			return ghelpers.GetGErrBlk(excNames.InterruptedException, "ForkJoinPool.awaitTermination: thread interrupted")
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

func forkJoinPoolAwaitQuiescence(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.awaitQuiescence: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.awaitQuiescence: null self")
	}
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	timeout, ok := ghelpers.GetInt64Val(args[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ForkJoinPool.awaitQuiescence: invalid timeout")
	}
	unitName, _, gerr := parseTimeUnit(args[2])
	if gerr != nil {
		return gerr
	}

	if timeout <= 0 {
		pool.mu.Lock()
		q := pool.activeWorkers == 0 && len(pool.queue) == 0
		pool.mu.Unlock()
		if q {
			return types.JavaBoolTrue
		}
		return types.JavaBoolFalse
	}

	nanos := ConvertTimeUnit(timeout, unitName, NANOSECONDS)
	deadline := time.Now().Add(time.Duration(nanos))
	for {
		if fs != nil {
			if task := pool.tryPopTask(); task != nil {
				executeForkJoinTask(fs, task)
				continue
			}
		}
		pool.mu.Lock()
		q := pool.activeWorkers == 0 && len(pool.queue) == 0
		pool.mu.Unlock()
		if q {
			return types.JavaBoolTrue
		}
		rem := time.Until(deadline)
		if rem <= 0 {
			return types.JavaBoolFalse
		}
		sleepDur := rem
		if sleepDur > 5*time.Millisecond {
			sleepDur = 5 * time.Millisecond
		}
		time.Sleep(sleepDur)
	}
}

func forkJoinPoolClose(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.close: null self")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.close: null self")
	}
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	if pool.isCommon {
		return nil
	}
	forkJoinPoolShutdown([]interface{}{self})
	for {
		pool.mu.Lock()
		term := pool.terminated
		pool.mu.Unlock()
		if term {
			return nil
		}
		if fs != nil {
			if task := pool.tryPopTask(); task != nil {
				executeForkJoinTask(fs, task)
				continue
			}
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func forkJoinPoolToString(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.toString: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.toString: null self")
	}
	pool, err := getForkJoinPoolState(self)
	if err != nil {
		return err
	}
	pool.mu.Lock()
	stateStr := "Running"
	if pool.terminated {
		stateStr = "Terminated"
	} else if pool.shutdown {
		stateStr = "Shutting down"
	}
	p := pool.parallelism
	sz := pool.poolSize
	act := pool.activeWorkers
	q := len(pool.queue)
	steals := pool.stealCount
	pool.mu.Unlock()

	s := fmt.Sprintf("java.util.concurrent.ForkJoinPool@%x[%s, parallelism = %d, size = %d, active = %d, running = %d, steals = %d, tasks = %d, submissions = %d]",
		uintptr(unsafe.Pointer(self)), stateStr, p, sz, act, act, steals, q, q)
	return object.StringObjectFromGoString(s)
}

func forkJoinPoolManagedBlock(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.managedBlock: null blocker")
	}
	blocker, ok := args[0].(*object.Object)
	if !ok || object.IsNull(blocker) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ForkJoinPool.managedBlock: null blocker")
	}
	for {
		if res, ok := fjtInvokeUserJavaMethod(fs, blocker, "isReleasable", "()Z"); ok {
			if b, ok2 := ghelpers.GetInt64Val(res); ok2 && b != types.JavaBoolFalse {
				return nil
			}
		} else {
			return nil
		}
		if res, ok := fjtInvokeUserJavaMethod(fs, blocker, "block", "()Z"); ok {
			if b, ok2 := ghelpers.GetInt64Val(res); ok2 && b != types.JavaBoolFalse {
				return nil
			}
		} else {
			return nil
		}
	}
}
