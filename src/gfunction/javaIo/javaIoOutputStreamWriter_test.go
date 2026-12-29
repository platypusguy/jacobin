package javaIo

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

// helper: make an OutputStream-like object that carries ghelpers.FilePath and ghelpers.FileHandle
func makeOutputStreamObjForFile(t *testing.T, filePath string) *object.Object {
	t.Helper()
	// open for write/create/truncate
	fh, err := os.OpenFile(filePath, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o644)
	if err != nil {
		t.Fatalf("failed to open test file: %v", err)
	}
	return &object.Object{FieldTable: map[string]object.Field{
		ghelpers.FilePath:   {Ftype: types.JavaByteArray, Fvalue: object.JavaByteArrayFromGoString(filePath)},
		ghelpers.FileHandle: {Ftype: ghelpers.FileHandle, Fvalue: fh},
	}}
}

func TestOutputStreamWriter_Init_And_WriteOne(t *testing.T) {
	globals.InitStringPool()

	tmpDir := os.TempDir()
	filePath := filepath.Join(tmpDir, "osw_test1.txt")
	defer os.Remove(filePath)

	// underlying OutputStream object
	outStreamObj := makeOutputStreamObjForFile(t, filePath)
	// target OutputStreamWriter object
	target := object.MakeEmptyObject()

	// init(OutputStream)
	if res := initOutputStreamWriter([]interface{}{target, outStreamObj}); res != nil {
		t.Fatalf("initOutputStreamWriter returned error: %v", res)
	}

	// write(int)
	if res := oswWriteOneChar([]interface{}{target, int64('A')}); res != nil {
		t.Fatalf("oswWriteOneChar error: %v", res)
	}

	// flush to ensure persisted
	if res := oswFlush([]interface{}{target}); res != nil {
		t.Fatalf("oswFlush error: %v", res)
	}

	// verify content
	bytes, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(bytes) != "A" {
		t.Fatalf("content mismatch: got %q want %q", string(bytes), "A")
	}

	// close
	if res := oswClose([]interface{}{target}); res != nil {
		t.Fatalf("oswClose error: %v", res)
	}
}

func TestOutputStreamWriter_WriteCharBuffer(t *testing.T) {
	tmpDir := os.TempDir()
	filePath := filepath.Join(tmpDir, "osw_test2.txt")
	defer os.Remove(filePath)

	outStreamObj := makeOutputStreamObjForFile(t, filePath)
	target := object.MakeEmptyObject()

	if res := initOutputStreamWriter([]interface{}{target, outStreamObj}); res != nil {
		t.Fatalf("initOutputStreamWriter returned error: %v", res)
	}

	// prepare char[] as []int64 in an object field "value"
	charVals := []int64{66, 67, 68} // B C D
	bufObj := &object.Object{FieldTable: map[string]object.Field{
		"value": {Ftype: types.IntArray, Fvalue: charVals},
	}}

	if res := oswWriteCharBuffer([]interface{}{target, bufObj, int64(0), int64(3)}); res != nil {
		t.Fatalf("oswWriteCharBuffer error: %v", res)
	}

	bytes, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(bytes) != "BCD" {
		t.Fatalf("content mismatch: got %q want %q", string(bytes), "BCD")
	}

	_ = oswClose([]interface{}{target})
}

func TestOutputStreamWriter_WriteCharBuffer_ParamError(t *testing.T) {
	tmpDir := os.TempDir()
	filePath := filepath.Join(tmpDir, "osw_test3.txt")
	defer os.Remove(filePath)

	outStreamObj := makeOutputStreamObjForFile(t, filePath)
	target := object.MakeEmptyObject()
	if res := initOutputStreamWriter([]interface{}{target, outStreamObj}); res != nil {
		t.Fatalf("initOutputStreamWriter returned error: %v", res)
	}

	// length goes past end of buffer -> expect IndexOutOfBoundsException
	charVals := []int64{1, 2, 3}
	bufObj := &object.Object{FieldTable: map[string]object.Field{
		"value": {Ftype: types.IntArray, Fvalue: charVals},
	}}

	res := oswWriteCharBuffer([]interface{}{target, bufObj, int64(2), int64(4)})
	if res == nil {
		t.Fatalf("expected error for out-of-bounds params")
	}
	if geb, ok := res.(*ghelpers.GErrBlk); ok {
		if geb.ExceptionType != excNames.IndexOutOfBoundsException {
			t.Fatalf("expected IndexOutOfBoundsException, got %d", geb.ExceptionType)
		}
	} else {
		t.Fatalf("expected *ghelpers.GErrBlk, got %T", res)
	}

	_ = oswClose([]interface{}{target})
}

