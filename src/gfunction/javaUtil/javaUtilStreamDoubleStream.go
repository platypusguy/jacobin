/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaUtil

import (
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
	"math"
	"sort"
)

// Load_Util_Stream_DoubleStream registers java/util/stream/DoubleStream G-functions.
func Load_Util_Stream_DoubleStream() {
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.allMatch(Ljava/util/function/DoublePredicate;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: doubleStreamAllMatch}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.anyMatch(Ljava/util/function/DoublePredicate;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: doubleStreamAnyMatch}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.average()Ljava/util/OptionalDouble;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: doubleStreamAverage}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.boxed()Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: doubleStreamBoxed}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.close()V"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: baseStreamClose}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.concat(Ljava/util/stream/DoubleStream;Ljava/util/stream/DoubleStream;)Ljava/util/stream/DoubleStream;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: doubleStreamConcat}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.count()J"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: doubleStreamCount}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.distinct()Ljava/util/stream/DoubleStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: doubleStreamDistinct}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.empty()Ljava/util/stream/DoubleStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: doubleStreamEmpty}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.filter(Ljava/util/function/DoublePredicate;)Ljava/util/stream/DoubleStream;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: doubleStreamFilter}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.findAny()Ljava/util/OptionalDouble;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: doubleStreamFindFirst}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.findFirst()Ljava/util/OptionalDouble;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: doubleStreamFindFirst}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.forEach(Ljava/util/function/DoubleConsumer;)V"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: doubleStreamForEach}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.forEachOrdered(Ljava/util/function/DoubleConsumer;)V"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: doubleStreamForEach}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.isParallel()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: doubleStreamIsParallel}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.iterator()Ljava/util/Iterator;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: baseStreamIterator}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.limit(J)Ljava/util/stream/DoubleStream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: doubleStreamLimit}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.map(Ljava/util/function/DoubleUnaryOperator;)Ljava/util/stream/DoubleStream;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: doubleStreamMap}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.mapToInt(Ljava/util/function/DoubleToIntFunction;)Ljava/util/stream/IntStream;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: doubleStreamMapToInt}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.mapToLong(Ljava/util/function/DoubleToLongFunction;)Ljava/util/stream/LongStream;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: doubleStreamMapToLong}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.mapToObj(Ljava/util/function/DoubleFunction;)Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: doubleStreamMapToObj}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.max()Ljava/util/OptionalDouble;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: doubleStreamMax}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.min()Ljava/util/OptionalDouble;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: doubleStreamMin}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.noneMatch(Ljava/util/function/DoublePredicate;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: doubleStreamNoneMatch}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.of(D)Ljava/util/stream/DoubleStream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: doubleStreamOfSingle}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.of([D)Ljava/util/stream/DoubleStream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: doubleStreamOfArray}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.onClose(Ljava/lang/Runnable;)Ljava/util/stream/BaseStream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: baseStreamOnClose}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.parallel()Ljava/util/stream/BaseStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: doubleStreamParallel}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.parallel()Ljava/util/stream/DoubleStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: doubleStreamParallel}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.peek(Ljava/util/function/DoubleConsumer;)Ljava/util/stream/DoubleStream;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: doubleStreamPeek}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.reduce(DLjava/util/function/DoubleBinaryOperator;)D"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: doubleStreamReduceIdentity}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.reduce(Ljava/util/function/DoubleBinaryOperator;)Ljava/util/OptionalDouble;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: doubleStreamReduceOptional}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.sequential()Ljava/util/stream/BaseStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: doubleStreamSequential}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.sequential()Ljava/util/stream/DoubleStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: doubleStreamSequential}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.skip(J)Ljava/util/stream/DoubleStream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: doubleStreamSkip}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.sorted()Ljava/util/stream/DoubleStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: doubleStreamSorted}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.sum()D"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: doubleStreamSum}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.toArray()[D"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: doubleStreamToArray}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.unordered()Ljava/util/stream/BaseStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: doubleStreamUnordered}
	ghelpers.MethodSignatures["java/util/stream/DoubleStream.unordered()Ljava/util/stream/DoubleStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: doubleStreamUnordered}
}

type doubleStreamSource struct {
	next     func() (float64, bool, *ghelpers.GErrBlk)
	parallel bool
	closed   bool
}

func makeDoubleStreamObject(src *doubleStreamSource) *object.Object {
	cls := classNameDoubleStream
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable[fieldPrimStreamSource] = object.Field{Ftype: types.Ref, Fvalue: src}
	return obj
}

func makeDoubleStreamFromSlice(vals []float64, parallel bool) *object.Object {
	copied := make([]float64, len(vals))
	copy(copied, vals)
	idx := 0
	return makeDoubleStreamObject(&doubleStreamSource{
		parallel: parallel,
		next: func() (float64, bool, *ghelpers.GErrBlk) {
			if idx >= len(copied) {
				return 0, false, nil
			}
			v := copied[idx]
			idx++
			return v, true, nil
		},
	})
}

func makeDoubleStreamFromGenerator(limit int64, gen func() (float64, *ghelpers.GErrBlk)) *object.Object {
	remaining := limit // < 0 means unlimited
	return makeDoubleStreamObject(&doubleStreamSource{
		next: func() (float64, bool, *ghelpers.GErrBlk) {
			if remaining == 0 {
				return 0, false, nil
			}
			if remaining > 0 {
				remaining--
			}
			v, errBlk := gen()
			if errBlk != nil {
				return 0, false, errBlk
			}
			return v, true, nil
		},
	})
}

func getDoubleStreamSource(param any, methodName string) (*object.Object, *doubleStreamSource, *ghelpers.GErrBlk) {
	obj, ok := param.(*object.Object)
	if !ok || obj == nil || object.IsNull(obj) {
		return nil, nil, ghelpers.GetGErrBlk(excNames.NullPointerException, methodName+": DoubleStream receiver is null")
	}
	obj.ThMutex.RLock()
	fld, exists := obj.FieldTable[fieldPrimStreamSource]
	obj.ThMutex.RUnlock()
	if !exists {
		return nil, nil, ghelpers.GetGErrBlk(excNames.IllegalStateException, methodName+": DoubleStream is not initialized")
	}
	src, ok := fld.Fvalue.(*doubleStreamSource)
	if !ok || src == nil {
		return nil, nil, ghelpers.GetGErrBlk(excNames.IllegalStateException, methodName+": DoubleStream internal state is invalid")
	}
	return obj, src, nil
}

func doubleStreamDrain(src *doubleStreamSource) ([]float64, *ghelpers.GErrBlk) {
	var out []float64
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return nil, errBlk
		}
		if !ok {
			return out, nil
		}
		out = append(out, v)
	}
}

