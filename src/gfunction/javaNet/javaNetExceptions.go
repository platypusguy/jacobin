/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaNet

import (
	"container/list"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/javaLang"
	"jacobin/src/object"
	"jacobin/src/types"
)

func Load_Net_Exceptions() {
	registerSimpleNetException("java/net/UnknownHostException")
	registerSimpleNetException("java/net/ConnectException")
	registerSimpleNetException("java/net/BindException")
	registerSimpleNetException("java/net/NoRouteToHostException")
	registerSimpleNetException("java/net/SocketTimeoutException")

	// java.net.SocketException also has (String, Throwable) and (Throwable) constructors
	registerSimpleNetException("java/net/SocketException")

	ghelpers.MethodSignatures["java/net/SocketException.<init>(Ljava/lang/Throwable;)V"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    javaLang.ThrowableInitThrowable,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/net/SocketException.<init>(Ljava/lang/String;Ljava/lang/Throwable;)V"] =
		ghelpers.GMeth{
			ParamSlots:   2,
			GFunction:    socketExceptionInitStringThrowable,
			NeedsContext: true,
		}
}

func registerSimpleNetException(className string) {
	ghelpers.MethodSignatures[className+".<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures[className+".<init>()V"] =
		ghelpers.GMeth{
			ParamSlots:   0,
			GFunction:    javaLang.ThrowableInitNull,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures[className+".<init>(Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    javaLang.ThrowableInitString,
			NeedsContext: true,
		}
}

func socketExceptionInitStringThrowable(params []any) any {
	var frameStack *list.List
	var thisObj *object.Object
	var msgObj any
	var causeObj any

	switch len(params) {
	case 4:
		if fs, ok := params[0].(*list.List); ok {
			frameStack = fs
		}
		thisObj, _ = params[1].(*object.Object)
		msgObj = params[2]
		causeObj = params[3]
	case 3:
		thisObj, _ = params[0].(*object.Object)
		msgObj = params[1]
		causeObj = params[2]
	default:
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "SocketException.<init>(String, Throwable): invalid parameter count")
	}

	if thisObj == nil || object.IsNull(thisObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SocketException.<init>: null receiver")
	}

	if msgObj == nil {
		msgObj = object.Null
	}
	if causeObj == nil {
		causeObj = object.Null
	}

	thisObj.FieldTable["detailMessage"] = object.Field{Ftype: types.StringClassName, Fvalue: msgObj}
	thisObj.FieldTable["cause"] = object.Field{Ftype: types.ClassNameThrowable, Fvalue: causeObj}

	if frameStack != nil {
		_ = javaLang.FillInStackTrace([]any{frameStack, thisObj})
	}
	return nil
}
