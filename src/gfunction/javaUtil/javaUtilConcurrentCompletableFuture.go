/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaUtil

import (
	"container/list"
	"fmt"
	"jacobin/src/classloader"
	"jacobin/src/excNames"
	"jacobin/src/frames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/javaLang"
	"jacobin/src/object"
	"jacobin/src/stringPool"
	"jacobin/src/types"
	"sync"
	"sync/atomic"
	"time"
)

const (
	completableFutureClassName          = "java/util/concurrent/CompletableFuture"
	completableFutureAltResultClassName = "java/util/concurrent/CompletableFuture$AltResult"
	completableFutureAsyncTaskClassName = "java/util/concurrent/CompletableFuture$AsyncTask"
)

const (
	cfStatusPending     = 0
	cfStatusNormal      = 1
	cfStatusCancelled   = 2
	cfStatusExceptional = 3
)

var (
	cfWorkerSeq atomic.Int64
)

type cfDependent struct {
	fn func(fs *list.List)
}

type completableFutureState struct {
	mu         sync.Mutex
	status     int
	done       chan struct{}
	result     interface{}
	exception  *object.Object
	dependents []*cfDependent
}

// Load_Util_Concurrent_CompletableFuture registers java.util.concurrent.CompletableFuture G-functions.
func Load_Util_Concurrent_CompletableFuture() {
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.<init>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: cfInit}

	// Defensive support for nested AltResult and synthetic AsyncTask runnable
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture$AltResult.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture$AltResult.<init>(Ljava/lang/Throwable;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: cfAltResultInit}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture$AsyncTask.run()V"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: cfAsyncTaskRun}

	// Static factories
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.completedFuture(Ljava/lang/Object;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: cfCompletedFuture}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.failedFuture(Ljava/lang/Throwable;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: cfFailedFuture}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.completedStage(Ljava/lang/Object;)Ljava/util/concurrent/CompletionStage;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: cfCompletedFuture}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.failedStage(Ljava/lang/Throwable;)Ljava/util/concurrent/CompletionStage;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: cfFailedFuture}

	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.supplyAsync(Ljava/util/function/Supplier;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: cfSupplyAsync}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.supplyAsync(Ljava/util/function/Supplier;Ljava/util/concurrent/Executor;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: cfSupplyAsyncExecutor}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.runAsync(Ljava/lang/Runnable;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: cfRunAsync}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.runAsync(Ljava/lang/Runnable;Ljava/util/concurrent/Executor;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: cfRunAsyncExecutor}

	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.allOf([Ljava/util/concurrent/CompletableFuture;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: cfAllOf}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.anyOf([Ljava/util/concurrent/CompletableFuture;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: cfAnyOf}

	// Completion & inspection
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.complete(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: cfComplete}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.completeExceptionally(Ljava/lang/Throwable;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: cfCompleteExceptionally}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.obtrudeValue(Ljava/lang/Object;)V"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: cfObtrudeValue}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.obtrudeException(Ljava/lang/Throwable;)V"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: cfObtrudeException}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.cancel(Z)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: cfCancel}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.isCancelled()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: cfIsCancelled}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.isDone()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: cfIsDone}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.isCompletedExceptionally()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: cfIsCompletedExceptionally}

	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.get()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: cfGet}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.get(JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: cfGetTimeout}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.getNow(Ljava/lang/Object;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: cfGetNow}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.join()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: cfJoin}

	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.resultNow()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: cfResultNow}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.exceptionNow()Ljava/lang/Throwable;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: cfExceptionNow}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.state()Ljava/util/concurrent/Future$State;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: cfState}

	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.getNumberOfDependents()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: cfGetNumberOfDependents}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.toCompletableFuture()Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: cfToCompletableFuture}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.newIncompleteFuture()Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: cfNewIncompleteFuture}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.copy()Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: cfCopy}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.minimalCompletionStage()Ljava/util/concurrent/CompletionStage;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: cfCopy}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.defaultExecutor()Ljava/util/concurrent/Executor;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: cfDefaultExecutor}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: cfToString}

	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.orTimeout(JLjava/util/concurrent/TimeUnit;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: cfOrTimeout}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.completeOnTimeout(Ljava/lang/Object;JLjava/util/concurrent/TimeUnit;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: cfCompleteOnTimeout}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.completeAsync(Ljava/util/function/Supplier;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: cfCompleteAsync}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.completeAsync(Ljava/util/function/Supplier;Ljava/util/concurrent/Executor;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: cfCompleteAsyncExecutor}

	// Chaining / composition
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.thenApply(Ljava/util/function/Function;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: cfThenApply}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.thenApplyAsync(Ljava/util/function/Function;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: cfThenApplyAsync}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.thenApplyAsync(Ljava/util/function/Function;Ljava/util/concurrent/Executor;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: cfThenApplyAsyncExecutor}

	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.thenAccept(Ljava/util/function/Consumer;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: cfThenAccept}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.thenAcceptAsync(Ljava/util/function/Consumer;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: cfThenAcceptAsync}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.thenAcceptAsync(Ljava/util/function/Consumer;Ljava/util/concurrent/Executor;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: cfThenAcceptAsyncExecutor}

	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.thenRun(Ljava/lang/Runnable;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: cfThenRun}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.thenRunAsync(Ljava/lang/Runnable;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: cfThenRunAsync}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.thenRunAsync(Ljava/lang/Runnable;Ljava/util/concurrent/Executor;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: cfThenRunAsyncExecutor}

	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.thenCompose(Ljava/util/function/Function;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: cfThenCompose}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.thenComposeAsync(Ljava/util/function/Function;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: cfThenComposeAsync}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.thenComposeAsync(Ljava/util/function/Function;Ljava/util/concurrent/Executor;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: cfThenComposeAsyncExecutor}

	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.thenCombine(Ljava/util/concurrent/CompletionStage;Ljava/util/function/BiFunction;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: cfThenCombine}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.thenCombineAsync(Ljava/util/concurrent/CompletionStage;Ljava/util/function/BiFunction;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: cfThenCombineAsync}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.thenCombineAsync(Ljava/util/concurrent/CompletionStage;Ljava/util/function/BiFunction;Ljava/util/concurrent/Executor;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 3, NeedsContext: true, GFunction: cfThenCombineAsyncExecutor}

	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.exceptionally(Ljava/util/function/Function;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: cfExceptionally}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.handle(Ljava/util/function/BiFunction;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: cfHandle}
	ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.whenComplete(Ljava/util/function/BiConsumer;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: cfWhenComplete}
}

func newCompletableFutureState() *completableFutureState {
	return &completableFutureState{
		status: cfStatusPending,
		done:   make(chan struct{}),
		result: object.Null,
	}
}

func makeCompletableFutureObject() (*object.Object, *completableFutureState) {
	cls := completableFutureClassName
	obj := object.MakeEmptyObjectWithClassName(&cls)
	st := newCompletableFutureState()
	obj.FieldTable["cfState"] = object.Field{Ftype: types.Ref, Fvalue: st}
	return obj, st
}

