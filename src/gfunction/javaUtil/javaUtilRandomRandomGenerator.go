/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaUtil

import (
	cryptoRand "crypto/rand"
	"encoding/binary"
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"math"
)

// Load_Util_Random_RandomGenerator registers java/util/random/RandomGenerator methods.
func Load_Util_Random_RandomGenerator() {
	ghelpers.MethodSignatures["java/util/random/RandomGenerator.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.doubles()Ljava/util/stream/DoubleStream;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgDoubles,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.doubles(DD)Ljava/util/stream/DoubleStream;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  rgDoublesRange,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.doubles(J)Ljava/util/stream/DoubleStream;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  rgDoublesSize,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.doubles(JDD)Ljava/util/stream/DoubleStream;"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  rgDoublesSizeRange,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.getDefault()Ljava/util/random/RandomGenerator;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgGetDefault,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.ints()Ljava/util/stream/IntStream;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgInts,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.ints(II)Ljava/util/stream/IntStream;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  rgIntsRange,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.ints(J)Ljava/util/stream/IntStream;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  rgIntsSize,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.ints(JII)Ljava/util/stream/IntStream;"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  rgIntsSizeRange,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.isDeprecated()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgIsDeprecated,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.longs()Ljava/util/stream/LongStream;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgLongs,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.longs(J)Ljava/util/stream/LongStream;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  rgLongsSize,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.longs(JJ)Ljava/util/stream/LongStream;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  rgLongsRange,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.longs(JJJ)Ljava/util/stream/LongStream;"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  rgLongsSizeRange,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.nextBoolean()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgNextBoolean,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.nextBytes([B)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  rgNextBytes,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.nextDouble()D"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgNextDouble,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.nextDouble(D)D"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  rgNextDoubleBound,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.nextDouble(DD)D"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  rgNextDoubleRange,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.nextExponential()D"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgNextExponential,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.nextFloat()F"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgNextFloat,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.nextFloat(F)F"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  rgNextFloatBound,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.nextFloat(FF)F"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  rgNextFloatRange,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.nextGaussian()D"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgNextGaussian,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.nextGaussian(DD)D"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  rgNextGaussianMeanStddev,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.nextInt()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgNextInt,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.nextInt(I)I"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  rgNextIntBound,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.nextInt(II)I"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  rgNextIntRange,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.nextLong()J"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgNextLong,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.nextLong(J)J"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  rgNextLongBound,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.nextLong(JJ)J"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  rgNextLongRange,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGenerator.of(Ljava/lang/String;)Ljava/util/random/RandomGenerator;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  rgOf,
		}
}

func rgGetReceiver(params []any, methodName string) (*object.Object, *ghelpers.GErrBlk) {
	if len(params) < 1 {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, methodName+": missing receiver")
	}
	obj, ok := params[0].(*object.Object)
	if !ok || object.IsNull(obj) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, fmt.Sprintf("%s: invalid or null receiver: %T", methodName, params[0]))
	}
	return obj, nil
}

func rgNextUint64(obj *object.Object, methodName string) (uint64, *ghelpers.GErrBlk) {
	if object.GoStringFromStringPoolIndex(obj.KlassName) == "java/security/SecureRandom" {
		var buf [8]byte
		if _, err := cryptoRand.Read(buf[:]); err != nil {
			return 0, ghelpers.GetGErrBlk(excNames.RuntimeException, fmt.Sprintf("%s: crypto/rand.Read failed: %v", methodName, err))
		}
		return binary.BigEndian.Uint64(buf[:]), nil
	}

	global := globals.GetGlobalRef()
	global.RandomLock.Lock()
	defer global.RandomLock.Unlock()

	fld, ok := obj.FieldTable["value"]
	if !ok {
		return 0, ghelpers.GetGErrBlk(excNames.IllegalStateException, methodName+": RandomGenerator object is not initialized")
	}
	r, ok := fld.Fvalue.(Random)
	if !ok || r.rand == nil {
		return 0, ghelpers.GetGErrBlk(excNames.IllegalStateException, methodName+": RandomGenerator internal state is invalid")
	}
	return r.rand.Uint64(), nil
}

