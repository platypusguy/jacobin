/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaNio

import (
	"encoding/binary"
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
	"unicode/utf16"
)

func Load_Nio_CharBuffer() {
	reg := func(sig string, slots int, fn func([]any) any) {
		ghelpers.MethodSignatures[charBufferClassName+"."+sig] = ghelpers.GMeth{
			ParamSlots: slots,
			GFunction:  fn,
		}
	}

	reg("<clinit>()V", 0, ghelpers.ClinitGeneric)

	// Static factories
	reg("allocate(I)Ljava/nio/CharBuffer;", 1, charBufferAllocate)
	reg("wrap([C)Ljava/nio/CharBuffer;", 1, charBufferWrapArray)
	reg("wrap([CII)Ljava/nio/CharBuffer;", 3, charBufferWrapArrayRange)
	reg("wrap(Ljava/lang/CharSequence;)Ljava/nio/CharBuffer;", 1, charBufferWrapCharSeq)
	reg("wrap(Ljava/lang/CharSequence;II)Ljava/nio/CharBuffer;", 3, charBufferWrapCharSeqRange)

	// Buffer inherited methods
	reg("capacity()I", 0, bufferCapacity)
	reg("position()I", 0, bufferPosition)
	reg("limit()I", 0, bufferLimit)
	reg("remaining()I", 0, bufferRemaining)
	reg("hasRemaining()Z", 0, bufferHasRemaining)
	reg("isReadOnly()Z", 0, bufferIsReadOnly)
	reg("isDirect()Z", 0, bufferIsDirect)
	reg("hasArray()Z", 0, bufferHasArray)
	reg("array()[C", 0, bufferArray)
	reg("array()Ljava/lang/Object;", 0, bufferArray)
	reg("arrayOffset()I", 0, bufferArrayOffset)

	// Covariant and bridge Buffer methods
	reg("position(I)Ljava/nio/CharBuffer;", 1, bufferSetPosition)
	reg("position(I)Ljava/nio/Buffer;", 1, bufferSetPosition)
	reg("limit(I)Ljava/nio/CharBuffer;", 1, bufferSetLimit)
	reg("limit(I)Ljava/nio/Buffer;", 1, bufferSetLimit)
	reg("mark()Ljava/nio/CharBuffer;", 0, bufferMark)
	reg("mark()Ljava/nio/Buffer;", 0, bufferMark)
	reg("reset()Ljava/nio/CharBuffer;", 0, bufferReset)
	reg("reset()Ljava/nio/Buffer;", 0, bufferReset)
	reg("clear()Ljava/nio/CharBuffer;", 0, bufferClear)
	reg("clear()Ljava/nio/Buffer;", 0, bufferClear)
	reg("flip()Ljava/nio/CharBuffer;", 0, bufferFlip)
	reg("flip()Ljava/nio/Buffer;", 0, bufferFlip)
	reg("rewind()Ljava/nio/CharBuffer;", 0, bufferRewind)
	reg("rewind()Ljava/nio/Buffer;", 0, bufferRewind)

	// Slicing / duplication / read-only / compact
	reg("slice()Ljava/nio/CharBuffer;", 0, charBufferSlice)
	reg("slice()Ljava/nio/Buffer;", 0, charBufferSlice)
	reg("slice(II)Ljava/nio/CharBuffer;", 2, charBufferSliceRange)
	reg("slice(II)Ljava/nio/Buffer;", 2, charBufferSliceRange)
	reg("duplicate()Ljava/nio/CharBuffer;", 0, charBufferDuplicate)
	reg("duplicate()Ljava/nio/Buffer;", 0, charBufferDuplicate)
	reg("asReadOnlyBuffer()Ljava/nio/CharBuffer;", 0, charBufferAsReadOnlyBuffer)
	reg("compact()Ljava/nio/CharBuffer;", 0, charBufferCompact)

	// Single char get/put
	reg("get()C", 0, charBufferGet)
	reg("put(C)Ljava/nio/CharBuffer;", 1, charBufferPut)
	reg("get(I)C", 1, charBufferGetIndex)
	reg("put(IC)Ljava/nio/CharBuffer;", 2, charBufferPutIndex)

	// Bulk char[] get/put
	reg("get([C)Ljava/nio/CharBuffer;", 1, charBufferGetArray)
	reg("get([CII)Ljava/nio/CharBuffer;", 3, charBufferGetArrayRange)
	reg("get(I[C)Ljava/nio/CharBuffer;", 2, charBufferGetIndexArray)
	reg("get(I[CII)Ljava/nio/CharBuffer;", 4, charBufferGetIndexArrayRange)
	reg("put([C)Ljava/nio/CharBuffer;", 1, charBufferPutArray)
	reg("put([CII)Ljava/nio/CharBuffer;", 3, charBufferPutArrayRange)
	reg("put(I[C)Ljava/nio/CharBuffer;", 2, charBufferPutIndexArray)
	reg("put(I[CII)Ljava/nio/CharBuffer;", 4, charBufferPutIndexArrayRange)

	// Bulk CharBuffer / String put
	reg("put(Ljava/nio/CharBuffer;)Ljava/nio/CharBuffer;", 1, charBufferPutBuffer)
	reg("put(ILjava/nio/CharBuffer;II)Ljava/nio/CharBuffer;", 4, charBufferPutIndexBufferRange)
	reg("put(Ljava/lang/String;)Ljava/nio/CharBuffer;", 1, charBufferPutString)
	reg("put(Ljava/lang/String;II)Ljava/nio/CharBuffer;", 3, charBufferPutStringRange)

	// Readable
	reg("read(Ljava/nio/CharBuffer;)I", 1, charBufferRead)

	// CharSequence
	reg("length()I", 0, bufferRemaining)
	reg("isEmpty()Z", 0, charBufferIsEmpty)
	reg("charAt(I)C", 1, charBufferCharAt)
	reg("subSequence(II)Ljava/nio/CharBuffer;", 2, charBufferSubSequence)
	reg("subSequence(II)Ljava/lang/CharSequence;", 2, charBufferSubSequence)
	reg("toString()Ljava/lang/String;", 0, charBufferToString)
	reg("chars()Ljava/util/stream/IntStream;", 0, ghelpers.TrapFunction)

	// Appendable (covariant + bridge)
	reg("append(C)Ljava/nio/CharBuffer;", 1, charBufferPut)
	reg("append(C)Ljava/lang/Appendable;", 1, charBufferPut)
	reg("append(Ljava/lang/CharSequence;)Ljava/nio/CharBuffer;", 1, charBufferAppendCharSeq)
	reg("append(Ljava/lang/CharSequence;)Ljava/lang/Appendable;", 1, charBufferAppendCharSeq)
	reg("append(Ljava/lang/CharSequence;II)Ljava/nio/CharBuffer;", 3, charBufferAppendCharSeqRange)
	reg("append(Ljava/lang/CharSequence;II)Ljava/lang/Appendable;", 3, charBufferAppendCharSeqRange)

	// Order / Object / Comparable / mismatch
	reg("order()Ljava/nio/ByteOrder;", 0, charBufferOrder)
	reg("hashCode()I", 0, charBufferHashCode)
	reg("equals(Ljava/lang/Object;)Z", 1, charBufferEquals)
	reg("compareTo(Ljava/nio/CharBuffer;)I", 1, charBufferCompareTo)
	reg("compareTo(Ljava/lang/Object;)I", 1, charBufferCompareTo)
	reg("mismatch(Ljava/nio/CharBuffer;)I", 1, charBufferMismatch)
}