func getOrInitCompletableFutureState(self *object.Object) (*completableFutureState, interface{}) {
	if self == nil || object.IsNull(self) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture: object is null")
	}
	self.ThMutex.RLock()
	field, exists := self.FieldTable["cfState"]
	self.ThMutex.RUnlock()
	if exists {
		if st, ok := field.Fvalue.(*completableFutureState); ok && st != nil {
			return st, nil
		}
	}
	self.ThMutex.Lock()
	defer self.ThMutex.Unlock()
	if field, exists = self.FieldTable["cfState"]; exists {
		if st, ok := field.Fvalue.(*completableFutureState); ok && st != nil {
			return st, nil
		}
	}
	st := newCompletableFutureState()
	self.FieldTable["cfState"] = object.Field{Ftype: types.Ref, Fvalue: st}
	return st, nil
}

func (st *completableFutureState) completeNormal(val interface{}, fs *list.List) bool {
	if val == nil {
		val = object.Null
	}
	st.mu.Lock()
	if st.status != cfStatusPending {
		st.mu.Unlock()
		return false
	}
	st.result = val
	st.status = cfStatusNormal
	close(st.done)
	deps := st.dependents
	st.dependents = nil
	st.mu.Unlock()

	for _, d := range deps {
		d.fn(fs)
	}
	return true
}

func (st *completableFutureState) completeExceptional(ex *object.Object, cancelled bool, fs *list.List) bool {
	st.mu.Lock()
	if st.status != cfStatusPending {
		st.mu.Unlock()
		return false
	}
	st.exception = ex
	if cancelled {
		st.status = cfStatusCancelled
	} else {
		st.status = cfStatusExceptional
	}
	close(st.done)
	deps := st.dependents
	st.dependents = nil
	st.mu.Unlock()

	for _, d := range deps {
		d.fn(fs)
	}
	return true
}

func (st *completableFutureState) obtrudeNormal(val interface{}, fs *list.List) {
	if val == nil {
		val = object.Null
	}
	st.mu.Lock()
	wasPending := st.status == cfStatusPending
	st.result = val
	st.exception = nil
	st.status = cfStatusNormal
	if wasPending {
		close(st.done)
	}
	deps := st.dependents
	st.dependents = nil
	st.mu.Unlock()

	for _, d := range deps {
		d.fn(fs)
	}
}

func (st *completableFutureState) obtrudeException(ex *object.Object, fs *list.List) {
	st.mu.Lock()
	wasPending := st.status == cfStatusPending
	st.result = object.Null
	st.exception = ex
	st.status = cfStatusExceptional
	if wasPending {
		close(st.done)
	}
	deps := st.dependents
	st.dependents = nil
	st.mu.Unlock()

	for _, d := range deps {
		d.fn(fs)
	}
}

func (st *completableFutureState) addOrRunDependent(fs *list.List, fn func(fs *list.List)) {
	st.mu.Lock()
	if st.status != cfStatusPending {
		st.mu.Unlock()
		fn(fs)
		return
	}
	st.dependents = append(st.dependents, &cfDependent{fn: fn})
	st.mu.Unlock()
}

// invokeFunctionalInterface invokes a method on a Java functional interface object.
// It checks for Java bytecode ('J') implementations along the concrete class hierarchy first,
// then falls back to registered G-functions ('G').
func invokeFunctionalInterface(fs *list.List, target *object.Object, methodName, methodDesc string, args ...interface{}) (interface{}, bool) {
	if target == nil || object.IsNull(target) {
		return nil, false
	}
	if fs != nil {
		if res, ok := fjtInvokeUserJavaMethod(fs, target, methodName, methodDesc, args...); ok {
			return res, true
		}
	}

	currClass := object.GoStringFromStringPoolIndex(target.KlassName)
	for currClass != "" {
		specificFQN := currClass + "." + methodName + methodDesc
		mtEntry := classloader.GetMtableEntry(specificFQN)
		if mtEntry.Meth != nil && mtEntry.MType == 'G' {
			gm := mtEntry.Meth.(ghelpers.GMeth)
			callArgs := make([]interface{}, 0, len(args)+2)
			if gm.NeedsContext {
				callArgs = append(callArgs, fs)
			}
			callArgs = append(callArgs, target)
			callArgs = append(callArgs, args...)
			return gm.GFunction(callArgs), true
		}
		if gm, ok := ghelpers.MethodSignatures[specificFQN]; ok && gm.GFunction != nil {
			callArgs := make([]interface{}, 0, len(args)+2)
			if gm.NeedsContext {
				callArgs = append(callArgs, fs)
			}
			callArgs = append(callArgs, target)
			callArgs = append(callArgs, args...)
			return gm.GFunction(callArgs), true
		}
		if classloader.MethArea == nil {
			break
		}
		klass := classloader.MethAreaFetch(currClass)
		if klass == nil || klass.Data == nil || klass.Data.SuperclassIndex == types.InvalidStringIndex || klass.Data.SuperclassIndex == 0 {
			break
		}
		nextPtr := stringPool.GetStringPointer(uint32(klass.Data.SuperclassIndex))
		if nextPtr == nil || *nextPtr == "" || *nextPtr == currClass {
			break
		}
		currClass = *nextPtr
	}
	return nil, false
}

func makeThrowableFromGErrBlk(gerr *ghelpers.GErrBlk) *object.Object {
	className := "java/lang/RuntimeException"
	if gerr != nil && gerr.ExceptionType > 0 && gerr.ExceptionType < len(excNames.JVMexceptionNamesJacobin) {
		dotName := excNames.JVMexceptionNamesJacobin[gerr.ExceptionType]
		if dotName != "" {
			className = string(dotName)
			// convert dots to slashes
			b := []byte(className)
			for i := range b {
				if b[i] == '.' {
					b[i] = '/'
				}
			}
			className = string(b)
		}
	}
	ex := object.MakeEmptyObjectWithClassName(&className)
	msg := ""
	if gerr != nil {
		msg = gerr.ErrMsg
	}
	ex.FieldTable["detailMessage"] = object.Field{
		Ftype:  types.StringClassName,
		Fvalue: object.StringObjectFromGoString(msg),
	}
	return ex
}

func cfSpawnWorker(fn func(fs *list.List, workerThread *object.Object)) {
	workerNum := cfWorkerSeq.Add(1)
	go func() {
		thObj, _, workerFS := createExecutorWorkerThreadAndFrameStack(0, workerNum)
		if workerFS != nil && workerFS.Front() != nil {
			if baseFr, ok := workerFS.Front().Value.(*frames.Frame); ok && baseFr != nil {
				baseFr.FrameStack = workerFS
			}
		}
		defer func() {
			if recovered := recover(); recovered != nil {
				fmt.Printf("CompletableFuture worker panicked: %v\n", recovered)
			}
			if thObj != nil {
				_, _ = javaLang.SetThreadState(thObj, javaLang.TERMINATED)
			}
		}()
		fn(workerFS, thObj)
	}()
}