func rgFillBytes(obj *object.Object, buf []byte, methodName string) *ghelpers.GErrBlk {
	if object.GoStringFromStringPoolIndex(obj.KlassName) == "java/security/SecureRandom" {
		if _, err := cryptoRand.Read(buf); err != nil {
			return ghelpers.GetGErrBlk(excNames.RuntimeException, fmt.Sprintf("%s: crypto/rand.Read failed: %v", methodName, err))
		}
		return nil
	}

	global := globals.GetGlobalRef()
	global.RandomLock.Lock()
	defer global.RandomLock.Unlock()

	fld, ok := obj.FieldTable["value"]
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, methodName+": RandomGenerator object is not initialized")
	}
	r, ok := fld.Fvalue.(Random)
	if !ok || r.rand == nil {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, methodName+": RandomGenerator internal state is invalid")
	}
	_, _ = r.rand.Read(buf)
	return nil
}

// rgBoundedUint64 returns a uniformly distributed uint64 in [0, bound) for bound > 0.
func rgBoundedUint64(obj *object.Object, bound uint64, methodName string) (uint64, *ghelpers.GErrBlk) {
	if bound == 1 {
		return 0, nil
	}
	if (bound & (bound - 1)) == 0 {
		u, errBlk := rgNextUint64(obj, methodName)
		if errBlk != nil {
			return 0, errBlk
		}
		return u & (bound - 1), nil
	}
	threshold := (^bound + 1) % bound
	for {
		u, errBlk := rgNextUint64(obj, methodName)
		if errBlk != nil {
			return 0, errBlk
		}
		if u >= threshold {
			return u % bound, nil
		}
	}
}

func rgNextDoubleUnit(obj *object.Object, methodName string) (float64, *ghelpers.GErrBlk) {
	u, errBlk := rgNextUint64(obj, methodName)
	if errBlk != nil {
		return 0, errBlk
	}
	return float64(u>>11) * (1.0 / (1 << 53)), nil
}

func rgNextFloatUnit(obj *object.Object, methodName string) (float32, *ghelpers.GErrBlk) {
	u, errBlk := rgNextUint64(obj, methodName)
	if errBlk != nil {
		return 0, errBlk
	}
	return float32(u>>40) * (1.0 / (1 << 24)), nil
}

func rgNextGaussianUnit(obj *object.Object, methodName string) (float64, *ghelpers.GErrBlk) {
	var v1, v2, s float64
	for {
		u1, errBlk := rgNextDoubleUnit(obj, methodName)
		if errBlk != nil {
			return 0, errBlk
		}
		u2, errBlk := rgNextDoubleUnit(obj, methodName)
		if errBlk != nil {
			return 0, errBlk
		}
		v1 = 2.0*u1 - 1.0
		v2 = 2.0*u2 - 1.0
		s = v1*v1 + v2*v2
		if s < 1.0 && s != 0.0 {
			break
		}
	}
	multiplier := math.Sqrt(-2.0 * math.Log(s) / s)
	return v1 * multiplier, nil
}

func rgExtractFloat64(val any, methodName, paramName string) (float64, *ghelpers.GErrBlk) {
	switch v := val.(type) {
	case float64:
		return v, nil
	case float32:
		return float64(v), nil
	default:
		return 0, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("%s: %s must be a floating-point value, observed: %T", methodName, paramName, val))
	}
}

func rgExtractFloat32(val any, methodName, paramName string) (float32, *ghelpers.GErrBlk) {
	switch v := val.(type) {
	case float64:
		return float32(v), nil
	case float32:
		return v, nil
	default:
		return 0, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("%s: %s must be a float, observed: %T", methodName, paramName, val))
	}
}

// "java/util/random/RandomGenerator.getDefault()Ljava/util/random/RandomGenerator;"
func rgGetDefault([]any) any {
	return createGeneratorForSpec(randomGeneratorSpecMap[defaultRandomGeneratorName], false, 0, nil)
}

// "java/util/random/RandomGenerator.of(Ljava/lang/String;)Ljava/util/random/RandomGenerator;"
func rgOf(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "rgOf: missing algorithm name")
	}
	spec, errBlk := lookupRandomGeneratorSpec(params[0], "rgOf")
	if errBlk != nil {
		return errBlk
	}
	return createGeneratorForSpec(spec, false, 0, nil)
}

// "java/util/random/RandomGenerator.isDeprecated()Z"
func rgIsDeprecated(params []any) any {
	if _, errBlk := rgGetReceiver(params, "rgIsDeprecated"); errBlk != nil {
		return errBlk
	}
	return types.JavaBoolFalse
}

