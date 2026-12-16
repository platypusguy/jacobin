/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaNet

import (
	"container/list"
	"fmt"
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
	registerSimpleNetException("java/net/MalformedURLException")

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

	// java.net.URISyntaxException
	ghelpers.MethodSignatures["java/net/URISyntaxException.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/net/URISyntaxException.<init>(Ljava/lang/String;Ljava/lang/String;I)V"] =
		ghelpers.GMeth{
			ParamSlots:   3,
			GFunction:    uriSyntaxExceptionInit3,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/net/URISyntaxException.<init>(Ljava/lang/String;Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots:   2,
			GFunction:    uriSyntaxExceptionInit2,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/net/URISyntaxException.getInput()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriSyntaxExceptionGetInput,
		}

	ghelpers.MethodSignatures["java/net/URISyntaxException.getReason()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriSyntaxExceptionGetReason,
		}

	ghelpers.MethodSignatures["java/net/URISyntaxException.getIndex()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriSyntaxExceptionGetIndex,
		}

	ghelpers.MethodSignatures["java/net/URISyntaxException.getMessage()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriSyntaxExceptionGetMessage,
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

func uriSyntaxExceptionInit2(params []any) any {
	switch len(params) {
	case 4:
		return uriSyntaxExceptionInit3([]any{params[0], params[1], params[2], params[3], int64(-1)})
	case 3:
		return uriSyntaxExceptionInit3([]any{params[0], params[1], params[2], int64(-1)})
	default:
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "URISyntaxException.<init>(String, String): invalid parameter count")
	}
}

func uriSyntaxExceptionInit3(params []any) any {
	var frameStack *list.List
	var thisObj *object.Object
	var inputArg, reasonArg, indexArg any

	switch len(params) {
	case 5:
		if fs, ok := params[0].(*list.List); ok {
			frameStack = fs
		}
		thisObj, _ = params[1].(*object.Object)
		inputArg = params[2]
		reasonArg = params[3]
		indexArg = params[4]
	case 4:
		thisObj, _ = params[0].(*object.Object)
		inputArg = params[1]
		reasonArg = params[2]
		indexArg = params[3]
	default:
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "URISyntaxException.<init>(String, String, int): invalid parameter count")
	}

	if thisObj == nil || object.IsNull(thisObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "URISyntaxException.<init>: null receiver")
	}
	if inputArg == nil || object.IsNull(inputArg) || reasonArg == nil || object.IsNull(reasonArg) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "URISyntaxException.<init>: null input or reason")
	}
	inputObj, ok1 := inputArg.(*object.Object)
	reasonObj, ok2 := reasonArg.(*object.Object)
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "URISyntaxException.<init>: invalid String argument")
	}
	idx, ok := ghelpers.GetInt64Val(indexArg)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "URISyntaxException.<init>: invalid index")
	}
	idx32 := int64(int32(idx))
	if idx32 < -1 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "URISyntaxException.<init>: index < -1")
	}

	if thisObj.FieldTable == nil {
		thisObj.FieldTable = make(map[string]object.Field)
	}
	thisObj.FieldTable["input"] = object.Field{Ftype: types.StringClassName, Fvalue: inputObj}
	thisObj.FieldTable["detailMessage"] = object.Field{Ftype: types.StringClassName, Fvalue: reasonObj}
	thisObj.FieldTable["index"] = object.Field{Ftype: types.Int, Fvalue: idx32}

	if frameStack != nil {
		_ = javaLang.FillInStackTrace([]any{frameStack, thisObj})
	}
	return nil
}

func uriSyntaxExceptionGetInput(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "URISyntaxException.getInput: null receiver")
	}
	thisObj := params[0].(*object.Object)
	if fld, ok := thisObj.FieldTable["input"]; ok && fld.Fvalue != nil {
		return fld.Fvalue
	}
	return object.Null
}

func uriSyntaxExceptionGetReason(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "URISyntaxException.getReason: null receiver")
	}
	thisObj := params[0].(*object.Object)
	if fld, ok := thisObj.FieldTable["detailMessage"]; ok && fld.Fvalue != nil {
		return fld.Fvalue
	}
	return object.Null
}

func uriSyntaxExceptionGetIndex(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "URISyntaxException.getIndex: null receiver")
	}
	thisObj := params[0].(*object.Object)
	if fld, ok := thisObj.FieldTable["index"]; ok {
		if idx, ok := ghelpers.GetInt64Val(fld.Fvalue); ok {
			return idx
		}
	}
	return int64(-1)
}

func uriSyntaxExceptionGetMessage(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "URISyntaxException.getMessage: null receiver")
	}
	thisObj := params[0].(*object.Object)
	reason := ""
	if fld, ok := thisObj.FieldTable["detailMessage"]; ok && fld.Fvalue != nil && !object.IsNull(fld.Fvalue) {
		if sObj, ok := fld.Fvalue.(*object.Object); ok {
			reason = object.GoStringFromStringObject(sObj)
		}
	}
	input := ""
	if fld, ok := thisObj.FieldTable["input"]; ok && fld.Fvalue != nil && !object.IsNull(fld.Fvalue) {
		if sObj, ok := fld.Fvalue.(*object.Object); ok {
			input = object.GoStringFromStringObject(sObj)
		}
	}
	idx := int64(-1)
	if fld, ok := thisObj.FieldTable["index"]; ok {
		if v, ok := ghelpers.GetInt64Val(fld.Fvalue); ok {
			idx = v
		}
	}
	if idx > -1 {
		return object.StringObjectFromGoString(fmt.Sprintf("%s at index %d: %s", reason, idx, input))
	}
	return object.StringObjectFromGoString(fmt.Sprintf("%s: %s", reason, input))
}
