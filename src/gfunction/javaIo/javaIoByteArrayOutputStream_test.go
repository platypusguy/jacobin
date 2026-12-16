/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2025 by  the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaIo

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"reflect"
	"testing"
)

func setup() {
	globals.InitGlobals("test")
	globals.InitStringPool()
}

func TestByteArrayOutputStreamInit(t *testing.T) {
	setup()
	// Default constructor
	obj := object.MakeEmptyObject()
	params := []any{obj}
	ByteArrayOutputStreamInit(params)

	bufField, ok := obj.FieldTable["buf"]
	if !ok {
		t.Fatal("buf field not found")
	}
	buf := bufField.Fvalue.([]types.JavaByte)
	if len(buf) != 32 {
		t.Errorf("Expected default buffer size 32, got %d", len(buf))
	}

	countField, ok := obj.FieldTable["count"]
	if !ok {
		t.Fatal("count field not found")
	}
	if countField.Fvalue.(int64) != 0 {
		t.Errorf("Expected count 0, got %d", countField.Fvalue)
	}

	// Constructor with size
	obj2 := object.MakeEmptyObject()
	params2 := []any{obj2, int64(64)}
	ByteArrayOutputStreamInit(params2)

	buf2 := obj2.FieldTable["buf"].Fvalue.([]types.JavaByte)
	if len(buf2) != 64 {
		t.Errorf("Expected buffer size 64, got %d", len(buf2))
	}
}

func TestByteArrayOutputStreamWriteInt(t *testing.T) {
	setup()
	obj := object.MakeEmptyObject()
	ByteArrayOutputStreamInit([]any{obj})

	ByteArrayOutputStreamWriteInt([]any{obj, int64(65)}) // 'A'
	ByteArrayOutputStreamWriteInt([]any{obj, int64(66)}) // 'B'

	count := obj.FieldTable["count"].Fvalue.(int64)
	if count != 2 {
		t.Errorf("Expected count 2, got %d", count)
	}

	buf := obj.FieldTable["buf"].Fvalue.([]types.JavaByte)
	if buf[0] != 65 || buf[1] != 66 {
		t.Errorf("Unexpected buffer content: %v", buf[:2])
	}
}

func TestByteArrayOutputStreamWriteBytes(t *testing.T) {
	setup()
	obj := object.MakeEmptyObject()
	ByteArrayOutputStreamInit([]any{obj, int64(2)}) // small initial size

	data := []types.JavaByte{1, 2, 3, 4, 5}
	bObj := object.MakePrimitiveObject("[B", types.JavaByteArray, data)

	// write(b, 1, 3) -> should write [2, 3, 4]
	ByteArrayOutputStreamWriteBytes([]any{obj, bObj, int64(1), int64(3)})

	count := obj.FieldTable["count"].Fvalue.(int64)
	if count != 3 {
		t.Errorf("Expected count 3, got %d", count)
	}

	buf := obj.FieldTable["buf"].Fvalue.([]types.JavaByte)
	expected := []types.JavaByte{2, 3, 4}
	if !reflect.DeepEqual(buf[:count], expected) {
		t.Errorf("Expected %v, got %v", expected, buf[:count])
	}

	// Test NullPointerException
	res := ByteArrayOutputStreamWriteBytes([]any{obj, nil, int64(0), int64(0)})
	if err, ok := res.(*ghelpers.GErrBlk); !ok || err.ExceptionType != excNames.NullPointerException {
		t.Errorf("Expected NullPointerException, got %v", res)
	}

	// Test IndexOutOfBoundsException
	res = ByteArrayOutputStreamWriteBytes([]any{obj, bObj, int64(-1), int64(3)})
	if err, ok := res.(*ghelpers.GErrBlk); !ok || err.ExceptionType != excNames.IndexOutOfBoundsException {
		t.Errorf("Expected IndexOutOfBoundsException, got %v", res)
	}
}