// "java/util/random/RandomGenerator.nextBoolean()Z"
func rgNextBoolean(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgNextBoolean")
	if errBlk != nil {
		return errBlk
	}
	u, errBlk := rgNextUint64(obj, "rgNextBoolean")
	if errBlk != nil {
		return errBlk
	}
	if int64(u) < 0 {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

// "java/util/random/RandomGenerator.nextBytes([B)V"
func rgNextBytes(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgNextBytes")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Cannot read the array length because \"bytes\" is null")
	}
	bObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("rgNextBytes: bytes must be a byte array, observed: %T", params[1]))
	}
	if object.IsNull(bObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Cannot read the array length because \"bytes\" is null")
	}
	fld, ok := bObj.FieldTable["value"]
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgNextBytes: byte array missing value field")
	}

	switch v := fld.Fvalue.(type) {
	case []types.JavaByte:
		goBytes := make([]byte, len(v))
		if errBlk := rgFillBytes(obj, goBytes, "rgNextBytes"); errBlk != nil {
			return errBlk
		}
		bObj.FieldTable["value"] = object.Field{
			Ftype:  types.JavaByteArray,
			Fvalue: object.JavaByteArrayFromGoByteArray(goBytes),
		}
	case []byte:
		if errBlk := rgFillBytes(obj, v, "rgNextBytes"); errBlk != nil {
			return errBlk
		}
	default:
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("rgNextBytes: unrecognized byte array field type: %T", fld.Fvalue))
	}
	return nil
}

// "java/util/random/RandomGenerator.nextDouble()D"
func rgNextDouble(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgNextDouble")
	if errBlk != nil {
		return errBlk
	}
	val, errBlk := rgNextDoubleUnit(obj, "rgNextDouble")
	if errBlk != nil {
		return errBlk
	}
	return val
}

// "java/util/random/RandomGenerator.nextDouble(D)D"
func rgNextDoubleBound(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgNextDoubleBound")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgNextDoubleBound: missing bound parameter")
	}
	bound, errBlk := rgExtractFloat64(params[1], "rgNextDoubleBound", "bound")
	if errBlk != nil {
		return errBlk
	}
	if math.IsNaN(bound) || math.IsInf(bound, 0) || bound <= 0.0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "bound must be finite and positive")
	}
	u, errBlk := rgNextDoubleUnit(obj, "rgNextDoubleBound")
	if errBlk != nil {
		return errBlk
	}
	r := u * bound
	if r >= bound {
		r = math.Nextafter(bound, math.Inf(-1))
	}
	return r
}

// "java/util/random/RandomGenerator.nextDouble(DD)D"
func rgNextDoubleRange(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgNextDoubleRange")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgNextDoubleRange: missing origin or bound parameter")
	}
	origin, errBlk := rgExtractFloat64(params[1], "rgNextDoubleRange", "origin")
	if errBlk != nil {
		return errBlk
	}
	bound, errBlk := rgExtractFloat64(params[2], "rgNextDoubleRange", "bound")
	if errBlk != nil {
		return errBlk
	}
	if math.IsNaN(origin) || math.IsInf(origin, 0) || math.IsNaN(bound) || math.IsInf(bound, 0) || origin >= bound {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "bound must be greater than origin")
	}
	u, errBlk := rgNextDoubleUnit(obj, "rgNextDoubleRange")
	if errBlk != nil {
		return errBlk
	}
	var r float64
	diff := bound - origin
	if !math.IsInf(diff, 0) {
		r = u*diff + origin
	} else {
		r = (u*(0.5*bound-0.5*origin) + 0.5*origin) * 2.0
	}
	if r >= bound {
		r = math.Nextafter(bound, math.Inf(-1))
	}
	return r
}

// "java/util/random/RandomGenerator.nextExponential()D"
func rgNextExponential(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgNextExponential")
	if errBlk != nil {
		return errBlk
	}
	u, errBlk := rgNextDoubleUnit(obj, "rgNextExponential")
	if errBlk != nil {
		return errBlk
	}
	val := -math.Log(1.0 - u)
	if val == 0 {
		val = 0.0
	}
	return val
}

// "java/util/random/RandomGenerator.nextFloat()F"
func rgNextFloat(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgNextFloat")
	if errBlk != nil {
		return errBlk
	}
	val, errBlk := rgNextFloatUnit(obj, "rgNextFloat")
	if errBlk != nil {
		return errBlk
	}
	return float64(val)
}