func doubleStreamEmpty([]any) any {
	return makeDoubleStreamFromSlice(nil, false)
}

func doubleStreamOfSingle(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "DoubleStream.of: missing value")
	}
	v, errBlk := rgExtractFloat64(params[0], "DoubleStream.of", "value")
	if errBlk != nil {
		return errBlk
	}
	return makeDoubleStreamFromSlice([]float64{v}, false)
}

func doubleStreamOfArray(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.of: values array is null")
	}
	arrObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("DoubleStream.of: expected double[], got %T", params[0]))
	}
	fld, exists := arrObj.FieldTable["value"]
	if !exists || fld.Fvalue == nil {
		return makeDoubleStreamFromSlice(nil, false)
	}
	raw, ok := fld.Fvalue.([]float64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("DoubleStream.of: expected []float64, got %T", fld.Fvalue))
	}
	return makeDoubleStreamFromSlice(raw, false)
}

func doubleStreamConcat(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.concat: null stream")
	}
	_, srcA, errA := getDoubleStreamSource(params[0], "DoubleStream.concat")
	if errA != nil {
		return errA
	}
	_, srcB, errB := getDoubleStreamSource(params[1], "DoubleStream.concat")
	if errB != nil {
		return errB
	}
	inSecond := false
	return makeDoubleStreamObject(&doubleStreamSource{
		parallel: srcA.parallel || srcB.parallel,
		next: func() (float64, bool, *ghelpers.GErrBlk) {
			if !inSecond {
				v, ok, errBlk := srcA.next()
				if errBlk != nil {
					return 0, false, errBlk
				}
				if ok {
					return v, true, nil
				}
				inSecond = true
			}
			return srcB.next()
		},
	})
}

func doubleStreamIsParallel(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.isParallel: missing receiver")
	}
	_, src, errBlk := getDoubleStreamSource(params[0], "DoubleStream.isParallel")
	if errBlk != nil {
		return errBlk
	}
	return rgfJavaBool(src.parallel)
}

