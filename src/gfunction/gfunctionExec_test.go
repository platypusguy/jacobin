/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2025 by the Jacobin Authors.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package gfunction

import (
	"container/list"
	"errors"
	"jacobin/src/classloader"
	"jacobin/src/excNames"
	"jacobin/src/frames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"testing"
)

// helper to build a minimal frame stack with one frame at the front
func makeFrameStack() *list.List {
	fs := frames.CreateFrameStack()
	f := frames.CreateFrame(0)
	f.Thread = 1 // main thread for deterministic messages
	f.ClName = "java/lang/Test"
	f.MethName = "m"
	f.MethType = "()V"
	_ = frames.PushFrame(fs, f)
	return fs
}

func TestRunGfunction_ParamOrderAndContext(t *testing.T) {
	globals.InitGlobals("test")

	fs := makeFrameStack()

	// Capture the received params in the GFunction
	var received []interface{}
	gm := ghelpers.GMeth{
		ParamSlots:   2,
		NeedsContext: true,
		GFunction: func(in []interface{}) interface{} {
			// save a copy of the slice
			received = append([]interface{}{}, in...)
			return nil
		},
	}
	mt := classloader.MTentry{
		Meth:      gm,
		MType:     'G',
		MethClass: object.StringPoolIndexFromGoString("pkg/Clazz"),
		MethName:  object.StringPoolIndexFromGoString("method"),
		MethType:  object.StringPoolIndexFromGoString("(II)V"),
	}

	// params in forward order as they would be pushed by bytecode: last arg at top
	p := []frames.Operand{frames.SetOpInt(1), frames.SetOpInt(2)}
	objRef := false

	_ = RunGfunction(mt, fs, &p, objRef, false)

	if len(received) != 3 { // two args + context
		t.Fatalf("expected 3 params passed to GFunction (2 args + context), got %d", len(received))
	}

	// Because NeedsContext=true, fs is appended then the slice is reversed, so fs should be first
	if received[0] != fs {
		t.Fatalf("expected context frame stack as first param after reversal; got %T", received[0])
	}
	// The remaining args should be reversed order of original
	if v, ok := received[1].(int64); !ok || v != int64(2) {
		t.Fatalf("expected second param to be 2, got %v (%T)", received[1], received[1])
	}
	if v, ok := received[2].(int64); !ok || v != int64(1) {
		t.Fatalf("expected third param to be 1, got %v (%T)", received[2], received[2])
	}
}

func TestRunGfunction_ReturnsValue_NonThreadSafe(t *testing.T) {
	globals.InitGlobals("test")

	fs := makeFrameStack()
	arg := object.StringObjectFromGoString("x")

	gm := ghelpers.GMeth{
		ParamSlots: 1,
		GFunction: func(in []interface{}) interface{} {
			if len(in) != 1 || in[0] != arg {
				t.Fatalf("unexpected params to GFunction: %#v", in)
			}
			return int64(42)
		},
	}
	mt := classloader.MTentry{
		Meth:      gm,
		MType:     'G',
		MethClass: object.StringPoolIndexFromGoString("A/B"),
		MethName:  object.StringPoolIndexFromGoString("c"),
		MethType:  object.StringPoolIndexFromGoString("(Ljava/lang/String;)I"),
	}

	p := []frames.Operand{frames.SetOpRef(arg)}
	ret := RunGfunction(mt, fs, &p, false, false)

	if v, ok := ret.(frames.Operand); !ok || v != frames.SetOpInt(42) {
		t.Fatalf("expected int operand 42, got %v (%T)", ret, ret)
	}
}

func TestRunGfunction_ByteReturn(t *testing.T) {
	tests := []struct {
		name  string
		value int64
		want  int8
	}{
		{name: "positive boundary", value: 127, want: 127},
		{name: "negative boundary", value: 128, want: -128},
		{name: "negative overflow", value: -129, want: 127},
		{name: "positive overflow", value: 511, want: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			globals.InitGlobals("test")
			fs := makeFrameStack()
			gm := ghelpers.GMeth{GFunction: func([]interface{}) interface{} {
				return tt.value
			}}
			mt := classloader.MTentry{
				Meth:      gm,
				MType:     'G',
				MethClass: object.StringPoolIndexFromGoString("java/lang/Byte"),
				MethName:  object.StringPoolIndexFromGoString("byteValue"),
				MethType:  object.StringPoolIndexFromGoString("()B"),
			}

			var params []frames.Operand
			got := RunGfunction(mt, fs, &params, false, false)
			want := frames.SetOpByte(tt.want)
			if got != want {
				t.Fatalf("RunGfunction returned %v (%T), want %v", got, got, want)
			}
		})
	}
}