// "java/util/random/RandomGenerator.nextFloat(F)F"
func rgNextFloatBound(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgNextFloatBound")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgNextFloatBound: missing bound parameter")
	}
	bound, errBlk := rgExtractFloat32(params[1], "rgNextFloatBound", "bound")
	if errBlk != nil {
		return errBlk
	}
	if math.IsNaN(float64(bound)) || math.IsInf(float64(bound), 0) || bound <= 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "bound must be finite and positive")
	}
	u, errBlk := rgNextFloatUnit(obj, "rgNextFloatBound")
	if errBlk != nil {
		return errBlk
	}
	r := u * bound
	if r >= bound {
		r = math.Nextafter32(bound, float32(math.Inf(-1)))
	}
	return float64(r)
}

// "java/util/random/RandomGenerator.nextFloat(FF)F"
func rgNextFloatRange(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgNextFloatRange")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgNextFloatRange: missing origin or bound parameter")
	}
	origin, errBlk := rgExtractFloat32(params[1], "rgNextFloatRange", "origin")
	if errBlk != nil {
		return errBlk
	}
	bound, errBlk := rgExtractFloat32(params[2], "rgNextFloatRange", "bound")
	if errBlk != nil {
		return errBlk
	}
	if math.IsNaN(float64(origin)) || math.IsInf(float64(origin), 0) ||
		math.IsNaN(float64(bound)) || math.IsInf(float64(bound), 0) ||
		origin >= bound {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "bound must be greater than origin")
	}
	u, errBlk := rgNextFloatUnit(obj, "rgNextFloatRange")
	if errBlk != nil {
		return errBlk
	}
	var r float32
	diff := bound - origin
	if !math.IsInf(float64(diff), 0) {
		r = u*diff + origin
	} else {
		r = (u*(0.5*bound-0.5*origin) + 0.5*origin) * 2.0
	}
	if r >= bound {
		r = math.Nextafter32(bound, float32(math.Inf(-1)))
	}
	return float64(r)
}

// "java/util/random/RandomGenerator.nextGaussian()D"
func rgNextGaussian(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgNextGaussian")
	if errBlk != nil {
		return errBlk
	}
	val, errBlk := rgNextGaussianUnit(obj, "rgNextGaussian")
	if errBlk != nil {
		return errBlk
	}
	return val
}

// "java/util/random/RandomGenerator.nextGaussian(DD)D"
func rgNextGaussianMeanStddev(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgNextGaussianMeanStddev")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgNextGaussianMeanStddev: missing mean or stddev parameter")
	}
	mean, errBlk := rgExtractFloat64(params[1], "rgNextGaussianMeanStddev", "mean")
	if errBlk != nil {
		return errBlk
	}
	stddev, errBlk := rgExtractFloat64(params[2], "rgNextGaussianMeanStddev", "stddev")
	if errBlk != nil {
		return errBlk
	}
	if stddev < 0.0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "standard deviation must be non-negative")
	}
	z, errBlk := rgNextGaussianUnit(obj, "rgNextGaussianMeanStddev")
	if errBlk != nil {
		return errBlk
	}
	return mean + stddev*z
}

// "java/util/random/RandomGenerator.nextInt()I"
func rgNextInt(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgNextInt")
	if errBlk != nil {
		return errBlk
	}
	u, errBlk := rgNextUint64(obj, "rgNextInt")
	if errBlk != nil {
		return errBlk
	}
	return int64(int32(u >> 32))
}

// "java/util/random/RandomGenerator.nextInt(I)I"
func rgNextIntBound(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgNextIntBound")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgNextIntBound: missing bound parameter")
	}
	bound64, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("rgNextIntBound: bound must be an int, observed: %T", params[1]))
	}
	bound := int32(bound64)
	if bound <= 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "bound must be positive")
	}
	v, errBlk := rgBoundedUint64(obj, uint64(bound), "rgNextIntBound")
	if errBlk != nil {
		return errBlk
	}
	return int64(int32(v))
}

// "java/util/random/RandomGenerator.nextInt(II)I"
func rgNextIntRange(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgNextIntRange")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgNextIntRange: missing origin or bound parameter")
	}
	origin64, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("rgNextIntRange: origin must be an int, observed: %T", params[1]))
	}
	bound64, ok := params[2].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("rgNextIntRange: bound must be an int, observed: %T", params[2]))
	}
	origin := int32(origin64)
	bound := int32(bound64)
	if origin >= bound {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "bound must be greater than origin")
	}
	span := uint64(int64(bound) - int64(origin))
	offset, errBlk := rgBoundedUint64(obj, span, "rgNextIntRange")
	if errBlk != nil {
		return errBlk
	}
	return int64(int32(int64(origin) + int64(offset)))
}