func doubleStreamSequential(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.sequential: missing receiver")
	}
	obj, src, errBlk := getDoubleStreamSource(params[0], "DoubleStream.sequential")
	if errBlk != nil {
		return errBlk
	}
	src.parallel = false
	return obj
}

func doubleStreamParallel(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.parallel: missing receiver")
	}
	obj, src, errBlk := getDoubleStreamSource(params[0], "DoubleStream.parallel")
	if errBlk != nil {
		return errBlk
	}
	src.parallel = true
	return obj
}

func doubleStreamUnordered(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.unordered: missing receiver")
	}
	obj, _, errBlk := getDoubleStreamSource(params[0], "DoubleStream.unordered")
	if errBlk != nil {
		return errBlk
	}
	return obj
}

func doubleStreamLimit(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "DoubleStream.limit: missing maxSize")
	}
	_, src, errBlk := getDoubleStreamSource(params[0], "DoubleStream.limit")
	if errBlk != nil {
		return errBlk
	}
	maxSize, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "DoubleStream.limit: maxSize must be long")
	}
	if maxSize < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("%d", maxSize))
	}
	left := maxSize
	return makeDoubleStreamObject(&doubleStreamSource{
		parallel: src.parallel,
		next: func() (float64, bool, *ghelpers.GErrBlk) {
			if left <= 0 {
				return 0, false, nil
			}
			v, ok, errBlk := src.next()
			if errBlk != nil || !ok {
				return 0, false, errBlk
			}
			left--
			return v, true, nil
		},
	})
}

func doubleStreamSkip(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "DoubleStream.skip: missing n")
	}
	_, src, errBlk := getDoubleStreamSource(params[0], "DoubleStream.skip")
	if errBlk != nil {
		return errBlk
	}
	n, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "DoubleStream.skip: n must be long")
	}
	if n < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("%d", n))
	}
	toSkip := n
	return makeDoubleStreamObject(&doubleStreamSource{
		parallel: src.parallel,
		next: func() (float64, bool, *ghelpers.GErrBlk) {
			for toSkip > 0 {
				_, ok, errBlk := src.next()
				if errBlk != nil || !ok {
					toSkip = 0
					return 0, false, errBlk
				}
				toSkip--
			}
			return src.next()
		},
	})
}

func doubleStreamDistinct(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.distinct: missing receiver")
	}
	_, src, errBlk := getDoubleStreamSource(params[0], "DoubleStream.distinct")
	if errBlk != nil {
		return errBlk
	}
	seen := make(map[uint64]struct{})
	return makeDoubleStreamObject(&doubleStreamSource{
		parallel: src.parallel,
		next: func() (float64, bool, *ghelpers.GErrBlk) {
			for {
				v, ok, errBlk := src.next()
				if errBlk != nil || !ok {
					return 0, false, errBlk
				}
				key := math.Float64bits(v)
				if _, exists := seen[key]; !exists {
					seen[key] = struct{}{}
					return v, true, nil
				}
			}
		},
	})
}

func doubleStreamSorted(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.sorted: missing receiver")
	}
	_, src, errBlk := getDoubleStreamSource(params[0], "DoubleStream.sorted")
	if errBlk != nil {
		return errBlk
	}
	vals, errBlk := doubleStreamDrain(src)
	if errBlk != nil {
		return errBlk
	}
	sort.Slice(vals, func(i, j int) bool {
		a, b := vals[i], vals[j]
		if math.IsNaN(a) {
			return false
		}
		if math.IsNaN(b) {
			return true
		}
		if a == 0 && b == 0 {
			return math.Signbit(a) && !math.Signbit(b)
		}
		return a < b
	})
	return makeDoubleStreamFromSlice(vals, src.parallel)
}

func doubleStreamFilter(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.filter: null argument")
	}
	_, src, errBlk := getDoubleStreamSource(args[0], "DoubleStream.filter")
	if errBlk != nil {
		return errBlk
	}
	pred, ok := args[1].(*object.Object)
	if !ok || pred == nil || object.IsNull(pred) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.filter: predicate is null")
	}
	return makeDoubleStreamObject(&doubleStreamSource{
		parallel: src.parallel,
		next: func() (float64, bool, *ghelpers.GErrBlk) {
			for {
				v, ok, errBlk := src.next()
				if errBlk != nil || !ok {
					return 0, false, errBlk
				}
				res, invoked := invokeFunctionalInterface(fs, pred, "test", "(D)Z", v)
				if !invoked {
					return 0, false, ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "DoubleStream.filter: DoublePredicate.test not found")
				}
				if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
					return 0, false, eb
				}
				if b, ok := ghelpers.GetInt64Val(res); ok && b != types.JavaBoolFalse {
					return v, true, nil
				}
			}
		},
	})
}

