package javaIo

import (
	"bytes"
	"errors"
	"io"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/javaLang"
	"jacobin/src/gfunction/javaMath"
	"jacobin/src/gfunction/javaTime"
	"jacobin/src/gfunction/javaUtil"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/statics"
	"jacobin/src/types"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// Helper to create a Java String object
func makeStringObject(s string) *object.Object {
	return object.StringObjectFromGoString(s)
}

type failingWriter struct {
	err error
}

func (writer failingWriter) Write([]byte) (int, error) {
	return 0, writer.err
}

func printStreamReceiver(writer io.Writer) *object.Object {
	obj := object.MakeEmptyObject()
	obj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: writer}
	return obj
}

func TestPrintStreamPrintlnFunctions(t *testing.T) {
	buf := new(bytes.Buffer)

	// println()
	buf.Reset()
	PrintlnV([]any{printStreamReceiver(buf)})
	if got := buf.String(); got != "\n" {
		t.Errorf("PrintlnV() = %q; want newline", got)
	}

	// println(String)
	buf.Reset()
	PrintlnString([]any{printStreamReceiver(buf), makeStringObject("hello")})
	if got := buf.String(); got != "hello\n" {
		t.Errorf("PrintlnString() = %q; want 'hello\\n'", got)
	}

	// println(byte), println(int), println(short) all use PrintlnBIS
	for _, val := range []int64{65, -1, 0} {
		buf.Reset()
		PrintlnBIS([]any{printStreamReceiver(buf), val})
		want := strconv.FormatInt(val, 10) + "\n"
		if got := buf.String(); got != want && val != 65 {
			// Actually, PrintlnBIS uses fmt.Fprintln on int64 so the output is a decimal string plus newline
			want = strconv.FormatInt(val, 10) + "\n"
		}
		if got := buf.String(); got != want {
			t.Errorf("PrintlnBIS(%d) = %q; want %q", val, got, want)
		}
	}

	// println(boolean)
	buf.Reset()
	PrintlnBoolean([]any{printStreamReceiver(buf), int64(1)})
	if got := buf.String(); got != "true\n" {
		t.Errorf("PrintlnBoolean(true) = %q; want 'true\\n'", got)
	}
	buf.Reset()
	PrintlnBoolean([]any{printStreamReceiver(buf), int64(0)})
	if got := buf.String(); got != "false\n" {
		t.Errorf("PrintlnBoolean(false) = %q; want 'false\\n'", got)
	}

	// println(long)
	buf.Reset()
	PrintlnLong([]any{printStreamReceiver(buf), int64(1234567890)})
	if got := buf.String(); got != "1234567890\n" {
		t.Errorf("PrintlnLong() = %q; want '1234567890\\n'", got)
	}

	// println(double)
	buf.Reset()
	PrintlnDouble([]any{printStreamReceiver(buf), 3.1415926535})
	if got := buf.String(); got != "3.1415926535\n" {
		t.Errorf("PrintlnDouble() = %q; want '3.1415926535\\n'", got)
	}

	// println(float)
	buf.Reset()
	PrintlnFloat([]any{printStreamReceiver(buf), 2.71828})
	if got := buf.String(); got != "2.71828\n" {
		t.Errorf("PrintlnFloat() = %q; want '2.71828\\n'", got)
	}

	// println(char)
	buf.Reset()
	PrintlnChar([]any{printStreamReceiver(buf), int64('Z')})
	if got := buf.String(); got != "Z\n" {
		t.Errorf("PrintlnChar() = %q; want 'Z\\n'", got)
	}
}

func TestPrintStreamPrintFunctions(t *testing.T) {
	buf := new(bytes.Buffer)

	// print(String)
	buf.Reset()
	PrintString([]any{printStreamReceiver(buf), makeStringObject("test string")})
	if got := buf.String(); got != "test string" {
		t.Errorf("PrintString() = %q; want 'test string'", got)
	}

	// print(byte), print(int), print(short) use PrintBIS
	for _, val := range []int64{65, -2, 0} {
		buf.Reset()
		PrintBIS([]any{printStreamReceiver(buf), val})
		want := strconv.FormatInt(val, 10)
		if got := buf.String(); got != want {
			t.Errorf("PrintBIS(%d) = %q; want %q", val, got, want)
		}
	}

	// print(boolean)
	buf.Reset()
	PrintBoolean([]any{printStreamReceiver(buf), int64(1)})
	if got := buf.String(); got != "true" {
		t.Errorf("PrintBoolean(true) = %q; want 'true'", got)
	}
	buf.Reset()
	PrintBoolean([]any{printStreamReceiver(buf), int64(0)})
	if got := buf.String(); got != "false" {
		t.Errorf("PrintBoolean(false) = %q; want 'false'", got)
	}

	// print(long)
	buf.Reset()
	PrintLong([]any{printStreamReceiver(buf), int64(9876543210)})
	if got := buf.String(); got != "9876543210" {
		t.Errorf("PrintLong() = %q; want '9876543210'", got)
	}

	// print(double)
	buf.Reset()
	PrintDouble([]any{printStreamReceiver(buf), 6.62607015})
	if got := buf.String(); got != "6.62607015" {
		t.Errorf("PrintDouble() = %q; want '6.62607015'", got)
	}

	// print(float)
	buf.Reset()
	PrintFloat([]any{printStreamReceiver(buf), 1.41421})
	if got := buf.String(); got != "1.41421" {
		t.Errorf("PrintFloat() = %q; want '1.41421'", got)
	}

	// print(char)
	buf.Reset()
	PrintChar([]any{printStreamReceiver(buf), int64('Y')})
	if got := buf.String(); got != "Y" {
		t.Errorf("PrintChar() = %q; want 'Y'", got)
	}
}

func TestPrintStreamPrintf(t *testing.T) {
	// Create a buffer to capture output instead of writing to os.Stdout
	var buf bytes.Buffer
	ps := printStreamReceiver(&buf)

	// Prepare format string object
	fmtStr := object.StringObjectFromGoString("Hello %d and %d!\n")

	// Prepare argument objects (Java Strings)
	globals.InitStringPool()
	arg1 := object.MakePrimitiveObject(types.Int, types.Int, int64(1))
	arg2 := object.MakePrimitiveObject(types.Int, types.Int, int64(2))
	args := []*object.Object{arg1, arg2}
	iArr := object.MakePrimitiveObject("java/lang/Object", types.RefArray, args)

	// Params: first PrintStream, then format string, then each arg separately
	params := []any{ps, fmtStr, iArr}

	// Call the Printf function under test
	ret := Printf(params)
	if ret != ps {
		t.Errorf("Printf did not return the PrintStream object as expected, errMsg: %s", ret)
	}

	// Check the output captured in buf
	want := "Hello 1 and 2!\n"
	got := buf.String()
	if got != want {
		t.Errorf("Printf output mismatch:\nwant: %q\ngot:  %q", want, got)
	}
}

