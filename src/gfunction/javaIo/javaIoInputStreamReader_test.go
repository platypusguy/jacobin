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
	"testing"
)

// helper: make an InputStream-like object that carries ghelpers.FilePath and ghelpers.FileHandle for reading
func makeInputStreamObjForFile(t *testing.T, filePath string) *object.Object {
	t.Helper()
	fh, err := os.Open(filePath)
	if err != nil {
		t.Fatalf("failed to open file for reading: %v", err)
	}
	return &object.Object{FieldTable: map[string]object.Field{
		ghelpers.FilePath:   {Ftype: types.JavaByteArray, Fvalue: object.JavaByteArrayFromGoString(filePath)},
		ghelpers.FileHandle: {Ftype: ghelpers.FileHandle, Fvalue: fh},
	}}
}

func TestInputStreamReader_Init_And_ReadOne_And_EOF(t *testing.T) {
	globals.InitStringPool()

	tmpDir := os.TempDir()
	filePath := filepath.Join(tmpDir, "isr_test1.txt")
	content := []byte("ABC")
	if err := os.WriteFile(filePath, content, 0o644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}
	defer os.Remove(filePath)

	inStreamObj := makeInputStreamObjForFile(t, filePath)
	target := object.MakeEmptyObject()

	if res := inputStreamReaderInit([]interface{}{target, inStreamObj}); res != nil {
		t.Fatalf("inputStreamReaderInit returned error: %v", res)
	}

	// Read 'A'
	if v := isrReadOneChar([]interface{}{target}); v == nil {
		t.Fatalf("isrReadOneChar returned nil")
	} else if v.(int64) != int64('A') {
		t.Fatalf("got %d want %d", v.(int64), int64('A'))
	}
	// Read 'B'
	if v := isrReadOneChar([]interface{}{target}); v.(int64) != int64('B') {
		t.Fatalf("unexpected second char: %d", v.(int64))
	}
	// Read 'C'
	if v := isrReadOneChar([]interface{}{target}); v.(int64) != int64('C') {
		t.Fatalf("unexpected third char: %d", v.(int64))
	}
	// Next read -> EOF (-1)
	if v := isrReadOneChar([]interface{}{target}); v.(int64) != int64(-1) {
		t.Fatalf("expected -1 at EOF, got %d", v.(int64))
	}
}

func TestInputStreamReader_ReadCharBufferSubset(t *testing.T) {
	tmpDir := os.TempDir()
	filePath := filepath.Join(tmpDir, "isr_test2.txt")
	content := []byte("HELLO")
	if err := os.WriteFile(filePath, content, 0o644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}
	defer os.Remove(filePath)

	inStreamObj := makeInputStreamObjForFile(t, filePath)
	target := object.MakeEmptyObject()
	if res := inputStreamReaderInit([]interface{}{target, inStreamObj}); res != nil {
		t.Fatalf("inputStreamReaderInit returned error: %v", res)
	}

	// dest buffer of size 8
	dest := make([]int64, 8)
	bufObj := &object.Object{FieldTable: map[string]object.Field{
		"value": {Ftype: types.IntArray, Fvalue: dest},
	}}

	// read 3 bytes into offset 2
	v := isrReadCharBufferSubset([]interface{}{target, bufObj, int64(2), int64(3)})
	if v == nil {
		t.Fatalf("expected count, got nil")
	}
	if n := v.(int64); n != 3 {
		t.Fatalf("expected 3 bytes read, got %d", n)
	}
	// verify positions 2..4 are 'H','E','L'
	got := bufObj.FieldTable["value"].Fvalue.([]int64)
	if got[2] != int64('H') || got[3] != int64('E') || got[4] != int64('L') {
		t.Fatalf("buffer contents incorrect: %+v", got)
	}
}

func TestInputStreamReader_ReadCharBufferSubset_ParamError(t *testing.T) {
	tmpDir := os.TempDir()
	filePath := filepath.Join(tmpDir, "isr_test3.txt")
	if err := os.WriteFile(filePath, []byte("12345"), 0o644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}
	defer os.Remove(filePath)

	inStreamObj := makeInputStreamObjForFile(t, filePath)
	target := object.MakeEmptyObject()
	if res := inputStreamReaderInit([]interface{}{target, inStreamObj}); res != nil {
		t.Fatalf("inputStreamReaderInit returned error: %v", res)
	}

	dest := make([]int64, 5)
	bufObj := &object.Object{FieldTable: map[string]object.Field{
		"value": {Ftype: types.IntArray, Fvalue: dest},
	}}

	res := isrReadCharBufferSubset([]interface{}{target, bufObj, int64(4), int64(3)})
	if res == nil {
		t.Fatalf("expected error for OOB params")
	}
	if geb, ok := res.(*ghelpers.GErrBlk); ok {
		if geb.ExceptionType != excNames.IndexOutOfBoundsException {
			t.Fatalf("expected IndexOutOfBoundsException, got %d", geb.ExceptionType)
		}
	} else {
		t.Fatalf("expected *ghelpers.GErrBlk, got %T", res)
	}
}

