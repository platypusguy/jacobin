/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaUtil

import (
	"container/list"
	"jacobin/src/classloader"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"testing"
)

func TestBaseStream_Registration_And_PolymorphicDispatch(t *testing.T) {
	globals.InitGlobals("test")
	classloader.InitMethodArea()
	Load_Util_Stream_BaseStream()
	Load_Util_Stream_Stream()
	Load_Util_Stream_IntStream()
	Load_Util_Stream_LongStream()
	Load_Util_Stream_DoubleStream()
	Load_Util_Iterator()

	expectedSigs := []string{
		"java/util/stream/BaseStream.<clinit>()V",
		"java/util/stream/BaseStream.close()V",
		"java/util/stream/BaseStream.isParallel()Z",
		"java/util/stream/BaseStream.iterator()Ljava/util/Iterator;",
		"java/util/stream/BaseStream.onClose(Ljava/lang/Runnable;)Ljava/util/stream/BaseStream;",
		"java/util/stream/BaseStream.parallel()Ljava/util/stream/BaseStream;",
		"java/util/stream/BaseStream.sequential()Ljava/util/stream/BaseStream;",
		"java/util/stream/BaseStream.spliterator()Ljava/util/Spliterator;",
		"java/util/stream/BaseStream.unordered()Ljava/util/stream/BaseStream;",
	}
	for _, sig := range expectedSigs {
		if _, ok := ghelpers.MethodSignatures[sig]; !ok {
			t.Errorf("missing BaseStream signature: %s", sig)
		}
	}

	// Test parallel / sequential / unordered / isParallel / iterator / close across all 4 stream kinds
	streams := []*object.Object{
		makeStreamObject([]any{object.StringObjectFromGoString("x")}, false),
		intStreamRange([]any{int64(1), int64(3)}).(*object.Object),
		longStreamRange([]any{int64(10), int64(12)}).(*object.Object),
		doubleStreamOfSingle([]any{3.14}).(*object.Object),
	}

	for i, s := range streams {
		if baseStreamIsParallel([]any{s}) != types.JavaBoolFalse {
			t.Errorf("stream %d: expected sequential initially", i)
		}
		if res := baseStreamParallel([]any{s}); res != s {
			t.Errorf("stream %d: parallel() should return receiver", i)
		}
		if baseStreamIsParallel([]any{s}) != types.JavaBoolTrue {
			t.Errorf("stream %d: expected parallel after parallel()", i)
		}
		if res := baseStreamSequential([]any{s}); res != s {
			t.Errorf("stream %d: sequential() should return receiver", i)
		}
		if baseStreamIsParallel([]any{s}) != types.JavaBoolFalse {
			t.Errorf("stream %d: expected sequential after sequential()", i)
		}
		if res := baseStreamUnordered([]any{s}); res != s {
			t.Errorf("stream %d: unordered() should return receiver", i)
		}

		it := baseStreamIterator([]any{s})
		if itObj, ok := it.(*object.Object); !ok || object.IsNull(itObj) {
			t.Fatalf("stream %d: iterator() did not return object, got %T (%v)", i, it, it)
		}

		if ret := baseStreamClose([]any{s}); ret != nil {
			t.Errorf("stream %d: close() returned error: %v", i, ret)
		}
		if s.FieldTable[fieldStreamClosed].Fvalue != types.JavaBoolTrue {
			t.Errorf("stream %d: expected closed flag true", i)
		}
	}
}

func TestBaseStream_OnClose_And_Errors(t *testing.T) {
	globals.InitGlobals("test")
	classloader.InitMethodArea()
	Load_Util_Stream_BaseStream()
	Load_Util_Stream_IntStream()

	runCls := "test/BaseStreamCloseHandler"
	classloader.MTable[runCls+".run()V"] = classloader.MTentry{
		MType: 'J',
		Meth:  classloader.JmEntry{},
	}
	defer delete(classloader.MTable, runCls+".run()V")

	calls := 0
	gr := globals.GetGlobalRef()
	prev := gr.FuncRunJavaFromG
	defer func() { gr.FuncRunJavaFromG = prev }()
	gr.FuncRunJavaFromG = func(fs *list.List, clName, methName, methType string, args ...any) {
		if clName == runCls && methName == "run" && methType == "()V" {
			calls++
		}
	}

	s := intStreamEmpty([]any{}).(*object.Object)
	h := object.MakeEmptyObjectWithClassName(&runCls)
	if ret := baseStreamOnClose([]any{s, h}); ret != s {
		t.Fatalf("onClose should return stream receiver, got %v", ret)
	}
	if ret := baseStreamOnClose([]any{s, h}); ret != s {
		t.Fatalf("second onClose should return stream receiver, got %v", ret)
	}

	fs := newTestFrameStack()
	if ret := baseStreamClose([]any{fs, s}); ret != nil {
		t.Fatalf("close() with handlers returned error: %v", ret)
	}
	if calls != 2 {
		t.Fatalf("expected 2 close handler invocations, got %d", calls)
	}

	// Subsequent close() should not re-invoke already-run handlers
	if ret := baseStreamClose([]any{fs, s}); ret != nil {
		t.Fatalf("second close() returned error: %v", ret)
	}
	if calls != 2 {
		t.Fatalf("expected handlers to run only once, got %d", calls)
	}

	// Null error cases
	for _, bad := range []any{
		baseStreamIsParallel([]any{}),
		baseStreamIsParallel([]any{object.Null}),
		baseStreamParallel([]any{object.Null}),
		baseStreamSequential([]any{object.Null}),
		baseStreamUnordered([]any{object.Null}),
		baseStreamIterator([]any{object.Null}),
		baseStreamClose([]any{object.Null}),
		baseStreamOnClose([]any{object.Null, h}),
		baseStreamOnClose([]any{s, object.Null}),
		baseStreamOnClose([]any{s, nil}),
	} {
		if geb, ok := bad.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
			t.Errorf("expected NullPointerException, got %v", bad)
		}
	}
}
