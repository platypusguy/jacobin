package javaIo

import (
	"io"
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

// helper to make a generic target object; FileWriter/OutputStreamWriter impls only rely on ghelpers.FilePath/ghelpers.FileHandle fields
func makeEmptyObj() *object.Object {
	return object.MakeEmptyObject()
}

// helper to build a char array object expected by oswWriteCharBuffer ([C as []int64)
func makeCharArray(vals []int64) *object.Object {
	return &object.Object{FieldTable: map[string]object.Field{
		"value": {Ftype: types.CharArray, Fvalue: vals},
	}}
}

func TestFileWriter_Write_OneChar_CharBuffer_StringBuffer(t *testing.T) {
	globals.InitStringPool()

	tmpDir := os.TempDir()
	filePath := filepath.Join(tmpDir, "fw_test1.txt")
	defer os.Remove(filePath)

	// Create FileWriter via String-path constructor (reusing FileOutputStream initializer)
	fw := makeEmptyObj()
	pathStr := object.StringObjectFromGoString(filePath)
	if ret := initFileOutputStreamString([]interface{}{fw, pathStr}); ret != nil {
		t.Fatalf("initFileOutputStreamString error: %v", ret)
	}

	// write(I)V -> 'A'
	if ret := oswWriteOneChar([]interface{}{fw, int64('A')}); ret != nil {
		t.Fatalf("write(I) error: %v", ret)
	}

	// write([CII)V -> write 'B','C'
	chars := makeCharArray([]int64{'B', 'C', 'Z'})
	if ret := oswWriteCharBuffer([]interface{}{fw, chars, int64(0), int64(2)}); ret != nil {
		t.Fatalf("write([CII) error: %v", ret)
	}

	// write(String,II)V -> write "DEF"
	sObj := object.StringObjectFromGoString("DEF")
	if ret := oswWriteString([]interface{}{fw, sObj, int64(0), int64(3)}); ret != nil {
		t.Fatalf("write(String,II) error: %v", ret)
	}

	// flush()V and close()V
	if ret := oswFlush([]interface{}{fw}); ret != nil {
		t.Fatalf("flush error: %v", ret)
	}
	if ret := oswClose([]interface{}{fw}); ret != nil {
		t.Fatalf("close error: %v", ret)
	}

	// Verify content
	content, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("reading file failed: %v", err)
	}
	if string(content) != "ABCDEF" {
		t.Fatalf("file content mismatch: got %q", string(content))
	}
}

func TestFileWriter_Append_Mode(t *testing.T) {
	globals.InitStringPool()

	tmpDir := os.TempDir()
	filePath := filepath.Join(tmpDir, "fw_test2.txt")
	defer os.Remove(filePath)

	// First, create file and write "X"
	fw1 := makeEmptyObj()
	if ret := initFileOutputStreamString([]interface{}{fw1, object.StringObjectFromGoString(filePath)}); ret != nil {
		t.Fatalf("init (create) error: %v", ret)
	}
	_ = oswWriteOneChar([]interface{}{fw1, int64('X')})
	_ = oswClose([]interface{}{fw1})

	// Now reopen with append=true and write "YZ"
	fw2 := makeEmptyObj()
	if ret := initFileOutputStreamStringBoolean([]interface{}{fw2, object.StringObjectFromGoString(filePath), int64(1)}); ret != nil {
		t.Fatalf("init (append) error: %v", ret)
	}
	_ = oswWriteString([]interface{}{fw2, object.StringObjectFromGoString("YZ"), int64(0), int64(2)})
	_ = oswClose([]interface{}{fw2})

	// Verify content is "XYZ"
	content, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if string(content) != "XYZ" {
		t.Fatalf("append content mismatch: got %q", string(content))
	}
}

