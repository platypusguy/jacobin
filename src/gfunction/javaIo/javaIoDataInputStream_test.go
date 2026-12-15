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
	"math"
	"os"
	"path/filepath"
	"testing"
)

func makeDISForTest(in *object.Object) *object.Object {
	disClass := "java/io/DataInputStream"
	dis := object.MakeEmptyObjectWithClassName(&disClass)
	dataInputStreamInit([]any{dis, in})
	return dis
}

func TestDataInputStream_RoundTripAllTypes(t *testing.T) {
	globals.InitGlobals("test")
	Load_Io_ByteArrayInputStream()
	Load_Io_ByteArrayOutputStream()
	Load_Io_InputStream()
	Load_Io_OutputStream()
	Load_Io_DataInputStream()
	Load_Io_DataOutputStream()

	baos := makeBAOSForTest()
	dos := makeDOSForTest(baos)

	_ = dataOutputStreamWriteBoolean([]any{dos, types.JavaBoolTrue})
	_ = dataOutputStreamWriteBoolean([]any{dos, types.JavaBoolFalse})
	_ = dataOutputStreamWriteByte([]any{dos, int64(-42)})
	_ = dataOutputStreamWriteByte([]any{dos, int64(250)})
	_ = dataOutputStreamWriteShort([]any{dos, int64(-30000)})
	_ = dataOutputStreamWriteShort([]any{dos, int64(60000)})
	_ = dataOutputStreamWriteChar([]any{dos, int64('Ω')})
	_ = dataOutputStreamWriteInt32([]any{dos, int64(-123456789)})
	_ = dataOutputStreamWriteLong([]any{dos, int64(0x7FEDCBA987654321)})
	_ = dataOutputStreamWriteFloat([]any{dos, float64(-12.5)})
	_ = dataOutputStreamWriteDouble([]any{dos, float64(math.Pi)})
	_ = dataOutputStreamWriteUTF([]any{dos, object.StringObjectFromGoString("")})
	_ = dataOutputStreamWriteUTF([]any{dos, object.StringObjectFromGoString("Hello, 世界! \x00 😀")})
	rawBytes := object.MakePrimitiveObject("[B", types.JavaByteArray, object.JavaByteArrayFromGoByteArray([]byte("END!")))
	_ = dataOutputStreamWriteByteArray([]any{dos, rawBytes})

	bais := makeBAISForTest(getBAOSBytes(baos))
	dis := makeDISForTest(bais)

	if v := dataInputStreamReadBoolean([]any{dis}); v != types.JavaBoolTrue {
		t.Fatalf("readBoolean #1: want true, got %v", v)
	}
	if v := dataInputStreamReadBoolean([]any{dis}); v != types.JavaBoolFalse {
		t.Fatalf("readBoolean #2: want false, got %v", v)
	}
	if v := dataInputStreamReadByte([]any{dis}); v != int64(-42) {
		t.Fatalf("readByte: want -42, got %v", v)
	}
	if v := dataInputStreamReadUnsignedByte([]any{dis}); v != int64(250) {
		t.Fatalf("readUnsignedByte: want 250, got %v", v)
	}
	if v := dataInputStreamReadShort([]any{dis}); v != int64(-30000) {
		t.Fatalf("readShort: want -30000, got %v", v)
	}
	if v := dataInputStreamReadUnsignedShort([]any{dis}); v != int64(60000) {
		t.Fatalf("readUnsignedShort: want 60000, got %v", v)
	}
	if v := dataInputStreamReadChar([]any{dis}); v != int64('Ω') {
		t.Fatalf("readChar: want %d, got %v", int64('Ω'), v)
	}
	if v := dataInputStreamReadInt([]any{dis}); v != int64(-123456789) {
		t.Fatalf("readInt: want -123456789, got %v", v)
	}
	if v := dataInputStreamReadLong([]any{dis}); v != int64(0x7FEDCBA987654321) {
		t.Fatalf("readLong: want 0x7FEDCBA987654321, got %v", v)
	}
	if v := dataInputStreamReadFloat([]any{dis}); v != float64(float32(-12.5)) {
		t.Fatalf("readFloat: want -12.5, got %v", v)
	}
	if v := dataInputStreamReadDouble([]any{dis}); v != math.Pi {
		t.Fatalf("readDouble: want Pi, got %v", v)
	}
	if v := dataInputStreamReadUTF([]any{dis}); object.GoStringFromStringObject(v.(*object.Object)) != "" {
		t.Fatalf("readUTF empty mismatch: got %q", object.GoStringFromStringObject(v.(*object.Object)))
	}
	if v := dataInputStreamReadUTF([]any{dis}); object.GoStringFromStringObject(v.(*object.Object)) != "Hello, 世界! \x00 😀" {
		t.Fatalf("readUTF unicode mismatch: got %q", object.GoStringFromStringObject(v.(*object.Object)))
	}

	dst := object.MakePrimitiveObject("[B", types.JavaByteArray, make([]types.JavaByte, 4))
	if res := dataInputStreamReadFully([]any{dis, dst}); res != nil {
		t.Fatalf("readFully failed: %v", res)
	}
	if got := string(object.GoByteArrayFromJavaByteArray(dst.FieldTable["value"].Fvalue.([]types.JavaByte))); got != "END!" {
		t.Fatalf("readFully mismatch: got %q", got)
	}
}

