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
	"math/big"
	"testing"
)

func makeMockClassObj(internalOrUserName string) *object.Object {
	cls := "java/lang/Class"
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable["name"] = object.Field{
		Ftype:  types.Ref,
		Fvalue: object.StringObjectFromGoString(internalOrUserName),
	}
	return obj
}

func makeRgfSeedByteArrayObj(b []byte) *object.Object {
	cls := "[B"
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable["value"] = object.Field{
		Ftype:  types.JavaByteArray,
		Fvalue: object.JavaByteArrayFromGoByteArray(b),
	}
	return obj
}

func TestRandomGeneratorFactory_GetDefault_And_Of(t *testing.T) {
	globals.InitGlobals("test")
	Load_Util_Random_RandomGeneratorFactory()

	defRes := rgfGetDefault([]any{})
	defObj, ok := defRes.(*object.Object)
	if !ok || object.IsNull(defObj) {
		t.Fatalf("getDefault did not return object, got %T (%v)", defRes, defRes)
	}
	if cn := object.GoStringFromStringPoolIndex(defObj.KlassName); cn != classNameRandomGeneratorFactory {
		t.Fatalf("expected class %s, got %s", classNameRandomGeneratorFactory, cn)
	}
	if name := object.GoStringFromStringObject(rgfName([]any{defObj}).(*object.Object)); name != "L32X64MixRandom" {
		t.Fatalf("expected default name L32X64MixRandom, got %s", name)
	}
	if grp := object.GoStringFromStringObject(rgfGroup([]any{defObj}).(*object.Object)); grp != "LXM" {
		t.Fatalf("expected default group LXM, got %s", grp)
	}
	if sb := rgfStateBits([]any{defObj}).(int64); sb != 96 {
		t.Fatalf("expected stateBits 96, got %d", sb)
	}
	if eq := rgfEquidistribution([]any{defObj}).(int64); eq != 1 {
		t.Fatalf("expected equidistribution 1, got %d", eq)
	}
	periodObj := rgfPeriod([]any{defObj}).(*object.Object)
	periodBig := periodObj.FieldTable["value"].Fvalue.(*big.Int)
	if periodBig.String() != "79228162514264337589248983040" {
		t.Fatalf("unexpected L32X64MixRandom period: %s", periodBig.String())
	}

	// Verify boolean properties on default L32X64MixRandom
	if rgfIsStatistical([]any{defObj}) != types.JavaBoolTrue {
		t.Errorf("expected isStatistical true")
	}
	if rgfIsStochastic([]any{defObj}) != types.JavaBoolFalse {
		t.Errorf("expected isStochastic false")
	}
	if rgfIsHardware([]any{defObj}) != types.JavaBoolFalse {
		t.Errorf("expected isHardware false")
	}
	if rgfIsArbitrarilyJumpable([]any{defObj}) != types.JavaBoolFalse {
		t.Errorf("expected isArbitrarilyJumpable false")
	}
	if rgfIsJumpable([]any{defObj}) != types.JavaBoolFalse {
		t.Errorf("expected isJumpable false")
	}
	if rgfIsLeapable([]any{defObj}) != types.JavaBoolFalse {
		t.Errorf("expected isLeapable false")
	}
	if rgfIsSplittable([]any{defObj}) != types.JavaBoolTrue {
		t.Errorf("expected isSplittable true")
	}
	if rgfIsStreamable([]any{defObj}) != types.JavaBoolTrue {
		t.Errorf("expected isStreamable true")
	}
	if rgfIsDeprecated([]any{defObj}) != types.JavaBoolFalse {
		t.Errorf("expected isDeprecated false")
	}

	// of(name) error cases
	if err := rgfOf([]any{}); err == nil {
		t.Errorf("expected NPE for empty params")
	} else if geb, ok := err.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NPE for empty params, got %v", err)
	}
	if err := rgfOf([]any{nil}); err == nil {
		t.Errorf("expected NPE for nil name")
	} else if geb, ok := err.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NPE for nil name, got %v", err)
	}
	if err := rgfOf([]any{object.Null}); err == nil {
		t.Errorf("expected NPE for object.Null name")
	} else if geb, ok := err.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NPE for object.Null name, got %v", err)
	}
	if err := rgfOf([]any{object.StringObjectFromGoString("NoSuchAlgorithm")}); err == nil {
		t.Errorf("expected IllegalArgumentException for unknown algorithm")
	} else if geb, ok := err.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("expected IllegalArgumentException for unknown algorithm, got %v", err)
	}
}

