/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaUtil

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
)

// Load_Util_Stream_BaseStream registers java/util/stream/BaseStream G-functions.
func Load_Util_Stream_BaseStream() {
	ghelpers.MethodSignatures["java/util/stream/BaseStream.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}
	ghelpers.MethodSignatures["java/util/stream/BaseStream.close()V"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: baseStreamClose}
	ghelpers.MethodSignatures["java/util/stream/BaseStream.isParallel()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: baseStreamIsParallel}
	ghelpers.MethodSignatures["java/util/stream/BaseStream.iterator()Ljava/util/Iterator;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: baseStreamIterator}
	ghelpers.MethodSignatures["java/util/stream/BaseStream.onClose(Ljava/lang/Runnable;)Ljava/util/stream/BaseStream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: baseStreamOnClose}
	ghelpers.MethodSignatures["java/util/stream/BaseStream.parallel()Ljava/util/stream/BaseStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: baseStreamParallel}
	ghelpers.MethodSignatures["java/util/stream/BaseStream.sequential()Ljava/util/stream/BaseStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: baseStreamSequential}
	ghelpers.MethodSignatures["java/util/stream/BaseStream.spliterator()Ljava/util/Spliterator;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/util/stream/BaseStream.unordered()Ljava/util/stream/BaseStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: baseStreamUnordered}
}

const (
	classNameBaseStream      = "java/util/stream/BaseStream"
	classNameIntStream       = "java/util/stream/IntStream"
	classNameLongStream      = "java/util/stream/LongStream"
	classNameDoubleStream    = "java/util/stream/DoubleStream"
	fieldStreamParallel      = "streamParallel"
	fieldStreamClosed        = "streamClosed"
	fieldStreamCloseHandlers = "streamCloseHandlers"
	fieldPrimStreamSource    = "primStreamSource"
)

// ---------- Optional primitive builders ----------

func makeOptionalIntObject(present bool, val int32) *object.Object {
	cls := "java/util/OptionalInt"
	obj := object.MakeEmptyObjectWithClassName(&cls)
	if present {
		obj.FieldTable["isPresent"] = object.Field{Ftype: types.Bool, Fvalue: types.JavaBoolTrue}
		obj.FieldTable["value"] = object.Field{Ftype: types.Int, Fvalue: int64(val)}
	} else {
		obj.FieldTable["isPresent"] = object.Field{Ftype: types.Bool, Fvalue: types.JavaBoolFalse}
		obj.FieldTable["value"] = object.Field{Ftype: types.Int, Fvalue: int64(0)}
	}
	return obj
}

func makeOptionalLongObject(present bool, val int64) *object.Object {
	cls := "java/util/OptionalLong"
	obj := object.MakeEmptyObjectWithClassName(&cls)
	if present {
		obj.FieldTable["isPresent"] = object.Field{Ftype: types.Bool, Fvalue: types.JavaBoolTrue}
		obj.FieldTable["value"] = object.Field{Ftype: types.Long, Fvalue: val}
	} else {
		obj.FieldTable["isPresent"] = object.Field{Ftype: types.Bool, Fvalue: types.JavaBoolFalse}
		obj.FieldTable["value"] = object.Field{Ftype: types.Long, Fvalue: int64(0)}
	}
	return obj
}

func makeOptionalDoubleObject(present bool, val float64) *object.Object {
	cls := "java/util/OptionalDouble"
	obj := object.MakeEmptyObjectWithClassName(&cls)
	if present {
		obj.FieldTable["isPresent"] = object.Field{Ftype: types.Bool, Fvalue: types.JavaBoolTrue}
		obj.FieldTable["value"] = object.Field{Ftype: types.Double, Fvalue: val}
	} else {
		obj.FieldTable["isPresent"] = object.Field{Ftype: types.Bool, Fvalue: types.JavaBoolFalse}
		obj.FieldTable["value"] = object.Field{Ftype: types.Double, Fvalue: float64(0)}
	}
	return obj
}

// ---------- BaseStream polymorphic dispatch across Stream/IntStream/LongStream/DoubleStream ----------

func baseStreamGetReceiver(param any, methodName string) (*object.Object, *ghelpers.GErrBlk) {
	obj, ok := param.(*object.Object)
	if !ok || obj == nil || object.IsNull(obj) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, methodName+": BaseStream receiver is null")
	}
	return obj, nil
}

func baseStreamIsParallel(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BaseStream.isParallel: missing receiver")
	}
	obj, errBlk := baseStreamGetReceiver(params[0], "BaseStream.isParallel")
	if errBlk != nil {
		return errBlk
	}
	obj.ThMutex.RLock()
	primFld, hasPrim := obj.FieldTable[fieldPrimStreamSource]
	obj.ThMutex.RUnlock()
	if hasPrim {
		switch src := primFld.Fvalue.(type) {
		case *intStreamSource:
			return rgfJavaBool(src.parallel)
		case *longStreamSource:
			return rgfJavaBool(src.parallel)
		case *doubleStreamSource:
			return rgfJavaBool(src.parallel)
		}
	}
	return streamIsParallel(params)
}

func baseStreamSequential(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BaseStream.sequential: missing receiver")
	}
	obj, errBlk := baseStreamGetReceiver(params[0], "BaseStream.sequential")
	if errBlk != nil {
		return errBlk
	}
	obj.ThMutex.Lock()
	primFld, hasPrim := obj.FieldTable[fieldPrimStreamSource]
	if hasPrim {
		switch src := primFld.Fvalue.(type) {
		case *intStreamSource:
			src.parallel = false
			obj.ThMutex.Unlock()
			return obj
		case *longStreamSource:
			src.parallel = false
			obj.ThMutex.Unlock()
			return obj
		case *doubleStreamSource:
			src.parallel = false
			obj.ThMutex.Unlock()
			return obj
		}
	}
	obj.FieldTable[fieldStreamParallel] = object.Field{Ftype: types.Int, Fvalue: types.JavaBoolFalse}
	obj.ThMutex.Unlock()
	return obj
}

func baseStreamParallel(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BaseStream.parallel: missing receiver")
	}
	obj, errBlk := baseStreamGetReceiver(params[0], "BaseStream.parallel")
	if errBlk != nil {
		return errBlk
	}
	obj.ThMutex.Lock()
	primFld, hasPrim := obj.FieldTable[fieldPrimStreamSource]
	if hasPrim {
		switch src := primFld.Fvalue.(type) {
		case *intStreamSource:
			src.parallel = true
			obj.ThMutex.Unlock()
			return obj
		case *longStreamSource:
			src.parallel = true
			obj.ThMutex.Unlock()
			return obj
		case *doubleStreamSource:
			src.parallel = true
			obj.ThMutex.Unlock()
			return obj
		}
	}
	obj.FieldTable[fieldStreamParallel] = object.Field{Ftype: types.Int, Fvalue: types.JavaBoolTrue}
	obj.ThMutex.Unlock()
	return obj
}

func baseStreamUnordered(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BaseStream.unordered: missing receiver")
	}
	obj, errBlk := baseStreamGetReceiver(params[0], "BaseStream.unordered")
	if errBlk != nil {
		return errBlk
	}
	return obj
}

func baseStreamOnClose(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BaseStream.onClose: missing receiver")
	}
	obj, errBlk := baseStreamGetReceiver(params[0], "BaseStream.onClose")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BaseStream.onClose: closeHandler is null")
	}
	handler, ok := params[1].(*object.Object)
	if !ok || handler == nil || object.IsNull(handler) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BaseStream.onClose: closeHandler is null")
	}

	obj.ThMutex.Lock()
	var handlers []*object.Object
	if fld, exists := obj.FieldTable[fieldStreamCloseHandlers]; exists {
		if existing, ok := fld.Fvalue.([]*object.Object); ok {
			handlers = existing
		}
	}
	handlers = append(handlers, handler)
	obj.FieldTable[fieldStreamCloseHandlers] = object.Field{Ftype: types.Ref, Fvalue: handlers}
	obj.ThMutex.Unlock()
	return obj
}

