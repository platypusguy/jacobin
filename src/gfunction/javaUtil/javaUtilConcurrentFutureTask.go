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
)

// Load_Util_Concurrent_FutureTask registers java.util.concurrent.FutureTask G-functions.
func Load_Util_Concurrent_FutureTask() {
	ghelpers.MethodSignatures["java/util/concurrent/FutureTask.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/util/concurrent/FutureTask.<init>(Ljava/lang/Runnable;Ljava/lang/Object;)V"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: futureTaskInitRunnableResult}

	ghelpers.MethodSignatures["java/util/concurrent/FutureTask.<init>(Ljava/util/concurrent/Callable;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: futureTaskInitCallable}

	ghelpers.MethodSignatures["java/util/concurrent/FutureTask.cancel(Z)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: executorFutureCancel}

	ghelpers.MethodSignatures["java/util/concurrent/FutureTask.exceptionNow()Ljava/lang/Throwable;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorFutureExceptionNow}

	ghelpers.MethodSignatures["java/util/concurrent/FutureTask.get()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: executorFutureGet}

	ghelpers.MethodSignatures["java/util/concurrent/FutureTask.get(JLjava/util/concurrent/TimeUnit;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: executorFutureGetTimeout}

	ghelpers.MethodSignatures["java/util/concurrent/FutureTask.isCancelled()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorFutureIsCancelled}

	ghelpers.MethodSignatures["java/util/concurrent/FutureTask.isDone()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorFutureIsDone}

	ghelpers.MethodSignatures["java/util/concurrent/FutureTask.resultNow()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorFutureResultNow}

	ghelpers.MethodSignatures["java/util/concurrent/FutureTask.run()V"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: futureTaskRun}

	ghelpers.MethodSignatures["java/util/concurrent/FutureTask.state()Ljava/util/concurrent/Future$State;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: executorFutureStateMethod}
}

var futureTaskClassName = "java/util/concurrent/FutureTask"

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