func TestRunGfunction_ReturnsError_PassesThrough(t *testing.T) {
	globals.InitGlobals("test")

	fs := makeFrameStack()

	gm := ghelpers.GMeth{GFunction: func([]interface{}) interface{} {
		return errors.New("native boom")
	}}
	mt := classloader.MTentry{
		Meth:      gm,
		MType:     'G',
		MethClass: object.StringPoolIndexFromGoString("P/Q"),
		MethName:  object.StringPoolIndexFromGoString("r"),
		MethType:  object.StringPoolIndexFromGoString("()V"),
	}

	var nilParams []frames.Operand
	ret := RunGfunction(mt, fs, &nilParams, false, false)

	if err, ok := ret.(error); !ok {
		t.Fatalf("expected error return, got %T: %v", ret, ret)
	} else if err.Error() != "native boom" {
		t.Fatalf("unexpected error message: %q", err.Error())
	}
}

func TestRunGfunction_GErrBlk_ReturnsErrorInTestMode(t *testing.T) {
	globals.InitGlobals("test")

	fs := makeFrameStack()

	gm := ghelpers.GMeth{GFunction: func([]interface{}) interface{} {
		return &ghelpers.GErrBlk{
			ExceptionType: excNames.ArrayIndexOutOfBoundsException,
			ErrMsg:        "array oob"}
	}}
	mt := classloader.MTentry{
		Meth:      gm,
		MType:     'G',
		MethClass: object.StringPoolIndexFromGoString("X/Y"),
		MethName:  object.StringPoolIndexFromGoString("z"),
		MethType:  object.StringPoolIndexFromGoString("()V"),
	}

	params := []frames.Operand{}
	ret := RunGfunction(mt, fs, &params, false, false)

	switch ret.(type) {
	case *ghelpers.GErrBlk:
		t.Fatalf("Unexpected ghelpers.GErrBlk: %v", ret)
	case error:
		err := ret.(error)
		if !contains(err.Error(), "array oob") || !contains(err.Error(), "X/Y.z()V") {
			t.Fatalf("error message missing expected content: %q", err.Error())
		}
	default:
		t.Fatalf("Unexpected normal return (type %T): %v", ret, ret)
	}
}

func TestRunGfunction_Tracing(t *testing.T) {
	globals.InitGlobals("test")
	globals.InitStringPool()

	fs := makeFrameStack()

	gm := ghelpers.GMeth{
		ParamSlots: 1,
		GFunction: func(in []interface{}) interface{} {
			return int64(100)
		},
	}
	mt := classloader.MTentry{
		Meth:      gm,
		MType:     'G',
		MethClass: object.StringPoolIndexFromGoString("java/lang/Math"),
		MethName:  object.StringPoolIndexFromGoString("abs"),
		MethType:  object.StringPoolIndexFromGoString("(I)I"),
	}

	params := []frames.Operand{frames.SetOpInt(-100)}
	ret := RunGfunction(mt, fs, &params, true, true)
	if v, ok := ret.(frames.Operand); !ok || v != frames.SetOpInt(100) {
		t.Fatalf("expected int operand 100 with tracing enabled, got %v (%T)", ret, ret)
	}
}

