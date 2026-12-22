/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaUtil

import (
	"container/heap"
	"container/list"
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/javaLang"
	"jacobin/src/object"
	"jacobin/src/types"
	"sync"
	"sync/atomic"
	"time"
)

var (
	scheduledExecutorServiceClassName = "java/util/concurrent/ScheduledExecutorService"
	scheduledFutureClassName          = "java/util/concurrent/ScheduledFuture"
	delayedClassName                  = "java/util/concurrent/Delayed"
)

const (
	sesTaskOneShot    = 0
	sesTaskFixedRate  = 1
	sesTaskFixedDelay = 2
)

type scheduledTaskState struct {
	mu           sync.Mutex
	futObj       *object.Object
	future       *executorFutureState
	pool         *scheduledExecutorServiceState
	seqNum       int64
	triggerTime  time.Time
	period       time.Duration
	scheduleKind int
	inHeap       bool
	heapIndex    int
}

type scheduledTaskHeap []*scheduledTaskState

func (h scheduledTaskHeap) Len() int { return len(h) }

func (h scheduledTaskHeap) Less(i, j int) bool {
	if !h[i].triggerTime.Equal(h[j].triggerTime) {
		return h[i].triggerTime.Before(h[j].triggerTime)
	}
	return h[i].seqNum < h[j].seqNum
}

func (h scheduledTaskHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].heapIndex = i
	h[j].heapIndex = j
}

func (h *scheduledTaskHeap) Push(x interface{}) {
	task := x.(*scheduledTaskState)
	task.heapIndex = len(*h)
	task.inHeap = true
	*h = append(*h, task)
}

func (h *scheduledTaskHeap) Pop() interface{} {
	old := *h
	n := len(old)
	task := old[n-1]
	old[n-1] = nil
	task.heapIndex = -1
	task.inHeap = false
	*h = old[:n-1]
	return task
}

type scheduledExecutorServiceState struct {
	mu             sync.Mutex
	cond           *sync.Cond
	poolID         int64
	corePoolSize   int32
	threadFactory  *object.Object
	shutdown       bool
	terminated     bool
	heap           scheduledTaskHeap
	poolSize       int32
	activeWorkers  int32
	idleWorkers    int32
	workerSeq      int64
	taskSeq        atomic.Int64
	completedTasks int64
	activeThreads  map[*object.Object]struct{}
	timer          *time.Timer
	timerGen       uint64
}

func newScheduledExecutorServiceState(corePoolSize int32, tf *object.Object) *scheduledExecutorServiceState {
	st := &scheduledExecutorServiceState{
		poolID:        esNextPoolID.Add(1),
		corePoolSize:  corePoolSize,
		threadFactory: tf,
		activeThreads: make(map[*object.Object]struct{}),
	}
	st.cond = sync.NewCond(&st.mu)
	return st
}

func makeScheduledExecutorServiceObject(corePoolSize int32, tf *object.Object) *object.Object {
	sesObj := object.MakeEmptyObjectWithClassName(&scheduledExecutorServiceClassName)
	st := newScheduledExecutorServiceState(corePoolSize, tf)
	sesObj.FieldTable["sesState"] = object.Field{Ftype: types.Ref, Fvalue: st}
	return sesObj
}

func getScheduledExecutorServiceState(self *object.Object) (*scheduledExecutorServiceState, interface{}) {
	if self == nil || object.IsNull(self) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService: object is null")
	}
	self.ThMutex.RLock()
	field, exists := self.FieldTable["sesState"]
	self.ThMutex.RUnlock()
	if !exists {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService: not initialized")
	}
	st, ok := field.Fvalue.(*scheduledExecutorServiceState)
	if !ok || st == nil {
		return nil, ghelpers.GetGErrBlk(excNames.VirtualMachineError, "ScheduledExecutorService: invalid state storage")
	}
	return st, nil
}

func makeScheduledFutureObject(kind int, target *object.Object, presetResult interface{}, pool *scheduledExecutorServiceState, triggerTime time.Time, period time.Duration, scheduleKind int) (*object.Object, *scheduledTaskState) {
	futObj := object.MakeEmptyObjectWithClassName(&scheduledFutureClassName)
	fSt := newExecutorFutureState(kind, target, presetResult, nil)
	sSt := &scheduledTaskState{
		futObj:       futObj,
		future:       fSt,
		pool:         pool,
		seqNum:       pool.taskSeq.Add(1),
		triggerTime:  triggerTime,
		period:       period,
		scheduleKind: scheduleKind,
		heapIndex:    -1,
	}
	futObj.FieldTable["esFutureState"] = object.Field{Ftype: types.Ref, Fvalue: fSt}
	futObj.FieldTable["sfState"] = object.Field{Ftype: types.Ref, Fvalue: sSt}
	return futObj, sSt
}

