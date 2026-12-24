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
	"math"
	"testing"
)

func TestRandomGenerator_StaticFactories_And_IsDeprecated(t *testing.T) {
	globals.InitGlobals("test")
	Load_Util_Random_RandomGenerator()

	defRes := rgGetDefault([]any{})
	defObj, ok := defRes.(*object.Object)
	if !ok || object.IsNull(defObj) {
		t.Fatalf("getDefault did not return object, got %T (%v)", defRes, defRes)
	}
	if rgIsDeprecated([]any{defObj}) != types.JavaBoolFalse {
		t.Errorf("expected isDeprecated false")
	}

	ofObj := rgOf([]any{object.StringObjectFromGoString("Xoshiro256PlusPlus")}).(*object.Object)
	if cn := object.GoStringFromStringPoolIndex(ofObj.KlassName); cn != "java/util/Random" {
		t.Fatalf("expected java/util/Random, got %s", cn)
	}

	srObj := rgOf([]any{object.StringObjectFromGoString("SecureRandom")}).(*object.Object)
	if cn := object.GoStringFromStringPoolIndex(srObj.KlassName); cn != "java/security/SecureRandom" {
		t.Fatalf("expected java/security/SecureRandom, got %s", cn)
	}
	if _, ok := rgNextLong([]any{srObj}).(int64); !ok {
		t.Fatalf("nextLong on SecureRandom did not return int64")
	}
	if b := rgNextBoolean([]any{srObj}); b != types.JavaBoolTrue && b != types.JavaBoolFalse {
		t.Fatalf("nextBoolean on SecureRandom returned invalid bool: %v", b)
	}

	// Error cases for of(name)
	if err := rgOf([]any{}); err == nil {
		t.Errorf("expected NPE for empty params")
	} else if geb, ok := err.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NPE for empty params, got %v", err)
	}
	if err := rgOf([]any{object.Null}); err == nil {
		t.Errorf("expected NPE for null name")
	} else if geb, ok := err.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NPE for null name, got %v", err)
	}
	if err := rgOf([]any{object.StringObjectFromGoString("UnknownAlg")}); err == nil {
		t.Errorf("expected IllegalArgumentException for unknown algorithm")
	} else if geb, ok := err.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("expected IllegalArgumentException for unknown algorithm, got %v", err)
	}
}

