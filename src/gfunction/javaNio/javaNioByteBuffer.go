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
	"math"
)

func Load_Nio_ByteBuffer() {
	reg := func(sig string, slots int, fn func([]any) any) {
		ghelpers.MethodSignatures[byteBufferClassName+"."+sig] = ghelpers.GMeth{
			ParamSlots: slots,
			GFunction:  fn,
		}
	}

	reg("<clinit>()V", 0, ghelpers.ClinitGeneric)

	// Static factories
	reg("allocate(I)Ljava/nio/ByteBuffer;", 1, byteBufferAllocate)
	reg("allocateDirect(I)Ljava/nio/ByteBuffer;", 1, byteBufferAllocateDirect)
	reg("wrap([B)Ljava/nio/ByteBuffer;", 1, byteBufferWrap)
	reg("wrap([BII)Ljava/nio/ByteBuffer;", 3, byteBufferWrapRange)

	// Buffer inherited methods
	reg("capacity()I", 0, bufferCapacity)
	reg("position()I", 0, bufferPosition)
	reg("limit()I", 0, bufferLimit)
	reg("remaining()I", 0, bufferRemaining)
	reg("hasRemaining()Z", 0, bufferHasRemaining)
	reg("isReadOnly()Z", 0, bufferIsReadOnly)
	reg("isDirect()Z", 0, bufferIsDirect)
	reg("hasArray()Z", 0, bufferHasArray)
	reg("array()[B", 0, bufferArray)
	reg("array()Ljava/lang/Object;", 0, bufferArray)
	reg("arrayOffset()I", 0, bufferArrayOffset)

	// Covariant and bridge Buffer methods
	reg("position(I)Ljava/nio/ByteBuffer;", 1, bufferSetPosition)
	reg("position(I)Ljava/nio/Buffer;", 1, bufferSetPosition)
	reg("limit(I)Ljava/nio/ByteBuffer;", 1, bufferSetLimit)
	reg("limit(I)Ljava/nio/Buffer;", 1, bufferSetLimit)
	reg("mark()Ljava/nio/ByteBuffer;", 0, bufferMark)
	reg("mark()Ljava/nio/Buffer;", 0, bufferMark)
	reg("reset()Ljava/nio/ByteBuffer;", 0, bufferReset)
	reg("reset()Ljava/nio/Buffer;", 0, bufferReset)
	reg("clear()Ljava/nio/ByteBuffer;", 0, bufferClear)
	reg("clear()Ljava/nio/Buffer;", 0, bufferClear)
	reg("flip()Ljava/nio/ByteBuffer;", 0, bufferFlip)
	reg("flip()Ljava/nio/Buffer;", 0, bufferFlip)
	reg("rewind()Ljava/nio/ByteBuffer;", 0, bufferRewind)
	reg("rewind()Ljava/nio/Buffer;", 0, bufferRewind)

	// Slicing / duplication / read-only / compact
	reg("slice()Ljava/nio/ByteBuffer;", 0, byteBufferSlice)
	reg("slice()Ljava/nio/Buffer;", 0, byteBufferSlice)
	reg("slice(II)Ljava/nio/ByteBuffer;", 2, byteBufferSliceRange)
	reg("slice(II)Ljava/nio/Buffer;", 2, byteBufferSliceRange)
	reg("duplicate()Ljava/nio/ByteBuffer;", 0, byteBufferDuplicate)
	reg("duplicate()Ljava/nio/Buffer;", 0, byteBufferDuplicate)
	reg("asReadOnlyBuffer()Ljava/nio/ByteBuffer;", 0, byteBufferAsReadOnlyBuffer)
	reg("compact()Ljava/nio/ByteBuffer;", 0, byteBufferCompact)

	// Byte order and alignment
	reg("order()Ljava/nio/ByteOrder;", 0, byteBufferGetOrder)
	reg("order(Ljava/nio/ByteOrder;)Ljava/nio/ByteBuffer;", 1, byteBufferSetOrder)
	reg("alignmentOffset(II)I", 2, byteBufferAlignmentOffset)
	reg("alignedSlice(I)Ljava/nio/ByteBuffer;", 1, byteBufferAlignedSlice)

	// Single byte get/put
	reg("get()B", 0, byteBufferGet)
	reg("put(B)Ljava/nio/ByteBuffer;", 1, byteBufferPut)
	reg("get(I)B", 1, byteBufferGetIndex)
	reg("put(IB)Ljava/nio/ByteBuffer;", 2, byteBufferPutIndex)

	// Bulk byte array get/put
	reg("get([B)Ljava/nio/ByteBuffer;", 1, byteBufferGetArray)
	reg("get([BII)Ljava/nio/ByteBuffer;", 3, byteBufferGetArrayRange)
	reg("get(I[B)Ljava/nio/ByteBuffer;", 2, byteBufferGetIndexArray)
	reg("get(I[BII)Ljava/nio/ByteBuffer;", 4, byteBufferGetIndexArrayRange)
	reg("put([B)Ljava/nio/ByteBuffer;", 1, byteBufferPutArray)
	reg("put([BII)Ljava/nio/ByteBuffer;", 3, byteBufferPutArrayRange)
	reg("put(I[B)Ljava/nio/ByteBuffer;", 2, byteBufferPutIndexArray)
	reg("put(I[BII)Ljava/nio/ByteBuffer;", 4, byteBufferPutIndexArrayRange)

	// Bulk ByteBuffer put
	reg("put(Ljava/nio/ByteBuffer;)Ljava/nio/ByteBuffer;", 1, byteBufferPutBuffer)
	reg("put(ILjava/nio/ByteBuffer;II)Ljava/nio/ByteBuffer;", 4, byteBufferPutIndexBufferRange)

	// Primitive typed get/put (note: J and D occupy 1 slot each in Jacobin)
	reg("getChar()C", 0, byteBufferGetChar)
	reg("putChar(C)Ljava/nio/ByteBuffer;", 1, byteBufferPutChar)
	reg("getChar(I)C", 1, byteBufferGetCharIndex)
	reg("putChar(IC)Ljava/nio/ByteBuffer;", 2, byteBufferPutCharIndex)

	reg("getShort()S", 0, byteBufferGetShort)
	reg("putShort(S)Ljava/nio/ByteBuffer;", 1, byteBufferPutShort)
	reg("getShort(I)S", 1, byteBufferGetShortIndex)
	reg("putShort(IS)Ljava/nio/ByteBuffer;", 2, byteBufferPutShortIndex)

	reg("getInt()I", 0, byteBufferGetInt)
	reg("putInt(I)Ljava/nio/ByteBuffer;", 1, byteBufferPutInt)
	reg("getInt(I)I", 1, byteBufferGetIntIndex)
	reg("putInt(II)Ljava/nio/ByteBuffer;", 2, byteBufferPutIntIndex)

	reg("getLong()J", 0, byteBufferGetLong)
	reg("putLong(J)Ljava/nio/ByteBuffer;", 1, byteBufferPutLong)
	reg("getLong(I)J", 1, byteBufferGetLongIndex)
	reg("putLong(IJ)Ljava/nio/ByteBuffer;", 2, byteBufferPutLongIndex)

	reg("getFloat()F", 0, byteBufferGetFloat)
	reg("putFloat(F)Ljava/nio/ByteBuffer;", 1, byteBufferPutFloat)
	reg("getFloat(I)F", 1, byteBufferGetFloatIndex)
	reg("putFloat(IF)Ljava/nio/ByteBuffer;", 2, byteBufferPutFloatIndex)

	reg("getDouble()D", 0, byteBufferGetDouble)
	reg("putDouble(D)Ljava/nio/ByteBuffer;", 1, byteBufferPutDouble)
	reg("getDouble(I)D", 1, byteBufferGetDoubleIndex)
	reg("putDouble(ID)Ljava/nio/ByteBuffer;", 2, byteBufferPutDoubleIndex)

	// View buffers
	reg("asCharBuffer()Ljava/nio/CharBuffer;", 0, byteBufferAsCharBuffer)
	reg("asShortBuffer()Ljava/nio/ShortBuffer;", 0, ghelpers.TrapFunction)
	reg("asIntBuffer()Ljava/nio/IntBuffer;", 0, ghelpers.TrapFunction)
	reg("asLongBuffer()Ljava/nio/LongBuffer;", 0, ghelpers.TrapFunction)
	reg("asFloatBuffer()Ljava/nio/FloatBuffer;", 0, ghelpers.TrapFunction)
	reg("asDoubleBuffer()Ljava/nio/DoubleBuffer;", 0, ghelpers.TrapFunction)

	// Object / Comparable / mismatch
	reg("toString()Ljava/lang/String;", 0, byteBufferToString)
	reg("hashCode()I", 0, byteBufferHashCode)
	reg("equals(Ljava/lang/Object;)Z", 1, byteBufferEquals)
	reg("compareTo(Ljava/nio/ByteBuffer;)I", 1, byteBufferCompareTo)
	reg("compareTo(Ljava/lang/Object;)I", 1, byteBufferCompareTo)
	reg("mismatch(Ljava/nio/ByteBuffer;)I", 1, byteBufferMismatch)
}

