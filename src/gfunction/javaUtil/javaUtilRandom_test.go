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

func newRandomObj() *object.Object {
	cn := "java/util/Random"
	return object.MakeEmptyObjectWithClassName(&cn)
}

func assertJavaBoolVal(t *testing.T, v interface{}) {
	t.Helper()
	if vi, ok := v.(int64); !ok || (vi != types.JavaBoolTrue && vi != types.JavaBoolFalse) {
		t.Fatalf("expected Java boolean int64 0/1, got %T (%v)", v, v)
	}
}

func TestRandom_Init_And_SetSeed_Determinism(t *testing.T) {
	globals.InitStringPool()

	// Two instances with the same seed should produce the same sequences
	r1 := newRandomObj()
	r2 := newRandomObj()
	_ = randomInitLong([]interface{}{r1, int64(12345)})
	_ = randomInitLong([]interface{}{r2, int64(12345)})

	// nextInt/nextLong/nextFloat/nextDouble/nextBoolean equality across instances
	if a, b := randomNextInt([]interface{}{r1}).(int64), randomNextInt([]interface{}{r2}).(int64); a != b {
		t.Fatalf("nextInt mismatch: %d vs %d", a, b)
	}
	if a, b := randomNextLong([]interface{}{r1}).(int64), randomNextLong([]interface{}{r2}).(int64); a != b {
		t.Fatalf("nextLong mismatch: %d vs %d", a, b)
	}
	if a, b := randomNextFloat([]interface{}{r1}).(float64), randomNextFloat([]interface{}{r2}).(float64); a != b {
		t.Fatalf("nextFloat mismatch: %v vs %v", a, b)
	}
	if a, b := randomNextDouble([]interface{}{r1}).(float64), randomNextDouble([]interface{}{r2}).(float64); a != b {
		t.Fatalf("nextDouble mismatch: %v vs %v", a, b)
	}
	if a, b := randomNextBoolean([]interface{}{r1}).(int64), randomNextBoolean([]interface{}{r2}).(int64); a != b {
		t.Fatalf("nextBoolean mismatch: %d vs %d", a, b)
	}

	// Gaussian: call twice and compare sequences
	g1a := randomNextGaussian([]interface{}{r1}).(float64)
	g2a := randomNextGaussian([]interface{}{r2}).(float64)
	if g1a != g2a {
		t.Fatalf("nextGaussian first mismatch: %v vs %v", g1a, g2a)
	}
	g1b := randomNextGaussian([]interface{}{r1}).(float64)
	g2b := randomNextGaussian([]interface{}{r2}).(float64)
	if g1b != g2b {
		t.Fatalf("nextGaussian second mismatch: %v vs %v", g1b, g2b)
	}

	// setSeed should reset stream deterministically
	_ = randomSetSeed([]interface{}{r1, int64(777)})
	_ = randomSetSeed([]interface{}{r2, int64(777)})
	if a, b := randomNextInt([]interface{}{r1}).(int64), randomNextInt([]interface{}{r2}).(int64); a != b {
		t.Fatalf("after setSeed, nextInt mismatch: %d vs %d", a, b)
	}
}

