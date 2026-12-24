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
	"sort"
)

// Load_Util_Stream_IntStream registers java/util/stream/IntStream G-functions.
func Load_Util_Stream_IntStream() {
	ghelpers.MethodSignatures["java/util/stream/IntStream.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}
	ghelpers.MethodSignatures["java/util/stream/IntStream.allMatch(Ljava/util/function/IntPredicate;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: intStreamAllMatch}
	ghelpers.MethodSignatures["java/util/stream/IntStream.anyMatch(Ljava/util/function/IntPredicate;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: intStreamAnyMatch}
	ghelpers.MethodSignatures["java/util/stream/IntStream.asDoubleStream()Ljava/util/stream/DoubleStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: intStreamAsDoubleStream}
	ghelpers.MethodSignatures["java/util/stream/IntStream.asLongStream()Ljava/util/stream/LongStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: intStreamAsLongStream}
	ghelpers.MethodSignatures["java/util/stream/IntStream.average()Ljava/util/OptionalDouble;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: intStreamAverage}
	ghelpers.MethodSignatures["java/util/stream/IntStream.boxed()Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: intStreamBoxed}
	ghelpers.MethodSignatures["java/util/stream/IntStream.close()V"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: baseStreamClose}
	ghelpers.MethodSignatures["java/util/stream/IntStream.concat(Ljava/util/stream/IntStream;Ljava/util/stream/IntStream;)Ljava/util/stream/IntStream;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: intStreamConcat}
	ghelpers.MethodSignatures["java/util/stream/IntStream.count()J"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: intStreamCount}
	ghelpers.MethodSignatures["java/util/stream/IntStream.distinct()Ljava/util/stream/IntStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: intStreamDistinct}
	ghelpers.MethodSignatures["java/util/stream/IntStream.empty()Ljava/util/stream/IntStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: intStreamEmpty}
	ghelpers.MethodSignatures["java/util/stream/IntStream.filter(Ljava/util/function/IntPredicate;)Ljava/util/stream/IntStream;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: intStreamFilter}
	ghelpers.MethodSignatures["java/util/stream/IntStream.findAny()Ljava/util/OptionalInt;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: intStreamFindFirst}
	ghelpers.MethodSignatures["java/util/stream/IntStream.findFirst()Ljava/util/OptionalInt;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: intStreamFindFirst}
	ghelpers.MethodSignatures["java/util/stream/IntStream.forEach(Ljava/util/function/IntConsumer;)V"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: intStreamForEach}
	ghelpers.MethodSignatures["java/util/stream/IntStream.forEachOrdered(Ljava/util/function/IntConsumer;)V"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: intStreamForEach}
	ghelpers.MethodSignatures["java/util/stream/IntStream.isParallel()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: intStreamIsParallel}
	ghelpers.MethodSignatures["java/util/stream/IntStream.iterator()Ljava/util/Iterator;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: baseStreamIterator}
	ghelpers.MethodSignatures["java/util/stream/IntStream.limit(J)Ljava/util/stream/IntStream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: intStreamLimit}
	ghelpers.MethodSignatures["java/util/stream/IntStream.map(Ljava/util/function/IntUnaryOperator;)Ljava/util/stream/IntStream;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: intStreamMap}
	ghelpers.MethodSignatures["java/util/stream/IntStream.mapToDouble(Ljava/util/function/IntToDoubleFunction;)Ljava/util/stream/DoubleStream;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: intStreamMapToDouble}
	ghelpers.MethodSignatures["java/util/stream/IntStream.mapToLong(Ljava/util/function/IntToLongFunction;)Ljava/util/stream/LongStream;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: intStreamMapToLong}
	ghelpers.MethodSignatures["java/util/stream/IntStream.mapToObj(Ljava/util/function/IntFunction;)Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: intStreamMapToObj}
	ghelpers.MethodSignatures["java/util/stream/IntStream.max()Ljava/util/OptionalInt;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: intStreamMax}
	ghelpers.MethodSignatures["java/util/stream/IntStream.min()Ljava/util/OptionalInt;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: intStreamMin}
	ghelpers.MethodSignatures["java/util/stream/IntStream.noneMatch(Ljava/util/function/IntPredicate;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: intStreamNoneMatch}
	ghelpers.MethodSignatures["java/util/stream/IntStream.of(I)Ljava/util/stream/IntStream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: intStreamOfSingle}
	ghelpers.MethodSignatures["java/util/stream/IntStream.of([I)Ljava/util/stream/IntStream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: intStreamOfArray}
	ghelpers.MethodSignatures["java/util/stream/IntStream.onClose(Ljava/lang/Runnable;)Ljava/util/stream/BaseStream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: baseStreamOnClose}
	ghelpers.MethodSignatures["java/util/stream/IntStream.parallel()Ljava/util/stream/BaseStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: intStreamParallel}
	ghelpers.MethodSignatures["java/util/stream/IntStream.parallel()Ljava/util/stream/IntStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: intStreamParallel}
	ghelpers.MethodSignatures["java/util/stream/IntStream.peek(Ljava/util/function/IntConsumer;)Ljava/util/stream/IntStream;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: intStreamPeek}
	ghelpers.MethodSignatures["java/util/stream/IntStream.range(II)Ljava/util/stream/IntStream;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: intStreamRange}
	ghelpers.MethodSignatures["java/util/stream/IntStream.rangeClosed(II)Ljava/util/stream/IntStream;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: intStreamRangeClosed}
	ghelpers.MethodSignatures["java/util/stream/IntStream.reduce(ILjava/util/function/IntBinaryOperator;)I"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: intStreamReduceIdentity}
	ghelpers.MethodSignatures["java/util/stream/IntStream.reduce(Ljava/util/function/IntBinaryOperator;)Ljava/util/OptionalInt;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: intStreamReduceOptional}
	ghelpers.MethodSignatures["java/util/stream/IntStream.sequential()Ljava/util/stream/BaseStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: intStreamSequential}
	ghelpers.MethodSignatures["java/util/stream/IntStream.sequential()Ljava/util/stream/IntStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: intStreamSequential}
	ghelpers.MethodSignatures["java/util/stream/IntStream.skip(J)Ljava/util/stream/IntStream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: intStreamSkip}
	ghelpers.MethodSignatures["java/util/stream/IntStream.sorted()Ljava/util/stream/IntStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: intStreamSorted}
	ghelpers.MethodSignatures["java/util/stream/IntStream.sum()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: intStreamSum}
	ghelpers.MethodSignatures["java/util/stream/IntStream.toArray()[I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: intStreamToArray}
	ghelpers.MethodSignatures["java/util/stream/IntStream.unordered()Ljava/util/stream/BaseStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: intStreamUnordered}
	ghelpers.MethodSignatures["java/util/stream/IntStream.unordered()Ljava/util/stream/IntStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: intStreamUnordered}
}

type intStreamSource struct {
	next     func() (int32, bool, *ghelpers.GErrBlk)
	parallel bool
	closed   bool
}

func makeIntStreamObject(src *intStreamSource) *object.Object {
	cls := classNameIntStream
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable[fieldPrimStreamSource] = object.Field{Ftype: types.Ref, Fvalue: src}
	return obj
}

func makeIntStreamFromSlice(vals []int32, parallel bool) *object.Object {
	copied := make([]int32, len(vals))
	copy(copied, vals)
	idx := 0
	return makeIntStreamObject(&intStreamSource{
		parallel: parallel,
		next: func() (int32, bool, *ghelpers.GErrBlk) {
			if idx >= len(copied) {
				return 0, false, nil
			}
			v := copied[idx]
			idx++
			return v, true, nil
		},
	})
}

func makeIntStreamFromGenerator(limit int64, gen func() (int32, *ghelpers.GErrBlk)) *object.Object {
	remaining := limit // < 0 means unlimited
	return makeIntStreamObject(&intStreamSource{
		next: func() (int32, bool, *ghelpers.GErrBlk) {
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

func getIntStreamSource(param any, methodName string) (*object.Object, *intStreamSource, *ghelpers.GErrBlk) {
	obj, ok := param.(*object.Object)
	if !ok || obj == nil || object.IsNull(obj) {
		return nil, nil, ghelpers.GetGErrBlk(excNames.NullPointerException, methodName+": IntStream receiver is null")
	}
	obj.ThMutex.RLock()
	fld, exists := obj.FieldTable[fieldPrimStreamSource]
	obj.ThMutex.RUnlock()
	if !exists {
		return nil, nil, ghelpers.GetGErrBlk(excNames.IllegalStateException, methodName+": IntStream is not initialized")
	}
	src, ok := fld.Fvalue.(*intStreamSource)
	if !ok || src == nil {
		return nil, nil, ghelpers.GetGErrBlk(excNames.IllegalStateException, methodName+": IntStream internal state is invalid")
	}
	return obj, src, nil
}

func intStreamDrain(src *intStreamSource) ([]int32, *ghelpers.GErrBlk) {
	var out []int32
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

func intStreamEmpty([]any) any {
	return makeIntStreamFromSlice(nil, false)
}

func intStreamOfSingle(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "IntStream.of: missing value")
	}
	v, ok := params[0].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("IntStream.of: expected int, got %T", params[0]))
	}
	return makeIntStreamFromSlice([]int32{int32(v)}, false)
}

func intStreamOfArray(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.of: values array is null")
	}
	arrObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("IntStream.of: expected int[], got %T", params[0]))
	}
	fld, exists := arrObj.FieldTable["value"]
	if !exists || fld.Fvalue == nil {
		return makeIntStreamFromSlice(nil, false)
	}
	raw, ok := fld.Fvalue.([]int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("IntStream.of: expected []int64, got %T", fld.Fvalue))
	}
	vals := make([]int32, len(raw))
	for i, v := range raw {
		vals[i] = int32(v)
	}
	return makeIntStreamFromSlice(vals, false)
}

func intStreamRange(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "IntStream.range: missing arguments")
	}
	start, ok1 := params[0].(int64)
	end, ok2 := params[1].(int64)
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "IntStream.range: arguments must be int")
	}
	cur := int64(int32(start))
	limit := int64(int32(end))
	return makeIntStreamObject(&intStreamSource{
		next: func() (int32, bool, *ghelpers.GErrBlk) {
			if cur >= limit {
				return 0, false, nil
			}
			v := int32(cur)
			cur++
			return v, true, nil
		},
	})
}

func intStreamRangeClosed(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "IntStream.rangeClosed: missing arguments")
	}
	start, ok1 := params[0].(int64)
	end, ok2 := params[1].(int64)
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "IntStream.rangeClosed: arguments must be int")
	}
	cur := int64(int32(start))
	limit := int64(int32(end))
	return makeIntStreamObject(&intStreamSource{
		next: func() (int32, bool, *ghelpers.GErrBlk) {
			if cur > limit {
				return 0, false, nil
			}
			v := int32(cur)
			cur++
			return v, true, nil
		},
	})
}

func intStreamConcat(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.concat: null stream")
	}
	_, srcA, errA := getIntStreamSource(params[0], "IntStream.concat")
	if errA != nil {
		return errA
	}
	_, srcB, errB := getIntStreamSource(params[1], "IntStream.concat")
	if errB != nil {
		return errB
	}
	inSecond := false
	return makeIntStreamObject(&intStreamSource{
		parallel: srcA.parallel || srcB.parallel,
		next: func() (int32, bool, *ghelpers.GErrBlk) {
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

func intStreamIsParallel(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.isParallel: missing receiver")
	}
	_, src, errBlk := getIntStreamSource(params[0], "IntStream.isParallel")
	if errBlk != nil {
		return errBlk
	}
	return rgfJavaBool(src.parallel)
}

func intStreamSequential(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.sequential: missing receiver")
	}
	obj, src, errBlk := getIntStreamSource(params[0], "IntStream.sequential")
	if errBlk != nil {
		return errBlk
	}
	src.parallel = false
	return obj
}

func intStreamParallel(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.parallel: missing receiver")
	}
	obj, src, errBlk := getIntStreamSource(params[0], "IntStream.parallel")
	if errBlk != nil {
		return errBlk
	}
	src.parallel = true
	return obj
}

func intStreamUnordered(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.unordered: missing receiver")
	}
	obj, _, errBlk := getIntStreamSource(params[0], "IntStream.unordered")
	if errBlk != nil {
		return errBlk
	}
	return obj
}

func intStreamLimit(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "IntStream.limit: missing maxSize")
	}
	_, src, errBlk := getIntStreamSource(params[0], "IntStream.limit")
	if errBlk != nil {
		return errBlk
	}
	maxSize, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "IntStream.limit: maxSize must be long")
	}
	if maxSize < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("%d", maxSize))
	}
	left := maxSize
	return makeIntStreamObject(&intStreamSource{
		parallel: src.parallel,
		next: func() (int32, bool, *ghelpers.GErrBlk) {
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

func intStreamSkip(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "IntStream.skip: missing n")
	}
	_, src, errBlk := getIntStreamSource(params[0], "IntStream.skip")
	if errBlk != nil {
		return errBlk
	}
	n, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "IntStream.skip: n must be long")
	}
	if n < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("%d", n))
	}
	toSkip := n
	return makeIntStreamObject(&intStreamSource{
		parallel: src.parallel,
		next: func() (int32, bool, *ghelpers.GErrBlk) {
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

func intStreamDistinct(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.distinct: missing receiver")
	}
	_, src, errBlk := getIntStreamSource(params[0], "IntStream.distinct")
	if errBlk != nil {
		return errBlk
	}
	seen := make(map[int32]struct{})
	return makeIntStreamObject(&intStreamSource{
		parallel: src.parallel,
		next: func() (int32, bool, *ghelpers.GErrBlk) {
			for {
				v, ok, errBlk := src.next()
				if errBlk != nil || !ok {
					return 0, false, errBlk
				}
				if _, exists := seen[v]; !exists {
					seen[v] = struct{}{}
					return v, true, nil
				}
			}
		},
	})
}

func intStreamSorted(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.sorted: missing receiver")
	}
	_, src, errBlk := getIntStreamSource(params[0], "IntStream.sorted")
	if errBlk != nil {
		return errBlk
	}
	vals, errBlk := intStreamDrain(src)
	if errBlk != nil {
		return errBlk
	}
	sort.Slice(vals, func(i, j int) bool { return vals[i] < vals[j] })
	return makeIntStreamFromSlice(vals, src.parallel)
}

func intStreamFilter(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.filter: null argument")
	}
	_, src, errBlk := getIntStreamSource(args[0], "IntStream.filter")
	if errBlk != nil {
		return errBlk
	}
	pred, ok := args[1].(*object.Object)
	if !ok || pred == nil || object.IsNull(pred) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.filter: predicate is null")
	}
	return makeIntStreamObject(&intStreamSource{
		parallel: src.parallel,
		next: func() (int32, bool, *ghelpers.GErrBlk) {
			for {
				v, ok, errBlk := src.next()
				if errBlk != nil || !ok {
					return 0, false, errBlk
				}
				res, invoked := invokeFunctionalInterface(fs, pred, "test", "(I)Z", int64(v))
				if !invoked {
					return 0, false, ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "IntStream.filter: IntPredicate.test not found")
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

func intStreamMap(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.map: null argument")
	}
	_, src, errBlk := getIntStreamSource(args[0], "IntStream.map")
	if errBlk != nil {
		return errBlk
	}
	mapper, ok := args[1].(*object.Object)
	if !ok || mapper == nil || object.IsNull(mapper) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.map: mapper is null")
	}
	return makeIntStreamObject(&intStreamSource{
		parallel: src.parallel,
		next: func() (int32, bool, *ghelpers.GErrBlk) {
			v, ok, errBlk := src.next()
			if errBlk != nil || !ok {
				return 0, false, errBlk
			}
			res, invoked := invokeFunctionalInterface(fs, mapper, "applyAsInt", "(I)I", int64(v))
			if !invoked {
				return 0, false, ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "IntStream.map: IntUnaryOperator.applyAsInt not found")
			}
			if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
				return 0, false, eb
			}
			mv, _ := ghelpers.GetInt64Val(res)
			return int32(mv), true, nil
		},
	})
}

func intStreamMapToLong(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.mapToLong: null argument")
	}
	_, src, errBlk := getIntStreamSource(args[0], "IntStream.mapToLong")
	if errBlk != nil {
		return errBlk
	}
	mapper, ok := args[1].(*object.Object)
	if !ok || mapper == nil || object.IsNull(mapper) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.mapToLong: mapper is null")
	}
	return makeLongStreamObject(&longStreamSource{
		parallel: src.parallel,
		next: func() (int64, bool, *ghelpers.GErrBlk) {
			v, ok, errBlk := src.next()
			if errBlk != nil || !ok {
				return 0, false, errBlk
			}
			res, invoked := invokeFunctionalInterface(fs, mapper, "applyAsLong", "(I)J", int64(v))
			if !invoked {
				return 0, false, ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "IntStream.mapToLong: IntToLongFunction.applyAsLong not found")
			}
			if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
				return 0, false, eb
			}
			mv, _ := ghelpers.GetInt64Val(res)
			return mv, true, nil
		},
	})
}

func intStreamMapToDouble(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.mapToDouble: null argument")
	}
	_, src, errBlk := getIntStreamSource(args[0], "IntStream.mapToDouble")
	if errBlk != nil {
		return errBlk
	}
	mapper, ok := args[1].(*object.Object)
	if !ok || mapper == nil || object.IsNull(mapper) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.mapToDouble: mapper is null")
	}
	return makeDoubleStreamObject(&doubleStreamSource{
		parallel: src.parallel,
		next: func() (float64, bool, *ghelpers.GErrBlk) {
			v, ok, errBlk := src.next()
			if errBlk != nil || !ok {
				return 0, false, errBlk
			}
			res, invoked := invokeFunctionalInterface(fs, mapper, "applyAsDouble", "(I)D", int64(v))
			if !invoked {
				return 0, false, ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "IntStream.mapToDouble: IntToDoubleFunction.applyAsDouble not found")
			}
			if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
				return 0, false, eb
			}
			mv, _ := res.(float64)
			return mv, true, nil
		},
	})
}

func intStreamMapToObj(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.mapToObj: null argument")
	}
	_, src, errBlk := getIntStreamSource(args[0], "IntStream.mapToObj")
	if errBlk != nil {
		return errBlk
	}
	mapper, ok := args[1].(*object.Object)
	if !ok || mapper == nil || object.IsNull(mapper) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.mapToObj: mapper is null")
	}
	return makeLazyStreamObject(func() (any, bool, *ghelpers.GErrBlk) {
		v, ok, errBlk := src.next()
		if errBlk != nil || !ok {
			return nil, false, errBlk
		}
		res, invoked := invokeFunctionalInterface(fs, mapper, "apply", "(I)Ljava/lang/Object;", int64(v))
		if !invoked {
			return nil, false, ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "IntStream.mapToObj: IntFunction.apply not found")
		}
		if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
			return nil, false, eb
		}
		if res == nil {
			res = object.Null
		}
		return res, true, nil
	}, src.parallel)
}

func intStreamPeek(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.peek: null argument")
	}
	_, src, errBlk := getIntStreamSource(args[0], "IntStream.peek")
	if errBlk != nil {
		return errBlk
	}
	action, ok := args[1].(*object.Object)
	if !ok || action == nil || object.IsNull(action) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.peek: action is null")
	}
	return makeIntStreamObject(&intStreamSource{
		parallel: src.parallel,
		next: func() (int32, bool, *ghelpers.GErrBlk) {
			v, ok, errBlk := src.next()
			if errBlk != nil || !ok {
				return 0, false, errBlk
			}
			res, invoked := invokeFunctionalInterface(fs, action, "accept", "(I)V", int64(v))
			if !invoked {
				return 0, false, ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "IntStream.peek: IntConsumer.accept not found")
			}
			if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
				return 0, false, eb
			}
			return v, true, nil
		},
	})
}

func intStreamAsLongStream(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.asLongStream: missing receiver")
	}
	_, src, errBlk := getIntStreamSource(params[0], "IntStream.asLongStream")
	if errBlk != nil {
		return errBlk
	}
	return makeLongStreamObject(&longStreamSource{
		parallel: src.parallel,
		next: func() (int64, bool, *ghelpers.GErrBlk) {
			v, ok, errBlk := src.next()
			if errBlk != nil || !ok {
				return 0, false, errBlk
			}
			return int64(v), true, nil
		},
	})
}

func intStreamAsDoubleStream(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.asDoubleStream: missing receiver")
	}
	_, src, errBlk := getIntStreamSource(params[0], "IntStream.asDoubleStream")
	if errBlk != nil {
		return errBlk
	}
	return makeDoubleStreamObject(&doubleStreamSource{
		parallel: src.parallel,
		next: func() (float64, bool, *ghelpers.GErrBlk) {
			v, ok, errBlk := src.next()
			if errBlk != nil || !ok {
				return 0, false, errBlk
			}
			return float64(v), true, nil
		},
	})
}

func intStreamBoxed(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.boxed: missing receiver")
	}
	_, src, errBlk := getIntStreamSource(params[0], "IntStream.boxed")
	if errBlk != nil {
		return errBlk
	}
	vals, errBlk := intStreamDrain(src)
	if errBlk != nil {
		return errBlk
	}
	boxed := make([]any, len(vals))
	for i, v := range vals {
		boxed[i] = object.MakePrimitiveObject("java/lang/Integer", types.Int, int64(v))
	}
	return makeStreamObject(boxed, src.parallel)
}

func intStreamToArray(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.toArray: missing receiver")
	}
	_, src, errBlk := getIntStreamSource(params[0], "IntStream.toArray")
	if errBlk != nil {
		return errBlk
	}
	vals, errBlk := intStreamDrain(src)
	if errBlk != nil {
		return errBlk
	}
	out := make([]int64, len(vals))
	for i, v := range vals {
		out[i] = int64(v)
	}
	return object.MakePrimitiveObject(types.IntArray, types.IntArray, out)
}

func intStreamCount(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.count: missing receiver")
	}
	_, src, errBlk := getIntStreamSource(params[0], "IntStream.count")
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

func intStreamSum(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.sum: missing receiver")
	}
	_, src, errBlk := getIntStreamSource(params[0], "IntStream.sum")
	if errBlk != nil {
		return errBlk
	}
	var sum int32
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return int64(sum)
		}
		sum += v
	}
}

