/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaNio

import (
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/statics"
	"jacobin/src/types"
	"sync"
)

const (
	coderResultClassName = "java/nio/charset/CoderResult"

	crTypeUnderflow  int64 = 0
	crTypeOverflow   int64 = 1
	crTypeMalformed  int64 = 2
	crTypeUnmappable int64 = 3
)

var (
	coderResultMu        sync.Mutex
	coderResultInited    bool
	coderResultUnderflow *object.Object
	coderResultOverflow  *object.Object
	crMalformedCache     map[int64]*object.Object
	crUnmappableCache    map[int64]*object.Object
)

func makeCoderResultObj(crType, length int64) *object.Object {
	cls := coderResultClassName
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable["type"] = object.Field{Ftype: types.Int, Fvalue: crType}
	obj.FieldTable["length"] = object.Field{Ftype: types.Int, Fvalue: length}
	return obj
}

func ensureCoderResultInited() {
	coderResultMu.Lock()
	defer coderResultMu.Unlock()
	if coderResultInited {
		return
	}
	coderResultUnderflow = makeCoderResultObj(crTypeUnderflow, 0)
	coderResultOverflow = makeCoderResultObj(crTypeOverflow, 0)
	crMalformedCache = make(map[int64]*object.Object)
	crUnmappableCache = make(map[int64]*object.Object)

	_ = statics.AddStatic(coderResultClassName+".UNDERFLOW", statics.Static{
		Type:  "L" + coderResultClassName + ";",
		Value: coderResultUnderflow,
	})
	_ = statics.AddStatic(coderResultClassName+".OVERFLOW", statics.Static{
		Type:  "L" + coderResultClassName + ";",
		Value: coderResultOverflow,
	})
	coderResultInited = true
}

func getCoderResultUnderflow() *object.Object {
	ensureCoderResultInited()
	return coderResultUnderflow
}

func getCoderResultOverflow() *object.Object {
	ensureCoderResultInited()
	return coderResultOverflow
}

func getCoderResultMalformed(length int64) *object.Object {
	ensureCoderResultInited()
	coderResultMu.Lock()
	defer coderResultMu.Unlock()
	if obj, ok := crMalformedCache[length]; ok {
		return obj
	}
	obj := makeCoderResultObj(crTypeMalformed, length)
	crMalformedCache[length] = obj
	return obj
}

func getCoderResultUnmappable(length int64) *object.Object {
	ensureCoderResultInited()
	coderResultMu.Lock()
	defer coderResultMu.Unlock()
	if obj, ok := crUnmappableCache[length]; ok {
		return obj
	}
	obj := makeCoderResultObj(crTypeUnmappable, length)
	crUnmappableCache[length] = obj
	return obj
}

func coderResultTypeAndLen(obj *object.Object) (int64, int64) {
	t := bufGetIntField(obj, "type")
	l := bufGetIntField(obj, "length")
	return t, l
}

func Load_Nio_Charset_CoderResult() {
	reg := func(sig string, slots int, fn func([]any) any) {
		ghelpers.MethodSignatures[coderResultClassName+"."+sig] = ghelpers.GMeth{
			ParamSlots: slots,
			GFunction:  fn,
		}
	}

	reg("<clinit>()V", 0, coderResultClinit)
	reg("isUnderflow()Z", 0, coderResultIsUnderflow)
	reg("isOverflow()Z", 0, coderResultIsOverflow)
	reg("isError()Z", 0, coderResultIsError)
	reg("isMalformed()Z", 0, coderResultIsMalformed)
	reg("isUnmappable()Z", 0, coderResultIsUnmappable)
	reg("length()I", 0, coderResultLength)
	reg("malformedForLength(I)Ljava/nio/charset/CoderResult;", 1, coderResultMalformedForLength)
	reg("unmappableForLength(I)Ljava/nio/charset/CoderResult;", 1, coderResultUnmappableForLength)
	reg("throwException()V", 0, coderResultThrowException)
	reg("toString()Ljava/lang/String;", 0, coderResultToString)
}

func coderResultClinit([]any) any {
	ensureCoderResultInited()
	return nil
}

