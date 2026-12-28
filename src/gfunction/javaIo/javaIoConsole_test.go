/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2025 by the Jacobin Authors.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaIo

import (
	"io"
	"jacobin/src/classloader"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/statics"
	"jacobin/src/types"
	"os"
	"reflect"
	"testing"
)

func makeObjectRefArray(elems ...*object.Object) *object.Object {
	return object.MakeArrayFromRawArray(elems)
}

func TestLoad_Io_Console_RegistersMethods(t *testing.T) {
	// Save and restore the global ghelpers.MethodSignatures map to avoid test pollution
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()

	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)

	Load_Io_Console()

	// Expected keys and their characteristics
	checks := []struct {
		key   string
		slots int
		fn    func([]interface{}) interface{}
	}{
		{"java/io/Console.<clinit>()V", 0, consoleClinit},
		{"java/io/Console.charset()Ljava/nio/charset/Charset;", 0, consoleCharset},
		{"java/io/Console.print(Ljava/lang/Object;)Ljava/io/Console;", 1, consolePrint},
		{"java/io/Console.println(Ljava/lang/Object;)Ljava/io/Console;", 1, consolePrintln},
		{"java/io/Console.readln(Ljava/lang/String;)Ljava/lang/String;", 1, consoleReadln},
		{"java/io/Console.flush()V", 0, consoleFlush},
		{"java/io/Console.format(Ljava/lang/String;[Ljava/lang/Object;)Ljava/io/Console;", 2, consolePrintf},
		{"java/io/Console.format(Ljava/util/Locale;Ljava/lang/String;[Ljava/lang/Object;)Ljava/io/Console;", 3, consolePrintfLocale},
		{"java/io/Console.printf(Ljava/lang/String;[Ljava/lang/Object;)Ljava/io/Console;", 2, consolePrintf},
		{"java/io/Console.printf(Ljava/util/Locale;Ljava/lang/String;[Ljava/lang/Object;)Ljava/io/Console;", 3, consolePrintfLocale},
		{"java/io/Console.reader()Ljava/io/Reader;", 0, consoleReader},
		{"java/io/Console.readLine()Ljava/lang/String;", 0, consoleReadLine},
		{"java/io/Console.readLine(Ljava/lang/String;[Ljava/lang/Object;)Ljava/lang/String;", 2, consolePrintfReadLine},
		{"java/io/Console.readLine(Ljava/util/Locale;Ljava/lang/String;[Ljava/lang/Object;)Ljava/lang/String;", 3, consolePrintfReadLineLocale},
		{"java/io/Console.readPassword()[C", 0, consoleReadPassword},
		{"java/io/Console.readPassword(Ljava/lang/String;[Ljava/lang/Object;)[C", 2, consolePrintfReadPassword},
		{"java/io/Console.readPassword(Ljava/util/Locale;Ljava/lang/String;[Ljava/lang/Object;)[C", 3, consolePrintfReadPasswordLocale},
		{"java/io/Console.writer()Ljava/io/PrintWriter;", 0, consoleWriter},
		{"java/io/Console.isTerminal()Z", 0, consoleIsTerminal},
	}

	for _, c := range checks {
		got, ok := ghelpers.MethodSignatures[c.key]
		if !ok {
			t.Fatalf("missing ghelpers.MethodSignatures entry for %s", c.key)
		}
		if got.ParamSlots != c.slots {
			t.Fatalf("%s ParamSlots expected %d, got %d", c.key, c.slots, got.ParamSlots)
		}
		if got.GFunction == nil {
			t.Fatalf("%s GFunction expected non-nil", c.key)
		}
		// function identity check via function pointer
		if reflect.ValueOf(got.GFunction).Pointer() != reflect.ValueOf(c.fn).Pointer() {
			t.Fatalf("%s GFunction mismatch", c.key)
		}
	}
}

