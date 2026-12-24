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
	"jacobin/src/statics"
	"jacobin/src/types"
	"testing"
)

func TestByteOrderBasics(t *testing.T) {
	globals.InitGlobals("test")
	byteOrderInited = false
	byteOrderClinit(nil)

	be := statics.GetStaticValue(byteOrderClassName, "BIG_ENDIAN").(*object.Object)
	le := statics.GetStaticValue(byteOrderClassName, "LITTLE_ENDIAN").(*object.Object)
	if be == nil || le == nil || be == le {
		t.Fatalf("BIG_ENDIAN and LITTLE_ENDIAN should be distinct non-nil singletons")
	}
	if got := object.GoStringFromStringObject(byteOrderToString([]any{be}).(*object.Object)); got != "BIG_ENDIAN" {
		t.Fatalf("expected BIG_ENDIAN, got %q", got)
	}
	if got := object.GoStringFromStringObject(byteOrderToString([]any{le}).(*object.Object)); got != "LITTLE_ENDIAN" {
		t.Fatalf("expected LITTLE_ENDIAN, got %q", got)
	}
	nat := byteOrderNativeOrder(nil).(*object.Object)
	if nat != be && nat != le {
		t.Fatalf("nativeOrder() returned unexpected object")
	}
	if byteOrderEquals([]any{be, be}) != types.JavaBoolTrue || byteOrderEquals([]any{be, le}) != types.JavaBoolFalse {
		t.Fatalf("ByteOrder.equals mismatch")
	}
}

func TestBufferLifecycleAndBounds(t *testing.T) {
	globals.InitGlobals("test")
	bb := byteBufferAllocate([]any{int64(10)}).(*object.Object)

	if bufferCapacity([]any{bb}).(int64) != 10 {
		t.Fatalf("expected capacity 10")
	}
	if bufferPosition([]any{bb}).(int64) != 0 || bufferLimit([]any{bb}).(int64) != 10 {
		t.Fatalf("expected pos=0, lim=10")
	}
	if bufferRemaining([]any{bb}).(int64) != 10 || bufferHasRemaining([]any{bb}) != types.JavaBoolTrue {
		t.Fatalf("expected remaining 10")
	}

	// Reset without mark -> InvalidMarkException
	if errBlk, ok := bufferReset([]any{bb}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.InvalidMarkException {
		t.Fatalf("expected InvalidMarkException, got %#v", errBlk)
	}

	// Position, mark, advance, reset
	bufferSetPosition([]any{bb, int64(3)})
	bufferMark([]any{bb})
	bufferSetPosition([]any{bb, int64(7)})
	bufferReset([]any{bb})
	if bufferPosition([]any{bb}).(int64) != 3 {
		t.Fatalf("expected pos=3 after reset, got %d", bufferPosition([]any{bb}).(int64))
	}

	// Setting position < mark discards mark
	bufferSetPosition([]any{bb, int64(2)})
	if errBlk, ok := bufferReset([]any{bb}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.InvalidMarkException {
		t.Fatalf("expected InvalidMarkException after mark discarded, got %#v", errBlk)
	}

	// Invalid position / limit -> IllegalArgumentException
	if errBlk, ok := bufferSetPosition([]any{bb, int64(-1)}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for negative position")
	}
	if errBlk, ok := bufferSetPosition([]any{bb, int64(11)}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for position > limit")
	}
	if errBlk, ok := bufferSetLimit([]any{bb, int64(11)}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for limit > capacity")
	}

	// Flip, rewind, clear
	bufferSetPosition([]any{bb, int64(6)})
	bufferFlip([]any{bb})
	if bufferPosition([]any{bb}).(int64) != 0 || bufferLimit([]any{bb}).(int64) != 6 {
		t.Fatalf("expected pos=0, lim=6 after flip")
	}
	bufferSetPosition([]any{bb, int64(4)})
	bufferRewind([]any{bb})
	if bufferPosition([]any{bb}).(int64) != 0 || bufferLimit([]any{bb}).(int64) != 6 {
		t.Fatalf("expected pos=0, lim=6 after rewind")
	}
	bufferClear([]any{bb})
	if bufferPosition([]any{bb}).(int64) != 0 || bufferLimit([]any{bb}).(int64) != 10 {
		t.Fatalf("expected pos=0, lim=10 after clear")
	}

	// Limit smaller than position clamps position
	bufferSetPosition([]any{bb, int64(8)})
	bufferSetLimit([]any{bb, int64(5)})
	if bufferPosition([]any{bb}).(int64) != 5 {
		t.Fatalf("expected position clamped to 5, got %d", bufferPosition([]any{bb}).(int64))
	}
}
