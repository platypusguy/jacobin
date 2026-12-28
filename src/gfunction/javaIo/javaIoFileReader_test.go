package javaIo

import (
	"bytes"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unicode/utf16"
)

// helper to create a java/io/File-like object carrying ghelpers.FilePath bytes
func makeJavaFileObj(path string) *object.Object {
	return &object.Object{FieldTable: map[string]object.Field{
		ghelpers.FilePath: {Ftype: types.JavaByteArray, Fvalue: object.JavaByteArrayFromGoString(path)},
	}}
}

// helper to make an empty target object (FileReader target)
func makeTargetObj() *object.Object { return object.MakeEmptyObject() }

func TestFileReader_Init_WithFile_Success_And_Read(t *testing.T) {
	globals.InitStringPool()

	// Prepare a temp file with known content
	tmpDir := os.TempDir()
	filePath := filepath.Join(tmpDir, "fr_test1.txt")
	content := []byte("Hello, FileReader!")
	if err := os.WriteFile(filePath, content, 0o644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}
	defer os.Remove(filePath)

	fileObj := makeJavaFileObj(filePath)
	target := makeTargetObj()

	// Call constructor that takes a File object
	res := initFileReader([]interface{}{target, fileObj})
	if res != nil {
		t.Fatalf("initFileReader returned error: %v", res)
	}

	// Verify ghelpers.FilePath copied
	gotPathBytes := target.FieldTable[ghelpers.FilePath].Fvalue.([]types.JavaByte)
	if string(object.GoByteArrayFromJavaByteArray(gotPathBytes)) != filePath {
		t.Fatalf("ghelpers.FilePath not copied correctly")
	}

	// Verify we can read via the stored file handle
	fh, ok := target.FieldTable[ghelpers.FileHandle].Fvalue.(*os.File)
	if !ok || fh == nil {
		t.Fatalf("ghelpers.FileHandle is not *os.File: %T", target.FieldTable[ghelpers.FileHandle].Fvalue)
	}
	// Read a few bytes and compare to content
	buf := make([]byte, len(content))
	n, err := fh.ReadAt(buf, 0)
	if err != nil && err.Error() != "EOF" { // ReadAt may return EOF exactly at end
		if n == 0 {
			t.Fatalf("reading from FileReader handle failed: %v", err)
		}
	}
	if string(buf[:n]) != string(content[:n]) {
		t.Fatalf("read content mismatch: got %q want prefix of %q", string(buf[:n]), string(content))
	}
	// Close the handle opened by FileReader
	_ = fh.Close()
}

func TestFileReader_Init_WithString_Success_And_Read(t *testing.T) {
	globals.InitStringPool()

	tmpDir := os.TempDir()
	filePath := filepath.Join(tmpDir, "fr_test2.txt")
	content := []byte("Another read!")
	if err := os.WriteFile(filePath, content, 0o644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}
	defer os.Remove(filePath)

	target := makeTargetObj()
	pathObj := object.StringObjectFromGoString(filePath)

	res := initFileReaderString([]interface{}{target, pathObj})
	if res != nil {
		t.Fatalf("initFileReaderString returned error: %v", res)
	}

	// Verify ghelpers.FilePath set on target
	if target.FieldTable[ghelpers.FilePath].Ftype != types.JavaByteArray {
		t.Fatalf("ghelpers.FilePath field type unexpected: %v", target.FieldTable[ghelpers.FilePath].Ftype)
	}

	// Verify handle is usable
	fh, ok := target.FieldTable[ghelpers.FileHandle].Fvalue.(*os.File)
	if !ok || fh == nil {
		t.Fatalf("ghelpers.FileHandle is not *os.File: %T", target.FieldTable[ghelpers.FileHandle].Fvalue)
	}
	b := make([]byte, len(content))
	n, err := fh.ReadAt(b, 0)
	if err != nil && err.Error() != "EOF" {
		if n == 0 {
			t.Fatalf("reading from handle failed: %v", err)
		}
	}
	if string(b[:n]) != string(content[:n]) {
		t.Fatalf("content mismatch: got %q want prefix of %q", string(b[:n]), string(content))
	}
	_ = fh.Close()
}

