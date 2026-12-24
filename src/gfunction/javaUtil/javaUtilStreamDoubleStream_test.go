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

func TestDoubleStream_Operations(t *testing.T) {
	globals.InitGlobals("test")
	Load_Util_Stream_BaseStream()
	Load_Util_Stream_DoubleStream()
	Load_Util_Stream_Stream()

	// of([D), distinct, sorted, toArray
	dArrObj := object.MakePrimitiveObject(types.DoubleArray, types.DoubleArray, []float64{3.0, 1.0, 2.0, 1.0})
	ds := doubleStreamOfArray([]any{dArrObj}).(*object.Object)
	ds = doubleStreamDistinct([]any{ds}).(*object.Object)
	ds = doubleStreamSorted([]any{ds}).(*object.Object)
	got := doubleStreamToArray([]any{ds}).(*object.Object).FieldTable["value"].Fvalue.([]float64)
	if len(got) != 3 || got[0] != 1.0 || got[1] != 2.0 || got[2] != 3.0 {
		t.Fatalf("expected [1 2 3], got %v", got)
	}

	// skip + limit
	dsSL := doubleStreamOfArray([]any{object.MakePrimitiveObject(types.DoubleArray, types.DoubleArray, []float64{10.0, 20.0, 30.0, 40.0})}).(*object.Object)
	dsSL = doubleStreamSkip([]any{dsSL, int64(1)}).(*object.Object)
	dsSL = doubleStreamLimit([]any{dsSL, int64(2)}).(*object.Object)
	gotSL := doubleStreamToArray([]any{dsSL}).(*object.Object).FieldTable["value"].Fvalue.([]float64)
	if len(gotSL) != 2 || gotSL[0] != 20.0 || gotSL[1] != 30.0 {
		t.Fatalf("expected [20 30], got %v", gotSL)
	}

	// sum, min, max, average, count
	dsSum := doubleStreamOfArray([]any{object.MakePrimitiveObject(types.DoubleArray, types.DoubleArray, []float64{2.0, 4.0, 6.0})}).(*object.Object)
	if sum := doubleStreamSum([]any{dsSum}).(float64); sum != 12.0 {
		t.Fatalf("expected sum 12.0, got %v", sum)
	}
	dsMin := doubleStreamOfArray([]any{object.MakePrimitiveObject(types.DoubleArray, types.DoubleArray, []float64{2.5, -1.5, 6.0})}).(*object.Object)
	minOpt := doubleStreamMin([]any{dsMin}).(*object.Object)
	if minOpt.FieldTable["isPresent"].Fvalue != types.JavaBoolTrue || minOpt.FieldTable["value"].Fvalue.(float64) != -1.5 {
		t.Fatalf("expected OptionalDouble[-1.5], got %+v", minOpt.FieldTable)
	}
	dsMax := doubleStreamOfArray([]any{object.MakePrimitiveObject(types.DoubleArray, types.DoubleArray, []float64{2.5, -1.5, 6.0})}).(*object.Object)
	maxOpt := doubleStreamMax([]any{dsMax}).(*object.Object)
	if maxOpt.FieldTable["isPresent"].Fvalue != types.JavaBoolTrue || maxOpt.FieldTable["value"].Fvalue.(float64) != 6.0 {
		t.Fatalf("expected OptionalDouble[6.0], got %+v", maxOpt.FieldTable)
	}
	dsAvg := doubleStreamOfArray([]any{object.MakePrimitiveObject(types.DoubleArray, types.DoubleArray, []float64{2.0, 4.0, 6.0})}).(*object.Object)
	avg := doubleStreamAverage([]any{dsAvg}).(*object.Object)
	if avg.FieldTable["isPresent"].Fvalue != types.JavaBoolTrue || avg.FieldTable["value"].Fvalue.(float64) != 4.0 {
		t.Fatalf("expected average 4.0, got %+v", avg.FieldTable)
	}

	// boxed()
	sb := doubleStreamBoxed([]any{doubleStreamOfArray([]any{object.MakePrimitiveObject(types.DoubleArray, types.DoubleArray, []float64{1.5, 2.5})})}).(*object.Object)
	if cnt := streamCount([]any{sb}).(int64); cnt != 2 {
		t.Fatalf("boxed().count() expected 2, got %d", cnt)
	}

	// concat + findFirst + empty
	c := doubleStreamConcat([]any{doubleStreamEmpty([]any{}), doubleStreamOfSingle([]any{9.5})}).(*object.Object)
	ff := doubleStreamFindFirst([]any{c}).(*object.Object)
	if ff.FieldTable["isPresent"].Fvalue != types.JavaBoolTrue || ff.FieldTable["value"].Fvalue.(float64) != 9.5 {
		t.Fatalf("expected OptionalDouble[9.5], got %+v", ff.FieldTable)
	}
	if doubleStreamAverage([]any{doubleStreamEmpty([]any{})}).(*object.Object).FieldTable["isPresent"].Fvalue != types.JavaBoolFalse {
		t.Fatalf("expected empty OptionalDouble for empty.average()")
	}

	// parallel / sequential / unordered
	ps := doubleStreamEmpty([]any{}).(*object.Object)
	if doubleStreamIsParallel([]any{ps}) != types.JavaBoolFalse {
		t.Errorf("expected sequential by default")
	}
	_ = doubleStreamParallel([]any{ps})
	if doubleStreamIsParallel([]any{ps}) != types.JavaBoolTrue {
		t.Errorf("expected parallel after parallel()")
	}
	_ = doubleStreamSequential([]any{ps})
	if doubleStreamIsParallel([]any{ps}) != types.JavaBoolFalse {
		t.Errorf("expected sequential after sequential()")
	}
	if doubleStreamUnordered([]any{ps}) != ps {
		t.Errorf("expected unordered to return receiver")
	}

	// Error cases
	if geb, ok := doubleStreamLimit([]any{doubleStreamEmpty([]any{}), int64(-1)}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("expected IllegalArgumentException for negative limit, got %v", geb)
	}
	if geb, ok := doubleStreamSkip([]any{doubleStreamEmpty([]any{}), int64(-1)}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("expected IllegalArgumentException for negative skip, got %v", geb)
	}
	if geb, ok := doubleStreamOfArray([]any{object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NullPointerException for of(null), got %v", geb)
	}
	if geb, ok := doubleStreamCount([]any{object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NullPointerException for null receiver, got %v", geb)
	}
}