func TestRandom_Ranges_And_Types(t *testing.T) {
	globals.InitStringPool()

	r := newRandomObj()
	_ = randomInitVoid([]interface{}{r})

	// nextInt returns int64 in [0, 2^31)
	vi := randomNextInt([]interface{}{r})
	if _, ok := vi.(int64); !ok {
		t.Fatalf("nextInt did not return int64, got %T", vi)
	}
	// nextLong returns int64 in [0, 2^63)
	vl := randomNextLong([]interface{}{r})
	if _, ok := vl.(int64); !ok {
		t.Fatalf("nextLong did not return int64, got %T", vl)
	}

	// nextFloat/nextDouble return float64 in [0,1)
	vf := randomNextFloat([]interface{}{r}).(float64)
	if !(vf >= 0.0 && vf < 1.0) {
		t.Fatalf("nextFloat out of range: %v", vf)
	}
	vd := randomNextDouble([]interface{}{r}).(float64)
	if !(vd >= 0.0 && vd < 1.0) {
		t.Fatalf("nextDouble out of range: %v", vd)
	}

	// nextBoolean returns Java boolean 0/1 as int64
	vb := randomNextBoolean([]interface{}{r})
	assertJavaBoolVal(t, vb)

	// nextInt(bound) with invalid bound -> error
	if err := randomNextIntBound([]interface{}{r, int64(0)}); err == nil {
		t.Fatalf("expected error for non-positive bound")
	} else {
		if geb, ok := err.(*ghelpers.GErrBlk); ok {
			if geb.ExceptionType != excNames.IllegalArgumentException {
				t.Fatalf("expected IllegalArgumentException, got %d", geb.ExceptionType)
			}
		}
	}

	// nextInt(bound) with positive bound in [0, bound)
	for _, b := range []int64{1, 2, 17, 100} {
		x := randomNextIntBound([]interface{}{r, b}).(int64)
		if x < 0 || x >= b {
			t.Fatalf("nextInt(%d) out of range: %d", b, x)
		}
	}
}

func TestRandom_NextBytes_FillsArray(t *testing.T) {
	globals.InitStringPool()

	r := newRandomObj()
	_ = randomInitVoid([]interface{}{r})

	// Prepare an array of 16 zero bytes in String-object wrapper
	arr := make([]byte, 16)
	jb := object.JavaByteArrayFromGoByteArray(arr)
	arrObj := object.StringObjectFromJavaByteArray(jb)

	if ret := randomNextBytes([]interface{}{r, arrObj}); ret != nil {
		t.Fatalf("nextBytes returned error: %v", ret)
	}

	outJB := object.JavaByteArrayFromStringObject(arrObj)
	if len(outJB) != 16 {
		t.Fatalf("nextBytes length mismatch: %d", len(outJB))
	}

	// Ensure not all zeros
	allZero := true
	for _, b := range outJB {
		if b != 0 {
			allZero = false
			break
		}
	}
	if allZero {
		t.Fatalf("nextBytes produced all zeros (unlikely)")
	}
}