func TestOutputStreamWriter_WriteStringBuffer(t *testing.T) {
	tmpDir := os.TempDir()
	filePath := filepath.Join(tmpDir, "osw_test4.txt")
	defer os.Remove(filePath)

	outStreamObj := makeOutputStreamObjForFile(t, filePath)
	target := object.MakeEmptyObject()
	if res := initOutputStreamWriter([]interface{}{target, outStreamObj}); res != nil {
		t.Fatalf("initOutputStreamWriter returned error: %v", res)
	}

	strObj := object.StringObjectFromGoString("Hello")
	// write subset: "ell"
	if res := oswWriteString([]interface{}{target, strObj, int64(1), int64(3)}); res != nil {
		t.Fatalf("oswWriteString error: %v", res)
	}

	bytes, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(bytes) != "ell" {
		t.Fatalf("content mismatch: got %q want %q", string(bytes), "ell")
	}

	_ = oswClose([]interface{}{target})
}

func TestLoad_Io_OutputStreamWriter(t *testing.T) {
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)

	Load_Io_OutputStreamWriter()

	checks := []struct {
		key   string
		slots int
		fn    func([]interface{}) interface{}
	}{
		{"java/io/OutputStreamWriter.<clinit>()V", 0, ghelpers.ClinitGeneric},
		{"java/io/OutputStreamWriter.<init>(Ljava/io/OutputStream;)V", 1, initOutputStreamWriter},
		{"java/io/OutputStreamWriter.<init>(Ljava/io/OutputStream;Ljava/lang/String;)V", 2, initOutputStreamWriterCharsetName},
		{"java/io/OutputStreamWriter.<init>(Ljava/io/OutputStream;Ljava/nio/charset/Charset;)V", 2, initOutputStreamWriterCharset},
		{"java/io/OutputStreamWriter.<init>(Ljava/io/OutputStream;Ljava/nio/charset/CharsetEncoder;)V", 2, initOutputStreamWriterCharsetEncoder},
		{"java/io/OutputStreamWriter.<init>(Ljava/io/OutputStream;Ljava/nio/charset/CharsetDecoder;)V", 2, initOutputStreamWriterCharsetEncoder},
		{"java/io/OutputStreamWriter.close()V", 0, oswClose},
		{"java/io/OutputStreamWriter.flush()V", 0, oswFlush},
		{"java/io/OutputStreamWriter.getEncoding()Ljava/lang/String;", 0, oswGetEncoding},
		{"java/io/OutputStreamWriter.write(I)V", 1, oswWriteOneChar},
		{"java/io/OutputStreamWriter.write([CII)V", 3, oswWriteCharBuffer},
		{"java/io/OutputStreamWriter.write(Ljava/lang/String;II)V", 3, oswWriteString},
	}

	for _, c := range checks {
		got, ok := ghelpers.MethodSignatures[c.key]
		if !ok {
			t.Fatalf("missing MethodSignatures entry for %s", c.key)
		}
		if got.ParamSlots != c.slots {
			t.Fatalf("%s ParamSlots expected %d, got %d", c.key, c.slots, got.ParamSlots)
		}
		if reflect.ValueOf(got.GFunction).Pointer() != reflect.ValueOf(c.fn).Pointer() {
			t.Fatalf("%s GFunction mismatch", c.key)
		}
	}
}