func getScheduledTaskState(self *object.Object) (*scheduledTaskState, interface{}) {
	if self == nil || object.IsNull(self) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledFuture: object is null")
	}
	self.ThMutex.RLock()
	field, exists := self.FieldTable["sfState"]
	self.ThMutex.RUnlock()
	if !exists {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledFuture: not initialized")
	}
	st, ok := field.Fvalue.(*scheduledTaskState)
	if !ok || st == nil {
		return nil, ghelpers.GetGErrBlk(excNames.VirtualMachineError, "ScheduledFuture: invalid state storage")
	}
	return st, nil
}

// Load_Util_Concurrent_ScheduledExecutorService registers java.util.concurrent.ScheduledExecutorService,
// ScheduledFuture, and Delayed G-functions.
func Load_Util_Concurrent_ScheduledExecutorService() {
	// java/util/concurrent/ScheduledExecutorService
	ghelpers.MethodSignatures["java/util/concurrent/ScheduledExecutorService.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledExecutorService.schedule(Ljava/lang/Runnable;JLjava/util/concurrent/TimeUnit;)Ljava/util/concurrent/ScheduledFuture;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: scheduledExecutorServiceScheduleRunnable}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledExecutorService.schedule(Ljava/util/concurrent/Callable;JLjava/util/concurrent/TimeUnit;)Ljava/util/concurrent/ScheduledFuture;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: scheduledExecutorServiceScheduleCallable}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledExecutorService.scheduleAtFixedRate(Ljava/lang/Runnable;JJLjava/util/concurrent/TimeUnit;)Ljava/util/concurrent/ScheduledFuture;"] =
		ghelpers.GMeth{ParamSlots: 4, GFunction: scheduledExecutorServiceScheduleAtFixedRate}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledExecutorService.scheduleWithFixedDelay(Ljava/lang/Runnable;JJLjava/util/concurrent/TimeUnit;)Ljava/util/concurrent/ScheduledFuture;"] =
		ghelpers.GMeth{ParamSlots: 4, GFunction: scheduledExecutorServiceScheduleWithFixedDelay}

	// Inherited Executor / ExecutorService / AutoCloseable / Object methods
	ghelpers.MethodSignatures["java/util/concurrent/ScheduledExecutorService.execute(Ljava/lang/Runnable;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: scheduledExecutorServiceExecute}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledExecutorService.shutdown()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: scheduledExecutorServiceShutdown}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledExecutorService.shutdownNow()Ljava/util/List;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: scheduledExecutorServiceShutdownNow}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledExecutorService.isShutdown()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: scheduledExecutorServiceIsShutdown}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledExecutorService.isTerminated()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: scheduledExecutorServiceIsTerminated}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledExecutorService.awaitTermination(JLjava/util/concurrent/TimeUnit;)Z"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: scheduledExecutorServiceAwaitTermination}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledExecutorService.submit(Ljava/util/concurrent/Callable;)Ljava/util/concurrent/Future;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: scheduledExecutorServiceSubmitCallable}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledExecutorService.submit(Ljava/lang/Runnable;Ljava/lang/Object;)Ljava/util/concurrent/Future;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: scheduledExecutorServiceSubmitRunnableResult}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledExecutorService.submit(Ljava/lang/Runnable;)Ljava/util/concurrent/Future;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: scheduledExecutorServiceSubmitRunnable}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledExecutorService.invokeAll(Ljava/util/Collection;)Ljava/util/List;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: scheduledExecutorServiceInvokeAll}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledExecutorService.invokeAll(Ljava/util/Collection;JLjava/util/concurrent/TimeUnit;)Ljava/util/List;"] =
		ghelpers.GMeth{ParamSlots: 3, NeedsContext: true, GFunction: scheduledExecutorServiceInvokeAllTimeout}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledExecutorService.invokeAny(Ljava/util/Collection;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: scheduledExecutorServiceInvokeAny}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledExecutorService.invokeAny(Ljava/util/Collection;JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 3, NeedsContext: true, GFunction: scheduledExecutorServiceInvokeAnyTimeout}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledExecutorService.close()V"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: scheduledExecutorServiceClose}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledExecutorService.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: scheduledExecutorServiceToString}

	// java/util/concurrent/Delayed
	ghelpers.MethodSignatures["java/util/concurrent/Delayed.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/util/concurrent/Delayed.getDelay(Ljava/util/concurrent/TimeUnit;)J"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: scheduledFutureGetDelay}

	ghelpers.MethodSignatures["java/util/concurrent/Delayed.compareTo(Ljava/lang/Object;)I"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: scheduledFutureCompareTo}

	ghelpers.MethodSignatures["java/util/concurrent/Delayed.compareTo(Ljava/util/concurrent/Delayed;)I"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: scheduledFutureCompareTo}

	// java/util/concurrent/ScheduledFuture
	ghelpers.MethodSignatures["java/util/concurrent/ScheduledFuture.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledFuture.getDelay(Ljava/util/concurrent/TimeUnit;)J"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: scheduledFutureGetDelay}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledFuture.compareTo(Ljava/lang/Object;)I"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: scheduledFutureCompareTo}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledFuture.compareTo(Ljava/util/concurrent/Delayed;)I"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: scheduledFutureCompareTo}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledFuture.cancel(Z)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: scheduledFutureCancel}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledFuture.isCancelled()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorFutureIsCancelled}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledFuture.isDone()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorFutureIsDone}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledFuture.get()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: executorFutureGet}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledFuture.get(JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: executorFutureGetTimeout}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledFuture.resultNow()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorFutureResultNow}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledFuture.exceptionNow()Ljava/lang/Throwable;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorFutureExceptionNow}

	ghelpers.MethodSignatures["java/util/concurrent/ScheduledFuture.state()Ljava/util/concurrent/Future$State;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorFutureStateMethod}
}

