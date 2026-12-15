/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaIo

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"testing"
)

func makeBAISForTest(data []byte) *object.Object {
	baisClass := "java/io/ByteArrayInputStream"
	bais := object.MakeEmptyObjectWithClassName(&baisClass)
	bufObj := object.MakePrimitiveObject("[B", types.JavaByteArray, object.JavaByteArrayFromGoByteArray(data))
	ByteArrayInputStreamInit([]any{bais, bufObj})
	return bais
}

func makeBAOSForTest() *object.Object {
	baosClass := "java/io/ByteArrayOutputStream"
	baos := object.MakeEmptyObjectWithClassName(&baosClass)
	ByteArrayOutputStreamInit([]any{baos})
	return baos
}

func getBAOSBytes(baos *object.Object) []byte {
	arrObj := ByteArrayOutputStreamToByteArray([]any{baos}).(*object.Object)
	jb := arrObj.FieldTable["value"].Fvalue.([]types.JavaByte)
	return object.GoByteArrayFromJavaByteArray(jb)
}

func makePushbackForTest(in *object.Object, size int64) (*object.Object, any) {
	pbClass := "java/io/PushbackInputStream"
	pb := object.MakeEmptyObjectWithClassName(&pbClass)
	var res any
	if size == 0 {
		res = pushbackInputStreamInit([]any{pb, in})
	} else {
		res = pushbackInputStreamInit([]any{pb, in, size})
	}
	return pb, res
}

func TestPushbackInputStream_ReadUnreadSingle(t *testing.T) {
	globals.InitGlobals("test")
	Load_Io_ByteArrayInputStream()
	Load_Io_PushbackInputStream()

	bais := makeBAISForTest([]byte("ABC"))
	pb, err := makePushbackForTest(bais, 0)
	if err != nil {
		t.Fatalf("init failed: %v", err)
	}

	if v := pushbackInputStreamRead([]any{pb}); v != int64('A') {
		t.Fatalf("expected 'A', got %v", v)
	}
	if res := pushbackInputStreamUnreadByte([]any{pb, int64('X')}); res != nil {
		t.Fatalf("unread failed: %v", res)
	}
	// Buffer size is 1, so second unread must fail with IOException
	resFull := pushbackInputStreamUnreadByte([]any{pb, int64('Y')})
	if errBlk, ok := resFull.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IOException {
		t.Fatalf("expected IOException on full pushback buffer, got %v", resFull)
	}
	if v := pushbackInputStreamRead([]any{pb}); v != int64('X') {
		t.Fatalf("expected 'X', got %v", v)
	}
	if v := pushbackInputStreamRead([]any{pb}); v != int64('B') {
		t.Fatalf("expected 'B', got %v", v)
	}
	if v := pushbackInputStreamRead([]any{pb}); v != int64('C') {
		t.Fatalf("expected 'C', got %v", v)
	}
	if v := pushbackInputStreamRead([]any{pb}); v != int64(-1) {
		t.Fatalf("expected -1 at EOF, got %v", v)
	}
}

func TestPushbackInputStream_UnreadRangeAndReadRange(t *testing.T) {
	globals.InitGlobals("test")
	Load_Io_ByteArrayInputStream()
	Load_Io_PushbackInputStream()

	bais := makeBAISForTest([]byte("456"))
	pb, err := makePushbackForTest(bais, 5)
	if err != nil {
		t.Fatalf("init failed: %v", err)
	}

	src := object.MakePrimitiveObject("[B", types.JavaByteArray, object.JavaByteArrayFromGoByteArray([]byte("0123")))
	if res := pushbackInputStreamUnreadRange([]any{pb, src, int64(1), int64(3)}); res != nil {
		t.Fatalf("unread range failed: %v", res)
	}

	// available should be 3 (pushback) + 3 (bais) = 6
	if avail := pushbackInputStreamAvailable([]any{pb}); avail != int64(6) {
		t.Fatalf("expected available=6, got %v", avail)
	}

	dst := object.MakePrimitiveObject("[B", types.JavaByteArray, make([]types.JavaByte, 6))
	n := pushbackInputStreamReadByteArray([]any{pb, dst})
	if n != int64(6) {
		t.Fatalf("expected 6 bytes read, got %v", n)
	}
	got := string(object.GoByteArrayFromJavaByteArray(dst.FieldTable["value"].Fvalue.([]types.JavaByte)))
	if got != "123456" {
		t.Fatalf("expected %q, got %q", "123456", got)
	}
}

