/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaUtil

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
	"runtime"
	"time"
)

const cachedPoolKeepAlive = 60 * time.Second

// Load_Util_Concurrent_Executors registers all java.util.concurrent.Executors methods.
func Load_Util_Concurrent_Executors() {
	ghelpers.MethodSignatures["java/util/concurrent/Executors.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/util/concurrent/Executors.newFixedThreadPool(I)Ljava/util/concurrent/ExecutorService;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: executorsNewFixedThreadPool}

	ghelpers.MethodSignatures["java/util/concurrent/Executors.newFixedThreadPool(ILjava/util/concurrent/ThreadFactory;)Ljava/util/concurrent/ExecutorService;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: executorsNewFixedThreadPoolWithFactory}

	ghelpers.MethodSignatures["java/util/concurrent/Executors.newWorkStealingPool()Ljava/util/concurrent/ExecutorService;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorsNewWorkStealingPoolDefault}

	ghelpers.MethodSignatures["java/util/concurrent/Executors.newWorkStealingPool(I)Ljava/util/concurrent/ExecutorService;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: executorsNewWorkStealingPool}

	ghelpers.MethodSignatures["java/util/concurrent/Executors.newSingleThreadExecutor()Ljava/util/concurrent/ExecutorService;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorsNewSingleThreadExecutor}

	ghelpers.MethodSignatures["java/util/concurrent/Executors.newSingleThreadExecutor(Ljava/util/concurrent/ThreadFactory;)Ljava/util/concurrent/ExecutorService;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: executorsNewSingleThreadExecutorWithFactory}

	ghelpers.MethodSignatures["java/util/concurrent/Executors.newCachedThreadPool()Ljava/util/concurrent/ExecutorService;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorsNewCachedThreadPool}

	ghelpers.MethodSignatures["java/util/concurrent/Executors.newCachedThreadPool(Ljava/util/concurrent/ThreadFactory;)Ljava/util/concurrent/ExecutorService;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: executorsNewCachedThreadPoolWithFactory}

	ghelpers.MethodSignatures["java/util/concurrent/Executors.newThreadPerTaskExecutor(Ljava/util/concurrent/ThreadFactory;)Ljava/util/concurrent/ExecutorService;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: executorsNewThreadPerTaskExecutor}

	ghelpers.MethodSignatures["java/util/concurrent/Executors.newVirtualThreadPerTaskExecutor()Ljava/util/concurrent/ExecutorService;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorsNewVirtualThreadPerTaskExecutor}

	ghelpers.MethodSignatures["java/util/concurrent/Executors.unconfigurableExecutorService(Ljava/util/concurrent/ExecutorService;)Ljava/util/concurrent/ExecutorService;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: executorsUnconfigurableExecutorService}

	ghelpers.MethodSignatures["java/util/concurrent/Executors.defaultThreadFactory()Ljava/util/concurrent/ThreadFactory;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorsDefaultThreadFactory}

	ghelpers.MethodSignatures["java/util/concurrent/Executors.privilegedThreadFactory()Ljava/util/concurrent/ThreadFactory;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorsDefaultThreadFactory}

	ghelpers.MethodSignatures["java/util/concurrent/Executors.callable(Ljava/lang/Runnable;)Ljava/util/concurrent/Callable;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: executorsCallableRunnable}

	ghelpers.MethodSignatures["java/util/concurrent/Executors.callable(Ljava/lang/Runnable;Ljava/lang/Object;)Ljava/util/concurrent/Callable;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: executorsCallableRunnableResult}

	ghelpers.MethodSignatures["java/util/concurrent/Executors.callable(Ljava/security/PrivilegedAction;)Ljava/util/concurrent/Callable;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: executorsCallablePrivilegedAction}

	ghelpers.MethodSignatures["java/util/concurrent/Executors.callable(Ljava/security/PrivilegedExceptionAction;)Ljava/util/concurrent/Callable;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: executorsCallablePrivilegedExceptionAction}

	ghelpers.MethodSignatures["java/util/concurrent/Executors.privilegedCallable(Ljava/util/concurrent/Callable;)Ljava/util/concurrent/Callable;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: executorsPrivilegedCallable}

	ghelpers.MethodSignatures["java/util/concurrent/Executors.privilegedCallableUsingCurrentClassLoader(Ljava/util/concurrent/Callable;)Ljava/util/concurrent/Callable;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: executorsPrivilegedCallable}

	// ScheduledExecutorService factories
	ghelpers.MethodSignatures["java/util/concurrent/Executors.newSingleThreadScheduledExecutor()Ljava/util/concurrent/ScheduledExecutorService;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorsNewSingleThreadScheduledExecutor}

	ghelpers.MethodSignatures["java/util/concurrent/Executors.newSingleThreadScheduledExecutor(Ljava/util/concurrent/ThreadFactory;)Ljava/util/concurrent/ScheduledExecutorService;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: executorsNewSingleThreadScheduledExecutorWithFactory}

	ghelpers.MethodSignatures["java/util/concurrent/Executors.newScheduledThreadPool(I)Ljava/util/concurrent/ScheduledExecutorService;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: executorsNewScheduledThreadPool}

	ghelpers.MethodSignatures["java/util/concurrent/Executors.newScheduledThreadPool(ILjava/util/concurrent/ThreadFactory;)Ljava/util/concurrent/ScheduledExecutorService;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: executorsNewScheduledThreadPoolWithFactory}

	ghelpers.MethodSignatures["java/util/concurrent/Executors.unconfigurableScheduledExecutorService(Ljava/util/concurrent/ScheduledExecutorService;)Ljava/util/concurrent/ScheduledExecutorService;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: executorsUnconfigurableScheduledExecutorService}
}

func executorsNewFixedThreadPool(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Executors.newFixedThreadPool: missing nThreads")
	}
	nVal, ok := ghelpers.GetInt64Val(params[0])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Executors.newFixedThreadPool: invalid nThreads")
	}
	nThreads := int32(nVal)
	if nThreads <= 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Executors.newFixedThreadPool: nThreads must be > 0")
	}
	return makeExecutorServiceObject(esModeFixed, nThreads, 0, object.Null)
}

func executorsNewFixedThreadPoolWithFactory(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Executors.newFixedThreadPool: insufficient arguments")
	}
	nVal, ok := ghelpers.GetInt64Val(params[0])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Executors.newFixedThreadPool: invalid nThreads")
	}
	nThreads := int32(nVal)
	if nThreads <= 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Executors.newFixedThreadPool: nThreads must be > 0")
	}
	tf, ok := params[1].(*object.Object)
	if !ok || object.IsNull(tf) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Executors.newFixedThreadPool: null ThreadFactory")
	}
	return makeExecutorServiceObject(esModeFixed, nThreads, 0, tf)
}

func executorsNewSingleThreadExecutor(_ []interface{}) interface{} {
	return makeExecutorServiceObject(esModeFixed, 1, 0, object.Null)
}

func executorsNewSingleThreadExecutorWithFactory(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Executors.newSingleThreadExecutor: null ThreadFactory")
	}
	tf, ok := params[0].(*object.Object)
	if !ok || object.IsNull(tf) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Executors.newSingleThreadExecutor: null ThreadFactory")
	}
	return makeExecutorServiceObject(esModeFixed, 1, 0, tf)
}

func executorsNewCachedThreadPool(_ []interface{}) interface{} {
	return makeExecutorServiceObject(esModeCached, 0, cachedPoolKeepAlive, object.Null)
}

func executorsNewCachedThreadPoolWithFactory(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Executors.newCachedThreadPool: null ThreadFactory")
	}
	tf, ok := params[0].(*object.Object)
	if !ok || object.IsNull(tf) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Executors.newCachedThreadPool: null ThreadFactory")
	}
	return makeExecutorServiceObject(esModeCached, 0, cachedPoolKeepAlive, tf)
}

func executorsNewWorkStealingPoolDefault(_ []interface{}) interface{} {
	p := int32(runtime.NumCPU())
	if p < 1 {
		p = 1
	}
	if p > fjpMaxParallelism {
		p = fjpMaxParallelism
	}
	poolObj := object.MakeEmptyObjectWithClassName(&forkJoinPoolClassName)
	st := newForkJoinPoolState(poolObj, p, true, false, object.Null, object.Null)
	poolObj.FieldTable["fjpState"] = object.Field{Ftype: types.Ref, Fvalue: st}
	return poolObj
}

func executorsNewWorkStealingPool(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Executors.newWorkStealingPool: missing parallelism")
	}
	pVal, ok := ghelpers.GetInt64Val(params[0])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Executors.newWorkStealingPool: invalid parallelism")
	}
	p := int32(pVal)
	if p <= 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Executors.newWorkStealingPool: parallelism must be > 0")
	}
	if p > fjpMaxParallelism {
		p = fjpMaxParallelism
	}
	poolObj := object.MakeEmptyObjectWithClassName(&forkJoinPoolClassName)
	st := newForkJoinPoolState(poolObj, p, true, false, object.Null, object.Null)
	poolObj.FieldTable["fjpState"] = object.Field{Ftype: types.Ref, Fvalue: st}
	return poolObj
}

func executorsNewThreadPerTaskExecutor(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Executors.newThreadPerTaskExecutor: null ThreadFactory")
	}
	tf, ok := params[0].(*object.Object)
	if !ok || object.IsNull(tf) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Executors.newThreadPerTaskExecutor: null ThreadFactory")
	}
	return makeExecutorServiceObject(esModeThreadPerTask, 0, 0, tf)
}

func executorsNewVirtualThreadPerTaskExecutor(_ []interface{}) interface{} {
	return makeExecutorServiceObject(esModeThreadPerTask, 0, 0, object.Null)
}

func executorsUnconfigurableExecutorService(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Executors.unconfigurableExecutorService: null executor")
	}
	execObj, ok := params[0].(*object.Object)
	if !ok || object.IsNull(execObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Executors.unconfigurableExecutorService: null executor")
	}

	// If wrapping an existing ExecutorService with esState, share its state in a new ExecutorService wrapper.
	execObj.ThMutex.RLock()
	esFld, hasEs := execObj.FieldTable["esState"]
	_, hasFjp := execObj.FieldTable["fjpState"]
	_, hasSes := execObj.FieldTable["sesState"]
	execObj.ThMutex.RUnlock()

	wrapper := object.MakeEmptyObjectWithClassName(&executorServiceClassName)
	if hasEs {
		if st, ok := esFld.Fvalue.(*executorServiceState); ok && st != nil {
			wrapper.FieldTable["esState"] = object.Field{Ftype: types.Ref, Fvalue: st}
			return wrapper
		}
	}
	if hasFjp {
		st := newExecutorServiceState(esModeFixed, 1, 0, object.Null)
		st.delegateFJP = execObj
		wrapper.FieldTable["esState"] = object.Field{Ftype: types.Ref, Fvalue: st}
		return wrapper
	}
	if hasSes {
		st := newExecutorServiceState(esModeFixed, 1, 0, object.Null)
		st.delegateSES = execObj
		wrapper.FieldTable["esState"] = object.Field{Ftype: types.Ref, Fvalue: st}
		return wrapper
	}
	return execObj
}

func executorsNewSingleThreadScheduledExecutor(_ []interface{}) interface{} {
	return makeScheduledExecutorServiceObject(1, object.Null)
}

func executorsNewSingleThreadScheduledExecutorWithFactory(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Executors.newSingleThreadScheduledExecutor: null ThreadFactory")
	}
	tf, ok := params[0].(*object.Object)
	if !ok || object.IsNull(tf) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Executors.newSingleThreadScheduledExecutor: null ThreadFactory")
	}
	return makeScheduledExecutorServiceObject(1, tf)
}

func executorsNewScheduledThreadPool(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Executors.newScheduledThreadPool: missing corePoolSize")
	}
	nVal, ok := ghelpers.GetInt64Val(params[0])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Executors.newScheduledThreadPool: invalid corePoolSize")
	}
	corePoolSize := int32(nVal)
	if corePoolSize < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Executors.newScheduledThreadPool: corePoolSize must be >= 0")
	}
	return makeScheduledExecutorServiceObject(corePoolSize, object.Null)
}

func executorsNewScheduledThreadPoolWithFactory(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Executors.newScheduledThreadPool: insufficient arguments")
	}
	nVal, ok := ghelpers.GetInt64Val(params[0])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Executors.newScheduledThreadPool: invalid corePoolSize")
	}
	corePoolSize := int32(nVal)
	if corePoolSize < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Executors.newScheduledThreadPool: corePoolSize must be >= 0")
	}
	tf, ok := params[1].(*object.Object)
	if !ok || object.IsNull(tf) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Executors.newScheduledThreadPool: null ThreadFactory")
	}
	return makeScheduledExecutorServiceObject(corePoolSize, tf)
}