func cfAsyncTaskRun(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) == 0 {
		return nil
	}
	self, ok := args[0].(*object.Object)
	if !ok || self == nil || object.IsNull(self) {
		return nil
	}
	self.ThMutex.RLock()
	fld, exists := self.FieldTable["cfTaskFn"]
	self.ThMutex.RUnlock()
	if exists {
		if fn, ok := fld.Fvalue.(func(*list.List)); ok && fn != nil {
			fn(fs)
		}
	}
	return nil
}

func cfEnqueueExecutorServiceTask(st *executorServiceState, fn func(fs *list.List)) interface{} {
	futObj, futureState := makeExecutorFutureObject(esTaskKindGoFunc, nil, object.Null, st)
	futureState.goFn = fn
	return st.enqueueFuture(futObj)
}

func cfEnqueueForkJoinPoolTask(st *forkJoinPoolState, fn func(fs *list.List)) interface{} {
	cls := forkJoinTaskClassName
	taskObj := object.MakeEmptyObjectWithClassName(&cls)
	taskState := newForkJoinTaskState()
	taskState.pool = st
	taskState.adaptedKind = fjtAdaptedGoFunc
	taskState.goFn = fn
	taskObj.FieldTable["fjtState"] = object.Field{Ftype: types.Ref, Fvalue: taskState}
	return st.enqueueTask(taskObj)
}

func cfEnqueueScheduledExecutorTask(st *scheduledExecutorServiceState, fn func(fs *list.List)) interface{} {
	taskObj, taskState := makeScheduledFutureObject(esTaskKindGoFunc, nil, object.Null, st, time.Now(), 0, sesTaskOneShot)
	taskState.future.goFn = fn
	return st.enqueueScheduledTask(taskState)
}

func cfDispatchOnExecutor(callerFS *list.List, executor *object.Object, fn func(fs *list.List)) interface{} {
	if executor == nil || object.IsNull(executor) {
		cfSpawnWorker(func(workerFS *list.List, _ *object.Object) {
			fn(workerFS)
		})
		return nil
	}

	executor.ThMutex.RLock()
	esFld, hasES := executor.FieldTable["esState"]
	fjpFld, hasFJP := executor.FieldTable["fjpState"]
	sesFld, hasSES := executor.FieldTable["sesState"]
	executor.ThMutex.RUnlock()

	if hasES {
		if st, ok := esFld.Fvalue.(*executorServiceState); ok && st != nil {
			if st.delegateFJP != nil {
				pool, err := getForkJoinPoolState(st.delegateFJP)
				if err != nil {
					return err
				}
				return cfEnqueueForkJoinPoolTask(pool, fn)
			}
			if st.delegateSES != nil {
				pool, err := getScheduledExecutorServiceState(st.delegateSES)
				if err != nil {
					return err
				}
				return cfEnqueueScheduledExecutorTask(pool, fn)
			}
			return cfEnqueueExecutorServiceTask(st, fn)
		}
	}
	if hasFJP {
		if st, ok := fjpFld.Fvalue.(*forkJoinPoolState); ok && st != nil {
			return cfEnqueueForkJoinPoolTask(st, fn)
		}
	}
	if hasSES {
		if st, ok := sesFld.Fvalue.(*scheduledExecutorServiceState); ok && st != nil {
			return cfEnqueueScheduledExecutorTask(st, fn)
		}
	}

	// Custom user-defined Java Executor: wrap fn in AsyncTask Runnable and call executor.execute(runnable)
	cls := completableFutureAsyncTaskClassName
	taskObj := object.MakeEmptyObjectWithClassName(&cls)
	taskObj.FieldTable["cfTaskFn"] = object.Field{Ftype: types.Ref, Fvalue: fn}

	if res, invoked := invokeFunctionalInterface(callerFS, executor, "execute", "(Ljava/lang/Runnable;)V", taskObj); invoked {
		if gerr, ok := res.(*ghelpers.GErrBlk); ok {
			return gerr
		}
		return nil
	}

	// Fallback: run asynchronously
	cfSpawnWorker(func(workerFS *list.List, _ *object.Object) {
		fn(workerFS)
	})
	return nil
}

func cfDispatchDependent(runFS *list.List, executor *object.Object, fn func(fs *list.List), dstSt *completableFutureState) {
	if dispatchErr := cfDispatchOnExecutor(runFS, executor, fn); dispatchErr != nil {
		gerr, ok := dispatchErr.(*ghelpers.GErrBlk)
		if !ok {
			gerr = ghelpers.GetGErrBlk(excNames.RejectedExecutionException, fmt.Sprint(dispatchErr))
		}
		dstSt.completeExceptional(makeThrowableFromGErrBlk(gerr), false, runFS)
	}
}

func cfRunSupplierIntoFuture(fs *list.List, st *completableFutureState, supplier *object.Object) {
	var res interface{}
	var invoked bool
	var panicValue interface{}
	func() {
		defer func() {
			panicValue = recover()
		}()
		res, invoked = invokeFunctionalInterface(fs, supplier, "get", "()Ljava/lang/Object;")
	}()
	if panicValue != nil {
		st.completeExceptional(executorFutureExceptionFromPanic(panicValue), false, fs)
		return
	}
	if !invoked {
		st.completeExceptional(makeThrowableFromGErrBlk(
			ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "CompletableFuture: Supplier.get() not found")),
			false, fs)
		return
	}
	if gerr, ok := res.(*ghelpers.GErrBlk); ok {
		st.completeExceptional(makeThrowableFromGErrBlk(gerr), false, fs)
		return
	}
	st.completeNormal(res, fs)
}

func cfRunRunnableIntoFuture(fs *list.List, st *completableFutureState, runnable *object.Object) {
	defer func() {
		if r := recover(); r != nil {
			st.completeExceptional(executorFutureExceptionFromPanic(r), false, fs)
		}
	}()
	res, invoked := invokeFunctionalInterface(fs, runnable, "run", "()V")
	if !invoked {
		st.completeExceptional(makeThrowableFromGErrBlk(
			ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "CompletableFuture: Runnable.run() not found")),
			false, fs)
		return
	}
	if gerr, ok := res.(*ghelpers.GErrBlk); ok {
		st.completeExceptional(makeThrowableFromGErrBlk(gerr), false, fs)
		return
	}
	st.completeNormal(object.Null, fs)
}

// ---------- G-function implementations ----------

func cfInit(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.<init>: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.<init>: null self")
	}
	st := newCompletableFutureState()
	self.ThMutex.Lock()
	self.FieldTable["cfState"] = object.Field{Ftype: types.Ref, Fvalue: st}
	self.ThMutex.Unlock()
	return nil
}

func cfAltResultInit(params []interface{}) interface{} {
	if len(params) < 2 {
		return nil
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return nil
	}
	self.ThMutex.Lock()
	self.FieldTable["ex"] = object.Field{Ftype: types.Ref, Fvalue: params[1]}
	self.ThMutex.Unlock()
	return nil
}

func cfCompletedFuture(params []interface{}) interface{} {
	var val interface{} = object.Null
	if len(params) >= 1 && params[0] != nil {
		val = params[0]
	}
	cfObj, st := makeCompletableFutureObject()
	st.completeNormal(val, nil)
	return cfObj
}