func TestByteArrayOutputStreamWriteBytesAll(t *testing.T) {
	setup()
	obj := object.MakeEmptyObject()
	ByteArrayOutputStreamInit([]any{obj})

	data := []types.JavaByte{10, 20, 30}
	bObj := object.MakePrimitiveObject("[B", types.JavaByteArray, data)

	ByteArrayOutputStreamWriteBytesAll([]any{obj, bObj})

	count := obj.FieldTable["count"].Fvalue.(int64)
	if count != 3 {
		t.Errorf("Expected count 3, got %d", count)
	}

	buf := obj.FieldTable["buf"].Fvalue.([]types.JavaByte)
	if !reflect.DeepEqual(buf[:count], data) {
		t.Errorf("Expected %v, got %v", data, buf[:count])
	}
}

func TestByteArrayOutputStreamReset(t *testing.T) {
	setup()
	obj := object.MakeEmptyObject()
	ByteArrayOutputStreamInit([]any{obj})
	ByteArrayOutputStreamWriteInt([]any{obj, int64(1)})

	ByteArrayOutputStreamReset([]any{obj})

	count := obj.FieldTable["count"].Fvalue.(int64)
	if count != 0 {
		t.Errorf("Expected count 0 after reset, got %d", count)
	}
}

func TestByteArrayOutputStreamSize(t *testing.T) {
	setup()
	obj := object.MakeEmptyObject()
	ByteArrayOutputStreamInit([]any{obj})
	ByteArrayOutputStreamWriteInt([]any{obj, int64(1)})
	ByteArrayOutputStreamWriteInt([]any{obj, int64(2)})

	size := ByteArrayOutputStreamSize([]any{obj})
	if size.(int64) != 2 {
		t.Errorf("Expected size 2, got %v", size)
	}
}

func TestByteArrayOutputStreamToByteArray(t *testing.T) {
	setup()
	obj := object.MakeEmptyObject()
	ByteArrayOutputStreamInit([]any{obj})
	data := []types.JavaByte{5, 10, 15}
	bObj := object.MakePrimitiveObject("[B", types.JavaByteArray, data)
	ByteArrayOutputStreamWriteBytesAll([]any{obj, bObj})

	res := ByteArrayOutputStreamToByteArray([]any{obj})
	resObj := res.(*object.Object)
	resData := resObj.FieldTable["value"].Fvalue.([]types.JavaByte)

	if !reflect.DeepEqual(resData, data) {
		t.Errorf("Expected %v, got %v", data, resData)
	}
}

func TestByteArrayOutputStreamToString(t *testing.T) {
	setup()
	obj := object.MakeEmptyObject()
	ByteArrayOutputStreamInit([]any{obj})
	// Write "Hello"
	for _, b := range "Hello" {
		ByteArrayOutputStreamWriteInt([]any{obj, int64(b)})
	}

	res := ByteArrayOutputStreamToString([]any{obj})
	resObj := res.(*object.Object)
	// Jacobin's StringObjectFromJavaByteArray creates a String object with "value" field
	resData := resObj.FieldTable["value"].Fvalue.([]types.JavaByte)
	if object.GoStringFromJavaByteArray(resData) != "Hello" {
		t.Errorf("Expected 'Hello', got %s", object.GoStringFromJavaByteArray(resData))
	}
}

func TestByteArrayOutputStream_FlushAndClose(t *testing.T) {
	setup()
	obj := object.MakeEmptyObject()
	ByteArrayOutputStreamInit([]any{obj})

	// flush should just return nil
	res := ghelpers.JustReturn([]any{obj})
	if res != nil {
		t.Errorf("Expected flush (JustReturn) to return nil, got %v", res)
	}

	// close should just return nil
	res = ghelpers.JustReturn([]any{obj})
	if res != nil {
		t.Errorf("Expected close (JustReturn) to return nil, got %v", res)
	}
}

func TestLoad_Io_ByteArrayOutputStream(t *testing.T) {
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)

	Load_Io_ByteArrayOutputStream()
	if len(ghelpers.MethodSignatures) == 0 {
		t.Fatal("Expected signatures to be registered")
	}
}