// --- Internal helpers ---

func makeHeapByteBuffer(arrObj *object.Object, mark, pos, lim, cap, offset int64, readOnly bool) *object.Object {
	cls := byteBufferClassName
	obj := object.MakeEmptyObjectWithClassName(&cls)
	initBufferFields(obj, mark, pos, lim, cap, offset, readOnly, false, true)
	obj.FieldTable[bufFieldHb] = object.Field{Ftype: types.JavaByteArray, Fvalue: arrObj}
	return obj
}

func makeDirectByteBuffer(backing []types.JavaByte, mark, pos, lim, cap, offset int64, readOnly bool) *object.Object {
	cls := byteBufferClassName
	obj := object.MakeEmptyObjectWithClassName(&cls)
	initBufferFields(obj, mark, pos, lim, cap, offset, readOnly, true, true)
	obj.FieldTable[bufFieldDirectBuf] = object.Field{Ftype: types.JavaByteArray, Fvalue: backing}
	return obj
}

func makeByteBufferFromGoBytes(data []byte) *object.Object {
	arrObj := object.Make1DimArray(object.T_BYTE, int64(len(data)))
	jba := arrObj.FieldTable["value"].Fvalue.([]types.JavaByte)
	for i, b := range data {
		jba[i] = types.JavaByte(b)
	}
	return makeHeapByteBuffer(arrObj, -1, 0, int64(len(data)), int64(len(data)), 0, false)
}

func byteBufferBackingSlice(obj *object.Object) ([]types.JavaByte, *ghelpers.GErrBlk) {
	if bufGetBoolField(obj, bufFieldIsDirect) {
		if fld, ok := obj.FieldTable[bufFieldDirectBuf]; ok {
			if s, ok := fld.Fvalue.([]types.JavaByte); ok {
				return s, nil
			}
		}
		return nil, ghelpers.GetGErrBlk(excNames.IllegalStateException, "ByteBuffer: missing direct backing storage")
	}
	arrObj, ok := bufHasBackingArrayObject(obj)
	if !ok {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalStateException, "ByteBuffer: missing heap backing array")
	}
	fld, ok := arrObj.FieldTable["value"]
	if !ok {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalStateException, "ByteBuffer: backing array missing value field")
	}
	s, ok := fld.Fvalue.([]types.JavaByte)
	if !ok {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalStateException, "ByteBuffer: backing array is not byte[]")
	}
	return s, nil
}

func extractJavaByteSlice(arg any, fn string) ([]types.JavaByte, *object.Object, *ghelpers.GErrBlk) {
	if arg == nil || object.IsNull(arg) {
		return nil, nil, ghelpers.GetGErrBlk(excNames.NullPointerException, fn+": byte array is null")
	}
	arrObj, ok := arg.(*object.Object)
	if !ok {
		return nil, nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fn+": argument is not a byte array")
	}
	fld, ok := arrObj.FieldTable["value"]
	if !ok {
		return nil, nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fn+": byte array missing value field")
	}
	jba, ok := fld.Fvalue.([]types.JavaByte)
	if !ok {
		return nil, nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fn+": argument is not byte[]")
	}
	return jba, arrObj, nil
}

func byteBufferBinaryOrder(obj *object.Object) binary.ByteOrder {
	if bufGetBoolField(obj, bufFieldBigEndian) {
		return binary.BigEndian
	}
	return binary.LittleEndian
}

func extractFloat64Arg(arg any) (float64, bool) {
	switch v := arg.(type) {
	case float64:
		return v, true
	case float32:
		return float64(v), true
	default:
		return 0, false
	}
}

func byteBufferCloneView(obj *object.Object, mark, pos, lim, cap, offset int64, readOnly bool) (*object.Object, *ghelpers.GErrBlk) {
	if bufGetBoolField(obj, bufFieldIsDirect) {
		s, err := byteBufferBackingSlice(obj)
		if err != nil {
			return nil, err
		}
		return makeDirectByteBuffer(s, mark, pos, lim, cap, offset, readOnly), nil
	}
	arrObj, ok := bufHasBackingArrayObject(obj)
	if !ok {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalStateException, "ByteBuffer: missing backing array")
	}
	return makeHeapByteBuffer(arrObj, mark, pos, lim, cap, offset, readOnly), nil
}

// --- Static factories ---

func byteBufferAllocate(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.allocate: missing capacity")
	}
	capVal, ok := ghelpers.GetInt64Val(params[0])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.allocate: invalid capacity")
	}
	capVal = int64(int32(capVal))
	if capVal < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("ByteBuffer.allocate: capacity < 0: (%d < 0)", capVal))
	}
	arrObj := object.Make1DimArray(object.T_BYTE, capVal)
	return makeHeapByteBuffer(arrObj, -1, 0, capVal, capVal, 0, false)
}