func (p *scheduledExecutorServiceState) effectiveMaxWorkers() int32 {
	if p.corePoolSize < 1 {
		return 1
	}
	return p.corePoolSize
}

func (p *scheduledExecutorServiceState) stopTimerLocked() {
	if p.timer != nil {
		p.timer.Stop()
		p.timer = nil
	}
	p.timerGen++
}

func (p *scheduledExecutorServiceState) rescheduleTimerLocked() {
	p.stopTimerLocked()
	if len(p.heap) == 0 {
		return
	}
	delay := time.Until(p.heap[0].triggerTime)
	if delay <= 0 {
		p.cond.Broadcast()
		return
	}
	gen := p.timerGen
	p.timer = time.AfterFunc(delay, func() {
		p.mu.Lock()
		if p.timerGen == gen {
			p.timer = nil
			p.cond.Broadcast()
		}
		p.mu.Unlock()
	})
}

func (p *scheduledExecutorServiceState) enqueueScheduledTask(task *scheduledTaskState) interface{} {
	p.mu.Lock()
	if p.shutdown {
		p.mu.Unlock()
		return ghelpers.GetGErrBlk(excNames.RejectedExecutionException, "ScheduledExecutorService is shut down")
	}

	heap.Push(&p.heap, task)
	maxW := p.effectiveMaxWorkers()
	needWorkers := p.activeWorkers + int32(len(p.heap))
	if p.poolSize < maxW && p.poolSize < needWorkers {
		p.poolSize++
		p.workerSeq++
		workerNum := p.workerSeq
		go p.runScheduledWorker(workerNum)
	}
	p.rescheduleTimerLocked()
	p.cond.Broadcast()
	p.mu.Unlock()
	return nil
}

func (p *scheduledExecutorServiceState) removeScheduledTask(task *scheduledTaskState) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !task.inHeap || task.heapIndex < 0 || task.heapIndex >= len(p.heap) {
		return false
	}
	heap.Remove(&p.heap, task.heapIndex)
	p.rescheduleTimerLocked()
	if p.shutdown && p.poolSize == 0 && len(p.heap) == 0 {
		p.terminated = true
	}
	p.cond.Broadcast()
	return true
}

func executePeriodicScheduledTask(fs *list.List, task *scheduledTaskState, workerThread *object.Object) (reschedule bool) {
	st := task.future
	st.mu.Lock()
	if st.status != esTaskStatusNew {
		st.mu.Unlock()
		return false
	}
	st.status = esTaskStatusRunning
	st.runnerThread = workerThread
	target := st.target
	st.mu.Unlock()

	panicked := false
	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				panicked = true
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
		if target != nil && !object.IsNull(target) {
			fjtInvokeUserJavaMethod(fs, target, "run", "()V")
		}
	}()

	if panicked {
		return false
	}

	st.mu.Lock()
	st.runnerThread = nil
	if st.status == esTaskStatusRunning {
		st.status = esTaskStatusNew
		st.mu.Unlock()
		return true
	}
	st.mu.Unlock()
	return false
}

