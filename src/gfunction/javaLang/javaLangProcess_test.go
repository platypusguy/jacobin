package javaLang

import (
	"io"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"os"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestProcess_BasicMethods(t *testing.T) {
	globals.InitStringPool()

	// Use current process ID for testing
	currentPid := int64(os.Getpid())

	// Create a mock Process object
	procObj := object.MakeOneFieldObject("java/lang/Process", "pid", types.Int, currentPid)

	// Test pid()
	res := processPid([]interface{}{procObj})
	if res.(int64) != currentPid {
		t.Errorf("pid() expected %d, got %v", currentPid, res)
	}

	// Test isAlive()
	res = processIsAlive([]interface{}{procObj})
	if res != types.JavaBoolTrue {
		t.Errorf("isAlive() expected true for current process")
	}

	// Test toHandle()
	res = processToHandle([]interface{}{procObj})
	handleObj, ok := res.(*object.Object)
	if !ok {
		t.Fatalf("toHandle() did not return an object")
	}
	hPid := handleObj.FieldTable["pid"].Fvalue.(int64)
	if hPid != currentPid {
		t.Errorf("ProcessHandle PID expected %d, got %d", currentPid, hPid)
	}
}

func TestProcess_InvalidObject(t *testing.T) {
	globals.InitStringPool()

	// Object without pid field
	procObj := object.MakeEmptyObject()

	res := processPid([]interface{}{procObj})
	if _, ok := res.(*ghelpers.GErrBlk); !ok {
		t.Errorf("pid() should return error for object without pid field")
	}
}

func TestProcessGetInputStream(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Skipping test on Windows")
	}

	globals.InitGlobals("test")
	globals.InitStringPool()
	Load_Lang_Process()
	Load_Lang_Process_Builder()

	sig := "java/lang/Process.getInputStream()Ljava/io/InputStream;"
	gmeth, exists := ghelpers.MethodSignatures[sig]
	if !exists {
		t.Fatalf("Method signature %s not registered", sig)
	}
	if gmeth.ParamSlots != 0 {
		t.Errorf("ParamSlots expected 0, got %d", gmeth.ParamSlots)
	}
	if reflect.ValueOf(gmeth.GFunction).Pointer() != reflect.ValueOf(processGetInputStream).Pointer() {
		t.Errorf("GFunction does not point to processGetInputStream")
	}

	// Null receiver check
	if err, ok := processGetInputStream([]any{nil}).(*ghelpers.GErrBlk); !ok || err.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NullPointerException for nil receiver")
	}

	// Non-object receiver check
	if err, ok := processGetInputStream([]any{"not-an-object"}).(*ghelpers.GErrBlk); !ok || err.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("expected IllegalArgumentException for invalid receiver type")
	}

	// Mock Process object check
	procClassName := "java/lang/Process"
	mockProc := object.MakeEmptyObjectWithClassName(&procClassName)
	inRes := processGetInputStream([]any{mockProc})
	inObj, ok := inRes.(*object.Object)
	if !ok || inObj == nil {
		t.Fatalf("expected *object.Object from getInputStream(), got %T (%v)", inRes, inRes)
	}

	// Calling getInputStream() again returns cached stream
	inRes2 := processGetInputStream([]any{mockProc})
	if inRes2 != inObj {
		t.Errorf("expected getInputStream() to return cached stream object")
	}

	// Subprocess execution with ProcessBuilder and reading standard output
	pbClassName := "java/lang/ProcessBuilder"
	pbObj := object.MakeEmptyObjectWithClassName(&pbClassName)
	processBuilderInitStringArray([]any{pbObj, []string{"echo", "hello jacobin"}})

	startRes := processBuilderStart([]any{pbObj})
	procStarted, ok := startRes.(*object.Object)
	if !ok || procStarted == nil {
		t.Fatalf("processBuilderStart expected *object.Object, got %T (%v)", startRes, startRes)
	}

	streamRes := processGetInputStream([]any{procStarted})
	streamObj, ok := streamRes.(*object.Object)
	if !ok || streamObj == nil {
		t.Fatalf("getInputStream expected *object.Object, got %T (%v)", streamRes, streamRes)
	}

	fhField, ok := streamObj.FieldTable[ghelpers.FileHandle]
	if !ok || fhField.Fvalue == nil {
		t.Fatalf("expected FileHandle in stream object")
	}
	reader, ok := fhField.Fvalue.(io.Reader)
	if !ok {
		t.Fatalf("expected io.Reader in stream FileHandle, got %T", fhField.Fvalue)
	}

	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("error reading from process input stream: %v", err)
	}
	if !strings.Contains(string(data), "hello jacobin") {
		t.Errorf("expected output to contain 'hello jacobin', got %q", string(data))
	}

	// ProcessBuilder with redirectErrorStream(true)
	pbObj2 := object.MakeEmptyObjectWithClassName(&pbClassName)
	processBuilderInitStringArray([]any{pbObj2, []string{"sh", "-c", "echo err_msg >&2"}})
	processBuilderRedirectErrorStreamSet([]any{pbObj2, true})

	startRes2 := processBuilderStart([]any{pbObj2})
	procStarted2, ok := startRes2.(*object.Object)
	if !ok || procStarted2 == nil {
		t.Fatalf("processBuilderStart expected *object.Object, got %T (%v)", startRes2, startRes2)
	}

	streamRes2 := processGetInputStream([]any{procStarted2})
	streamObj2, ok := streamRes2.(*object.Object)
	if !ok || streamObj2 == nil {
		t.Fatalf("getInputStream expected *object.Object, got %T (%v)", streamRes2, streamRes2)
	}

	reader2, ok := streamObj2.FieldTable[ghelpers.FileHandle].Fvalue.(io.Reader)
	if !ok {
		t.Fatalf("expected io.Reader in stream FileHandle")
	}
	data2, err := io.ReadAll(reader2)
	if err != nil {
		t.Fatalf("error reading from process input stream with redirected error: %v", err)
	}
	if !strings.Contains(string(data2), "err_msg") {
		t.Errorf("expected output to contain 'err_msg', got %q", string(data2))
	}
}

