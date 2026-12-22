/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaUtil

import (
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/javaLang"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/statics"
	"jacobin/src/types"
	"sync/atomic"
)

// Load_Util_Concurrent_ThreadFactory registers java.util.concurrent.ThreadFactory G-functions.
func Load_Util_Concurrent_ThreadFactory() {
	ghelpers.MethodSignatures["java/util/concurrent/ThreadFactory.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/util/concurrent/ThreadFactory.newThread(Ljava/lang/Runnable;)Ljava/lang/Thread;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: defaultThreadFactoryNewThread}
}

var threadFactoryClassName = "java/util/concurrent/ThreadFactory"

var tfNextPoolID atomic.Int64

type threadFactoryState struct {
	poolNum   int64
	threadSeq atomic.Int64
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
	thObj.FieldTable["name"] = object.Field{Ftype: types.JavaByteArray, Fvalue: object.JavaByteArrayFromGoString(name)}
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