func (p *scheduledExecutorServiceState) runScheduledWorker(workerNum int64) {
	thObj, _, fs := createExecutorWorkerThreadAndFrameStack(p.poolID, workerNum)

	defer func() {
		if thObj != nil {
			_, _ = javaLang.SetThreadState(thObj, javaLang.TERMINATED)
		}
		p.mu.Lock()
		if thObj != nil {
			delete(p.activeThreads, thObj)
		}
		p.poolSize--
		if p.poolSize == 0 && len(p.heap) == 0 {
			p.stopTimerLocked()
			if p.shutdown {
				p.terminated = true
			}
		}
		p.cond.Broadcast()
		p.mu.Unlock()
	}()

	for {
		p.mu.Lock()
		var task *scheduledTaskState
		for {
			if len(p.heap) == 0 {
				if p.shutdown {
					p.mu.Unlock()
					return
				}
				p.idleWorkers++
				p.cond.Wait()
				p.idleWorkers--
				continue
			}

			top := p.heap[0]
			if top.triggerTime.After(time.Now()) {
				p.rescheduleTimerLocked()
				p.idleWorkers++
				p.cond.Wait()
				p.idleWorkers--
				continue
			}

			task = heap.Pop(&p.heap).(*scheduledTaskState)
			p.rescheduleTimerLocked()
			break
		}

		p.activeWorkers++
		if thObj != nil {
			p.activeThreads[thObj] = struct{}{}
		}
		p.mu.Unlock()

		if task.scheduleKind == sesTaskOneShot {
			executeExecutorFuture(fs, task.futObj, thObj)
		} else {
			shouldReschedule := executePeriodicScheduledTask(fs, task, thObj)
			if shouldReschedule {
				p.mu.Lock()
				if !p.shutdown {
					task.mu.Lock()
					if task.scheduleKind == sesTaskFixedRate {
						task.triggerTime = task.triggerTime.Add(task.period)
					} else {
						task.triggerTime = time.Now().Add(task.period)
					}
					task.mu.Unlock()

					task.future.mu.Lock()
					stillNew := task.future.status == esTaskStatusNew
					task.future.mu.Unlock()

					if stillNew {
						heap.Push(&p.heap, task)
						p.rescheduleTimerLocked()
						p.cond.Broadcast()
					}
				} else {
					task.future.mu.Lock()
					if task.future.status < esTaskStatusNormal {
						task.future.status = esTaskStatusCancelled
						close(task.future.done)
					}
					task.future.mu.Unlock()
				}
				p.mu.Unlock()
			}
		}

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

func computeTriggerTime(delay int64, unitName string) time.Time {
	now := time.Now()
	if delay <= 0 {
		return now
	}
	nanos := ConvertTimeUnit(delay, unitName, NANOSECONDS)
	if nanos <= 0 {
		return now
	}
	return now.Add(time.Duration(nanos))
}

func scheduledExecutorServiceScheduleRunnable(params []interface{}) interface{} {
	if len(params) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.schedule: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.schedule: null self")
	}
	command, ok := params[1].(*object.Object)
	if !ok || object.IsNull(command) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.schedule: null command")
	}
	delay, ok := ghelpers.GetInt64Val(params[2])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.schedule: invalid delay")
	}
	unitName, _, gerr := parseTimeUnit(params[3])
	if gerr != nil {
		return gerr
	}
	pool, err := getScheduledExecutorServiceState(self)
	if err != nil {
		return err
	}

	triggerTime := computeTriggerTime(delay, unitName)
	futObj, task := makeScheduledFutureObject(esTaskKindRunnable, command, object.Null, pool, triggerTime, 0, sesTaskOneShot)
	if enqErr := pool.enqueueScheduledTask(task); enqErr != nil {
		return enqErr
	}
	return futObj
}

func scheduledExecutorServiceScheduleCallable(params []interface{}) interface{} {
	if len(params) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.schedule: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.schedule: null self")
	}
	callable, ok := params[1].(*object.Object)
	if !ok || object.IsNull(callable) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.schedule: null callable")
	}
	delay, ok := ghelpers.GetInt64Val(params[2])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.schedule: invalid delay")
	}
	unitName, _, gerr := parseTimeUnit(params[3])
	if gerr != nil {
		return gerr
	}
	pool, err := getScheduledExecutorServiceState(self)
	if err != nil {
		return err
	}

	triggerTime := computeTriggerTime(delay, unitName)
	futObj, task := makeScheduledFutureObject(esTaskKindCallable, callable, object.Null, pool, triggerTime, 0, sesTaskOneShot)
	if enqErr := pool.enqueueScheduledTask(task); enqErr != nil {
		return enqErr
	}
	return futObj
}

func scheduledExecutorServiceScheduleAtFixedRate(params []interface{}) interface{} {
	if len(params) < 5 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.scheduleAtFixedRate: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.scheduleAtFixedRate: null self")
	}
	command, ok := params[1].(*object.Object)
	if !ok || object.IsNull(command) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.scheduleAtFixedRate: null command")
	}
	initialDelay, ok := ghelpers.GetInt64Val(params[2])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.scheduleAtFixedRate: invalid initialDelay")
	}
	period, ok := ghelpers.GetInt64Val(params[3])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.scheduleAtFixedRate: invalid period")
	}
	unitName, _, gerr := parseTimeUnit(params[4])
	if gerr != nil {
		return gerr
	}
	if period <= 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.scheduleAtFixedRate: period must be > 0")
	}
	pool, err := getScheduledExecutorServiceState(self)
	if err != nil {
		return err
	}

	periodNanos := ConvertTimeUnit(period, unitName, NANOSECONDS)
	if periodNanos <= 0 {
		periodNanos = 1
	}
	triggerTime := computeTriggerTime(initialDelay, unitName)
	futObj, task := makeScheduledFutureObject(esTaskKindRunnable, command, object.Null, pool, triggerTime, time.Duration(periodNanos), sesTaskFixedRate)
	if enqErr := pool.enqueueScheduledTask(task); enqErr != nil {
		return enqErr
	}
	return futObj
}