func doubleStreamMap(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.map: null argument")
	}
	_, src, errBlk := getDoubleStreamSource(args[0], "DoubleStream.map")
	if errBlk != nil {
		return errBlk
	}
	mapper, ok := args[1].(*object.Object)
	if !ok || mapper == nil || object.IsNull(mapper) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.map: mapper is null")
	}
	return makeDoubleStreamObject(&doubleStreamSource{
		parallel: src.parallel,
		next: func() (float64, bool, *ghelpers.GErrBlk) {
			v, ok, errBlk := src.next()
			if errBlk != nil || !ok {
				return 0, false, errBlk
			}
			res, invoked := invokeFunctionalInterface(fs, mapper, "applyAsDouble", "(D)D", v)
			if !invoked {
				return 0, false, ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "DoubleStream.map: DoubleUnaryOperator.applyAsDouble not found")
			}
			if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
				return 0, false, eb
			}
			mv, _ := res.(float64)
			return mv, true, nil
		},
	})
}

func doubleStreamMapToInt(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.mapToInt: null argument")
	}
	_, src, errBlk := getDoubleStreamSource(args[0], "DoubleStream.mapToInt")
	if errBlk != nil {
		return errBlk
	}
	mapper, ok := args[1].(*object.Object)
	if !ok || mapper == nil || object.IsNull(mapper) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.mapToInt: mapper is null")
	}
	return makeIntStreamObject(&intStreamSource{
		parallel: src.parallel,
		next: func() (int32, bool, *ghelpers.GErrBlk) {
			v, ok, errBlk := src.next()
			if errBlk != nil || !ok {
				return 0, false, errBlk
			}
			res, invoked := invokeFunctionalInterface(fs, mapper, "applyAsInt", "(D)I", v)
			if !invoked {
				return 0, false, ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "DoubleStream.mapToInt: DoubleToIntFunction.applyAsInt not found")
			}
			if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
				return 0, false, eb
			}
			mv, _ := ghelpers.GetInt64Val(res)
			return int32(mv), true, nil
		},
	})
}

func doubleStreamMapToLong(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.mapToLong: null argument")
	}
	_, src, errBlk := getDoubleStreamSource(args[0], "DoubleStream.mapToLong")
	if errBlk != nil {
		return errBlk
	}
	mapper, ok := args[1].(*object.Object)
	if !ok || mapper == nil || object.IsNull(mapper) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.mapToLong: mapper is null")
	}
	return makeLongStreamObject(&longStreamSource{
		parallel: src.parallel,
		next: func() (int64, bool, *ghelpers.GErrBlk) {
			v, ok, errBlk := src.next()
			if errBlk != nil || !ok {
				return 0, false, errBlk
			}
			res, invoked := invokeFunctionalInterface(fs, mapper, "applyAsLong", "(D)J", v)
			if !invoked {
				return 0, false, ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "DoubleStream.mapToLong: DoubleToLongFunction.applyAsLong not found")
			}
			if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
				return 0, false, eb
			}
			mv, _ := ghelpers.GetInt64Val(res)
			return mv, true, nil
		},
	})
}

func doubleStreamMapToObj(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.mapToObj: null argument")
	}
	_, src, errBlk := getDoubleStreamSource(args[0], "DoubleStream.mapToObj")
	if errBlk != nil {
		return errBlk
	}
	mapper, ok := args[1].(*object.Object)
	if !ok || mapper == nil || object.IsNull(mapper) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.mapToObj: mapper is null")
	}
	vals, errBlk := doubleStreamDrain(src)
	if errBlk != nil {
		return errBlk
	}
	out := make([]any, len(vals))
	for i, v := range vals {
		res, invoked := invokeFunctionalInterface(fs, mapper, "apply", "(D)Ljava/lang/Object;", v)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "DoubleStream.mapToObj: DoubleFunction.apply not found")
		}
		if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
			return eb
		}
		if res == nil {
			res = object.Null
		}
		out[i] = res
	}
	return makeStreamObject(out, src.parallel)
}