// --- Internal helpers ---

func makeHeapCharBuffer(arrObj *object.Object, mark, pos, lim, cap, offset int64, readOnly bool) *object.Object {
	cls := charBufferClassName
	obj := object.MakeEmptyObjectWithClassName(&cls)
	initBufferFields(obj, mark, pos, lim, cap, offset, readOnly, false, detectHostBigEndian())
	obj.FieldTable[bufFieldHb] = object.Field{Ftype: types.CharArray, Fvalue: arrObj}
	return obj
}

func makeCharSeqCharBuffer(chars []uint16, mark, pos, lim, cap, offset int64) *object.Object {
	cls := charBufferClassName
	obj := object.MakeEmptyObjectWithClassName(&cls)
	initBufferFields(obj, mark, pos, lim, cap, offset, true, false, detectHostBigEndian())
	obj.FieldTable[bufFieldCharSeq] = object.Field{Ftype: types.Ref, Fvalue: chars}
	return obj
}

func makeByteViewCharBuffer(backing []types.JavaByte, byteOffset, mark, pos, lim, cap int64, readOnly, direct, bigEndian bool) *object.Object {
	cls := charBufferClassName
	obj := object.MakeEmptyObjectWithClassName(&cls)
	initBufferFields(obj, mark, pos, lim, cap, 0, readOnly, direct, bigEndian)
	obj.FieldTable[bufFieldByteView] = object.Field{Ftype: types.JavaByteArray, Fvalue: backing}
	obj.FieldTable[bufFieldByteViewOff] = object.Field{Ftype: types.Int, Fvalue: byteOffset}
	return obj
}

func makeCharBufferFromU16(chars []uint16) *object.Object {
	arrObj := object.Make1DimArray(object.T_CHAR, int64(len(chars)))
	ca := arrObj.FieldTable["value"].Fvalue.([]int64)
	for i, c := range chars {
		ca[i] = int64(c)
	}
	return makeHeapCharBuffer(arrObj, -1, 0, int64(len(chars)), int64(len(chars)), 0, false)
}

func makeCharBufferFromGoString(s string) *object.Object {
	return makeCharBufferFromU16(utf16.Encode([]rune(s)))
}

func extractCharArraySlice(arg any, fn string) ([]int64, *object.Object, *ghelpers.GErrBlk) {
	if arg == nil || object.IsNull(arg) {
		return nil, nil, ghelpers.GetGErrBlk(excNames.NullPointerException, fn+": char array is null")
	}
	arrObj, ok := arg.(*object.Object)
	if !ok {
		return nil, nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fn+": argument is not a char array")
	}
	fld, ok := arrObj.FieldTable["value"]
	if !ok {
		return nil, nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fn+": char array missing value field")
	}
	ca, ok := fld.Fvalue.([]int64)
	if !ok {
		return nil, nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fn+": argument is not char[]")
	}
	return ca, arrObj, nil
}

func extractCharSequenceU16(csObj *object.Object) ([]uint16, *ghelpers.GErrBlk) {
	if csObj == nil || object.IsNull(csObj) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "CharSequence is null")
	}
	if object.IsStringObject(csObj) {
		return utf16.Encode([]rune(object.GoStringFromStringObject(csObj))), nil
	}
	cls := object.GoStringFromStringPoolIndex(csObj.KlassName)
	switch cls {
	case charBufferClassName:
		pos := bufGetIntField(csObj, bufFieldPosition)
		lim := bufGetIntField(csObj, bufFieldLimit)
		n := lim - pos
		if n < 0 {
			n = 0
		}
		out := make([]uint16, n)
		for i := int64(0); i < n; i++ {
			c, err := charBufReadAt(csObj, pos+i)
			if err != nil {
				return nil, err
			}
			out[i] = c
		}
		return out, nil
	case "java/lang/StringBuilder", "java/lang/StringBuffer":
		if fld, ok := csObj.FieldTable["value"]; ok {
			if jba, ok := fld.Fvalue.([]types.JavaByte); ok {
				cnt := int64(len(jba))
				if cf, ok := csObj.FieldTable["count"]; ok {
					if v, ok := ghelpers.GetInt64Val(cf.Fvalue); ok {
						cnt = v
					}
				}
				if cnt > int64(len(jba)) {
					cnt = int64(len(jba))
				}
				return utf16.Encode([]rune(object.GoStringFromJavaByteArray(jba[:cnt]))), nil
			}
		}
	}
	return utf16.Encode([]rune(object.StringifyAnythingGo(csObj))), nil
}