func byteBufferAllocateDirect(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.allocateDirect: missing capacity")
	}
	capVal, ok := ghelpers.GetInt64Val(params[0])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.allocateDirect: invalid capacity")
	}
	capVal = int64(int32(capVal))
	if capVal < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("ByteBuffer.allocateDirect: capacity < 0: (%d < 0)", capVal))
	}
	backing := make([]types.JavaByte, capVal)
	return makeDirectByteBuffer(backing, -1, 0, capVal, capVal, 0, false)
}

func byteBufferWrap(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ByteBuffer.wrap: byte array is null")
	}
	jba, arrObj, err := extractJavaByteSlice(params[0], "ByteBuffer.wrap")
	if err != nil {
		return err
	}
	n := int64(len(jba))
	return makeHeapByteBuffer(arrObj, -1, 0, n, n, 0, false)
}

func byteBufferWrapRange(params []any) any {
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.wrap(byte[], int, int): missing arguments")
	}
	jba, arrObj, err := extractJavaByteSlice(params[0], "ByteBuffer.wrap")
	if err != nil {
		return err
	}
	off, ok1 := ghelpers.GetInt64Val(params[1])
	length, ok2 := ghelpers.GetInt64Val(params[2])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.wrap: invalid offset or length")
	}
	off = int64(int32(off))
	length = int64(int32(length))
	arrLen := int64(len(jba))
	if bErr := checkArrayBounds(off, length, arrLen, "ByteBuffer.wrap"); bErr != nil {
		return bErr
	}
	return makeHeapByteBuffer(arrObj, -1, off, off+length, arrLen, 0, false)
}

// --- Slicing / Duplicating / Compact ---

func byteBufferSlice(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.slice")
	if err != nil {
		return err
	}
	pos := bufGetIntField(obj, bufFieldPosition)
	lim := bufGetIntField(obj, bufFieldLimit)
	rem := lim - pos
	if rem < 0 {
		rem = 0
	}
	off := bufGetIntField(obj, bufFieldOffset) + pos
	view, err := byteBufferCloneView(obj, -1, 0, rem, rem, off, bufGetBoolField(obj, bufFieldIsReadOnly))
	if err != nil {
		return err
	}
	return view
}

func byteBufferSliceRange(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.slice(int, int)")
	if err != nil {
		return err
	}
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.slice(int, int): missing arguments")
	}
	index, ok1 := ghelpers.GetInt64Val(params[1])
	length, ok2 := ghelpers.GetInt64Val(params[2])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.slice(int, int): invalid arguments")
	}
	index = int64(int32(index))
	length = int64(int32(length))
	lim := bufGetIntField(obj, bufFieldLimit)
	if bErr := checkSliceBounds(index, length, lim, "ByteBuffer.slice"); bErr != nil {
		return bErr
	}
	off := bufGetIntField(obj, bufFieldOffset) + index
	view, err := byteBufferCloneView(obj, -1, 0, length, length, off, bufGetBoolField(obj, bufFieldIsReadOnly))
	if err != nil {
		return err
	}
	return view
}

func byteBufferDuplicate(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.duplicate")
	if err != nil {
		return err
	}
	view, err := byteBufferCloneView(
		obj,
		bufGetIntField(obj, bufFieldMark),
		bufGetIntField(obj, bufFieldPosition),
		bufGetIntField(obj, bufFieldLimit),
		bufGetIntField(obj, bufFieldCapacity),
		bufGetIntField(obj, bufFieldOffset),
		bufGetBoolField(obj, bufFieldIsReadOnly),
	)
	if err != nil {
		return err
	}
	return view
}

func byteBufferAsReadOnlyBuffer(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.asReadOnlyBuffer")
	if err != nil {
		return err
	}
	view, err := byteBufferCloneView(
		obj,
		bufGetIntField(obj, bufFieldMark),
		bufGetIntField(obj, bufFieldPosition),
		bufGetIntField(obj, bufFieldLimit),
		bufGetIntField(obj, bufFieldCapacity),
		bufGetIntField(obj, bufFieldOffset),
		true,
	)
	if err != nil {
		return err
	}
	return view
}

func byteBufferCompact(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.compact")
	if err != nil {
		return err
	}
	if bufGetBoolField(obj, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "ByteBuffer.compact: read-only buffer")
	}
	s, err := byteBufferBackingSlice(obj)
	if err != nil {
		return err
	}
	pos := bufGetIntField(obj, bufFieldPosition)
	lim := bufGetIntField(obj, bufFieldLimit)
	capVal := bufGetIntField(obj, bufFieldCapacity)
	off := bufGetIntField(obj, bufFieldOffset)
	rem := lim - pos
	if rem > 0 {
		copy(s[off:off+rem], s[off+pos:off+lim])
	}
	bufSetIntField(obj, bufFieldPosition, rem)
	bufSetIntField(obj, bufFieldLimit, capVal)
	bufSetIntField(obj, bufFieldMark, -1)
	return obj
}

// --- Byte order and alignment ---

func byteBufferGetOrder(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.order")
	if err != nil {
		return err
	}
	if bufGetBoolField(obj, bufFieldBigEndian) {
		return getBigEndianOrder()
	}
	return getLittleEndianOrder()
}

func byteBufferSetOrder(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.order(ByteOrder)")
	if err != nil {
		return err
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		bufSetBoolField(obj, bufFieldBigEndian, false)
		return obj
	}
	orderObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.order: invalid ByteOrder")
	}
	bufSetBoolField(obj, bufFieldBigEndian, isBigEndianOrderObj(orderObj))
	return obj
}

func byteBufferAlignmentOffset(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.alignmentOffset")
	if err != nil {
		return err
	}
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.alignmentOffset: missing arguments")
	}
	index, ok1 := ghelpers.GetInt64Val(params[1])
	unitSize, ok2 := ghelpers.GetInt64Val(params[2])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.alignmentOffset: invalid arguments")
	}
	index = int64(int32(index))
	unitSize = int64(int32(unitSize))
	if index < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("ByteBuffer.alignmentOffset: Index less than zero: %d", index))
	}
	if unitSize < 1 || (unitSize&(unitSize-1)) != 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("ByteBuffer.alignmentOffset: Unit size not a power of two: %d", unitSize))
	}
	if unitSize > 8 && !bufGetBoolField(obj, bufFieldIsDirect) {
		return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, fmt.Sprintf("ByteBuffer.alignmentOffset: Unit size unsupported for non-direct buffers: %d", unitSize))
	}
	off := bufGetIntField(obj, bufFieldOffset)
	return (off + index) & (unitSize - 1)
}

