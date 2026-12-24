/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaUtil

import (
	"fmt"
	"hash/fnv"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
	"jacobin/src/util"
	"math"
	"math/big"
	"math/rand"
	"strings"
	"sync/atomic"
	"time"
)

// Load_Util_Random_RandomGeneratorFactory registers java/util/random/RandomGeneratorFactory methods.
func Load_Util_Random_RandomGeneratorFactory() {
	ghelpers.MethodSignatures["java/util/random/RandomGeneratorFactory.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGeneratorFactory.all()Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgfAll,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGeneratorFactory.create()Ljava/util/random/RandomGenerator;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgfCreate,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGeneratorFactory.create(J)Ljava/util/random/RandomGenerator;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  rgfCreateLong,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGeneratorFactory.create([B)Ljava/util/random/RandomGenerator;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  rgfCreateBytes,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGeneratorFactory.equidistribution()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgfEquidistribution,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGeneratorFactory.factoryOf(Ljava/lang/String;Ljava/lang/Class;)Ljava/util/random/RandomGeneratorFactory;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  rgfFactoryOfWithCategory,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGeneratorFactory.getDefault()Ljava/util/random/RandomGeneratorFactory;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgfGetDefault,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGeneratorFactory.group()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgfGroup,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGeneratorFactory.isArbitrarilyJumpable()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgfIsArbitrarilyJumpable,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGeneratorFactory.isDeprecated()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgfIsDeprecated,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGeneratorFactory.isHardware()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgfIsHardware,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGeneratorFactory.isJumpable()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgfIsJumpable,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGeneratorFactory.isLeapable()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgfIsLeapable,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGeneratorFactory.isSplittable()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgfIsSplittable,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGeneratorFactory.isStatistical()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgfIsStatistical,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGeneratorFactory.isStochastic()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgfIsStochastic,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGeneratorFactory.isStreamable()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgfIsStreamable,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGeneratorFactory.name()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgfName,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGeneratorFactory.of(Ljava/lang/String;)Ljava/util/random/RandomGeneratorFactory;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  rgfOf,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGeneratorFactory.of(Ljava/lang/String;Ljava/lang/Class;)Ljava/util/random/RandomGenerator;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  rgfOfWithCategory,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGeneratorFactory.period()Ljava/math/BigInteger;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgfPeriod,
		}

	ghelpers.MethodSignatures["java/util/random/RandomGeneratorFactory.stateBits()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  rgfStateBits,
		}
}

const (
	classNameRandomGeneratorFactory = "java/util/random/RandomGeneratorFactory"
	defaultRandomGeneratorName      = "L32X64MixRandom"
)

// randomGeneratorSpec describes the JDK properties of a RandomGenerator algorithm.
type randomGeneratorSpec struct {
	name                  string
	group                 string
	i                     int
	j                     int
	k                     int
	equidistribution      int32
	isStochastic          bool
	isHardware            bool
	isArbitrarilyJumpable bool
	isJumpable            bool
	isLeapable            bool
	isSplittable          bool
	isStreamable          bool
	isDeprecated          bool
}

