/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaUtil

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"testing"
)

func TestIntStream_Operations(t *testing.T) {
	globals.InitGlobals("test")
	Load_Util_Stream_BaseStream()
	Load_Util_Stream_IntStream()
	Load_Util_Stream_LongStream()
	Load_Util_Stream_DoubleStream()
	Load_Util_Stream_Stream()

	// range and sum
	s := intStreamRange([]any{int64(1), int64(6)}).(*object.Object)
	if sum := intStreamSum([]any{s}).(int64); sum != 15 {
		t.Fatalf("range(1,6).sum() expected 15, got %d", sum)
	}

	// rangeClosed and average
	sc := intStreamRangeClosed([]any{int64(1), int64(5)}).(*object.Object)
	avgOpt := intStreamAverage([]any{sc}).(*object.Object)
	if avgOpt.FieldTable["isPresent"].Fvalue != types.JavaBoolTrue || avgOpt.FieldTable["value"].Fvalue.(float64) != 3.0 {
		t.Fatalf("rangeClosed(1,5).average() expected 3.0, got %+v", avgOpt.FieldTable)
	}

	// of([I), distinct, sorted, skip, limit, toArray
	arrObj := object.MakePrimitiveObject(types.IntArray, types.IntArray, []int64{4, 1, 3, 1, 2, 4})
	s2 := intStreamOfArray([]any{arrObj}).(*object.Object)
	s2 = intStreamDistinct([]any{s2}).(*object.Object)
	s2 = intStreamSorted([]any{s2}).(*object.Object)
	s2 = intStreamSkip([]any{s2, int64(1)}).(*object.Object)
	s2 = intStreamLimit([]any{s2, int64(2)}).(*object.Object)
	got := intStreamToArray([]any{s2}).(*object.Object).FieldTable["value"].Fvalue.([]int64)
	if len(got) != 2 || got[0] != 2 || got[1] != 3 {
		t.Fatalf("expected [2 3], got %v", got)
	}

	// min / max on non-empty
	sMin := intStreamOfArray([]any{object.MakePrimitiveObject(types.IntArray, types.IntArray, []int64{9, -3, 5})}).(*object.Object)
	minOpt := intStreamMin([]any{sMin}).(*object.Object)
	if minOpt.FieldTable["isPresent"].Fvalue != types.JavaBoolTrue || minOpt.FieldTable["value"].Fvalue.(int64) != -3 {
		t.Fatalf("expected OptionalInt[-3], got %+v", minOpt.FieldTable)
	}
	sMax := intStreamOfArray([]any{object.MakePrimitiveObject(types.IntArray, types.IntArray, []int64{9, -3, 5})}).(*object.Object)
	maxOpt := intStreamMax([]any{sMax}).(*object.Object)
	if maxOpt.FieldTable["isPresent"].Fvalue != types.JavaBoolTrue || maxOpt.FieldTable["value"].Fvalue.(int64) != 9 {
		t.Fatalf("expected OptionalInt[9], got %+v", maxOpt.FieldTable)
	}

	// boxed() -> Stream<Integer>
	sb := intStreamBoxed([]any{intStreamRange([]any{int64(10), int64(13)})}).(*object.Object)
	if cnt := streamCount([]any{sb}).(int64); cnt != 3 {
		t.Fatalf("boxed().count() expected 3, got %d", cnt)
	}

	// asLongStream / asDoubleStream
	asL := intStreamAsLongStream([]any{intStreamOfSingle([]any{int64(42)})}).(*object.Object)
	if sum := longStreamSum([]any{asL}).(int64); sum != 42 {
		t.Fatalf("asLongStream().sum() expected 42, got %d", sum)
	}
	asD := intStreamAsDoubleStream([]any{intStreamOfSingle([]any{int64(7)})}).(*object.Object)
	if sum := doubleStreamSum([]any{asD}).(float64); sum != 7.0 {
		t.Fatalf("asDoubleStream().sum() expected 7.0, got %v", sum)
	}

	// concat + findFirst + empty
	c := intStreamConcat([]any{intStreamEmpty([]any{}), intStreamOfSingle([]any{int64(99)})}).(*object.Object)
	ff := intStreamFindFirst([]any{c}).(*object.Object)
	if ff.FieldTable["isPresent"].Fvalue != types.JavaBoolTrue || ff.FieldTable["value"].Fvalue.(int64) != 99 {
		t.Fatalf("expected OptionalInt[99], got %+v", ff.FieldTable)
	}

	// min / average on empty
	if intStreamMin([]any{intStreamEmpty([]any{})}).(*object.Object).FieldTable["isPresent"].Fvalue != types.JavaBoolFalse {
		t.Fatalf("expected empty OptionalInt for empty.min()")
	}
	if intStreamAverage([]any{intStreamEmpty([]any{})}).(*object.Object).FieldTable["isPresent"].Fvalue != types.JavaBoolFalse {
		t.Fatalf("expected empty OptionalDouble for empty.average()")
	}

	// parallel / sequential / unordered
	ps := intStreamEmpty([]any{}).(*object.Object)
	if intStreamIsParallel([]any{ps}) != types.JavaBoolFalse {
		t.Errorf("expected sequential by default")
	}
	_ = intStreamParallel([]any{ps})
	if intStreamIsParallel([]any{ps}) != types.JavaBoolTrue {
		t.Errorf("expected parallel after parallel()")
	}
	_ = intStreamSequential([]any{ps})
	if intStreamIsParallel([]any{ps}) != types.JavaBoolFalse {
		t.Errorf("expected sequential after sequential()")
	}
	if intStreamUnordered([]any{ps}) != ps {
		t.Errorf("expected unordered to return receiver")
	}

	// Error cases
	if geb, ok := intStreamLimit([]any{intStreamEmpty([]any{}), int64(-1)}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("expected IllegalArgumentException for negative limit, got %v", geb)
	}
	if geb, ok := intStreamSkip([]any{intStreamEmpty([]any{}), int64(-1)}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("expected IllegalArgumentException for negative skip, got %v", geb)
	}
	if geb, ok := intStreamOfArray([]any{object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NullPointerException for of(null), got %v", geb)
	}
	if geb, ok := intStreamCount([]any{object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NullPointerException for null receiver, got %v", geb)
	}
}

func TestIntStreamMapToObjIsLazy(t *testing.T) {
	globals.InitGlobals("test")
	Load_Util_Stream_IntStream()
	Load_Util_Stream_Stream()

	generated := 0
	source := makeIntStreamFromGenerator(-1, func() (int32, *ghelpers.GErrBlk) {
		generated++
		return int32(generated), nil
	})

	mapperCalls := 0
	mapperClass := "test/IntStreamMapToObjMapper"
	methodSignature := mapperClass + ".apply(I)Ljava/lang/Object;"
	t.Cleanup(func() {
		delete(ghelpers.MethodSignatures, methodSignature)
	})
	ghelpers.MethodSignatures[methodSignature] = ghelpers.GMeth{
		ParamSlots: 1,
		GFunction: func(params []interface{}) interface{} {
			mapperCalls++
			value, _ := ghelpers.GetInt64Val(params[1])
			return object.MakePrimitiveObject("java/lang/Integer", types.Int, value)
		},
	}
	mapper := object.MakeEmptyObjectWithClassName(&mapperClass)

	mapped := intStreamMapToObj([]any{source, mapper})
	if _, ok := mapped.(*object.Object); !ok {
		t.Fatalf("mapToObj expected a Stream, got %T", mapped)
	}
	if generated != 0 || mapperCalls != 0 {
		t.Fatalf("mapToObj should defer source and mapper work; generated=%d mapperCalls=%d", generated, mapperCalls)
	}

	limited := streamLimit([]interface{}{mapped, int64(3)}).(*object.Object)
	if count := streamCount([]any{limited}); count != int64(3) {
		t.Fatalf("limited mapToObj count expected 3, got %v", count)
	}
	if generated != 3 || mapperCalls != 3 {
		t.Fatalf("limit should consume exactly three mapped values; generated=%d mapperCalls=%d", generated, mapperCalls)
	}
}