// "java/util/random/RandomGenerator.nextLong()J"
func rgNextLong(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgNextLong")
	if errBlk != nil {
		return errBlk
	}
	u, errBlk := rgNextUint64(obj, "rgNextLong")
	if errBlk != nil {
		return errBlk
	}
	return int64(u)
}

// "java/util/random/RandomGenerator.nextLong(J)J"
func rgNextLongBound(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgNextLongBound")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgNextLongBound: missing bound parameter")
	}
	bound, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("rgNextLongBound: bound must be a long, observed: %T", params[1]))
	}
	if bound <= 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "bound must be positive")
	}
	v, errBlk := rgBoundedUint64(obj, uint64(bound), "rgNextLongBound")
	if errBlk != nil {
		return errBlk
	}
	return int64(v)
}

// "java/util/random/RandomGenerator.nextLong(JJ)J"
func rgNextLongRange(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgNextLongRange")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgNextLongRange: missing origin or bound parameter")
	}
	origin, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("rgNextLongRange: origin must be a long, observed: %T", params[1]))
	}
	bound, ok := params[2].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("rgNextLongRange: bound must be a long, observed: %T", params[2]))
	}
	if origin >= bound {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "bound must be greater than origin")
	}
	span := uint64(bound) - uint64(origin)
	offset, errBlk := rgBoundedUint64(obj, span, "rgNextLongRange")
	if errBlk != nil {
		return errBlk
	}
	return int64(uint64(origin) + offset)
}

// ---------- Stream factories shared by Random and RandomGenerator ----------

func rgCheckStreamReceiver(obj *object.Object, methodName string) *ghelpers.GErrBlk {
	if object.GoStringFromStringPoolIndex(obj.KlassName) == "java/security/SecureRandom" {
		return nil
	}
	global := globals.GetGlobalRef()
	global.RandomLock.Lock()
	defer global.RandomLock.Unlock()
	fld, ok := obj.FieldTable["value"]
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, methodName+": Random object is not initialized")
	}
	r, ok := fld.Fvalue.(Random)
	if !ok || r.rand == nil {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, methodName+": Random internal state is invalid")
	}
	return nil
}

func rgMakeDoubleRangeVal(obj *object.Object, origin, bound float64, methodName string) (float64, *ghelpers.GErrBlk) {
	u, errBlk := rgNextDoubleUnit(obj, methodName)
	if errBlk != nil {
		return 0, errBlk
	}
	var r float64
	diff := bound - origin
	if !math.IsInf(diff, 0) {
		r = u*diff + origin
	} else {
		r = (u*(0.5*bound-0.5*origin) + 0.5*origin) * 2.0
	}
	if r >= bound {
		r = math.Nextafter(bound, math.Inf(-1))
	}
	return r, nil
}

// doubles()Ljava/util/stream/DoubleStream;
func rgDoubles(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgDoubles")
	if errBlk != nil {
		return errBlk
	}
	if errBlk := rgCheckStreamReceiver(obj, "rgDoubles"); errBlk != nil {
		return errBlk
	}
	return makeDoubleStreamFromGenerator(-1, func() (float64, *ghelpers.GErrBlk) {
		return rgNextDoubleUnit(obj, "rgDoubles")
	})
}

// doubles(J)Ljava/util/stream/DoubleStream;
func rgDoublesSize(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgDoublesSize")
	if errBlk != nil {
		return errBlk
	}
	if errBlk := rgCheckStreamReceiver(obj, "rgDoublesSize"); errBlk != nil {
		return errBlk
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgDoublesSize: missing streamSize")
	}
	size, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("rgDoublesSize: streamSize must be long, observed: %T", params[1]))
	}
	if size < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "size must be non-negative")
	}
	return makeDoubleStreamFromGenerator(size, func() (float64, *ghelpers.GErrBlk) {
		return rgNextDoubleUnit(obj, "rgDoublesSize")
	})
}