func TestConsoleClinit_NoClass_ReturnsErrBlk(t *testing.T) {
	globals.InitGlobals("test")
	_ = classloader.Init()
	classloader.LoadBaseClasses()

	ret := consoleClinit(nil)
	blk, ok := ret.(*ghelpers.GErrBlk)
	if !ok {
		t.Fatalf("expected *ghelpers.GErrBlk, got %T", ret)
	}
	if blk.ExceptionType != excNames.ClassNotLoadedException {
		t.Fatalf("unexpected exception type: %d", blk.ExceptionType)
	}
}

func TestConsolePrintf_WritesToSystemOut(t *testing.T) {
	globals.InitGlobals("test")

	// Pipe to capture writes to System.out
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer r.Close()
	defer w.Close()

	// Save and restore System.out static
	// We will restore to os.Stdout to keep environment sane for other tests.
	defer func() {
		_ = statics.AddStatic("java/lang/System.out", statics.Static{Type: "GS", Value: os.Stdout})
	}()
	_ = statics.AddStatic("java/lang/System.out", statics.Static{Type: "GS", Value: w})

	// Build params: [this, fmtString, argsArray]
	fmtObj := object.StringObjectFromGoString("Hello %s!")
	arg := object.StringObjectFromGoString("World")
	argsArr := makeObjectRefArray(arg)

	params := []interface{}{object.MakeEmptyObject(), fmtObj, argsArr}

	ret := consolePrintf(params)
	// Return is *os.File (stdout), but we care about content
	if _, ok := ret.(*os.File); !ok {
		t.Fatalf("consolePrintf expected to return *os.File, got %T", ret)
	}

	// Read what was written (Close signals EOF for the reader; Sync on pipes is not portable)
	_ = w.Close()
	buf, _ := io.ReadAll(r)
	if string(buf) != "Hello World!" {
		t.Fatalf("unexpected output: %q", string(buf))
	}
}