func executorsUnconfigurableScheduledExecutorService(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Executors.unconfigurableScheduledExecutorService: null executor")
	}
	execObj, ok := params[0].(*object.Object)
	if !ok || object.IsNull(execObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Executors.unconfigurableScheduledExecutorService: null executor")
	}

	execObj.ThMutex.RLock()
	sesFld, hasSes := execObj.FieldTable["sesState"]
	execObj.ThMutex.RUnlock()

	if hasSes {
		if st, ok := sesFld.Fvalue.(*scheduledExecutorServiceState); ok && st != nil {
			wrapper := object.MakeEmptyObjectWithClassName(&scheduledExecutorServiceClassName)
			wrapper.FieldTable["sesState"] = object.Field{Ftype: types.Ref, Fvalue: st}
			return wrapper
		}
	}
	return execObj
}

func executorsDefaultThreadFactory(_ []interface{}) interface{} {
	tfObj := object.MakeEmptyObjectWithClassName(&threadFactoryClassName)
	tfState := &threadFactoryState{
		poolNum: tfNextPoolID.Add(1),
	}
	tfObj.FieldTable["tfState"] = object.Field{Ftype: types.Ref, Fvalue: tfState}
	return tfObj
}

func makeCallableAdapter(kind int, target *object.Object, result interface{}) *object.Object {
	if result == nil {
		result = object.Null
	}
	cObj := object.MakeEmptyObjectWithClassName(&callableClassName)
	cObj.FieldTable["callableAdapter"] = object.Field{
		Ftype: types.Ref,
		Fvalue: &callableAdapterState{
			kind:   kind,
			target: target,
			result: result,
		},
	}
	return cObj
}