// doubles(DD)Ljava/util/stream/DoubleStream;
func rgDoublesRange(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgDoublesRange")
	if errBlk != nil {
		return errBlk
	}
	if errBlk := rgCheckStreamReceiver(obj, "rgDoublesRange"); errBlk != nil {
		return errBlk
	}
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgDoublesRange: missing origin or bound")
	}
	origin, errBlk := rgExtractFloat64(params[1], "rgDoublesRange", "origin")
	if errBlk != nil {
		return errBlk
	}
	bound, errBlk := rgExtractFloat64(params[2], "rgDoublesRange", "bound")
	if errBlk != nil {
		return errBlk
	}
	if math.IsNaN(origin) || math.IsInf(origin, 0) || math.IsNaN(bound) || math.IsInf(bound, 0) || origin >= bound {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "bound must be greater than origin")
	}
	return makeDoubleStreamFromGenerator(-1, func() (float64, *ghelpers.GErrBlk) {
		return rgMakeDoubleRangeVal(obj, origin, bound, "rgDoublesRange")
	})
}

// doubles(JDD)Ljava/util/stream/DoubleStream;
func rgDoublesSizeRange(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgDoublesSizeRange")
	if errBlk != nil {
		return errBlk
	}
	if errBlk := rgCheckStreamReceiver(obj, "rgDoublesSizeRange"); errBlk != nil {
		return errBlk
	}
	if len(params) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgDoublesSizeRange: missing arguments")
	}
	size, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("rgDoublesSizeRange: streamSize must be long, observed: %T", params[1]))
	}
	if size < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "size must be non-negative")
	}
	origin, errBlk := rgExtractFloat64(params[2], "rgDoublesSizeRange", "origin")
	if errBlk != nil {
		return errBlk
	}
	bound, errBlk := rgExtractFloat64(params[3], "rgDoublesSizeRange", "bound")
	if errBlk != nil {
		return errBlk
	}
	if math.IsNaN(origin) || math.IsInf(origin, 0) || math.IsNaN(bound) || math.IsInf(bound, 0) || origin >= bound {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "bound must be greater than origin")
	}
	return makeDoubleStreamFromGenerator(size, func() (float64, *ghelpers.GErrBlk) {
		return rgMakeDoubleRangeVal(obj, origin, bound, "rgDoublesSizeRange")
	})
}

// ints()Ljava/util/stream/IntStream;
func rgInts(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgInts")
	if errBlk != nil {
		return errBlk
	}
	if errBlk := rgCheckStreamReceiver(obj, "rgInts"); errBlk != nil {
		return errBlk
	}
	return makeIntStreamFromGenerator(-1, func() (int32, *ghelpers.GErrBlk) {
		u, errBlk := rgNextUint64(obj, "rgInts")
		if errBlk != nil {
			return 0, errBlk
		}
		return int32(u >> 32), nil
	})
}

// ints(J)Ljava/util/stream/IntStream;
func rgIntsSize(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgIntsSize")
	if errBlk != nil {
		return errBlk
	}
	if errBlk := rgCheckStreamReceiver(obj, "rgIntsSize"); errBlk != nil {
		return errBlk
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgIntsSize: missing streamSize")
	}
	size, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("rgIntsSize: streamSize must be long, observed: %T", params[1]))
	}
	if size < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "size must be non-negative")
	}
	return makeIntStreamFromGenerator(size, func() (int32, *ghelpers.GErrBlk) {
		u, errBlk := rgNextUint64(obj, "rgIntsSize")
		if errBlk != nil {
			return 0, errBlk
		}
		return int32(u >> 32), nil
	})
}

// ints(II)Ljava/util/stream/IntStream;
func rgIntsRange(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgIntsRange")
	if errBlk != nil {
		return errBlk
	}
	if errBlk := rgCheckStreamReceiver(obj, "rgIntsRange"); errBlk != nil {
		return errBlk
	}
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgIntsRange: missing origin or bound")
	}
	origin64, ok1 := params[1].(int64)
	bound64, ok2 := params[2].(int64)
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgIntsRange: origin and bound must be int")
	}
	origin := int32(origin64)
	bound := int32(bound64)
	if origin >= bound {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "bound must be greater than origin")
	}
	span := uint64(int64(bound) - int64(origin))
	return makeIntStreamFromGenerator(-1, func() (int32, *ghelpers.GErrBlk) {
		offset, errBlk := rgBoundedUint64(obj, span, "rgIntsRange")
		if errBlk != nil {
			return 0, errBlk
		}
		return int32(int64(origin) + int64(offset)), nil
	})
}