func TestConsoleReadLine_ReadsUntilNewline(t *testing.T) {
	globals.InitGlobals("test")

	// Pipe to feed input to System.in
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer r.Close()
	defer w.Close()

	defer func() {
		_ = statics.AddStatic("java/lang/System.in", statics.Static{Type: "GS", Value: os.Stdin})
	}()
	_ = statics.AddStatic("java/lang/System.in", statics.Static{Type: "GS", Value: r})

	// Write a line and close writer to simulate EOF after newline
	if _, err := w.Write([]byte("abc\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
	_ = w.Close()

	ret := consoleReadLine(nil)
	sObj, ok := ret.(*object.Object)
	if !ok {
		t.Fatalf("expected *object.Object, got %T", ret)
	}
	got := object.GoStringFromStringObject(sObj)
	if got != "abc" {
		t.Fatalf("unexpected readLine content %q", got)
	}
}

func TestConsolePrintfReadLine_PromptAndRead(t *testing.T) {
	globals.InitGlobals("test")

	// Setup System.out
	rout, wout, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe out: %v", err)
	}
	defer rout.Close()
	defer wout.Close()
	defer func() {
		_ = statics.AddStatic("java/lang/System.out", statics.Static{Type: "GS", Value: os.Stdout})
	}()
	_ = statics.AddStatic("java/lang/System.out", statics.Static{Type: "GS", Value: wout})

	// Setup System.in
	rin, win, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe in: %v", err)
	}
	defer rin.Close()
	defer win.Close()
	defer func() {
		_ = statics.AddStatic("java/lang/System.in", statics.Static{Type: "GS", Value: os.Stdin})
	}()
	_ = statics.AddStatic("java/lang/System.in", statics.Static{Type: "GS", Value: rin})

	// Prepare params: [this, fmtString, argsArray(empty)]
	fmtObj := object.StringObjectFromGoString("Enter: ")
	emptyArgs := makeObjectRefArray() // zero-length array
	params := []interface{}{object.MakeEmptyObject(), fmtObj, emptyArgs}

	// Provide input line
	if _, err := win.Write([]byte("xyz\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
	_ = win.Close()

	ret := consolePrintfReadLine(params)
	sObj := ret.(*object.Object)
	got := object.GoStringFromStringObject(sObj)
	if got != "xyz" {
		t.Fatalf("unexpected consolePrintfReadLine string: %q", got)
	}

	// Validate prompt was written
	_ = wout.Close()
	outBytes, _ := io.ReadAll(rout)
	if string(outBytes) != "Enter: " {
		t.Fatalf("unexpected prompt output: %q", string(outBytes))
	}
}

func TestConsoleFlush(t *testing.T) {
	globals.InitGlobals("test")
	_ = statics.AddStatic("java/lang/System.in", statics.Static{Type: "GS", Value: os.Stdin})
	_ = statics.AddStatic("java/lang/System.out", statics.Static{Type: "GS", Value: os.Stdout})

	res := consoleFlush(nil)
	if res != nil {
		t.Errorf("Expected consoleFlush to return nil, got %v", res)
	}
}

func TestConsoleReadPassword_NonTerminal(t *testing.T) {
	globals.InitGlobals("test")
	_ = statics.AddStatic("java/lang/System.out", statics.Static{Type: "GS", Value: os.Stdout})

	// When stdin is not a terminal (e.g. in test env), consoleReadPassword should return an IOException error block
	res := consoleReadPassword(nil)
	if res != nil {
		if blk, ok := res.(*ghelpers.GErrBlk); ok {
			if blk.ExceptionType != excNames.IOException {
				t.Errorf("Expected IOException GErrBlk, got %d", blk.ExceptionType)
			}
		}
	}

	fmtObj := object.StringObjectFromGoString("Password: ")
	emptyArgs := makeObjectRefArray()
	params := []interface{}{object.MakeEmptyObject(), fmtObj, emptyArgs}
	res = consolePrintfReadPassword(params)
	if res != nil {
		if blk, ok := res.(*ghelpers.GErrBlk); ok {
			if blk.ExceptionType != excNames.IOException {
				t.Errorf("Expected IOException GErrBlk, got %d", blk.ExceptionType)
			}
		}
	}
}

func TestConsoleClinit_Success(t *testing.T) {
	globals.InitGlobals("test")
	_ = classloader.Init()
	classloader.LoadBaseClasses()

	// Insert dummy class into method area
	klass := &classloader.Klass{
		Data: &classloader.ClData{
			ClInit: types.ClInitNotRun,
		},
	}
	classloader.MethAreaInsert("java/io/Console", klass)

	res := consoleClinit(nil)
	if res != nil {
		t.Errorf("Expected consoleClinit to return nil on success, got %v", res)
	}
	if klass.Data.ClInit != types.ClInitRun {
		t.Errorf("Expected ClInitRun, got %v", klass.Data.ClInit)
	}
}

func TestConsoleCharset_DefaultAndRegistered(t *testing.T) {
	globals.InitGlobals("test")

	// Fallback path (without Charset.forName registered)
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)

	res := consoleCharset(nil)
	csObj, ok := res.(*object.Object)
	if !ok || csObj == nil || object.IsNull(csObj) {
		t.Fatalf("expected non-null Charset *object.Object, got %T (%v)", res, res)
	}
	if cls := object.GoStringFromStringPoolIndex(csObj.KlassName); cls != "java/nio/charset/Charset" {
		t.Fatalf("expected class java/nio/charset/Charset, got %s", cls)
	}
	name, ok := ghelpers.ExtractCharsetName(csObj)
	if !ok || name != "UTF-8" {
		t.Fatalf("expected charset name UTF-8, got %q (ok=%v)", name, ok)
	}

	// Registered Charset.forName delegation path
	sentinelCls := "java/nio/charset/Charset"
	sentinel := object.MakeEmptyObjectWithClassName(&sentinelCls)
	sentinel.FieldTable["name"] = object.Field{
		Ftype:  types.StringClassRef,
		Fvalue: object.StringObjectFromGoString("UTF-8"),
	}
	ghelpers.MethodSignatures["java/nio/charset/Charset.forName(Ljava/lang/String;)Ljava/nio/charset/Charset;"] = ghelpers.GMeth{
		ParamSlots: 1,
		GFunction: func(params []any) any {
			return sentinel
		},
	}
	res2 := consoleCharset(nil)
	if res2 != sentinel {
		t.Fatalf("expected consoleCharset to return Charset.forName sentinel")
	}
}

func TestConsolePrintAndPrintln(t *testing.T) {
	globals.InitGlobals("test")

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer r.Close()
	defer w.Close()

	defer func() {
		_ = statics.AddStatic("java/lang/System.out", statics.Static{Type: "GS", Value: os.Stdout})
	}()
	// Test wrapped PrintStream object as loaded by LoadProgramStatics
	psObj := object.MakeOneFieldObject(types.ClassNamePrintStream, "value", types.FileHandle, w)
	_ = statics.AddStatic("java/lang/System.out", statics.Static{Type: types.Ref, Value: psObj})

	consoleObj := object.MakeEmptyObject()
	ret1 := consolePrint([]interface{}{consoleObj, object.StringObjectFromGoString("hi ")})
	if ret1 != consoleObj {
		t.Fatalf("consolePrint expected receiver consoleObj, got %v", ret1)
	}
	ret2 := consolePrint([]interface{}{consoleObj, object.Null})
	if ret2 != consoleObj {
		t.Fatalf("consolePrint(null) expected receiver consoleObj, got %v", ret2)
	}
	ret3 := consolePrintln([]interface{}{consoleObj, object.StringObjectFromGoString("!")})
	if ret3 != consoleObj {
		t.Fatalf("consolePrintln expected receiver consoleObj, got %v", ret3)
	}
	ret4 := consolePrintln([]interface{}{consoleObj, nil})
	if ret4 != consoleObj {
		t.Fatalf("consolePrintln(nil) expected receiver consoleObj, got %v", ret4)
	}

	_ = w.Close()
	out, _ := io.ReadAll(r)
	if string(out) != "hi null!\nnull\n" {
		t.Fatalf("unexpected print/println output: %q", string(out))
	}

	// Error cases
	if blk, ok := consolePrint([]interface{}{consoleObj}).(*ghelpers.GErrBlk); !ok || blk.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for missing arg, got %T", blk)
	}
	if blk, ok := consolePrint([]interface{}{consoleObj, 123}).(*ghelpers.GErrBlk); !ok || blk.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for non-object arg, got %T", blk)
	}
}