func TestRandom_Next(t *testing.T) {
	globals.InitGlobals("test")
	Load_Util_Random()

	gm, ok := ghelpers.MethodSignatures["java/util/Random.next(I)I"]
	if !ok {
		t.Fatalf("expected java/util/Random.next(I)I to be registered")
	}
	if gm.ParamSlots != 1 {
		t.Errorf("expected ParamSlots 1, got %d", gm.ParamSlots)
	}
	if gm.NeedsContext {
		t.Errorf("expected NeedsContext false")
	}

	// Determinism across identically seeded instances and across setSeed
	r1 := newRandomObj()
	r2 := newRandomObj()
	_ = randomInitLong([]any{r1, int64(12345)})
	_ = randomInitLong([]any{r2, int64(12345)})

	for _, bits := range []int64{1, 4, 8, 16, 24, 31, 32} {
		v1 := gm.GFunction([]any{r1, bits}).(int64)
		v2 := gm.GFunction([]any{r2, bits}).(int64)
		if v1 != v2 {
			t.Fatalf("next(%d) determinism mismatch: %d vs %d", bits, v1, v2)
		}
	}

	_ = randomSetSeed([]any{r1, int64(99999)})
	_ = randomSetSeed([]any{r2, int64(99999)})
	if v1, v2 := gm.GFunction([]any{r1, int64(32)}).(int64), gm.GFunction([]any{r2, int64(32)}).(int64); v1 != v2 {
		t.Fatalf("after setSeed, next(32) mismatch: %d vs %d", v1, v2)
	}

	// bits <= 0 returns 0
	for _, bits := range []int64{0, -1, -16} {
		res := gm.GFunction([]any{r1, bits})
		val, ok := res.(int64)
		if !ok {
			t.Fatalf("next(%d) did not return int64, got %T (%v)", bits, res, res)
		}
		if val != 0 {
			t.Errorf("next(%d) expected 0, got %d", bits, val)
		}
	}

	// bits in 1..31 must be in [0, (1<<bits)-1]
	for _, bits := range []int64{1, 4, 7, 8, 9, 15, 16, 24, 31} {
		maxVal := (int64(1) << uint(bits)) - 1
		for i := 0; i < 32; i++ {
			res := gm.GFunction([]any{r1, bits})
			val, ok := res.(int64)
			if !ok {
				t.Fatalf("next(%d) did not return int64, got %T (%v)", bits, res, res)
			}
			if val < 0 || val > maxVal {
				t.Fatalf("next(%d) out of range [0, %d]: got %d", bits, maxVal, val)
			}
		}
	}

	// bits == 32 returns signed 32-bit int range, varies across calls, and produces both signs
	seen := make(map[int64]bool)
	sawNeg := false
	sawNonNeg := false
	for i := 0; i < 64; i++ {
		res := gm.GFunction([]any{r1, int64(32)})
		val, ok := res.(int64)
		if !ok {
			t.Fatalf("next(32) did not return int64, got %T (%v)", res, res)
		}
		if val < math.MinInt32 || val > math.MaxInt32 {
			t.Fatalf("next(32) out of signed 32-bit range: got %d", val)
		}
		seen[val] = true
		if val < 0 {
			sawNeg = true
		} else {
			sawNonNeg = true
		}
	}
	if len(seen) < 2 {
		t.Errorf("next(32) returned identical values across 64 calls")
	}
	if !sawNeg || !sawNonNeg {
		t.Errorf("next(32) expected both negative and non-negative values (sawNeg=%v, sawNonNeg=%v)", sawNeg, sawNonNeg)
	}

	// bits > 32 clamped to 32-bit signed int range
	for _, bits := range []int64{33, 64} {
		res := gm.GFunction([]any{r1, bits})
		val, ok := res.(int64)
		if !ok {
			t.Fatalf("next(%d) did not return int64, got %T (%v)", bits, res, res)
		}
		if val < math.MinInt32 || val > math.MaxInt32 {
			t.Fatalf("next(%d) out of signed 32-bit range: got %d", bits, val)
		}
	}

	// Missing receiver
	if res := gm.GFunction([]any{}); res == nil {
		t.Errorf("expected NullPointerException for empty params, got nil")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NullPointerException for empty params, got %v", res)
	}

	// Nil receiver
	if res := gm.GFunction([]any{nil, int64(8)}); res == nil {
		t.Errorf("expected NullPointerException for nil receiver, got nil")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NullPointerException for nil receiver, got %v", res)
	}

	// Null receiver
	if res := gm.GFunction([]any{object.Null, int64(8)}); res == nil {
		t.Errorf("expected NullPointerException for Null receiver, got nil")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NullPointerException for Null receiver, got %v", res)
	}

	// Invalid receiver type
	if res := gm.GFunction([]any{int64(42), int64(8)}); res == nil {
		t.Errorf("expected NullPointerException for invalid receiver type, got nil")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NullPointerException for invalid receiver type, got %v", res)
	}

	// Missing bits parameter
	if res := gm.GFunction([]any{r1}); res == nil {
		t.Errorf("expected IllegalArgumentException for missing bits, got nil")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("expected IllegalArgumentException for missing bits, got %v", res)
	}

	// Non-int bits parameter
	if res := gm.GFunction([]any{r1, object.StringObjectFromGoString("8")}); res == nil {
		t.Errorf("expected IllegalArgumentException for String bits, got nil")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("expected IllegalArgumentException for String bits, got %v", res)
	}
	if res := gm.GFunction([]any{r1, float64(8.0)}); res == nil {
		t.Errorf("expected IllegalArgumentException for float64 bits, got nil")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("expected IllegalArgumentException for float64 bits, got %v", res)
	}

	// Uninitialized Random object
	uninit := newRandomObj()
	if res := gm.GFunction([]any{uninit, int64(8)}); res == nil {
		t.Errorf("expected IllegalStateException for uninitialized Random, got nil")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalStateException {
		t.Errorf("expected IllegalStateException for uninitialized Random, got %v", res)
	}
}
