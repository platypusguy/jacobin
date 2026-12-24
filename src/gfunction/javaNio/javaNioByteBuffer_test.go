/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaNio

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"math"
	"testing"
)

func TestByteBufferPrimitivesAndOrder(t *testing.T) {
	globals.InitGlobals("test")
	byteOrderInited = false
	byteOrderClinit(nil)

	bb := byteBufferAllocate([]any{int64(64)}).(*object.Object)
	if bufferHasArray([]any{bb}) != types.JavaBoolTrue || bufferIsDirect([]any{bb}) != types.JavaBoolFalse {
		t.Fatalf("allocated heap buffer flags mismatch")
	}
	if byteBufferGetOrder([]any{bb}) != getBigEndianOrder() {
		t.Fatalf("default ByteBuffer order must be BIG_ENDIAN")
	}

	// Put big-endian values
	byteBufferPut([]any{bb, int64(-42)})
	byteBufferPutChar([]any{bb, int64(0x1234)})
	byteBufferPutShort([]any{bb, int64(-12345)})
	byteBufferPutInt([]any{bb, int64(0x12345678)})
	byteBufferPutLong([]any{bb, int64(0x0102030405060708)})
	byteBufferPutFloat([]any{bb, float64(3.25)})
	byteBufferPutDouble([]any{bb, float64(-1234.5678)})

	bufferFlip([]any{bb})
	if got := byteBufferGet([]any{bb}).(int64); got != -42 {
		t.Fatalf("get() = %d, want -42", got)
	}
	if got := byteBufferGetChar([]any{bb}).(int64); got != 0x1234 {
		t.Fatalf("getChar() = 0x%x, want 0x1234", got)
	}
	if got := byteBufferGetShort([]any{bb}).(int64); got != -12345 {
		t.Fatalf("getShort() = %d, want -12345", got)
	}
	if got := byteBufferGetInt([]any{bb}).(int64); got != 0x12345678 {
		t.Fatalf("getInt() = 0x%x, want 0x12345678", got)
	}
	if got := byteBufferGetLong([]any{bb}).(int64); got != 0x0102030405060708 {
		t.Fatalf("getLong() = 0x%x", got)
	}
	if got := byteBufferGetFloat([]any{bb}).(float64); math.Abs(got-3.25) > 1e-6 {
		t.Fatalf("getFloat() = %v, want 3.25", got)
	}
	if got := byteBufferGetDouble([]any{bb}).(float64); math.Abs(got-(-1234.5678)) > 1e-9 {
		t.Fatalf("getDouble() = %v, want -1234.5678", got)
	}

	// Little endian check
	bufferClear([]any{bb})
	byteBufferSetOrder([]any{bb, getLittleEndianOrder()})
	byteBufferPutInt([]any{bb, int64(0x11223344)})
	if byteBufferGetIndex([]any{bb, int64(0)}).(int64) != 0x44 ||
		byteBufferGetIndex([]any{bb, int64(3)}).(int64) != 0x11 {
		t.Fatalf("little-endian byte order mismatch")
	}
	if got := byteBufferGetIntIndex([]any{bb, int64(0)}).(int64); got != 0x11223344 {
		t.Fatalf("little-endian getInt(0) = 0x%x, want 0x11223344", got)
	}
}