var randomGeneratorSpecs = []*randomGeneratorSpec{
	{
		name:             "L32X64MixRandom",
		group:            "LXM",
		i:                64,
		j:                1,
		k:                32,
		equidistribution: 1,
		isSplittable:     true,
		isStreamable:     true,
	},
	{
		name:             "L64X128MixRandom",
		group:            "LXM",
		i:                128,
		j:                1,
		k:                64,
		equidistribution: 2,
		isSplittable:     true,
		isStreamable:     true,
	},
	{
		name:             "L64X128StarStarRandom",
		group:            "LXM",
		i:                128,
		j:                1,
		k:                64,
		equidistribution: 2,
		isSplittable:     true,
		isStreamable:     true,
	},
	{
		name:             "L64X256MixRandom",
		group:            "LXM",
		i:                256,
		j:                1,
		k:                64,
		equidistribution: 4,
		isSplittable:     true,
		isStreamable:     true,
	},
	{
		name:             "L64X1024MixRandom",
		group:            "LXM",
		i:                1024,
		j:                1,
		k:                64,
		equidistribution: 16,
		isSplittable:     true,
		isStreamable:     true,
	},
	{
		name:             "L128X128MixRandom",
		group:            "LXM",
		i:                128,
		j:                1,
		k:                128,
		equidistribution: 1,
		isSplittable:     true,
		isStreamable:     true,
	},
	{
		name:             "L128X256MixRandom",
		group:            "LXM",
		i:                256,
		j:                1,
		k:                128,
		equidistribution: 1,
		isSplittable:     true,
		isStreamable:     true,
	},
	{
		name:             "L128X1024MixRandom",
		group:            "LXM",
		i:                1024,
		j:                1,
		k:                128,
		equidistribution: 1,
		isSplittable:     true,
		isStreamable:     true,
	},
	{
		name:             "Xoshiro256PlusPlus",
		group:            "Xoshiro",
		i:                256,
		j:                1,
		k:                0,
		equidistribution: 3,
		isJumpable:       true,
		isLeapable:       true,
		isStreamable:     true,
	},
	{
		name:             "Xoroshiro128PlusPlus",
		group:            "Xoroshiro",
		i:                128,
		j:                1,
		k:                0,
		equidistribution: 1,
		isJumpable:       true,
		isLeapable:       true,
		isStreamable:     true,
	},
	{
		name:             "Random",
		group:            "Legacy",
		i:                0,
		j:                0,
		k:                48,
		equidistribution: 0,
	},
	{
		name:             "SplittableRandom",
		group:            "Legacy",
		i:                0,
		j:                0,
		k:                64,
		equidistribution: 1,
		isSplittable:     true,
		isStreamable:     true,
	},
	{
		name:             "SecureRandom",
		group:            "Legacy",
		i:                0,
		j:                0,
		k:                0,
		equidistribution: math.MaxInt32,
		isStochastic:     true,
	},
}

var randomGeneratorSpecMap map[string]*randomGeneratorSpec
var rgfSeedUniquifier int64 = 8682522807148012

func init() {
	randomGeneratorSpecMap = make(map[string]*randomGeneratorSpec, len(randomGeneratorSpecs))
	for _, spec := range randomGeneratorSpecs {
		randomGeneratorSpecMap[spec.name] = spec
	}
}

func makeRandomGeneratorFactoryObject(spec *randomGeneratorSpec) *object.Object {
	cls := classNameRandomGeneratorFactory
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable["value"] = object.Field{
		Ftype:  types.Struct,
		Fvalue: spec,
	}
	return obj
}

func getRandomGeneratorFactorySpec(params []any, methodName string) (*randomGeneratorSpec, *ghelpers.GErrBlk) {
	if len(params) < 1 {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, methodName+": missing receiver")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, fmt.Sprintf("%s: invalid or null receiver: %T", methodName, params[0]))
	}
	fld, ok := self.FieldTable["value"]
	if !ok {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalStateException, methodName+": RandomGeneratorFactory object is not initialized")
	}
	spec, ok := fld.Fvalue.(*randomGeneratorSpec)
	if !ok || spec == nil {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalStateException, methodName+": RandomGeneratorFactory internal state is invalid")
	}
	return spec, nil
}

func rgfJavaBool(b bool) int64 {
	if b {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func lookupRandomGeneratorSpec(nameParam any, methodName string) (*randomGeneratorSpec, *ghelpers.GErrBlk) {
	if nameParam == nil {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, methodName+": algorithm name must not be null")
	}
	nameObj, ok := nameParam.(*object.Object)
	if !ok {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("%s: algorithm name must be a String, observed: %T", methodName, nameParam))
	}
	if object.IsNull(nameObj) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, methodName+": algorithm name must not be null")
	}
	if !object.IsStringObject(nameObj) {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, methodName+": algorithm name must be a String")
	}

	name := object.GoStringFromStringObject(nameObj)
	spec, exists := randomGeneratorSpecMap[name]
	if !exists {
		errMsg := fmt.Sprintf("No implementation of the random number generator algorithm \"%s\" is available", name)
		return nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	return spec, nil
}

func extractCategoryName(catParam any, methodName string) (string, *ghelpers.GErrBlk) {
	if catParam == nil {
		return "", ghelpers.GetGErrBlk(excNames.NullPointerException, methodName+": category must not be null")
	}
	catObj, ok := catParam.(*object.Object)
	if !ok {
		return "", ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("%s: category must be a Class, observed: %T", methodName, catParam))
	}
	if object.IsNull(catObj) {
		return "", ghelpers.GetGErrBlk(excNames.NullPointerException, methodName+": category must not be null")
	}
	nameFld, ok := catObj.FieldTable["name"]
	if !ok {
		return "", ghelpers.GetGErrBlk(excNames.IllegalArgumentException, methodName+": category Class missing name field")
	}
	nameObj, ok := nameFld.Fvalue.(*object.Object)
	if !ok || object.IsNull(nameObj) || !object.IsStringObject(nameObj) {
		return "", ghelpers.GetGErrBlk(excNames.IllegalArgumentException, methodName+": invalid category Class name")
	}
	raw := object.GoStringFromStringObject(nameObj)
	return util.ConvertInternalClassNameToUserFormat(raw), nil
}

