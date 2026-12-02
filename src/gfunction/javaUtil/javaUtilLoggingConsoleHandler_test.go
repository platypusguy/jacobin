package javaUtil

import (
	"bytes"
	"io"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/statics"
	"jacobin/src/types"
	"os"
	"strings"
	"testing"
)

type consoleHandlerTestWriter struct {
	bytes.Buffer
	flushCalls int
	writeErr   error
	flushErr   error
}

func (w *consoleHandlerTestWriter) Write(p []byte) (int, error) {
	if w.writeErr != nil {
		return 0, w.writeErr
	}
	return w.Buffer.Write(p)
}

func (w *consoleHandlerTestWriter) Flush() error {
	w.flushCalls++
	return w.flushErr
}

func setConsoleHandlerSystemErr(t *testing.T, value any) {
	t.Helper()

	previous, ok := statics.QueryStatic("java/lang/System", "err")
	if !ok {
		t.Fatal("java/lang/System.err is not initialized")
	}
	if err := statics.AddStatic("java/lang/System.err", statics.Static{Type: previous.Type, Value: value}); err != nil {
		t.Fatalf("set java/lang/System.err: %v", err)
	}
	t.Cleanup(func() {
		_ = statics.AddStatic("java/lang/System.err", previous)
	})
}

func newConsoleHandlerObj() *object.Object {
	return object.MakeEmptyObjectWithClassName(&consoleHandlerClassName)
}

func TestLoggingConsoleHandlerInit_DefaultsToLevelInfo(t *testing.T) {
	globals.InitStringPool()

	ch := newConsoleHandlerObj()
	ret := loggingConsoleHandlerInit([]interface{}{ch})
	if ret != nil {
		t.Fatalf("loggingConsoleHandlerInit returned error: %v", ret)
	}

	level := loggingHandlerGetLevel([]interface{}{ch}).(*object.Object)
	if got := loggingLevelIntValue([]interface{}{level}).(int64); got != standardLevels["INFO"] {
		t.Fatalf("expected default level INFO, got %d", got)
	}
	if ret := loggingHandlerGetFilter([]interface{}{ch}); ret != object.Null {
		t.Fatalf("expected null filter by default")
	}
}

func TestLoggingConsoleHandlerPublish_WritesToSystemErr(t *testing.T) {
	globals.InitStringPool()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer r.Close()
	defer w.Close()

	defer func() {
		_ = statics.AddStatic("java/lang/System.err", statics.Static{Type: "GS", Value: os.Stderr})
	}()
	_ = statics.AddStatic("java/lang/System.err", statics.Static{Type: "GS", Value: w})

	ch := newConsoleHandlerObj()
	_ = loggingConsoleHandlerInit([]interface{}{ch})

	record := makeLogRecord("INFO", standardLevels["INFO"], "hello console")
	ret := loggingConsoleHandlerPublish([]interface{}{ch, record})
	if ret != nil {
		t.Fatalf("loggingConsoleHandlerPublish returned error: %v", ret)
	}

	_ = w.Close()
	buf, _ := io.ReadAll(r)
	got := string(buf)
	if !strings.Contains(got, "INFO: hello console") {
		t.Fatalf("unexpected published output: %q", got)
	}
}

func TestLoggingConsoleHandlerPublish_NotLoggable_NoOutput(t *testing.T) {
	globals.InitStringPool()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer r.Close()
	defer w.Close()

	defer func() {
		_ = statics.AddStatic("java/lang/System.err", statics.Static{Type: "GS", Value: os.Stderr})
	}()
	_ = statics.AddStatic("java/lang/System.err", statics.Static{Type: "GS", Value: w})

	ch := newConsoleHandlerObj()
	_ = loggingConsoleHandlerInit([]interface{}{ch})
	_ = loggingHandlerSetLevel([]interface{}{ch, makeLevelObject("SEVERE", standardLevels["SEVERE"], "")})

	record := makeLogRecord("INFO", standardLevels["INFO"], "should not appear")
	ret := loggingConsoleHandlerPublish([]interface{}{ch, record})
	if ret != nil {
		t.Fatalf("loggingConsoleHandlerPublish returned error: %v", ret)
	}

	_ = w.Close()
	buf, _ := io.ReadAll(r)
	if len(buf) != 0 {
		t.Fatalf("expected no output for non-loggable record, got %q", string(buf))
	}
}

func TestLoggingConsoleHandlerClose_SyncSystemErr(t *testing.T) {
	globals.InitStringPool()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer r.Close()
	defer w.Close()

	defer func() {
		_ = statics.AddStatic("java/lang/System.err", statics.Static{Type: "GS", Value: os.Stderr})
	}()
	_ = statics.AddStatic("java/lang/System.err", statics.Static{Type: "GS", Value: w})

	if ret := loggingConsoleHandlerClose(nil); ret != nil {
		t.Fatalf("loggingConsoleHandlerClose returned error: %v", ret)
	}
}