func cfFailedFuture(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.failedFuture: exception is null")
	}
	ex, ok := params[0].(*object.Object)
	if !ok || ex == nil || object.IsNull(ex) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.failedFuture: exception is null")
	}
	cfObj, st := makeCompletableFutureObject()
	st.completeExceptional(ex, false, nil)
	return cfObj
}

func cfSupplyAsync(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.supplyAsync: supplier is null")
	}
	supplier, ok := args[0].(*object.Object)
	if !ok || supplier == nil || object.IsNull(supplier) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.supplyAsync: supplier is null")
	}
	cfObj, st := makeCompletableFutureObject()
	if err := cfDispatchOnExecutor(fs, nil, func(workerFS *list.List) {
		cfRunSupplierIntoFuture(workerFS, st, supplier)
	}); err != nil {
		return err
	}
	return cfObj
}

func cfSupplyAsyncExecutor(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.supplyAsync: null argument")
	}
	supplier, ok := args[0].(*object.Object)
	if !ok || supplier == nil || object.IsNull(supplier) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.supplyAsync: supplier is null")
	}
	executor, ok := args[1].(*object.Object)
	if !ok || executor == nil || object.IsNull(executor) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.supplyAsync: executor is null")
	}
	cfObj, st := makeCompletableFutureObject()
	if err := cfDispatchOnExecutor(fs, executor, func(workerFS *list.List) {
		cfRunSupplierIntoFuture(workerFS, st, supplier)
	}); err != nil {
		return err
	}
	return cfObj
}

func cfRunAsync(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.runAsync: runnable is null")
	}
	runnable, ok := args[0].(*object.Object)
	if !ok || runnable == nil || object.IsNull(runnable) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.runAsync: runnable is null")
	}
	cfObj, st := makeCompletableFutureObject()
	if err := cfDispatchOnExecutor(fs, nil, func(workerFS *list.List) {
		cfRunRunnableIntoFuture(workerFS, st, runnable)
	}); err != nil {
		return err
	}
	return cfObj
}

func cfRunAsyncExecutor(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.runAsync: null argument")
	}
	runnable, ok := args[0].(*object.Object)
	if !ok || runnable == nil || object.IsNull(runnable) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.runAsync: runnable is null")
	}
	executor, ok := args[1].(*object.Object)
	if !ok || executor == nil || object.IsNull(executor) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.runAsync: executor is null")
	}
	cfObj, st := makeCompletableFutureObject()
	if err := cfDispatchOnExecutor(fs, executor, func(workerFS *list.List) {
		cfRunRunnableIntoFuture(workerFS, st, runnable)
	}); err != nil {
		return err
	}
	return cfObj
}

func cfAllOf(params []interface{}) interface{} {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.allOf: cfs array is null")
	}
	arrObj, ok := params[0].(*object.Object)
	if !ok || arrObj == nil || object.IsNull(arrObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.allOf: cfs array is null")
	}
	fld, exists := arrObj.FieldTable["value"]
	if !exists || fld.Fvalue == nil {
		cfObj, st := makeCompletableFutureObject()
		st.completeNormal(object.Null, nil)
		return cfObj
	}
	cfs, ok := fld.Fvalue.([]*object.Object)
	if !ok || len(cfs) == 0 {
		cfObj, st := makeCompletableFutureObject()
		st.completeNormal(object.Null, nil)
		return cfObj
	}
	states := make([]*completableFutureState, len(cfs))
	for i, c := range cfs {
		if c == nil || object.IsNull(c) {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.allOf: null element in cfs")
		}
		st, err := getOrInitCompletableFutureState(c)
		if err != nil {
			return err
		}
		states[i] = st
	}

	resultObj, resultSt := makeCompletableFutureObject()
	go func() {
		var firstEx *object.Object
		var wasCancelled bool
		for _, s := range states {
			<-s.done
			s.mu.Lock()
			if firstEx == nil && (s.status == cfStatusExceptional || s.status == cfStatusCancelled) {
				firstEx = s.exception
				wasCancelled = s.status == cfStatusCancelled
			}
			s.mu.Unlock()
		}
		if firstEx != nil || wasCancelled {
			if firstEx == nil {
				cls := "java/util/concurrent/CancellationException"
				firstEx = object.MakeEmptyObjectWithClassName(&cls)
			}
			resultSt.completeExceptional(firstEx, false, nil)
		} else {
			resultSt.completeNormal(object.Null, nil)
		}
	}()
	return resultObj
}

func cfAnyOf(params []interface{}) interface{} {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.anyOf: cfs array is null")
	}
	arrObj, ok := params[0].(*object.Object)
	if !ok || arrObj == nil || object.IsNull(arrObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.anyOf: cfs array is null")
	}
	fld, exists := arrObj.FieldTable["value"]
	if !exists || fld.Fvalue == nil {
		cfObj, _ := makeCompletableFutureObject()
		return cfObj
	}
	cfs, ok := fld.Fvalue.([]*object.Object)
	if !ok || len(cfs) == 0 {
		cfObj, _ := makeCompletableFutureObject()
		return cfObj
	}
	states := make([]*completableFutureState, len(cfs))
	for i, c := range cfs {
		if c == nil || object.IsNull(c) {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.anyOf: null element in cfs")
		}
		st, err := getOrInitCompletableFutureState(c)
		if err != nil {
			return err
		}
		states[i] = st
	}

	resultObj, resultSt := makeCompletableFutureObject()
	for _, s := range states {
		src := s
		src.addOrRunDependent(nil, func(fs *list.List) {
			src.mu.Lock()
			status := src.status
			res := src.result
			ex := src.exception
			src.mu.Unlock()
			switch status {
			case cfStatusNormal:
				resultSt.completeNormal(res, fs)
			case cfStatusCancelled:
				if ex == nil {
					cls := "java/util/concurrent/CancellationException"
					ex = object.MakeEmptyObjectWithClassName(&cls)
				}
				resultSt.completeExceptional(ex, false, fs)
			case cfStatusExceptional:
				resultSt.completeExceptional(ex, false, fs)
			}
		})
	}
	return resultObj
}

func cfComplete(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CompletableFuture.complete: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.complete: null self")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	if st.completeNormal(args[1], fs) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func cfCompleteExceptionally(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CompletableFuture.completeExceptionally: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.completeExceptionally: null self")
	}
	ex, ok := args[1].(*object.Object)
	if !ok || ex == nil || object.IsNull(ex) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.completeExceptionally: null exception")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	isCancel := object.GoStringFromStringPoolIndex(ex.KlassName) == "java/util/concurrent/CancellationException"
	if st.completeExceptional(ex, isCancel, fs) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func cfObtrudeValue(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CompletableFuture.obtrudeValue: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.obtrudeValue: null self")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	st.obtrudeNormal(args[1], fs)
	return nil
}

func cfObtrudeException(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CompletableFuture.obtrudeException: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.obtrudeException: null self")
	}
	ex, ok := args[1].(*object.Object)
	if !ok || ex == nil || object.IsNull(ex) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.obtrudeException: null exception")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	st.obtrudeException(ex, fs)
	return nil
}