func scheduledExecutorServiceScheduleWithFixedDelay(params []interface{}) interface{} {
	if len(params) < 5 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.scheduleWithFixedDelay: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.scheduleWithFixedDelay: null self")
	}
	command, ok := params[1].(*object.Object)
	if !ok || object.IsNull(command) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.scheduleWithFixedDelay: null command")
	}
	initialDelay, ok := ghelpers.GetInt64Val(params[2])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.scheduleWithFixedDelay: invalid initialDelay")
	}
	delay, ok := ghelpers.GetInt64Val(params[3])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.scheduleWithFixedDelay: invalid delay")
	}
	unitName, _, gerr := parseTimeUnit(params[4])
	if gerr != nil {
		return gerr
	}
	if delay <= 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.scheduleWithFixedDelay: delay must be > 0")
	}
	pool, err := getScheduledExecutorServiceState(self)
	if err != nil {
		return err
	}

	delayNanos := ConvertTimeUnit(delay, unitName, NANOSECONDS)
	if delayNanos <= 0 {
		delayNanos = 1
	}
	triggerTime := computeTriggerTime(initialDelay, unitName)
	futObj, task := makeScheduledFutureObject(esTaskKindRunnable, command, object.Null, pool, triggerTime, time.Duration(delayNanos), sesTaskFixedDelay)
	if enqErr := pool.enqueueScheduledTask(task); enqErr != nil {
		return enqErr
	}
	return futObj
}

// --- Inherited Executor / ExecutorService methods ---

func scheduledExecutorServiceExecute(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.execute: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.execute: null self")
	}
	cmd, ok := params[1].(*object.Object)
	if !ok || object.IsNull(cmd) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.execute: null command")
	}
	pool, err := getScheduledExecutorServiceState(self)
	if err != nil {
		return err
	}
	_, task := makeScheduledFutureObject(esTaskKindRunnable, cmd, object.Null, pool, time.Now(), 0, sesTaskOneShot)
	return pool.enqueueScheduledTask(task)
}

func scheduledExecutorServiceSubmitRunnable(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.submit: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.submit: null self")
	}
	taskObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(taskObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.submit: null task")
	}
	pool, err := getScheduledExecutorServiceState(self)
	if err != nil {
		return err
	}
	futObj, task := makeScheduledFutureObject(esTaskKindRunnable, taskObj, object.Null, pool, time.Now(), 0, sesTaskOneShot)
	if enqErr := pool.enqueueScheduledTask(task); enqErr != nil {
		return enqErr
	}
	return futObj
}

func scheduledExecutorServiceSubmitRunnableResult(params []interface{}) interface{} {
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.submit: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.submit: null self")
	}
	taskObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(taskObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.submit: null task")
	}
	pool, err := getScheduledExecutorServiceState(self)
	if err != nil {
		return err
	}
	futObj, task := makeScheduledFutureObject(esTaskKindRunnable, taskObj, params[2], pool, time.Now(), 0, sesTaskOneShot)
	if enqErr := pool.enqueueScheduledTask(task); enqErr != nil {
		return enqErr
	}
	return futObj
}

func scheduledExecutorServiceSubmitCallable(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.submit: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.submit: null self")
	}
	callable, ok := params[1].(*object.Object)
	if !ok || object.IsNull(callable) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.submit: null task")
	}
	pool, err := getScheduledExecutorServiceState(self)
	if err != nil {
		return err
	}
	futObj, task := makeScheduledFutureObject(esTaskKindCallable, callable, object.Null, pool, time.Now(), 0, sesTaskOneShot)
	if enqErr := pool.enqueueScheduledTask(task); enqErr != nil {
		return enqErr
	}
	return futObj
}

func scheduledExecutorServiceShutdown(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.shutdown: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.shutdown: null self")
	}
	pool, err := getScheduledExecutorServiceState(self)
	if err != nil {
		return err
	}

	var cancelledPeriodic []*scheduledTaskState
	pool.mu.Lock()
	pool.shutdown = true
	// Per ScheduledThreadPoolExecutor default policy: cancel queued periodic tasks,
	// while allowing existing delayed one-shot tasks to execute.
	kept := make(scheduledTaskHeap, 0, len(pool.heap))
	for _, t := range pool.heap {
		if t.scheduleKind != sesTaskOneShot {
			t.inHeap = false
			t.heapIndex = -1
			cancelledPeriodic = append(cancelledPeriodic, t)
		} else {
			kept = append(kept, t)
		}
	}
	pool.heap = kept
	heap.Init(&pool.heap)
	for i, t := range pool.heap {
		t.heapIndex = i
		t.inHeap = true
	}
	pool.rescheduleTimerLocked()
	if pool.poolSize == 0 && len(pool.heap) == 0 {
		pool.terminated = true
	}
	pool.cond.Broadcast()
	pool.mu.Unlock()

	for _, t := range cancelledPeriodic {
		t.future.mu.Lock()
		if t.future.status < esTaskStatusNormal {
			t.future.status = esTaskStatusCancelled
			close(t.future.done)
		}
		t.future.mu.Unlock()
	}
	return nil
}