func TestConsoleReadln(t *testing.T) {
	globals.InitGlobals("test")

	rout, wout, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe out: %v", err)
	}
	defer rout.Close()
	defer wout.Close()
	defer func() {
		_ = statics.AddStatic("java/lang/System.out", statics.Static{Type: "GS", Value: os.Stdout})
	}()
	_ = statics.AddStatic("java/lang/System.out", statics.Static{Type: "GS", Value: wout})

	rin, win, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe in: %v", err)
	}
	defer rin.Close()
	defer win.Close()
	defer func() {
		_ = statics.AddStatic("java/lang/System.in", statics.Static{Type: "GS", Value: os.Stdin})
	}()
	inObj := object.MakeOneFieldObject(types.ClassNameFileInputStream, "value", types.FileHandle, rin)
	_ = statics.AddStatic("java/lang/System.in", statics.Static{Type: types.Ref, Value: inObj})

	// Write CRLF line + second line + EOF
	if _, err := win.Write([]byte("hello\r\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
	_ = win.Close()

	// Prompt containing %s must be printed literally (not formatted)
	consoleObj := object.MakeEmptyObject()
	promptObj := object.StringObjectFromGoString("Name %s> ")
	res := consoleReadln([]interface{}{consoleObj, promptObj})
	sObj, ok := res.(*object.Object)
	if !ok || object.IsNull(sObj) {
		t.Fatalf("expected String object, got %T (%v)", res, res)
	}
	if got := object.GoStringFromStringObject(sObj); got != "hello" {
		t.Fatalf("expected %q, got %q", "hello", got)
	}

	// Next readln hits EOF and should return object.Null
	resEOF := consoleReadln([]interface{}{consoleObj, object.StringObjectFromGoString("> ")})
	if resEOF != object.Null {
		t.Fatalf("expected object.Null on EOF, got %T (%v)", resEOF, resEOF)
	}

	_ = wout.Close()
	outBytes, _ := io.ReadAll(rout)
	if string(outBytes) != "Name %s> > " {
		t.Fatalf("unexpected prompt output: %q", string(outBytes))
	}

	// Null prompt -> NullPointerException
	if blk, ok := consoleReadln([]interface{}{consoleObj, object.Null}).(*ghelpers.GErrBlk); !ok || blk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException for null prompt, got %T (%v)", blk, blk)
	}
	if blk, ok := consoleReadln([]interface{}{consoleObj, nil}).(*ghelpers.GErrBlk); !ok || blk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException for nil prompt, got %T (%v)", blk, blk)
	}
}

