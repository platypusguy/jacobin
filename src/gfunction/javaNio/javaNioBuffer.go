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
	"jacobin/src/types"
)

const (
	bufferClassName     = "java/nio/Buffer"
	byteBufferClassName = "java/nio/ByteBuffer"
	charBufferClassName = "java/nio/CharBuffer"

	bufFieldMark       = "mark"
	bufFieldPosition   = "position"
	bufFieldLimit      = "limit"
	bufFieldCapacity   = "capacity"
	bufFieldOffset     = "offset"
	bufFieldIsReadOnly = "isReadOnly"
	bufFieldIsDirect   = "isDirect"
	bufFieldBigEndian  = "bigEndian"
	bufFieldHb         = "hb"
	bufFieldDirectBuf  = "$directBuf"
	bufFieldCharSeq    = "$charSeq"
	bufFieldByteView   = "$byteView"
	bufFieldByteViewOff = "$byteViewOffset"
)

func Load_Nio_Buffer() {
	ghelpers.MethodSignatures["java/nio/Buffer.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/nio/Buffer.capacity()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  bufferCapacity,
		}

	ghelpers.MethodSignatures["java/nio/Buffer.position()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  bufferPosition,
		}

	ghelpers.MethodSignatures["java/nio/Buffer.position(I)Ljava/nio/Buffer;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  bufferSetPosition,
		}

	ghelpers.MethodSignatures["java/nio/Buffer.limit()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  bufferLimit,
		}

	ghelpers.MethodSignatures["java/nio/Buffer.limit(I)Ljava/nio/Buffer;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  bufferSetLimit,
		}

	ghelpers.MethodSignatures["java/nio/Buffer.mark()Ljava/nio/Buffer;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  bufferMark,
		}

	ghelpers.MethodSignatures["java/nio/Buffer.reset()Ljava/nio/Buffer;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  bufferReset,
		}

	ghelpers.MethodSignatures["java/nio/Buffer.clear()Ljava/nio/Buffer;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  bufferClear,
		}

	ghelpers.MethodSignatures["java/nio/Buffer.flip()Ljava/nio/Buffer;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  bufferFlip,
		}

	ghelpers.MethodSignatures["java/nio/Buffer.rewind()Ljava/nio/Buffer;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  bufferRewind,
		}

	ghelpers.MethodSignatures["java/nio/Buffer.remaining()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  bufferRemaining,
		}

	ghelpers.MethodSignatures["java/nio/Buffer.hasRemaining()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  bufferHasRemaining,
		}

	ghelpers.MethodSignatures["java/nio/Buffer.isReadOnly()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  bufferIsReadOnly,
		}

	ghelpers.MethodSignatures["java/nio/Buffer.hasArray()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  bufferHasArray,
		}

	ghelpers.MethodSignatures["java/nio/Buffer.array()Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  bufferArray,
		}

	ghelpers.MethodSignatures["java/nio/Buffer.arrayOffset()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  bufferArrayOffset,
		}

	ghelpers.MethodSignatures["java/nio/Buffer.isDirect()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  bufferIsDirect,
		}

	ghelpers.MethodSignatures["java/nio/Buffer.slice()Ljava/nio/Buffer;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  bufferSlice,
		}

	ghelpers.MethodSignatures["java/nio/Buffer.slice(II)Ljava/nio/Buffer;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  bufferSliceRange,
		}

	ghelpers.MethodSignatures["java/nio/Buffer.duplicate()Ljava/nio/Buffer;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  bufferDuplicate,
		}
}

func initBufferFields(obj *object.Object, mark, pos, lim, cap, offset int64, readOnly, direct, bigEndian bool) {
	roVal := types.JavaBoolFalse
	if readOnly {
		roVal = types.JavaBoolTrue
	}
	dirVal := types.JavaBoolFalse
	if direct {
		dirVal = types.JavaBoolTrue
	}
	beVal := types.JavaBoolFalse
	if bigEndian {
		beVal = types.JavaBoolTrue
	}
	obj.FieldTable[bufFieldMark] = object.Field{Ftype: types.Int, Fvalue: mark}
	obj.FieldTable[bufFieldPosition] = object.Field{Ftype: types.Int, Fvalue: pos}
	obj.FieldTable[bufFieldLimit] = object.Field{Ftype: types.Int, Fvalue: lim}
	obj.FieldTable[bufFieldCapacity] = object.Field{Ftype: types.Int, Fvalue: cap}
	obj.FieldTable[bufFieldOffset] = object.Field{Ftype: types.Int, Fvalue: offset}
	obj.FieldTable[bufFieldIsReadOnly] = object.Field{Ftype: types.Bool, Fvalue: roVal}
	obj.FieldTable[bufFieldIsDirect] = object.Field{Ftype: types.Bool, Fvalue: dirVal}
	obj.FieldTable[bufFieldBigEndian] = object.Field{Ftype: types.Bool, Fvalue: beVal}
}