func scheduledExecutorServiceShutdownNow(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.shutdownNow: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.shutdownNow: null self")
	}
	pool, err := getScheduledExecutorServiceState(self)
	if err != nil {
		return err
	}

	pool.mu.Lock()
	pool.shutdown = true
	pool.stopTimerLocked()
	remaining := make([]interface{}, len(pool.heap))
	drained := make([]*scheduledTaskState, len(pool.heap))
	for i, t := range pool.heap {
		t.inHeap = false
		t.heapIndex = -1
		remaining[i] = t.futObj
		drained[i] = t
	}
	pool.heap = nil
	activeThreads := make([]*object.Object, 0, len(pool.activeThreads))
	for th := range pool.activeThreads {
		activeThreads = append(activeThreads, th)
	}
	if pool.poolSize == 0 {
		pool.terminated = true
	}
	pool.cond.Broadcast()
	pool.mu.Unlock()

	for _, t := range drained {
		t.future.mu.Lock()
		if t.future.status < esTaskStatusNormal {
			t.future.status = esTaskStatusCancelled
			close(t.future.done)
		}
		t.future.mu.Unlock()
	}

	for _, th := range activeThreads {
		interruptThreadObject(th)
	}

	listObj := object.MakeEmptyObjectWithClassName(&classNameArrayList)
	listObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: remaining}
	return listObj
}

func scheduledExecutorServiceIsShutdown(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.isShutdown: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.isShutdown: null self")
	}
	pool, err := getScheduledExecutorServiceState(self)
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

func scheduledExecutorServiceIsTerminated(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.isTerminated: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.isTerminated: null self")
	}
	pool, err := getScheduledExecutorServiceState(self)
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

func scheduledExecutorServiceAwaitTermination(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.awaitTermination: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.awaitTermination: null self")
	}
	pool, err := getScheduledExecutorServiceState(self)
	if err != nil {
		return err
	}
	timeout, ok := ghelpers.GetInt64Val(args[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.awaitTermination: invalid timeout")
	}
	unitName, _, gerr := parseTimeUnit(args[2])
	if gerr != nil {
		return gerr
	}
	currentThread := extractCurrentThread(fs)
	if isThreadInterrupted(currentThread) {
		clearThreadInterrupted(currentThread)
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "ScheduledExecutorService.awaitTermination: thread interrupted")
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
			return ghelpers.GetGErrBlk(excNames.InterruptedException, "ScheduledExecutorService.awaitTermination: thread interrupted")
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

func scheduledExecutorServiceClose(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.close: null self")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.close: null self")
	}
	pool, err := getScheduledExecutorServiceState(self)
	if err != nil {
		return err
	}
	pool.mu.Lock()
	alreadyTerminated := pool.terminated
	pool.mu.Unlock()
	if alreadyTerminated {
		return nil
	}

	scheduledExecutorServiceShutdown([]interface{}{self})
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
				scheduledExecutorServiceShutdownNow([]interface{}{self})
			}
		}
		time.Sleep(2 * time.Millisecond)
	}
	if interrupted && currentThread != nil {
		interruptThreadObject(currentThread)
	}
	return nil
}

func scheduledExecutorServiceToString(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.toString: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.toString: null self")
	}
	pool, err := getScheduledExecutorServiceState(self)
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
	s := fmt.Sprintf("java.util.concurrent.ScheduledExecutorService@%x[%s, pool size = %d, active threads = %d, queued tasks = %d, completed tasks = %d]",
		pool.poolID, stateStr, pool.poolSize, pool.activeWorkers, len(pool.heap), pool.completedTasks)
	pool.mu.Unlock()
	return object.StringObjectFromGoString(s)
}

func scheduledExecutorServiceInvokeAll(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.invokeAll: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.invokeAll: null self")
	}
	collObj, ok := args[1].(*object.Object)
	if !ok || object.IsNull(collObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.invokeAll: null tasks collection")
	}
	pool, err := getScheduledExecutorServiceState(self)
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
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "ScheduledExecutorService.invokeAll: thread interrupted")
	}

	callables := make([]*object.Object, len(elements))
	for i, el := range elements {
		cObj, ok := el.(*object.Object)
		if !ok || object.IsNull(cObj) {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.invokeAll: null callable")
		}
		callables[i] = cObj
	}

	futures := make([]interface{}, 0, len(callables))
	now := time.Now()
	for _, cObj := range callables {
		futObj, task := makeScheduledFutureObject(esTaskKindCallable, cObj, object.Null, pool, now, 0, sesTaskOneShot)
		if enqErr := pool.enqueueScheduledTask(task); enqErr != nil {
			for _, f := range futures {
				scheduledFutureCancel([]interface{}{f, types.JavaBoolTrue})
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
				scheduledFutureCancel([]interface{}{f2, types.JavaBoolTrue})
			}
			return ghelpers.GetGErrBlk(excNames.InterruptedException, "ScheduledExecutorService.invokeAll: interrupted")
		}
	}

	listObj := object.MakeEmptyObjectWithClassName(&classNameArrayList)
	listObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: futures}
	return listObj
}