func coderResultIsUnderflow(params []any) any {
	obj, err := getBufObj(params, "CoderResult.isUnderflow")
	if err != nil {
		return err
	}
	t, _ := coderResultTypeAndLen(obj)
	if t == crTypeUnderflow {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func coderResultIsOverflow(params []any) any {
	obj, err := getBufObj(params, "CoderResult.isOverflow")
	if err != nil {
		return err
	}
	t, _ := coderResultTypeAndLen(obj)
	if t == crTypeOverflow {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func coderResultIsError(params []any) any {
	obj, err := getBufObj(params, "CoderResult.isError")
	if err != nil {
		return err
	}
	t, _ := coderResultTypeAndLen(obj)
	if t >= crTypeMalformed {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func coderResultIsMalformed(params []any) any {
	obj, err := getBufObj(params, "CoderResult.isMalformed")
	if err != nil {
		return err
	}
	t, _ := coderResultTypeAndLen(obj)
	if t == crTypeMalformed {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func coderResultIsUnmappable(params []any) any {
	obj, err := getBufObj(params, "CoderResult.isUnmappable")
	if err != nil {
		return err
	}
	t, _ := coderResultTypeAndLen(obj)
	if t == crTypeUnmappable {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func coderResultLength(params []any) any {
	obj, err := getBufObj(params, "CoderResult.length")
	if err != nil {
		return err
	}
	t, l := coderResultTypeAndLen(obj)
	if t < crTypeMalformed {
		return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "CoderResult.length: not an error CoderResult")
	}
	return l
}

func coderResultMalformedForLength(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CoderResult.malformedForLength: missing length")
	}
	n, ok := ghelpers.GetInt64Val(params[0])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CoderResult.malformedForLength: invalid length")
	}
	n = int64(int32(n))
	if n <= 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("CoderResult.malformedForLength: Non-positive length: %d", n))
	}
	return getCoderResultMalformed(n)
}

func coderResultUnmappableForLength(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CoderResult.unmappableForLength: missing length")
	}
	n, ok := ghelpers.GetInt64Val(params[0])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CoderResult.unmappableForLength: invalid length")
	}
	n = int64(int32(n))
	if n <= 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("CoderResult.unmappableForLength: Non-positive length: %d", n))
	}
	return getCoderResultUnmappable(n)
}

func coderResultThrowException(params []any) any {
	obj, err := getBufObj(params, "CoderResult.throwException")
	if err != nil {
		return err
	}
	t, l := coderResultTypeAndLen(obj)
	switch t {
	case crTypeUnderflow:
		return ghelpers.GetGErrBlk(excNames.BufferUnderflowException, "CoderResult.throwException: UNDERFLOW")
	case crTypeOverflow:
		return ghelpers.GetGErrBlk(excNames.BufferOverflowException, "CoderResult.throwException: OVERFLOW")
	case crTypeMalformed:
		return ghelpers.GetGErrBlk(excNames.MalformedInputException, fmt.Sprintf("Malformed input length = %d", l))
	case crTypeUnmappable:
		return ghelpers.GetGErrBlk(excNames.UnmappableCharacterException, fmt.Sprintf("Unmappable character length = %d", l))
	default:
		return ghelpers.GetGErrBlk(excNames.CharacterCodingException, "CoderResult.throwException: coding error")
	}
}

func coderResultToString(params []any) any {
	obj, err := getBufObj(params, "CoderResult.toString")
	if err != nil {
		return err
	}
	t, l := coderResultTypeAndLen(obj)
	switch t {
	case crTypeUnderflow:
		return object.StringObjectFromGoString("UNDERFLOW")
	case crTypeOverflow:
		return object.StringObjectFromGoString("OVERFLOW")
	case crTypeMalformed:
		return object.StringObjectFromGoString(fmt.Sprintf("MALFORMED[%d]", l))
	case crTypeUnmappable:
		return object.StringObjectFromGoString(fmt.Sprintf("UNMAPPABLE[%d]", l))
	default:
		return object.StringObjectFromGoString("UNDERFLOW")
	}
}