func TestConsolePrintfLocale(t *testing.T) {
	globals.InitGlobals("test")

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer r.Close()
	defer w.Close()
	defer func() {
		_ = statics.AddStatic("java/lang/System.out", statics.Static{Type: "GS", Value: os.Stdout})
	}()
	_ = statics.AddStatic("java/lang/System.out", statics.Static{Type: "GS", Value: w})

	consoleObj := object.MakeEmptyObject()
	usLocale := ghelpers.LocToObject(ghelpers.Loc{Language: "en", Country: "US"})
	fmtObj := object.StringObjectFromGoString("Hi %s!")
	argsArr := makeObjectRefArray(object.StringObjectFromGoString("Locale"))

	ret := consolePrintfLocale([]interface{}{consoleObj, usLocale, fmtObj, argsArr})
	if ret != consoleObj {
		t.Fatalf("expected receiver consoleObj, got %T (%v)", ret, ret)
	}

	// Null locale is valid (means Locale.ROOT / no localization) and null args treated as empty
	ret2 := consolePrintfLocale([]interface{}{consoleObj, object.Null, object.StringObjectFromGoString(" plain"), object.Null})
	if ret2 != consoleObj {
		t.Fatalf("expected receiver consoleObj for null locale, got %T (%v)", ret2, ret2)
	}

	_ = w.Close()
	outBytes, _ := io.ReadAll(r)
	if string(outBytes) != "Hi Locale! plain" {
		t.Fatalf("unexpected formatted output: %q", string(outBytes))
	}

	// Error cases
	if blk, ok := consolePrintfLocale([]interface{}{consoleObj, usLocale, object.Null, argsArr}).(*ghelpers.GErrBlk); !ok || blk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException for null format, got %T (%v)", blk, blk)
	}
	badLocale := object.MakeEmptyObject()
	if blk, ok := consolePrintfLocale([]interface{}{consoleObj, badLocale, fmtObj, argsArr}).(*ghelpers.GErrBlk); !ok || blk.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for invalid locale, got %T (%v)", blk, blk)
	}
}