func TestPrintStreamPrintObject(t *testing.T) {
	buf := new(bytes.Buffer)
	glob := globals.InitGlobals("test")
	globals.InitStringPool()
	glob.FuncInvokeGFunction = ghelpers.Invoke

	// Case 1: Print(String object) - should use _printObject
	buf.Reset()
	PrintObject([]any{printStreamReceiver(buf), makeStringObject("test object string")})
	if got := buf.String(); got != "test object string" {
		t.Errorf("PrintObject(String) = %q; want 'test object string'", got)
	}

	// Case 2: Println(String object)
	buf.Reset()
	PrintlnObject([]any{printStreamReceiver(buf), makeStringObject("hello object")})
	if got := buf.String(); got != "hello object\n" {
		t.Errorf("PrintlnObject(String) = %q; want 'hello object\\n'", got)
	}

	// Case 3: Print normal object with fields
	buf.Reset()
	className := "MyClass"
	obj := object.MakeEmptyObjectWithClassName(&className)
	obj.FieldTable = map[string]object.Field{
		"field1": {Ftype: types.Int, Fvalue: int64(123)},
		"field2": {Ftype: types.Int, Fvalue: int64(456)},
	}
	// className suffix will be "MyClass"
	PrintObject([]any{printStreamReceiver(buf), obj})
	got := buf.String()
	// field order in map is random, so we check for components
	if !(got == "MyClass[field1=123, field2=456]" || got == "MyClass[field2=456, field1=123]") {
		t.Errorf("PrintObject(Object) = %q; unexpected format", got)
	}

	// Case 4: Println normal object
	buf.Reset()
	PrintlnObject([]any{printStreamReceiver(buf), obj})
	got = buf.String()
	if !(got == "MyClass[field1=123, field2=456]\n" || got == "MyClass[field2=456, field1=123]\n") {
		t.Errorf("PrintlnObject(Object) = %q; unexpected format", got)
	}

	// Case 5: Error - non-io.Writer
	ret := PrintObject([]any{"not-a-writer", obj})
	if _, ok := ret.(*ghelpers.GErrBlk); !ok {
		t.Errorf("PrintObject with invalid writer did not return ghelpers.GErrBlk, got %T", ret)
	}

	// Case 6: Print Object that is actually a String
	buf.Reset()
	strObj := makeStringObject("internal string")
	PrintObject([]any{printStreamReceiver(buf), strObj})
	if got := buf.String(); got != "internal string" {
		t.Errorf("PrintObject(StringObj) = %q; want 'internal string'", got)
	}
}

func TestPrintStreamInvalidWriterErrors(t *testing.T) {
	globals.InitGlobals("test")
	className := "example/InvalidWriter"
	invalidObject := object.MakeEmptyObjectWithClassName(&className)
	nestedObject := object.MakeEmptyObjectWithClassName(&className)
	nestedObject.FieldTable["out"] = object.Field{Ftype: types.Ref, Fvalue: invalidObject}
	value := makeStringObject("value")

	cases := []struct {
		name           string
		writer         any
		observedWriter string
	}{
		{name: "string", writer: "not-a-writer", observedWriter: "string"},
		{name: "object", writer: invalidObject, observedWriter: "*object.Object"},
		{name: "nested object", writer: nestedObject, observedWriter: "*object.Object"},
	}

	stderrReader, stderrWriter, err := os.Pipe()
	if err != nil {
		t.Fatalf("creating stderr pipe: %v", err)
	}
	originalStderr := os.Stderr
	os.Stderr = stderrWriter
	defer func() {
		os.Stderr = originalStderr
		_ = stderrWriter.Close()
		_ = stderrReader.Close()
	}()

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			result := PrintObject([]any{tt.writer, value})
			errBlk, ok := result.(*ghelpers.GErrBlk)
			if !ok {
				t.Fatalf("PrintObject() returned %T, want *ghelpers.GErrBlk", result)
			}
			if errBlk.ExceptionType != excNames.IllegalArgumentException {
				t.Errorf("PrintObject() exception = %d, want IllegalArgumentException", errBlk.ExceptionType)
			}
			wantMessage := "_printObject: Expected io.Writer, observed " + tt.observedWriter
			if !strings.Contains(errBlk.ErrMsg, wantMessage) {
				t.Errorf("PrintObject() error = %q, want it to contain %q", errBlk.ErrMsg, wantMessage)
			}
		})
	}

	os.Stderr = originalStderr
	if err := stderrWriter.Close(); err != nil {
		t.Fatalf("closing stderr pipe writer: %v", err)
	}
	stderrOutput, err := io.ReadAll(stderrReader)
	if err != nil {
		t.Fatalf("reading captured stderr: %v", err)
	}
	if err := stderrReader.Close(); err != nil {
		t.Fatalf("closing stderr pipe reader: %v", err)
	}
	if len(stderrOutput) != 0 {
		t.Errorf("invalid PrintObject writers wrote to stderr: %q", stderrOutput)
	}
}

func TestPrintStreamPrintLinkedList(t *testing.T) {
	buf := new(bytes.Buffer)
	globals.InitStringPool()

	// Load the necessary gfunctions
	javaUtil.Load_Util_LinkedList()

	// Create a LinkedList object
	llObj := object.MakeEmptyObjectWithClassName(&types.ClassNameLinkedList)
	llObj.FieldTable = make(map[string]object.Field)

	// Case 1: Empty LinkedList
	// If we don't put a "value" field, _printLinkedList should return an error
	ret := PrintObject([]any{printStreamReceiver(buf), llObj})
	if _, ok := ret.(*ghelpers.GErrBlk); !ok {
		t.Errorf("PrintObject(Empty LL without value field) should return ghelpers.GErrBlk, got %T", ret)
	}

	// Correctly initialize LinkedList
	ghelpers.Invoke("java/util/LinkedList.<init>()V", []any{llObj})

	// Case 2: LinkedList with elements
	ghelpers.Invoke("java/util/LinkedList.add(Ljava/lang/Object;)Z", []any{llObj, makeStringObject("A")})
	ghelpers.Invoke("java/util/LinkedList.add(Ljava/lang/Object;)Z", []any{llObj, makeStringObject("B")})

	buf.Reset()
	PrintObject([]any{printStreamReceiver(buf), llObj})
	if got := buf.String(); got != "[A, B]" {
		t.Errorf("PrintObject(LinkedList) = %q; want '[A, B]'", got)
	}

	buf.Reset()
	PrintlnObject([]any{printStreamReceiver(buf), llObj})
	if got := buf.String(); got != "[A, B]\n" {
		t.Errorf("PrintlnObject(LinkedList) = %q; want '[A, B]\\n'", got)
	}

	// Case 3: LinkedList error cases
	// non-io.Writer (already covered by PrintObject/PrintlnObject initial check, but _printLinkedList has its own check)
	// Actually PrintObject checks writer if params[1] is null, but if not null, it passes it to _printObject or _printLinkedList.
	// _printLinkedList checks writer too.

	ret = PrintObject([]any{"not-a-writer", llObj})
	if _, ok := ret.(*ghelpers.GErrBlk); !ok {
		t.Errorf("_printLinkedList with invalid writer did not return ghelpers.GErrBlk")
	}

	// Case 4: null LinkedList
	buf.Reset()
	// To trigger null branch in _printLinkedList, we need params[1] to be *object.Object but representing Null
	PrintObject([]any{printStreamReceiver(buf), object.Null})
	// Actually PrintObject/PrintlnObject check object.IsNull(params[1]) and handle it themselves.
	// So they only call _printLinkedList if it is NOT null and matches classNameLinkedList.
	// This means the null branch in _printLinkedList might be unreachable via PrintObject/PrintlnObject.
	// But we can test it if we call _printLinkedList directly from another gfunction file (if it was exported).
	// Since it's not exported, we can only reach it if someone else calls it.
}