func intStreamMin(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.min: missing receiver")
	}
	_, src, errBlk := getIntStreamSource(params[0], "IntStream.min")
	if errBlk != nil {
		return errBlk
	}
	var minVal int32
	found := false
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return makeOptionalIntObject(found, minVal)
		}
		if !found || v < minVal {
			minVal = v
			found = true
		}
	}
}

func intStreamMax(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.max: missing receiver")
	}
	_, src, errBlk := getIntStreamSource(params[0], "IntStream.max")
	if errBlk != nil {
		return errBlk
	}
	var maxVal int32
	found := false
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return makeOptionalIntObject(found, maxVal)
		}
		if !found || v > maxVal {
			maxVal = v
			found = true
		}
	}
}

func intStreamAverage(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.average: missing receiver")
	}
	_, src, errBlk := getIntStreamSource(params[0], "IntStream.average")
	if errBlk != nil {
		return errBlk
	}
	var sum int64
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
			return makeOptionalDoubleObject(true, float64(sum)/float64(cnt))
		}
		sum += int64(v)
		cnt++
	}
}

func intStreamFindFirst(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.findFirst: missing receiver")
	}
	_, src, errBlk := getIntStreamSource(params[0], "IntStream.findFirst")
	if errBlk != nil {
		return errBlk
	}
	v, ok, errBlk := src.next()
	if errBlk != nil {
		return errBlk
	}
	return makeOptionalIntObject(ok, v)
}