func TestDataInputStream_ReadLineAndPushback(t *testing.T) {
	globals.InitGlobals("test")
	Load_Io_ByteArrayInputStream()
	Load_Io_PushbackInputStream()
	Load_Io_DataInputStream()

	input := []byte("line1\nline2\r\nline3\rline4")
	dis := makeDISForTest(makeBAISForTest(input))

	expected := []string{"line1", "line2", "line3", "line4"}
	for i, want := range expected {
		res := dataInputStreamReadLine([]any{dis})
		strObj, ok := res.(*object.Object)
		if !ok || object.IsNull(strObj) {
			t.Fatalf("line %d: expected %q, got %v", i, want, res)
		}
		if got := object.GoStringFromStringObject(strObj); got != want {
			t.Fatalf("line %d: expected %q, got %q", i, want, got)
		}
	}

	// Next readLine at EOF must return object.Null
	if res := dataInputStreamReadLine([]any{dis}); !object.IsNull(res) {
		t.Fatalf("expected object.Null at EOF, got %v", res)
	}
}

func TestDataInputStream_EOFExceptions(t *testing.T) {
	globals.InitGlobals("test")
	Load_Io_ByteArrayInputStream()
	Load_Io_DataInputStream()

	cases := []struct {
		name string
		data []byte
		fn   func(*object.Object) any
	}{
		{"readBoolean", nil, func(d *object.Object) any { return dataInputStreamReadBoolean([]any{d}) }},
		{"readByte", nil, func(d *object.Object) any { return dataInputStreamReadByte([]any{d}) }},
		{"readUnsignedByte", nil, func(d *object.Object) any { return dataInputStreamReadUnsignedByte([]any{d}) }},
		{"readShort", []byte{1}, func(d *object.Object) any { return dataInputStreamReadShort([]any{d}) }},
		{"readUnsignedShort", []byte{1}, func(d *object.Object) any { return dataInputStreamReadUnsignedShort([]any{d}) }},
		{"readChar", []byte{1}, func(d *object.Object) any { return dataInputStreamReadChar([]any{d}) }},
		{"readInt", []byte{1, 2, 3}, func(d *object.Object) any { return dataInputStreamReadInt([]any{d}) }},
		{"readLong", []byte{1, 2, 3, 4, 5, 6, 7}, func(d *object.Object) any { return dataInputStreamReadLong([]any{d}) }},
		{"readFloat", []byte{1, 2}, func(d *object.Object) any { return dataInputStreamReadFloat([]any{d}) }},
		{"readDouble", []byte{1, 2, 3, 4}, func(d *object.Object) any { return dataInputStreamReadDouble([]any{d}) }},
		{"readUTF_len", []byte{0}, func(d *object.Object) any { return dataInputStreamReadUTF([]any{d}) }},
		{"readUTF_body", []byte{0, 5, 'a', 'b'}, func(d *object.Object) any { return dataInputStreamReadUTF([]any{d}) }},
		{"readFully", []byte{1, 2}, func(d *object.Object) any {
			buf := object.MakePrimitiveObject("[B", types.JavaByteArray, make([]types.JavaByte, 4))
			return dataInputStreamReadFully([]any{d, buf})
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dis := makeDISForTest(makeBAISForTest(tc.data))
			res := tc.fn(dis)
			if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.EOFException {
				t.Fatalf("%s: expected EOFException, got %v", tc.name, res)
			}
		})
	}
}