func makeProcessTestCharset(name string) *object.Object {
	cls := "java/nio/charset/Charset"
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable["name"] = object.Field{
		Ftype:  types.StringClassRef,
		Fvalue: object.StringObjectFromGoString(name),
	}
	return obj
}

func TestLoad_Lang_Process_NoTraps(t *testing.T) {
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)

	Load_Lang_Process()

	trapPtr := reflect.ValueOf(ghelpers.TrapFunction).Pointer()
	for sig, gm := range ghelpers.MethodSignatures {
		if reflect.ValueOf(gm.GFunction).Pointer() == trapPtr {
			t.Fatalf("Process signature %s still uses TrapFunction", sig)
		}
	}

	checks := []struct {
		key   string
		slots int
		fn    func([]any) any
	}{
		{"java/lang/Process.getErrorStream()Ljava/io/InputStream;", 0, processGetErrorStream},
		{"java/lang/Process.getOutputStream()Ljava/io/OutputStream;", 0, processGetOutputStream},
		{"java/lang/Process.onExit()Ljava/util/concurrent/CompletableFuture;", 0, processOnExit},
		{"java/lang/Process.inputReader()Ljava/io/BufferedReader;", 0, processInputReader},
		{"java/lang/Process.inputReader(Ljava/nio/charset/Charset;)Ljava/io/BufferedReader;", 1, processInputReaderCharset},
		{"java/lang/Process.outputWriter()Ljava/io/BufferedWriter;", 0, processOutputWriter},
		{"java/lang/Process.outputWriter(Ljava/nio/charset/Charset;)Ljava/io/BufferedWriter;", 1, processOutputWriterCharset},
		{"java/lang/Process.errorReader()Ljava/io/BufferedReader;", 0, processErrorReader},
		{"java/lang/Process.errorReader(Ljava/nio/charset/Charset;)Ljava/io/BufferedReader;", 1, processErrorReaderCharset},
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

func TestProcess_GetErrorStream_And_GetOutputStream(t *testing.T) {
	globals.InitGlobals("test")

	errR, errW, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe stderr: %v", err)
	}
	defer errR.Close()
	defer errW.Close()

	inR, inW, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe stdin: %v", err)
	}
	defer inR.Close()
	defer inW.Close()

	procCls := "java/lang/Process"
	procObj := object.MakeEmptyObjectWithClassName(&procCls)
	procObj.FieldTable["stderr"] = object.Field{Ftype: ghelpers.FileHandle, Fvalue: errR}
	procObj.FieldTable["stdin"] = object.Field{Ftype: ghelpers.FileHandle, Fvalue: inW}

	// getErrorStream()
	es1 := processGetErrorStream([]any{procObj}).(*object.Object)
	es2 := processGetErrorStream([]any{procObj}).(*object.Object)
	if es1 != es2 {
		t.Fatalf("expected cached errorStream")
	}
	_, _ = errW.Write([]byte("stderr-data"))
	_ = errW.Close()
	gotErr, _ := io.ReadAll(es1.FieldTable[ghelpers.FileHandle].Fvalue.(io.Reader))
	if string(gotErr) != "stderr-data" {
		t.Fatalf("expected %q, got %q", "stderr-data", string(gotErr))
	}

	// getOutputStream()
	os1 := processGetOutputStream([]any{procObj}).(*object.Object)
	os2 := processGetOutputStream([]any{procObj}).(*object.Object)
	if os1 != os2 {
		t.Fatalf("expected cached outputStream")
	}
	_, _ = os1.FieldTable[ghelpers.FileHandle].Fvalue.(io.Writer).Write([]byte("stdin-data"))
	_ = inW.Close()
	gotIn, _ := io.ReadAll(inR)
	if string(gotIn) != "stdin-data" {
		t.Fatalf("expected %q, got %q", "stdin-data", string(gotIn))
	}

	// Error cases
	if geb, ok := processGetErrorStream([]any{nil}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for getErrorStream(nil), got %v", geb)
	}
	if geb, ok := processGetOutputStream([]any{nil}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for getOutputStream(nil), got %v", geb)
	}
}