func charBufReadAt(obj *object.Object, idx int64) (uint16, *ghelpers.GErrBlk) {
	if fld, ok := obj.FieldTable[bufFieldByteView]; ok && fld.Fvalue != nil {
		backing, ok := fld.Fvalue.([]types.JavaByte)
		if !ok {
			return 0, ghelpers.GetGErrBlk(excNames.IllegalStateException, "CharBuffer: invalid byteView backing")
		}
		byteOff := bufGetIntField(obj, bufFieldByteViewOff) + idx*2
		var order binary.ByteOrder = binary.LittleEndian
		if bufGetBoolField(obj, bufFieldBigEndian) {
			order = binary.BigEndian
		}
		raw := [2]byte{byte(backing[byteOff]), byte(backing[byteOff+1])}
		return order.Uint16(raw[:]), nil
	}
	if fld, ok := obj.FieldTable[bufFieldCharSeq]; ok && fld.Fvalue != nil {
		chars, ok := fld.Fvalue.([]uint16)
		if !ok {
			return 0, ghelpers.GetGErrBlk(excNames.IllegalStateException, "CharBuffer: invalid CharSequence backing")
		}
		off := bufGetIntField(obj, bufFieldOffset)
		return chars[off+idx], nil
	}
	arrObj, ok := bufHasBackingArrayObject(obj)
	if !ok {
		return 0, ghelpers.GetGErrBlk(excNames.IllegalStateException, "CharBuffer: missing backing storage")
	}
	ca, ok := arrObj.FieldTable["value"].Fvalue.([]int64)
	if !ok {
		return 0, ghelpers.GetGErrBlk(excNames.IllegalStateException, "CharBuffer: backing array is not char[]")
	}
	off := bufGetIntField(obj, bufFieldOffset)
	return uint16(ca[off+idx]), nil
}

func charBufWriteAt(obj *object.Object, idx int64, ch uint16) *ghelpers.GErrBlk {
	if bufGetBoolField(obj, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "CharBuffer: read-only buffer")
	}
	if fld, ok := obj.FieldTable[bufFieldByteView]; ok && fld.Fvalue != nil {
		backing, ok := fld.Fvalue.([]types.JavaByte)
		if !ok {
			return ghelpers.GetGErrBlk(excNames.IllegalStateException, "CharBuffer: invalid byteView backing")
		}
		byteOff := bufGetIntField(obj, bufFieldByteViewOff) + idx*2
		var order binary.ByteOrder = binary.LittleEndian
		if bufGetBoolField(obj, bufFieldBigEndian) {
			order = binary.BigEndian
		}
		var raw [2]byte
		order.PutUint16(raw[:], ch)
		backing[byteOff] = types.JavaByte(raw[0])
		backing[byteOff+1] = types.JavaByte(raw[1])
		return nil
	}
	arrObj, ok := bufHasBackingArrayObject(obj)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "CharBuffer: missing backing storage")
	}
	ca, ok := arrObj.FieldTable["value"].Fvalue.([]int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "CharBuffer: backing array is not char[]")
	}
	off := bufGetIntField(obj, bufFieldOffset)
	ca[off+idx] = int64(ch)
	return nil
}

func charBufferCloneView(obj *object.Object, mark, pos, lim, cap, offsetDelta int64, forceReadOnly bool) (*object.Object, *ghelpers.GErrBlk) {
	ro := bufGetBoolField(obj, bufFieldIsReadOnly) || forceReadOnly
	if fld, ok := obj.FieldTable[bufFieldByteView]; ok && fld.Fvalue != nil {
		backing := fld.Fvalue.([]types.JavaByte)
		byteOff := bufGetIntField(obj, bufFieldByteViewOff) + offsetDelta*2
		return makeByteViewCharBuffer(
			backing,
			byteOff,
			mark, pos, lim, cap,
			ro,
			bufGetBoolField(obj, bufFieldIsDirect),
			bufGetBoolField(obj, bufFieldBigEndian),
		), nil
	}
	if fld, ok := obj.FieldTable[bufFieldCharSeq]; ok && fld.Fvalue != nil {
		chars := fld.Fvalue.([]uint16)
		return makeCharSeqCharBuffer(chars, mark, pos, lim, cap, bufGetIntField(obj, bufFieldOffset)+offsetDelta), nil
	}
	arrObj, ok := bufHasBackingArrayObject(obj)
	if !ok {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalStateException, "CharBuffer: missing backing storage")
	}
	return makeHeapCharBuffer(arrObj, mark, pos, lim, cap, bufGetIntField(obj, bufFieldOffset)+offsetDelta, ro), nil
}

// --- Static factories ---

func charBufferAllocate(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.allocate: missing capacity")
	}
	capVal, ok := ghelpers.GetInt64Val(params[0])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.allocate: invalid capacity")
	}
	capVal = int64(int32(capVal))
	if capVal < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("CharBuffer.allocate: capacity < 0: (%d < 0)", capVal))
	}
	arrObj := object.Make1DimArray(object.T_CHAR, capVal)
	return makeHeapCharBuffer(arrObj, -1, 0, capVal, capVal, 0, false)
}

func charBufferWrapArray(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CharBuffer.wrap: char array is null")
	}
	ca, arrObj, err := extractCharArraySlice(params[0], "CharBuffer.wrap")
	if err != nil {
		return err
	}
	n := int64(len(ca))
	return makeHeapCharBuffer(arrObj, -1, 0, n, n, 0, false)
}

func charBufferWrapArrayRange(params []any) any {
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.wrap(char[], int, int): missing arguments")
	}
	ca, arrObj, err := extractCharArraySlice(params[0], "CharBuffer.wrap")
	if err != nil {
		return err
	}
	off, ok1 := ghelpers.GetInt64Val(params[1])
	length, ok2 := ghelpers.GetInt64Val(params[2])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.wrap: invalid offset or length")
	}
	off = int64(int32(off))
	length = int64(int32(length))
	arrLen := int64(len(ca))
	if bErr := checkArrayBounds(off, length, arrLen, "CharBuffer.wrap"); bErr != nil {
		return bErr
	}
	return makeHeapCharBuffer(arrObj, -1, off, off+length, arrLen, 0, false)
}