func baseStreamClose(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BaseStream.close: missing receiver")
	}
	obj, errBlk := baseStreamGetReceiver(args[0], "BaseStream.close")
	if errBlk != nil {
		return errBlk
	}

	obj.ThMutex.Lock()
	if primFld, hasPrim := obj.FieldTable[fieldPrimStreamSource]; hasPrim {
		switch src := primFld.Fvalue.(type) {
		case *intStreamSource:
			src.closed = true
		case *longStreamSource:
			src.closed = true
		case *doubleStreamSource:
			src.closed = true
		}
	}
	obj.FieldTable[fieldStreamClosed] = object.Field{Ftype: types.Int, Fvalue: types.JavaBoolTrue}
	var handlers []*object.Object
	if fld, exists := obj.FieldTable[fieldStreamCloseHandlers]; exists {
		if existing, ok := fld.Fvalue.([]*object.Object); ok {
			handlers = make([]*object.Object, len(existing))
			copy(handlers, existing)
			delete(obj.FieldTable, fieldStreamCloseHandlers)
		}
	}
	obj.ThMutex.Unlock()

	var firstErr *ghelpers.GErrBlk
	for _, h := range handlers {
		res, invoked := invokeFunctionalInterface(fs, h, "run", "()V")
		if !invoked && firstErr == nil {
			firstErr = ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "BaseStream.close: Runnable.run not found")
		} else if eb, isErr := res.(*ghelpers.GErrBlk); isErr && firstErr == nil {
			firstErr = eb
		}
	}
	if firstErr != nil {
		return firstErr
	}
	return nil
}

func baseStreamIterator(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BaseStream.iterator: missing receiver")
	}
	obj, errBlk := baseStreamGetReceiver(params[0], "BaseStream.iterator")
	if errBlk != nil {
		return errBlk
	}
	obj.ThMutex.RLock()
	primFld, hasPrim := obj.FieldTable[fieldPrimStreamSource]
	obj.ThMutex.RUnlock()
	if hasPrim {
		switch src := primFld.Fvalue.(type) {
		case *intStreamSource:
			vals, eb := intStreamDrain(src)
			if eb != nil {
				return eb
			}
			elems := make([]any, len(vals))
			for i, v := range vals {
				elems[i] = object.MakePrimitiveObject("java/lang/Integer", types.Int, int64(v))
			}
			listObj := object.MakePrimitiveObject("java/util/ArrayList", types.Ref, elems)
			return NewIterator(listObj)
		case *longStreamSource:
			vals, eb := longStreamDrain(src)
			if eb != nil {
				return eb
			}
			elems := make([]any, len(vals))
			for i, v := range vals {
				elems[i] = object.MakePrimitiveObject("java/lang/Long", types.Long, v)
			}
			listObj := object.MakePrimitiveObject("java/util/ArrayList", types.Ref, elems)
			return NewIterator(listObj)
		case *doubleStreamSource:
			vals, eb := doubleStreamDrain(src)
			if eb != nil {
				return eb
			}
			elems := make([]any, len(vals))
			for i, v := range vals {
				elems[i] = object.MakePrimitiveObject("java/lang/Double", types.Double, v)
			}
			listObj := object.MakePrimitiveObject("java/util/ArrayList", types.Ref, elems)
			return NewIterator(listObj)
		}
	}
	return streamIterator(params)
}
