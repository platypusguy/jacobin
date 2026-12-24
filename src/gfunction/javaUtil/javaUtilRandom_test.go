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

func TestRandom_Streams_Ints_Longs_Doubles(t *testing.T) {
	globals.InitGlobals("test")
	Load_Util_Random()
	Load_Util_Stream_IntStream()
	Load_Util_Stream_LongStream()
	Load_Util_Stream_DoubleStream()
	Load_Util_Stream_Stream()

	r := newRandomObj()
	_ = randomInitLong([]any{r, int64(13579)})

	// ints() unlimited + limit + toArray
	isUnlim := ghelpers.MethodSignatures["java/util/Random.ints()Ljava/util/stream/IntStream;"].GFunction([]any{r}).(*object.Object)
	isLim := intStreamLimit([]any{isUnlim, int64(10)}).(*object.Object)
	iArr := intStreamToArray([]any{isLim}).(*object.Object).FieldTable["value"].Fvalue.([]int64)
	if len(iArr) != 10 {
		t.Fatalf("ints().limit(10) expected 10 elements, got %d", len(iArr))
	}

	// ints(J) finite
	isSize := ghelpers.MethodSignatures["java/util/Random.ints(J)Ljava/util/stream/IntStream;"].GFunction([]any{r, int64(7)}).(*object.Object)
	if cnt := intStreamCount([]any{isSize}).(int64); cnt != 7 {
		t.Fatalf("ints(7).count() expected 7, got %d", cnt)
	}

	// ints(II) unlimited range + limit
	isRng := ghelpers.MethodSignatures["java/util/Random.ints(II)Ljava/util/stream/IntStream;"].GFunction([]any{r, int64(-5), int64(5)}).(*object.Object)
	isRngArr := intStreamToArray([]any{intStreamLimit([]any{isRng, int64(25)})}).(*object.Object).FieldTable["value"].Fvalue.([]int64)
	if len(isRngArr) != 25 {
		t.Fatalf("ints(-5,5).limit(25) length expected 25, got %d", len(isRngArr))
	}
	for _, v := range isRngArr {
		if v < -5 || v >= 5 {
			t.Fatalf("ints(-5,5) out of range: %d", v)
		}
	}

	// ints(JII) finite range
	isSizeRng := ghelpers.MethodSignatures["java/util/Random.ints(JII)Ljava/util/stream/IntStream;"].GFunction([]any{r, int64(15), int64(10), int64(20)}).(*object.Object)
	isSizeRngArr := intStreamToArray([]any{isSizeRng}).(*object.Object).FieldTable["value"].Fvalue.([]int64)
	if len(isSizeRngArr) != 15 {
		t.Fatalf("ints(15,10,20) length expected 15, got %d", len(isSizeRngArr))
	}
	for _, v := range isSizeRngArr {
		if v < 10 || v >= 20 {
			t.Fatalf("ints(15,10,20) out of range: %d", v)
		}
	}

	// longs() unlimited + limit
	lsUnlim := ghelpers.MethodSignatures["java/util/Random.longs()Ljava/util/stream/LongStream;"].GFunction([]any{r}).(*object.Object)
	lArr := longStreamToArray([]any{longStreamLimit([]any{lsUnlim, int64(8)})}).(*object.Object).FieldTable["value"].Fvalue.([]int64)
	if len(lArr) != 8 {
		t.Fatalf("longs().limit(8) length expected 8, got %d", len(lArr))
	}

	// longs(J) finite
	lsSize := ghelpers.MethodSignatures["java/util/Random.longs(J)Ljava/util/stream/LongStream;"].GFunction([]any{r, int64(6)}).(*object.Object)
	if cnt := longStreamCount([]any{lsSize}).(int64); cnt != 6 {
		t.Fatalf("longs(6).count() expected 6, got %d", cnt)
	}

	// longs(JJ) unlimited range + limit
	lsRng := ghelpers.MethodSignatures["java/util/Random.longs(JJ)Ljava/util/stream/LongStream;"].GFunction([]any{r, int64(100), int64(200)}).(*object.Object)
	lsRngArr := longStreamToArray([]any{longStreamLimit([]any{lsRng, int64(20)})}).(*object.Object).FieldTable["value"].Fvalue.([]int64)
	for _, v := range lsRngArr {
		if v < 100 || v >= 200 {
			t.Fatalf("longs(100,200) out of range: %d", v)
		}
	}

	// longs(JJJ) finite range
	lsSizeRng := ghelpers.MethodSignatures["java/util/Random.longs(JJJ)Ljava/util/stream/LongStream;"].GFunction([]any{r, int64(12), int64(-50), int64(50)}).(*object.Object)
	lsSizeRngArr := longStreamToArray([]any{lsSizeRng}).(*object.Object).FieldTable["value"].Fvalue.([]int64)
	if len(lsSizeRngArr) != 12 {
		t.Fatalf("longs(12,-50,50) length expected 12, got %d", len(lsSizeRngArr))
	}
	for _, v := range lsSizeRngArr {
		if v < -50 || v >= 50 {
			t.Fatalf("longs(12,-50,50) out of range: %d", v)
		}
	}

	// doubles() unlimited + limit
	dsUnlim := ghelpers.MethodSignatures["java/util/Random.doubles()Ljava/util/stream/DoubleStream;"].GFunction([]any{r}).(*object.Object)
	dArr := doubleStreamToArray([]any{doubleStreamLimit([]any{dsUnlim, int64(9)})}).(*object.Object).FieldTable["value"].Fvalue.([]float64)
	if len(dArr) != 9 {
		t.Fatalf("doubles().limit(9) length expected 9, got %d", len(dArr))
	}
	for _, v := range dArr {
		if !(v >= 0.0 && v < 1.0) {
			t.Fatalf("doubles() out of [0,1): %v", v)
		}
	}

	// doubles(J) finite
	dsSize := ghelpers.MethodSignatures["java/util/Random.doubles(J)Ljava/util/stream/DoubleStream;"].GFunction([]any{r, int64(5)}).(*object.Object)
	if cnt := doubleStreamCount([]any{dsSize}).(int64); cnt != 5 {
		t.Fatalf("doubles(5).count() expected 5, got %d", cnt)
	}

	// doubles(DD) unlimited range + limit
	dsRng := ghelpers.MethodSignatures["java/util/Random.doubles(DD)Ljava/util/stream/DoubleStream;"].GFunction([]any{r, -2.5, 3.5}).(*object.Object)
	dsRngArr := doubleStreamToArray([]any{doubleStreamLimit([]any{dsRng, int64(20)})}).(*object.Object).FieldTable["value"].Fvalue.([]float64)
	for _, v := range dsRngArr {
		if !(v >= -2.5 && v < 3.5) {
			t.Fatalf("doubles(-2.5,3.5) out of range: %v", v)
		}
	}

	// doubles(JDD) finite range
	dsSizeRng := ghelpers.MethodSignatures["java/util/Random.doubles(JDD)Ljava/util/stream/DoubleStream;"].GFunction([]any{r, int64(11), 1.0, 2.0}).(*object.Object)
	dsSizeRngArr := doubleStreamToArray([]any{dsSizeRng}).(*object.Object).FieldTable["value"].Fvalue.([]float64)
	if len(dsSizeRngArr) != 11 {
		t.Fatalf("doubles(11,1.0,2.0) length expected 11, got %d", len(dsSizeRngArr))
	}
	for _, v := range dsSizeRngArr {
		if !(v >= 1.0 && v < 2.0) {
			t.Fatalf("doubles(11,1.0,2.0) out of range: %v", v)
		}
	}

	// Validation errors
	for _, bad := range []any{
		rgIntsSize([]any{r, int64(-1)}),
		rgIntsRange([]any{r, int64(5), int64(5)}),
		rgIntsSizeRange([]any{r, int64(-1), int64(0), int64(10)}),
		rgIntsSizeRange([]any{r, int64(5), int64(10), int64(5)}),
		rgLongsSize([]any{r, int64(-1)}),
		rgLongsRange([]any{r, int64(5), int64(5)}),
		rgLongsSizeRange([]any{r, int64(-1), int64(0), int64(10)}),
		rgLongsSizeRange([]any{r, int64(5), int64(10), int64(5)}),
		rgDoublesSize([]any{r, int64(-1)}),
		rgDoublesRange([]any{r, 5.0, 5.0}),
		rgDoublesRange([]any{r, math.NaN(), 5.0}),
		rgDoublesSizeRange([]any{r, int64(-1), 0.0, 1.0}),
		rgDoublesSizeRange([]any{r, int64(5), 2.0, 1.0}),
	} {
		if geb, ok := bad.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalArgumentException {
			t.Errorf("expected IllegalArgumentException, got %v", bad)
		}
	}
}