func TestConsolePrintfReadLineLocale(t *testing.T) {
	globals.InitGlobals("test")

	rout, wout, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe out: %v", err)
	}
	defer rout.Close()
	defer wout.Close()
	defer func() {
		_ = statics.AddStatic("java/lang/System.out", statics.Static{Type: "GS", Value: os.Stdout})
	}()
	_ = statics.AddStatic("java/lang/System.out", statics.Static{Type: "GS", Value: wout})

	rin, win, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe in: %v", err)
	}
	defer rin.Close()
	defer win.Close()
	defer func() {
		_ = statics.AddStatic("java/lang/System.in", statics.Static{Type: "GS", Value: os.Stdin})
	}()
	_ = statics.AddStatic("java/lang/System.in", statics.Static{Type: "GS", Value: rin})

	if _, err := win.Write([]byte("answer\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
	_ = win.Close()

	consoleObj := object.MakeEmptyObject()
	locObj := ghelpers.LocToObject(ghelpers.Loc{Language: "en", Country: "US"})
	fmtObj := object.StringObjectFromGoString("Ask %s: ")
	argsArr := makeObjectRefArray(object.StringObjectFromGoString("user"))

	ret := consolePrintfReadLineLocale([]interface{}{consoleObj, locObj, fmtObj, argsArr})
	sObj, ok := ret.(*object.Object)
	if !ok || object.IsNull(sObj) {
		t.Fatalf("expected String object, got %T (%v)", ret, ret)
	}
	if got := object.GoStringFromStringObject(sObj); got != "answer" {
		t.Fatalf("expected %q, got %q", "answer", got)
	}

	_ = wout.Close()
	outBytes, _ := io.ReadAll(rout)
	if string(outBytes) != "Ask user: " {
		t.Fatalf("unexpected prompt output: %q", string(outBytes))
	}

	// Propagate format error without reading
	if blk, ok := consolePrintfReadLineLocale([]interface{}{consoleObj, locObj, object.Null, argsArr}).(*ghelpers.GErrBlk); !ok || blk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException, got %T (%v)", blk, blk)
	}
}

func TestConsolePrintfReadPasswordLocale_NonTerminal(t *testing.T) {
	globals.InitGlobals("test")

	rout, wout, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe out: %v", err)
	}
	defer rout.Close()
	defer wout.Close()
	defer func() {
		_ = statics.AddStatic("java/lang/System.out", statics.Static{Type: "GS", Value: os.Stdout})
	}()
	_ = statics.AddStatic("java/lang/System.out", statics.Static{Type: "GS", Value: wout})

	consoleObj := object.MakeEmptyObject()
	locObj := ghelpers.LocToObject(ghelpers.Loc{Language: "en", Country: "US"})
	fmtObj := object.StringObjectFromGoString("PW for %s: ")
	argsArr := makeObjectRefArray(object.StringObjectFromGoString("alice"))

	res := consolePrintfReadPasswordLocale([]interface{}{consoleObj, locObj, fmtObj, argsArr})
	if blk, ok := res.(*ghelpers.GErrBlk); ok {
		if blk.ExceptionType != excNames.IOException {
			t.Fatalf("expected IOException GErrBlk in non-terminal env, got %d", blk.ExceptionType)
		}
	}

	_ = wout.Close()
	outBytes, _ := io.ReadAll(rout)
	if string(outBytes) != "PW for alice: " {
		t.Fatalf("unexpected password prompt output: %q", string(outBytes))
	}

	// Null format should return NullPointerException before attempting password read
	if blk, ok := consolePrintfReadPasswordLocale([]interface{}{consoleObj, locObj, object.Null, argsArr}).(*ghelpers.GErrBlk); !ok || blk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException for null format, got %T (%v)", blk, blk)
	}
}

func TestConsoleReader_UniqueAndReadable(t *testing.T) {
	globals.InitGlobals("test")

	rin, win, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer rin.Close()
	defer win.Close()
	defer func() {
		_ = statics.AddStatic("java/lang/System.in", statics.Static{Type: "GS", Value: os.Stdin})
	}()
	_ = statics.AddStatic("java/lang/System.in", statics.Static{Type: "GS", Value: rin})

	consoleObj := object.MakeEmptyObject()
	r1 := consoleReader([]interface{}{consoleObj})
	r2 := consoleReader([]interface{}{consoleObj})

	readerObj, ok := r1.(*object.Object)
	if !ok || readerObj == nil || object.IsNull(readerObj) {
		t.Fatalf("expected non-null Reader *object.Object, got %T", r1)
	}
	if r1 != r2 {
		t.Fatalf("expected console.reader() to return unique Reader instance")
	}
	if cls := object.GoStringFromStringPoolIndex(readerObj.KlassName); cls != "java/io/InputStreamReader" {
		t.Fatalf("expected java/io/InputStreamReader, got %s", cls)
	}

	// Verify it works with InputStreamReader.read()
	_, _ = win.Write([]byte("Z"))
	_ = win.Close()
	ch := isrReadOneChar([]interface{}{readerObj})
	if ch != int64('Z') {
		t.Fatalf("expected 'Z' (%d) from console reader, got %v", int64('Z'), ch)
	}
}