func cfCancel(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CompletableFuture.cancel: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.cancel: null self")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	cls := "java/util/concurrent/CancellationException"
	cancelEx := object.MakeEmptyObjectWithClassName(&cls)
	if st.completeExceptional(cancelEx, true, fs) {
		return types.JavaBoolTrue
	}
	st.mu.Lock()
	cancelled := st.status == cfStatusCancelled
	st.mu.Unlock()
	if cancelled {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func cfIsCancelled(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.isCancelled: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.isCancelled: null self")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	st.mu.Lock()
	cancelled := st.status == cfStatusCancelled
	st.mu.Unlock()
	if cancelled {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func cfIsDone(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.isDone: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.isDone: null self")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	st.mu.Lock()
	done := st.status != cfStatusPending
	st.mu.Unlock()
	if done {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func cfIsCompletedExceptionally(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.isCompletedExceptionally: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.isCompletedExceptionally: null self")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	st.mu.Lock()
	ex := st.status == cfStatusExceptional || st.status == cfStatusCancelled
	st.mu.Unlock()
	if ex {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func cfAwaitInterruptible(st *completableFutureState, currentThread *object.Object) (interrupted bool) {
	st.mu.Lock()
	if st.status != cfStatusPending {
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

func cfAwaitWithTimeout(st *completableFutureState, deadline time.Time, currentThread *object.Object) (completed bool, interrupted bool) {
	st.mu.Lock()
	if st.status != cfStatusPending {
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

func cfReturnResult(st *completableFutureState, wrapAsCompletion bool) interface{} {
	st.mu.Lock()
	status := st.status
	res := st.result
	ex := st.exception
	st.mu.Unlock()

	if status == cfStatusCancelled {
		return ghelpers.GetGErrBlk(excNames.CancellationException, "CompletableFuture was cancelled")
	}
	if status == cfStatusExceptional {
		msg := "CompletableFuture completed exceptionally"
		if ex != nil && !object.IsNull(ex) {
			msg = "CompletableFuture completed exceptionally: " + object.GoStringFromStringPoolIndex(ex.KlassName)
		}
		if wrapAsCompletion {
			return ghelpers.GetGErrBlk(excNames.CompletionException, msg)
		}
		return ghelpers.GetGErrBlk(excNames.ExecutionException, msg)
	}
	if res == nil {
		return object.Null
	}
	return res
}

func cfGet(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.get: null self")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.get: null self")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	currentThread := extractCurrentThread(fs)
	if isThreadInterrupted(currentThread) {
		clearThreadInterrupted(currentThread)
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "CompletableFuture.get: thread interrupted")
	}
	if cfAwaitInterruptible(st, currentThread) {
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "CompletableFuture.get: thread interrupted while waiting")
	}
	return cfReturnResult(st, false)
}

func cfGetTimeout(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CompletableFuture.get: insufficient arguments")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.get: null self")
	}
	timeout, ok := ghelpers.GetInt64Val(args[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CompletableFuture.get: invalid timeout")
	}
	unitName, _, gerr := parseTimeUnit(args[2])
	if gerr != nil {
		return gerr
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	currentThread := extractCurrentThread(fs)
	if isThreadInterrupted(currentThread) {
		clearThreadInterrupted(currentThread)
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "CompletableFuture.get: thread interrupted")
	}

	st.mu.Lock()
	alreadyDone := st.status != cfStatusPending
	st.mu.Unlock()
	if alreadyDone {
		return cfReturnResult(st, false)
	}

	if timeout <= 0 {
		return ghelpers.GetGErrBlk(excNames.TimeoutException, "CompletableFuture.get: timed out")
	}
	nanos := ConvertTimeUnit(timeout, unitName, NANOSECONDS)
	if nanos <= 0 {
		return ghelpers.GetGErrBlk(excNames.TimeoutException, "CompletableFuture.get: timed out")
	}
	deadline := time.Now().Add(time.Duration(nanos))
	completed, interrupted := cfAwaitWithTimeout(st, deadline, currentThread)
	if interrupted {
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "CompletableFuture.get: thread interrupted while waiting")
	}
	if !completed {
		return ghelpers.GetGErrBlk(excNames.TimeoutException, "CompletableFuture.get: timed out")
	}
	return cfReturnResult(st, false)
}

func cfGetNow(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CompletableFuture.getNow: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.getNow: null self")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	st.mu.Lock()
	pending := st.status == cfStatusPending
	st.mu.Unlock()
	if pending {
		if params[1] == nil {
			return object.Null
		}
		return params[1]
	}
	return cfReturnResult(st, true)
}

func cfJoin(params []interface{}) interface{} {
	_, args := fjtExtractFsAndArgs(params)
	if len(args) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.join: null self")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.join: null self")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	<-st.done
	return cfReturnResult(st, true)
}

func cfResultNow(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.resultNow: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.resultNow: null self")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	st.mu.Lock()
	status := st.status
	res := st.result
	st.mu.Unlock()
	if status != cfStatusNormal {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "Task has not completed normally")
	}
	if res == nil {
		return object.Null
	}
	return res
}

func cfExceptionNow(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.exceptionNow: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.exceptionNow: null self")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	st.mu.Lock()
	status := st.status
	ex := st.exception
	st.mu.Unlock()
	if status != cfStatusExceptional {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "Task has not failed")
	}
	if ex == nil {
		return object.Null
	}
	return ex
}

func cfState(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.state: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.state: null self")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	st.mu.Lock()
	status := st.status
	st.mu.Unlock()
	switch status {
	case cfStatusNormal:
		return getFutureStateByOrdinal(1) // SUCCESS
	case cfStatusExceptional:
		return getFutureStateByOrdinal(2) // FAILED
	case cfStatusCancelled:
		return getFutureStateByOrdinal(3) // CANCELLED
	default:
		return getFutureStateByOrdinal(0) // RUNNING
	}
}

func cfGetNumberOfDependents(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.getNumberOfDependents: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.getNumberOfDependents: null self")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	st.mu.Lock()
	n := len(st.dependents)
	st.mu.Unlock()
	return int64(n)
}

func cfToCompletableFuture(params []interface{}) interface{} {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.toCompletableFuture: null self")
	}
	return params[0]
}

func cfNewIncompleteFuture(_ []interface{}) interface{} {
	cfObj, _ := makeCompletableFutureObject()
	return cfObj
}

func cfCopy(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.copy: null self")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.copy: null self")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	dstObj, dstSt := makeCompletableFutureObject()
	st.addOrRunDependent(fs, func(runFS *list.List) {
		st.mu.Lock()
		status := st.status
		res := st.result
		ex := st.exception
		st.mu.Unlock()
		switch status {
		case cfStatusNormal:
			dstSt.completeNormal(res, runFS)
		case cfStatusCancelled:
			dstSt.completeExceptional(ex, true, runFS)
		case cfStatusExceptional:
			dstSt.completeExceptional(ex, false, runFS)
		}
	})
	return dstObj
}

func cfDefaultExecutor(_ []interface{}) interface{} {
	poolObj, _ := getOrInitCommonPool()
	return poolObj
}

func cfToString(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.toString: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.toString: null self")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	st.mu.Lock()
	status := st.status
	deps := len(st.dependents)
	st.mu.Unlock()

	var desc string
	switch status {
	case cfStatusNormal:
		desc = "Completed normally"
	case cfStatusCancelled:
		desc = "Completed exceptionally"
	case cfStatusExceptional:
		desc = "Completed exceptionally"
	default:
		if deps == 0 {
			desc = "Not completed"
		} else {
			desc = fmt.Sprintf("Not completed, %d dependents", deps)
		}
	}
	return object.StringObjectFromGoString(fmt.Sprintf("java.util.concurrent.CompletableFuture@%x[%s]", self.Mark.Hash, desc))
}

func cfOrTimeout(params []interface{}) interface{} {
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CompletableFuture.orTimeout: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.orTimeout: null self")
	}
	timeout, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CompletableFuture.orTimeout: invalid timeout")
	}
	unitName, _, gerr := parseTimeUnit(params[2])
	if gerr != nil {
		return gerr
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	nanos := ConvertTimeUnit(timeout, unitName, NANOSECONDS)
	if nanos < 0 {
		nanos = 0
	}
	timer := time.AfterFunc(time.Duration(nanos), func() {
		cls := "java/util/concurrent/TimeoutException"
		tex := object.MakeEmptyObjectWithClassName(&cls)
		st.completeExceptional(tex, false, nil)
	})
	st.addOrRunDependent(nil, func(_ *list.List) { timer.Stop() })
	return self
}

func cfCompleteOnTimeout(params []interface{}) interface{} {
	if len(params) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CompletableFuture.completeOnTimeout: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.completeOnTimeout: null self")
	}
	val := params[1]
	timeout, ok := ghelpers.GetInt64Val(params[2])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CompletableFuture.completeOnTimeout: invalid timeout")
	}
	unitName, _, gerr := parseTimeUnit(params[3])
	if gerr != nil {
		return gerr
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	nanos := ConvertTimeUnit(timeout, unitName, NANOSECONDS)
	if nanos < 0 {
		nanos = 0
	}
	timer := time.AfterFunc(time.Duration(nanos), func() {
		st.completeNormal(val, nil)
	})
	st.addOrRunDependent(nil, func(_ *list.List) { timer.Stop() })
	return self
}