func scheduledExecutorServiceInvokeAllTimeout(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.invokeAll: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.invokeAll: null self")
	}
	collObj, ok := args[1].(*object.Object)
	if !ok || object.IsNull(collObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.invokeAll: null tasks collection")
	}
	timeout, ok := ghelpers.GetInt64Val(args[2])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.invokeAll: invalid timeout")
	}
	unitName, _, gerr := parseTimeUnit(args[3])
	if gerr != nil {
		return gerr
	}
	pool, err := getScheduledExecutorServiceState(self)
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
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "ScheduledExecutorService.invokeAll: thread interrupted")
	}

	callables := make([]*object.Object, len(elements))
	for i, el := range elements {
		cObj, ok := el.(*object.Object)
		if !ok || object.IsNull(cObj) {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.invokeAll: null callable")
		}
		callables[i] = cObj
	}

	nanos := int64(0)
	if timeout > 0 {
		nanos = ConvertTimeUnit(timeout, unitName, NANOSECONDS)
	}
	deadline := time.Now().Add(time.Duration(nanos))

	futures := make([]interface{}, 0, len(callables))
	now := time.Now()
	for _, cObj := range callables {
		futObj, task := makeScheduledFutureObject(esTaskKindCallable, cObj, object.Null, pool, now, 0, sesTaskOneShot)
		if enqErr := pool.enqueueScheduledTask(task); enqErr != nil {
			for _, f := range futures {
				scheduledFutureCancel([]interface{}{f, types.JavaBoolTrue})
			}
			return enqErr
		}
		futures = append(futures, futObj)
	}

	timedOut := false
	for _, f := range futures {
		futObj := f.(*object.Object)
		st, _ := getExecutorFutureState(futObj)
		if timedOut {
			scheduledFutureCancel([]interface{}{futObj, types.JavaBoolTrue})
			continue
		}
		completed, interrupted := awaitExecutorFutureWithTimeout(st, deadline, currentThread)
		if interrupted {
			for _, f2 := range futures {
				scheduledFutureCancel([]interface{}{f2, types.JavaBoolTrue})
			}
			return ghelpers.GetGErrBlk(excNames.InterruptedException, "ScheduledExecutorService.invokeAll: interrupted")
		}
		if !completed {
			timedOut = true
			scheduledFutureCancel([]interface{}{futObj, types.JavaBoolTrue})
		}
	}

	listObj := object.MakeEmptyObjectWithClassName(&classNameArrayList)
	listObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: futures}
	return listObj
}

func scheduledExecutorServiceInvokeAnyCommon(fs *list.List, pool *scheduledExecutorServiceState, collObj *object.Object, timed bool, timeout int64, unitArg interface{}) interface{} {
	elements, elemErr := extractCollectionElements(collObj)
	if elemErr != nil {
		return elemErr
	}
	var deadline time.Time
	if timed {
		unitName, _, gerr := parseTimeUnit(unitArg)
		if gerr != nil {
			return gerr
		}
		nanos := int64(0)
		if timeout > 0 {
			nanos = ConvertTimeUnit(timeout, unitName, NANOSECONDS)
		}
		deadline = time.Now().Add(time.Duration(nanos))
	}
	if len(elements) == 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.invokeAny: empty tasks collection")
	}

	currentThread := extractCurrentThread(fs)
	if isThreadInterrupted(currentThread) {
		clearThreadInterrupted(currentThread)
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "ScheduledExecutorService.invokeAny: thread interrupted")
	}

	callables := make([]*object.Object, len(elements))
	for i, el := range elements {
		cObj, ok := el.(*object.Object)
		if !ok || object.IsNull(cObj) {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.invokeAny: null callable")
		}
		callables[i] = cObj
	}

	futures := make([]*object.Object, 0, len(callables))
	states := make([]*executorFutureState, 0, len(callables))
	now := time.Now()
	for _, cObj := range callables {
		futObj, task := makeScheduledFutureObject(esTaskKindCallable, cObj, object.Null, pool, now, 0, sesTaskOneShot)
		if enqErr := pool.enqueueScheduledTask(task); enqErr != nil {
			for _, f := range futures {
				scheduledFutureCancel([]interface{}{f, types.JavaBoolTrue})
			}
			return enqErr
		}
		futures = append(futures, futObj)
		states = append(states, task.future)
	}

	cancelAll := func() {
		for _, f := range futures {
			scheduledFutureCancel([]interface{}{f, types.JavaBoolTrue})
		}
	}

	for {
		allFailed := true
		var lastErr interface{}
		for _, st := range states {
			st.mu.Lock()
			status := st.status
			res := st.result
			ex := st.exception
			st.mu.Unlock()
			if status == esTaskStatusNormal {
				cancelAll()
				if res == nil {
					return object.Null
				}
				return res
			}
			if status < esTaskStatusNormal {
				allFailed = false
			} else if status == esTaskStatusExceptional {
				msg := "ScheduledExecutorService.invokeAny: task failed"
				if ex != nil && !object.IsNull(ex) {
					msg = "ScheduledExecutorService.invokeAny: task failed: " + object.GoStringFromStringPoolIndex(ex.KlassName)
				}
				lastErr = ghelpers.GetGErrBlk(excNames.ExecutionException, msg)
			} else if status == esTaskStatusCancelled {
				lastErr = ghelpers.GetGErrBlk(excNames.ExecutionException, "ScheduledExecutorService.invokeAny: task cancelled")
			}
		}

		if allFailed {
			if lastErr != nil {
				return lastErr
			}
			return ghelpers.GetGErrBlk(excNames.ExecutionException, "ScheduledExecutorService.invokeAny: no task completed successfully")
		}

		if isThreadInterrupted(currentThread) {
			clearThreadInterrupted(currentThread)
			cancelAll()
			return ghelpers.GetGErrBlk(excNames.InterruptedException, "ScheduledExecutorService.invokeAny: thread interrupted")
		}

		if timed {
			rem := time.Until(deadline)
			if rem <= 0 {
				cancelAll()
				return ghelpers.GetGErrBlk(excNames.TimeoutException, "ScheduledExecutorService.invokeAny: timed out")
			}
			sleepDur := rem
			if sleepDur > 2*time.Millisecond {
				sleepDur = 2 * time.Millisecond
			}
			time.Sleep(sleepDur)
		} else {
			time.Sleep(2 * time.Millisecond)
		}
	}
}