// ints(JII)Ljava/util/stream/IntStream;
func rgIntsSizeRange(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgIntsSizeRange")
	if errBlk != nil {
		return errBlk
	}
	if errBlk := rgCheckStreamReceiver(obj, "rgIntsSizeRange"); errBlk != nil {
		return errBlk
	}
	if len(params) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgIntsSizeRange: missing arguments")
	}
	size, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("rgIntsSizeRange: streamSize must be long, observed: %T", params[1]))
	}
	if size < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "size must be non-negative")
	}
	origin64, ok1 := params[2].(int64)
	bound64, ok2 := params[3].(int64)
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgIntsSizeRange: origin and bound must be int")
	}
	origin := int32(origin64)
	bound := int32(bound64)
	if origin >= bound {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "bound must be greater than origin")
	}
	span := uint64(int64(bound) - int64(origin))
	return makeIntStreamFromGenerator(size, func() (int32, *ghelpers.GErrBlk) {
		offset, errBlk := rgBoundedUint64(obj, span, "rgIntsSizeRange")
		if errBlk != nil {
			return 0, errBlk
		}
		return int32(int64(origin) + int64(offset)), nil
	})
}

// longs()Ljava/util/stream/LongStream;
func rgLongs(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgLongs")
	if errBlk != nil {
		return errBlk
	}
	if errBlk := rgCheckStreamReceiver(obj, "rgLongs"); errBlk != nil {
		return errBlk
	}
	return makeLongStreamFromGenerator(-1, func() (int64, *ghelpers.GErrBlk) {
		u, errBlk := rgNextUint64(obj, "rgLongs")
		if errBlk != nil {
			return 0, errBlk
		}
		return int64(u), nil
	})
}

// longs(J)Ljava/util/stream/LongStream;
func rgLongsSize(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgLongsSize")
	if errBlk != nil {
		return errBlk
	}
	if errBlk := rgCheckStreamReceiver(obj, "rgLongsSize"); errBlk != nil {
		return errBlk
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgLongsSize: missing streamSize")
	}
	size, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("rgLongsSize: streamSize must be long, observed: %T", params[1]))
	}
	if size < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "size must be non-negative")
	}
	return makeLongStreamFromGenerator(size, func() (int64, *ghelpers.GErrBlk) {
		u, errBlk := rgNextUint64(obj, "rgLongsSize")
		if errBlk != nil {
			return 0, errBlk
		}
		return int64(u), nil
	})
}

// longs(JJ)Ljava/util/stream/LongStream;
func rgLongsRange(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgLongsRange")
	if errBlk != nil {
		return errBlk
	}
	if errBlk := rgCheckStreamReceiver(obj, "rgLongsRange"); errBlk != nil {
		return errBlk
	}
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgLongsRange: missing origin or bound")
	}
	origin, ok1 := params[1].(int64)
	bound, ok2 := params[2].(int64)
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgLongsRange: origin and bound must be long")
	}
	if origin >= bound {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "bound must be greater than origin")
	}
	span := uint64(bound) - uint64(origin)
	return makeLongStreamFromGenerator(-1, func() (int64, *ghelpers.GErrBlk) {
		offset, errBlk := rgBoundedUint64(obj, span, "rgLongsRange")
		if errBlk != nil {
			return 0, errBlk
		}
		return int64(uint64(origin) + offset), nil
	})
}

// longs(JJJ)Ljava/util/stream/LongStream;
func rgLongsSizeRange(params []any) any {
	obj, errBlk := rgGetReceiver(params, "rgLongsSizeRange")
	if errBlk != nil {
		return errBlk
	}
	if errBlk := rgCheckStreamReceiver(obj, "rgLongsSizeRange"); errBlk != nil {
		return errBlk
	}
	if len(params) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgLongsSizeRange: missing arguments")
	}
	size, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("rgLongsSizeRange: streamSize must be long, observed: %T", params[1]))
	}
	if size < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "size must be non-negative")
	}
	origin, ok1 := params[2].(int64)
	bound, ok2 := params[3].(int64)
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgLongsSizeRange: origin and bound must be long")
	}
	if origin >= bound {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "bound must be greater than origin")
	}
	span := uint64(bound) - uint64(origin)
	return makeLongStreamFromGenerator(size, func() (int64, *ghelpers.GErrBlk) {
		offset, errBlk := rgBoundedUint64(obj, span, "rgLongsSizeRange")
		if errBlk != nil {
			return 0, errBlk
		}
		return int64(uint64(origin) + offset), nil
	})
}