func specMatchesCategory(spec *randomGeneratorSpec, category string) bool {
	switch category {
	case "java.lang.Object", "java.util.random.RandomGenerator":
		return true
	case "java.util.random.RandomGenerator$StreamableGenerator":
		return spec.isStreamable
	case "java.util.random.RandomGenerator$SplittableGenerator":
		return spec.isSplittable
	case "java.util.random.RandomGenerator$JumpableGenerator":
		return spec.isJumpable
	case "java.util.random.RandomGenerator$LeapableGenerator":
		return spec.isLeapable
	case "java.util.random.RandomGenerator$ArbitrarilyJumpableGenerator":
		return spec.isArbitrarilyJumpable
	case "java.util.Random":
		return spec.name == "Random" || spec.name == "SecureRandom"
	case "java.security.SecureRandom":
		return spec.name == "SecureRandom"
	case "java.util.SplittableRandom":
		return spec.name == "SplittableRandom"
	default:
		if strings.HasPrefix(category, "jdk.random.") {
			return strings.TrimPrefix(category, "jdk.random.") == spec.name
		}
		return false
	}
}

func lookupRandomGeneratorSpecWithCategory(params []any, methodName string) (*randomGeneratorSpec, *ghelpers.GErrBlk) {
	if len(params) < 1 {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, methodName+": missing algorithm name")
	}
	spec, errBlk := lookupRandomGeneratorSpec(params[0], methodName)
	if errBlk != nil {
		return nil, errBlk
	}
	if len(params) < 2 {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, methodName+": missing category")
	}
	category, errBlk := extractCategoryName(params[1], methodName)
	if errBlk != nil {
		return nil, errBlk
	}
	if !specMatchesCategory(spec, category) {
		errMsg := fmt.Sprintf("The random number generator algorithm \"%s\" is not implemented with the interface %s", spec.name, category)
		return nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	return spec, nil
}

func rgfNextUniqueSeed() int64 {
	u := atomic.AddInt64(&rgfSeedUniquifier, 0x106689d45497fdb5)
	return u ^ time.Now().UnixNano()
}

func rgfSeedFromBytes(seedBytes []byte) int64 {
	h := fnv.New64a()
	_, _ = h.Write(seedBytes)
	return int64(h.Sum64())
}

func createGeneratorForSpec(spec *randomGeneratorSpec, hasLongSeed bool, longSeed int64, seedBytes []byte) *object.Object {
	if spec.name == "SecureRandom" {
		cls := "java/security/SecureRandom"
		obj := object.MakeEmptyObjectWithClassName(&cls)
		var seed int64
		if seedBytes != nil {
			seed = rgfSeedFromBytes(seedBytes)
		} else {
			seed = rgfNextUniqueSeed()
		}
		obj.FieldTable["seed"] = object.Field{
			Ftype:  types.Int,
			Fvalue: seed,
		}
		return obj
	}

	cls := "java/util/Random"
	obj := object.MakeEmptyObjectWithClassName(&cls)
	var seed int64
	switch {
	case hasLongSeed:
		seed = longSeed
	case seedBytes != nil:
		seed = rgfSeedFromBytes(seedBytes)
	default:
		seed = rgfNextUniqueSeed()
	}
	randStruct := Random{
		rand:                 rand.New(rand.NewSource(seed)),
		nextNextGaussian:     0.0,
		haveNextNextGaussian: false,
	}
	UpdateRandomObjectFromStruct(obj, randStruct)
	return obj
}

// "java/util/random/RandomGeneratorFactory.of(Ljava/lang/String;)Ljava/util/random/RandomGeneratorFactory;"
func rgfOf(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "rgfOf: missing algorithm name")
	}
	spec, errBlk := lookupRandomGeneratorSpec(params[0], "rgfOf")
	if errBlk != nil {
		return errBlk
	}
	return makeRandomGeneratorFactoryObject(spec)
}