func TestOutputStreamWriter_Init_ErrorPaths(t *testing.T) {
	tmpDir := os.TempDir()
	filePath := filepath.Join(tmpDir, "osw_test_init_errs.txt")
	defer os.Remove(filePath)

	outStreamObj := makeOutputStreamObjForFile(t, filePath)
	target := object.MakeEmptyObject()

	// missing FilePath
	streamMissingPath := &object.Object{FieldTable: map[string]object.Field{
		ghelpers.FileHandle: outStreamObj.FieldTable[ghelpers.FileHandle],
	}}
	res1 := initOutputStreamWriter([]interface{}{target, streamMissingPath})
	if res1 == nil {
		t.Fatalf("expected error for missing FilePath")
	}

	// missing FileHandle
	streamMissingHandle := &object.Object{FieldTable: map[string]object.Field{
		ghelpers.FilePath: outStreamObj.FieldTable[ghelpers.FilePath],
	}}
	res2 := initOutputStreamWriter([]interface{}{target, streamMissingHandle})
	if res2 == nil {
		t.Fatalf("expected error for missing FileHandle")
	}

	// wrong type for FileHandle
	streamBadHandleType := &object.Object{FieldTable: map[string]object.Field{
		ghelpers.FilePath:   outStreamObj.FieldTable[ghelpers.FilePath],
		ghelpers.FileHandle: {Ftype: ghelpers.FileHandle, Fvalue: "not-a-file"},
	}}
	res3 := initOutputStreamWriter([]interface{}{target, streamBadHandleType})
	if res3 == nil {
		t.Fatalf("expected error for non-*os.File handle")
	}

	// Bad argument to oswWriteOneChar
	_ = initOutputStreamWriter([]interface{}{target, outStreamObj})
	res4 := oswWriteOneChar([]interface{}{target, "bad-int"})
	if res4 == nil {
		t.Fatalf("expected error for non-int64 char in oswWriteOneChar")
	}

	// Close then close/flush
	_ = oswClose([]interface{}{target})
	if res := oswClose([]interface{}{target}); res == nil {
		t.Fatalf("expected error when closing already closed stream")
	}
	if res := oswFlush([]interface{}{target}); res == nil {
		t.Fatalf("expected error when flushing closed stream")
	}
}