func TestInputStreamReader_Ready_And_Close(t *testing.T) {
	tmpDir := os.TempDir()
	filePath := filepath.Join(tmpDir, "isr_test4.txt")
	if err := os.WriteFile(filePath, []byte("X"), 0o644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}
	defer os.Remove(filePath)

	inStreamObj := makeInputStreamObjForFile(t, filePath)
	target := object.MakeEmptyObject()
	if res := inputStreamReaderInit([]interface{}{target, inStreamObj}); res != nil {
		t.Fatalf("inputStreamReaderInit returned error: %v", res)
	}

	// ready([reader, inputStream]) should return 1 for open handle
	if v := isrReady([]interface{}{target, inStreamObj}); v.(int64) != 1 {
		t.Fatalf("expected ready==1, got %d", v.(int64))
	}

	// close underlying handle to provoke not-ready
	fh := inStreamObj.FieldTable[ghelpers.FileHandle].Fvalue.(*os.File)
	_ = fh.Close()
	if v := isrReady([]interface{}{target, inStreamObj}); v.(int64) != 0 {
		t.Fatalf("expected ready==0 after closing handle, got %d", v.(int64))
	}

	// also test isrClose closes the reader's own handle (copied during init)
	// re-open for close test
	inStreamObj = makeInputStreamObjForFile(t, filePath)
	target = object.MakeEmptyObject()
	if res := inputStreamReaderInit([]interface{}{target, inStreamObj}); res != nil {
		t.Fatalf("inputStreamReaderInit returned error: %v", res)
	}
	if res := isrClose([]interface{}{target}); res != nil {
		t.Fatalf("isrClose returned error: %v", res)
	}
	// second close on same os.File should fail at Go level; verify by trying to close again
	fh2 := target.FieldTable[ghelpers.FileHandle].Fvalue.(*os.File)
	if err := fh2.Close(); err == nil {
		t.Fatalf("expected error on closing already closed file, got nil")
	}
}