func TestFileWriter_Write_ParamErrors(t *testing.T) {
	globals.InitStringPool()

	tmpDir := os.TempDir()
	filePath := filepath.Join(tmpDir, "fw_test3.txt")
	defer os.Remove(filePath)

	fw := makeEmptyObj()
	if ret := initFileOutputStreamString([]interface{}{fw, object.StringObjectFromGoString(filePath)}); ret != nil {
		t.Fatalf("init error: %v", ret)
	}

	// oswWriteCharBuffer with invalid (offset,length) -> IndexOutOfBoundsException
	chars := makeCharArray([]int64{'A', 'B'})
	if res := oswWriteCharBuffer([]interface{}{fw, chars, int64(1), int64(5)}); res == nil {
		t.Fatalf("expected error for char buffer bounds")
	} else if geb, ok := res.(*ghelpers.GErrBlk); ok {
		if geb.ExceptionType != excNames.IndexOutOfBoundsException {
			t.Fatalf("expected IndexOutOfBoundsException, got %d", geb.ExceptionType)
		}
	}

	// oswWriteString with invalid (offset,length)
	sObj := object.StringObjectFromGoString("HI")
	if res := oswWriteString([]interface{}{fw, sObj, int64(0), int64(5)}); res == nil {
		t.Fatalf("expected error for string buffer bounds")
	} else if geb, ok := res.(*ghelpers.GErrBlk); ok {
		if geb.ExceptionType != excNames.IndexOutOfBoundsException {
			t.Fatalf("expected IndexOutOfBoundsException, got %d", geb.ExceptionType)
		}
	}

	_ = oswClose([]interface{}{fw})
}