func TestProcess_InputErrorReaders_And_OutputWriter(t *testing.T) {
	globals.InitGlobals("test")

	outR, outW, _ := os.Pipe()
	defer outR.Close()
	defer outW.Close()
	errR, errW, _ := os.Pipe()
	defer errR.Close()
	defer errW.Close()
	inR, inW, _ := os.Pipe()
	defer inR.Close()
	defer inW.Close()

	procCls := "java/lang/Process"
	procObj := object.MakeEmptyObjectWithClassName(&procCls)
	procObj.FieldTable["stdout"] = object.Field{Ftype: ghelpers.FileHandle, Fvalue: outR}
	procObj.FieldTable["stderr"] = object.Field{Ftype: ghelpers.FileHandle, Fvalue: errR}
	procObj.FieldTable["stdin"] = object.Field{Ftype: ghelpers.FileHandle, Fvalue: inW}

	utf8CS := makeProcessTestCharset("UTF-8")
	latin1CS := makeProcessTestCharset("ISO-8859-1")

	// inputReader() + same charset returns cached; different charset -> IllegalStateException
	ir1 := processInputReader([]any{procObj}).(*object.Object)
	if cls := object.GoStringFromStringPoolIndex(ir1.KlassName); cls != "java/io/BufferedReader" {
		t.Fatalf("expected java/io/BufferedReader, got %s", cls)
	}
	if ir1.FieldTable[ghelpers.FileHandle].Fvalue != outR {
		t.Fatalf("expected inputReader FileHandle to be outR")
	}
	if ir2 := processInputReaderCharset([]any{procObj, utf8CS}); ir2 != ir1 {
		t.Fatalf("expected cached inputReader for same charset UTF-8")
	}
	if geb, ok := processInputReaderCharset([]any{procObj, latin1CS}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalStateException {
		t.Fatalf("expected IllegalStateException for different charset, got %v", geb)
	}

	// errorReader(Charset) + same charset returns cached; different charset -> IllegalStateException
	er1 := processErrorReaderCharset([]any{procObj, latin1CS}).(*object.Object)
	if cls := object.GoStringFromStringPoolIndex(er1.KlassName); cls != "java/io/BufferedReader" {
		t.Fatalf("expected java/io/BufferedReader, got %s", cls)
	}
	if er1.FieldTable[ghelpers.FileHandle].Fvalue != errR {
		t.Fatalf("expected errorReader FileHandle to be errR")
	}
	if er2 := processErrorReaderCharset([]any{procObj, latin1CS}); er2 != er1 {
		t.Fatalf("expected cached errorReader for same charset")
	}
	if geb, ok := processErrorReader([]any{procObj}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalStateException {
		t.Fatalf("expected IllegalStateException for default charset after latin1, got %v", geb)
	}

	// outputWriter() + same charset returns cached; different charset -> IllegalStateException
	ow1 := processOutputWriter([]any{procObj}).(*object.Object)
	if cls := object.GoStringFromStringPoolIndex(ow1.KlassName); cls != "java/io/BufferedWriter" {
		t.Fatalf("expected java/io/BufferedWriter, got %s", cls)
	}
	if ow1.FieldTable[ghelpers.FileHandle].Fvalue != inW {
		t.Fatalf("expected outputWriter FileHandle to be inW")
	}
	if ow2 := processOutputWriterCharset([]any{procObj, utf8CS}); ow2 != ow1 {
		t.Fatalf("expected cached outputWriter for same charset")
	}
	if geb, ok := processOutputWriterCharset([]any{procObj, latin1CS}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalStateException {
		t.Fatalf("expected IllegalStateException for different charset, got %v", geb)
	}

	// Null charset -> NullPointerException
	procFresh := object.MakeEmptyObjectWithClassName(&procCls)
	if geb, ok := processInputReaderCharset([]any{procFresh, object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null charset in inputReader, got %v", geb)
	}
	if geb, ok := processErrorReaderCharset([]any{procFresh, object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null charset in errorReader, got %v", geb)
	}
	if geb, ok := processOutputWriterCharset([]any{procFresh, object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null charset in outputWriter, got %v", geb)
	}
}

func TestProcess_OnExit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Skipping unix subprocess onExit test on Windows")
	}
	globals.InitGlobals("test")
	Load_Lang_Process()
	Load_Lang_Process_Builder()

	pbClassName := "java/lang/ProcessBuilder"
	pbObj := object.MakeEmptyObjectWithClassName(&pbClassName)
	processBuilderInitStringArray([]any{pbObj, []string{"true"}})
	procObj := processBuilderStart([]any{pbObj}).(*object.Object)

	cfRes := processOnExit([]any{procObj})
	cfObj, ok := cfRes.(*object.Object)
	if !ok || cfObj == nil {
		t.Fatalf("expected *object.Object CompletableFuture, got %T (%v)", cfRes, cfRes)
	}
	if cls := object.GoStringFromStringPoolIndex(cfObj.KlassName); cls != "java/util/concurrent/CompletableFuture" {
		t.Fatalf("expected java/util/concurrent/CompletableFuture, got %s", cls)
	}

	// Calling onExit() again returns cached future
	if cfRes2 := processOnExit([]any{procObj}); cfRes2 != cfObj {
		t.Fatalf("expected cached CompletableFuture from onExit()")
	}

	// Wait briefly for the short-lived `true` process to complete the fallback result field
	deadline := time.Now().Add(2 * time.Second)
	completed := false
	for time.Now().Before(deadline) {
		cfObj.ThMutex.RLock()
		fld, exists := cfObj.FieldTable["result"]
		cfObj.ThMutex.RUnlock()
		if exists && fld.Fvalue == procObj {
			completed = true
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !completed {
		t.Fatalf("expected onExit CompletableFuture to complete with procObj")
	}

	// Null receiver -> NullPointerException
	if geb, ok := processOnExit([]any{nil}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for processOnExit(nil), got %v", geb)
	}
}