func byteBufferAlignedSlice(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.alignedSlice")
	if err != nil {
		return err
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.alignedSlice: missing unitSize")
	}
	unitSize, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.alignedSlice: invalid unitSize")
	}
	unitSize = int64(int32(unitSize))
	if unitSize < 1 || (unitSize&(unitSize-1)) != 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("ByteBuffer.alignedSlice: Unit size not a power of two: %d", unitSize))
	}
	if unitSize > 8 && !bufGetBoolField(obj, bufFieldIsDirect) {
		return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, fmt.Sprintf("ByteBuffer.alignedSlice: Unit size unsupported for non-direct buffers: %d", unitSize))
	}
	pos := bufGetIntField(obj, bufFieldPosition)
	lim := bufGetIntField(obj, bufFieldLimit)
	off := bufGetIntField(obj, bufFieldOffset)
	posMod := (off + pos) & (unitSize - 1)
	limMod := (off + lim) & (unitSize - 1)
	alignedPos := pos
	if posMod > 0 {
		alignedPos = pos + (unitSize - posMod)
	}
	alignedLim := lim - limMod
	if alignedPos > alignedLim {
		alignedPos = alignedLim
		if alignedPos < pos {
			alignedPos = pos
		}
		return byteBufferSliceRange([]any{obj, alignedPos, int64(0)})
	}
	return byteBufferSliceRange([]any{obj, alignedPos, alignedLim - alignedPos})
}

// --- Single byte get/put ---

func byteBufferGet(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.get")
	if err != nil {
		return err
	}
	pos := bufGetIntField(obj, bufFieldPosition)
	lim := bufGetIntField(obj, bufFieldLimit)
	if pos >= lim {
		return ghelpers.GetGErrBlk(excNames.BufferUnderflowException, "ByteBuffer.get: buffer underflow")
	}
	s, err := byteBufferBackingSlice(obj)
	if err != nil {
		return err
	}
	off := bufGetIntField(obj, bufFieldOffset)
	val := s[off+pos]
	bufSetIntField(obj, bufFieldPosition, pos+1)
	return int64(int8(val))
}

func byteBufferPut(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.put(byte)")
	if err != nil {
		return err
	}
	if bufGetBoolField(obj, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "ByteBuffer.put: read-only buffer")
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.put(byte): missing byte")
	}
	v, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.put(byte): invalid byte")
	}
	pos := bufGetIntField(obj, bufFieldPosition)
	lim := bufGetIntField(obj, bufFieldLimit)
	if pos >= lim {
		return ghelpers.GetGErrBlk(excNames.BufferOverflowException, "ByteBuffer.put: buffer overflow")
	}
	s, err := byteBufferBackingSlice(obj)
	if err != nil {
		return err
	}
	off := bufGetIntField(obj, bufFieldOffset)
	s[off+pos] = types.JavaByte(int8(v))
	bufSetIntField(obj, bufFieldPosition, pos+1)
	return obj
}

func byteBufferGetIndex(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.get(int)")
	if err != nil {
		return err
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.get(int): missing index")
	}
	idx, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.get(int): invalid index")
	}
	idx = int64(int32(idx))
	lim := bufGetIntField(obj, bufFieldLimit)
	if idx < 0 || idx >= lim {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, fmt.Sprintf("ByteBuffer.get(int): index %d out of bounds for limit %d", idx, lim))
	}
	s, err := byteBufferBackingSlice(obj)
	if err != nil {
		return err
	}
	off := bufGetIntField(obj, bufFieldOffset)
	return int64(int8(s[off+idx]))
}

func byteBufferPutIndex(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.put(int, byte)")
	if err != nil {
		return err
	}
	if bufGetBoolField(obj, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "ByteBuffer.put(int, byte): read-only buffer")
	}
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.put(int, byte): missing arguments")
	}
	idx, ok1 := ghelpers.GetInt64Val(params[1])
	v, ok2 := ghelpers.GetInt64Val(params[2])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.put(int, byte): invalid arguments")
	}
	idx = int64(int32(idx))
	lim := bufGetIntField(obj, bufFieldLimit)
	if idx < 0 || idx >= lim {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, fmt.Sprintf("ByteBuffer.put(int, byte): index %d out of bounds for limit %d", idx, lim))
	}
	s, err := byteBufferBackingSlice(obj)
	if err != nil {
		return err
	}
	off := bufGetIntField(obj, bufFieldOffset)
	s[off+idx] = types.JavaByte(int8(v))
	return obj
}

// --- Bulk byte[] get/put ---

func byteBufferGetArray(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ByteBuffer.get(byte[]): missing array")
	}
	dst, _, err := extractJavaByteSlice(params[1], "ByteBuffer.get(byte[])")
	if err != nil {
		return err
	}
	return byteBufferGetArrayRange([]any{params[0], params[1], int64(0), int64(len(dst))})
}

func byteBufferGetArrayRange(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.get(byte[], int, int)")
	if err != nil {
		return err
	}
	if len(params) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.get(byte[], int, int): missing arguments")
	}
	dst, _, err := extractJavaByteSlice(params[1], "ByteBuffer.get(byte[], int, int)")
	if err != nil {
		return err
	}
	dstOff, ok1 := ghelpers.GetInt64Val(params[2])
	length, ok2 := ghelpers.GetInt64Val(params[3])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.get(byte[], int, int): invalid offset or length")
	}
	dstOff = int64(int32(dstOff))
	length = int64(int32(length))
	if bErr := checkArrayBounds(dstOff, length, int64(len(dst)), "ByteBuffer.get"); bErr != nil {
		return bErr
	}
	pos := bufGetIntField(obj, bufFieldPosition)
	lim := bufGetIntField(obj, bufFieldLimit)
	if length > lim-pos {
		return ghelpers.GetGErrBlk(excNames.BufferUnderflowException, "ByteBuffer.get: buffer underflow")
	}
	s, err := byteBufferBackingSlice(obj)
	if err != nil {
		return err
	}
	off := bufGetIntField(obj, bufFieldOffset)
	copy(dst[dstOff:dstOff+length], s[off+pos:off+pos+length])
	bufSetIntField(obj, bufFieldPosition, pos+length)
	return obj
}

func byteBufferGetIndexArray(params []any) any {
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.get(int, byte[]): missing arguments")
	}
	dst, _, err := extractJavaByteSlice(params[2], "ByteBuffer.get(int, byte[])")
	if err != nil {
		return err
	}
	return byteBufferGetIndexArrayRange([]any{params[0], params[1], params[2], int64(0), int64(len(dst))})
}