// "java/util/random/RandomGeneratorFactory.of(Ljava/lang/String;Ljava/lang/Class;)Ljava/util/random/RandomGenerator;"
func rgfOfWithCategory(params []any) any {
	spec, errBlk := lookupRandomGeneratorSpecWithCategory(params, "rgfOfWithCategory")
	if errBlk != nil {
		return errBlk
	}
	return createGeneratorForSpec(spec, false, 0, nil)
}

// "java/util/random/RandomGeneratorFactory.factoryOf(Ljava/lang/String;Ljava/lang/Class;)Ljava/util/random/RandomGeneratorFactory;"
func rgfFactoryOfWithCategory(params []any) any {
	spec, errBlk := lookupRandomGeneratorSpecWithCategory(params, "rgfFactoryOfWithCategory")
	if errBlk != nil {
		return errBlk
	}
	return makeRandomGeneratorFactoryObject(spec)
}

// "java/util/random/RandomGeneratorFactory.getDefault()Ljava/util/random/RandomGeneratorFactory;"
func rgfGetDefault([]any) any {
	return makeRandomGeneratorFactoryObject(randomGeneratorSpecMap[defaultRandomGeneratorName])
}

// "java/util/random/RandomGeneratorFactory.all()Ljava/util/stream/Stream;"
func rgfAll([]any) any {
	elems := make([]any, len(randomGeneratorSpecs))
	for i, spec := range randomGeneratorSpecs {
		elems[i] = makeRandomGeneratorFactoryObject(spec)
	}
	return makeStreamObject(elems, false)
}

// "java/util/random/RandomGeneratorFactory.name()Ljava/lang/String;"
func rgfName(params []any) any {
	spec, errBlk := getRandomGeneratorFactorySpec(params, "rgfName")
	if errBlk != nil {
		return errBlk
	}
	return object.StringObjectFromGoString(spec.name)
}

// "java/util/random/RandomGeneratorFactory.group()Ljava/lang/String;"
func rgfGroup(params []any) any {
	spec, errBlk := getRandomGeneratorFactorySpec(params, "rgfGroup")
	if errBlk != nil {
		return errBlk
	}
	return object.StringObjectFromGoString(spec.group)
}

// "java/util/random/RandomGeneratorFactory.stateBits()I"
func rgfStateBits(params []any) any {
	spec, errBlk := getRandomGeneratorFactorySpec(params, "rgfStateBits")
	if errBlk != nil {
		return errBlk
	}
	if spec.i == 0 && spec.k == 0 {
		return int64(math.MaxInt32)
	}
	return int64(int32(spec.i + spec.k))
}

// "java/util/random/RandomGeneratorFactory.equidistribution()I"
func rgfEquidistribution(params []any) any {
	spec, errBlk := getRandomGeneratorFactorySpec(params, "rgfEquidistribution")
	if errBlk != nil {
		return errBlk
	}
	return int64(spec.equidistribution)
}

// "java/util/random/RandomGeneratorFactory.period()Ljava/math/BigInteger;"
func rgfPeriod(params []any) any {
	spec, errBlk := getRandomGeneratorFactorySpec(params, "rgfPeriod")
	if errBlk != nil {
		return errBlk
	}
	var periodVal *big.Int
	if spec.i == 0 && spec.j == 0 && spec.k == 0 {
		periodVal = big.NewInt(0)
	} else {
		// ((1 << i) - j) << k
		periodVal = new(big.Int).Lsh(big.NewInt(1), uint(spec.i))
		periodVal.Sub(periodVal, big.NewInt(int64(spec.j)))
		periodVal.Lsh(periodVal, uint(spec.k))
	}
	biObj := object.MakeEmptyObjectWithClassName(&types.ClassNameBigInteger)
	biObj.FieldTable["value"] = object.Field{
		Ftype:  types.Ref,
		Fvalue: periodVal,
	}
	biObj.FieldTable["signum"] = object.Field{
		Ftype:  types.Int,
		Fvalue: int64(periodVal.Sign()),
	}
	return biObj
}

// "java/util/random/RandomGeneratorFactory.isStatistical()Z"
func rgfIsStatistical(params []any) any {
	spec, errBlk := getRandomGeneratorFactorySpec(params, "rgfIsStatistical")
	if errBlk != nil {
		return errBlk
	}
	return rgfJavaBool(!spec.isStochastic)
}

// "java/util/random/RandomGeneratorFactory.isStochastic()Z"
func rgfIsStochastic(params []any) any {
	spec, errBlk := getRandomGeneratorFactorySpec(params, "rgfIsStochastic")
	if errBlk != nil {
		return errBlk
	}
	return rgfJavaBool(spec.isStochastic)
}