func TestByteArrayOutputStream_WriterAndTrapMethods(t *testing.T) {
	setup()
	obj := object.MakeEmptyObject()
	ByteArrayOutputStreamInit([]any{obj})

	// byteArrayOutputStreamWriter Write, Flush, Close
	writer := &byteArrayOutputStreamWriter{obj: obj}
	n, err := writer.Write([]byte("TestWriter"))
	if err != nil || n != 10 {
		t.Errorf("writer.Write returned n=%d, err=%v", n, err)
	}
	if err := writer.Flush(); err != nil {
		t.Errorf("writer.Flush returned err=%v", err)
	}
	if err := writer.Close(); err != nil {
		t.Errorf("writer.Close returned err=%v", err)
	}

	// ToString with charset name and Charset object
	res := ByteArrayOutputStreamToStringCharsetName([]any{obj, object.StringObjectFromGoString("UTF-8")})
	if sObj, ok := res.(*object.Object); !ok || object.GoStringFromStringObject(sObj) != "TestWriter" {
		t.Errorf("Expected 'TestWriter' for ToStringCharsetName(UTF-8), got %v", res)
	}

	res = ByteArrayOutputStreamToStringCharsetName([]any{obj, object.StringObjectFromGoString("NO-SUCH-CHARSET")})
	if errBlk, isErr := res.(*ghelpers.GErrBlk); !isErr || errBlk.ExceptionType != excNames.UnsupportedEncodingException {
		t.Errorf("Expected UnsupportedEncodingException for unknown charset, got %v", res)
	}

	csCls := "java/nio/charset/Charset"
	isoObj := object.MakeEmptyObjectWithClassName(&csCls)
	isoObj.FieldTable["name"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString("ISO-8859-1")}
	res = ByteArrayOutputStreamToStringCharset([]any{obj, isoObj})
	if sObj, ok := res.(*object.Object); !ok || object.GoStringFromStringObject(sObj) != "TestWriter" {
		t.Errorf("Expected 'TestWriter' for ToStringCharset(ISO-8859-1), got %v", res)
	}

	res = ByteArrayOutputStreamToStringCharset([]any{obj, object.Null})
	if errBlk, isErr := res.(*ghelpers.GErrBlk); !isErr || errBlk.ExceptionType != excNames.NullPointerException {
		t.Errorf("Expected NullPointerException for ToStringCharset(null), got %v", res)
	}

	// Non-ASCII ISO-8859-1 decoding check
	latinObj := object.MakeEmptyObject()
	ByteArrayOutputStreamInit([]any{latinObj})
	ByteArrayOutputStreamWriteInt([]any{latinObj, int64(0xE9)}) // 'é' in ISO-8859-1
	res = ByteArrayOutputStreamToStringCharset([]any{latinObj, isoObj})
	if sObj, ok := res.(*object.Object); !ok || object.GoStringFromStringObject(sObj) != "é" {
		t.Errorf("Expected 'é' for ISO-8859-1 0xE9, got %v", res)
	}

	res = ByteArrayOutputStreamWriteTo([]any{obj, object.Null})
	if _, isErr := res.(*ghelpers.GErrBlk); !isErr {
		t.Errorf("Expected GErrBlk for WriteTo with null out, got %v", res)
	}

	// Null array in writeBytesAll
	res = ByteArrayOutputStreamWriteBytesAll([]any{obj, nil})
	if _, isErr := res.(*ghelpers.GErrBlk); !isErr {
		t.Errorf("Expected NullPointerException for null in writeBytesAll, got %v", res)
	}

	// Invalid initial size -> IllegalArgumentException
	negObj := object.MakeEmptyObject()
	negRes := ByteArrayOutputStreamInit([]any{negObj, int64(-5)})
	if _, isErr := negRes.(*ghelpers.GErrBlk); !isErr {
		t.Errorf("Expected IllegalArgumentException for negative size, got %v", negRes)
	}
}