func byteBufferGetIndexArrayRange(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.get(int, byte[], int, int)")
	if err != nil {
		return err
	}
	if len(params) < 5 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.get(int, byte[], int, int): missing arguments")
	}
	index, ok0 := ghelpers.GetInt64Val(params[1])
	dst, _, err := extractJavaByteSlice(params[2], "ByteBuffer.get(int, byte[], int, int)")
	if err != nil {
		return err
	}
	dstOff, ok1 := ghelpers.GetInt64Val(params[3])
	length, ok2 := ghelpers.GetInt64Val(params[4])
	if !ok0 || !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.get: invalid arguments")
	}
	index = int64(int32(index))
	dstOff = int64(int32(dstOff))
	length = int64(int32(length))
	lim := bufGetIntField(obj, bufFieldLimit)
	if bErr := checkSliceBounds(index, length, lim, "ByteBuffer.get"); bErr != nil {
		return bErr
	}
	if bErr := checkArrayBounds(dstOff, length, int64(len(dst)), "ByteBuffer.get"); bErr != nil {
		return bErr
	}
	s, err := byteBufferBackingSlice(obj)
	if err != nil {
		return err
	}
	off := bufGetIntField(obj, bufFieldOffset)
	copy(dst[dstOff:dstOff+length], s[off+index:off+index+length])
	return obj
}

func byteBufferPutArray(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ByteBuffer.put(byte[]): missing array")
	}
	src, _, err := extractJavaByteSlice(params[1], "ByteBuffer.put(byte[])")
	if err != nil {
		return err
	}
	return byteBufferPutArrayRange([]any{params[0], params[1], int64(0), int64(len(src))})
}

func byteBufferPutArrayRange(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.put(byte[], int, int)")
	if err != nil {
		return err
	}
	if bufGetBoolField(obj, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "ByteBuffer.put: read-only buffer")
	}
	if len(params) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.put(byte[], int, int): missing arguments")
	}
	src, _, err := extractJavaByteSlice(params[1], "ByteBuffer.put(byte[], int, int)")
	if err != nil {
		return err
	}
	srcOff, ok1 := ghelpers.GetInt64Val(params[2])
	length, ok2 := ghelpers.GetInt64Val(params[3])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.put(byte[], int, int): invalid offset or length")
	}
	srcOff = int64(int32(srcOff))
	length = int64(int32(length))
	if bErr := checkArrayBounds(srcOff, length, int64(len(src)), "ByteBuffer.put"); bErr != nil {
		return bErr
	}
	pos := bufGetIntField(obj, bufFieldPosition)
	lim := bufGetIntField(obj, bufFieldLimit)
	if length > lim-pos {
		return ghelpers.GetGErrBlk(excNames.BufferOverflowException, "ByteBuffer.put: buffer overflow")
	}
	s, err := byteBufferBackingSlice(obj)
	if err != nil {
		return err
	}
	off := bufGetIntField(obj, bufFieldOffset)
	copy(s[off+pos:off+pos+length], src[srcOff:srcOff+length])
	bufSetIntField(obj, bufFieldPosition, pos+length)
	return obj
}

func byteBufferPutIndexArray(params []any) any {
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.put(int, byte[]): missing arguments")
	}
	src, _, err := extractJavaByteSlice(params[2], "ByteBuffer.put(int, byte[])")
	if err != nil {
		return err
	}
	return byteBufferPutIndexArrayRange([]any{params[0], params[1], params[2], int64(0), int64(len(src))})
}

func byteBufferPutIndexArrayRange(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.put(int, byte[], int, int)")
	if err != nil {
		return err
	}
	if bufGetBoolField(obj, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "ByteBuffer.put: read-only buffer")
	}
	if len(params) < 5 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.put(int, byte[], int, int): missing arguments")
	}
	index, ok0 := ghelpers.GetInt64Val(params[1])
	src, _, err := extractJavaByteSlice(params[2], "ByteBuffer.put(int, byte[], int, int)")
	if err != nil {
		return err
	}
	srcOff, ok1 := ghelpers.GetInt64Val(params[3])
	length, ok2 := ghelpers.GetInt64Val(params[4])
	if !ok0 || !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.put: invalid arguments")
	}
	index = int64(int32(index))
	srcOff = int64(int32(srcOff))
	length = int64(int32(length))
	lim := bufGetIntField(obj, bufFieldLimit)
	if bErr := checkSliceBounds(index, length, lim, "ByteBuffer.put"); bErr != nil {
		return bErr
	}
	if bErr := checkArrayBounds(srcOff, length, int64(len(src)), "ByteBuffer.put"); bErr != nil {
		return bErr
	}
	s, err := byteBufferBackingSlice(obj)
	if err != nil {
		return err
	}
	off := bufGetIntField(obj, bufFieldOffset)
	copy(s[off+index:off+index+length], src[srcOff:srcOff+length])
	return obj
}

// --- Bulk ByteBuffer put ---

func byteBufferPutBuffer(params []any) any {
	dst, err := getBufObj(params, "ByteBuffer.put(ByteBuffer)")
	if err != nil {
		return err
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ByteBuffer.put(ByteBuffer): source buffer is null")
	}
	src, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.put(ByteBuffer): invalid source buffer")
	}
	if src == dst {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.put(ByteBuffer): source buffer is this buffer")
	}
	if bufGetBoolField(dst, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "ByteBuffer.put(ByteBuffer): read-only buffer")
	}
	srcPos := bufGetIntField(src, bufFieldPosition)
	srcLim := bufGetIntField(src, bufFieldLimit)
	n := srcLim - srcPos
	dstPos := bufGetIntField(dst, bufFieldPosition)
	dstLim := bufGetIntField(dst, bufFieldLimit)
	if n > dstLim-dstPos {
		return ghelpers.GetGErrBlk(excNames.BufferOverflowException, "ByteBuffer.put(ByteBuffer): buffer overflow")
	}
	if n > 0 {
		srcSlice, err := byteBufferBackingSlice(src)
		if err != nil {
			return err
		}
		dstSlice, err := byteBufferBackingSlice(dst)
		if err != nil {
			return err
		}
		srcOff := bufGetIntField(src, bufFieldOffset)
		dstOff := bufGetIntField(dst, bufFieldOffset)
		copy(dstSlice[dstOff+dstPos:dstOff+dstPos+n], srcSlice[srcOff+srcPos:srcOff+srcPos+n])
		bufSetIntField(src, bufFieldPosition, srcPos+n)
		bufSetIntField(dst, bufFieldPosition, dstPos+n)
	}
	return dst
}