func intStreamForEach(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.forEach: null argument")
	}
	_, src, errBlk := getIntStreamSource(args[0], "IntStream.forEach")
	if errBlk != nil {
		return errBlk
	}
	action, ok := args[1].(*object.Object)
	if !ok || action == nil || object.IsNull(action) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.forEach: action is null")
	}
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return nil
		}
		res, invoked := invokeFunctionalInterface(fs, action, "accept", "(I)V", int64(v))
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "IntStream.forEach: IntConsumer.accept not found")
		}
		if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
			return eb
		}
	}
}

func intStreamAnyMatch(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.anyMatch: null argument")
	}
	_, src, errBlk := getIntStreamSource(args[0], "IntStream.anyMatch")
	if errBlk != nil {
		return errBlk
	}
	pred, ok := args[1].(*object.Object)
	if !ok || pred == nil || object.IsNull(pred) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.anyMatch: predicate is null")
	}
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return types.JavaBoolFalse
		}
		res, invoked := invokeFunctionalInterface(fs, pred, "test", "(I)Z", int64(v))
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "IntStream.anyMatch: IntPredicate.test not found")
		}
		if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
			return eb
		}
		if b, ok := ghelpers.GetInt64Val(res); ok && b != types.JavaBoolFalse {
			return types.JavaBoolTrue
		}
	}
}