func TestPrintStreamPrintObjectNull(t *testing.T) {
	buf := new(bytes.Buffer)

	// print(null Object)
	buf.Reset()
	err := PrintObject([]any{printStreamReceiver(buf), nil})
	if err != nil {
		t.Fatalf("PrintObject with nil returned error: %v", err)
	}
	if got := buf.String(); got != "null" {
		t.Errorf("PrintObject(nil) output = %q; want 'null'", got)
	}

	// println(null Object)
	buf.Reset()
	err = PrintlnObject([]any{printStreamReceiver(buf), nil})
	if err != nil {
		t.Fatalf("PrintlnObject with nil returned error: %v", err)
	}
	if got := buf.String(); got != "null\n" {
		t.Errorf("PrintlnObject(nil) output = %q; want 'null\\n'", got)
	}
}

func TestPrintStreamObjectArguments(t *testing.T) {
	globals.InitGlobals("test")
	for _, method := range []struct {
		name string
		fn   func([]any) any
		want string
	}{
		{"print", PrintObject, "null"},
		{"println", PrintlnObject, "null\n"},
	} {
		t.Run(method.name, func(t *testing.T) {
			for _, arg := range []struct {
				name  string
				value any
			}{{"untyped nil", nil}, {"typed null", object.Null}} {
				t.Run(arg.name, func(t *testing.T) {
					buf := new(bytes.Buffer)
					if got := method.fn([]any{printStreamReceiver(buf), arg.value}); got != nil {
						t.Fatalf("null returned error: %v", got)
					}
					if got := buf.String(); got != method.want {
						t.Fatalf("output = %q, want %q", got, method.want)
					}
					got := method.fn([]any{"bad writer", arg.value})
					err, ok := got.(*ghelpers.GErrBlk)
					if !ok || err.ExceptionType != excNames.IllegalArgumentException {
						t.Fatalf("null with invalid writer returned %v, want IllegalArgumentException", got)
					}
				})
			}
			for _, arg := range []any{int64(0), "not an object"} {
				got := method.fn([]any{printStreamReceiver(new(bytes.Buffer)), arg})
				err, ok := got.(*ghelpers.GErrBlk)
				if !ok || err.ExceptionType != excNames.IllegalArgumentException {
					t.Errorf("invalid argument %T: got %v, want IllegalArgumentException", arg, got)
				}
			}
		})
	}
}

func TestPrintStreamErrorCases(t *testing.T) {
	invalidWriter := "not-a-writer"
	obj := makeStringObject("test")

	tests := []struct {
		name string
		f    func([]any) any
		args []any
	}{
		{"PrintlnV", PrintlnV, []any{invalidWriter}},
		{"PrintlnChar", PrintlnChar, []any{invalidWriter, int64('A')}},
		{"PrintlnBIS", PrintlnBIS, []any{invalidWriter, int64(1)}},
		{"PrintlnBoolean", PrintlnBoolean, []any{invalidWriter, int64(1)}},
		{"PrintlnLong", PrintlnLong, []any{invalidWriter, int64(1)}},
		{"PrintlnDouble", PrintlnDouble, []any{invalidWriter, 1.0}},
		{"PrintlnFloat", PrintlnFloat, []any{invalidWriter, 1.0}},
		{"PrintChar", PrintChar, []any{invalidWriter, int64('A')}},
		{"PrintBIS", PrintBIS, []any{invalidWriter, int64(1)}},
		{"PrintBoolean", PrintBoolean, []any{invalidWriter, int64(1)}},
		{"PrintLong", PrintLong, []any{invalidWriter, int64(1)}},
		{"PrintDouble", PrintDouble, []any{invalidWriter, 1.0}},
		{"PrintFloat", PrintFloat, []any{invalidWriter, 1.0}},
		{"Printf", Printf, []any{invalidWriter, makeStringObject("%s"), nil}},
		{"PrintString_Writer", PrintString, []any{invalidWriter, obj}},
		{"PrintString_Param", PrintString, []any{printStreamReceiver(new(bytes.Buffer)), "not-an-object"}},
		{"PrintObject_Writer", PrintObject, []any{invalidWriter, obj}},
		{"PrintlnObject_Writer", PrintlnObject, []any{invalidWriter, obj}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ret := tt.f(tt.args)
			if _, ok := ret.(*ghelpers.GErrBlk); !ok {
				t.Errorf("%s did not return GErrBlk, got %T", tt.name, ret)
			}
		})
	}
}

func TestPrintStreamBISInt8(t *testing.T) {
	buf := new(bytes.Buffer)

	// PrintlnBIS with int8
	buf.Reset()
	PrintlnBIS([]any{printStreamReceiver(buf), int8(42)})
	if got := buf.String(); got != "42\n" {
		t.Errorf("PrintlnBIS(int8(42)) = %q; want '42\\n'", got)
	}

	// PrintBIS with int8
	buf.Reset()
	PrintBIS([]any{printStreamReceiver(buf), int8(42)})
	if got := buf.String(); got != "42" {
		t.Errorf("PrintBIS(int8(42)) = %q; want '42'", got)
	}
}

