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

// Load_Util_Concurrent_RecursiveAction registers all java.util.concurrent.RecursiveAction methods.
func Load_Util_Concurrent_RecursiveAction() {
	ghelpers.MethodSignatures["java/util/concurrent/RecursiveAction.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/util/concurrent/RecursiveAction.<init>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: recursiveActionInit}

	ghelpers.MethodSignatures["java/util/concurrent/RecursiveAction.getRawResult()Ljava/lang/Void;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: recursiveActionGetRawResult}

	ghelpers.MethodSignatures["java/util/concurrent/RecursiveAction.getRawResult()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: recursiveActionGetRawResult}

	ghelpers.MethodSignatures["java/util/concurrent/RecursiveAction.setRawResult(Ljava/lang/Void;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: recursiveActionSetRawResult}

	ghelpers.MethodSignatures["java/util/concurrent/RecursiveAction.setRawResult(Ljava/lang/Object;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: recursiveActionSetRawResult}

	ghelpers.MethodSignatures["java/util/concurrent/RecursiveAction.exec()Z"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: recursiveActionExec}
}

func recursiveActionInit(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "RecursiveAction.<init>: null parameters")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "RecursiveAction.<init>: self is null")
	}
	_, err := getOrInitForkJoinTaskState(self)
	return err
}

func recursiveActionGetRawResult(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "RecursiveAction.getRawResult: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "RecursiveAction.getRawResult: null self")
	}
	return object.Null
}

func recursiveActionSetRawResult(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "RecursiveAction.setRawResult: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "RecursiveAction.setRawResult: null self")
	}
	return nil
}

func recursiveActionExec(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "RecursiveAction.exec: null self")
	}
	self, ok := args[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "RecursiveAction.exec: null self")
	}
	fjtInvokeUserJavaMethod(fs, self, "compute", "()V")
	return types.JavaBoolTrue
}