func TestPushbackInputStream_SkipTransferMarkClose(t *testing.T) {
	globals.InitGlobals("test")
	Load_Io_ByteArrayInputStream()
	Load_Io_ByteArrayOutputStream()
	Load_Io_InputStream()
	Load_Io_PushbackInputStream()

	bais := makeBAISForTest([]byte("DEFGH"))
	pb, _ := makePushbackForTest(bais, 4)

	src := object.MakePrimitiveObject("[B", types.JavaByteArray, object.JavaByteArrayFromGoByteArray([]byte("ABC")))
	if res := pushbackInputStreamUnreadByteArray([]any{pb, src}); res != nil {
		t.Fatalf("unread array failed: %v", res)
	}

	// markSupported is false, reset throws IOException
	if ms := ghelpers.MethodSignatures["java/io/PushbackInputStream.markSupported()Z"].GFunction([]any{pb}); ms != types.JavaBoolFalse {
		t.Fatalf("expected markSupported=false, got %v", ms)
	}
	if res := pushbackInputStreamReset([]any{pb}); res == nil {
		t.Fatalf("expected IOException from reset")
	}

	// skip 4 bytes ("ABCD") -> leaves "EFGH"
	if skipped := pushbackInputStreamSkip([]any{pb, int64(4)}); skipped != int64(4) {
		t.Fatalf("expected skip=4, got %v", skipped)
	}

	// unread '!' and transferTo BAOS -> "!EFGH"
	_ = pushbackInputStreamUnreadByte([]any{pb, int64('!')})
	baos := makeBAOSForTest()
	if tr := pushbackInputStreamTransferTo([]any{pb, baos}); tr != int64(5) {
		t.Fatalf("expected transferTo=5, got %v", tr)
	}
	if got := string(getBAOSBytes(baos)); got != "!EFGH" {
		t.Fatalf("expected %q, got %q", "!EFGH", got)
	}

	// close and verify subsequent read throws IOException
	if res := pushbackInputStreamClose([]any{pb}); res != nil {
		t.Fatalf("close failed: %v", res)
	}
	if res := pushbackInputStreamRead([]any{pb}); res == nil {
		t.Fatalf("expected IOException after close")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IOException {
		t.Fatalf("expected IOException after close, got %v", res)
	}
}

func TestPushbackInputStream_InvalidSizeAndBounds(t *testing.T) {
	globals.InitGlobals("test")
	Load_Io_ByteArrayInputStream()
	Load_Io_PushbackInputStream()

	bais := makeBAISForTest([]byte("A"))
	_, err := makePushbackForTest(bais, -1)
	if errBlk, ok := err.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for size<=0, got %v", err)
	}

	pb, _ := makePushbackForTest(bais, 2)
	arr := object.MakePrimitiveObject("[B", types.JavaByteArray, make([]types.JavaByte, 2))
	if res := pushbackInputStreamReadRange([]any{pb, arr, int64(-1), int64(1)}); res == nil {
		t.Fatalf("expected IndexOutOfBoundsException")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IndexOutOfBoundsException {
		t.Fatalf("expected IndexOutOfBoundsException, got %v", res)
	}
	if res := pushbackInputStreamUnreadRange([]any{pb, arr, int64(1), int64(5)}); res == nil {
		t.Fatalf("expected IndexOutOfBoundsException")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IndexOutOfBoundsException {
		t.Fatalf("expected IndexOutOfBoundsException, got %v", res)
	}
}
