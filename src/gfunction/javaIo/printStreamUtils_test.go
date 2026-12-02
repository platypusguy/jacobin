package javaIo

import (
	"bytes"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"testing"
)

func TestResolvePrintStreamWriter(t *testing.T) {
	globals.InitGlobals("test")
	buf := new(bytes.Buffer)
	for _, field := range []string{"value", ghelpers.FileHandle} {
		t.Run(field, func(t *testing.T) {
			stream := object.MakeOneFieldObject(types.ClassNamePrintStream, field, types.Ref, buf)
			writer, ok := GetPrintStreamWriter(stream)
			if !ok || writer != buf {
				t.Fatalf("writer = %v, %v; want buffer", writer, ok)
			}
		})
	}
	stream := object.MakeEmptyObjectWithClassName(&types.ClassNamePrintStream)
	stream.FieldTable["out"] = object.Field{Ftype: types.Ref, Fvalue: stream}
	if _, ok := GetPrintStreamWriter(stream); ok {
		t.Fatal("cyclic stream resolved to a writer")
	}
}

func TestResolvePrintStreamWriterWrappers(t *testing.T) {
	globals.InitGlobals("test")
	buf := new(bytes.Buffer)
	leaf := object.MakeOneFieldObject(types.ClassNamePrintStream, ghelpers.FileHandle, types.Ref, buf)
	for _, field := range []string{"value", "out"} {
		t.Run(field, func(t *testing.T) {
			wrapped := object.MakeOneFieldObject(types.ClassNamePrintStream, field, types.Ref, leaf)
			writer, ok := GetPrintStreamWriter(wrapped)
			if !ok || writer != buf {
				t.Fatalf("writer = %v, %v; want buffer", writer, ok)
			}
		})
	}

	wrapped := leaf
	for i := 0; i < maxWrapDepth; i++ {
		wrapped = object.MakeOneFieldObject(types.ClassNamePrintStream, "out", types.Ref, wrapped)
	}
	if writer, ok := GetPrintStreamWriter(wrapped); !ok || writer != buf {
		t.Fatalf("writer at maximum depth = %v, %v; want buffer", writer, ok)
	}
	wrapped = object.MakeOneFieldObject(types.ClassNamePrintStream, "out", types.Ref, wrapped)
	if writer, ok := GetPrintStreamWriter(wrapped); ok || writer != nil {
		t.Fatalf("writer beyond maximum depth = %v, %v; want nil, false", writer, ok)
	}
}

func TestResolvePrintStreamWriterInvalid(t *testing.T) {
	globals.InitGlobals("test")
	var nilObject *object.Object
	for _, tc := range []struct {
		name string
		arg  any
	}{
		{"nil", nil},
		{"typed nil", nilObject},
		{"raw writer", new(bytes.Buffer)},
		{"empty object", object.MakeEmptyObject()},
		{"invalid field", object.MakeOneFieldObject(types.ClassNamePrintStream, "value", types.Ref, 42)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if writer, ok := GetPrintStreamWriter(tc.arg); ok || writer != nil {
				t.Fatalf("writer = %v, %v; want nil, false", writer, ok)
			}
		})
	}
}

func TestResolveByteArrayOutputStreamWriter(t *testing.T) {
	globals.InitGlobals("test")
	class := "java/io/ByteArrayOutputStream"
	stream := object.MakeEmptyObjectWithClassName(&class)
	if writer, ok := GetPrintStreamWriter(stream); ok || writer != nil {
		t.Fatalf("uninitialized writer = %v, %v; want nil, false", writer, ok)
	}
	stream.FieldTable["buf"] = object.Field{Ftype: "[B", Fvalue: make([]types.JavaByte, 1)}
	if writer, ok := GetPrintStreamWriter(stream); ok || writer != nil {
		t.Fatalf("writer without count = %v, %v; want nil, false", writer, ok)
	}
	stream.FieldTable["count"] = object.Field{Ftype: "I", Fvalue: int64(0)}
	writer, ok := GetPrintStreamWriter(stream)
	if !ok {
		t.Fatal("initialized byte array stream did not resolve")
	}
	if n, err := writer.Write([]byte("abc")); n != 3 || err != nil {
		t.Fatalf("Write = %d, %v; want 3, nil", n, err)
	}
	if count := stream.FieldTable["count"].Fvalue; count != int64(3) {
		t.Fatalf("count = %v; want 3", count)
	}
	if got := object.GoStringFromJavaByteArray(stream.FieldTable["buf"].Fvalue.([]types.JavaByte)[:3]); got != "abc" {
		t.Fatalf("buffer = %q; want abc", got)
	}
}

func TestPrintStringUtils(t *testing.T) {
	globals.InitGlobals("test")
	buf := new(bytes.Buffer)
	stream := object.MakeOneFieldObject(types.ClassNamePrintStream, "value", types.Ref, buf)
	for _, tc := range []struct {
		name    string
		arg     any
		newline bool
		want    string
	}{
		{"null", (*object.Object)(nil), false, "null"},
		{"bytes", object.MakeOneFieldObject("java/lang/String", "value", types.Ref, []byte("abc")), true, "abc\n"},
		{"java bytes", object.MakeOneFieldObject("java/lang/String", "value", types.Ref, []types.JavaByte{'x', 'y'}), false, "xy"},
		{"nil value", object.MakeOneFieldObject("java/lang/String", "value", types.Ref, nil), false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			buf.Reset()
			if result := _printString([]any{stream, tc.arg}, tc.newline); result != nil {
				t.Fatalf("_printString returned %v", result)
			}
			if got := buf.String(); got != tc.want {
				t.Fatalf("output = %q; want %q", got, tc.want)
			}
		})
	}
	for _, arg := range []any{42, object.MakeEmptyObject(), object.MakeOneFieldObject("java/lang/String", "value", types.Ref, 42)} {
		result := _printString([]any{stream, arg}, false)
		if err, ok := result.(*ghelpers.GErrBlk); !ok || err.ExceptionType != excNames.IllegalArgumentException {
			t.Errorf("invalid argument %T: got %v; want IllegalArgumentException", arg, result)
		}
	}
}