func TestByteBufferWrapSliceDuplicateReadOnlyCompactAndDirect(t *testing.T) {
	globals.InitGlobals("test")
	byteOrderInited = false
	byteOrderClinit(nil)

	arrObj := object.Make1DimArray(object.T_BYTE, 6)
	jba := arrObj.FieldTable["value"].Fvalue.([]types.JavaByte)
	for i := 0; i < 6; i++ {
		jba[i] = types.JavaByte(i + 1)
	}

	// wrap(byte[], 1, 4) -> pos=1, lim=5, cap=6, arrayOffset=0
	bb := byteBufferWrapRange([]any{arrObj, int64(1), int64(4)}).(*object.Object)
	if bufferPosition([]any{bb}).(int64) != 1 || bufferLimit([]any{bb}).(int64) != 5 || bufferCapacity([]any{bb}).(int64) != 6 {
		t.Fatalf("wrap range pos/lim/cap mismatch")
	}
	if bufferArray([]any{bb}) != arrObj || bufferArrayOffset([]any{bb}).(int64) != 0 {
		t.Fatalf("wrap backing array or offset mismatch")
	}

	// slice -> pos=0, lim=4, cap=4, arrayOffset=1; mutations reflect in original array
	sl := byteBufferSlice([]any{bb}).(*object.Object)
	if bufferCapacity([]any{sl}).(int64) != 4 || bufferArrayOffset([]any{sl}).(int64) != 1 {
		t.Fatalf("slice capacity/offset mismatch")
	}
	byteBufferPutIndex([]any{sl, int64(0), int64(99)})
	if jba[1] != 99 {
		t.Fatalf("slice write did not reflect in backing array, got %d", jba[1])
	}

	// asReadOnlyBuffer
	ro := byteBufferAsReadOnlyBuffer([]any{sl}).(*object.Object)
	if bufferIsReadOnly([]any{ro}) != types.JavaBoolTrue || bufferHasArray([]any{ro}) != types.JavaBoolFalse {
		t.Fatalf("read-only buffer flags mismatch")
	}
	if errBlk, ok := byteBufferPut([]any{ro, int64(1)}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.ReadOnlyBufferException {
		t.Fatalf("expected ReadOnlyBufferException on put")
	}
	if errBlk, ok := bufferArray([]any{ro}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.ReadOnlyBufferException {
		t.Fatalf("expected ReadOnlyBufferException on array()")
	}

	// compact
	byteBufferGet([]any{sl}) // consumes index 0 (99)
	byteBufferCompact([]any{sl})
	if bufferPosition([]any{sl}).(int64) != 3 || bufferLimit([]any{sl}).(int64) != 4 {
		t.Fatalf("compact pos/lim mismatch")
	}
	if byteBufferGetIndex([]any{sl, int64(0)}).(int64) != 3 {
		t.Fatalf("compact data mismatch, got %d", byteBufferGetIndex([]any{sl, int64(0)}).(int64))
	}

	// direct buffer
	db := byteBufferAllocateDirect([]any{int64(8)}).(*object.Object)
	if bufferIsDirect([]any{db}) != types.JavaBoolTrue || bufferHasArray([]any{db}) != types.JavaBoolFalse {
		t.Fatalf("direct buffer flags mismatch")
	}
	if errBlk, ok := bufferArray([]any{db}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.UnsupportedOperationException {
		t.Fatalf("expected UnsupportedOperationException on direct buffer array()")
	}
	byteBufferPutInt([]any{db, int64(0xCAFEBABE)})
	bufferFlip([]any{db})
	if got := byteBufferGetInt([]any{db}).(int64); got != int64(int32(-889275714)) {
		t.Fatalf("direct buffer getInt mismatch: got %d", got)
	}
}

func TestByteBufferBulkAsCharBufferAndComparisons(t *testing.T) {
	globals.InitGlobals("test")
	byteOrderInited = false
	byteOrderClinit(nil)

	b1 := makeByteBufferFromGoBytes([]byte{1, 2, 3, 4})
	b2 := makeByteBufferFromGoBytes([]byte{1, 2, 3, 4})
	b3 := makeByteBufferFromGoBytes([]byte{1, 2, 9, 4})

	if byteBufferEquals([]any{b1, b2}) != types.JavaBoolTrue {
		t.Fatalf("expected b1.equals(b2)")
	}
	if byteBufferHashCode([]any{b1}).(int64) != byteBufferHashCode([]any{b2}).(int64) {
		t.Fatalf("equal buffers must have equal hashCodes")
	}
	if byteBufferCompareTo([]any{b1, b3}).(int64) >= 0 {
		t.Fatalf("expected b1 < b3")
	}
	if byteBufferMismatch([]any{b1, b2}).(int64) != -1 {
		t.Fatalf("expected mismatch == -1 for equal buffers")
	}
	if byteBufferMismatch([]any{b1, b3}).(int64) != 2 {
		t.Fatalf("expected mismatch == 2")
	}

	// put(self) -> IllegalArgumentException
	if errBlk, ok := byteBufferPutBuffer([]any{b1, b1}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for put(this)")
	}

	// asCharBuffer shares underlying bytes
	bb := byteBufferAllocate([]any{int64(8)}).(*object.Object)
	cb := byteBufferAsCharBuffer([]any{bb}).(*object.Object)
	if bufferCapacity([]any{cb}).(int64) != 4 || bufferHasArray([]any{cb}) != types.JavaBoolFalse {
		t.Fatalf("asCharBuffer capacity/hasArray mismatch")
	}
	charBufferPutString([]any{cb, object.StringObjectFromGoString("Hi")})
	if byteBufferGetCharIndex([]any{bb, int64(0)}).(int64) != 'H' ||
		byteBufferGetCharIndex([]any{bb, int64(2)}).(int64) != 'i' {
		t.Fatalf("asCharBuffer write did not reflect in backing ByteBuffer")
	}

	// Underflow and overflow errors
	empty := byteBufferAllocate([]any{int64(0)}).(*object.Object)
	if errBlk, ok := byteBufferGet([]any{empty}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.BufferUnderflowException {
		t.Fatalf("expected BufferUnderflowException")
	}
	if errBlk, ok := byteBufferPut([]any{empty, int64(1)}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.BufferOverflowException {
		t.Fatalf("expected BufferOverflowException")
	}
}