func executorsCallableRunnable(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Executors.callable: null task")
	}
	task, ok := params[0].(*object.Object)
	if !ok || object.IsNull(task) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Executors.callable: null task")
	}
	return makeCallableAdapter(callableKindRunnable, task, object.Null)
}

func executorsCallableRunnableResult(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Executors.callable: insufficient arguments")
	}
	task, ok := params[0].(*object.Object)
	if !ok || object.IsNull(task) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Executors.callable: null task")
	}
	return makeCallableAdapter(callableKindRunnable, task, params[1])
}

func executorsCallablePrivilegedAction(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Executors.callable: null action")
	}
	action, ok := params[0].(*object.Object)
	if !ok || object.IsNull(action) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Executors.callable: null action")
	}
	return makeCallableAdapter(callableKindPrivilegedAction, action, object.Null)
}

func executorsCallablePrivilegedExceptionAction(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Executors.callable: null action")
	}
	action, ok := params[0].(*object.Object)
	if !ok || object.IsNull(action) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Executors.callable: null action")
	}
	return makeCallableAdapter(callableKindPrivilegedExceptionAction, action, object.Null)
}

func executorsPrivilegedCallable(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Executors.privilegedCallable: null callable")
	}
	callable, ok := params[0].(*object.Object)
	if !ok || object.IsNull(callable) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Executors.privilegedCallable: null callable")
	}
	return makeCallableAdapter(callableKindDelegate, callable, object.Null)
}