func intStreamAllMatch(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.allMatch: null argument")
	}
	_, src, errBlk := getIntStreamSource(args[0], "IntStream.allMatch")
	if errBlk != nil {
		return errBlk
	}
	pred, ok := args[1].(*object.Object)
	if !ok || pred == nil || object.IsNull(pred) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.allMatch: predicate is null")
	}
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return types.JavaBoolTrue
		}
		res, invoked := invokeFunctionalInterface(fs, pred, "test", "(I)Z", int64(v))
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "IntStream.allMatch: IntPredicate.test not found")
		}
		if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
			return eb
		}
		if b, ok := ghelpers.GetInt64Val(res); !ok || b == types.JavaBoolFalse {
			return types.JavaBoolFalse
		}
	}
}

func intStreamNoneMatch(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.noneMatch: null argument")
	}
	_, src, errBlk := getIntStreamSource(args[0], "IntStream.noneMatch")
	if errBlk != nil {
		return errBlk
	}
	pred, ok := args[1].(*object.Object)
	if !ok || pred == nil || object.IsNull(pred) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.noneMatch: predicate is null")
	}
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return types.JavaBoolTrue
		}
		res, invoked := invokeFunctionalInterface(fs, pred, "test", "(I)Z", int64(v))
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "IntStream.noneMatch: IntPredicate.test not found")
		}
		if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
			return eb
		}
		if b, ok := ghelpers.GetInt64Val(res); ok && b != types.JavaBoolFalse {
			return types.JavaBoolFalse
		}
	}
}