func TestFileReader_Error_Cases(t *testing.T) {
	globals.InitStringPool()

	// Missing ghelpers.FilePath on File object -> InvalidTypeException
	badFileObj := object.MakeEmptyObject()
	target := makeTargetObj()
	if res := initFileReader([]interface{}{target, badFileObj}); res == nil {
		t.Fatalf("expected error for missing ghelpers.FilePath field")
	} else if geb, ok := res.(*ghelpers.GErrBlk); ok {
		if geb.ExceptionType != excNames.InvalidTypeException {
			t.Fatalf("expected InvalidTypeException, got %d", geb.ExceptionType)
		}
	}

	// Nonexistent file via File parameter -> FileNotFoundException
	target2 := makeTargetObj()
	nfPath := filepath.Join(os.TempDir(), "fr_no_such_file.txt")
	nfFileObj := makeJavaFileObj(nfPath)
	if res := initFileReader([]interface{}{target2, nfFileObj}); res == nil {
		t.Fatalf("expected FileNotFoundException for nonexistent file (File)")
	} else if geb, ok := res.(*ghelpers.GErrBlk); ok {
		if geb.ExceptionType != excNames.FileNotFoundException {
			t.Fatalf("expected FileNotFoundException, got %d", geb.ExceptionType)
		}
	}

	// Nonexistent file via String parameter -> FileNotFoundException
	target3 := makeTargetObj()
	if res := initFileReaderString([]interface{}{target3, object.StringObjectFromGoString(nfPath)}); res == nil {
		t.Fatalf("expected FileNotFoundException for nonexistent file (String)")
	} else if geb, ok := res.(*ghelpers.GErrBlk); ok {
		if geb.ExceptionType != excNames.FileNotFoundException {
			t.Fatalf("expected FileNotFoundException, got %d", geb.ExceptionType)
		}
	}
}