func doubleStreamPeek(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.peek: null argument")
	}
	_, src, errBlk := getDoubleStreamSource(args[0], "DoubleStream.peek")
	if errBlk != nil {
		return errBlk
	}
	action, ok := args[1].(*object.Object)
	if !ok || action == nil || object.IsNull(action) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.peek: action is null")
	}
	return makeDoubleStreamObject(&doubleStreamSource{
		parallel: src.parallel,
		next: func() (float64, bool, *ghelpers.GErrBlk) {
			v, ok, errBlk := src.next()
			if errBlk != nil || !ok {
				return 0, false, errBlk
			}
			res, invoked := invokeFunctionalInterface(fs, action, "accept", "(D)V", v)
			if !invoked {
				return 0, false, ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "DoubleStream.peek: DoubleConsumer.accept not found")
			}
			if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
				return 0, false, eb
			}
			return v, true, nil
		},
	})
}

func doubleStreamBoxed(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.boxed: missing receiver")
	}
	_, src, errBlk := getDoubleStreamSource(params[0], "DoubleStream.boxed")
	if errBlk != nil {
		return errBlk
	}
	vals, errBlk := doubleStreamDrain(src)
	if errBlk != nil {
		return errBlk
	}
	boxed := make([]any, len(vals))
	for i, v := range vals {
		boxed[i] = object.MakePrimitiveObject("java/lang/Double", types.Double, v)
	}
	return makeStreamObject(boxed, src.parallel)
}

func doubleStreamToArray(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.toArray: missing receiver")
	}
	_, src, errBlk := getDoubleStreamSource(params[0], "DoubleStream.toArray")
	if errBlk != nil {
		return errBlk
	}
	vals, errBlk := doubleStreamDrain(src)
	if errBlk != nil {
		return errBlk
	}
	if vals == nil {
		vals = []float64{}
	}
	return object.MakePrimitiveObject(types.DoubleArray, types.DoubleArray, vals)
}

func doubleStreamCount(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.count: missing receiver")
	}
	_, src, errBlk := getDoubleStreamSource(params[0], "DoubleStream.count")
	if errBlk != nil {
		return errBlk
	}
	var cnt int64
	for {
		_, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return cnt
		}
		cnt++
	}
}

func doubleStreamSum(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.sum: missing receiver")
	}
	_, src, errBlk := getDoubleStreamSource(params[0], "DoubleStream.sum")
	if errBlk != nil {
		return errBlk
	}
	var sum float64
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return sum
		}
		sum += v
	}
}

func doubleStreamMin(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.min: missing receiver")
	}
	_, src, errBlk := getDoubleStreamSource(params[0], "DoubleStream.min")
	if errBlk != nil {
		return errBlk
	}
	var minVal float64
	found := false
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return makeOptionalDoubleObject(found, minVal)
		}
		if !found {
			minVal = v
			found = true
		} else {
			minVal = math.Min(minVal, v)
		}
	}
}

func doubleStreamMax(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.max: missing receiver")
	}
	_, src, errBlk := getDoubleStreamSource(params[0], "DoubleStream.max")
	if errBlk != nil {
		return errBlk
	}
	var maxVal float64
	found := false
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return makeOptionalDoubleObject(found, maxVal)
		}
		if !found {
			maxVal = v
			found = true
		} else {
			maxVal = math.Max(maxVal, v)
		}
	}
}

func doubleStreamAverage(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.average: missing receiver")
	}
	_, src, errBlk := getDoubleStreamSource(params[0], "DoubleStream.average")
	if errBlk != nil {
		return errBlk
	}
	var sum float64
	var cnt int64
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			if cnt == 0 {
				return makeOptionalDoubleObject(false, 0)
			}
			return makeOptionalDoubleObject(true, sum/float64(cnt))
		}
		sum += v
		cnt++
	}
}

func doubleStreamFindFirst(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.findFirst: missing receiver")
	}
	_, src, errBlk := getDoubleStreamSource(params[0], "DoubleStream.findFirst")
	if errBlk != nil {
		return errBlk
	}
	v, ok, errBlk := src.next()
	if errBlk != nil {
		return errBlk
	}
	return makeOptionalDoubleObject(ok, v)
}