func byteBufferPutIndexBufferRange(params []any) any {
	dst, err := getBufObj(params, "ByteBuffer.put(int, ByteBuffer, int, int)")
	if err != nil {
		return err
	}
	if bufGetBoolField(dst, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "ByteBuffer.put: read-only buffer")
	}
	if len(params) < 5 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.put(int, ByteBuffer, int, int): missing arguments")
	}
	index, ok0 := ghelpers.GetInt64Val(params[1])
	if params[2] == nil || object.IsNull(params[2]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ByteBuffer.put: source buffer is null")
	}
	src, okSrc := params[2].(*object.Object)
	srcOffArg, ok1 := ghelpers.GetInt64Val(params[3])
	length, ok2 := ghelpers.GetInt64Val(params[4])
	if !ok0 || !okSrc || !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.put: invalid arguments")
	}
	index = int64(int32(index))
	srcOffArg = int64(int32(srcOffArg))
	length = int64(int32(length))
	if bErr := checkSliceBounds(index, length, bufGetIntField(dst, bufFieldLimit), "ByteBuffer.put"); bErr != nil {
		return bErr
	}
	if bErr := checkSliceBounds(srcOffArg, length, bufGetIntField(src, bufFieldLimit), "ByteBuffer.put"); bErr != nil {
		return bErr
	}
	if length > 0 {
		srcSlice, err := byteBufferBackingSlice(src)
		if err != nil {
			return err
		}
		dstSlice, err := byteBufferBackingSlice(dst)
		if err != nil {
			return err
		}
		srcBase := bufGetIntField(src, bufFieldOffset) + srcOffArg
		dstBase := bufGetIntField(dst, bufFieldOffset) + index
		// Go's copy handles overlapping slices safely.
		copy(dstSlice[dstBase:dstBase+length], srcSlice[srcBase:srcBase+length])
	}
	return dst
}

// --- Primitive multi-byte getters/putters ---

func byteBufferReadBytesRel(obj *object.Object, n int64, fn string) ([]byte, *ghelpers.GErrBlk) {
	pos := bufGetIntField(obj, bufFieldPosition)
	lim := bufGetIntField(obj, bufFieldLimit)
	if lim-pos < n {
		return nil, ghelpers.GetGErrBlk(excNames.BufferUnderflowException, fn+": buffer underflow")
	}
	s, err := byteBufferBackingSlice(obj)
	if err != nil {
		return nil, err
	}
	off := bufGetIntField(obj, bufFieldOffset)
	raw := make([]byte, n)
	for i := int64(0); i < n; i++ {
		raw[i] = byte(s[off+pos+i])
	}
	bufSetIntField(obj, bufFieldPosition, pos+n)
	return raw, nil
}

func byteBufferReadBytesAbs(obj *object.Object, idx, n int64, fn string) ([]byte, *ghelpers.GErrBlk) {
	lim := bufGetIntField(obj, bufFieldLimit)
	if idx < 0 || idx > lim-n {
		return nil, ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, fmt.Sprintf("%s: index %d out of bounds for limit %d", fn, idx, lim))
	}
	s, err := byteBufferBackingSlice(obj)
	if err != nil {
		return nil, err
	}
	off := bufGetIntField(obj, bufFieldOffset)
	raw := make([]byte, n)
	for i := int64(0); i < n; i++ {
		raw[i] = byte(s[off+idx+i])
	}
	return raw, nil
}

func byteBufferWriteBytesRel(obj *object.Object, raw []byte, fn string) *ghelpers.GErrBlk {
	if bufGetBoolField(obj, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, fn+": read-only buffer")
	}
	n := int64(len(raw))
	pos := bufGetIntField(obj, bufFieldPosition)
	lim := bufGetIntField(obj, bufFieldLimit)
	if lim-pos < n {
		return ghelpers.GetGErrBlk(excNames.BufferOverflowException, fn+": buffer overflow")
	}
	s, err := byteBufferBackingSlice(obj)
	if err != nil {
		return err
	}
	off := bufGetIntField(obj, bufFieldOffset)
	for i := int64(0); i < n; i++ {
		s[off+pos+i] = types.JavaByte(raw[i])
	}
	bufSetIntField(obj, bufFieldPosition, pos+n)
	return nil
}

func byteBufferWriteBytesAbs(obj *object.Object, idx int64, raw []byte, fn string) *ghelpers.GErrBlk {
	if bufGetBoolField(obj, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, fn+": read-only buffer")
	}
	n := int64(len(raw))
	lim := bufGetIntField(obj, bufFieldLimit)
	if idx < 0 || idx > lim-n {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, fmt.Sprintf("%s: index %d out of bounds for limit %d", fn, idx, lim))
	}
	s, err := byteBufferBackingSlice(obj)
	if err != nil {
		return err
	}
	off := bufGetIntField(obj, bufFieldOffset)
	for i := int64(0); i < n; i++ {
		s[off+idx+i] = types.JavaByte(raw[i])
	}
	return nil
}

func byteBufferGetChar(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.getChar")
	if err != nil {
		return err
	}
	raw, err := byteBufferReadBytesRel(obj, 2, "ByteBuffer.getChar")
	if err != nil {
		return err
	}
	return int64(byteBufferBinaryOrder(obj).Uint16(raw))
}

func byteBufferPutChar(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.putChar(char)")
	if err != nil {
		return err
	}
	v, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.putChar: invalid char")
	}
	var raw [2]byte
	byteBufferBinaryOrder(obj).PutUint16(raw[:], uint16(v))
	if err := byteBufferWriteBytesRel(obj, raw[:], "ByteBuffer.putChar"); err != nil {
		return err
	}
	return obj
}

func byteBufferGetCharIndex(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.getChar(int)")
	if err != nil {
		return err
	}
	idx, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.getChar(int): invalid index")
	}
	raw, err := byteBufferReadBytesAbs(obj, int64(int32(idx)), 2, "ByteBuffer.getChar(int)")
	if err != nil {
		return err
	}
	return int64(byteBufferBinaryOrder(obj).Uint16(raw))
}

func byteBufferPutCharIndex(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.putChar(int, char)")
	if err != nil {
		return err
	}
	idx, ok1 := ghelpers.GetInt64Val(params[1])
	v, ok2 := ghelpers.GetInt64Val(params[2])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.putChar(int, char): invalid arguments")
	}
	var raw [2]byte
	byteBufferBinaryOrder(obj).PutUint16(raw[:], uint16(v))
	if err := byteBufferWriteBytesAbs(obj, int64(int32(idx)), raw[:], "ByteBuffer.putChar(int, char)"); err != nil {
		return err
	}
	return obj
}

func byteBufferGetShort(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.getShort")
	if err != nil {
		return err
	}
	raw, err := byteBufferReadBytesRel(obj, 2, "ByteBuffer.getShort")
	if err != nil {
		return err
	}
	return int64(int16(byteBufferBinaryOrder(obj).Uint16(raw)))
}

func byteBufferPutShort(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.putShort(short)")
	if err != nil {
		return err
	}
	v, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.putShort: invalid short")
	}
	var raw [2]byte
	byteBufferBinaryOrder(obj).PutUint16(raw[:], uint16(int16(v)))
	if err := byteBufferWriteBytesRel(obj, raw[:], "ByteBuffer.putShort"); err != nil {
		return err
	}
	return obj
}

func byteBufferGetShortIndex(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.getShort(int)")
	if err != nil {
		return err
	}
	idx, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.getShort(int): invalid index")
	}
	raw, err := byteBufferReadBytesAbs(obj, int64(int32(idx)), 2, "ByteBuffer.getShort(int)")
	if err != nil {
		return err
	}
	return int64(int16(byteBufferBinaryOrder(obj).Uint16(raw)))
}