func charBufferWrapCharSeq(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CharBuffer.wrap(CharSequence): null CharSequence")
	}
	csObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.wrap(CharSequence): invalid argument")
	}
	chars, err := extractCharSequenceU16(csObj)
	if err != nil {
		return err
	}
	n := int64(len(chars))
	return makeCharSeqCharBuffer(chars, -1, 0, n, n, 0)
}

func charBufferWrapCharSeqRange(params []any) any {
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.wrap(CharSequence, int, int): missing arguments")
	}
	if params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CharBuffer.wrap(CharSequence, int, int): null CharSequence")
	}
	csObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.wrap(CharSequence, int, int): invalid argument")
	}
	start, ok1 := ghelpers.GetInt64Val(params[1])
	end, ok2 := ghelpers.GetInt64Val(params[2])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.wrap(CharSequence, int, int): invalid range")
	}
	start = int64(int32(start))
	end = int64(int32(end))
	chars, err := extractCharSequenceU16(csObj)
	if err != nil {
		return err
	}
	n := int64(len(chars))
	if start < 0 || start > n || end < start || end > n {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException,
			fmt.Sprintf("CharBuffer.wrap(CharSequence, %d, %d): length=%d", start, end, n))
	}
	return makeCharSeqCharBuffer(chars, -1, start, end, n, 0)
}

// --- Slicing / Duplicating / Compact ---

func charBufferSlice(params []any) any {
	obj, err := getBufObj(params, "CharBuffer.slice")
	if err != nil {
		return err
	}
	pos := bufGetIntField(obj, bufFieldPosition)
	lim := bufGetIntField(obj, bufFieldLimit)
	rem := lim - pos
	if rem < 0 {
		rem = 0
	}
	view, err := charBufferCloneView(obj, -1, 0, rem, rem, pos, false)
	if err != nil {
		return err
	}
	return view
}

func charBufferSliceRange(params []any) any {
	obj, err := getBufObj(params, "CharBuffer.slice(int, int)")
	if err != nil {
		return err
	}
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.slice(int, int): missing arguments")
	}
	index, ok1 := ghelpers.GetInt64Val(params[1])
	length, ok2 := ghelpers.GetInt64Val(params[2])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.slice(int, int): invalid arguments")
	}
	index = int64(int32(index))
	length = int64(int32(length))
	lim := bufGetIntField(obj, bufFieldLimit)
	if bErr := checkSliceBounds(index, length, lim, "CharBuffer.slice"); bErr != nil {
		return bErr
	}
	view, err := charBufferCloneView(obj, -1, 0, length, length, index, false)
	if err != nil {
		return err
	}
	return view
}

func charBufferDuplicate(params []any) any {
	obj, err := getBufObj(params, "CharBuffer.duplicate")
	if err != nil {
		return err
	}
	view, err := charBufferCloneView(
		obj,
		bufGetIntField(obj, bufFieldMark),
		bufGetIntField(obj, bufFieldPosition),
		bufGetIntField(obj, bufFieldLimit),
		bufGetIntField(obj, bufFieldCapacity),
		0,
		false,
	)
	if err != nil {
		return err
	}
	return view
}

func charBufferAsReadOnlyBuffer(params []any) any {
	obj, err := getBufObj(params, "CharBuffer.asReadOnlyBuffer")
	if err != nil {
		return err
	}
	view, err := charBufferCloneView(
		obj,
		bufGetIntField(obj, bufFieldMark),
		bufGetIntField(obj, bufFieldPosition),
		bufGetIntField(obj, bufFieldLimit),
		bufGetIntField(obj, bufFieldCapacity),
		0,
		true,
	)
	if err != nil {
		return err
	}
	return view
}

func charBufferCompact(params []any) any {
	obj, err := getBufObj(params, "CharBuffer.compact")
	if err != nil {
		return err
	}
	if bufGetBoolField(obj, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "CharBuffer.compact: read-only buffer")
	}
	pos := bufGetIntField(obj, bufFieldPosition)
	lim := bufGetIntField(obj, bufFieldLimit)
	capVal := bufGetIntField(obj, bufFieldCapacity)
	rem := lim - pos
	for i := int64(0); i < rem; i++ {
		c, err := charBufReadAt(obj, pos+i)
		if err != nil {
			return err
		}
		if err := charBufWriteAt(obj, i, c); err != nil {
			return err
		}
	}
	bufSetIntField(obj, bufFieldPosition, rem)
	bufSetIntField(obj, bufFieldLimit, capVal)
	bufSetIntField(obj, bufFieldMark, -1)
	return obj
}

// --- Single char get/put ---

func charBufferGet(params []any) any {
	obj, err := getBufObj(params, "CharBuffer.get")
	if err != nil {
		return err
	}
	pos := bufGetIntField(obj, bufFieldPosition)
	lim := bufGetIntField(obj, bufFieldLimit)
	if pos >= lim {
		return ghelpers.GetGErrBlk(excNames.BufferUnderflowException, "CharBuffer.get: buffer underflow")
	}
	ch, err := charBufReadAt(obj, pos)
	if err != nil {
		return err
	}
	bufSetIntField(obj, bufFieldPosition, pos+1)
	return int64(ch)
}

func charBufferPut(params []any) any {
	obj, err := getBufObj(params, "CharBuffer.put(char)")
	if err != nil {
		return err
	}
	if bufGetBoolField(obj, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "CharBuffer.put: read-only buffer")
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.put(char): missing char")
	}
	v, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.put(char): invalid char")
	}
	pos := bufGetIntField(obj, bufFieldPosition)
	lim := bufGetIntField(obj, bufFieldLimit)
	if pos >= lim {
		return ghelpers.GetGErrBlk(excNames.BufferOverflowException, "CharBuffer.put: buffer overflow")
	}
	if err := charBufWriteAt(obj, pos, uint16(v)); err != nil {
		return err
	}
	bufSetIntField(obj, bufFieldPosition, pos+1)
	return obj
}

func charBufferGetIndex(params []any) any {
	obj, err := getBufObj(params, "CharBuffer.get(int)")
	if err != nil {
		return err
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.get(int): missing index")
	}
	idx, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.get(int): invalid index")
	}
	idx = int64(int32(idx))
	lim := bufGetIntField(obj, bufFieldLimit)
	if idx < 0 || idx >= lim {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, fmt.Sprintf("CharBuffer.get(int): index %d out of bounds for limit %d", idx, lim))
	}
	ch, err := charBufReadAt(obj, idx)
	if err != nil {
		return err
	}
	return int64(ch)
}