func TestLoad_Io_FileReader(t *testing.T) {
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)

	Load_Io_FileReader()

	checks := []struct {
		key   string
		slots int
		fn    func([]interface{}) interface{}
	}{
		{"java/io/FileReader.<clinit>()V", 0, ghelpers.ClinitGeneric},
		{"java/io/FileReader.<init>(Ljava/io/File;)V", 1, initFileReader},
		{"java/io/FileReader.<init>(Ljava/lang/String;)V", 1, initFileReaderString},
		{"java/io/FileReader.<init>(Ljava/io/FileDescriptor;)V", 1, initFileReaderFD},
		{"java/io/FileReader.<init>(Ljava/io/File;Ljava/nio/charset/Charset;)V", 2, initFileReaderFileCharset},
		{"java/io/FileReader.<init>(Ljava/lang/String;Ljava/nio/charset/Charset;)V", 2, initFileReaderStringCharset},
		{"java/io/FileReader.close()V", 0, isrClose},
		{"java/io/FileReader.getEncoding()Ljava/lang/String;", 0, ghelpers.ReturnCharsetName},
		{"java/io/FileReader.mark(I)V", 1, fileReaderMark},
		{"java/io/FileReader.markSupported()Z", 0, ghelpers.ReturnFalse},
		{"java/io/FileReader.read()I", 0, isrReadOneChar},
		{"java/io/FileReader.read([C)I", 1, isrReadCharBufferSubset},
		{"java/io/FileReader.read([CII)I", 3, isrReadCharBufferSubset},
		{"java/io/FileReader.read(Ljava/nio/CharBuffer;)I", 1, fileReaderReadCharBuffer},
		{"java/io/FileReader.ready()Z", 0, isrReady},
		{"java/io/FileReader.reset()V", 0, fileReaderReset},
		{"java/io/FileReader.skip(J)J", 1, fileReaderSkip},
		{"java/io/FileReader.transferTo(Ljava/io/Writer;)J", 1, fileReaderTransferTo},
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

func makeTestCharsetObj(name string) *object.Object {
	cls := "java/nio/charset/Charset"
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable["name"] = object.Field{
		Ftype:  types.StringClassRef,
		Fvalue: object.StringObjectFromGoString(name),
	}
	return obj
}

func makeTestCharBuffer(capacity int, readOnly bool) *object.Object {
	cls := "java/nio/CharBuffer"
	cb := object.MakeEmptyObjectWithClassName(&cls)
	hb := object.MakePrimitiveObject("[C", types.IntArray, make([]int64, capacity))
	ro := types.JavaBoolFalse
	if readOnly {
		ro = types.JavaBoolTrue
	}
	cb.FieldTable["hb"] = object.Field{Ftype: types.Ref, Fvalue: hb}
	cb.FieldTable["position"] = object.Field{Ftype: types.Int, Fvalue: int64(0)}
	cb.FieldTable["limit"] = object.Field{Ftype: types.Int, Fvalue: int64(capacity)}
	cb.FieldTable["capacity"] = object.Field{Ftype: types.Int, Fvalue: int64(capacity)}
	cb.FieldTable["offset"] = object.Field{Ftype: types.Int, Fvalue: int64(0)}
	cb.FieldTable["isReadOnly"] = object.Field{Ftype: types.Bool, Fvalue: ro}
	return cb
}

func TestFileReader_Init_WithFileDescriptor(t *testing.T) {
	globals.InitGlobals("test")

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer r.Close()
	defer w.Close()

	_, _ = w.Write([]byte("FD!"))
	_ = w.Close()

	// FileDescriptor with FileHandle field
	fdCls := "java/io/FileDescriptor"
	fdObj := object.MakeEmptyObjectWithClassName(&fdCls)
	fdObj.FieldTable[ghelpers.FileHandle] = object.Field{Ftype: types.FileHandle, Fvalue: r}

	target := makeTargetObj()
	if res := initFileReaderFD([]interface{}{target, fdObj}); res != nil {
		t.Fatalf("initFileReaderFD returned error: %v", res)
	}
	ch := isrReadOneChar([]interface{}{target})
	if ch != int64('F') {
		t.Fatalf("expected 'F', got %v", ch)
	}

	// FileDescriptor with numeric fd=0 (stdin)
	fdStdin := object.MakeEmptyObjectWithClassName(&fdCls)
	fdStdin.FieldTable["fd"] = object.Field{Ftype: types.Int, Fvalue: int64(0)}
	targetStdin := makeTargetObj()
	if res := initFileReaderFD([]interface{}{targetStdin, fdStdin}); res != nil {
		t.Fatalf("initFileReaderFD(fd=0) returned error: %v", res)
	}
	if fh := targetStdin.FieldTable[ghelpers.FileHandle].Fvalue.(*os.File); fh != os.Stdin {
		t.Fatalf("expected os.Stdin, got %v", fh)
	}

	// Error cases: null FD -> NPE, invalid FD -> IOException
	if geb, ok := initFileReaderFD([]interface{}{makeTargetObj(), object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException for null FD, got %v", geb)
	}
	badFD := object.MakeEmptyObjectWithClassName(&fdCls)
	badFD.FieldTable["fd"] = object.Field{Ftype: types.Int, Fvalue: int64(-1)}
	if geb, ok := initFileReaderFD([]interface{}{makeTargetObj(), badFD}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IOException {
		t.Fatalf("expected IOException for invalid FD, got %v", geb)
	}
}

func TestFileReader_Init_WithFileAndStringCharset(t *testing.T) {
	globals.InitGlobals("test")

	tmpFile := filepath.Join(t.TempDir(), "charset_test.txt")
	// ISO-8859-1 bytes for "café"
	isoBytes := []byte{'c', 'a', 'f', 0xE9}
	if err := os.WriteFile(tmpFile, isoBytes, 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	// File + Charset
	target1 := makeTargetObj()
	csLatin1 := makeTestCharsetObj("ISO-8859-1")
	if res := initFileReaderFileCharset([]interface{}{target1, makeJavaFileObj(tmpFile), csLatin1}); res != nil {
		t.Fatalf("initFileReaderFileCharset failed: %v", res)
	}
	defer func() { _ = isrClose([]interface{}{target1}) }()

	cb := makeTestCharBuffer(10, false)
	n := fileReaderReadCharBuffer([]interface{}{target1, cb})
	if n != int64(4) {
		t.Fatalf("expected 4 chars, got %v", n)
	}
	backing := cb.FieldTable["hb"].Fvalue.(*object.Object).FieldTable["value"].Fvalue.([]int64)
	if string(rune(backing[3])) != "é" {
		t.Fatalf("expected 'é' (0xE9), got %x", backing[3])
	}

	// String + Charset (UTF-16BE)
	utf16File := filepath.Join(t.TempDir(), "utf16be.txt")
	utf16Bytes, ok := ghelpers.EncodeStringWithCharset("Hi!", "UTF-16BE")
	if !ok {
		t.Fatalf("EncodeStringWithCharset failed")
	}
	if err := os.WriteFile(utf16File, utf16Bytes, 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	target2 := makeTargetObj()
	csUTF16BE := makeTestCharsetObj("UTF-16BE")
	if res := initFileReaderStringCharset([]interface{}{target2, object.StringObjectFromGoString(utf16File), csUTF16BE}); res != nil {
		t.Fatalf("initFileReaderStringCharset failed: %v", res)
	}
	defer func() { _ = isrClose([]interface{}{target2}) }()

	cb2 := makeTestCharBuffer(10, false)
	n2 := fileReaderReadCharBuffer([]interface{}{target2, cb2})
	if n2 != int64(3) {
		t.Fatalf("expected 3 chars from UTF-16BE, got %v", n2)
	}
	backing2 := cb2.FieldTable["hb"].Fvalue.(*object.Object).FieldTable["value"].Fvalue.([]int64)
	got := string([]rune{rune(backing2[0]), rune(backing2[1]), rune(backing2[2])})
	if got != "Hi!" {
		t.Fatalf("expected %q, got %q", "Hi!", got)
	}

	// Error cases
	if geb, ok := initFileReaderFileCharset([]interface{}{makeTargetObj(), object.Null, csLatin1}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null File, got %v", geb)
	}
	if geb, ok := initFileReaderFileCharset([]interface{}{makeTargetObj(), makeJavaFileObj(tmpFile), object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null Charset, got %v", geb)
	}
	if geb, ok := initFileReaderStringCharset([]interface{}{makeTargetObj(), object.Null, csUTF16BE}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null fileName, got %v", geb)
	}
	if geb, ok := initFileReaderStringCharset([]interface{}{makeTargetObj(), object.StringObjectFromGoString(utf16File), makeTestCharsetObj("NO-SUCH-CS")}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for unsupported charset, got %v", geb)
	}
}

func TestFileReader_MarkAndReset_ThrowIOException(t *testing.T) {
	if geb, ok := fileReaderMark([]interface{}{makeTargetObj(), int64(10)}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IOException {
		t.Fatalf("expected IOException from mark, got %v", geb)
	}
	if geb, ok := fileReaderReset([]interface{}{makeTargetObj()}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IOException {
		t.Fatalf("expected IOException from reset, got %v", geb)
	}
}

func TestFileReader_ReadCharBuffer_UTF8AndEdgeCases(t *testing.T) {
	globals.InitGlobals("test")
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)

	tmpFile := filepath.Join(t.TempDir(), "utf8_cb.txt")
	// Includes ASCII, 2-byte UTF-8 ('é'), and 4-byte UTF-8 surrogate pair ('😀')
	if err := os.WriteFile(tmpFile, []byte("aé😀"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	target := makeTargetObj()
	if res := initFileReaderStringCharset([]interface{}{target, object.StringObjectFromGoString(tmpFile), makeTestCharsetObj("UTF-8")}); res != nil {
		t.Fatalf("init failed: %v", res)
	}
	defer func() { _ = isrClose([]interface{}{target}) }()

	// Read 1 char at a time to test surrogate-pair splitting cleanly!
	var collected []uint16
	for {
		cb := makeTestCharBuffer(1, false)
		res := fileReaderReadCharBuffer([]interface{}{target, cb})
		n, ok := res.(int64)
		if !ok {
			t.Fatalf("expected int64, got %T (%v)", res, res)
		}
		if n == -1 {
			break
		}
		if n != 1 {
			t.Fatalf("expected 1 char, got %d", n)
		}
		backing := cb.FieldTable["hb"].Fvalue.(*object.Object).FieldTable["value"].Fvalue.([]int64)
		collected = append(collected, uint16(backing[0]))
		if pos := cb.FieldTable["position"].Fvalue.(int64); pos != 1 {
			t.Fatalf("expected position=1, got %d", pos)
		}
	}
	decoded := string(utf16.Decode(collected))
	if decoded != "aé😀" {
		t.Fatalf("expected %q, got %q (len=%d)", "aé😀", decoded, len(collected))
	}

	// Zero remaining -> returns 0
	emptyCB := makeTestCharBuffer(0, false)
	if res := fileReaderReadCharBuffer([]interface{}{target, emptyCB}); res != int64(0) {
		t.Fatalf("expected 0 for empty CharBuffer, got %v", res)
	}

	// Read-only CharBuffer -> ReadOnlyBufferException
	roCB := makeTestCharBuffer(4, true)
	if geb, ok := fileReaderReadCharBuffer([]interface{}{target, roCB}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.ReadOnlyBufferException {
		t.Fatalf("expected ReadOnlyBufferException, got %v", geb)
	}

	// Null CharBuffer -> NullPointerException
	if geb, ok := fileReaderReadCharBuffer([]interface{}{target, object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException, got %v", geb)
	}
}

func TestFileReader_Skip(t *testing.T) {
	globals.InitGlobals("test")

	tmpFile := filepath.Join(t.TempDir(), "skip_test.txt")
	if err := os.WriteFile(tmpFile, []byte("abcdef"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	target := makeTargetObj()
	if res := initFileReaderString([]interface{}{target, object.StringObjectFromGoString(tmpFile)}); res != nil {
		t.Fatalf("initFileReaderString failed: %v", res)
	}
	defer func() { _ = isrClose([]interface{}{target}) }()

	// Negative skip -> IllegalArgumentException
	if geb, ok := fileReaderSkip([]interface{}{target, int64(-1)}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for negative skip, got %v", geb)
	}

	// Skip 0 -> 0
	if res := fileReaderSkip([]interface{}{target, int64(0)}); res != int64(0) {
		t.Fatalf("expected 0, got %v", res)
	}

	// Skip 2 -> skips 'a', 'b'; next char is 'c'
	if res := fileReaderSkip([]interface{}{target, int64(2)}); res != int64(2) {
		t.Fatalf("expected 2, got %v", res)
	}
	if ch := isrReadOneChar([]interface{}{target}); ch != int64('c') {
		t.Fatalf("expected 'c', got %v", ch)
	}

	// Skip past EOF (only 'd','e','f' = 3 chars left) -> returns 3
	if res := fileReaderSkip([]interface{}{target, int64(100)}); res != int64(3) {
		t.Fatalf("expected 3 remaining chars skipped, got %v", res)
	}

	// Skip at EOF -> returns 0
	if res := fileReaderSkip([]interface{}{target, int64(5)}); res != int64(0) {
		t.Fatalf("expected 0 at EOF, got %v", res)
	}
}

func TestFileReader_TransferTo(t *testing.T) {
	globals.InitGlobals("test")
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)
	Load_Io_OutputStreamWriter()
	Load_Io_FileWriter()

	srcFile := filepath.Join(t.TempDir(), "src.txt")
	dstFile := filepath.Join(t.TempDir(), "dst.txt")
	content := "Transfer this text!"
	if err := os.WriteFile(srcFile, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	readerObj := makeTargetObj()
	if res := initFileReaderString([]interface{}{readerObj, object.StringObjectFromGoString(srcFile)}); res != nil {
		t.Fatalf("initFileReaderString failed: %v", res)
	}
	defer func() { _ = isrClose([]interface{}{readerObj}) }()

	// Create FileWriter destination
	fwCls := "java/io/FileWriter"
	fwObj := object.MakeEmptyObjectWithClassName(&fwCls)
	if res := initFileOutputStreamString([]interface{}{fwObj, object.StringObjectFromGoString(dstFile)}); res != nil {
		t.Fatalf("initFileOutputStreamString failed: %v", res)
	}

	res := fileReaderTransferTo([]interface{}{readerObj, fwObj})
	_ = oswClose([]interface{}{fwObj})
	if res != int64(len(content)) {
		t.Fatalf("expected %d chars transferred, got %v", len(content), res)
	}
	gotBytes, err := os.ReadFile(dstFile)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(gotBytes) != content {
		t.Fatalf("expected %q, got %q", content, string(gotBytes))
	}

	// A supplementary character split at the 8192-character read boundary
	// must be encoded as one rune by the direct-writer path.
	unicodeContent := strings.Repeat("a", 8191) + "😀" + "tail"
	unicodeSrc := filepath.Join(t.TempDir(), "unicode-src.txt")
	if err := os.WriteFile(unicodeSrc, []byte(unicodeContent), 0o644); err != nil {
		t.Fatalf("WriteFile unicode source: %v", err)
	}
	unicodeReader := makeTargetObj()
	if res := initFileReaderString([]interface{}{unicodeReader, object.StringObjectFromGoString(unicodeSrc)}); res != nil {
		t.Fatalf("initFileReaderString unicode source failed: %v", res)
	}
	defer func() { _ = isrClose([]interface{}{unicodeReader}) }()

	var directOutput bytes.Buffer
	directWriterObj := makeTargetObj()
	directWriterObj.FieldTable["value"] = object.Field{Fvalue: &directOutput}
	transferred := fileReaderTransferTo([]interface{}{unicodeReader, directWriterObj})
	wantChars := int64(len(utf16.Encode([]rune(unicodeContent))))
	if transferred != wantChars {
		t.Fatalf("expected %d UTF-16 chars transferred, got %v", wantChars, transferred)
	}
	if directOutput.String() != unicodeContent {
		t.Fatalf("expected direct writer output %q, got %q", unicodeContent, directOutput.String())
	}

	// Error cases: null Writer -> NPE, unsupported Writer -> IOException
	if geb, ok := fileReaderTransferTo([]interface{}{readerObj, object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException for null Writer, got %v", geb)
	}
	if geb, ok := fileReaderTransferTo([]interface{}{readerObj, makeTargetObj()}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IOException {
		t.Fatalf("expected IOException for invalid Writer, got %v", geb)
	}
}