func cfCompleteAsync(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.completeAsync: null argument")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.completeAsync: null self")
	}
	supplier, ok := args[1].(*object.Object)
	if !ok || supplier == nil || object.IsNull(supplier) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.completeAsync: supplier is null")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	if err := cfDispatchOnExecutor(fs, nil, func(workerFS *list.List) {
		cfRunSupplierIntoFuture(workerFS, st, supplier)
	}); err != nil {
		return err
	}
	return self
}

func cfCompleteAsyncExecutor(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.completeAsync: null argument")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.completeAsync: null self")
	}
	supplier, ok := args[1].(*object.Object)
	if !ok || supplier == nil || object.IsNull(supplier) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.completeAsync: supplier is null")
	}
	executor, ok := args[2].(*object.Object)
	if !ok || executor == nil || object.IsNull(executor) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.completeAsync: executor is null")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	if err := cfDispatchOnExecutor(fs, executor, func(workerFS *list.List) {
		cfRunSupplierIntoFuture(workerFS, st, supplier)
	}); err != nil {
		return err
	}
	return self
}

// ---------- Chaining helpers ----------

func cfDoThenApply(fs *list.List, self, fnObj, executor *object.Object, async bool) interface{} {
	if self == nil || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenApply: null self")
	}
	if fnObj == nil || object.IsNull(fnObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenApply: function is null")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	dstObj, dstSt := makeCompletableFutureObject()
	st.addOrRunDependent(fs, func(runFS *list.List) {
		st.mu.Lock()
		status := st.status
		res := st.result
		ex := st.exception
		st.mu.Unlock()
		if status == cfStatusCancelled {
			dstSt.completeExceptional(ex, true, runFS)
			return
		}
		if status == cfStatusExceptional {
			dstSt.completeExceptional(ex, false, runFS)
			return
		}
		execFn := func(execFS *list.List) {
			defer func() {
				if r := recover(); r != nil {
					dstSt.completeExceptional(executorFutureExceptionFromPanic(r), false, execFS)
				}
			}()
			out, invoked := invokeFunctionalInterface(execFS, fnObj, "apply", "(Ljava/lang/Object;)Ljava/lang/Object;", res)
			if !invoked {
				dstSt.completeExceptional(makeThrowableFromGErrBlk(
					ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "CompletableFuture.thenApply: Function.apply not found")),
					false, execFS)
				return
			}
			if gerr, ok := out.(*ghelpers.GErrBlk); ok {
				dstSt.completeExceptional(makeThrowableFromGErrBlk(gerr), false, execFS)
				return
			}
			dstSt.completeNormal(out, execFS)
		}
		if async {
			cfDispatchDependent(runFS, executor, execFn, dstSt)
		} else {
			execFn(runFS)
		}
	})
	return dstObj
}

func cfThenApply(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenApply: null argument")
	}
	self, _ := args[0].(*object.Object)
	fnObj, _ := args[1].(*object.Object)
	return cfDoThenApply(fs, self, fnObj, nil, false)
}

func cfThenApplyAsync(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenApplyAsync: null argument")
	}
	self, _ := args[0].(*object.Object)
	fnObj, _ := args[1].(*object.Object)
	return cfDoThenApply(fs, self, fnObj, nil, true)
}

func cfThenApplyAsyncExecutor(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenApplyAsync: null argument")
	}
	self, _ := args[0].(*object.Object)
	fnObj, _ := args[1].(*object.Object)
	execObj, ok := args[2].(*object.Object)
	if !ok || execObj == nil || object.IsNull(execObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenApplyAsync: executor is null")
	}
	return cfDoThenApply(fs, self, fnObj, execObj, true)
}

func cfDoThenAccept(fs *list.List, self, consumerObj, executor *object.Object, async bool) interface{} {
	if self == nil || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenAccept: null self")
	}
	if consumerObj == nil || object.IsNull(consumerObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenAccept: action is null")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	dstObj, dstSt := makeCompletableFutureObject()
	st.addOrRunDependent(fs, func(runFS *list.List) {
		st.mu.Lock()
		status := st.status
		res := st.result
		ex := st.exception
		st.mu.Unlock()
		if status == cfStatusCancelled {
			dstSt.completeExceptional(ex, true, runFS)
			return
		}
		if status == cfStatusExceptional {
			dstSt.completeExceptional(ex, false, runFS)
			return
		}
		execFn := func(execFS *list.List) {
			defer func() {
				if r := recover(); r != nil {
					dstSt.completeExceptional(executorFutureExceptionFromPanic(r), false, execFS)
				}
			}()
			out, invoked := invokeFunctionalInterface(execFS, consumerObj, "accept", "(Ljava/lang/Object;)V", res)
			if !invoked {
				dstSt.completeExceptional(makeThrowableFromGErrBlk(
					ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "CompletableFuture.thenAccept: Consumer.accept not found")),
					false, execFS)
				return
			}
			if gerr, ok := out.(*ghelpers.GErrBlk); ok {
				dstSt.completeExceptional(makeThrowableFromGErrBlk(gerr), false, execFS)
				return
			}
			dstSt.completeNormal(object.Null, execFS)
		}
		if async {
			cfDispatchDependent(runFS, executor, execFn, dstSt)
		} else {
			execFn(runFS)
		}
	})
	return dstObj
}

