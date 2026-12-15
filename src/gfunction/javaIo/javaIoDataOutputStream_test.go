/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaIo

import (
	"encoding/binary"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func makeDOSForTest(out *object.Object) *object.Object {
	dosClass := "java/io/DataOutputStream"
	dos := object.MakeEmptyObjectWithClassName(&dosClass)
	dataOutputStreamInit([]any{dos, out})
	return dos
}

func TestDataOutputStream_PrimitivesAndSize(t *testing.T) {
	globals.InitGlobals("test")
	Load_Io_ByteArrayOutputStream()
	Load_Io_OutputStream()
	Load_Io_DataOutputStream()

	baos := makeBAOSForTest()
	dos := makeDOSForTest(baos)

	if res := dataOutputStreamWriteBoolean([]any{dos, types.JavaBoolTrue}); res != nil {
		t.Fatalf("writeBoolean(true) failed: %v", res)
	}
	if res := dataOutputStreamWriteBoolean([]any{dos, types.JavaBoolFalse}); res != nil {
		t.Fatalf("writeBoolean(false) failed: %v", res)
	}
	if res := dataOutputStreamWriteByte([]any{dos, int64(0x1AB)}); res != nil {
		t.Fatalf("writeByte failed: %v", res)
	}
	if res := dataOutputStreamWriteShort([]any{dos, int64(-12345)}); res != nil {
		t.Fatalf("writeShort failed: %v", res)
	}
	if res := dataOutputStreamWriteChar([]any{dos, int64(0x1234)}); res != nil {
		t.Fatalf("writeChar failed: %v", res)
	}
	if res := dataOutputStreamWriteInt32([]any{dos, int64(0x12345678)}); res != nil {
		t.Fatalf("writeInt failed: %v", res)
	}
	if res := dataOutputStreamWriteLong([]any{dos, int64(-0x0102030405060708)}); res != nil {
		t.Fatalf("writeLong failed: %v", res)
	}
	if res := dataOutputStreamWriteFloat([]any{dos, float64(3.25)}); res != nil {
		t.Fatalf("writeFloat failed: %v", res)
	}
	if res := dataOutputStreamWriteDouble([]any{dos, float64(-123.456)}); res != nil {
		t.Fatalf("writeDouble failed: %v", res)
	}

	// Total bytes: 1+1+1+2+2+4+8+4+8 = 31
	if sz := dataOutputStreamSize([]any{dos}); sz != int64(31) {
		t.Fatalf("expected size=31, got %v", sz)
	}

	data := getBAOSBytes(baos)
	if len(data) != 31 {
		t.Fatalf("expected 31 bytes, got %d", len(data))
	}
	if data[0] != 1 || data[1] != 0 || data[2] != 0xAB {
		t.Fatalf("unexpected first 3 bytes: %x %x %x", data[0], data[1], data[2])
	}
	if int16(binary.BigEndian.Uint16(data[3:5])) != -12345 {
		t.Fatalf("short mismatch")
	}
	if binary.BigEndian.Uint16(data[5:7]) != 0x1234 {
		t.Fatalf("char mismatch")
	}
	if binary.BigEndian.Uint32(data[7:11]) != 0x12345678 {
		t.Fatalf("int mismatch")
	}
	if int64(binary.BigEndian.Uint64(data[11:19])) != -0x0102030405060708 {
		t.Fatalf("long mismatch")
	}
	if math.Float32frombits(binary.BigEndian.Uint32(data[19:23])) != float32(3.25) {
		t.Fatalf("float mismatch")
	}
	if math.Float64frombits(binary.BigEndian.Uint64(data[23:31])) != -123.456 {
		t.Fatalf("double mismatch")
	}
}

func TestDataOutputStream_StringsAndModifiedUTF8(t *testing.T) {
	globals.InitGlobals("test")
	Load_Io_ByteArrayOutputStream()
	Load_Io_OutputStream()
	Load_Io_DataOutputStream()

	baos := makeBAOSForTest()
	dos := makeDOSForTest(baos)

	// writeBytes
	if res := dataOutputStreamWriteBytes([]any{dos, object.StringObjectFromGoString("Hi")}); res != nil {
		t.Fatalf("writeBytes failed: %v", res)
	}
	// writeChars
	if res := dataOutputStreamWriteChars([]any{dos, object.StringObjectFromGoString("AB")}); res != nil {
		t.Fatalf("writeChars failed: %v", res)
	}
	// writeUTF with null char \x00 -> must encode as 0xC0 0x80 (2 bytes)
	if res := dataOutputStreamWriteUTF([]any{dos, object.StringObjectFromGoString("a\x00é€😀")}); res != nil {
		t.Fatalf("writeUTF failed: %v", res)
	}

	data := getBAOSBytes(baos)
	// "Hi" (2) + "AB" (4) + 2-byte len + 'a'(1) + \x00(2) + 'é'(2) + '€'(3) + '😀'(6) = 2+4+2+14 = 22
	if len(data) != 22 {
		t.Fatalf("expected 22 bytes, got %d (%x)", len(data), data)
	}
	if string(data[0:2]) != "Hi" {
		t.Fatalf("writeBytes mismatch: %q", string(data[0:2]))
	}
	if binary.BigEndian.Uint16(data[2:4]) != 'A' || binary.BigEndian.Uint16(data[4:6]) != 'B' {
		t.Fatalf("writeChars mismatch")
	}
	if binary.BigEndian.Uint16(data[6:8]) != 14 {
		t.Fatalf("expected utflen=14, got %d", binary.BigEndian.Uint16(data[6:8]))
	}
	if data[8] != 'a' || data[9] != 0xC0 || data[10] != 0x80 {
		t.Fatalf("modified UTF-8 null encoding mismatch: %x %x %x", data[8], data[9], data[10])
	}

	// Static writeUTF(String, DataOutput)
	baos2 := makeBAOSForTest()
	dos2 := makeDOSForTest(baos2)
	res := dataOutputStreamWriteUTFStatic([]any{object.StringObjectFromGoString("hello"), dos2})
	if res != int64(7) {
		t.Fatalf("expected static writeUTF to return 7, got %v", res)
	}
	if sz := dataOutputStreamSize([]any{dos2}); sz != int64(7) {
		t.Fatalf("expected dos2 size=7, got %v", sz)
	}

	// UTFDataFormatException when encoded length > 65535
	tooLong := strings.Repeat("a", 65536)
	resErr := dataOutputStreamWriteUTF([]any{dos, object.StringObjectFromGoString(tooLong)})
	if errBlk, ok := resErr.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.UTFDataFormatException {
		t.Fatalf("expected UTFDataFormatException, got %v", resErr)
	}
}

func TestDataOutputStream_SizeSaturationAndFileFlushClose(t *testing.T) {
	globals.InitGlobals("test")
	Load_Io_ByteArrayOutputStream()
	Load_Io_FileOutputStream()
	Load_Io_FilterOutputStream()
	Load_Io_BufferedOutputStream()
	Load_Io_OutputStream()
	Load_Io_DataOutputStream()

	baos := makeBAOSForTest()
	dos := makeDOSForTest(baos)
	dos.FieldTable["written"] = object.Field{Ftype: "I", Fvalue: int64(math.MaxInt32 - 1)}
	_ = dataOutputStreamWriteInt32([]any{dos, int64(42)})
	if sz := dataOutputStreamSize([]any{dos}); sz != int64(math.MaxInt32) {
		t.Fatalf("expected saturated size=%d, got %v", math.MaxInt32, sz)
	}

	// Test wrapping BufferedOutputStream -> FileOutputStream with flush & close
	tmpFile := filepath.Join(t.TempDir(), "dos_test.bin")
	fosClass := "java/io/FileOutputStream"
	fos := object.MakeEmptyObjectWithClassName(&fosClass)
	if res := initFileOutputStreamString([]any{fos, object.StringObjectFromGoString(tmpFile)}); res != nil {
		t.Fatalf("FileOutputStream init failed: %v", res)
	}
	bosClass := "java/io/BufferedOutputStream"
	bos := object.MakeEmptyObjectWithClassName(&bosClass)
	if res := BufferedOutputStreamInit([]any{bos, fos}); res != nil {
		t.Fatalf("BufferedOutputStream init failed: %v", res)
	}
	dosFile := makeDOSForTest(bos)
	arr := object.MakePrimitiveObject("[B", types.JavaByteArray, object.JavaByteArrayFromGoByteArray([]byte("HELLO")))
	if res := dataOutputStreamWriteByteArray([]any{dosFile, arr}); res != nil {
		t.Fatalf("write([B) failed: %v", res)
	}
	if res := dataOutputStreamFlush([]any{dosFile}); res != nil {
		t.Fatalf("flush failed: %v", res)
	}
	if res := dataOutputStreamClose([]any{dosFile}); res != nil {
		t.Fatalf("close failed: %v", res)
	}
	got, err := os.ReadFile(tmpFile)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(got) != "HELLO" {
		t.Fatalf("expected %q, got %q", "HELLO", string(got))
	}
}

func TestDataOutputStream_Errors(t *testing.T) {
	globals.InitGlobals("test")
	Load_Io_ByteArrayOutputStream()
	Load_Io_DataOutputStream()

	// Null underlying stream -> NPE on write
	dosNull := makeDOSForTest(nil)
	if res := dataOutputStreamWriteInt([]any{dosNull, int64(1)}); res == nil {
		t.Fatalf("expected NPE for null underlying stream")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE, got %v", res)
	}

	baos := makeBAOSForTest()
	dos := makeDOSForTest(baos)
	// Null buffer -> NPE
	if res := dataOutputStreamWriteByteArray([]any{dos, object.Null}); res == nil {
		t.Fatalf("expected NPE for null buffer")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE, got %v", res)
	}

	// Out-of-bounds -> IndexOutOfBoundsException
	arr := object.MakePrimitiveObject("[B", types.JavaByteArray, make([]types.JavaByte, 3))
	if res := dataOutputStreamWriteRange([]any{dos, arr, int64(2), int64(2)}); res == nil {
		t.Fatalf("expected IndexOutOfBoundsException")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IndexOutOfBoundsException {
		t.Fatalf("expected IndexOutOfBoundsException, got %v", res)
	}

	// Null String in writeUTF / writeBytes / writeChars -> NPE
	for _, fn := range []func([]any) any{dataOutputStreamWriteUTF, dataOutputStreamWriteBytes, dataOutputStreamWriteChars} {
		res := fn([]any{dos, object.Null})
		if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
			t.Fatalf("expected NPE for null String, got %v", res)
		}
	}
}