func scheduledExecutorServiceInvokeAny(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.invokeAny: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.invokeAny: null self")
	}
	collObj, ok := args[1].(*object.Object)
	if !ok || object.IsNull(collObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.invokeAny: null tasks collection")
	}
	pool, err := getScheduledExecutorServiceState(self)
	if err != nil {
		return err
	}
	return scheduledExecutorServiceInvokeAnyCommon(fs, pool, collObj, false, 0, nil)
}

func scheduledExecutorServiceInvokeAnyTimeout(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.invokeAny: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.invokeAny: null self")
	}
	collObj, ok := args[1].(*object.Object)
	if !ok || object.IsNull(collObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledExecutorService.invokeAny: null tasks collection")
	}
	timeout, ok := ghelpers.GetInt64Val(args[2])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledExecutorService.invokeAny: invalid timeout")
	}
	pool, err := getScheduledExecutorServiceState(self)
	if err != nil {
		return err
	}
	return scheduledExecutorServiceInvokeAnyCommon(fs, pool, collObj, true, timeout, args[3])
}

// --- ScheduledFuture / Delayed methods ---

func scheduledFutureGetDelay(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Delayed.getDelay: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Delayed.getDelay: null self")
	}
	unitName, _, gerr := parseTimeUnit(params[1])
	if gerr != nil {
		return gerr
	}
	task, err := getScheduledTaskState(self)
	if err != nil {
		return err
	}
	task.mu.Lock()
	triggerTime := task.triggerTime
	task.mu.Unlock()

	remNanos := int64(time.Until(triggerTime))
	return ConvertTimeUnit(remNanos, NANOSECONDS, unitName)
}

func scheduledFutureCompareTo(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Delayed.compareTo: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Delayed.compareTo: null self")
	}
	other, ok := params[1].(*object.Object)
	if !ok || object.IsNull(other) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Delayed.compareTo: null other")
	}
	if self == other {
		return int64(0)
	}
	task1, err := getScheduledTaskState(self)
	if err != nil {
		return err
	}

	other.ThMutex.RLock()
	fld, hasSf := other.FieldTable["sfState"]
	other.ThMutex.RUnlock()
	if !hasSf {
		return ghelpers.GetGErrBlk(excNames.ClassCastException, "Delayed.compareTo: incompatible object")
	}
	task2, ok := fld.Fvalue.(*scheduledTaskState)
	if !ok || task2 == nil {
		return ghelpers.GetGErrBlk(excNames.ClassCastException, "Delayed.compareTo: incompatible object")
	}

	task1.mu.Lock()
	t1 := task1.triggerTime
	seq1 := task1.seqNum
	task1.mu.Unlock()

	task2.mu.Lock()
	t2 := task2.triggerTime
	seq2 := task2.seqNum
	task2.mu.Unlock()

	if t1.Before(t2) {
		return int64(-1)
	}
	if t1.After(t2) {
		return int64(1)
	}
	if seq1 < seq2 {
		return int64(-1)
	}
	if seq1 > seq2 {
		return int64(1)
	}
	return int64(0)
}

func scheduledFutureCancel(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledFuture.cancel: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ScheduledFuture.cancel: null self")
	}
	mayInterruptVal, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ScheduledFuture.cancel: invalid boolean")
	}
	mayInterrupt := mayInterruptVal != types.JavaBoolFalse

	task, err := getScheduledTaskState(self)
	if err != nil {
		return err
	}
	st := task.future

	st.mu.Lock()
	if st.status >= esTaskStatusNormal {
		st.mu.Unlock()
		return types.JavaBoolFalse
	}
	runner := st.runnerThread
	st.status = esTaskStatusCancelled
	close(st.done)
	st.mu.Unlock()

	if mayInterrupt && runner != nil {
		interruptThreadObject(runner)
	}
	if task.pool != nil {
		task.pool.removeScheduledTask(task)
	}
	return types.JavaBoolTrue
}