func TestRandomGenerator_Ints_And_Longs(t *testing.T) {
	globals.InitGlobals("test")
	Load_Util_Random()
	Load_Util_Random_RandomGenerator()

	r := newRandomObj()
	_ = randomInitLong([]any{r, int64(2026)})

	// nextInt() produces full 32-bit signed range (both negative and non-negative)
	sawNegInt, sawPosInt := false, false
	for i := 0; i < 64; i++ {
		v := rgNextInt([]any{r}).(int64)
		if v < math.MinInt32 || v > math.MaxInt32 {
			t.Fatalf("nextInt() out of int32 range: %d", v)
		}
		if v < 0 {
			sawNegInt = true
		} else {
			sawPosInt = true
		}
	}
	if !sawNegInt || !sawPosInt {
		t.Errorf("nextInt() expected both negative and non-negative values")
	}

	// nextInt(bound)
	for _, bound := range []int64{1, 2, 7, 16, 1000} {
		for i := 0; i < 32; i++ {
			v := rgNextIntBound([]any{r, bound}).(int64)
			if v < 0 || v >= bound {
				t.Fatalf("nextInt(%d) out of range: %d", bound, v)
			}
		}
	}

	// nextInt(origin, bound) including wide ranges spanning negative to positive
	intRanges := [][2]int64{
		{-10, 10},
		{100, 101},
		{math.MinInt32, math.MaxInt32},
		{-1000, -500},
	}
	for _, rng := range intRanges {
		for i := 0; i < 32; i++ {
			v := rgNextIntRange([]any{r, rng[0], rng[1]}).(int64)
			if v < rng[0] || v >= rng[1] {
				t.Fatalf("nextInt(%d, %d) out of range: %d", rng[0], rng[1], v)
			}
		}
	}

	// nextLong() produces full 64-bit signed range
	sawNegLong, sawPosLong := false, false
	for i := 0; i < 64; i++ {
		v := rgNextLong([]any{r}).(int64)
		if v < 0 {
			sawNegLong = true
		} else {
			sawPosLong = true
		}
	}
	if !sawNegLong || !sawPosLong {
		t.Errorf("nextLong() expected both negative and non-negative values")
	}

	// nextLong(bound)
	for _, bound := range []int64{1, 2, 13, 1 << 40, math.MaxInt64} {
		for i := 0; i < 32; i++ {
			v := rgNextLongBound([]any{r, bound}).(int64)
			if v < 0 || v >= bound {
				t.Fatalf("nextLong(%d) out of range: %d", bound, v)
			}
		}
	}

	// nextLong(origin, bound) including full int64 span (no signed overflow)
	longRanges := [][2]int64{
		{-100, 100},
		{500, 501},
		{math.MinInt64, math.MaxInt64},
		{math.MinInt64, 0},
	}
	for _, rng := range longRanges {
		for i := 0; i < 32; i++ {
			v := rgNextLongRange([]any{r, rng[0], rng[1]}).(int64)
			if v < rng[0] || v >= rng[1] {
				t.Fatalf("nextLong(%d, %d) out of range: %d", rng[0], rng[1], v)
			}
		}
	}

	// Invalid bounds/ranges
	for _, bad := range []any{
		rgNextIntBound([]any{r, int64(0)}),
		rgNextIntBound([]any{r, int64(-5)}),
		rgNextIntRange([]any{r, int64(5), int64(5)}),
		rgNextIntRange([]any{r, int64(10), int64(5)}),
		rgNextLongBound([]any{r, int64(0)}),
		rgNextLongBound([]any{r, int64(-1)}),
		rgNextLongRange([]any{r, int64(5), int64(5)}),
		rgNextLongRange([]any{r, int64(10), int64(5)}),
	} {
		if geb, ok := bad.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalArgumentException {
			t.Errorf("expected IllegalArgumentException, got %v", bad)
		}
	}
}