func charBufferPutIndex(params []any) any {
	obj, err := getBufObj(params, "CharBuffer.put(int, char)")
	if err != nil {
		return err
	}
	if bufGetBoolField(obj, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "CharBuffer.put(int, char): read-only buffer")
	}
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.put(int, char): missing arguments")
	}
	idx, ok1 := ghelpers.GetInt64Val(params[1])
	v, ok2 := ghelpers.GetInt64Val(params[2])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.put(int, char): invalid arguments")
	}
	idx = int64(int32(idx))
	lim := bufGetIntField(obj, bufFieldLimit)
	if idx < 0 || idx >= lim {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, fmt.Sprintf("CharBuffer.put(int, char): index %d out of bounds for limit %d", idx, lim))
	}
	if err := charBufWriteAt(obj, idx, uint16(v)); err != nil {
		return err
	}
	return obj
}

// --- Bulk char[] get/put ---

func charBufferGetArray(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CharBuffer.get(char[]): missing array")
	}
	dst, _, err := extractCharArraySlice(params[1], "CharBuffer.get(char[])")
	if err != nil {
		return err
	}
	return charBufferGetArrayRange([]any{params[0], params[1], int64(0), int64(len(dst))})
}

func charBufferGetArrayRange(params []any) any {
	obj, err := getBufObj(params, "CharBuffer.get(char[], int, int)")
	if err != nil {
		return err
	}
	if len(params) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.get(char[], int, int): missing arguments")
	}
	dst, _, err := extractCharArraySlice(params[1], "CharBuffer.get(char[], int, int)")
	if err != nil {
		return err
	}
	dstOff, ok1 := ghelpers.GetInt64Val(params[2])
	length, ok2 := ghelpers.GetInt64Val(params[3])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.get(char[], int, int): invalid arguments")
	}
	dstOff = int64(int32(dstOff))
	length = int64(int32(length))
	if bErr := checkArrayBounds(dstOff, length, int64(len(dst)), "CharBuffer.get"); bErr != nil {
		return bErr
	}
	pos := bufGetIntField(obj, bufFieldPosition)
	lim := bufGetIntField(obj, bufFieldLimit)
	if length > lim-pos {
		return ghelpers.GetGErrBlk(excNames.BufferUnderflowException, "CharBuffer.get: buffer underflow")
	}
	for i := int64(0); i < length; i++ {
		c, err := charBufReadAt(obj, pos+i)
		if err != nil {
			return err
		}
		dst[dstOff+i] = int64(c)
	}
	bufSetIntField(obj, bufFieldPosition, pos+length)
	return obj
}

func charBufferGetIndexArray(params []any) any {
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.get(int, char[]): missing arguments")
	}
	dst, _, err := extractCharArraySlice(params[2], "CharBuffer.get(int, char[])")
	if err != nil {
		return err
	}
	return charBufferGetIndexArrayRange([]any{params[0], params[1], params[2], int64(0), int64(len(dst))})
}

func charBufferGetIndexArrayRange(params []any) any {
	obj, err := getBufObj(params, "CharBuffer.get(int, char[], int, int)")
	if err != nil {
		return err
	}
	if len(params) < 5 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.get(int, char[], int, int): missing arguments")
	}
	index, ok0 := ghelpers.GetInt64Val(params[1])
	dst, _, err := extractCharArraySlice(params[2], "CharBuffer.get(int, char[], int, int)")
	if err != nil {
		return err
	}
	dstOff, ok1 := ghelpers.GetInt64Val(params[3])
	length, ok2 := ghelpers.GetInt64Val(params[4])
	if !ok0 || !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.get: invalid arguments")
	}
	index = int64(int32(index))
	dstOff = int64(int32(dstOff))
	length = int64(int32(length))
	lim := bufGetIntField(obj, bufFieldLimit)
	if bErr := checkSliceBounds(index, length, lim, "CharBuffer.get"); bErr != nil {
		return bErr
	}
	if bErr := checkArrayBounds(dstOff, length, int64(len(dst)), "CharBuffer.get"); bErr != nil {
		return bErr
	}
	for i := int64(0); i < length; i++ {
		c, err := charBufReadAt(obj, index+i)
		if err != nil {
			return err
		}
		dst[dstOff+i] = int64(c)
	}
	return obj
}

func charBufferPutArray(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CharBuffer.put(char[]): missing array")
	}
	src, _, err := extractCharArraySlice(params[1], "CharBuffer.put(char[])")
	if err != nil {
		return err
	}
	return charBufferPutArrayRange([]any{params[0], params[1], int64(0), int64(len(src))})
}

func charBufferPutArrayRange(params []any) any {
	obj, err := getBufObj(params, "CharBuffer.put(char[], int, int)")
	if err != nil {
		return err
	}
	if bufGetBoolField(obj, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "CharBuffer.put: read-only buffer")
	}
	if len(params) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.put(char[], int, int): missing arguments")
	}
	src, _, err := extractCharArraySlice(params[1], "CharBuffer.put(char[], int, int)")
	if err != nil {
		return err
	}
	srcOff, ok1 := ghelpers.GetInt64Val(params[2])
	length, ok2 := ghelpers.GetInt64Val(params[3])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.put: invalid arguments")
	}
	srcOff = int64(int32(srcOff))
	length = int64(int32(length))
	if bErr := checkArrayBounds(srcOff, length, int64(len(src)), "CharBuffer.put"); bErr != nil {
		return bErr
	}
	pos := bufGetIntField(obj, bufFieldPosition)
	lim := bufGetIntField(obj, bufFieldLimit)
	if length > lim-pos {
		return ghelpers.GetGErrBlk(excNames.BufferOverflowException, "CharBuffer.put: buffer overflow")
	}
	for i := int64(0); i < length; i++ {
		if err := charBufWriteAt(obj, pos+i, uint16(src[srcOff+i])); err != nil {
			return err
		}
	}
	bufSetIntField(obj, bufFieldPosition, pos+length)
	return obj
}