func TestPrintStreamSpecialObjects(t *testing.T) {
	buf := new(bytes.Buffer)
	globals.InitGlobals("test")
	globals.InitStringPool()
	global := globals.GetGlobalRef()
	originalInvoker := global.FuncInvokeGFunction
	originalMethodSignatures := make(map[string]ghelpers.GMeth, len(ghelpers.MethodSignatures))
	maps.Copy(originalMethodSignatures, ghelpers.MethodSignatures)
	t.Cleanup(func() {
		global.FuncInvokeGFunction = originalInvoker
		ghelpers.MethodSignatures = originalMethodSignatures
	})

	// 1. BigDecimal
	javaMath.Load_Math_Big_Decimal()
	javaMath.Load_Math_Big_Integer()
	javaLang.Load_Lang_Thread_State()
	javaLang.Load_Lang_Thread()
	global.FuncInvokeGFunction = ghelpers.Invoke
	bdObj := object.MakeEmptyObjectWithClassName(&types.ClassNameBigDecimal)
	ghelpers.Invoke("java/math/BigDecimal.<init>(Ljava/lang/String;)V", []any{bdObj, makeStringObject("123.45")})
	buf.Reset()
	PrintObject([]any{printStreamReceiver(buf), bdObj})
	if got := buf.String(); got != "123.45" {
		t.Errorf("PrintObject(BigDecimal) = %q; want '123.45'", got)
	}
	buf.Reset()
	PrintlnObject([]any{printStreamReceiver(buf), bdObj})
	if got := buf.String(); got != "123.45\n" {
		t.Errorf("PrintlnObject(BigDecimal) = %q; want '123.45\\n'", got)
	}

	// 2. BigInteger
	javaMath.Load_Math_Big_Integer()
	biObj := object.MakeEmptyObjectWithClassName(&types.ClassNameBigInteger)
	ghelpers.Invoke("java/math/BigInteger.<init>(Ljava/lang/String;)V", []any{biObj, makeStringObject("987654321")})
	buf.Reset()
	PrintObject([]any{printStreamReceiver(buf), biObj})
	if got := buf.String(); got != "987654321" {
		t.Errorf("PrintObject(BigInteger) = %q; want '987654321'", got)
	}
	buf.Reset()
	PrintlnObject([]any{printStreamReceiver(buf), biObj})
	if got := buf.String(); got != "987654321\n" {
		t.Errorf("PrintlnObject(BigInteger) = %q; want '987654321\\n'", got)
	}

	// 4. ThreadState (needed for Thread)
	javaLang.Load_Lang_Thread_State()
	tsObj := object.MakeEmptyObjectWithClassName(&types.ClassNameThreadState)
	tsObj.FieldTable["value"] = object.Field{Ftype: types.Int, Fvalue: int64(1)} // RUNNABLE
	// To make it look like a real Thread.State object that ThreadStateToString expects
	tsObj.FieldTable["name"] = object.Field{Ftype: "Ljava/lang/String;", Fvalue: makeStringObject("RUNNABLE")}
	// ThreadState is an enum, toString should return its name.
	buf.Reset()
	PrintObject([]any{printStreamReceiver(buf), tsObj})
	if got := buf.String(); got != "RUNNABLE" {
		t.Errorf("PrintObject(ThreadState) = %q; want 'RUNNABLE'", got)
	}
	buf.Reset()
	PrintlnObject([]any{printStreamReceiver(buf), tsObj})
	if got := buf.String(); got != "RUNNABLE\n" {
		t.Errorf("PrintlnObject(ThreadState) = %q; want 'RUNNABLE\\n'", got)
	}

	// 3. Thread
	javaLang.Load_Lang_Thread()
	_ = statics.AddStatic("java/lang/Thread.MIN_PRIORITY", statics.Static{Type: types.Int, Value: int64(1)})
	_ = statics.AddStatic("java/lang/Thread.MAX_PRIORITY", statics.Static{Type: types.Int, Value: int64(10)})
	_ = statics.AddStatic("java/lang/Thread.NORM_PRIORITY", statics.Static{Type: types.Int, Value: int64(5)})

	threadObj := object.MakeEmptyObjectWithClassName(&types.ClassNameThread)
	threadObj.KlassName = types.StringPoolThreadIndex
	threadObj.ThMutex = new(sync.RWMutex)
	threadObj.FieldTable["ID"] = object.Field{Ftype: types.Long, Fvalue: int64(1)}
	threadObj.FieldTable["name"] = object.Field{Ftype: "Ljava/lang/String;", Fvalue: makeStringObject("TestThread")}
	threadObj.FieldTable["priority"] = object.Field{Ftype: types.Int, Fvalue: int64(5)}
	threadObj.FieldTable["state"] = object.Field{Ftype: types.Int, Fvalue: int64(1)} // RUNNABLE
	threadObj.FieldTable["value"] = object.Field{Ftype: types.Int, Fvalue: int64(0)} // Unused but might be checked

	buf.Reset()
	ret := PrintObject([]any{printStreamReceiver(buf), threadObj})
	if errBlk, ok := ret.(*ghelpers.GErrBlk); ok {
		t.Fatalf("PrintObject(Thread) returned error: %s", errBlk.ErrMsg)
	}
	got := buf.String()
	if !strings.Contains(got, "Thread[ID=1, Name=TestThread, Priority=5, State=RUNNABLE]") {
		t.Errorf("PrintObject(Thread) = %q; unexpected format", got)
	}
	buf.Reset()
	PrintlnObject([]any{printStreamReceiver(buf), threadObj})
	if got := buf.String(); got != "Thread[ID=1, Name=TestThread, Priority=5, State=RUNNABLE]\n" {
		t.Errorf("PrintlnObject(Thread) = %q; unexpected format", got)
	}
}

func TestPrintStreamPrintObjectWriteError(t *testing.T) {
	globals.InitGlobals("test")
	globals.InitStringPool()
	writeErr := errors.New("write failed")
	for _, printFunc := range []struct {
		name string
		fn   func([]any) any
	}{
		{name: "print", fn: PrintObject},
		{name: "println", fn: PrintlnObject},
	} {
		t.Run(printFunc.name, func(t *testing.T) {
			result := printFunc.fn([]any{printStreamReceiver(failingWriter{err: writeErr}), makeStringObject("value")})
			errBlk, ok := result.(*ghelpers.GErrBlk)
			if !ok {
				t.Fatalf("%s returned %T, want *ghelpers.GErrBlk", printFunc.name, result)
			}
			if !strings.Contains(errBlk.ErrMsg, writeErr.Error()) {
				t.Errorf("%s error = %q, want it to contain %q", printFunc.name, errBlk.ErrMsg, writeErr.Error())
			}
		})
	}
}

func TestPrintStreamPrintObjectSpecialValues(t *testing.T) {
	globals.InitGlobals("test")
	globals.InitStringPool()
	global := globals.GetGlobalRef()
	originalInvoker := global.FuncInvokeGFunction
	originalMethodSignatures := make(map[string]ghelpers.GMeth, len(ghelpers.MethodSignatures))
	maps.Copy(originalMethodSignatures, ghelpers.MethodSignatures)
	t.Cleanup(func() {
		global.FuncInvokeGFunction = originalInvoker
		ghelpers.MethodSignatures = originalMethodSignatures
	})

	javaLang.Load_Lang_Thread()
	javaLang.Load_Lang_Thread_State()
	javaMath.Load_Math_Big_Integer()
	javaMath.Load_Math_Big_Decimal()
	javaTime.Load_Time_LocalDate()
	javaTime.Load_Time_LocalTime()
	javaTime.Load_Time_LocalDateTime()
	javaUtil.Load_Util_Locale()
	global.FuncInvokeGFunction = ghelpers.Invoke

	bigInteger := object.MakeEmptyObjectWithClassName(&types.ClassNameBigInteger)
	if result := ghelpers.Invoke("java/math/BigInteger.<init>(Ljava/lang/String;)V",
		[]any{bigInteger, makeStringObject("-9876543210")}); result != nil {
		t.Fatalf("BigInteger constructor returned %v", result)
	}

	bigDecimal := object.MakeEmptyObjectWithClassName(&types.ClassNameBigDecimal)
	if result := ghelpers.Invoke("java/math/BigDecimal.<init>(Ljava/lang/String;)V",
		[]any{bigDecimal, makeStringObject("123.4500")}); result != nil {
		t.Fatalf("BigDecimal constructor returned %v", result)
	}

	localDateTimeResult := ghelpers.Invoke("java/time/LocalDateTime.of(IIIIII)Ljava/time/LocalDateTime;",
		[]any{int64(2026), int64(6), int64(24), int64(14), int64(30), int64(15)})
	localDateTime, ok := localDateTimeResult.(*object.Object)
	if !ok {
		t.Fatalf("LocalDateTime factory returned %T, want *object.Object", localDateTimeResult)
	}

	locale := ghelpers.LocToObject(ghelpers.Loc{Language: "en", Country: "US", Script: "Latn"})
	localeClassName := "java/util/Locale"
	locale.KlassName = object.StringPoolIndexFromGoString(localeClassName)

	thread := object.MakeEmptyObjectWithClassName(&types.ClassNameThread)
	thread.FieldTable["ID"] = object.Field{Ftype: types.Long, Fvalue: int64(17)}
	thread.FieldTable["name"] = object.Field{Ftype: types.Ref, Fvalue: makeStringObject("worker")}
	thread.FieldTable["priority"] = object.Field{Ftype: types.Int, Fvalue: int64(7)}
	thread.FieldTable["state"] = object.Field{Ftype: types.Int, Fvalue: int64(3)}

	classObjectClassName := "java/lang/Class"
	classObject := object.MakeEmptyObjectWithClassName(&classObjectClassName)
	classObject.FieldTable["name"] = object.Field{
		Ftype:  types.StringClassRef,
		Fvalue: makeStringObject("java.lang.String"),
	}

	objectClassName := "java/lang/Object"
	emptyObject := object.MakeEmptyObjectWithClassName(&objectClassName)

	tests := []struct {
		name  string
		value *object.Object
		want  string
	}{
		{name: "String", value: makeStringObject("string value"), want: "string value"},
		{name: "BigInteger", value: bigInteger, want: "-9876543210"},
		{name: "BigDecimal with scale", value: bigDecimal, want: "123.4500"},
		{name: "LocalDateTime", value: localDateTime, want: "2026-06-24T14:30:15"},
		{name: "Locale", value: locale, want: "en_US_#Latn"},
		{name: "Thread", value: thread, want: "Thread[ID=17, Name=worker, Priority=7, State=WAITING]"},
		{name: "Class", value: classObject, want: "Class[name=java.lang.String]"},
		{name: "Object", value: emptyObject, want: "Object[]"},
	}

	states := []struct {
		value int64
		name  string
	}{
		{value: 0, name: "NEW"},
		{value: 1, name: "RUNNABLE"},
		{value: 2, name: "BLOCKED"},
		{value: 3, name: "WAITING"},
		{value: 4, name: "TIMED_WAITING"},
		{value: 5, name: "TERMINATED"},
	}
	for _, state := range states {
		tests = append(tests, struct {
			name  string
			value *object.Object
			want  string
		}{
			name:  "Thread.State/" + state.name,
			value: object.MakePrimitiveObject(types.ClassNameThreadState, types.Int, state.value),
			want:  state.name,
		})
	}

	buf := new(bytes.Buffer)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf.Reset()
			if result := PrintObject([]any{printStreamReceiver(buf), tt.value}); result != nil {
				t.Errorf("PrintObject(%s) returned %v, want nil", tt.name, result)
			}
			if got := buf.String(); got != tt.want {
				t.Errorf("PrintObject(%s) = %q, want %q", tt.name, got, tt.want)
			}
		})
	}
}

