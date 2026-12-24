/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaUtil

import (
	"container/list"
	"jacobin/src/classloader"
	"jacobin/src/excNames"
	"jacobin/src/frames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"strings"
	"testing"
)

func initStreamTestEnv() {
	globals.InitGlobals("test")
	classloader.InitMethodArea()
	Load_Util_Stream_Stream()
	Load_Util_Stream_Collectors()
	Load_Util_Collection()
	Load_Util_List()
	Load_Util_ArrayList()
	Load_Util_Hash_Map()
	Load_Util_Map()
	Load_Util_Optional()
}

func newTestFrameStack() *list.List {
	fs := frames.CreateFrameStack()
	fr := frames.CreateFrame(8)
	fr.Thread = 1
	fr.FrameStack = fs
	_ = frames.PushFrame(fs, fr)
	return fs
}

func TestStream_Registration(t *testing.T) {
	initStreamTestEnv()

	sigs := []string{
		"java/util/stream/Stream.<clinit>()V",
		"java/util/stream/Stream.empty()Ljava/util/stream/Stream;",
		"java/util/stream/Stream.of(Ljava/lang/Object;)Ljava/util/stream/Stream;",
		"java/util/stream/Stream.of([Ljava/lang/Object;)Ljava/util/stream/Stream;",
		"java/util/stream/Stream.count()J",
		"java/util/stream/Stream.toArray()[Ljava/lang/Object;",
		"java/util/stream/Stream.reduce(Ljava/lang/Object;Ljava/util/function/BiFunction;Ljava/util/function/BinaryOperator;)Ljava/lang/Object;",
		"java/util/stream/Stream.collect(Ljava/util/stream/Collector;)Ljava/lang/Object;",
		"java/util/stream/Collectors.<clinit>()V",
		"java/util/stream/Collectors.toMap(Ljava/util/function/Function;Ljava/util/function/Function;)Ljava/util/stream/Collector;",
		"java/util/stream/Collectors.toList()Ljava/util/stream/Collector;",
		"java/util/List.parallelStream()Ljava/util/stream/Stream;",
		"java/util/List.stream()Ljava/util/stream/Stream;",
		"java/util/ArrayList.parallelStream()Ljava/util/stream/Stream;",
		"java/util/ArrayList.stream()Ljava/util/stream/Stream;",
	}

	for _, sig := range sigs {
		if _, ok := ghelpers.MethodSignatures[sig]; !ok {
			t.Errorf("missing signature: %s", sig)
		}
	}
}