func charBufferPutIndexArray(params []any) any {
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.put(int, char[]): missing arguments")
	}
	src, _, err := extractCharArraySlice(params[2], "CharBuffer.put(int, char[])")
	if err != nil {
		return err
	}
	return charBufferPutIndexArrayRange([]any{params[0], params[1], params[2], int64(0), int64(len(src))})
}

func charBufferPutIndexArrayRange(params []any) any {
	obj, err := getBufObj(params, "CharBuffer.put(int, char[], int, int)")
	if err != nil {
		return err
	}
	if bufGetBoolField(obj, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "CharBuffer.put: read-only buffer")
	}
	if len(params) < 5 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.put(int, char[], int, int): missing arguments")
	}
	index, ok0 := ghelpers.GetInt64Val(params[1])
	src, _, err := extractCharArraySlice(params[2], "CharBuffer.put(int, char[], int, int)")
	if err != nil {
		return err
	}
	srcOff, ok1 := ghelpers.GetInt64Val(params[3])
	length, ok2 := ghelpers.GetInt64Val(params[4])
	if !ok0 || !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.put: invalid arguments")
	}
	index = int64(int32(index))
	srcOff = int64(int32(srcOff))
	length = int64(int32(length))
	lim := bufGetIntField(obj, bufFieldLimit)
	if bErr := checkSliceBounds(index, length, lim, "CharBuffer.put"); bErr != nil {
		return bErr
	}
	if bErr := checkArrayBounds(srcOff, length, int64(len(src)), "CharBuffer.put"); bErr != nil {
		return bErr
	}
	for i := int64(0); i < length; i++ {
		if err := charBufWriteAt(obj, index+i, uint16(src[srcOff+i])); err != nil {
			return err
		}
	}
	return obj
}

// --- Bulk CharBuffer / String put ---

func charBufferPutBuffer(params []any) any {
	dst, err := getBufObj(params, "CharBuffer.put(CharBuffer)")
	if err != nil {
		return err
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CharBuffer.put(CharBuffer): source buffer is null")
	}
	src, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.put(CharBuffer): invalid source buffer")
	}
	if src == dst {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.put(CharBuffer): source buffer is this buffer")
	}
	if bufGetBoolField(dst, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "CharBuffer.put(CharBuffer): read-only buffer")
	}
	srcPos := bufGetIntField(src, bufFieldPosition)
	srcLim := bufGetIntField(src, bufFieldLimit)
	n := srcLim - srcPos
	dstPos := bufGetIntField(dst, bufFieldPosition)
	dstLim := bufGetIntField(dst, bufFieldLimit)
	if n > dstLim-dstPos {
		return ghelpers.GetGErrBlk(excNames.BufferOverflowException, "CharBuffer.put(CharBuffer): buffer overflow")
	}
	if n > 0 {
		tmp := make([]uint16, n)
		for i := int64(0); i < n; i++ {
			c, err := charBufReadAt(src, srcPos+i)
			if err != nil {
				return err
			}
			tmp[i] = c
		}
		for i := int64(0); i < n; i++ {
			if err := charBufWriteAt(dst, dstPos+i, tmp[i]); err != nil {
				return err
			}
		}
		bufSetIntField(src, bufFieldPosition, srcPos+n)
		bufSetIntField(dst, bufFieldPosition, dstPos+n)
	}
	return dst
}

func charBufferPutIndexBufferRange(params []any) any {
	dst, err := getBufObj(params, "CharBuffer.put(int, CharBuffer, int, int)")
	if err != nil {
		return err
	}
	if bufGetBoolField(dst, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "CharBuffer.put: read-only buffer")
	}
	if len(params) < 5 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.put(int, CharBuffer, int, int): missing arguments")
	}
	index, ok0 := ghelpers.GetInt64Val(params[1])
	if params[2] == nil || object.IsNull(params[2]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CharBuffer.put: source buffer is null")
	}
	src, okSrc := params[2].(*object.Object)
	srcOffArg, ok1 := ghelpers.GetInt64Val(params[3])
	length, ok2 := ghelpers.GetInt64Val(params[4])
	if !ok0 || !okSrc || !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.put: invalid arguments")
	}
	index = int64(int32(index))
	srcOffArg = int64(int32(srcOffArg))
	length = int64(int32(length))
	if bErr := checkSliceBounds(index, length, bufGetIntField(dst, bufFieldLimit), "CharBuffer.put"); bErr != nil {
		return bErr
	}
	if bErr := checkSliceBounds(srcOffArg, length, bufGetIntField(src, bufFieldLimit), "CharBuffer.put"); bErr != nil {
		return bErr
	}
	if length > 0 {
		tmp := make([]uint16, length)
		for i := int64(0); i < length; i++ {
			c, err := charBufReadAt(src, srcOffArg+i)
			if err != nil {
				return err
			}
			tmp[i] = c
		}
		for i := int64(0); i < length; i++ {
			if err := charBufWriteAt(dst, index+i, tmp[i]); err != nil {
				return err
			}
		}
	}
	return dst
}

func charBufferPutString(params []any) any {
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CharBuffer.put(String): null String")
	}
	strObj, ok := params[1].(*object.Object)
	if !ok || !object.IsStringObject(strObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.put(String): invalid String")
	}
	u16 := utf16.Encode([]rune(object.GoStringFromStringObject(strObj)))
	return charBufferPutStringRange([]any{params[0], params[1], int64(0), int64(len(u16))})
}