func TestOutputStreamWriter_Init_Charset_Encoder_And_GetEncoding(t *testing.T) {
	globals.InitGlobals("test")
	dir := t.TempDir()

	// 1. <init>(OutputStream, String charsetName) + getEncoding()
	f1 := filepath.Join(dir, "osw_cs1.txt")
	out1 := makeOutputStreamObjForFile(t, f1)
	w1 := object.MakeEmptyObject()
	if res := initOutputStreamWriterCharsetName([]interface{}{w1, out1, object.StringObjectFromGoString("latin1")}); res != nil {
		t.Fatalf("initOutputStreamWriterCharsetName failed: %v", res)
	}
	enc1 := oswGetEncoding([]interface{}{w1}).(*object.Object)
	if got := object.GoStringFromStringObject(enc1); got != "ISO-8859-1" {
		t.Fatalf("expected ISO-8859-1, got %q", got)
	}
	_ = oswWriteString([]interface{}{w1, object.StringObjectFromGoString("OK"), int64(0), int64(2)})
	_ = oswClose([]interface{}{w1})

	// After close, getEncoding() returns null per JDK spec
	if encClosed := oswGetEncoding([]interface{}{w1}); encClosed != object.Null {
		t.Fatalf("expected object.Null after close, got %v", encClosed)
	}
	if data, err := os.ReadFile(f1); err != nil || string(data) != "OK" {
		t.Fatalf("expected %q, got %q (err=%v)", "OK", string(data), err)
	}

	// 2. <init>(OutputStream, Charset) using value-field PrintStream (like System.out)
	f2 := filepath.Join(dir, "osw_cs2.txt")
	fh2, err := os.Create(f2)
	if err != nil {
		t.Fatalf("os.Create: %v", err)
	}
	out2 := object.MakeOneFieldObject(types.ClassNamePrintStream, "value", types.FileHandle, fh2)
	w2 := object.MakeEmptyObject()
	csObj := makeTestCharsetObj("UTF-16BE")
	if res := initOutputStreamWriterCharset([]interface{}{w2, out2, csObj}); res != nil {
		t.Fatalf("initOutputStreamWriterCharset failed: %v", res)
	}
	enc2 := oswGetEncoding([]interface{}{w2}).(*object.Object)
	if got := object.GoStringFromStringObject(enc2); got != "UTF-16BE" {
		t.Fatalf("expected UTF-16BE, got %q", got)
	}
	_ = oswClose([]interface{}{w2})

	// 3. <init>(OutputStream, CharsetEncoder)
	f3 := filepath.Join(dir, "osw_cs3.txt")
	out3 := makeOutputStreamObjForFile(t, f3)
	w3 := object.MakeEmptyObject()
	encCls := "java/nio/charset/CharsetEncoder"
	encObj := object.MakeEmptyObjectWithClassName(&encCls)
	encObj.FieldTable["charset"] = object.Field{Ftype: "Ljava/nio/charset/Charset;", Fvalue: makeTestCharsetObj("US-ASCII")}
	if res := initOutputStreamWriterCharsetEncoder([]interface{}{w3, out3, encObj}); res != nil {
		t.Fatalf("initOutputStreamWriterCharsetEncoder failed: %v", res)
	}
	enc3 := oswGetEncoding([]interface{}{w3}).(*object.Object)
	if got := object.GoStringFromStringObject(enc3); got != "US-ASCII" {
		t.Fatalf("expected US-ASCII, got %q", got)
	}
	_ = oswClose([]interface{}{w3})

	// 4. Default <init>(OutputStream) -> getEncoding() returns default charset ("UTF-8")
	f4 := filepath.Join(dir, "osw_cs4.txt")
	out4 := makeOutputStreamObjForFile(t, f4)
	w4 := object.MakeEmptyObject()
	if res := initOutputStreamWriter([]interface{}{w4, out4}); res != nil {
		t.Fatalf("initOutputStreamWriter failed: %v", res)
	}
	enc4 := oswGetEncoding([]interface{}{w4}).(*object.Object)
	got := object.GoStringFromStringObject(enc4)
	expected := "UTF-8"
	if runtime.GOOS == "windows" {
		expected = "windows-1252"
	}
	if got != expected {
		t.Fatalf("expected default %s, got %q", expected, got)
	}
	_ = oswClose([]interface{}{w4})

	// Error cases
	fErr := filepath.Join(dir, "osw_err.txt")
	outErr := makeOutputStreamObjForFile(t, fErr)
	defer func() { _ = outErr.FieldTable[ghelpers.FileHandle].Fvalue.(*os.File).Close() }()

	if geb, ok := initOutputStreamWriterCharsetName([]interface{}{object.MakeEmptyObject(), object.Null, object.StringObjectFromGoString("UTF-8")}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null OutputStream, got %v", geb)
	}
	if geb, ok := initOutputStreamWriterCharsetName([]interface{}{object.MakeEmptyObject(), outErr, object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null charsetName, got %v", geb)
	}
	if geb, ok := initOutputStreamWriterCharsetName([]interface{}{object.MakeEmptyObject(), outErr, object.StringObjectFromGoString("NO-SUCH-CS")}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.UnsupportedEncodingException {
		t.Fatalf("expected UnsupportedEncodingException, got %v", geb)
	}
	if geb, ok := initOutputStreamWriterCharset([]interface{}{object.MakeEmptyObject(), outErr, object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null Charset, got %v", geb)
	}
	if geb, ok := initOutputStreamWriterCharsetEncoder([]interface{}{object.MakeEmptyObject(), outErr, object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null CharsetEncoder, got %v", geb)
	}
	badEnc := object.MakeEmptyObjectWithClassName(&encCls)
	badEnc.FieldTable["charset"] = object.Field{Ftype: "Ljava/nio/charset/Charset;", Fvalue: makeTestCharsetObj("NO-SUCH-CS")}
	if geb, ok := initOutputStreamWriterCharsetEncoder([]interface{}{object.MakeEmptyObject(), outErr, badEnc}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for unsupported encoder charset, got %v", geb)
	}
	if geb, ok := oswGetEncoding([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null receiver in getEncoding, got %v", geb)
	}
}
