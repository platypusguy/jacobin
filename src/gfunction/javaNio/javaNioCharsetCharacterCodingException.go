/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaNio

import (
	"container/list"
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/javaLang"
	"jacobin/src/object"
	"jacobin/src/types"
)

const (
	characterCodingExceptionClassName     = "java/nio/charset/CharacterCodingException"
	malformedInputExceptionClassName      = "java/nio/charset/MalformedInputException"
	unmappableCharacterExceptionClassName = "java/nio/charset/UnmappableCharacterException"
)

func Load_Nio_Charset_CharacterCodingException() {
	// java.nio.charset.CharacterCodingException
	ghelpers.MethodSignatures[characterCodingExceptionClassName+".<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures[characterCodingExceptionClassName+".<init>()V"] =
		ghelpers.GMeth{
			ParamSlots:   0,
			GFunction:    javaLang.ThrowableInitNull,
			NeedsContext: true,
		}

	// java.nio.charset.MalformedInputException
	ghelpers.MethodSignatures[malformedInputExceptionClassName+".<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures[malformedInputExceptionClassName+".<init>(I)V"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    codingLengthExceptionInit,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures[malformedInputExceptionClassName+".getInputLength()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  codingLengthExceptionGetInputLength,
		}

	ghelpers.MethodSignatures[malformedInputExceptionClassName+".getMessage()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  codingLengthExceptionGetMessage,
		}

	// java.nio.charset.UnmappableCharacterException
	ghelpers.MethodSignatures[unmappableCharacterExceptionClassName+".<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures[unmappableCharacterExceptionClassName+".<init>(I)V"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    codingLengthExceptionInit,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures[unmappableCharacterExceptionClassName+".getInputLength()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  codingLengthExceptionGetInputLength,
		}

	ghelpers.MethodSignatures[unmappableCharacterExceptionClassName+".getMessage()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  codingLengthExceptionGetMessage,
		}
}

func codingLengthExceptionInit(params []any) any {
	var frameStack *list.List
	var thisObj *object.Object
	var lenArg any

	switch len(params) {
	case 3:
		if fs, ok := params[0].(*list.List); ok {
			frameStack = fs
		}
		thisObj, _ = params[1].(*object.Object)
		lenArg = params[2]
	case 2:
		thisObj, _ = params[0].(*object.Object)
		lenArg = params[1]
	default:
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharacterCodingException.<init>(int): invalid parameter count")
	}

	if thisObj == nil || object.IsNull(thisObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CharacterCodingException.<init>(int): null receiver")
	}
	inputLen, ok := ghelpers.GetInt64Val(lenArg)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharacterCodingException.<init>(int): invalid inputLength")
	}
	inputLen = int64(int32(inputLen))
	if thisObj.FieldTable == nil {
		thisObj.FieldTable = make(map[string]object.Field)
	}
	thisObj.FieldTable["inputLength"] = object.Field{Ftype: types.Int, Fvalue: inputLen}
	msg := fmt.Sprintf("Input length = %d", inputLen)
	thisObj.FieldTable["detailMessage"] = object.Field{Ftype: types.StringClassName, Fvalue: object.StringObjectFromGoString(msg)}

	if frameStack != nil {
		_ = javaLang.FillInStackTrace([]any{frameStack, thisObj})
	}
	return nil
}

func codingLengthExceptionGetInputLength(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "getInputLength: null receiver")
	}
	thisObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "getInputLength: invalid receiver")
	}
	if fld, ok := thisObj.FieldTable["inputLength"]; ok {
		if v, ok := ghelpers.GetInt64Val(fld.Fvalue); ok {
			return int64(int32(v))
		}
	}
	return int64(0)
}

func codingLengthExceptionGetMessage(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "getMessage: null receiver")
	}
	thisObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "getMessage: invalid receiver")
	}
	inputLen := int64(0)
	if fld, ok := thisObj.FieldTable["inputLength"]; ok {
		if v, ok := ghelpers.GetInt64Val(fld.Fvalue); ok {
			inputLen = int64(int32(v))
		}
	}
	return object.StringObjectFromGoString(fmt.Sprintf("Input length = %d", inputLen))
}