func TestStream_OfCountLimitSkipToList(t *testing.T) {
	initStreamTestEnv()

	arrObj := object.Make1DimRefArray("java/lang/String", 4)
	arr := arrObj.FieldTable["value"].Fvalue.([]*object.Object)
	arr[0] = object.StringObjectFromGoString("a")
	arr[1] = object.StringObjectFromGoString("b")
	arr[2] = object.StringObjectFromGoString("c")
	arr[3] = object.StringObjectFromGoString("d")

	s := streamOfVarargs([]interface{}{arrObj}).(*object.Object)
	if cnt := streamCount([]interface{}{s}).(int64); cnt != 4 {
		t.Fatalf("expected count 4, got %d", cnt)
	}

	s2 := streamSkip([]interface{}{s, int64(1)}).(*object.Object)
	s3 := streamLimit([]interface{}{s2, int64(2)}).(*object.Object)
	listObj := streamToList([]interface{}{s3}).(*object.Object)
	elems, gerr := listGetElements(listObj)
	if gerr != nil {
		t.Fatalf("listGetElements failed: %v", gerr)
	}
	if len(elems) != 2 ||
		object.GoStringFromStringObject(elems[0].(*object.Object)) != "b" ||
		object.GoStringFromStringObject(elems[1].(*object.Object)) != "c" {
		t.Fatalf("unexpected elements after skip/limit: %v", elems)
	}

	// Null varargs check
	if errBlk, ok := streamOfVarargs([]interface{}{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for Stream.of(null), got %v", errBlk)
	}
}

func TestStream_Reduce3(t *testing.T) {
	initStreamTestEnv()

	biFnCls := "test/StreamMockBiFn"
	binOpCls := "test/StreamMockBinOp"
	classloader.MTable[biFnCls+".apply(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;"] = classloader.MTentry{
		MType: 'J',
		Meth:  classloader.JmEntry{},
	}
	defer delete(classloader.MTable, biFnCls+".apply(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;")

	gr := globals.GetGlobalRef()
	prev := gr.FuncRunJavaFromG
	defer func() { gr.FuncRunJavaFromG = prev }()
	gr.FuncRunJavaFromG = func(fs *list.List, clName, methName, methType string, args ...any) {
		fr := fs.Front().Value.(*frames.Frame)
		acc := object.GoStringFromStringObject(args[1].(*object.Object))
		elem := object.GoStringFromStringObject(args[2].(*object.Object))
		fr.TOS++
		fr.OpStack[fr.TOS] = frames.GetOpFromAny(object.StringObjectFromGoString(acc + "-" + elem))
	}

	s := makeStreamObject([]interface{}{
		object.StringObjectFromGoString("x"),
		object.StringObjectFromGoString("y"),
	}, false)
	identity := object.StringObjectFromGoString("init")
	biFn := object.MakeEmptyObjectWithClassName(&biFnCls)
	binOp := object.MakeEmptyObjectWithClassName(&binOpCls)
	fs := newTestFrameStack()

	res := streamReduce3([]interface{}{fs, s, identity, biFn, binOp})
	got := object.GoStringFromStringObject(res.(*object.Object))
	if got != "init-x-y" {
		t.Fatalf("reduce3 mismatch: got %q, want %q", got, "init-x-y")
	}

	// Null combiner check
	if errBlk, ok := streamReduce3([]interface{}{fs, s, identity, biFn, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null combiner, got %v", errBlk)
	}
}

func TestStream_ParallelCollectToMapAndJoining(t *testing.T) {
	initStreamTestEnv()

	keyFnCls := "test/StreamKeyFn"
	valFnCls := "test/StreamValFn"
	classloader.MTable[keyFnCls+".apply(Ljava/lang/Object;)Ljava/lang/Object;"] = classloader.MTentry{
		MType: 'J',
		Meth:  classloader.JmEntry{},
	}
	classloader.MTable[valFnCls+".apply(Ljava/lang/Object;)Ljava/lang/Object;"] = classloader.MTentry{
		MType: 'J',
		Meth:  classloader.JmEntry{},
	}
	defer func() {
		delete(classloader.MTable, keyFnCls+".apply(Ljava/lang/Object;)Ljava/lang/Object;")
		delete(classloader.MTable, valFnCls+".apply(Ljava/lang/Object;)Ljava/lang/Object;")
	}()

	gr := globals.GetGlobalRef()
	prev := gr.FuncRunJavaFromG
	defer func() { gr.FuncRunJavaFromG = prev }()
	gr.FuncRunJavaFromG = func(fs *list.List, clName, methName, methType string, args ...any) {
		fr := fs.Front().Value.(*frames.Frame)
		in := object.GoStringFromStringObject(args[1].(*object.Object))
		fr.TOS++
		if clName == keyFnCls {
			fr.OpStack[fr.TOS] = frames.GetOpFromAny(object.StringObjectFromGoString(in))
		} else {
			fr.OpStack[fr.TOS] = frames.GetOpFromAny(object.MakePrimitiveObject("java/lang/Long", types.Long, int64(len(in))))
		}
	}

	listObj := listOf([]interface{}{
		object.StringObjectFromGoString("alpha"),
		object.StringObjectFromGoString("beta"),
		object.StringObjectFromGoString("gamma"),
	}).(*object.Object)

	fs := newTestFrameStack()
	pStream := collectionParallelStream([]interface{}{fs, listObj}).(*object.Object)
	if streamIsParallel([]interface{}{pStream}).(int64) != types.JavaBoolTrue {
		t.Fatalf("expected parallelStream().isParallel() == true")
	}

	keyFn := object.MakeEmptyObjectWithClassName(&keyFnCls)
	valFn := object.MakeEmptyObjectWithClassName(&valFnCls)
	collector := collectorsToMap2([]interface{}{keyFn, valFn}).(*object.Object)

	mapRes := streamCollectCollector([]interface{}{fs, pStream, collector})
	if errBlk, isErr := mapRes.(*ghelpers.GErrBlk); isErr {
		t.Fatalf("collect(toMap) returned error: %v", errBlk)
	}
	mapObj := mapRes.(*object.Object)

	for _, w := range []string{"alpha", "beta", "gamma"} {
		v := mapGet([]interface{}{fs, mapObj, object.StringObjectFromGoString(w)})
		vObj, ok := v.(*object.Object)
		if !ok || vObj == nil || object.IsNull(vObj) {
			t.Fatalf("missing map entry for %q", w)
		}
		if got := vObj.FieldTable["value"].Fvalue.(int64); got != int64(len(w)) {
			t.Fatalf("map[%q] = %d, want %d", w, got, len(w))
		}
	}

	// Test Collectors.joining
	jCol := collectorsJoining3([]interface{}{
		object.StringObjectFromGoString(","),
		object.StringObjectFromGoString("["),
		object.StringObjectFromGoString("]"),
	}).(*object.Object)
	joined := streamCollectCollector([]interface{}{fs, pStream, jCol}).(*object.Object)
	if got := object.GoStringFromStringObject(joined); got != "[alpha,beta,gamma]" {
		t.Fatalf("joining mismatch: got %q", got)
	}

	// Test duplicate key error without merge function
	dupList := listOf([]interface{}{
		object.StringObjectFromGoString("dup"),
		object.StringObjectFromGoString("dup"),
	}).(*object.Object)
	dupStream := collectionStream([]interface{}{fs, dupList}).(*object.Object)
  dupRes := streamCollectCollector([]interface{}{fs, dupStream, collector})
  if errBlk, ok := dupRes.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalStateException || !strings.Contains(errBlk.ErrMsg, "Duplicate key") {
    t.Fatalf("expected IllegalStateException for duplicate key, got %v", dupRes)
  }
}

func TestLazyStreamMapFindFirstShortCircuits(t *testing.T) {
  initStreamTestEnv()

  values := []interface{}{
    object.StringObjectFromGoString("first"),
    object.StringObjectFromGoString("second"),
    object.StringObjectFromGoString("third"),
  }
  sourceCalls := 0
  source := makeLazyStreamObject(func() (interface{}, bool, *ghelpers.GErrBlk) {
    if sourceCalls == len(values) {
      return nil, false, nil
    }
    elem := values[sourceCalls]
    sourceCalls++
    return elem, true, nil
  }, false)

  mapperClass := "test/LazyStreamMapMapper"
  mapperCalls := 0
  ghelpers.MethodSignatures[mapperClass+".apply(Ljava/lang/Object;)Ljava/lang/Object;"] = ghelpers.GMeth{
    ParamSlots: 1,
    GFunction: func(params []interface{}) interface{} {
      mapperCalls++
      return params[1]
    },
  }
  defer delete(ghelpers.MethodSignatures, mapperClass+".apply(Ljava/lang/Object;)Ljava/lang/Object;")

  mapped := streamMap([]interface{}{source, object.MakeEmptyObjectWithClassName(&mapperClass)})
  if _, ok := mapped.(*object.Object); !ok {
    t.Fatalf("Stream.map should return a Stream, got %T", mapped)
  }
  first := streamFindFirst([]interface{}{mapped})
  firstOptional, ok := first.(*object.Object)
  if !ok || optionalIsPresent([]interface{}{firstOptional}) != types.JavaBoolTrue || optionalGet([]interface{}{firstOptional}) != values[0] {
    t.Fatalf("findFirst returned unexpected result: %v", first)
  }
  if sourceCalls != 1 || mapperCalls != 1 {
    t.Fatalf("findFirst should consume/map only one element; sourceCalls=%d mapperCalls=%d", sourceCalls, mapperCalls)
  }
}

func TestLazyStreamSkipMemoizesEndAndError(t *testing.T) {
  exhaustedCalls := 0
  exhaustedSource := makeLazyStreamObject(func() (interface{}, bool, *ghelpers.GErrBlk) {
    exhaustedCalls++
    if exhaustedCalls == 1 {
      return "value", true, nil
    }
    return nil, false, nil
  }, false)
  exhaustedSkip := streamSkip([]interface{}{exhaustedSource, int64(2)}).(*object.Object)
  exhausted := getLazyStreamSource(exhaustedSkip)
  if _, ok, errBlk := exhausted.next(); errBlk != nil || ok {
    t.Fatalf("skip over exhausted source should end cleanly, ok=%v err=%v", ok, errBlk)
  }
  if _, ok, errBlk := exhausted.next(); errBlk != nil || ok {
    t.Fatalf("subsequent next after exhaustion should stay complete, ok=%v err=%v", ok, errBlk)
  }
  if exhaustedCalls != 2 {
    t.Fatalf("exhausted source was polled again: calls=%d, want 2", exhaustedCalls)
  }

  failure := ghelpers.GetGErrBlk(excNames.IllegalStateException, "source failed")
  failedCalls := 0
  failedSource := makeLazyStreamObject(func() (interface{}, bool, *ghelpers.GErrBlk) {
    failedCalls++
    if failedCalls == 1 {
      return "skipped", true, nil
    }
    return nil, false, failure
  }, false)
  failedSkip := streamSkip([]interface{}{failedSource, int64(1)}).(*object.Object)
  failed := getLazyStreamSource(failedSkip)
  if _, _, errBlk := failed.next(); errBlk != failure {
    t.Fatalf("skip should propagate source error, got %v", errBlk)
  }
  if _, _, errBlk := failed.next(); errBlk != failure {
    t.Fatalf("later next should return the sticky source error, got %v", errBlk)
  }
  if failedCalls != 2 {
    t.Fatalf("failed source was polled again: calls=%d, want 2", failedCalls)
  }
}
