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

func TestLongStream_Operations(t *testing.T) {
	globals.InitGlobals("test")
	Load_Util_Stream_BaseStream()
	Load_Util_Stream_LongStream()
	Load_Util_Stream_DoubleStream()
	Load_Util_Stream_Stream()

	// range and sum
	s := longStreamRange([]any{int64(1), int64(6)}).(*object.Object)
	if sum := longStreamSum([]any{s}).(int64); sum != 15 {
		t.Fatalf("range(1,6).sum() expected 15, got %d", sum)
	}

	// rangeClosed, parallel/sequential, max
	ls := longStreamRangeClosed([]any{int64(10), int64(14)}).(*object.Object)
	if longStreamIsParallel([]any{ls}) != types.JavaBoolFalse {
		t.Errorf("expected sequential by default")
	}
	ls = longStreamParallel([]any{ls}).(*object.Object)
	if longStreamIsParallel([]any{ls}) != types.JavaBoolTrue {
		t.Errorf("expected parallel after parallel()")
	}
	ls = longStreamSequential([]any{ls}).(*object.Object)
	if longStreamIsParallel([]any{ls}) != types.JavaBoolFalse {
		t.Errorf("expected sequential after sequential()")
	}
	maxL := longStreamMax([]any{ls}).(*object.Object)
	if maxL.FieldTable["isPresent"].Fvalue != types.JavaBoolTrue || maxL.FieldTable["value"].Fvalue.(int64) != 14 {
		t.Fatalf("expected OptionalLong[14], got %+v", maxL.FieldTable)
	}

	// of([J), distinct, sorted, skip, limit, toArray
	arrObj := object.MakePrimitiveObject(types.LongArray, types.LongArray, []int64{40, 10, 30, 10, 20, 40})
	s2 := longStreamOfArray([]any{arrObj}).(*object.Object)
	s2 = longStreamDistinct([]any{s2}).(*object.Object)
	s2 = longStreamSorted([]any{s2}).(*object.Object)
	s2 = longStreamSkip([]any{s2, int64(1)}).(*object.Object)
	s2 = longStreamLimit([]any{s2, int64(2)}).(*object.Object)
	got := longStreamToArray([]any{s2}).(*object.Object).FieldTable["value"].Fvalue.([]int64)
	if len(got) != 2 || got[0] != 20 || got[1] != 30 {
		t.Fatalf("expected [20 30], got %v", got)
	}

	// min, average
	sMin := longStreamOfArray([]any{object.MakePrimitiveObject(types.LongArray, types.LongArray, []int64{5, -7, 12})}).(*object.Object)
	minOpt := longStreamMin([]any{sMin}).(*object.Object)
	if minOpt.FieldTable["isPresent"].Fvalue != types.JavaBoolTrue || minOpt.FieldTable["value"].Fvalue.(int64) != -7 {
		t.Fatalf("expected OptionalLong[-7], got %+v", minOpt.FieldTable)
	}
	sAvg := longStreamOfArray([]any{object.MakePrimitiveObject(types.LongArray, types.LongArray, []int64{2, 4, 6})}).(*object.Object)
	avgOpt := longStreamAverage([]any{sAvg}).(*object.Object)
	if avgOpt.FieldTable["isPresent"].Fvalue != types.JavaBoolTrue || avgOpt.FieldTable["value"].Fvalue.(float64) != 4.0 {
		t.Fatalf("expected OptionalDouble[4.0], got %+v", avgOpt.FieldTable)
	}

	// boxed() and asDoubleStream()
	sb := longStreamBoxed([]any{longStreamRange([]any{int64(1), int64(4)})}).(*object.Object)
	if cnt := streamCount([]any{sb}).(int64); cnt != 3 {
		t.Fatalf("boxed().count() expected 3, got %d", cnt)
	}
	asD := longStreamAsDoubleStream([]any{longStreamOfSingle([]any{int64(11)})}).(*object.Object)
	if sum := doubleStreamSum([]any{asD}).(float64); sum != 11.0 {
		t.Fatalf("asDoubleStream().sum() expected 11.0, got %v", sum)
	}

	// concat + findFirst + empty
	c := longStreamConcat([]any{longStreamEmpty([]any{}), longStreamOfSingle([]any{int64(123456789012)})}).(*object.Object)
	ff := longStreamFindFirst([]any{c}).(*object.Object)
	if ff.FieldTable["isPresent"].Fvalue != types.JavaBoolTrue || ff.FieldTable["value"].Fvalue.(int64) != 123456789012 {
		t.Fatalf("expected OptionalLong[123456789012], got %+v", ff.FieldTable)
	}
	if longStreamMin([]any{longStreamEmpty([]any{})}).(*object.Object).FieldTable["isPresent"].Fvalue != types.JavaBoolFalse {
		t.Fatalf("expected empty OptionalLong for empty.min()")
	}

	// Error cases
	if geb, ok := longStreamLimit([]any{longStreamEmpty([]any{}), int64(-1)}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("expected IllegalArgumentException for negative limit, got %v", geb)
	}
	if geb, ok := longStreamSkip([]any{longStreamEmpty([]any{}), int64(-1)}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("expected IllegalArgumentException for negative skip, got %v", geb)
	}
	if geb, ok := longStreamOfArray([]any{object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NullPointerException for of(null), got %v", geb)
	}
	if geb, ok := longStreamCount([]any{object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NullPointerException for null receiver, got %v", geb)
	}
}
