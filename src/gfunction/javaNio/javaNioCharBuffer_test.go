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
	"testing"
)

func TestCharBufferAllocatePutGetCharSequenceAppendable(t *testing.T) {
	globals.InitGlobals("test")
	byteOrderInited = false
	byteOrderClinit(nil)

	cb := charBufferAllocate([]any{int64(20)}).(*object.Object)
	charBufferPutString([]any{cb, object.StringObjectFromGoString("Hello")})
	charBufferAppendCharSeq([]any{cb, object.StringObjectFromGoString(", ")})
	charBufferAppendCharSeqRange([]any{cb, object.StringObjectFromGoString("xxWorldyy"), int64(2), int64(7)})
	charBufferPut([]any{cb, int64('!')})
	bufferFlip([]any{cb})

	if got := object.GoStringFromStringObject(charBufferToString([]any{cb}).(*object.Object)); got != "Hello, World!" {
		t.Fatalf("toString() = %q, want %q", got, "Hello, World!")
	}
	if bufferRemaining([]any{cb}).(int64) != 13 {
		t.Fatalf("length/remaining mismatch")
	}
	if charBufferCharAt([]any{cb, int64(7)}).(int64) != 'W' {
		t.Fatalf("charAt(7) mismatch")
	}

	// subSequence is relative to position
	charBufferGet([]any{cb}) // advance position to 1 ('H' consumed)
	sub := charBufferSubSequence([]any{cb, int64(0), int64(4)}).(*object.Object)
	if got := object.GoStringFromStringObject(charBufferToString([]any{sub}).(*object.Object)); got != "ello" {
		t.Fatalf("subSequence(0,4) = %q, want %q", got, "ello")
	}

	// append(null) appends "null"
	cbNull := charBufferAllocate([]any{int64(10)}).(*object.Object)
	charBufferAppendCharSeq([]any{cbNull, object.Null})
	bufferFlip([]any{cbNull})
	if got := object.GoStringFromStringObject(charBufferToString([]any{cbNull}).(*object.Object)); got != "null" {
		t.Fatalf("append(null) = %q, want \"null\"", got)
	}
}

func TestCharBufferWrapCharSequenceAndRead(t *testing.T) {
	globals.InitGlobals("test")

	wrapped := charBufferWrapCharSeqRange([]any{object.StringObjectFromGoString("abcdef"), int64(1), int64(5)}).(*object.Object)
	if bufferIsReadOnly([]any{wrapped}) != types.JavaBoolTrue || bufferHasArray([]any{wrapped}) != types.JavaBoolFalse {
		t.Fatalf("wrap(CharSequence) must be read-only without backing array")
	}
	if got := object.GoStringFromStringObject(charBufferToString([]any{wrapped}).(*object.Object)); got != "bcde" {
		t.Fatalf("wrap(CharSequence, 1, 5) = %q, want %q", got, "bcde")
	}

	// read(CharBuffer target)
	dst := charBufferAllocate([]any{int64(2)}).(*object.Object)
	n1 := charBufferRead([]any{wrapped, dst}).(int64)
	if n1 != 2 {
		t.Fatalf("expected 2 chars read, got %d", n1)
	}
	bufferFlip([]any{dst})
	if got := object.GoStringFromStringObject(charBufferToString([]any{dst}).(*object.Object)); got != "bc" {
		t.Fatalf("dst = %q, want \"bc\"", got)
	}

	// Drain remaining and check EOF returns -1
	dst2 := charBufferAllocate([]any{int64(10)}).(*object.Object)
	n2 := charBufferRead([]any{wrapped, dst2}).(int64)
	if n2 != 2 {
		t.Fatalf("expected 2 remaining chars read, got %d", n2)
	}
	n3 := charBufferRead([]any{wrapped, dst2}).(int64)
	if n3 != -1 {
		t.Fatalf("expected -1 at EOF, got %d", n3)
	}

	// read into read-only target throws ReadOnlyBufferException
	if errBlk, ok := charBufferRead([]any{dst2, wrapped}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.ReadOnlyBufferException {
		t.Fatalf("expected ReadOnlyBufferException, got %#v", errBlk)
	}
}

func TestCharBufferEqualsCompareToMismatchCompact(t *testing.T) {
	globals.InitGlobals("test")

	c1 := makeCharBufferFromGoString("abc")
	c2 := makeCharBufferFromGoString("abc")
	c3 := makeCharBufferFromGoString("abd")

	if charBufferEquals([]any{c1, c2}) != types.JavaBoolTrue {
		t.Fatalf("expected c1.equals(c2)")
	}
	if charBufferHashCode([]any{c1}).(int64) != charBufferHashCode([]any{c2}).(int64) {
		t.Fatalf("expected equal hashCodes")
	}
	if charBufferCompareTo([]any{c1, c3}).(int64) >= 0 {
		t.Fatalf("expected c1 < c3")
	}
	if charBufferMismatch([]any{c1, c3}).(int64) != 2 {
		t.Fatalf("expected mismatch at index 2")
	}
	if charBufferMismatch([]any{c1, c2}).(int64) != -1 {
		t.Fatalf("expected mismatch -1")
	}

	// compact
	charBufferGet([]any{c1}) // consume 'a'
	charBufferCompact([]any{c1})
	bufferFlip([]any{c1})
	if got := object.GoStringFromStringObject(charBufferToString([]any{c1}).(*object.Object)); got != "bc" {
		t.Fatalf("after compact+flip = %q, want \"bc\"", got)
	}
}