func charBufferPutStringRange(params []any) any {
	obj, err := getBufObj(params, "CharBuffer.put(String, int, int)")
	if err != nil {
		return err
	}
	if bufGetBoolField(obj, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "CharBuffer.put(String, int, int): read-only buffer")
	}
	if len(params) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.put(String, int, int): missing arguments")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CharBuffer.put(String, int, int): null String")
	}
	strObj, ok := params[1].(*object.Object)
	if !ok || !object.IsStringObject(strObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.put(String, int, int): invalid String")
	}
	start, ok1 := ghelpers.GetInt64Val(params[2])
	end, ok2 := ghelpers.GetInt64Val(params[3])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.put(String, int, int): invalid start/end")
	}
	start = int64(int32(start))
	end = int64(int32(end))
	u16 := utf16.Encode([]rune(object.GoStringFromStringObject(strObj)))
	strLen := int64(len(u16))
	if start < 0 || start > strLen || end < start || end > strLen {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException,
			fmt.Sprintf("CharBuffer.put(String, %d, %d): length=%d", start, end, strLen))
	}
	length := end - start
	pos := bufGetIntField(obj, bufFieldPosition)
	lim := bufGetIntField(obj, bufFieldLimit)
	if length > lim-pos {
		return ghelpers.GetGErrBlk(excNames.BufferOverflowException, "CharBuffer.put(String, int, int): buffer overflow")
	}
	for i := int64(0); i < length; i++ {
		if err := charBufWriteAt(obj, pos+i, u16[start+i]); err != nil {
			return err
		}
	}
	bufSetIntField(obj, bufFieldPosition, pos+length)
	return obj
}

// --- Readable ---

func charBufferRead(params []any) any {
	src, err := getBufObj(params, "CharBuffer.read")
	if err != nil {
		return err
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CharBuffer.read: target buffer is null")
	}
	target, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.read: invalid target buffer")
	}
	if target == src {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.read: target buffer is this buffer")
	}
	if bufGetBoolField(target, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "CharBuffer.read: target buffer is read-only")
	}
	srcPos := bufGetIntField(src, bufFieldPosition)
	srcLim := bufGetIntField(src, bufFieldLimit)
	srcRem := srcLim - srcPos
	if srcRem <= 0 {
		return int64(-1)
	}
	dstPos := bufGetIntField(target, bufFieldPosition)
	dstLim := bufGetIntField(target, bufFieldLimit)
	dstRem := dstLim - dstPos
	n := srcRem
	if dstRem < n {
		n = dstRem
	}
	if n > 0 {
		tmp := make([]uint16, n)
		for i := int64(0); i < n; i++ {
			c, err := charBufReadAt(src, srcPos+i)
			if err != nil {
				return err
			}
			tmp[i] = c
		}
		for i := int64(0); i < n; i++ {
			if err := charBufWriteAt(target, dstPos+i, tmp[i]); err != nil {
				return err
			}
		}
		bufSetIntField(src, bufFieldPosition, srcPos+n)
		bufSetIntField(target, bufFieldPosition, dstPos+n)
	}
	return n
}

// --- CharSequence & Appendable ---

func charBufferIsEmpty(params []any) any {
	obj, err := getBufObj(params, "CharBuffer.isEmpty")
	if err != nil {
		return err
	}
	if bufGetIntField(obj, bufFieldLimit)-bufGetIntField(obj, bufFieldPosition) <= 0 {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func charBufferCharAt(params []any) any {
	obj, err := getBufObj(params, "CharBuffer.charAt")
	if err != nil {
		return err
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.charAt: missing index")
	}
	idx, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.charAt: invalid index")
	}
	idx = int64(int32(idx))
	pos := bufGetIntField(obj, bufFieldPosition)
	lim := bufGetIntField(obj, bufFieldLimit)
	rem := lim - pos
	if idx < 0 || idx >= rem {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException,
			fmt.Sprintf("CharBuffer.charAt: index %d out of bounds for length %d", idx, rem))
	}
	ch, err := charBufReadAt(obj, pos+idx)
	if err != nil {
		return err
	}
	return int64(ch)
}

func charBufferSubSequence(params []any) any {
	obj, err := getBufObj(params, "CharBuffer.subSequence")
	if err != nil {
		return err
	}
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.subSequence: missing arguments")
	}
	start, ok1 := ghelpers.GetInt64Val(params[1])
	end, ok2 := ghelpers.GetInt64Val(params[2])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.subSequence: invalid arguments")
	}
	start = int64(int32(start))
	end = int64(int32(end))
	pos := bufGetIntField(obj, bufFieldPosition)
	lim := bufGetIntField(obj, bufFieldLimit)
	rem := lim - pos
	if start < 0 || end > rem || start > end {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException,
			fmt.Sprintf("CharBuffer.subSequence(%d, %d): length=%d", start, end, rem))
	}
	view, err := charBufferCloneView(obj, -1, pos+start, pos+end, bufGetIntField(obj, bufFieldCapacity), 0, false)
	if err != nil {
		return err
	}
	return view
}

func charBufferToString(params []any) any {
	obj, err := getBufObj(params, "CharBuffer.toString")
	if err != nil {
		return err
	}
	pos := bufGetIntField(obj, bufFieldPosition)
	lim := bufGetIntField(obj, bufFieldLimit)
	n := lim - pos
	if n <= 0 {
		return object.StringObjectFromGoString("")
	}
	u16 := make([]uint16, n)
	for i := int64(0); i < n; i++ {
		c, err := charBufReadAt(obj, pos+i)
		if err != nil {
			return err
		}
		u16[i] = c
	}
	return object.StringObjectFromGoString(string(utf16.Decode(u16)))
}

func charBufferAppendCharSeq(params []any) any {
	obj, err := getBufObj(params, "CharBuffer.append(CharSequence)")
	if err != nil {
		return err
	}
	if bufGetBoolField(obj, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "CharBuffer.append: read-only buffer")
	}
	var chars []uint16
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		chars = utf16.Encode([]rune("null"))
	} else {
		csObj, ok := params[1].(*object.Object)
		if !ok {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.append: invalid CharSequence")
		}
		var err *ghelpers.GErrBlk
		chars, err = extractCharSequenceU16(csObj)
		if err != nil {
			return err
		}
	}
	pos := bufGetIntField(obj, bufFieldPosition)
	lim := bufGetIntField(obj, bufFieldLimit)
	if int64(len(chars)) > lim-pos {
		return ghelpers.GetGErrBlk(excNames.BufferOverflowException, "CharBuffer.append: buffer overflow")
	}
	for i, c := range chars {
		if err := charBufWriteAt(obj, pos+int64(i), c); err != nil {
			return err
		}
	}
	bufSetIntField(obj, bufFieldPosition, pos+int64(len(chars)))
	return obj
}