func doubleStreamForEach(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.forEach: null argument")
	}
	_, src, errBlk := getDoubleStreamSource(args[0], "DoubleStream.forEach")
	if errBlk != nil {
		return errBlk
	}
	action, ok := args[1].(*object.Object)
	if !ok || action == nil || object.IsNull(action) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.forEach: action is null")
	}
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return nil
		}
		res, invoked := invokeFunctionalInterface(fs, action, "accept", "(D)V", v)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "DoubleStream.forEach: DoubleConsumer.accept not found")
		}
		if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
			return eb
		}
	}
}

func doubleStreamAnyMatch(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.anyMatch: null argument")
	}
	_, src, errBlk := getDoubleStreamSource(args[0], "DoubleStream.anyMatch")
	if errBlk != nil {
		return errBlk
	}
	pred, ok := args[1].(*object.Object)
	if !ok || pred == nil || object.IsNull(pred) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.anyMatch: predicate is null")
	}
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return types.JavaBoolFalse
		}
		res, invoked := invokeFunctionalInterface(fs, pred, "test", "(D)Z", v)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "DoubleStream.anyMatch: DoublePredicate.test not found")
		}
		if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
			return eb
		}
		if b, ok := ghelpers.GetInt64Val(res); ok && b != types.JavaBoolFalse {
			return types.JavaBoolTrue
		}
	}
}

func doubleStreamAllMatch(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.allMatch: null argument")
	}
	_, src, errBlk := getDoubleStreamSource(args[0], "DoubleStream.allMatch")
	if errBlk != nil {
		return errBlk
	}
	pred, ok := args[1].(*object.Object)
	if !ok || pred == nil || object.IsNull(pred) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.allMatch: predicate is null")
	}
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return types.JavaBoolTrue
		}
		res, invoked := invokeFunctionalInterface(fs, pred, "test", "(D)Z", v)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "DoubleStream.allMatch: DoublePredicate.test not found")
		}
		if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
			return eb
		}
		if b, ok := ghelpers.GetInt64Val(res); !ok || b == types.JavaBoolFalse {
			return types.JavaBoolFalse
		}
	}
}

func doubleStreamNoneMatch(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.noneMatch: null argument")
	}
	_, src, errBlk := getDoubleStreamSource(args[0], "DoubleStream.noneMatch")
	if errBlk != nil {
		return errBlk
	}
	pred, ok := args[1].(*object.Object)
	if !ok || pred == nil || object.IsNull(pred) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.noneMatch: predicate is null")
	}
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return types.JavaBoolTrue
		}
		res, invoked := invokeFunctionalInterface(fs, pred, "test", "(D)Z", v)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "DoubleStream.noneMatch: DoublePredicate.test not found")
		}
		if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
			return eb
		}
		if b, ok := ghelpers.GetInt64Val(res); ok && b != types.JavaBoolFalse {
			return types.JavaBoolFalse
		}
	}
}

func doubleStreamReduceIdentity(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.reduce: null argument")
	}
	_, src, errBlk := getDoubleStreamSource(args[0], "DoubleStream.reduce")
	if errBlk != nil {
		return errBlk
	}
	acc, errBlk := rgExtractFloat64(args[1], "DoubleStream.reduce", "identity")
	if errBlk != nil {
		return errBlk
	}
	op, ok := args[2].(*object.Object)
	if !ok || op == nil || object.IsNull(op) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.reduce: operator is null")
	}
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return acc
		}
		res, invoked := invokeFunctionalInterface(fs, op, "applyAsDouble", "(DD)D", acc, v)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "DoubleStream.reduce: DoubleBinaryOperator.applyAsDouble not found")
		}
		if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
			return eb
		}
		acc, _ = res.(float64)
	}
}

func doubleStreamReduceOptional(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.reduce: null argument")
	}
	_, src, errBlk := getDoubleStreamSource(args[0], "DoubleStream.reduce")
	if errBlk != nil {
		return errBlk
	}
	op, ok := args[1].(*object.Object)
	if !ok || op == nil || object.IsNull(op) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DoubleStream.reduce: operator is null")
	}
	var acc float64
	found := false
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return makeOptionalDoubleObject(found, acc)
		}
		if !found {
			acc = v
			found = true
			continue
		}
		res, invoked := invokeFunctionalInterface(fs, op, "applyAsDouble", "(DD)D", acc, v)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "DoubleStream.reduce: DoubleBinaryOperator.applyAsDouble not found")
		}
		if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
			return eb
		}
		acc, _ = res.(float64)
	}
}