func intStreamReduceIdentity(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.reduce: null argument")
	}
	_, src, errBlk := getIntStreamSource(args[0], "IntStream.reduce")
	if errBlk != nil {
		return errBlk
	}
	id, ok := ghelpers.GetInt64Val(args[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "IntStream.reduce: identity must be int")
	}
	op, ok := args[2].(*object.Object)
	if !ok || op == nil || object.IsNull(op) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.reduce: operator is null")
	}
	acc := int32(id)
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return int64(acc)
		}
		res, invoked := invokeFunctionalInterface(fs, op, "applyAsInt", "(II)I", int64(acc), int64(v))
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "IntStream.reduce: IntBinaryOperator.applyAsInt not found")
		}
		if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
			return eb
		}
		nv, _ := ghelpers.GetInt64Val(res)
		acc = int32(nv)
	}
}

func intStreamReduceOptional(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.reduce: null argument")
	}
	_, src, errBlk := getIntStreamSource(args[0], "IntStream.reduce")
	if errBlk != nil {
		return errBlk
	}
	op, ok := args[1].(*object.Object)
	if !ok || op == nil || object.IsNull(op) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "IntStream.reduce: operator is null")
	}
	var acc int32
	found := false
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return makeOptionalIntObject(found, acc)
		}
		if !found {
			acc = v
			found = true
			continue
		}
		res, invoked := invokeFunctionalInterface(fs, op, "applyAsInt", "(II)I", int64(acc), int64(v))
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "IntStream.reduce: IntBinaryOperator.applyAsInt not found")
		}
		if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
			return eb
		}
		nv, _ := ghelpers.GetInt64Val(res)
		acc = int32(nv)
	}
}