func TestPrintStreamPrintStringNull(t *testing.T) {
	buf := new(bytes.Buffer)

	// PrintString with null object
	buf.Reset()
	PrintString([]any{printStreamReceiver(buf), object.Null})
	if got := buf.String(); got != "null" {
		t.Errorf("PrintString(null) = %q; want 'null'", got)
	}

	// PrintlnString with null object
	buf.Reset()
	PrintlnString([]any{printStreamReceiver(buf), object.Null})
	if got := buf.String(); got != "null\n" {
		t.Errorf("PrintlnString(null) = %q; want 'null\\n'", got)
	}
}

func TestPrintStreamWriteFromByteArray(t *testing.T) {
	buf := new(bytes.Buffer)

	// Case 1: Success
	buf.Reset()
	str := "Hello World"
	strObj := makeStringObject(str)
	ret := printstreamWriteFromByteArray([]any{printStreamReceiver(buf), strObj})
	if ret != nil {
		t.Errorf("printstreamWriteFromByteArray returned error: %v", ret)
	}
	if got := buf.String(); got != str {
		t.Errorf("printstreamWriteFromByteArray output = %q; want %q", got, str)
	}

	// Case 2: Invalid writer
	ret = printstreamWriteFromByteArray([]any{"not-a-writer", strObj})
	if _, ok := ret.(*ghelpers.GErrBlk); !ok {
		t.Errorf("printstreamWriteFromByteArray with invalid writer did not return GErrBlk, got %T", ret)
	}

	// Case 3: Invalid byteArrayObj
	ret = printstreamWriteFromByteArray([]any{printStreamReceiver(buf), "not-an-object"})
	if _, ok := ret.(*ghelpers.GErrBlk); !ok {
		t.Errorf("printstreamWriteFromByteArray with invalid object did not return GErrBlk, got %T", ret)
	}
}

func TestPrintStreamConstructors(t *testing.T) {
	Load_Io_PrintStream()

	// Check registration of all PrintStream.<init> signatures
	trappedSignatures := []struct {
		sig   string
		slots int
	}{
		{"java/io/PrintStream.<init>(Ljava/io/OutputStream;ZLjava/lang/String;)V", 3},
		{"java/io/PrintStream.<init>(Ljava/io/OutputStream;ZLjava/nio/charset/Charset;)V", 3},
		{"java/io/PrintStream.<init>(Ljava/io/File;Ljava/lang/String;)V", 2},
		{"java/io/PrintStream.<init>(Ljava/io/File;Ljava/nio/charset/Charset;)V", 2},
		{"java/io/PrintStream.<init>(Ljava/lang/String;Ljava/lang/String;)V", 2},
		{"java/io/PrintStream.<init>(Ljava/lang/String;Ljava/nio/charset/Charset;)V", 2},
	}

	for _, tt := range trappedSignatures {
		gm, ok := ghelpers.MethodSignatures[tt.sig]
		if !ok {
			t.Errorf("Signature %s not registered", tt.sig)
			continue
		}
		if gm.ParamSlots != tt.slots {
			t.Errorf("Signature %s ParamSlots = %d; want %d", tt.sig, gm.ParamSlots, tt.slots)
		}
		// Trapped constructors should return a trap block / error when invoked
		res := gm.GFunction(nil)
		if _, ok := res.(*ghelpers.GErrBlk); !ok {
			t.Errorf("Signature %s did not invoke TrapFunction, returned %v", tt.sig, res)
		}
	}

	implementedSignatures := []struct {
		sig   string
		slots int
	}{
		{"java/io/PrintStream.<init>(Ljava/io/OutputStream;)V", 1},
		{"java/io/PrintStream.<init>(Ljava/io/OutputStream;Z)V", 2},
		{"java/io/PrintStream.<init>(Ljava/io/File;)V", 1},
		{"java/io/PrintStream.<init>(Ljava/lang/String;)V", 1},
	}

	for _, tt := range implementedSignatures {
		gm, ok := ghelpers.MethodSignatures[tt.sig]
		if !ok {
			t.Errorf("Signature %s not registered", tt.sig)
			continue
		}
		if gm.ParamSlots != tt.slots {
			t.Errorf("Signature %s ParamSlots = %d; want %d", tt.sig, gm.ParamSlots, tt.slots)
		}
	}

	// Test initPrintStreamOutputStream & initPrintStreamOutputStreamBoolean
	psClassName := "java/io/PrintStream"
	fosClassName := "java/io/FileOutputStream"
	psObj := object.MakeEmptyObjectWithClassName(&psClassName)
	underlying := object.MakeEmptyObjectWithClassName(&fosClassName)
	underlying.FieldTable[ghelpers.FilePath] = object.Field{Ftype: "[B", Fvalue: []byte("/dev/null")}
	underlying.FieldTable[ghelpers.FileHandle] = object.Field{Ftype: "Ljava/lang/Object;", Fvalue: nil}

	res := initPrintStreamOutputStream([]any{psObj, underlying})
	if res != nil {
		t.Errorf("initPrintStreamOutputStream error: %v", res)
	}
	if psObj.FieldTable[ghelpers.FilePath].Fvalue == nil {
		t.Errorf("initPrintStreamOutputStream did not copy FilePath")
	}

	// Test with null underlying OutputStream
	res = initPrintStreamOutputStream([]any{psObj, nil})
	if _, ok := res.(*ghelpers.GErrBlk); !ok {
		t.Errorf("initPrintStreamOutputStream with nil did not return GErrBlk")
	}

	psObj2 := object.MakeEmptyObjectWithClassName(&psClassName)
	res = initPrintStreamOutputStreamBoolean([]any{psObj2, underlying, int64(1)})
	if res != nil {
		t.Errorf("initPrintStreamOutputStreamBoolean error: %v", res)
	}
	if psObj2.FieldTable[ghelpers.FilePath].Fvalue == nil {
		t.Errorf("initPrintStreamOutputStreamBoolean did not copy FilePath")
	}
	if fldOut, ok := psObj2.FieldTable["out"]; !ok || fldOut.Ftype != "java/io/OutputStream" || fldOut.Fvalue != underlying {
		t.Errorf("initPrintStreamOutputStreamBoolean out field = %+v; want Ftype java/io/OutputStream and Fvalue underlying", fldOut)
	}

	res = initPrintStreamOutputStreamBoolean([]any{psObj2, nil, int64(1)})
	if _, ok := res.(*ghelpers.GErrBlk); !ok {
		t.Errorf("initPrintStreamOutputStreamBoolean with nil did not return GErrBlk")
	}
}