func getBufObj(params []any, methodName string) (*object.Object, *ghelpers.GErrBlk) {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, methodName+": null receiver")
	}
	obj, ok := params[0].(*object.Object)
	if !ok {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, methodName+": invalid receiver")
	}
	return obj, nil
}

func bufGetIntField(obj *object.Object, name string) int64 {
	if fld, ok := obj.FieldTable[name]; ok {
		if v, ok := ghelpers.GetInt64Val(fld.Fvalue); ok {
			return v
		}
	}
	return 0
}

func bufSetIntField(obj *object.Object, name string, val int64) {
	obj.FieldTable[name] = object.Field{Ftype: types.Int, Fvalue: val}
}

func bufGetBoolField(obj *object.Object, name string) bool {
	if fld, ok := obj.FieldTable[name]; ok {
		if v, ok := ghelpers.GetInt64Val(fld.Fvalue); ok {
			return v != types.JavaBoolFalse
		}
		if b, ok := fld.Fvalue.(bool); ok {
			return b
		}
	}
	return false
}

func bufSetBoolField(obj *object.Object, name string, val bool) {
	jv := types.JavaBoolFalse
	if val {
		jv = types.JavaBoolTrue
	}
	obj.FieldTable[name] = object.Field{Ftype: types.Bool, Fvalue: jv}
}

func bufHasBackingArrayObject(obj *object.Object) (*object.Object, bool) {
	if bufGetBoolField(obj, bufFieldIsDirect) {
		return nil, false
	}
	fld, ok := obj.FieldTable[bufFieldHb]
	if !ok || fld.Fvalue == nil || object.IsNull(fld.Fvalue) {
		return nil, false
	}
	arrObj, ok := fld.Fvalue.(*object.Object)
	if !ok || arrObj == nil || object.IsNull(arrObj) {
		return nil, false
	}
	return arrObj, true
}

func bufferCapacity(params []any) any {
	obj, err := getBufObj(params, "Buffer.capacity")
	if err != nil {
		return err
	}
	return bufGetIntField(obj, bufFieldCapacity)
}

func bufferPosition(params []any) any {
	obj, err := getBufObj(params, "Buffer.position")
	if err != nil {
		return err
	}
	return bufGetIntField(obj, bufFieldPosition)
}

func bufferSetPosition(params []any) any {
	obj, err := getBufObj(params, "Buffer.position(int)")
	if err != nil {
		return err
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Buffer.position(int): missing argument")
	}
	newPos, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Buffer.position(int): invalid position")
	}
	newPos = int64(int32(newPos))
	lim := bufGetIntField(obj, bufFieldLimit)
	if newPos < 0 || newPos > lim {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException,
			fmt.Sprintf("Buffer.position(int): newPosition %d out of range [0, %d]", newPos, lim))
	}
	bufSetIntField(obj, bufFieldPosition, newPos)
	if bufGetIntField(obj, bufFieldMark) > newPos {
		bufSetIntField(obj, bufFieldMark, -1)
	}
	return obj
}

func bufferLimit(params []any) any {
	obj, err := getBufObj(params, "Buffer.limit")
	if err != nil {
		return err
	}
	return bufGetIntField(obj, bufFieldLimit)
}

func bufferSetLimit(params []any) any {
	obj, err := getBufObj(params, "Buffer.limit(int)")
	if err != nil {
		return err
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Buffer.limit(int): missing argument")
	}
	newLim, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Buffer.limit(int): invalid limit")
	}
	newLim = int64(int32(newLim))
	capVal := bufGetIntField(obj, bufFieldCapacity)
	if newLim < 0 || newLim > capVal {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException,
			fmt.Sprintf("Buffer.limit(int): newLimit %d out of range [0, %d]", newLim, capVal))
	}
	bufSetIntField(obj, bufFieldLimit, newLim)
	if bufGetIntField(obj, bufFieldPosition) > newLim {
		bufSetIntField(obj, bufFieldPosition, newLim)
	}
	if bufGetIntField(obj, bufFieldMark) > newLim {
		bufSetIntField(obj, bufFieldMark, -1)
	}
	return obj
}

func bufferMark(params []any) any {
	obj, err := getBufObj(params, "Buffer.mark")
	if err != nil {
		return err
	}
	bufSetIntField(obj, bufFieldMark, bufGetIntField(obj, bufFieldPosition))
	return obj
}

func bufferReset(params []any) any {
	obj, err := getBufObj(params, "Buffer.reset")
	if err != nil {
		return err
	}
	m := bufGetIntField(obj, bufFieldMark)
	if m < 0 {
		return ghelpers.GetGErrBlk(excNames.InvalidMarkException, "Buffer.reset: mark has not been set")
	}
	bufSetIntField(obj, bufFieldPosition, m)
	return obj
}

func bufferClear(params []any) any {
	obj, err := getBufObj(params, "Buffer.clear")
	if err != nil {
		return err
	}
	bufSetIntField(obj, bufFieldPosition, 0)
	bufSetIntField(obj, bufFieldLimit, bufGetIntField(obj, bufFieldCapacity))
	bufSetIntField(obj, bufFieldMark, -1)
	return obj
}