func TestDataInputStream_MalformedUTF(t *testing.T) {
	globals.InitGlobals("test")
	Load_Io_ByteArrayInputStream()
	Load_Io_DataInputStream()

	malformed := [][]byte{
		{0, 1, 0xC2},             // truncated 2-byte
		{0, 2, 0xC2, 0x00},       // bad 2-byte continuation
		{0, 2, 0xE0, 0xA0},       // truncated 3-byte
		{0, 3, 0xE0, 0xA0, 0x00}, // bad 3-byte continuation
		{0, 1, 0x80},             // stray continuation byte
		{0, 1, 0xF0},             // 4-byte UTF-8 not valid in Modified UTF-8
	}

	for i, data := range malformed {
		dis := makeDISForTest(makeBAISForTest(data))
		res := dataInputStreamReadUTF([]any{dis})
		if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.UTFDataFormatException {
			t.Fatalf("case %d (%x): expected UTFDataFormatException, got %v", i, data, res)
		}
	}
}

func TestDataInputStream_SkipBytesMarkResetAndStaticReadUTFWithRAF(t *testing.T) {
	globals.InitGlobals("test")
	Load_Io_ByteArrayInputStream()
	Load_Io_DataInputStream()
	Load_Io_DataOutputStream()
	Load_Io_RandomAccessFile()

	dis := makeDISForTest(makeBAISForTest([]byte("ABCDEF")))
	if av := dataInputStreamAvailable([]any{dis}); av != int64(6) {
		t.Fatalf("expected available=6, got %v", av)
	}
	if ms := dataInputStreamMarkSupported([]any{dis}); ms != types.JavaBoolTrue {
		t.Fatalf("expected markSupported=true for BAIS, got %v", ms)
	}
	_ = dataInputStreamMark([]any{dis, int64(10)})
	if sk := dataInputStreamSkipBytes([]any{dis, int64(3)}); sk != int64(3) {
		t.Fatalf("expected skipBytes=3, got %v", sk)
	}
	if b := dataInputStreamRead([]any{dis}); b != int64('D') {
		t.Fatalf("expected 'D', got %v", b)
	}
	_ = dataInputStreamReset([]any{dis})
	if b := dataInputStreamRead([]any{dis}); b != int64('A') {
		t.Fatalf("expected 'A' after reset, got %v", b)
	}
	// skipBytes beyond EOF returns remaining count without throwing EOFException
	if sk := dataInputStreamSkipBytes([]any{dis, int64(100)}); sk != int64(5) {
		t.Fatalf("expected skipBytes=5, got %v", sk)
	}

	// Static DataInputStream.readUTF(DataInput) with RandomAccessFile
	tmpFile := filepath.Join(t.TempDir(), "raf_utf.bin")
	rafClass := "java/io/RandomAccessFile"
	raf := object.MakeEmptyObjectWithClassName(&rafClass)
	if res := rafInitString([]any{raf, object.StringObjectFromGoString(tmpFile), object.StringObjectFromGoString("rw")}); res != nil {
		t.Fatalf("raf init failed: %v", res)
	}
	if res := rafWriteUTF([]any{raf, object.StringObjectFromGoString("from-raf")}); res != nil {
		t.Fatalf("rafWriteUTF failed: %v", res)
	}
	_ = rafSeek([]any{raf, int64(0)})
	resStr := dataInputStreamReadUTFStatic([]any{raf})
	if errBlk, ok := resStr.(*ghelpers.GErrBlk); ok {
		t.Fatalf("static readUTF(RAF) failed: %v", errBlk)
	}
	if got := object.GoStringFromStringObject(resStr.(*object.Object)); got != "from-raf" {
		t.Fatalf("static readUTF(RAF): expected %q, got %q", "from-raf", got)
	}
	_ = fisClose([]any{raf})
	_ = os.Remove(tmpFile)
}