func TestRandomGeneratorFactory_All_And_AlgorithmProperties(t *testing.T) {
	globals.InitGlobals("test")
	Load_Util_Random_RandomGeneratorFactory()
	Load_Util_Stream_Stream()

	streamRes := rgfAll([]any{})
	streamObj, ok := streamRes.(*object.Object)
	if !ok || object.IsNull(streamObj) {
		t.Fatalf("all() did not return Stream object, got %T", streamRes)
	}
	cnt := streamCount([]any{streamObj}).(int64)
	if cnt != int64(len(randomGeneratorSpecs)) {
		t.Fatalf("expected %d factories from all(), got %d", len(randomGeneratorSpecs), cnt)
	}

	// Check specific algorithms from all() via of(name)
	type expectedProps struct {
		group            string
		stateBits        int64
		equidistribution int64
		period           string
		statistical      int64
		stochastic       int64
		jumpable         int64
		leapable         int64
		splittable       int64
		streamable       int64
	}
	cases := map[string]expectedProps{
		"Random": {
			group:            "Legacy",
			stateBits:        48,
			equidistribution: 0,
			period:           "281474976710656",
			statistical:      types.JavaBoolTrue,
			stochastic:       types.JavaBoolFalse,
			jumpable:         types.JavaBoolFalse,
			leapable:         types.JavaBoolFalse,
			splittable:       types.JavaBoolFalse,
			streamable:       types.JavaBoolFalse,
		},
		"SecureRandom": {
			group:            "Legacy",
			stateBits:        math.MaxInt32,
			equidistribution: math.MaxInt32,
			period:           "0",
			statistical:      types.JavaBoolFalse,
			stochastic:       types.JavaBoolTrue,
			jumpable:         types.JavaBoolFalse,
			leapable:         types.JavaBoolFalse,
			splittable:       types.JavaBoolFalse,
			streamable:       types.JavaBoolFalse,
		},
		"SplittableRandom": {
			group:            "Legacy",
			stateBits:        64,
			equidistribution: 1,
			period:           "18446744073709551616",
			statistical:      types.JavaBoolTrue,
			stochastic:       types.JavaBoolFalse,
			jumpable:         types.JavaBoolFalse,
			leapable:         types.JavaBoolFalse,
			splittable:       types.JavaBoolTrue,
			streamable:       types.JavaBoolTrue,
		},
		"Xoshiro256PlusPlus": {
			group:            "Xoshiro",
			stateBits:        256,
			equidistribution: 3,
			period:           "115792089237316195423570985008687907853269984665640564039457584007913129639935",
			statistical:      types.JavaBoolTrue,
			stochastic:       types.JavaBoolFalse,
			jumpable:         types.JavaBoolTrue,
			leapable:         types.JavaBoolTrue,
			splittable:       types.JavaBoolFalse,
			streamable:       types.JavaBoolTrue,
		},
		"Xoroshiro128PlusPlus": {
			group:            "Xoroshiro",
			stateBits:        128,
			equidistribution: 1,
			period:           "340282366920938463463374607431768211455",
			statistical:      types.JavaBoolTrue,
			stochastic:       types.JavaBoolFalse,
			jumpable:         types.JavaBoolTrue,
			leapable:         types.JavaBoolTrue,
			splittable:       types.JavaBoolFalse,
			streamable:       types.JavaBoolTrue,
		},
		"L64X128MixRandom": {
			group:            "LXM",
			stateBits:        192,
			equidistribution: 2,
			period:           "6277101735386680763835789423207666416083908700390324961280",
			statistical:      types.JavaBoolTrue,
			stochastic:       types.JavaBoolFalse,
			jumpable:         types.JavaBoolFalse,
			leapable:         types.JavaBoolFalse,
			splittable:       types.JavaBoolTrue,
			streamable:       types.JavaBoolTrue,
		},
	}

	for name, exp := range cases {
		fObj := rgfOf([]any{object.StringObjectFromGoString(name)}).(*object.Object)
		if got := object.GoStringFromStringObject(rgfGroup([]any{fObj}).(*object.Object)); got != exp.group {
			t.Errorf("%s: group expected %s, got %s", name, exp.group, got)
		}
		if got := rgfStateBits([]any{fObj}).(int64); got != exp.stateBits {
			t.Errorf("%s: stateBits expected %d, got %d", name, exp.stateBits, got)
		}
		if got := rgfEquidistribution([]any{fObj}).(int64); got != exp.equidistribution {
			t.Errorf("%s: equidistribution expected %d, got %d", name, exp.equidistribution, got)
		}
		biObj := rgfPeriod([]any{fObj}).(*object.Object)
		biVal := biObj.FieldTable["value"].Fvalue.(*big.Int)
		if biVal.String() != exp.period {
			t.Errorf("%s: period expected %s, got %s", name, exp.period, biVal.String())
		}
		expectedSign := int64(1)
		if exp.period == "0" {
			expectedSign = 0
		}
		if sign := biObj.FieldTable["signum"].Fvalue.(int64); sign != expectedSign {
			t.Errorf("%s: period signum expected %d, got %d", name, expectedSign, sign)
		}
		if got := rgfIsStatistical([]any{fObj}); got != exp.statistical {
			t.Errorf("%s: isStatistical expected %v, got %v", name, exp.statistical, got)
		}
		if got := rgfIsStochastic([]any{fObj}); got != exp.stochastic {
			t.Errorf("%s: isStochastic expected %v, got %v", name, exp.stochastic, got)
		}
		if got := rgfIsJumpable([]any{fObj}); got != exp.jumpable {
			t.Errorf("%s: isJumpable expected %v, got %v", name, exp.jumpable, got)
		}
		if got := rgfIsLeapable([]any{fObj}); got != exp.leapable {
			t.Errorf("%s: isLeapable expected %v, got %v", name, exp.leapable, got)
		}
		if got := rgfIsSplittable([]any{fObj}); got != exp.splittable {
			t.Errorf("%s: isSplittable expected %v, got %v", name, exp.splittable, got)
		}
		if got := rgfIsStreamable([]any{fObj}); got != exp.streamable {
			t.Errorf("%s: isStreamable expected %v, got %v", name, exp.streamable, got)
		}
	}
}