func charBufferAppendCharSeqRange(params []any) any {
	obj, err := getBufObj(params, "CharBuffer.append(CharSequence, int, int)")
	if err != nil {
		return err
	}
	if bufGetBoolField(obj, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "CharBuffer.append: read-only buffer")
	}
	if len(params) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.append: missing arguments")
	}
	start, ok1 := ghelpers.GetInt64Val(params[2])
	end, ok2 := ghelpers.GetInt64Val(params[3])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.append: invalid start/end")
	}
	start = int64(int32(start))
	end = int64(int32(end))
	var chars []uint16
	if params[1] == nil || object.IsNull(params[1]) {
		chars = utf16.Encode([]rune("null"))
	} else {
		csObj, ok := params[1].(*object.Object)
		if !ok {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharBuffer.append: invalid CharSequence")
		}
		var err *ghelpers.GErrBlk
		chars, err = extractCharSequenceU16(csObj)
		if err != nil {
			return err
		}
	}
	n := int64(len(chars))
	if start < 0 || start > n || end < start || end > n {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException,
			fmt.Sprintf("CharBuffer.append(CharSequence, %d, %d): length=%d", start, end, n))
	}
	length := end - start
	pos := bufGetIntField(obj, bufFieldPosition)
	lim := bufGetIntField(obj, bufFieldLimit)
	if length > lim-pos {
		return ghelpers.GetGErrBlk(excNames.BufferOverflowException, "CharBuffer.append: buffer overflow")
	}
	for i := int64(0); i < length; i++ {
		if err := charBufWriteAt(obj, pos+i, chars[start+i]); err != nil {
			return err
		}
	}
	bufSetIntField(obj, bufFieldPosition, pos+length)
	return obj
}

// --- Order / Object / Comparable / mismatch ---

func charBufferOrder(params []any) any {
	obj, err := getBufObj(params, "CharBuffer.order")
	if err != nil {
		return err
	}
	if bufGetBoolField(obj, bufFieldBigEndian) {
		return getBigEndianOrder()
	}
	return getLittleEndianOrder()
}

func charBufferHashCode(params []any) any {
	obj, err := getBufObj(params, "CharBuffer.hashCode")
	if err != nil {
		return err
	}
	pos := bufGetIntField(obj, bufFieldPosition)
	lim := bufGetIntField(obj, bufFieldLimit)
	var h int32 = 1
	for i := lim - 1; i >= pos; i-- {
		c, err := charBufReadAt(obj, i)
		if err != nil {
			return err
		}
		h = 31*h + int32(c)
	}
	return int64(h)
}

func charBufferEquals(params []any) any {
	self, err := getBufObj(params, "CharBuffer.equals")
	if err != nil {
		return err
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return types.JavaBoolFalse
	}
	other, ok := params[1].(*object.Object)
	if !ok {
		return types.JavaBoolFalse
	}
	if self == other {
		return types.JavaBoolTrue
	}
	if object.GoStringFromStringPoolIndex(other.KlassName) != charBufferClassName {
		return types.JavaBoolFalse
	}
	p1, l1 := bufGetIntField(self, bufFieldPosition), bufGetIntField(self, bufFieldLimit)
	p2, l2 := bufGetIntField(other, bufFieldPosition), bufGetIntField(other, bufFieldLimit)
	n1, n2 := l1-p1, l2-p2
	if n1 != n2 {
		return types.JavaBoolFalse
	}
	for i := int64(0); i < n1; i++ {
		c1, err1 := charBufReadAt(self, p1+i)
		c2, err2 := charBufReadAt(other, p2+i)
		if err1 != nil || err2 != nil || c1 != c2 {
			return types.JavaBoolFalse
		}
	}
	return types.JavaBoolTrue
}

func charBufferCompareTo(params []any) any {
	self, err := getBufObj(params, "CharBuffer.compareTo")
	if err != nil {
		return err
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CharBuffer.compareTo: null argument")
	}
	other, ok := params[1].(*object.Object)
	if !ok || object.GoStringFromStringPoolIndex(other.KlassName) != charBufferClassName {
		return ghelpers.GetGErrBlk(excNames.ClassCastException, "CharBuffer.compareTo: argument is not a CharBuffer")
	}
	p1, l1 := bufGetIntField(self, bufFieldPosition), bufGetIntField(self, bufFieldLimit)
	p2, l2 := bufGetIntField(other, bufFieldPosition), bufGetIntField(other, bufFieldLimit)
	n1, n2 := l1-p1, l2-p2
	minLen := n1
	if n2 < minLen {
		minLen = n2
	}
	for i := int64(0); i < minLen; i++ {
		c1, err := charBufReadAt(self, p1+i)
		if err != nil {
			return err
		}
		c2, err := charBufReadAt(other, p2+i)
		if err != nil {
			return err
		}
		if c1 != c2 {
			return int64(c1) - int64(c2)
		}
	}
	return n1 - n2
}

func charBufferMismatch(params []any) any {
	self, err := getBufObj(params, "CharBuffer.mismatch")
	if err != nil {
		return err
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CharBuffer.mismatch: null argument")
	}
	other, ok := params[1].(*object.Object)
	if !ok || object.GoStringFromStringPoolIndex(other.KlassName) != charBufferClassName {
		return ghelpers.GetGErrBlk(excNames.ClassCastException, "CharBuffer.mismatch: argument is not a CharBuffer")
	}
	p1, l1 := bufGetIntField(self, bufFieldPosition), bufGetIntField(self, bufFieldLimit)
	p2, l2 := bufGetIntField(other, bufFieldPosition), bufGetIntField(other, bufFieldLimit)
	n1, n2 := l1-p1, l2-p2
	minLen := n1
	if n2 < minLen {
		minLen = n2
	}
	for i := int64(0); i < minLen; i++ {
		c1, err := charBufReadAt(self, p1+i)
		if err != nil {
			return err
		}
		c2, err := charBufReadAt(other, p2+i)
		if err != nil {
			return err
		}
		if c1 != c2 {
			return i
		}
	}
	if n1 != n2 {
		return minLen
	}
	return int64(-1)
}