func TestLoad_Io_FileWriter(t *testing.T) {
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)

	Load_Io_FileWriter()

	checks := []struct {
		key   string
		slots int
		fn    func([]interface{}) interface{}
	}{
		{"java/io/FileWriter.<clinit>()V", 0, ghelpers.ClinitGeneric},
		{"java/io/FileWriter.<init>(Ljava/io/File;)V", 1, initFileOutputStreamFile},
		{"java/io/FileWriter.<init>(Ljava/io/File;Z)V", 2, initFileOutputStreamFileBoolean},
		{"java/io/FileWriter.<init>(Ljava/lang/String;)V", 1, initFileOutputStreamString},
		{"java/io/FileWriter.<init>(Ljava/lang/String;Z)V", 2, initFileOutputStreamStringBoolean},
		{"java/io/FileWriter.<init>(Ljava/io/File;Ljava/lang/String;)V", 2, initFileWriterFileCharsetName},
		{"java/io/FileWriter.<init>(Ljava/io/FileDescriptor;)V", 1, initFileWriterFD},
		{"java/io/FileWriter.<init>(Ljava/io/File;Ljava/nio/charset/Charset;)V", 2, initFileWriterFileCharset},
		{"java/io/FileWriter.<init>(Ljava/io/File;Ljava/nio/charset/Charset;Z)V", 3, initFileWriterFileCharsetAppend},
		{"java/io/FileWriter.<init>(Ljava/lang/String;Ljava/nio/charset/Charset;)V", 2, initFileWriterStringCharset},
		{"java/io/FileWriter.<init>(Ljava/lang/String;Ljava/nio/charset/Charset;Z)V", 3, initFileWriterStringCharsetAppend},
		{"java/io/FileWriter.close()V", 0, oswClose},
		{"java/io/FileWriter.flush()V", 0, oswFlush},
		{"java/io/FileWriter.write(I)V", 1, oswWriteOneChar},
		{"java/io/FileWriter.write([CII)V", 3, oswWriteCharBuffer},
		{"java/io/FileWriter.write(Ljava/lang/String;II)V", 3, oswWriteString},
		{"java/io/FileWriter.write(Ljava/lang/String;)V", 1, oswWriteString},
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

func TestFileWriter_Init_FileCharsetName(t *testing.T) {
	globals.InitGlobals("test")
	filePath := filepath.Join(t.TempDir(), "fw_cs_name.txt")

	fw := makeEmptyObj()
	if res := initFileWriterFileCharsetName([]interface{}{fw, makeJavaFileObj(filePath), object.StringObjectFromGoString("utf8")}); res != nil {
		t.Fatalf("initFileWriterFileCharsetName failed: %v", res)
	}
	if cs := object.GoStringFromStringObject(fw.FieldTable["$charsetName"].Fvalue.(*object.Object)); cs != "UTF-8" {
		t.Fatalf("expected canonical UTF-8, got %q", cs)
	}
	_ = oswWriteString([]interface{}{fw, object.StringObjectFromGoString("hello"), int64(0), int64(5)})
	_ = oswClose([]interface{}{fw})

	got, err := os.ReadFile(filePath)
	if err != nil || string(got) != "hello" {
		t.Fatalf("expected %q, got %q (err=%v)", "hello", string(got), err)
	}

	// Error cases
	if geb, ok := initFileWriterFileCharsetName([]interface{}{makeEmptyObj(), object.Null, object.StringObjectFromGoString("UTF-8")}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null File, got %v", geb)
	}
	if geb, ok := initFileWriterFileCharsetName([]interface{}{makeEmptyObj(), makeJavaFileObj(filePath), object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null charsetName, got %v", geb)
	}
	if geb, ok := initFileWriterFileCharsetName([]interface{}{makeEmptyObj(), makeJavaFileObj(filePath), object.StringObjectFromGoString("BOGUS-CS")}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.UnsupportedEncodingException {
		t.Fatalf("expected UnsupportedEncodingException, got %v", geb)
	}
}

func TestFileWriter_Init_FileDescriptor(t *testing.T) {
	globals.InitGlobals("test")

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer r.Close()
	defer w.Close()

	fdCls := "java/io/FileDescriptor"
	fdObj := object.MakeEmptyObjectWithClassName(&fdCls)
	fdObj.FieldTable[ghelpers.FileHandle] = object.Field{Ftype: types.FileHandle, Fvalue: w}

	fw := makeEmptyObj()
	if res := initFileWriterFD([]interface{}{fw, fdObj}); res != nil {
		t.Fatalf("initFileWriterFD failed: %v", res)
	}
	_ = oswWriteString([]interface{}{fw, object.StringObjectFromGoString("pipe!"), int64(0), int64(5)})
	_ = oswClose([]interface{}{fw})

	out, _ := io.ReadAll(r)
	if string(out) != "pipe!" {
		t.Fatalf("expected %q, got %q", "pipe!", string(out))
	}

	// Standard fd=1 (stdout)
	fdOut := object.MakeEmptyObjectWithClassName(&fdCls)
	fdOut.FieldTable["fd"] = object.Field{Ftype: types.Int, Fvalue: int64(1)}
	fwOut := makeEmptyObj()
	if res := initFileWriterFD([]interface{}{fwOut, fdOut}); res != nil {
		t.Fatalf("initFileWriterFD(fd=1) failed: %v", res)
	}
	if fh := fwOut.FieldTable[ghelpers.FileHandle].Fvalue.(*os.File); fh != os.Stdout {
		t.Fatalf("expected os.Stdout, got %v", fh)
	}

	// Error cases
	if geb, ok := initFileWriterFD([]interface{}{makeEmptyObj(), object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null FD, got %v", geb)
	}
	badFD := object.MakeEmptyObjectWithClassName(&fdCls)
	badFD.FieldTable["fd"] = object.Field{Ftype: types.Int, Fvalue: int64(-1)}
	if geb, ok := initFileWriterFD([]interface{}{makeEmptyObj(), badFD}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IOException {
		t.Fatalf("expected IOException for invalid FD, got %v", geb)
	}
}

func TestFileWriter_Init_FileAndStringCharsetAndAppend(t *testing.T) {
	globals.InitGlobals("test")
	dir := t.TempDir()
	csUTF8 := makeTestCharsetObj("UTF-8")

	// File + Charset (overwrite) then File + Charset + append=true
	f1 := filepath.Join(dir, "file_cs.txt")
	fw1 := makeEmptyObj()
	if res := initFileWriterFileCharset([]interface{}{fw1, makeJavaFileObj(f1), csUTF8}); res != nil {
		t.Fatalf("initFileWriterFileCharset failed: %v", res)
	}
	_ = oswWriteString([]interface{}{fw1, object.StringObjectFromGoString("AB"), int64(0), int64(2)})
	_ = oswClose([]interface{}{fw1})

	fw2 := makeEmptyObj()
	if res := initFileWriterFileCharsetAppend([]interface{}{fw2, makeJavaFileObj(f1), csUTF8, types.JavaBoolTrue}); res != nil {
		t.Fatalf("initFileWriterFileCharsetAppend(true) failed: %v", res)
	}
	_ = oswWriteString([]interface{}{fw2, object.StringObjectFromGoString("CD"), int64(0), int64(2)})
	_ = oswClose([]interface{}{fw2})

	if data, err := os.ReadFile(f1); err != nil || string(data) != "ABCD" {
		t.Fatalf("expected %q, got %q (err=%v)", "ABCD", string(data), err)
	}

	// File + Charset + append=false truncates
	fw3 := makeEmptyObj()
	if res := initFileWriterFileCharsetAppend([]interface{}{fw3, makeJavaFileObj(f1), csUTF8, types.JavaBoolFalse}); res != nil {
		t.Fatalf("initFileWriterFileCharsetAppend(false) failed: %v", res)
	}
	_ = oswWriteString([]interface{}{fw3, object.StringObjectFromGoString("Z"), int64(0), int64(1)})
	_ = oswClose([]interface{}{fw3})
	if data, err := os.ReadFile(f1); err != nil || string(data) != "Z" {
		t.Fatalf("expected %q after truncate, got %q (err=%v)", "Z", string(data), err)
	}

	// String + Charset then String + Charset + append=true
	f2 := filepath.Join(dir, "str_cs.txt")
	sw1 := makeEmptyObj()
	if res := initFileWriterStringCharset([]interface{}{sw1, object.StringObjectFromGoString(f2), csUTF8}); res != nil {
		t.Fatalf("initFileWriterStringCharset failed: %v", res)
	}
	_ = oswWriteString([]interface{}{sw1, object.StringObjectFromGoString("12"), int64(0), int64(2)})
	_ = oswClose([]interface{}{sw1})

	sw2 := makeEmptyObj()
	if res := initFileWriterStringCharsetAppend([]interface{}{sw2, object.StringObjectFromGoString(f2), csUTF8, types.JavaBoolTrue}); res != nil {
		t.Fatalf("initFileWriterStringCharsetAppend(true) failed: %v", res)
	}
	_ = oswWriteString([]interface{}{sw2, object.StringObjectFromGoString("34"), int64(0), int64(2)})
	_ = oswClose([]interface{}{sw2})

	if data, err := os.ReadFile(f2); err != nil || string(data) != "1234" {
		t.Fatalf("expected %q, got %q (err=%v)", "1234", string(data), err)
	}

	// Error cases
	if geb, ok := initFileWriterFileCharset([]interface{}{makeEmptyObj(), object.Null, csUTF8}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null File, got %v", geb)
	}
	if geb, ok := initFileWriterFileCharset([]interface{}{makeEmptyObj(), makeJavaFileObj(f1), object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null Charset, got %v", geb)
	}
	if geb, ok := initFileWriterStringCharset([]interface{}{makeEmptyObj(), object.Null, csUTF8}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null fileName, got %v", geb)
	}
	if geb, ok := initFileWriterStringCharsetAppend([]interface{}{makeEmptyObj(), object.StringObjectFromGoString(f2), makeTestCharsetObj("NO-SUCH-CS"), types.JavaBoolTrue}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for unsupported Charset, got %v", geb)
	}
}
