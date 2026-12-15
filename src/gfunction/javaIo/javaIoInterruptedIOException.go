/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaIo

import (
	"container/list"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
)

func Load_Io_InterruptedIOException() {
	ghelpers.MethodSignatures["java/io/InterruptedIOException.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/io/InterruptedIOException.<init>()V"] =
		ghelpers.GMeth{
			ParamSlots:   0,
			GFunction:    interruptedIOExceptionInitNull,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/io/InterruptedIOException.<init>(Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    interruptedIOExceptionInitString,
			NeedsContext: true,
		}
}

func interruptedIOExceptionInitNull(params []any) any {
	var frameStack *list.List
	var thisObj *object.Object
	switch len(params) {
	case 2:
		frameStack, _ = params[0].(*list.List)
		thisObj, _ = params[1].(*object.Object)
	case 1:
		thisObj, _ = params[0].(*object.Object)
	default:
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "InterruptedIOException.<init>: invalid parameter count")
	}
	if thisObj == nil || object.IsNull(thisObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "InterruptedIOException.<init>: null receiver")
	}
	thisObj.FieldTable["detailMessage"] = object.Field{Ftype: types.StringClassName, Fvalue: object.Null}
	thisObj.FieldTable["cause"] = object.Field{Ftype: types.ClassNameThrowable, Fvalue: object.Null}
	thisObj.FieldTable["bytesTransferred"] = object.Field{Ftype: types.Int, Fvalue: int64(0)}
	if frameStack != nil {
		if gm, ok := ghelpers.MethodSignatures["java/lang/Throwable.fillInStackTrace()Ljava/lang/Throwable;"]; ok && gm.GFunction != nil {
			_ = gm.GFunction([]any{frameStack, thisObj})
		}
	}
	return nil
}

func interruptedIOExceptionInitString(params []any) any {
	var frameStack *list.List
	var thisObj *object.Object
	var msgObj any = object.Null
	switch len(params) {
	case 3:
		frameStack, _ = params[0].(*list.List)
		thisObj, _ = params[1].(*object.Object)
		if params[2] != nil {
			msgObj = params[2]
		}
	case 2:
		thisObj, _ = params[0].(*object.Object)
		if params[1] != nil {
			msgObj = params[1]
		}
	default:
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "InterruptedIOException.<init>(String): invalid parameter count")
	}
	if thisObj == nil || object.IsNull(thisObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "InterruptedIOException.<init>: null receiver")
	}
	thisObj.FieldTable["detailMessage"] = object.Field{Ftype: types.StringClassName, Fvalue: msgObj}
	thisObj.FieldTable["cause"] = object.Field{Ftype: types.ClassNameThrowable, Fvalue: object.Null}
	thisObj.FieldTable["bytesTransferred"] = object.Field{Ftype: types.Int, Fvalue: int64(0)}
	if frameStack != nil {
		if gm, ok := ghelpers.MethodSignatures["java/lang/Throwable.fillInStackTrace()Ljava/lang/Throwable;"]; ok && gm.GFunction != nil {
			_ = gm.GFunction([]any{frameStack, thisObj})
		}
	}
	return nil
}