func cfThenAccept(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenAccept: null argument")
	}
	self, _ := args[0].(*object.Object)
	action, _ := args[1].(*object.Object)
	return cfDoThenAccept(fs, self, action, nil, false)
}

func cfThenAcceptAsync(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenAcceptAsync: null argument")
	}
	self, _ := args[0].(*object.Object)
	action, _ := args[1].(*object.Object)
	return cfDoThenAccept(fs, self, action, nil, true)
}

func cfThenAcceptAsyncExecutor(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenAcceptAsync: null argument")
	}
	self, _ := args[0].(*object.Object)
	action, _ := args[1].(*object.Object)
	execObj, ok := args[2].(*object.Object)
	if !ok || execObj == nil || object.IsNull(execObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenAcceptAsync: executor is null")
	}
	return cfDoThenAccept(fs, self, action, execObj, true)
}

func cfDoThenRun(fs *list.List, self, runnableObj, executor *object.Object, async bool) interface{} {
	if self == nil || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenRun: null self")
	}
	if runnableObj == nil || object.IsNull(runnableObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenRun: action is null")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	dstObj, dstSt := makeCompletableFutureObject()
	st.addOrRunDependent(fs, func(runFS *list.List) {
		st.mu.Lock()
		status := st.status
		ex := st.exception
		st.mu.Unlock()
		if status == cfStatusCancelled {
			dstSt.completeExceptional(ex, true, runFS)
			return
		}
		if status == cfStatusExceptional {
			dstSt.completeExceptional(ex, false, runFS)
			return
		}
		execFn := func(execFS *list.List) {
			cfRunRunnableIntoFuture(execFS, dstSt, runnableObj)
		}
		if async {
			cfDispatchDependent(runFS, executor, execFn, dstSt)
		} else {
			execFn(runFS)
		}
	})
	return dstObj
}

func cfThenRun(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenRun: null argument")
	}
	self, _ := args[0].(*object.Object)
	action, _ := args[1].(*object.Object)
	return cfDoThenRun(fs, self, action, nil, false)
}

func cfThenRunAsync(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenRunAsync: null argument")
	}
	self, _ := args[0].(*object.Object)
	action, _ := args[1].(*object.Object)
	return cfDoThenRun(fs, self, action, nil, true)
}

func cfThenRunAsyncExecutor(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenRunAsync: null argument")
	}
	self, _ := args[0].(*object.Object)
	action, _ := args[1].(*object.Object)
	execObj, ok := args[2].(*object.Object)
	if !ok || execObj == nil || object.IsNull(execObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenRunAsync: executor is null")
	}
	return cfDoThenRun(fs, self, action, execObj, true)
}

func cfDoThenCompose(fs *list.List, self, fnObj, executor *object.Object, async bool) interface{} {
	if self == nil || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenCompose: null self")
	}
	if fnObj == nil || object.IsNull(fnObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenCompose: function is null")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	dstObj, dstSt := makeCompletableFutureObject()
	st.addOrRunDependent(fs, func(runFS *list.List) {
		st.mu.Lock()
		status := st.status
		res := st.result
		ex := st.exception
		st.mu.Unlock()
		if status == cfStatusCancelled {
			dstSt.completeExceptional(ex, true, runFS)
			return
		}
		if status == cfStatusExceptional {
			dstSt.completeExceptional(ex, false, runFS)
			return
		}
		execFn := func(execFS *list.List) {
			defer func() {
				if r := recover(); r != nil {
					dstSt.completeExceptional(executorFutureExceptionFromPanic(r), false, execFS)
				}
			}()
			out, invoked := invokeFunctionalInterface(execFS, fnObj, "apply", "(Ljava/lang/Object;)Ljava/lang/Object;", res)
			if !invoked {
				dstSt.completeExceptional(makeThrowableFromGErrBlk(
					ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "CompletableFuture.thenCompose: Function.apply not found")),
					false, execFS)
				return
			}
			if gerr, ok := out.(*ghelpers.GErrBlk); ok {
				dstSt.completeExceptional(makeThrowableFromGErrBlk(gerr), false, execFS)
				return
			}
			nextCF, ok := out.(*object.Object)
			if !ok || nextCF == nil || object.IsNull(nextCF) {
				dstSt.completeExceptional(makeThrowableFromGErrBlk(
					ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenCompose: returned null stage")),
					false, execFS)
				return
			}
			nextSt, stErr := getOrInitCompletableFutureState(nextCF)
			if stErr != nil {
				if gerr, ok := stErr.(*ghelpers.GErrBlk); ok {
					dstSt.completeExceptional(makeThrowableFromGErrBlk(gerr), false, execFS)
				}
				return
			}
			nextSt.addOrRunDependent(execFS, func(innerFS *list.List) {
				nextSt.mu.Lock()
				nStatus := nextSt.status
				nRes := nextSt.result
				nEx := nextSt.exception
				nextSt.mu.Unlock()
				switch nStatus {
				case cfStatusNormal:
					dstSt.completeNormal(nRes, innerFS)
				case cfStatusCancelled:
					dstSt.completeExceptional(nEx, true, innerFS)
				case cfStatusExceptional:
					dstSt.completeExceptional(nEx, false, innerFS)
				}
			})
		}
		if async {
			cfDispatchDependent(runFS, executor, execFn, dstSt)
		} else {
			execFn(runFS)
		}
	})
	return dstObj
}

func cfThenCompose(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenCompose: null argument")
	}
	self, _ := args[0].(*object.Object)
	fnObj, _ := args[1].(*object.Object)
	return cfDoThenCompose(fs, self, fnObj, nil, false)
}

func cfThenComposeAsync(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenComposeAsync: null argument")
	}
	self, _ := args[0].(*object.Object)
	fnObj, _ := args[1].(*object.Object)
	return cfDoThenCompose(fs, self, fnObj, nil, true)
}

func cfThenComposeAsyncExecutor(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenComposeAsync: null argument")
	}
	self, _ := args[0].(*object.Object)
	fnObj, _ := args[1].(*object.Object)
	execObj, ok := args[2].(*object.Object)
	if !ok || execObj == nil || object.IsNull(execObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenComposeAsync: executor is null")
	}
	return cfDoThenCompose(fs, self, fnObj, execObj, true)
}