func TestPrintStreamWrappingByteArrayOutputStream(t *testing.T) {
	globals.InitGlobals("test")
	globals.InitStringPool()
	Load_Io_PrintStream()
	Load_Io_ByteArrayOutputStream()

	baosClassName := "java/io/ByteArrayOutputStream"
	baosObj := object.MakeEmptyObjectWithClassName(&baosClassName)
	ByteArrayOutputStreamInit([]any{baosObj})

	psClassName := "java/io/PrintStream"
	psObj := object.MakeEmptyObjectWithClassName(&psClassName)

	// new PrintStream(byteArrayOutputStream, true)
	res := initPrintStreamOutputStreamBoolean([]any{psObj, baosObj, true})
	if res != nil {
		t.Fatalf("initPrintStreamOutputStreamBoolean failed: %v", res)
	}

	if fldOut, ok := psObj.FieldTable["out"]; !ok || fldOut.Ftype != "java/io/OutputStream" || fldOut.Fvalue != baosObj {
		t.Errorf("PrintStream out field = %+v; want Ftype java/io/OutputStream and Fvalue baosObj", fldOut)
	}

	// Print formatted text and string line to PrintStream
	fmtObj := makeStringObject("Count: %d, Message: %s")
	intArg := object.MakePrimitiveObject("java/lang/Integer", types.Int, int64(7))
	strArg := makeStringObject("ok")
	argsObj := object.MakeArrayFromRawArray([]*object.Object{intArg, strArg})

	Printf([]any{psObj, fmtObj, argsObj})
	PrintlnV([]any{psObj})
	PrintlnString([]any{psObj, makeStringObject("Second line")})

	// Check ByteArrayOutputStream content
	strResult := ByteArrayOutputStreamToString([]any{baosObj})
	strObj, ok := strResult.(*object.Object)
	if !ok {
		t.Fatalf("ByteArrayOutputStreamToString returned %T; want *object.Object", strResult)
	}
	gotStr := object.GoStringFromStringObject(strObj)
	expected := "Count: 7, Message: ok\nSecond line\n"
	if gotStr != expected {
		t.Errorf("Captured ByteArrayOutputStream output = %q; want %q", gotStr, expected)
	}

	// Also test initPrintStreamOutputStream (without boolean)
	baosObj2 := object.MakeEmptyObjectWithClassName(&baosClassName)
	ByteArrayOutputStreamInit([]any{baosObj2})
	psObj2 := object.MakeEmptyObjectWithClassName(&psClassName)
	res2 := initPrintStreamOutputStream([]any{psObj2, baosObj2})
	if res2 != nil {
		t.Fatalf("initPrintStreamOutputStream failed: %v", res2)
	}
	if fldOut, ok := psObj2.FieldTable["out"]; !ok || fldOut.Ftype != "java/io/OutputStream" || fldOut.Fvalue != baosObj2 {
		t.Errorf("PrintStream out field = %+v; want Ftype java/io/OutputStream and Fvalue baosObj2", fldOut)
	}

	PrintlnString([]any{psObj2, makeStringObject("Direct write")})
	strResult2 := ByteArrayOutputStreamToString([]any{baosObj2})
	strObj2 := strResult2.(*object.Object)
	if got := object.GoStringFromStringObject(strObj2); got != "Direct write\n" {
		t.Errorf("Captured output = %q; want 'Direct write\\n'", got)
	}
}

func TestPrintStreamWithObjectReceiver(t *testing.T) {
	globals.InitGlobals("test")
	globals.InitStringPool()
	Load_Io_PrintStream()

	// Create a buffer and wrap it in an os.File or custom writer in PrintStream object
	buf := new(bytes.Buffer)
	psClassName := "java/io/PrintStream"
	psObj := object.MakeEmptyObjectWithClassName(&psClassName)
	psObj.FieldTable[ghelpers.FileHandle] = object.Field{Ftype: "Ljava/lang/Object;", Fvalue: buf}

	// Test Printf with *object.Object as params[0]
	fmtObj := makeStringObject("Hello %s %d")
	strArg := makeStringObject("world")
	intArg := object.MakePrimitiveObject("java/lang/Integer", types.Int, int64(42))

	argsObj := object.MakeArrayFromRawArray([]*object.Object{strArg, intArg})

	ret := Printf([]any{psObj, fmtObj, argsObj})
	if ret != psObj {
		t.Errorf("Printf should return params[0] (psObj), got %v", ret)
	}
	if got := buf.String(); got != "Hello world 42" {
		t.Errorf("Printf output = %q; want 'Hello world 42'", got)
	}

	// Test PrintString, PrintlnString, PrintlnV, PrintlnLong with psObj
	buf.Reset()
	PrintlnString([]any{psObj, makeStringObject("Line 1")})
	PrintString([]any{psObj, makeStringObject("Line 2")})
	PrintlnV([]any{psObj})
	PrintlnLong([]any{psObj, int64(99)})

	expected := "Line 1\nLine 2\n99\n"
	if got := buf.String(); got != expected {
		t.Errorf("Print operations output = %q; want %q", got, expected)
	}

	// Test PrintFlush
	ret = PrintFlush([]any{psObj})
	if ret != nil {
		t.Errorf("PrintFlush returned error: %v", ret)
	}

	// Test error when psObj has no writer or out field
	emptyPsObj := object.MakeEmptyObjectWithClassName(&psClassName)
	ret = Printf([]any{emptyPsObj, makeStringObject("test"), object.MakeArrayFromRawArray([]*object.Object{})})
	if _, isErr := ret.(*ghelpers.GErrBlk); !isErr {
		t.Errorf("Printf with emptyPsObj should return GErrBlk, got %v", ret)
	}
}

func TestInitPrintStreamFile_And_String(t *testing.T) {
	globals.InitGlobals("test")
	globals.InitStringPool()

	tmpDir := os.TempDir()
	filePath := filepath.Join(tmpDir, "ps_file_test.txt")
	defer os.Remove(filePath)

	psClassName := "java/io/PrintStream"
	psObj := object.MakeEmptyObjectWithClassName(&psClassName)
	fileObj := makeJavaFileObj(filePath)

	res := initPrintStreamFile([]any{psObj, fileObj})
	if res != nil {
		t.Fatalf("initPrintStreamFile failed: %v", res)
	}
	_ = PrintFlush([]any{psObj})
	if fld, ok := psObj.FieldTable[ghelpers.FileHandle]; ok && fld.Fvalue != nil {
		if closer, ok := fld.Fvalue.(io.Closer); ok {
			_ = closer.Close()
		}
	}

	// initPrintStreamString
	psObj2 := object.MakeEmptyObjectWithClassName(&psClassName)
	res2 := initPrintStreamString([]any{psObj2, object.StringObjectFromGoString(filePath)})
	if res2 != nil {
		t.Fatalf("initPrintStreamString failed: %v", res2)
	}
	_ = PrintFlush([]any{psObj2})
	if fld, ok := psObj2.FieldTable[ghelpers.FileHandle]; ok && fld.Fvalue != nil {
		if closer, ok := fld.Fvalue.(io.Closer); ok {
			_ = closer.Close()
		}
	}
}