func byteBufferPutShortIndex(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.putShort(int, short)")
	if err != nil {
		return err
	}
	idx, ok1 := ghelpers.GetInt64Val(params[1])
	v, ok2 := ghelpers.GetInt64Val(params[2])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.putShort(int, short): invalid arguments")
	}
	var raw [2]byte
	byteBufferBinaryOrder(obj).PutUint16(raw[:], uint16(int16(v)))
	if err := byteBufferWriteBytesAbs(obj, int64(int32(idx)), raw[:], "ByteBuffer.putShort(int, short)"); err != nil {
		return err
	}
	return obj
}

func byteBufferGetInt(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.getInt")
	if err != nil {
		return err
	}
	raw, err := byteBufferReadBytesRel(obj, 4, "ByteBuffer.getInt")
	if err != nil {
		return err
	}
	return int64(int32(byteBufferBinaryOrder(obj).Uint32(raw)))
}

func byteBufferPutInt(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.putInt(int)")
	if err != nil {
		return err
	}
	v, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.putInt: invalid int")
	}
	var raw [4]byte
	byteBufferBinaryOrder(obj).PutUint32(raw[:], uint32(int32(v)))
	if err := byteBufferWriteBytesRel(obj, raw[:], "ByteBuffer.putInt"); err != nil {
		return err
	}
	return obj
}

func byteBufferGetIntIndex(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.getInt(int)")
	if err != nil {
		return err
	}
	idx, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.getInt(int): invalid index")
	}
	raw, err := byteBufferReadBytesAbs(obj, int64(int32(idx)), 4, "ByteBuffer.getInt(int)")
	if err != nil {
		return err
	}
	return int64(int32(byteBufferBinaryOrder(obj).Uint32(raw)))
}

func byteBufferPutIntIndex(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.putInt(int, int)")
	if err != nil {
		return err
	}
	idx, ok1 := ghelpers.GetInt64Val(params[1])
	v, ok2 := ghelpers.GetInt64Val(params[2])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.putInt(int, int): invalid arguments")
	}
	var raw [4]byte
	byteBufferBinaryOrder(obj).PutUint32(raw[:], uint32(int32(v)))
	if err := byteBufferWriteBytesAbs(obj, int64(int32(idx)), raw[:], "ByteBuffer.putInt(int, int)"); err != nil {
		return err
	}
	return obj
}

func byteBufferGetLong(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.getLong")
	if err != nil {
		return err
	}
	raw, err := byteBufferReadBytesRel(obj, 8, "ByteBuffer.getLong")
	if err != nil {
		return err
	}
	return int64(byteBufferBinaryOrder(obj).Uint64(raw))
}

func byteBufferPutLong(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.putLong(long)")
	if err != nil {
		return err
	}
	v, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.putLong: invalid long")
	}
	var raw [8]byte
	byteBufferBinaryOrder(obj).PutUint64(raw[:], uint64(v))
	if err := byteBufferWriteBytesRel(obj, raw[:], "ByteBuffer.putLong"); err != nil {
		return err
	}
	return obj
}

func byteBufferGetLongIndex(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.getLong(int)")
	if err != nil {
		return err
	}
	idx, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.getLong(int): invalid index")
	}
	raw, err := byteBufferReadBytesAbs(obj, int64(int32(idx)), 8, "ByteBuffer.getLong(int)")
	if err != nil {
		return err
	}
	return int64(byteBufferBinaryOrder(obj).Uint64(raw))
}

func byteBufferPutLongIndex(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.putLong(int, long)")
	if err != nil {
		return err
	}
	idx, ok1 := ghelpers.GetInt64Val(params[1])
	v, ok2 := ghelpers.GetInt64Val(params[2])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.putLong(int, long): invalid arguments")
	}
	var raw [8]byte
	byteBufferBinaryOrder(obj).PutUint64(raw[:], uint64(v))
	if err := byteBufferWriteBytesAbs(obj, int64(int32(idx)), raw[:], "ByteBuffer.putLong(int, long)"); err != nil {
		return err
	}
	return obj
}

func byteBufferGetFloat(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.getFloat")
	if err != nil {
		return err
	}
	raw, err := byteBufferReadBytesRel(obj, 4, "ByteBuffer.getFloat")
	if err != nil {
		return err
	}
	return float64(math.Float32frombits(byteBufferBinaryOrder(obj).Uint32(raw)))
}

func byteBufferPutFloat(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.putFloat(float)")
	if err != nil {
		return err
	}
	v, ok := extractFloat64Arg(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.putFloat: invalid float")
	}
	var raw [4]byte
	byteBufferBinaryOrder(obj).PutUint32(raw[:], math.Float32bits(float32(v)))
	if err := byteBufferWriteBytesRel(obj, raw[:], "ByteBuffer.putFloat"); err != nil {
		return err
	}
	return obj
}

func byteBufferGetFloatIndex(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.getFloat(int)")
	if err != nil {
		return err
	}
	idx, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.getFloat(int): invalid index")
	}
	raw, err := byteBufferReadBytesAbs(obj, int64(int32(idx)), 4, "ByteBuffer.getFloat(int)")
	if err != nil {
		return err
	}
	return float64(math.Float32frombits(byteBufferBinaryOrder(obj).Uint32(raw)))
}

func byteBufferPutFloatIndex(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.putFloat(int, float)")
	if err != nil {
		return err
	}
	idx, ok1 := ghelpers.GetInt64Val(params[1])
	v, ok2 := extractFloat64Arg(params[2])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.putFloat(int, float): invalid arguments")
	}
	var raw [4]byte
	byteBufferBinaryOrder(obj).PutUint32(raw[:], math.Float32bits(float32(v)))
	if err := byteBufferWriteBytesAbs(obj, int64(int32(idx)), raw[:], "ByteBuffer.putFloat(int, float)"); err != nil {
		return err
	}
	return obj
}

func byteBufferGetDouble(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.getDouble")
	if err != nil {
		return err
	}
	raw, err := byteBufferReadBytesRel(obj, 8, "ByteBuffer.getDouble")
	if err != nil {
		return err
	}
	return math.Float64frombits(byteBufferBinaryOrder(obj).Uint64(raw))
}

func byteBufferPutDouble(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.putDouble(double)")
	if err != nil {
		return err
	}
	v, ok := extractFloat64Arg(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.putDouble: invalid double")
	}
	var raw [8]byte
	byteBufferBinaryOrder(obj).PutUint64(raw[:], math.Float64bits(v))
	if err := byteBufferWriteBytesRel(obj, raw[:], "ByteBuffer.putDouble"); err != nil {
		return err
	}
	return obj
}

func byteBufferGetDoubleIndex(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.getDouble(int)")
	if err != nil {
		return err
	}
	idx, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.getDouble(int): invalid index")
	}
	raw, err := byteBufferReadBytesAbs(obj, int64(int32(idx)), 8, "ByteBuffer.getDouble(int)")
	if err != nil {
		return err
	}
	return math.Float64frombits(byteBufferBinaryOrder(obj).Uint64(raw))
}

