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
)

// Load_Util_Concurrent_Callable registers java.util.concurrent.Callable G-functions.
func Load_Util_Concurrent_Callable() {
	ghelpers.MethodSignatures["java/util/concurrent/Callable.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/util/concurrent/Callable.call()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: callableAdapterCall}
}

var callableClassName = "java/util/concurrent/Callable"

const (
	callableKindRunnable                  = 1
	callableKindPrivilegedAction          = 2
	callableKindPrivilegedExceptionAction = 3
	callableKindDelegate                  = 4
)

type callableAdapterState struct {
	kind   int
	target *object.Object
	result interface{}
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