func TestRunGfunction_ThreadNonMain(t *testing.T) {
	globals.InitGlobals("test")

	fs := frames.CreateFrameStack()
	f := frames.CreateFrame(0)
	f.Thread = 2 // worker thread
	f.ClName = "java/lang/ThreadWorker"
	f.MethName = "run"
	f.MethType = "()V"
	_ = frames.PushFrame(fs, f)

	gm := ghelpers.GMeth{GFunction: func([]interface{}) interface{} {
		return &ghelpers.GErrBlk{
			ExceptionType: excNames.IllegalStateException,
			ErrMsg:        "worker error"}
	}}
	mt := classloader.MTentry{
		Meth:      gm,
		MType:     'G',
		MethClass: object.StringPoolIndexFromGoString("Worker"),
		MethName:  object.StringPoolIndexFromGoString("doWork"),
		MethType:  object.StringPoolIndexFromGoString("()V"),
	}

	var params []frames.Operand
	ret := RunGfunction(mt, fs, &params, false, false)

	err, ok := ret.(error)
	if !ok {
		t.Fatalf("expected error return on worker thread, got %T: %v", ret, ret)
	}
	if !contains(err.Error(), "in thread 2") || !contains(err.Error(), "worker error") {
		t.Fatalf("expected error message with thread 2 info, got: %q", err.Error())
	}
}

func TestRunGfunction_NilAndZeroParams(t *testing.T) {
	globals.InitGlobals("test")
	fs := makeFrameStack()

	called := false
	gm := ghelpers.GMeth{
		ParamSlots: 0,
		GFunction: func(in []interface{}) interface{} {
			called = true
			if in != nil {
				t.Fatalf("expected nil args passed to GFunction when paramCount == 0, got %v", in)
			}
			return nil
		},
	}
	mt := classloader.MTentry{
		Meth:      gm,
		MType:     'G',
		MethClass: object.StringPoolIndexFromGoString("TestClass"),
		MethName:  object.StringPoolIndexFromGoString("noArgs"),
		MethType:  object.StringPoolIndexFromGoString("()V"),
	}

	// 1. params == nil
	res := RunGfunction(mt, fs, nil, false, false)
	if !called || res != nil {
		t.Fatalf("expected void return for nil params, got %v (called=%t)", res, called)
	}

	// 2. empty params slice
	called = false
	emptyParams := []frames.Operand{}
	res = RunGfunction(mt, fs, &emptyParams, false, false)
	if !called || res != nil {
		t.Fatalf("expected void return for empty params, got %v (called=%t)", res, called)
	}

	// An empty operand slice must not prevent the context from being passed.
	gm.NeedsContext = true
	gm.GFunction = func(in []interface{}) interface{} {
		called = true
		if len(in) != 1 || in[0] != fs {
			t.Fatalf("expected only the frame stack context, got %v", in)
		}
		return nil
	}
	mt.Meth = gm
	called = false
	res = RunGfunction(mt, fs, &emptyParams, false, false)
	if !called || res != nil {
		t.Fatalf("expected void return for empty params with context, got %v (called=%t)", res, called)
	}
}

func TestRunGfunction_SingleParamNoReverse(t *testing.T) {
	globals.InitGlobals("test")
	fs := makeFrameStack()

	var receivedArg interface{}
	gm := ghelpers.GMeth{
		ParamSlots: 1,
		GFunction: func(in []interface{}) interface{} {
			if len(in) == 1 {
				receivedArg = in[0]
			}
			return int64(1)
		},
	}
	mt := classloader.MTentry{
		Meth:      gm,
		MType:     'G',
		MethClass: object.StringPoolIndexFromGoString("TestClass"),
		MethName:  object.StringPoolIndexFromGoString("singleArg"),
		MethType:  object.StringPoolIndexFromGoString("(I)Z"),
	}

	params := []frames.Operand{frames.SetOpInt(777)}
	res := RunGfunction(mt, fs, &params, false, false)
	if res != frames.SetOpBool(1) || receivedArg != int64(777) {
		t.Fatalf("expected single arg 777, got %v with res %v", receivedArg, res)
	}
}

// contains is a tiny helper to avoid importing strings just for Contains
func contains(haystack, needle string) bool {
	return len(needle) == 0 || (len(haystack) >= len(needle) && indexOf(haystack, needle) >= 0)
}

// indexOf naive substring search
func indexOf(s, sub string) int {
	// very small helper; ok for tests
	outer := []rune(s)
	inner := []rune(sub)
	if len(inner) == 0 {
		return 0
	}
	for i := 0; i+len(inner) <= len(outer); i++ {
		match := true
		for j := 0; j < len(inner); j++ {
			if outer[i+j] != inner[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}