func TestPrintStream_WriteFromByteArray(t *testing.T) {
	globals.InitGlobals("test")
	globals.InitStringPool()

	buf := new(bytes.Buffer)
	psClassName := "java/io/PrintStream"
	psObj := object.MakeEmptyObjectWithClassName(&psClassName)
	psObj.FieldTable[ghelpers.FileHandle] = object.Field{Ftype: "Ljava/lang/Object;", Fvalue: buf}

	data := []types.JavaByte{72, 101, 108, 108, 111} // "Hello"
	bObj := object.MakePrimitiveObject("[B", types.JavaByteArray, data)

	// write([B)V
	res := printstreamWriteFromByteArray([]any{psObj, bObj})
	if res != nil {
		t.Fatalf("printstreamWriteFromByteArray([B) error: %v", res)
	}
	if buf.String() != "Hello" {
		t.Errorf("Expected 'Hello', got %q", buf.String())
	}

	// write([BII)V
	buf.Reset()
	res = printstreamWriteFromByteArray([]any{psObj, bObj, int64(1), int64(3)})
	if res != nil {
		t.Fatalf("printstreamWriteFromByteArray([BII) error: %v", res)
	}
	if buf.String() != "ell" {
		t.Errorf("Expected 'ell', got %q", buf.String())
	}

	// Error cases
	// Invalid writer
	errRes := printstreamWriteFromByteArray([]any{object.MakeEmptyObject(), bObj})
	if _, isErr := errRes.(*ghelpers.GErrBlk); !isErr {
		t.Errorf("Expected GErrBlk for invalid writer, got %v", errRes)
	}

	// Invalid byte array
	errRes = printstreamWriteFromByteArray([]any{psObj, "not-an-object"})
	if _, isErr := errRes.(*ghelpers.GErrBlk); !isErr {
		t.Errorf("Expected GErrBlk for invalid byte array, got %v", errRes)
	}

	// Out of bounds
	errRes = printstreamWriteFromByteArray([]any{psObj, bObj, int64(-1), int64(3)})
	if _, isErr := errRes.(*ghelpers.GErrBlk); !isErr {
		t.Errorf("Expected GErrBlk for negative offset, got %v", errRes)
	}

	// PrintFlush with invalid writer
	errRes = PrintFlush([]any{object.MakeEmptyObject()})
	if _, isErr := errRes.(*ghelpers.GErrBlk); !isErr {
		t.Errorf("Expected GErrBlk for PrintFlush with invalid writer, got %v", errRes)
	}
}