func TestLoad_Io_InputStreamReader(t *testing.T) {
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)

	Load_Io_InputStreamReader()

	checks := []struct {
		key   string
		slots int
		fn    func([]interface{}) interface{}
	}{
		{"java/io/InputStreamReader.<clinit>()V", 0, ghelpers.ClinitGeneric},
		{"java/io/InputStreamReader.<init>(Ljava/io/InputStream;)V", 1, inputStreamReaderInit},
		{"java/io/InputStreamReader.<init>(Ljava/io/InputStream;Ljava/lang/String;)V", 2, inputStreamReaderInitCharsetName},
		{"java/io/InputStreamReader.<init>(Ljava/io/InputStream;Ljava/nio/charset/Charset;)V", 2, inputStreamReaderInitCharset},
		{"java/io/InputStreamReader.<init>(Ljava/io/InputStream;Ljava/nio/charset/CharsetDecoder;)V", 2, inputStreamReaderInitCharsetDecoder},
		{"java/io/InputStreamReader.close()V", 0, isrClose},
		{"java/io/InputStreamReader.getEncoding()Ljava/lang/String;", 0, ghelpers.ReturnCharsetName},
		{"java/io/InputStreamReader.read()I", 0, isrReadOneChar},
		{"java/io/InputStreamReader.read([CII)I", 3, isrReadCharBufferSubset},
		{"java/io/InputStreamReader.ready()Z", 0, isrReady},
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

func TestInputStreamReader_Init_ErrorPaths(t *testing.T) {
	tmpDir := os.TempDir()
	filePath := filepath.Join(tmpDir, "isr_test_init_errs.txt")
	if err := os.WriteFile(filePath, []byte("test"), 0o644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}
	defer os.Remove(filePath)

	inStreamObj := makeInputStreamObjForFile(t, filePath)
	target := object.MakeEmptyObject()

	// missing FilePath
	streamMissingPath := &object.Object{FieldTable: map[string]object.Field{
		ghelpers.FileHandle: inStreamObj.FieldTable[ghelpers.FileHandle],
	}}
	res1 := inputStreamReaderInit([]interface{}{target, streamMissingPath})
	if res1 == nil {
		t.Fatalf("expected error for missing FilePath")
	}

	// missing FileHandle
	streamMissingHandle := &object.Object{FieldTable: map[string]object.Field{
		ghelpers.FilePath: inStreamObj.FieldTable[ghelpers.FilePath],
	}}
	res2 := inputStreamReaderInit([]interface{}{target, streamMissingHandle})
	if res2 == nil {
		t.Fatalf("expected error for missing FileHandle")
	}

	// wrong type for FileHandle
	streamBadHandleType := &object.Object{FieldTable: map[string]object.Field{
		ghelpers.FilePath:   inStreamObj.FieldTable[ghelpers.FilePath],
		ghelpers.FileHandle: {Ftype: ghelpers.FileHandle, Fvalue: "not-a-file"},
	}}
	res3 := inputStreamReaderInit([]interface{}{target, streamBadHandleType})
	if res3 == nil {
		t.Fatalf("expected error for non-*os.File handle")
	}

	// Close error path
	_ = inputStreamReaderInit([]interface{}{target, inStreamObj})
	_ = isrClose([]interface{}{target})
	if res := isrClose([]interface{}{target}); res == nil {
		t.Fatalf("expected error closing already closed reader")
	}
}

func TestInputStreamReader_Init_CharsetName_Charset_Decoder(t *testing.T) {
	globals.InitGlobals("test")

	filePath := filepath.Join(t.TempDir(), "isr_cs_test.txt")
	if err := os.WriteFile(filePath, []byte("XYZ"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	// 1. <init>(InputStream, String charsetName)
	in1 := makeInputStreamObjForFile(t, filePath)
	t1 := object.MakeEmptyObject()
	if res := inputStreamReaderInitCharsetName([]interface{}{t1, in1, object.StringObjectFromGoString("latin1")}); res != nil {
		t.Fatalf("inputStreamReaderInitCharsetName failed: %v", res)
	}
	if cs := object.GoStringFromStringObject(t1.FieldTable["$charsetName"].Fvalue.(*object.Object)); cs != "ISO-8859-1" {
		t.Fatalf("expected ISO-8859-1, got %q", cs)
	}
	if ch := isrReadOneChar([]interface{}{t1}); ch != int64('X') {
		t.Fatalf("expected 'X', got %v", ch)
	}
	_ = isrClose([]interface{}{t1})

	// 2. <init>(InputStream, Charset) using value-field FileInputStream (like System.in)
	fh2, err := os.Open(filePath)
	if err != nil {
		t.Fatalf("os.Open: %v", err)
	}
	in2 := object.MakeOneFieldObject(types.ClassNameFileInputStream, "value", types.FileHandle, fh2)
	t2 := object.MakeEmptyObject()
	csObj := makeTestCharsetObj("UTF-8")
	if res := inputStreamReaderInitCharset([]interface{}{t2, in2, csObj}); res != nil {
		t.Fatalf("inputStreamReaderInitCharset failed: %v", res)
	}
	if t2.FieldTable["charset"].Fvalue != csObj {
		t.Fatalf("expected charset field to match csObj")
	}
	if ch := isrReadOneChar([]interface{}{t2}); ch != int64('X') {
		t.Fatalf("expected 'X', got %v", ch)
	}
	_ = isrClose([]interface{}{t2})

	// 3. <init>(InputStream, CharsetDecoder)
	in3 := makeInputStreamObjForFile(t, filePath)
	t3 := object.MakeEmptyObject()
	decCls := "java/nio/charset/CharsetDecoder"
	decObj := object.MakeEmptyObjectWithClassName(&decCls)
	decObj.FieldTable["charset"] = object.Field{Ftype: "Ljava/nio/charset/Charset;", Fvalue: makeTestCharsetObj("US-ASCII")}
	if res := inputStreamReaderInitCharsetDecoder([]interface{}{t3, in3, decObj}); res != nil {
		t.Fatalf("inputStreamReaderInitCharsetDecoder failed: %v", res)
	}
	if t3.FieldTable["decoder"].Fvalue != decObj {
		t.Fatalf("expected decoder field to match decObj")
	}
	if cs := object.GoStringFromStringObject(t3.FieldTable["$charsetName"].Fvalue.(*object.Object)); cs != "US-ASCII" {
		t.Fatalf("expected US-ASCII, got %q", cs)
	}
	if ch := isrReadOneChar([]interface{}{t3}); ch != int64('X') {
		t.Fatalf("expected 'X', got %v", ch)
	}
	_ = isrClose([]interface{}{t3})

	// Error cases
	inErr := makeInputStreamObjForFile(t, filePath)
	defer func() { _ = inErr.FieldTable[ghelpers.FileHandle].Fvalue.(*os.File).Close() }()

	if geb, ok := inputStreamReaderInitCharsetName([]interface{}{object.MakeEmptyObject(), object.Null, object.StringObjectFromGoString("UTF-8")}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null InputStream, got %v", geb)
	}
	if geb, ok := inputStreamReaderInitCharsetName([]interface{}{object.MakeEmptyObject(), inErr, object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null charsetName, got %v", geb)
	}
	if geb, ok := inputStreamReaderInitCharsetName([]interface{}{object.MakeEmptyObject(), inErr, object.StringObjectFromGoString("NO-SUCH-CS")}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.UnsupportedEncodingException {
		t.Fatalf("expected UnsupportedEncodingException, got %v", geb)
	}
	if geb, ok := inputStreamReaderInitCharset([]interface{}{object.MakeEmptyObject(), inErr, object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null Charset, got %v", geb)
	}
	if geb, ok := inputStreamReaderInitCharsetDecoder([]interface{}{object.MakeEmptyObject(), inErr, object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null CharsetDecoder, got %v", geb)
	}
	badDec := object.MakeEmptyObjectWithClassName(&decCls)
	badDec.FieldTable["charset"] = object.Field{Ftype: "Ljava/nio/charset/Charset;", Fvalue: makeTestCharsetObj("NO-SUCH-CS")}
	if geb, ok := inputStreamReaderInitCharsetDecoder([]interface{}{object.MakeEmptyObject(), inErr, badDec}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for unsupported decoder charset, got %v", geb)
	}
}