func bufferFlip(params []any) any {
	obj, err := getBufObj(params, "Buffer.flip")
	if err != nil {
		return err
	}
	bufSetIntField(obj, bufFieldLimit, bufGetIntField(obj, bufFieldPosition))
	bufSetIntField(obj, bufFieldPosition, 0)
	bufSetIntField(obj, bufFieldMark, -1)
	return obj
}

func bufferRewind(params []any) any {
	obj, err := getBufObj(params, "Buffer.rewind")
	if err != nil {
		return err
	}
	bufSetIntField(obj, bufFieldPosition, 0)
	bufSetIntField(obj, bufFieldMark, -1)
	return obj
}

func bufferRemaining(params []any) any {
	obj, err := getBufObj(params, "Buffer.remaining")
	if err != nil {
		return err
	}
	rem := bufGetIntField(obj, bufFieldLimit) - bufGetIntField(obj, bufFieldPosition)
	if rem < 0 {
		return int64(0)
	}
	return rem
}

func bufferHasRemaining(params []any) any {
	obj, err := getBufObj(params, "Buffer.hasRemaining")
	if err != nil {
		return err
	}
	if bufGetIntField(obj, bufFieldPosition) < bufGetIntField(obj, bufFieldLimit) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func bufferIsReadOnly(params []any) any {
	obj, err := getBufObj(params, "Buffer.isReadOnly")
	if err != nil {
		return err
	}
	if bufGetBoolField(obj, bufFieldIsReadOnly) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func bufferHasArray(params []any) any {
	obj, err := getBufObj(params, "Buffer.hasArray")
	if err != nil {
		return err
	}
	if bufGetBoolField(obj, bufFieldIsReadOnly) {
		return types.JavaBoolFalse
	}
	if _, ok := bufHasBackingArrayObject(obj); ok {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func bufferArray(params []any) any {
	obj, err := getBufObj(params, "Buffer.array")
	if err != nil {
		return err
	}
	arrObj, ok := bufHasBackingArrayObject(obj)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Buffer.array: buffer is not backed by an accessible array")
	}
	if bufGetBoolField(obj, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "Buffer.array: read-only buffer")
	}
	return arrObj
}

func bufferArrayOffset(params []any) any {
	obj, err := getBufObj(params, "Buffer.arrayOffset")
	if err != nil {
		return err
	}
	if _, ok := bufHasBackingArrayObject(obj); !ok {
		return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Buffer.arrayOffset: buffer is not backed by an accessible array")
	}
	if bufGetBoolField(obj, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "Buffer.arrayOffset: read-only buffer")
	}
	return bufGetIntField(obj, bufFieldOffset)
}

func bufferIsDirect(params []any) any {
	obj, err := getBufObj(params, "Buffer.isDirect")
	if err != nil {
		return err
	}
	if bufGetBoolField(obj, bufFieldIsDirect) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func bufferSlice(params []any) any {
	obj, err := getBufObj(params, "Buffer.slice")
	if err != nil {
		return err
	}
	cls := object.GoStringFromStringPoolIndex(obj.KlassName)
	switch cls {
	case byteBufferClassName:
		return byteBufferSlice(params)
	case charBufferClassName:
		return charBufferSlice(params)
	default:
		return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Buffer.slice: unsupported buffer class "+cls)
	}
}

func bufferSliceRange(params []any) any {
	obj, err := getBufObj(params, "Buffer.slice(int, int)")
	if err != nil {
		return err
	}
	cls := object.GoStringFromStringPoolIndex(obj.KlassName)
	switch cls {
	case byteBufferClassName:
		return byteBufferSliceRange(params)
	case charBufferClassName:
		return charBufferSliceRange(params)
	default:
		return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Buffer.slice(int, int): unsupported buffer class "+cls)
	}
}

func bufferDuplicate(params []any) any {
	obj, err := getBufObj(params, "Buffer.duplicate")
	if err != nil {
		return err
	}
	cls := object.GoStringFromStringPoolIndex(obj.KlassName)
	switch cls {
	case byteBufferClassName:
		return byteBufferDuplicate(params)
	case charBufferClassName:
		return charBufferDuplicate(params)
	default:
		return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Buffer.duplicate: unsupported buffer class "+cls)
	}
}

func checkSliceBounds(index, length, limit int64, fn string) *ghelpers.GErrBlk {
	if index < 0 || length < 0 || index > limit || length > limit-index {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException,
			fmt.Sprintf("%s: index=%d, length=%d, limit=%d", fn, index, length, limit))
	}
	return nil
}

func checkArrayBounds(offset, length, arrLen int64, fn string) *ghelpers.GErrBlk {
	if offset < 0 || length < 0 || offset > arrLen || length > arrLen-offset {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException,
			fmt.Sprintf("%s: offset=%d, length=%d, arrayLength=%d", fn, offset, length, arrLen))
	}
	return nil
}