func TestRandomGeneratorFactory_Create_Variants(t *testing.T) {
	globals.InitGlobals("test")
	Load_Util_Random()
	Load_Util_Random_RandomGeneratorFactory()

	fObj := rgfOf([]any{object.StringObjectFromGoString("L32X64MixRandom")}).(*object.Object)

	// create() produces usable Random instances
	g1 := rgfCreate([]any{fObj}).(*object.Object)
	if cn := object.GoStringFromStringPoolIndex(g1.KlassName); cn != "java/util/Random" {
		t.Fatalf("expected java/util/Random from create(), got %s", cn)
	}
	if _, ok := randomNextInt([]any{g1}).(int64); !ok {
		t.Fatalf("nextInt on created generator did not return int64")
	}

	// create(long) is deterministic for same seed
	gl1 := rgfCreateLong([]any{fObj, int64(424242)}).(*object.Object)
	gl2 := rgfCreateLong([]any{fObj, int64(424242)}).(*object.Object)
	if a, b := randomNextLong([]any{gl1}).(int64), randomNextLong([]any{gl2}).(int64); a != b {
		t.Fatalf("create(long) determinism mismatch: %d vs %d", a, b)
	}

	// create(byte[]) is deterministic for same seed bytes
	seedArr := makeRgfSeedByteArrayObj([]byte{1, 2, 3, 4, 5, 6, 7, 8})
	gb1 := rgfCreateBytes([]any{fObj, seedArr}).(*object.Object)
	gb2 := rgfCreateBytes([]any{fObj, seedArr}).(*object.Object)
	if a, b := randomNextLong([]any{gb1}).(int64), randomNextLong([]any{gb2}).(int64); a != b {
		t.Fatalf("create(byte[]) determinism mismatch: %d vs %d", a, b)
	}

	// create(byte[]) with null seed -> NullPointerException
	if err := rgfCreateBytes([]any{fObj, object.Null}); err == nil {
		t.Errorf("expected NPE for null byte[] seed")
	} else if geb, ok := err.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NPE for null byte[] seed, got %v", err)
	}
	if err := rgfCreateBytes([]any{fObj, nil}); err == nil {
		t.Errorf("expected NPE for nil byte[] seed")
	} else if geb, ok := err.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NPE for nil byte[] seed, got %v", err)
	}

	// create(long) with wrong type -> IllegalArgumentException
	if err := rgfCreateLong([]any{fObj, "bad"}); err == nil {
		t.Errorf("expected IllegalArgumentException for non-long seed")
	} else if geb, ok := err.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("expected IllegalArgumentException for non-long seed, got %v", err)
	}

	// SecureRandom factory creates java/security/SecureRandom instances
	srFactory := rgfOf([]any{object.StringObjectFromGoString("SecureRandom")}).(*object.Object)
	sr1 := rgfCreate([]any{srFactory}).(*object.Object)
	if cn := object.GoStringFromStringPoolIndex(sr1.KlassName); cn != "java/security/SecureRandom" {
		t.Fatalf("expected java/security/SecureRandom, got %s", cn)
	}
	if _, ok := sr1.FieldTable["seed"]; !ok {
		t.Fatalf("expected seed field on created SecureRandom")
	}
	sr2 := rgfCreateLong([]any{srFactory, int64(99)}).(*object.Object)
	if cn := object.GoStringFromStringPoolIndex(sr2.KlassName); cn != "java/security/SecureRandom" {
		t.Fatalf("expected java/security/SecureRandom from create(long), got %s", cn)
	}
	sr3 := rgfCreateBytes([]any{srFactory, seedArr}).(*object.Object)
	if cn := object.GoStringFromStringPoolIndex(sr3.KlassName); cn != "java/security/SecureRandom" {
		t.Fatalf("expected java/security/SecureRandom from create(byte[]), got %s", cn)
	}
}