func TestConsoleWriter_UniqueAndWritable(t *testing.T) {
	globals.InitGlobals("test")

	rout, wout, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer rout.Close()
	defer wout.Close()
	defer func() {
		_ = statics.AddStatic("java/lang/System.out", statics.Static{Type: "GS", Value: os.Stdout})
	}()
	_ = statics.AddStatic("java/lang/System.out", statics.Static{Type: "GS", Value: wout})

	consoleObj := object.MakeEmptyObject()
	w1 := consoleWriter([]interface{}{consoleObj})
	w2 := consoleWriter([]interface{}{consoleObj})

	pwObj, ok := w1.(*object.Object)
	if !ok || pwObj == nil || object.IsNull(pwObj) {
		t.Fatalf("expected non-null PrintWriter *object.Object, got %T", w1)
	}
	if w1 != w2 {
		t.Fatalf("expected console.writer() to return unique PrintWriter instance")
	}
	if cls := object.GoStringFromStringPoolIndex(pwObj.KlassName); cls != "java/io/PrintWriter" {
		t.Fatalf("expected java/io/PrintWriter, got %s", cls)
	}

	// Verify ResolveStreamWriter resolves it and inner out is an OutputStreamWriter
	resolved, ok := ghelpers.ResolveStreamWriter(pwObj, 0, false)
	if !ok || resolved != wout {
		t.Fatalf("expected ResolveStreamWriter to resolve console writer to wout")
	}
	outFld, exists := pwObj.FieldTable["out"]
	if !exists {
		t.Fatalf("expected PrintWriter to have 'out' field")
	}
	oswObj, ok := outFld.Fvalue.(*object.Object)
	if !ok || object.GoStringFromStringPoolIndex(oswObj.KlassName) != "java/io/OutputStreamWriter" {
		t.Fatalf("expected 'out' field to be java/io/OutputStreamWriter")
	}

	// Verify writing through OutputStreamWriter writes to stdout pipe
	res := oswWriteOneChar([]interface{}{oswObj, int64('A')})
	if res != nil {
		t.Fatalf("oswWriteOneChar failed: %v", res)
	}
	_ = wout.Close()
	outBytes, _ := io.ReadAll(rout)
	if string(outBytes) != "A" {
		t.Fatalf("expected %q, got %q", "A", string(outBytes))
	}
}

func TestConsoleIsTerminal_PipeReturnsFalse(t *testing.T) {
	globals.InitGlobals("test")

	rin, win, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe in: %v", err)
	}
	defer rin.Close()
	defer win.Close()
	rout, wout, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe out: %v", err)
	}
	defer rout.Close()
	defer wout.Close()

	defer func() {
		_ = statics.AddStatic("java/lang/System.in", statics.Static{Type: "GS", Value: os.Stdin})
		_ = statics.AddStatic("java/lang/System.out", statics.Static{Type: "GS", Value: os.Stdout})
	}()
	_ = statics.AddStatic("java/lang/System.in", statics.Static{Type: "GS", Value: rin})
	_ = statics.AddStatic("java/lang/System.out", statics.Static{Type: "GS", Value: wout})

	ret := consoleIsTerminal(nil)
	if ret != types.JavaBoolFalse {
		t.Fatalf("expected types.JavaBoolFalse for pipe stdin/stdout, got %v (%T)", ret, ret)
	}
}
