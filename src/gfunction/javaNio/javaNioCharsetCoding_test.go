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

func TestCodingErrorActionAndCoderResultAndExceptions(t *testing.T) {
	globals.InitGlobals("test")
	codingErrorActionInited = false
	coderResultInited = false
	codingErrorActionClinit(nil)
	coderResultClinit(nil)

	ign := statics.GetStaticValue(codingErrorActionClassName, "IGNORE").(*object.Object)
	rep := statics.GetStaticValue(codingErrorActionClassName, "REPLACE").(*object.Object)
	rpt := statics.GetStaticValue(codingErrorActionClassName, "REPORT").(*object.Object)

	if object.GoStringFromStringObject(codingErrorActionToString([]any{ign}).(*object.Object)) != "IGNORE" ||
		object.GoStringFromStringObject(codingErrorActionToString([]any{rep}).(*object.Object)) != "REPLACE" ||
		object.GoStringFromStringObject(codingErrorActionToString([]any{rpt}).(*object.Object)) != "REPORT" {
		t.Fatalf("CodingErrorAction.toString mismatch")
	}

	// CoderResult singletons & factories
	uf := statics.GetStaticValue(coderResultClassName, "UNDERFLOW").(*object.Object)
	of := statics.GetStaticValue(coderResultClassName, "OVERFLOW").(*object.Object)
	if coderResultIsUnderflow([]any{uf}) != types.JavaBoolTrue || coderResultIsError([]any{uf}) != types.JavaBoolFalse {
		t.Fatalf("UNDERFLOW flags mismatch")
	}
	if coderResultIsOverflow([]any{of}) != types.JavaBoolTrue || coderResultIsError([]any{of}) != types.JavaBoolFalse {
		t.Fatalf("OVERFLOW flags mismatch")
	}
	if errBlk, ok := coderResultLength([]any{uf}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.UnsupportedOperationException {
		t.Fatalf("expected UnsupportedOperationException for UNDERFLOW.length()")
	}

	mf := coderResultMalformedForLength([]any{int64(2)}).(*object.Object)
	if coderResultIsMalformed([]any{mf}) != types.JavaBoolTrue || coderResultIsError([]any{mf}) != types.JavaBoolTrue || coderResultLength([]any{mf}).(int64) != 2 {
		t.Fatalf("MALFORMED[2] mismatch")
	}
	if got := object.GoStringFromStringObject(coderResultToString([]any{mf}).(*object.Object)); got != "MALFORMED[2]" {
		t.Fatalf("expected MALFORMED[2], got %q", got)
	}
	if errBlk, ok := coderResultThrowException([]any{mf}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.MalformedInputException {
		t.Fatalf("expected MalformedInputException from MALFORMED.throwException(), got %#v", errBlk)
	}

	um := coderResultUnmappableForLength([]any{int64(1)}).(*object.Object)
	if coderResultIsUnmappable([]any{um}) != types.JavaBoolTrue || coderResultLength([]any{um}).(int64) != 1 {
		t.Fatalf("UNMAPPABLE[1] mismatch")
	}
	if errBlk, ok := coderResultThrowException([]any{um}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.UnmappableCharacterException {
		t.Fatalf("expected UnmappableCharacterException from UNMAPPABLE.throwException(), got %#v", errBlk)
	}
	if errBlk, ok := coderResultMalformedForLength([]any{int64(0)}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for length <= 0")
	}

	// MalformedInputException / UnmappableCharacterException init and getters
	mCls := malformedInputExceptionClassName
	mExc := object.MakeEmptyObjectWithClassName(&mCls)
	codingLengthExceptionInit([]any{mExc, int64(3)})
	if codingLengthExceptionGetInputLength([]any{mExc}).(int64) != 3 {
		t.Fatalf("expected inputLength 3")
	}
	if got := object.GoStringFromStringObject(codingLengthExceptionGetMessage([]any{mExc}).(*object.Object)); got != "Input length = 3" {
		t.Fatalf("expected 'Input length = 3', got %q", got)
	}
}

func TestCharsetDecoderAllCharsetsAndErrorActions(t *testing.T) {
	globals.InitGlobals("test")
	standardCharsetsInited = false
	codingErrorActionInited = false
	coderResultInited = false
	charsetClinit(nil)
	codingErrorActionClinit(nil)
	coderResultClinit(nil)

	utf8 := charsetForName([]any{object.StringObjectFromGoString("UTF-8")}).(*object.Object)
	ascii := charsetForName([]any{object.StringObjectFromGoString("US-ASCII")}).(*object.Object)
	utf16be := charsetForName([]any{object.StringObjectFromGoString("UTF-16BE")}).(*object.Object)
	utf16le := charsetForName([]any{object.StringObjectFromGoString("UTF-16LE")}).(*object.Object)

	// Invalid UTF-8 byte sequence: default REPORT throws MalformedInputException on one-shot decode
	badBytes := []byte{'A', 0xFF, 'B'}
	decReport := charsetNewDecoder([]any{utf8}).(*object.Object)
	if errBlk, ok := charsetDecoderDecodeOneShot([]any{decReport, makeByteBufferFromGoBytes(badBytes)}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.MalformedInputException {
		t.Fatalf("expected MalformedInputException for malformed UTF-8 under REPORT, got %#v", errBlk)
	}

	// IGNORE skips malformed byte
	decIgnore := charsetNewDecoder([]any{utf8}).(*object.Object)
	charsetDecoderOnMalformedInput([]any{decIgnore, getCodingErrorActionIgnore()})
	cbIgn := charsetDecoderDecodeOneShot([]any{decIgnore, makeByteBufferFromGoBytes(badBytes)}).(*object.Object)
	if got := object.GoStringFromStringObject(charBufferToString([]any{cbIgn}).(*object.Object)); got != "AB" {
		t.Fatalf("IGNORE expected 'AB', got %q", got)
	}

	// REPLACE with custom replacement string
	decReplace := charsetNewDecoder([]any{utf8}).(*object.Object)
	charsetDecoderOnMalformedInput([]any{decReplace, getCodingErrorActionReplace()})
	charsetDecoderReplaceWith([]any{decReplace, object.StringObjectFromGoString("?")})
	cbRep := charsetDecoderDecodeOneShot([]any{decReplace, makeByteBufferFromGoBytes(badBytes)}).(*object.Object)
	if got := object.GoStringFromStringObject(charBufferToString([]any{cbRep}).(*object.Object)); got != "A?B" {
		t.Fatalf("REPLACE expected 'A?B', got %q", got)
	}

	// Incremental decoding split across a multi-byte UTF-8 rune ("é" = 0xC3 0xA9)
	decInc := charsetNewDecoder([]any{utf8}).(*object.Object)
	outCb := charBufferAllocate([]any{int64(10)}).(*object.Object)
	chunk1 := makeByteBufferFromGoBytes([]byte{'H', 0xC3})
	cr1 := charsetDecoderDecodeIncremental([]any{decInc, chunk1, outCb, types.JavaBoolFalse}).(*object.Object)
	if coderResultIsUnderflow([]any{cr1}) != types.JavaBoolTrue {
		t.Fatalf("expected UNDERFLOW on incomplete multi-byte chunk1")
	}
	if bufferRemaining([]any{chunk1}).(int64) != 1 {
		t.Fatalf("expected 1 trailing byte unconsumed in chunk1, got %d", bufferRemaining([]any{chunk1}).(int64))
	}
	chunk2 := makeByteBufferFromGoBytes([]byte{0xC3, 0xA9, '!'})
	cr2 := charsetDecoderDecodeIncremental([]any{decInc, chunk2, outCb, types.JavaBoolTrue}).(*object.Object)
	if coderResultIsUnderflow([]any{cr2}) != types.JavaBoolTrue {
		t.Fatalf("expected UNDERFLOW on chunk2")
	}
	crFlush := charsetDecoderFlush([]any{decInc, outCb}).(*object.Object)
	if coderResultIsUnderflow([]any{crFlush}) != types.JavaBoolTrue {
		t.Fatalf("expected UNDERFLOW on flush")
	}
	bufferFlip([]any{outCb})
	if got := object.GoStringFromStringObject(charBufferToString([]any{outCb}).(*object.Object)); got != "Hé!" {
		t.Fatalf("incremental UTF-8 expected 'Hé!', got %q", got)
	}

	// State error: decode(..., false) after flush without reset -> IllegalStateException
	if errBlk, ok := charsetDecoderDecodeIncremental([]any{decInc, chunk2, outCb, types.JavaBoolFalse}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalStateException {
		t.Fatalf("expected IllegalStateException after flush without reset, got %#v", errBlk)
	}

	// UTF-16BE and UTF-16LE round trip
	encBE := charsetNewEncoder([]any{utf16be}).(*object.Object)
	decBE := charsetNewDecoder([]any{utf16be}).(*object.Object)
	bbBE := charsetEncoderEncodeOneShot([]any{encBE, makeCharBufferFromGoString("AB€")}).(*object.Object)
	cbBE := charsetDecoderDecodeOneShot([]any{decBE, bbBE}).(*object.Object)
	if got := object.GoStringFromStringObject(charBufferToString([]any{cbBE}).(*object.Object)); got != "AB€" {
		t.Fatalf("UTF-16BE round-trip got %q", got)
	}

	encLE := charsetNewEncoder([]any{utf16le}).(*object.Object)
	decLE := charsetNewDecoder([]any{utf16le}).(*object.Object)
	bbLE := charsetEncoderEncodeOneShot([]any{encLE, makeCharBufferFromGoString("AB€")}).(*object.Object)
	cbLE := charsetDecoderDecodeOneShot([]any{decLE, bbLE}).(*object.Object)
	if got := object.GoStringFromStringObject(charBufferToString([]any{cbLE}).(*object.Object)); got != "AB€" {
		t.Fatalf("UTF-16LE round-trip got %q", got)
	}

	// US-ASCII rejects high bit byte under REPORT
	decAscii := charsetNewDecoder([]any{ascii}).(*object.Object)
	if errBlk, ok := charsetDecoderDecodeOneShot([]any{decAscii, makeByteBufferFromGoBytes([]byte{0x80})}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.MalformedInputException {
		t.Fatalf("expected MalformedInputException for non-ASCII byte, got %#v", errBlk)
	}
}

func TestCharsetEncoderAllCharsetsAndErrorActions(t *testing.T) {
	globals.InitGlobals("test")
	standardCharsetsInited = false
	codingErrorActionInited = false
	coderResultInited = false
	charsetClinit(nil)
	codingErrorActionClinit(nil)
	coderResultClinit(nil)

	ascii := charsetForName([]any{object.StringObjectFromGoString("US-ASCII")}).(*object.Object)
	iso := charsetForName([]any{object.StringObjectFromGoString("ISO-8859-1")}).(*object.Object)
	utf8 := charsetForName([]any{object.StringObjectFromGoString("UTF-8")}).(*object.Object)

	// canEncode(char) and canEncode(CharSequence)
	encAscii := charsetNewEncoder([]any{ascii}).(*object.Object)
	if charsetEncoderCanEncodeChar([]any{encAscii, int64('A')}) != types.JavaBoolTrue ||
		charsetEncoderCanEncodeChar([]any{encAscii, int64('é')}) != types.JavaBoolFalse {
		t.Fatalf("US-ASCII canEncode(char) mismatch")
	}
	if charsetEncoderCanEncodeCharSeq([]any{encAscii, object.StringObjectFromGoString("Hello")}) != types.JavaBoolTrue ||
		charsetEncoderCanEncodeCharSeq([]any{encAscii, object.StringObjectFromGoString("café")}) != types.JavaBoolFalse {
		t.Fatalf("US-ASCII canEncode(CharSequence) mismatch")
	}

	encIso := charsetNewEncoder([]any{iso}).(*object.Object)
	if charsetEncoderCanEncodeCharSeq([]any{encIso, object.StringObjectFromGoString("café")}) != types.JavaBoolTrue ||
		charsetEncoderCanEncodeCharSeq([]any{encIso, object.StringObjectFromGoString("€")}) != types.JavaBoolFalse {
		t.Fatalf("ISO-8859-1 canEncode(CharSequence) mismatch")
	}

	// Unmappable character under REPORT -> UnmappableCharacterException
	if errBlk, ok := charsetEncoderEncodeOneShot([]any{encAscii, makeCharBufferFromGoString("AéB")}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.UnmappableCharacterException {
		t.Fatalf("expected UnmappableCharacterException for unmappable char in US-ASCII, got %#v", errBlk)
	}

	// Unmappable under IGNORE
	charsetEncoderOnUnmappableCharacter([]any{encAscii, getCodingErrorActionIgnore()})
	bbIgn := charsetEncoderEncodeOneShot([]any{encAscii, makeCharBufferFromGoString("AéB")}).(*object.Object)
	sIgn, _ := byteBufferBackingSlice(bbIgn)
	if string(object.GoByteArrayFromJavaByteArray(sIgn[:bufGetIntField(bbIgn, bufFieldLimit)])) != "AB" {
		t.Fatalf("IGNORE expected 'AB'")
	}

	// Unmappable under REPLACE with custom replacement byte
	replArr := object.Make1DimArray(object.T_BYTE, 1)
	replArr.FieldTable["value"].Fvalue.([]types.JavaByte)[0] = types.JavaByte('*')
	if charsetEncoderIsLegalReplacement([]any{encAscii, replArr}) != types.JavaBoolTrue {
		t.Fatalf("expected '*' to be legal US-ASCII replacement")
	}
	badRepl := object.Make1DimArray(object.T_BYTE, 1)
	badRepl.FieldTable["value"].Fvalue.([]types.JavaByte)[0] = types.JavaByte(-1) // 0xFF
	if charsetEncoderIsLegalReplacement([]any{encAscii, badRepl}) != types.JavaBoolFalse {
		t.Fatalf("expected 0xFF to be illegal US-ASCII replacement")
	}
	if errBlk, ok := charsetEncoderReplaceWith([]any{encAscii, badRepl}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for illegal replacement")
	}
	charsetEncoderReplaceWith([]any{encAscii, replArr})
	charsetEncoderOnUnmappableCharacter([]any{encAscii, getCodingErrorActionReplace()})
	bbRep := charsetEncoderEncodeOneShot([]any{encAscii, makeCharBufferFromGoString("AéB")}).(*object.Object)
	sRep, _ := byteBufferBackingSlice(bbRep)
	if string(object.GoByteArrayFromJavaByteArray(sRep[:bufGetIntField(bbRep, bufFieldLimit)])) != "A*B" {
		t.Fatalf("REPLACE expected 'A*B'")
	}

	// UTF-8 incremental overflow test
	encUtf8 := charsetNewEncoder([]any{utf8}).(*object.Object)
	inCb := makeCharBufferFromGoString("Hello")
	smallOut := byteBufferAllocate([]any{int64(2)}).(*object.Object)
	cr := charsetEncoderEncodeIncremental([]any{encUtf8, inCb, smallOut, types.JavaBoolFalse}).(*object.Object)
	if coderResultIsOverflow([]any{cr}) != types.JavaBoolTrue {
		t.Fatalf("expected OVERFLOW on small output buffer")
	}
	if bufferPosition([]any{inCb}).(int64) != 2 || bufferPosition([]any{smallOut}).(int64) != 2 {
		t.Fatalf("expected 2 chars encoded before OVERFLOW")
	}
}