func byteBufferPutDoubleIndex(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.putDouble(int, double)")
	if err != nil {
		return err
	}
	idx, ok1 := ghelpers.GetInt64Val(params[1])
	v, ok2 := extractFloat64Arg(params[2])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteBuffer.putDouble(int, double): invalid arguments")
	}
	var raw [8]byte
	byteBufferBinaryOrder(obj).PutUint64(raw[:], math.Float64bits(v))
	if err := byteBufferWriteBytesAbs(obj, int64(int32(idx)), raw[:], "ByteBuffer.putDouble(int, double)"); err != nil {
		return err
	}
	return obj
}

// --- View buffer: asCharBuffer ---

func byteBufferAsCharBuffer(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.asCharBuffer")
	if err != nil {
		return err
	}
	s, err := byteBufferBackingSlice(obj)
	if err != nil {
		return err
	}
	pos := bufGetIntField(obj, bufFieldPosition)
	lim := bufGetIntField(obj, bufFieldLimit)
	off := bufGetIntField(obj, bufFieldOffset)
	charCap := (lim - pos) / 2
	if charCap < 0 {
		charCap = 0
	}
	return makeByteViewCharBuffer(
		s,
		off+pos,
		-1, 0, charCap, charCap,
		bufGetBoolField(obj, bufFieldIsReadOnly),
		bufGetBoolField(obj, bufFieldIsDirect),
		bufGetBoolField(obj, bufFieldBigEndian),
	)
}

// --- Object / Comparable / mismatch ---

func byteBufferToString(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.toString")
	if err != nil {
		return err
	}
	prefix := "java.nio.HeapByteBuffer"
	if bufGetBoolField(obj, bufFieldIsDirect) {
		prefix = "java.nio.DirectByteBuffer"
	}
	if bufGetBoolField(obj, bufFieldIsReadOnly) {
		prefix += "R"
	}
	str := fmt.Sprintf("%s[pos=%d lim=%d cap=%d]",
		prefix,
		bufGetIntField(obj, bufFieldPosition),
		bufGetIntField(obj, bufFieldLimit),
		bufGetIntField(obj, bufFieldCapacity),
	)
	return object.StringObjectFromGoString(str)
}

func byteBufferHashCode(params []any) any {
	obj, err := getBufObj(params, "ByteBuffer.hashCode")
	if err != nil {
		return err
	}
	s, err := byteBufferBackingSlice(obj)
	if err != nil {
		return err
	}
	pos := bufGetIntField(obj, bufFieldPosition)
	lim := bufGetIntField(obj, bufFieldLimit)
	off := bufGetIntField(obj, bufFieldOffset)
	var h int32 = 1
	for i := lim - 1; i >= pos; i-- {
		h = 31*h + int32(int8(s[off+i]))
	}
	return int64(h)
}

func byteBufferEquals(params []any) any {
	self, err := getBufObj(params, "ByteBuffer.equals")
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
	if object.GoStringFromStringPoolIndex(other.KlassName) != byteBufferClassName {
		return types.JavaBoolFalse
	}
	s1, err := byteBufferBackingSlice(self)
	if err != nil {
		return types.JavaBoolFalse
	}
	s2, err := byteBufferBackingSlice(other)
	if err != nil {
		return types.JavaBoolFalse
	}
	p1, l1, o1 := bufGetIntField(self, bufFieldPosition), bufGetIntField(self, bufFieldLimit), bufGetIntField(self, bufFieldOffset)
	p2, l2, o2 := bufGetIntField(other, bufFieldPosition), bufGetIntField(other, bufFieldLimit), bufGetIntField(other, bufFieldOffset)
	n1, n2 := l1-p1, l2-p2
	if n1 != n2 {
		return types.JavaBoolFalse
	}
	for i := int64(0); i < n1; i++ {
		if s1[o1+p1+i] != s2[o2+p2+i] {
			return types.JavaBoolFalse
		}
	}
	return types.JavaBoolTrue
}

func byteBufferCompareTo(params []any) any {
	self, err := getBufObj(params, "ByteBuffer.compareTo")
	if err != nil {
		return err
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ByteBuffer.compareTo: null argument")
	}
	other, ok := params[1].(*object.Object)
	if !ok || object.GoStringFromStringPoolIndex(other.KlassName) != byteBufferClassName {
		return ghelpers.GetGErrBlk(excNames.ClassCastException, "ByteBuffer.compareTo: argument is not a ByteBuffer")
	}
	s1, err := byteBufferBackingSlice(self)
	if err != nil {
		return err
	}
	s2, err := byteBufferBackingSlice(other)
	if err != nil {
		return err
	}
	p1, l1, o1 := bufGetIntField(self, bufFieldPosition), bufGetIntField(self, bufFieldLimit), bufGetIntField(self, bufFieldOffset)
	p2, l2, o2 := bufGetIntField(other, bufFieldPosition), bufGetIntField(other, bufFieldLimit), bufGetIntField(other, bufFieldOffset)
	n1, n2 := l1-p1, l2-p2
	minLen := n1
	if n2 < minLen {
		minLen = n2
	}
	for i := int64(0); i < minLen; i++ {
		b1 := int8(s1[o1+p1+i])
		b2 := int8(s2[o2+p2+i])
		if b1 != b2 {
			return int64(b1) - int64(b2)
		}
	}
	return n1 - n2
}

func byteBufferMismatch(params []any) any {
	self, err := getBufObj(params, "ByteBuffer.mismatch")
	if err != nil {
		return err
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ByteBuffer.mismatch: null argument")
	}
	other, ok := params[1].(*object.Object)
	if !ok || object.GoStringFromStringPoolIndex(other.KlassName) != byteBufferClassName {
		return ghelpers.GetGErrBlk(excNames.ClassCastException, "ByteBuffer.mismatch: argument is not a ByteBuffer")
	}
	s1, err := byteBufferBackingSlice(self)
	if err != nil {
		return err
	}
	s2, err := byteBufferBackingSlice(other)
	if err != nil {
		return err
	}
	p1, l1, o1 := bufGetIntField(self, bufFieldPosition), bufGetIntField(self, bufFieldLimit), bufGetIntField(self, bufFieldOffset)
	p2, l2, o2 := bufGetIntField(other, bufFieldPosition), bufGetIntField(other, bufFieldLimit), bufGetIntField(other, bufFieldOffset)
	n1, n2 := l1-p1, l2-p2
	minLen := n1
	if n2 < minLen {
		minLen = n2
	}
	for i := int64(0); i < minLen; i++ {
		if s1[o1+p1+i] != s2[o2+p2+i] {
			return i
		}
	}
	if n1 != n2 {
		return minLen
	}
	return int64(-1)
}