func TestLoggingConsoleHandlerPublish_WrappedPrintStream(t *testing.T) {
	globals.InitStringPool()

	writer := new(consoleHandlerTestWriter)
	className := types.ClassNamePrintStream
	wrapped := object.MakeEmptyObjectWithClassName(&className)
	wrapped.FieldTable["out"] = object.Field{Ftype: types.Ref, Fvalue: writer}
	setConsoleHandlerSystemErr(t, wrapped)

	ch := newConsoleHandlerObj()
	_ = loggingConsoleHandlerInit([]interface{}{ch})
	ret := loggingConsoleHandlerPublish([]interface{}{ch, makeLogRecord("INFO", standardLevels["INFO"], "wrapped")})
	if ret != nil {
		t.Fatalf("loggingConsoleHandlerPublish returned error: %v", ret)
	}
	if !strings.Contains(writer.String(), "INFO: wrapped") {
		t.Fatalf("unexpected published output: %q", writer.String())
	}
}

func TestLoggingConsoleHandlerPublish_ByteArrayOutputStream(t *testing.T) {
	globals.InitStringPool()

	className := "java/io/ByteArrayOutputStream"
	stream := object.MakeEmptyObjectWithClassName(&className)
	stream.FieldTable["buf"] = object.Field{Ftype: "[B", Fvalue: make([]types.JavaByte, 32)}
	stream.FieldTable["count"] = object.Field{Ftype: "I", Fvalue: int64(0)}
	setConsoleHandlerSystemErr(t, stream)

	ch := newConsoleHandlerObj()
	_ = loggingConsoleHandlerInit([]interface{}{ch})
	ret := loggingConsoleHandlerPublish([]interface{}{ch, makeLogRecord("INFO", standardLevels["INFO"], "byte array")})
	if ret != nil {
		t.Fatalf("loggingConsoleHandlerPublish returned error: %v", ret)
	}
	count := stream.FieldTable["count"].Fvalue.(int64)
	buf := stream.FieldTable["buf"].Fvalue.([]types.JavaByte)
	if !strings.Contains(object.GoStringFromJavaByteArray(buf[:count]), "INFO: byte array") {
		t.Fatalf("unexpected published output: %q", object.GoStringFromJavaByteArray(buf[:count]))
	}
}

func TestLoggingConsoleHandlerClose_FlushesNativeWriter(t *testing.T) {
	globals.InitStringPool()

	writer := new(consoleHandlerTestWriter)
	setConsoleHandlerSystemErr(t, writer)
	if ret := loggingConsoleHandlerClose(nil); ret != nil {
		t.Fatalf("loggingConsoleHandlerClose returned error: %v", ret)
	}
	if writer.flushCalls != 1 {
		t.Fatalf("Flush called %d times; want 1", writer.flushCalls)
	}
}

func TestLoggingConsoleHandler_InvalidSystemErr(t *testing.T) {
	globals.InitStringPool()
	setConsoleHandlerSystemErr(t, 42)

	ch := newConsoleHandlerObj()
	_ = loggingConsoleHandlerInit([]interface{}{ch})
	result := loggingConsoleHandlerPublish([]interface{}{ch, makeLogRecord("INFO", standardLevels["INFO"], "invalid")})
	if geb, ok := result.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.VirtualMachineError {
		t.Fatalf("publish result = %v; want VirtualMachineError", result)
	}
	result = loggingConsoleHandlerClose(nil)
	if geb, ok := result.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.VirtualMachineError {
		t.Fatalf("close result = %v; want VirtualMachineError", result)
	}
}

func TestLoggingConsoleHandlerPublish_WriteError(t *testing.T) {
	globals.InitStringPool()

	writer := &consoleHandlerTestWriter{writeErr: io.ErrClosedPipe}
	setConsoleHandlerSystemErr(t, writer)
	ch := newConsoleHandlerObj()
	_ = loggingConsoleHandlerInit([]interface{}{ch})
	result := loggingConsoleHandlerPublish([]interface{}{ch, makeLogRecord("INFO", standardLevels["INFO"], "write error")})
	if geb, ok := result.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.VirtualMachineError {
		t.Fatalf("publish result = %v; want VirtualMachineError", result)
	}
}

func TestLoggingConsoleHandlerPublish_WrappedStreamCycle(t *testing.T) {
	globals.InitStringPool()

	className := types.ClassNamePrintStream
	wrapped := object.MakeEmptyObjectWithClassName(&className)
	wrapped.FieldTable["out"] = object.Field{Ftype: types.Ref, Fvalue: wrapped}
	setConsoleHandlerSystemErr(t, wrapped)
	ch := newConsoleHandlerObj()
	_ = loggingConsoleHandlerInit([]interface{}{ch})
	result := loggingConsoleHandlerPublish([]interface{}{ch, makeLogRecord("INFO", standardLevels["INFO"], "cycle")})
	if geb, ok := result.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.VirtualMachineError {
		t.Fatalf("publish result = %v; want VirtualMachineError", result)
	}
}

func TestLoggingConsoleHandler_ErrorPaths(t *testing.T) {
	globals.InitStringPool()

	if ret := loggingConsoleHandlerInit([]interface{}{"not an object"}); ret == nil {
		t.Fatalf("expected error for non-object param")
	} else if geb, ok := ret.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException")
	}

	ch := newConsoleHandlerObj()
	_ = loggingConsoleHandlerInit([]interface{}{ch})
	if ret := loggingConsoleHandlerPublish([]interface{}{ch}); ret == nil {
		t.Fatalf("expected error when LogRecord param is missing")
	} else if geb, ok := ret.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException")
	}
}