// "java/util/random/RandomGeneratorFactory.isHardware()Z"
func rgfIsHardware(params []any) any {
	spec, errBlk := getRandomGeneratorFactorySpec(params, "rgfIsHardware")
	if errBlk != nil {
		return errBlk
	}
	return rgfJavaBool(spec.isHardware)
}

// "java/util/random/RandomGeneratorFactory.isArbitrarilyJumpable()Z"
func rgfIsArbitrarilyJumpable(params []any) any {
	spec, errBlk := getRandomGeneratorFactorySpec(params, "rgfIsArbitrarilyJumpable")
	if errBlk != nil {
		return errBlk
	}
	return rgfJavaBool(spec.isArbitrarilyJumpable)
}

// "java/util/random/RandomGeneratorFactory.isJumpable()Z"
func rgfIsJumpable(params []any) any {
	spec, errBlk := getRandomGeneratorFactorySpec(params, "rgfIsJumpable")
	if errBlk != nil {
		return errBlk
	}
	return rgfJavaBool(spec.isJumpable)
}

// "java/util/random/RandomGeneratorFactory.isLeapable()Z"
func rgfIsLeapable(params []any) any {
	spec, errBlk := getRandomGeneratorFactorySpec(params, "rgfIsLeapable")
	if errBlk != nil {
		return errBlk
	}
	return rgfJavaBool(spec.isLeapable)
}

// "java/util/random/RandomGeneratorFactory.isSplittable()Z"
func rgfIsSplittable(params []any) any {
	spec, errBlk := getRandomGeneratorFactorySpec(params, "rgfIsSplittable")
	if errBlk != nil {
		return errBlk
	}
	return rgfJavaBool(spec.isSplittable)
}

// "java/util/random/RandomGeneratorFactory.isStreamable()Z"
func rgfIsStreamable(params []any) any {
	spec, errBlk := getRandomGeneratorFactorySpec(params, "rgfIsStreamable")
	if errBlk != nil {
		return errBlk
	}
	return rgfJavaBool(spec.isStreamable)
}

// "java/util/random/RandomGeneratorFactory.isDeprecated()Z"
func rgfIsDeprecated(params []any) any {
	spec, errBlk := getRandomGeneratorFactorySpec(params, "rgfIsDeprecated")
	if errBlk != nil {
		return errBlk
	}
	return rgfJavaBool(spec.isDeprecated)
}

// "java/util/random/RandomGeneratorFactory.create()Ljava/util/random/RandomGenerator;"
func rgfCreate(params []any) any {
	spec, errBlk := getRandomGeneratorFactorySpec(params, "rgfCreate")
	if errBlk != nil {
		return errBlk
	}
	return createGeneratorForSpec(spec, false, 0, nil)
}

// "java/util/random/RandomGeneratorFactory.create(J)Ljava/util/random/RandomGenerator;"
func rgfCreateLong(params []any) any {
	spec, errBlk := getRandomGeneratorFactorySpec(params, "rgfCreateLong")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgfCreateLong: missing seed parameter")
	}
	seed, ok := params[1].(int64)
	if !ok {
		errMsg := fmt.Sprintf("rgfCreateLong: seed must be a long, observed: %T", params[1])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	return createGeneratorForSpec(spec, true, seed, nil)
}

// "java/util/random/RandomGeneratorFactory.create([B)Ljava/util/random/RandomGenerator;"
func rgfCreateBytes(params []any) any {
	spec, errBlk := getRandomGeneratorFactorySpec(params, "rgfCreateBytes")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "seed must not be null")
	}
	seedObj, ok := params[1].(*object.Object)
	if !ok {
		errMsg := fmt.Sprintf("rgfCreateBytes: seed must be a byte array, observed: %T", params[1])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	if object.IsNull(seedObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "seed must not be null")
	}
	fld, ok := seedObj.FieldTable["value"]
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "rgfCreateBytes: seed byte array missing value field")
	}
	var seedBytes []byte
	switch v := fld.Fvalue.(type) {
	case []types.JavaByte:
		seedBytes = object.GoByteArrayFromJavaByteArray(v)
	case []byte:
		seedBytes = v
	default:
		errMsg := fmt.Sprintf("rgfCreateBytes: seed must be a byte array, observed value type: %T", fld.Fvalue)
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	return createGeneratorForSpec(spec, false, 0, seedBytes)
}