func cfDoThenCombine(fs *list.List, self, otherObj, fnObj, executor *object.Object, async bool) interface{} {
	if self == nil || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenCombine: null self")
	}
	if otherObj == nil || object.IsNull(otherObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenCombine: other stage is null")
	}
	if fnObj == nil || object.IsNull(fnObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenCombine: BiFunction is null")
	}
	st1, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	st2, err := getOrInitCompletableFutureState(otherObj)
	if err != nil {
		return err
	}

	dstObj, dstSt := makeCompletableFutureObject()
	var triggered atomic.Bool

	tryComplete := func(runFS *list.List) {
		st1.mu.Lock()
		s1 := st1.status
		r1 := st1.result
		e1 := st1.exception
		st1.mu.Unlock()
		if s1 == cfStatusPending {
			return
		}
		st2.mu.Lock()
		s2 := st2.status
		r2 := st2.result
		e2 := st2.exception
		st2.mu.Unlock()
		if s2 == cfStatusPending {
			return
		}
		if !triggered.CompareAndSwap(false, true) {
			return
		}
		if s1 == cfStatusCancelled {
			dstSt.completeExceptional(e1, true, runFS)
			return
		}
		if s1 == cfStatusExceptional {
			dstSt.completeExceptional(e1, false, runFS)
			return
		}
		if s2 == cfStatusCancelled {
			dstSt.completeExceptional(e2, true, runFS)
			return
		}
		if s2 == cfStatusExceptional {
			dstSt.completeExceptional(e2, false, runFS)
			return
		}
		execFn := func(execFS *list.List) {
			defer func() {
				if r := recover(); r != nil {
					dstSt.completeExceptional(executorFutureExceptionFromPanic(r), false, execFS)
				}
			}()
			out, invoked := invokeFunctionalInterface(execFS, fnObj, "apply", "(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;", r1, r2)
			if !invoked {
				dstSt.completeExceptional(makeThrowableFromGErrBlk(
					ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "CompletableFuture.thenCombine: BiFunction.apply not found")),
					false, execFS)
				return
			}
			if gerr, ok := out.(*ghelpers.GErrBlk); ok {
				dstSt.completeExceptional(makeThrowableFromGErrBlk(gerr), false, execFS)
				return
			}
			dstSt.completeNormal(out, execFS)
		}
		if async {
			cfDispatchDependent(runFS, executor, execFn, dstSt)
		} else {
			execFn(runFS)
		}
	}

	st1.addOrRunDependent(fs, tryComplete)
	st2.addOrRunDependent(fs, tryComplete)
	return dstObj
}

func cfThenCombine(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenCombine: null argument")
	}
	self, _ := args[0].(*object.Object)
	other, _ := args[1].(*object.Object)
	fnObj, _ := args[2].(*object.Object)
	return cfDoThenCombine(fs, self, other, fnObj, nil, false)
}

func cfThenCombineAsync(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenCombineAsync: null argument")
	}
	self, _ := args[0].(*object.Object)
	other, _ := args[1].(*object.Object)
	fnObj, _ := args[2].(*object.Object)
	return cfDoThenCombine(fs, self, other, fnObj, nil, true)
}

func cfThenCombineAsyncExecutor(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 4 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenCombineAsync: null argument")
	}
	self, _ := args[0].(*object.Object)
	other, _ := args[1].(*object.Object)
	fnObj, _ := args[2].(*object.Object)
	execObj, ok := args[3].(*object.Object)
	if !ok || execObj == nil || object.IsNull(execObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.thenCombineAsync: executor is null")
	}
	return cfDoThenCombine(fs, self, other, fnObj, execObj, true)
}

func cfExceptionally(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.exceptionally: null argument")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.exceptionally: null self")
	}
	fnObj, ok := args[1].(*object.Object)
	if !ok || fnObj == nil || object.IsNull(fnObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.exceptionally: function is null")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	dstObj, dstSt := makeCompletableFutureObject()
	st.addOrRunDependent(fs, func(runFS *list.List) {
		st.mu.Lock()
		status := st.status
		res := st.result
		ex := st.exception
		st.mu.Unlock()
		if status == cfStatusNormal {
			dstSt.completeNormal(res, runFS)
			return
		}
		if ex == nil {
			cls := "java/lang/RuntimeException"
			ex = object.MakeEmptyObjectWithClassName(&cls)
		}
		out, invoked := invokeFunctionalInterface(runFS, fnObj, "apply", "(Ljava/lang/Object;)Ljava/lang/Object;", ex)
		if !invoked {
			dstSt.completeExceptional(makeThrowableFromGErrBlk(
				ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "CompletableFuture.exceptionally: Function.apply not found")),
				false, runFS)
			return
		}
		if gerr, ok := out.(*ghelpers.GErrBlk); ok {
			dstSt.completeExceptional(makeThrowableFromGErrBlk(gerr), false, runFS)
			return
		}
		dstSt.completeNormal(out, runFS)
	})
	return dstObj
}

func cfHandle(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.handle: null argument")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.handle: null self")
	}
	fnObj, ok := args[1].(*object.Object)
	if !ok || fnObj == nil || object.IsNull(fnObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.handle: BiFunction is null")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	dstObj, dstSt := makeCompletableFutureObject()
	st.addOrRunDependent(fs, func(runFS *list.List) {
		st.mu.Lock()
		status := st.status
		res := st.result
		ex := st.exception
		st.mu.Unlock()
		var valArg interface{} = object.Null
		var exArg interface{} = object.Null
		if status == cfStatusNormal {
			valArg = res
		} else {
			if ex != nil {
				exArg = ex
			}
		}
		out, invoked := invokeFunctionalInterface(runFS, fnObj, "apply", "(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;", valArg, exArg)
		if !invoked {
			dstSt.completeExceptional(makeThrowableFromGErrBlk(
				ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "CompletableFuture.handle: BiFunction.apply not found")),
				false, runFS)
			return
		}
		if gerr, ok := out.(*ghelpers.GErrBlk); ok {
			dstSt.completeExceptional(makeThrowableFromGErrBlk(gerr), false, runFS)
			return
		}
		dstSt.completeNormal(out, runFS)
	})
	return dstObj
}

func cfWhenComplete(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.whenComplete: null argument")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.whenComplete: null self")
	}
	actionObj, ok := args[1].(*object.Object)
	if !ok || actionObj == nil || object.IsNull(actionObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CompletableFuture.whenComplete: BiConsumer is null")
	}
	st, err := getOrInitCompletableFutureState(self)
	if err != nil {
		return err
	}
	dstObj, dstSt := makeCompletableFutureObject()
	st.addOrRunDependent(fs, func(runFS *list.List) {
		st.mu.Lock()
		status := st.status
		res := st.result
		ex := st.exception
		st.mu.Unlock()
		var valArg interface{} = object.Null
		var exArg interface{} = object.Null
		if status == cfStatusNormal {
			valArg = res
		} else if ex != nil {
			exArg = ex
		}
		out, _ := invokeFunctionalInterface(runFS, actionObj, "accept", "(Ljava/lang/Object;Ljava/lang/Object;)V", valArg, exArg)
		if status == cfStatusNormal {
			if gerr, ok := out.(*ghelpers.GErrBlk); ok {
				dstSt.completeExceptional(makeThrowableFromGErrBlk(gerr), false, runFS)
				return
			}
			dstSt.completeNormal(res, runFS)
		} else if status == cfStatusCancelled {
			dstSt.completeExceptional(ex, true, runFS)
		} else {
			dstSt.completeExceptional(ex, false, runFS)
		}
	})
	return dstObj
}