func TestRandomGenerator_Doubles_Floats_Gaussian_Exponential_Bytes(t *testing.T) {
	globals.InitGlobals("test")
	Load_Util_Random()
	Load_Util_Random_RandomGenerator()

	r := newRandomObj()
	_ = randomInitLong([]any{r, int64(7777)})

	// nextDouble(), nextDouble(bound), nextDouble(origin, bound)
	for i := 0; i < 32; i++ {
		d := rgNextDouble([]any{r}).(float64)
		if !(d >= 0.0 && d < 1.0) {
			t.Fatalf("nextDouble() out of [0,1): %v", d)
		}
		db := rgNextDoubleBound([]any{r, 5.5}).(float64)
		if !(db >= 0.0 && db < 5.5) {
			t.Fatalf("nextDouble(5.5) out of range: %v", db)
		}
		dr := rgNextDoubleRange([]any{r, -3.5, 2.5}).(float64)
		if !(dr >= -3.5 && dr < 2.5) {
			t.Fatalf("nextDouble(-3.5, 2.5) out of range: %v", dr)
		}
		// Wide double range (bound - origin overflows float64)
		dw := rgNextDoubleRange([]any{r, -1e308, 1e308}).(float64)
		if !(dw >= -1e308 && dw < 1e308) {
			t.Fatalf("nextDouble(-1e308, 1e308) out of range: %v", dw)
		}
	}

	// nextFloat(), nextFloat(bound), nextFloat(origin, bound)
	for i := 0; i < 32; i++ {
		f := rgNextFloat([]any{r}).(float64)
		if !(f >= 0.0 && f < 1.0) {
			t.Fatalf("nextFloat() out of [0,1): %v", f)
		}
		fb := rgNextFloatBound([]any{r, float64(float32(3.25))}).(float64)
		if !(fb >= 0.0 && fb < 3.25) {
			t.Fatalf("nextFloat(3.25) out of range: %v", fb)
		}
		fr := rgNextFloatRange([]any{r, float64(float32(-2.0)), float64(float32(4.0))}).(float64)
		if !(fr >= -2.0 && fr < 4.0) {
			t.Fatalf("nextFloat(-2, 4) out of range: %v", fr)
		}
	}

	// nextGaussian(), nextGaussian(mean, stddev)
	g := rgNextGaussian([]any{r}).(float64)
	if math.IsNaN(g) || math.IsInf(g, 0) {
		t.Fatalf("nextGaussian() returned non-finite value: %v", g)
	}
	if g0 := rgNextGaussianMeanStddev([]any{r, 5.0, 0.0}).(float64); g0 != 5.0 {
		t.Fatalf("nextGaussian(5.0, 0.0) expected 5.0, got %v", g0)
	}
	gms := rgNextGaussianMeanStddev([]any{r, 10.0, 2.0}).(float64)
	if math.IsNaN(gms) || math.IsInf(gms, 0) {
		t.Fatalf("nextGaussian(10, 2) returned non-finite value: %v", gms)
	}

	// nextExponential()
	for i := 0; i < 32; i++ {
		ex := rgNextExponential([]any{r}).(float64)
		if math.IsNaN(ex) || math.IsInf(ex, 0) || ex < 0.0 {
			t.Fatalf("nextExponential() invalid value: %v", ex)
		}
	}

	// nextBoolean()
	assertJavaBoolVal(t, rgNextBoolean([]any{r}))

	// nextBytes([B)
	arrObj := makeRgfSeedByteArrayObj(make([]byte, 16))
	if ret := rgNextBytes([]any{r, arrObj}); ret != nil {
		t.Fatalf("nextBytes returned error: %v", ret)
	}
	jb := arrObj.FieldTable["value"].Fvalue.([]types.JavaByte)
	allZero := true
	for _, b := range jb {
		if b != 0 {
			allZero = false
			break
		}
	}
	if allZero {
		t.Fatalf("nextBytes produced all zeros")
	}

	// nextBytes(null) -> NullPointerException
	if err := rgNextBytes([]any{r, object.Null}); err == nil {
		t.Errorf("expected NPE for null byte array")
	} else if geb, ok := err.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NPE for null byte array, got %v", err)
	}

	// Floating-point validation errors
	for _, bad := range []any{
		rgNextDoubleBound([]any{r, 0.0}),
		rgNextDoubleBound([]any{r, -1.0}),
		rgNextDoubleBound([]any{r, math.Inf(1)}),
		rgNextDoubleBound([]any{r, math.NaN()}),
		rgNextDoubleRange([]any{r, 5.0, 5.0}),
		rgNextDoubleRange([]any{r, math.Inf(-1), 1.0}),
		rgNextDoubleRange([]any{r, math.NaN(), 1.0}),
		rgNextFloatBound([]any{r, 0.0}),
		rgNextFloatBound([]any{r, math.Inf(1)}),
		rgNextFloatRange([]any{r, 1.0, 1.0}),
		rgNextFloatRange([]any{r, 1.0, math.NaN()}),
		rgNextGaussianMeanStddev([]any{r, 0.0, -0.5}),
	} {
		if geb, ok := bad.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalArgumentException {
			t.Errorf("expected IllegalArgumentException, got %v", bad)
		}
	}

	// Receiver errors
	if geb, ok := rgNextInt([]any{}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NPE for empty params, got %v", geb)
	}
	if geb, ok := rgNextLong([]any{object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NPE for null receiver, got %v", geb)
	}
	uninit := newRandomObj()
	if geb, ok := rgNextInt([]any{uninit}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalStateException {
		t.Errorf("expected IllegalStateException for uninitialized Random, got %v", geb)
	}
}