func TestLoad_Io_PrintStream_NoTraps(t *testing.T) {
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)

	Load_Io_PrintStream()

	trapPtr := reflect.ValueOf(ghelpers.TrapFunction).Pointer()
	for sig, gm := range ghelpers.MethodSignatures {
		if reflect.ValueOf(gm.GFunction).Pointer() == trapPtr {
			t.Fatalf("PrintStream signature %s still uses TrapFunction", sig)
		}
	}

	checks := []struct {
		key   string
		slots int
		fn    func([]any) any
	}{
		{"java/io/PrintStream.<init>(Ljava/io/OutputStream;ZLjava/lang/String;)V", 3, initPrintStreamOutputStreamBooleanCharsetName},
		{"java/io/PrintStream.<init>(Ljava/io/OutputStream;ZLjava/nio/charset/Charset;)V", 3, initPrintStreamOutputStreamBooleanCharset},
		{"java/io/PrintStream.<init>(Ljava/io/File;Ljava/lang/String;)V", 2, initPrintStreamFileCharsetName},
		{"java/io/PrintStream.<init>(Ljava/io/File;Ljava/nio/charset/Charset;)V", 2, initPrintStreamFileCharset},
		{"java/io/PrintStream.<init>(Ljava/lang/String;Ljava/lang/String;)V", 2, initPrintStreamStringCharsetName},
		{"java/io/PrintStream.<init>(Ljava/lang/String;Ljava/nio/charset/Charset;)V", 2, initPrintStreamStringCharset},
		{"java/io/PrintStream.append(C)Ljava/io/PrintStream;", 1, printStreamAppendChar},
		{"java/io/PrintStream.append(Ljava/lang/CharSequence;)Ljava/io/PrintStream;", 1, printStreamAppendCharSeq},
		{"java/io/PrintStream.append(Ljava/lang/CharSequence;II)Ljava/io/PrintStream;", 3, printStreamAppendCharSeqRange},
		{"java/io/PrintStream.charset()Ljava/nio/charset/Charset;", 0, printStreamCharset},
		{"java/io/PrintStream.checkError()Z", 0, printStreamCheckError},
		{"java/io/PrintStream.close()V", 0, printStreamClose},
		{"java/io/PrintStream.format(Ljava/util/Locale;Ljava/lang/String;[Ljava/lang/Object;)Ljava/io/PrintStream;", 3, PrintfLocale},
		{"java/io/PrintStream.printf(Ljava/util/Locale;Ljava/lang/String;[Ljava/lang/Object;)Ljava/io/PrintStream;", 3, PrintfLocale},
		{"java/io/PrintStream.write(I)V", 1, printStreamWriteByte},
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

func TestPrintStream_CharsetConstructorsAndCharsetGetter(t *testing.T) {
	globals.InitGlobals("test")
	dir := t.TempDir()
	psCls := "java/io/PrintStream"

	// 1. (OutputStream, boolean, String)
	outBuf := new(bytes.Buffer)
	underOut := printStreamReceiver(outBuf)
	ps1 := object.MakeEmptyObjectWithClassName(&psCls)
	if res := initPrintStreamOutputStreamBooleanCharsetName([]any{ps1, underOut, types.JavaBoolTrue, object.StringObjectFromGoString("latin1")}); res != nil {
		t.Fatalf("initPrintStreamOutputStreamBooleanCharsetName failed: %v", res)
	}
	cs1 := printStreamCharset([]any{ps1}).(*object.Object)
	if name, ok := ghelpers.ExtractCharsetName(cs1); !ok || name != "ISO-8859-1" {
		t.Fatalf("expected ISO-8859-1, got %q (ok=%v)", name, ok)
	}

	// 2. (OutputStream, boolean, Charset)
	ps2 := object.MakeEmptyObjectWithClassName(&psCls)
	csUTF16BE := makeTestCharsetObj("UTF-16BE")
	if res := initPrintStreamOutputStreamBooleanCharset([]any{ps2, underOut, types.JavaBoolFalse, csUTF16BE}); res != nil {
		t.Fatalf("initPrintStreamOutputStreamBooleanCharset failed: %v", res)
	}
	if gotCS := printStreamCharset([]any{ps2}); gotCS != csUTF16BE {
		t.Fatalf("expected exact Charset object back")
	}

	// 3. (File, String) & (File, Charset)
	f1 := filepath.Join(dir, "ps_f1.txt")
	ps3 := object.MakeEmptyObjectWithClassName(&psCls)
	if res := initPrintStreamFileCharsetName([]any{ps3, makeJavaFileObj(f1), object.StringObjectFromGoString("UTF-8")}); res != nil {
		t.Fatalf("initPrintStreamFileCharsetName failed: %v", res)
	}
	_ = printStreamAppendCharSeq([]any{ps3, object.StringObjectFromGoString("file1")})
	_ = printStreamClose([]any{ps3})
	if data, err := os.ReadFile(f1); err != nil || string(data) != "file1" {
		t.Fatalf("expected %q, got %q (err=%v)", "file1", string(data), err)
	}

	f2 := filepath.Join(dir, "ps_f2.txt")
	ps4 := object.MakeEmptyObjectWithClassName(&psCls)
	if res := initPrintStreamFileCharset([]any{ps4, makeJavaFileObj(f2), makeTestCharsetObj("ISO-8859-1")}); res != nil {
		t.Fatalf("initPrintStreamFileCharset failed: %v", res)
	}
	_ = printStreamAppendCharSeq([]any{ps4, object.StringObjectFromGoString("café")})
	_ = printStreamClose([]any{ps4})
	if data, err := os.ReadFile(f2); err != nil || !bytes.Equal(data, []byte{'c', 'a', 'f', 0xE9}) {
		t.Fatalf("expected ISO-8859-1 bytes for café, got %x (err=%v)", data, err)
	}

	// 4. (String, String) & (String, Charset)
	f3 := filepath.Join(dir, "ps_s1.txt")
	ps5 := object.MakeEmptyObjectWithClassName(&psCls)
	if res := initPrintStreamStringCharsetName([]any{ps5, object.StringObjectFromGoString(f3), object.StringObjectFromGoString("US-ASCII")}); res != nil {
		t.Fatalf("initPrintStreamStringCharsetName failed: %v", res)
	}
	_ = printStreamAppendChar([]any{ps5, int64('A')})
	_ = printStreamClose([]any{ps5})
	if data, err := os.ReadFile(f3); err != nil || string(data) != "A" {
		t.Fatalf("expected %q, got %q (err=%v)", "A", string(data), err)
	}

	f4 := filepath.Join(dir, "ps_s2.txt")
	ps6 := object.MakeEmptyObjectWithClassName(&psCls)
	if res := initPrintStreamStringCharset([]any{ps6, object.StringObjectFromGoString(f4), makeTestCharsetObj("UTF-8")}); res != nil {
		t.Fatalf("initPrintStreamStringCharset failed: %v", res)
	}
	_ = printStreamClose([]any{ps6})

	// Default charset() when no charset field set
	psDefault := printStreamReceiver(new(bytes.Buffer))
	csDef := printStreamCharset([]any{psDefault}).(*object.Object)
	if name, ok := ghelpers.ExtractCharsetName(csDef); !ok || name != "UTF-8" {
		t.Fatalf("expected default UTF-8, got %q (ok=%v)", name, ok)
	}

	// Error cases
	if geb, ok := initPrintStreamOutputStreamBooleanCharsetName([]any{object.MakeEmptyObject(), underOut, types.JavaBoolFalse, object.StringObjectFromGoString("BOGUS")}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.UnsupportedEncodingException {
		t.Fatalf("expected UnsupportedEncodingException, got %v", geb)
	}
	if geb, ok := initPrintStreamFileCharsetName([]any{object.MakeEmptyObject(), object.Null, object.StringObjectFromGoString("UTF-8")}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null File, got %v", geb)
	}
	if geb, ok := initPrintStreamStringCharset([]any{object.MakeEmptyObject(), object.StringObjectFromGoString(f4), object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null Charset, got %v", geb)
	}
}

func TestPrintStream_Append_PrintfLocale_WriteByte_CheckError_Close(t *testing.T) {
	globals.InitGlobals("test")

	buf := new(bytes.Buffer)
	ps := printStreamReceiver(buf)

	// append(C), append(CharSequence), append(null), append(CharSequence, int, int), append(null, 1, 3)
	if ret := printStreamAppendChar([]any{ps, int64('!')}); ret != ps {
		t.Fatalf("append(C) expected receiver, got %v", ret)
	}
	if ret := printStreamAppendCharSeq([]any{ps, object.StringObjectFromGoString("abc")}); ret != ps {
		t.Fatalf("append(CharSequence) expected receiver, got %v", ret)
	}
	if ret := printStreamAppendCharSeq([]any{ps, object.Null}); ret != ps {
		t.Fatalf("append(null) expected receiver, got %v", ret)
	}
	if ret := printStreamAppendCharSeqRange([]any{ps, object.StringObjectFromGoString("hello"), int64(1), int64(4)}); ret != ps {
		t.Fatalf("append(csq, start, end) expected receiver, got %v", ret)
	}
	if ret := printStreamAppendCharSeqRange([]any{ps, object.Null, int64(1), int64(3)}); ret != ps {
		t.Fatalf("append(null, 1, 3) expected receiver, got %v", ret)
	}
	if buf.String() != "!abcnull" + "ell" + "ul" {
		t.Fatalf("unexpected append output: %q", buf.String())
	}

	// append(csq, start, end) OOB -> IndexOutOfBoundsException
	if geb, ok := printStreamAppendCharSeqRange([]any{ps, object.StringObjectFromGoString("hi"), int64(0), int64(5)}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IndexOutOfBoundsException {
		t.Fatalf("expected IndexOutOfBoundsException, got %v", geb)
	}

	// format/printf(Locale, String, Object[])
	buf.Reset()
	loc := ghelpers.LocToObject(ghelpers.Loc{Language: "en", Country: "US"})
	args := makeObjectRefArray(object.StringObjectFromGoString("World"))
	if ret := PrintfLocale([]any{ps, loc, object.StringObjectFromGoString("Hi %s"), args}); ret != ps {
		t.Fatalf("PrintfLocale expected receiver, got %v", ret)
	}
	if ret := PrintfLocale([]any{ps, object.Null, object.StringObjectFromGoString("!"), object.Null}); ret != ps {
		t.Fatalf("PrintfLocale(null locale, null args) expected receiver, got %v", ret)
	}
	if buf.String() != "Hi World!" {
		t.Fatalf("unexpected PrintfLocale output: %q", buf.String())
	}
	if geb, ok := PrintfLocale([]any{ps, loc, object.Null, args}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null format in PrintfLocale, got %v", geb)
	}

	// write(I)V writes low 8 bits
	buf.Reset()
	if res := printStreamWriteByte([]any{ps, int64(0x141)}); res != nil { // low byte 0x41 = 'A'
		t.Fatalf("printStreamWriteByte failed: %v", res)
	}
	if buf.String() != "A" {
		t.Fatalf("expected %q from write(0x141), got %q", "A", buf.String())
	}

	// checkError() is false before any error
	if ce := printStreamCheckError([]any{ps}); ce != types.JavaBoolFalse {
		t.Fatalf("expected checkError() == JavaBoolFalse, got %v", ce)
	}

	// Failing writer sets trouble -> checkError() returns JavaBoolTrue
	failPS := printStreamReceiver(failingWriter{err: errors.New("boom")})
	if res := printStreamWriteByte([]any{failPS, int64('x')}); res != nil {
		t.Fatalf("write(I) on PrintStream must not throw IOException, got %v", res)
	}
	if ce := printStreamCheckError([]any{failPS}); ce != types.JavaBoolTrue {
		t.Fatalf("expected checkError() == JavaBoolTrue after write error, got %v", ce)
	}

	// close() is idempotent and subsequent write sets trouble
	if res := printStreamClose([]any{ps}); res != nil {
		t.Fatalf("close() failed: %v", res)
	}
	if res := printStreamClose([]any{ps}); res != nil {
		t.Fatalf("second close() failed: %v", res)
	}
	_ = printStreamWriteByte([]any{ps, int64('z')})
	if ce := printStreamCheckError([]any{ps}); ce != types.JavaBoolTrue {
		t.Fatalf("expected checkError() == JavaBoolTrue after writing to closed PrintStream, got %v", ce)
	}
}