func TestRandomGeneratorFactory_OfWithCategory_And_Errors(t *testing.T) {
	globals.InitGlobals("test")
	Load_Util_Random_RandomGeneratorFactory()

	rgClass := makeMockClassObj("java/util/random/RandomGenerator")
	splitClass := makeMockClassObj("java/util/random/RandomGenerator$SplittableGenerator")
	jumpClass := makeMockClassObj("java/util/random/RandomGenerator$JumpableGenerator")

	// Valid category match
	gen := rgfOfWithCategory([]any{object.StringObjectFromGoString("L32X64MixRandom"), rgClass})
	if _, ok := gen.(*object.Object); !ok {
		t.Fatalf("expected RandomGenerator object, got %T (%v)", gen, gen)
	}
	fac := rgfFactoryOfWithCategory([]any{object.StringObjectFromGoString("L32X64MixRandom"), splitClass})
	if _, ok := fac.(*object.Object); !ok {
		t.Fatalf("expected RandomGeneratorFactory object for splittable LXM, got %T (%v)", fac, fac)
	}

	// Mismatched category (L32X64MixRandom is not Jumpable)
	if err := rgfFactoryOfWithCategory([]any{object.StringObjectFromGoString("L32X64MixRandom"), jumpClass}); err == nil {
		t.Errorf("expected IllegalArgumentException for mismatched category")
	} else if geb, ok := err.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("expected IllegalArgumentException for mismatched category, got %v", err)
	}

	// Null category -> NPE
	if err := rgfOfWithCategory([]any{object.StringObjectFromGoString("Random"), object.Null}); err == nil {
		t.Errorf("expected NPE for null category")
	} else if geb, ok := err.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NPE for null category, got %v", err)
	}

	// Receiver error checks on instance methods
	if err := rgfName([]any{}); err == nil {
		t.Errorf("expected NPE for missing receiver")
	} else if geb, ok := err.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NPE for missing receiver, got %v", err)
	}
	if err := rgfStateBits([]any{object.Null}); err == nil {
		t.Errorf("expected NPE for Null receiver")
	} else if geb, ok := err.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NPE for Null receiver, got %v", err)
	}
	cls := classNameRandomGeneratorFactory
	uninit := object.MakeEmptyObjectWithClassName(&cls)
	if err := rgfGroup([]any{uninit}); err == nil {
		t.Errorf("expected IllegalStateException for uninitialized factory")
	} else if geb, ok := err.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalStateException {
		t.Errorf("expected IllegalStateException for uninitialized factory, got %v", err)
	}
}
