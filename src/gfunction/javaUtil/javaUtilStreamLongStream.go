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

// Load_Util_Stream_LongStream registers java/util/stream/LongStream G-functions.
func Load_Util_Stream_LongStream() {
	ghelpers.MethodSignatures["java/util/stream/LongStream.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}
	ghelpers.MethodSignatures["java/util/stream/LongStream.allMatch(Ljava/util/function/LongPredicate;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: longStreamAllMatch}
	ghelpers.MethodSignatures["java/util/stream/LongStream.anyMatch(Ljava/util/function/LongPredicate;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: longStreamAnyMatch}
	ghelpers.MethodSignatures["java/util/stream/LongStream.asDoubleStream()Ljava/util/stream/DoubleStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: longStreamAsDoubleStream}
	ghelpers.MethodSignatures["java/util/stream/LongStream.average()Ljava/util/OptionalDouble;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: longStreamAverage}
	ghelpers.MethodSignatures["java/util/stream/LongStream.boxed()Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: longStreamBoxed}
	ghelpers.MethodSignatures["java/util/stream/LongStream.close()V"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: baseStreamClose}
	ghelpers.MethodSignatures["java/util/stream/LongStream.concat(Ljava/util/stream/LongStream;Ljava/util/stream/LongStream;)Ljava/util/stream/LongStream;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: longStreamConcat}
	ghelpers.MethodSignatures["java/util/stream/LongStream.count()J"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: longStreamCount}
	ghelpers.MethodSignatures["java/util/stream/LongStream.distinct()Ljava/util/stream/LongStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: longStreamDistinct}
	ghelpers.MethodSignatures["java/util/stream/LongStream.empty()Ljava/util/stream/LongStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: longStreamEmpty}
	ghelpers.MethodSignatures["java/util/stream/LongStream.filter(Ljava/util/function/LongPredicate;)Ljava/util/stream/LongStream;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: longStreamFilter}
	ghelpers.MethodSignatures["java/util/stream/LongStream.findAny()Ljava/util/OptionalLong;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: longStreamFindFirst}
	ghelpers.MethodSignatures["java/util/stream/LongStream.findFirst()Ljava/util/OptionalLong;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: longStreamFindFirst}
	ghelpers.MethodSignatures["java/util/stream/LongStream.forEach(Ljava/util/function/LongConsumer;)V"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: longStreamForEach}
	ghelpers.MethodSignatures["java/util/stream/LongStream.forEachOrdered(Ljava/util/function/LongConsumer;)V"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: longStreamForEach}
	ghelpers.MethodSignatures["java/util/stream/LongStream.isParallel()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: longStreamIsParallel}
	ghelpers.MethodSignatures["java/util/stream/LongStream.iterator()Ljava/util/Iterator;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: baseStreamIterator}
	ghelpers.MethodSignatures["java/util/stream/LongStream.limit(J)Ljava/util/stream/LongStream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: longStreamLimit}
	ghelpers.MethodSignatures["java/util/stream/LongStream.map(Ljava/util/function/LongUnaryOperator;)Ljava/util/stream/LongStream;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: longStreamMap}
	ghelpers.MethodSignatures["java/util/stream/LongStream.mapToDouble(Ljava/util/function/LongToDoubleFunction;)Ljava/util/stream/DoubleStream;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: longStreamMapToDouble}
	ghelpers.MethodSignatures["java/util/stream/LongStream.mapToInt(Ljava/util/function/LongToIntFunction;)Ljava/util/stream/IntStream;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: longStreamMapToInt}
	ghelpers.MethodSignatures["java/util/stream/LongStream.mapToObj(Ljava/util/function/LongFunction;)Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: longStreamMapToObj}
	ghelpers.MethodSignatures["java/util/stream/LongStream.max()Ljava/util/OptionalLong;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: longStreamMax}
	ghelpers.MethodSignatures["java/util/stream/LongStream.min()Ljava/util/OptionalLong;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: longStreamMin}
	ghelpers.MethodSignatures["java/util/stream/LongStream.noneMatch(Ljava/util/function/LongPredicate;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: longStreamNoneMatch}
	ghelpers.MethodSignatures["java/util/stream/LongStream.of(J)Ljava/util/stream/LongStream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: longStreamOfSingle}
	ghelpers.MethodSignatures["java/util/stream/LongStream.of([J)Ljava/util/stream/LongStream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: longStreamOfArray}
	ghelpers.MethodSignatures["java/util/stream/LongStream.onClose(Ljava/lang/Runnable;)Ljava/util/stream/BaseStream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: baseStreamOnClose}
	ghelpers.MethodSignatures["java/util/stream/LongStream.parallel()Ljava/util/stream/BaseStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: longStreamParallel}
	ghelpers.MethodSignatures["java/util/stream/LongStream.parallel()Ljava/util/stream/LongStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: longStreamParallel}
	ghelpers.MethodSignatures["java/util/stream/LongStream.peek(Ljava/util/function/LongConsumer;)Ljava/util/stream/LongStream;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: longStreamPeek}
	ghelpers.MethodSignatures["java/util/stream/LongStream.range(JJ)Ljava/util/stream/LongStream;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: longStreamRange}
	ghelpers.MethodSignatures["java/util/stream/LongStream.rangeClosed(JJ)Ljava/util/stream/LongStream;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: longStreamRangeClosed}
	ghelpers.MethodSignatures["java/util/stream/LongStream.reduce(JLjava/util/function/LongBinaryOperator;)J"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: longStreamReduceIdentity}
	ghelpers.MethodSignatures["java/util/stream/LongStream.reduce(Ljava/util/function/LongBinaryOperator;)Ljava/util/OptionalLong;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: longStreamReduceOptional}
	ghelpers.MethodSignatures["java/util/stream/LongStream.sequential()Ljava/util/stream/BaseStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: longStreamSequential}
	ghelpers.MethodSignatures["java/util/stream/LongStream.sequential()Ljava/util/stream/LongStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: longStreamSequential}
	ghelpers.MethodSignatures["java/util/stream/LongStream.skip(J)Ljava/util/stream/LongStream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: longStreamSkip}
	ghelpers.MethodSignatures["java/util/stream/LongStream.sorted()Ljava/util/stream/LongStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: longStreamSorted}
	ghelpers.MethodSignatures["java/util/stream/LongStream.sum()J"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: longStreamSum}
	ghelpers.MethodSignatures["java/util/stream/LongStream.toArray()[J"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: longStreamToArray}
	ghelpers.MethodSignatures["java/util/stream/LongStream.unordered()Ljava/util/stream/BaseStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: longStreamUnordered}
	ghelpers.MethodSignatures["java/util/stream/LongStream.unordered()Ljava/util/stream/LongStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: longStreamUnordered}
}

type longStreamSource struct {
	next     func() (int64, bool, *ghelpers.GErrBlk)
	parallel bool
	closed   bool
}

func makeLongStreamObject(src *longStreamSource) *object.Object {
	cls := classNameLongStream
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable[fieldPrimStreamSource] = object.Field{Ftype: types.Ref, Fvalue: src}
	return obj
}

func makeLongStreamFromSlice(vals []int64, parallel bool) *object.Object {
	copied := make([]int64, len(vals))
	copy(copied, vals)
	idx := 0
	return makeLongStreamObject(&longStreamSource{
		parallel: parallel,
		next: func() (int64, bool, *ghelpers.GErrBlk) {
			if idx >= len(copied) {
				return 0, false, nil
			}
			v := copied[idx]
			idx++
			return v, true, nil
		},
	})
}

func makeLongStreamFromGenerator(limit int64, gen func() (int64, *ghelpers.GErrBlk)) *object.Object {
	remaining := limit // < 0 means unlimited
	return makeLongStreamObject(&longStreamSource{
		next: func() (int64, bool, *ghelpers.GErrBlk) {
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

func getLongStreamSource(param any, methodName string) (*object.Object, *longStreamSource, *ghelpers.GErrBlk) {
	obj, ok := param.(*object.Object)
	if !ok || obj == nil || object.IsNull(obj) {
		return nil, nil, ghelpers.GetGErrBlk(excNames.NullPointerException, methodName+": LongStream receiver is null")
	}
	obj.ThMutex.RLock()
	fld, exists := obj.FieldTable[fieldPrimStreamSource]
	obj.ThMutex.RUnlock()
	if !exists {
		return nil, nil, ghelpers.GetGErrBlk(excNames.IllegalStateException, methodName+": LongStream is not initialized")
	}
	src, ok := fld.Fvalue.(*longStreamSource)
	if !ok || src == nil {
		return nil, nil, ghelpers.GetGErrBlk(excNames.IllegalStateException, methodName+": LongStream internal state is invalid")
	}
	return obj, src, nil
}

func longStreamDrain(src *longStreamSource) ([]int64, *ghelpers.GErrBlk) {
	var out []int64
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

func longStreamEmpty([]any) any {
	return makeLongStreamFromSlice(nil, false)
}

func longStreamOfSingle(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "LongStream.of: missing value")
	}
	v, ok := params[0].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("LongStream.of: expected long, got %T", params[0]))
	}
	return makeLongStreamFromSlice([]int64{v}, false)
}

func longStreamOfArray(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.of: values array is null")
	}
	arrObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("LongStream.of: expected long[], got %T", params[0]))
	}
	fld, exists := arrObj.FieldTable["value"]
	if !exists || fld.Fvalue == nil {
		return makeLongStreamFromSlice(nil, false)
	}
	raw, ok := fld.Fvalue.([]int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("LongStream.of: expected []int64, got %T", fld.Fvalue))
	}
	return makeLongStreamFromSlice(raw, false)
}

func longStreamRange(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "LongStream.range: missing arguments")
	}
	start, ok1 := params[0].(int64)
	end, ok2 := params[1].(int64)
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "LongStream.range: arguments must be long")
	}
	cur := start
	return makeLongStreamObject(&longStreamSource{
		next: func() (int64, bool, *ghelpers.GErrBlk) {
			if cur >= end {
				return 0, false, nil
			}
			v := cur
			cur++
			return v, true, nil
		},
	})
}

func longStreamRangeClosed(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "LongStream.rangeClosed: missing arguments")
	}
	start, ok1 := params[0].(int64)
	end, ok2 := params[1].(int64)
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "LongStream.rangeClosed: arguments must be long")
	}
	cur := start
	done := start > end
	return makeLongStreamObject(&longStreamSource{
		next: func() (int64, bool, *ghelpers.GErrBlk) {
			if done {
				return 0, false, nil
			}
			v := cur
			if cur == end {
				done = true
			} else {
				cur++
			}
			return v, true, nil
		},
	})
}

func longStreamConcat(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.concat: null stream")
	}
	_, srcA, errA := getLongStreamSource(params[0], "LongStream.concat")
	if errA != nil {
		return errA
	}
	_, srcB, errB := getLongStreamSource(params[1], "LongStream.concat")
	if errB != nil {
		return errB
	}
	inSecond := false
	return makeLongStreamObject(&longStreamSource{
		parallel: srcA.parallel || srcB.parallel,
		next: func() (int64, bool, *ghelpers.GErrBlk) {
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

func longStreamIsParallel(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.isParallel: missing receiver")
	}
	_, src, errBlk := getLongStreamSource(params[0], "LongStream.isParallel")
	if errBlk != nil {
		return errBlk
	}
	return rgfJavaBool(src.parallel)
}

func longStreamSequential(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.sequential: missing receiver")
	}
	obj, src, errBlk := getLongStreamSource(params[0], "LongStream.sequential")
	if errBlk != nil {
		return errBlk
	}
	src.parallel = false
	return obj
}

func longStreamParallel(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.parallel: missing receiver")
	}
	obj, src, errBlk := getLongStreamSource(params[0], "LongStream.parallel")
	if errBlk != nil {
		return errBlk
	}
	src.parallel = true
	return obj
}

func longStreamUnordered(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.unordered: missing receiver")
	}
	obj, _, errBlk := getLongStreamSource(params[0], "LongStream.unordered")
	if errBlk != nil {
		return errBlk
	}
	return obj
}

func longStreamLimit(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "LongStream.limit: missing maxSize")
	}
	_, src, errBlk := getLongStreamSource(params[0], "LongStream.limit")
	if errBlk != nil {
		return errBlk
	}
	maxSize, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "LongStream.limit: maxSize must be long")
	}
	if maxSize < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("%d", maxSize))
	}
	left := maxSize
	return makeLongStreamObject(&longStreamSource{
		parallel: src.parallel,
		next: func() (int64, bool, *ghelpers.GErrBlk) {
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

func longStreamSkip(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "LongStream.skip: missing n")
	}
	_, src, errBlk := getLongStreamSource(params[0], "LongStream.skip")
	if errBlk != nil {
		return errBlk
	}
	n, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "LongStream.skip: n must be long")
	}
	if n < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("%d", n))
	}
	toSkip := n
	return makeLongStreamObject(&longStreamSource{
		parallel: src.parallel,
		next: func() (int64, bool, *ghelpers.GErrBlk) {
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

func longStreamDistinct(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.distinct: missing receiver")
	}
	_, src, errBlk := getLongStreamSource(params[0], "LongStream.distinct")
	if errBlk != nil {
		return errBlk
	}
	seen := make(map[int64]struct{})
	return makeLongStreamObject(&longStreamSource{
		parallel: src.parallel,
		next: func() (int64, bool, *ghelpers.GErrBlk) {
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

func longStreamSorted(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.sorted: missing receiver")
	}
	_, src, errBlk := getLongStreamSource(params[0], "LongStream.sorted")
	if errBlk != nil {
		return errBlk
	}
	vals, errBlk := longStreamDrain(src)
	if errBlk != nil {
		return errBlk
	}
	sort.Slice(vals, func(i, j int) bool { return vals[i] < vals[j] })
	return makeLongStreamFromSlice(vals, src.parallel)
}

func longStreamFilter(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.filter: null argument")
	}
	_, src, errBlk := getLongStreamSource(args[0], "LongStream.filter")
	if errBlk != nil {
		return errBlk
	}
	pred, ok := args[1].(*object.Object)
	if !ok || pred == nil || object.IsNull(pred) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.filter: predicate is null")
	}
	return makeLongStreamObject(&longStreamSource{
		parallel: src.parallel,
		next: func() (int64, bool, *ghelpers.GErrBlk) {
			for {
				v, ok, errBlk := src.next()
				if errBlk != nil || !ok {
					return 0, false, errBlk
				}
				res, invoked := invokeFunctionalInterface(fs, pred, "test", "(J)Z", v)
				if !invoked {
					return 0, false, ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "LongStream.filter: LongPredicate.test not found")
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

func longStreamMap(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.map: null argument")
	}
	_, src, errBlk := getLongStreamSource(args[0], "LongStream.map")
	if errBlk != nil {
		return errBlk
	}
	mapper, ok := args[1].(*object.Object)
	if !ok || mapper == nil || object.IsNull(mapper) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.map: mapper is null")
	}
	return makeLongStreamObject(&longStreamSource{
		parallel: src.parallel,
		next: func() (int64, bool, *ghelpers.GErrBlk) {
			v, ok, errBlk := src.next()
			if errBlk != nil || !ok {
				return 0, false, errBlk
			}
			res, invoked := invokeFunctionalInterface(fs, mapper, "applyAsLong", "(J)J", v)
			if !invoked {
				return 0, false, ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "LongStream.map: LongUnaryOperator.applyAsLong not found")
			}
			if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
				return 0, false, eb
			}
			mv, _ := ghelpers.GetInt64Val(res)
			return mv, true, nil
		},
	})
}

func longStreamMapToInt(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.mapToInt: null argument")
	}
	_, src, errBlk := getLongStreamSource(args[0], "LongStream.mapToInt")
	if errBlk != nil {
		return errBlk
	}
	mapper, ok := args[1].(*object.Object)
	if !ok || mapper == nil || object.IsNull(mapper) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.mapToInt: mapper is null")
	}
	return makeIntStreamObject(&intStreamSource{
		parallel: src.parallel,
		next: func() (int32, bool, *ghelpers.GErrBlk) {
			v, ok, errBlk := src.next()
			if errBlk != nil || !ok {
				return 0, false, errBlk
			}
			res, invoked := invokeFunctionalInterface(fs, mapper, "applyAsInt", "(J)I", v)
			if !invoked {
				return 0, false, ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "LongStream.mapToInt: LongToIntFunction.applyAsInt not found")
			}
			if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
				return 0, false, eb
			}
			mv, _ := ghelpers.GetInt64Val(res)
			return int32(mv), true, nil
		},
	})
}

func longStreamMapToDouble(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.mapToDouble: null argument")
	}
	_, src, errBlk := getLongStreamSource(args[0], "LongStream.mapToDouble")
	if errBlk != nil {
		return errBlk
	}
	mapper, ok := args[1].(*object.Object)
	if !ok || mapper == nil || object.IsNull(mapper) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.mapToDouble: mapper is null")
	}
	return makeDoubleStreamObject(&doubleStreamSource{
		parallel: src.parallel,
		next: func() (float64, bool, *ghelpers.GErrBlk) {
			v, ok, errBlk := src.next()
			if errBlk != nil || !ok {
				return 0, false, errBlk
			}
			res, invoked := invokeFunctionalInterface(fs, mapper, "applyAsDouble", "(J)D", v)
			if !invoked {
				return 0, false, ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "LongStream.mapToDouble: LongToDoubleFunction.applyAsDouble not found")
			}
			if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
				return 0, false, eb
			}
			mv, _ := res.(float64)
			return mv, true, nil
		},
	})
}

func longStreamMapToObj(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.mapToObj: null argument")
	}
	_, src, errBlk := getLongStreamSource(args[0], "LongStream.mapToObj")
	if errBlk != nil {
		return errBlk
	}
	mapper, ok := args[1].(*object.Object)
	if !ok || mapper == nil || object.IsNull(mapper) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.mapToObj: mapper is null")
	}
	vals, errBlk := longStreamDrain(src)
	if errBlk != nil {
		return errBlk
	}
	out := make([]any, len(vals))
	for i, v := range vals {
		res, invoked := invokeFunctionalInterface(fs, mapper, "apply", "(J)Ljava/lang/Object;", v)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "LongStream.mapToObj: LongFunction.apply not found")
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

func longStreamPeek(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.peek: null argument")
	}
	_, src, errBlk := getLongStreamSource(args[0], "LongStream.peek")
	if errBlk != nil {
		return errBlk
	}
	action, ok := args[1].(*object.Object)
	if !ok || action == nil || object.IsNull(action) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.peek: action is null")
	}
	return makeLongStreamObject(&longStreamSource{
		parallel: src.parallel,
		next: func() (int64, bool, *ghelpers.GErrBlk) {
			v, ok, errBlk := src.next()
			if errBlk != nil || !ok {
				return 0, false, errBlk
			}
			res, invoked := invokeFunctionalInterface(fs, action, "accept", "(J)V", v)
			if !invoked {
				return 0, false, ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "LongStream.peek: LongConsumer.accept not found")
			}
			if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
				return 0, false, eb
			}
			return v, true, nil
		},
	})
}

func longStreamAsDoubleStream(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.asDoubleStream: missing receiver")
	}
	_, src, errBlk := getLongStreamSource(params[0], "LongStream.asDoubleStream")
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

func longStreamBoxed(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.boxed: missing receiver")
	}
	_, src, errBlk := getLongStreamSource(params[0], "LongStream.boxed")
	if errBlk != nil {
		return errBlk
	}
	vals, errBlk := longStreamDrain(src)
	if errBlk != nil {
		return errBlk
	}
	boxed := make([]any, len(vals))
	for i, v := range vals {
		boxed[i] = object.MakePrimitiveObject("java/lang/Long", types.Long, v)
	}
	return makeStreamObject(boxed, src.parallel)
}

func longStreamToArray(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.toArray: missing receiver")
	}
	_, src, errBlk := getLongStreamSource(params[0], "LongStream.toArray")
	if errBlk != nil {
		return errBlk
	}
	vals, errBlk := longStreamDrain(src)
	if errBlk != nil {
		return errBlk
	}
	if vals == nil {
		vals = []int64{}
	}
	return object.MakePrimitiveObject(types.LongArray, types.LongArray, vals)
}

func longStreamCount(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.count: missing receiver")
	}
	_, src, errBlk := getLongStreamSource(params[0], "LongStream.count")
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

func longStreamSum(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.sum: missing receiver")
	}
	_, src, errBlk := getLongStreamSource(params[0], "LongStream.sum")
	if errBlk != nil {
		return errBlk
	}
	var sum int64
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

func longStreamMin(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.min: missing receiver")
	}
	_, src, errBlk := getLongStreamSource(params[0], "LongStream.min")
	if errBlk != nil {
		return errBlk
	}
	var minVal int64
	found := false
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return makeOptionalLongObject(found, minVal)
		}
		if !found || v < minVal {
			minVal = v
			found = true
		}
	}
}

func longStreamMax(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.max: missing receiver")
	}
	_, src, errBlk := getLongStreamSource(params[0], "LongStream.max")
	if errBlk != nil {
		return errBlk
	}
	var maxVal int64
	found := false
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return makeOptionalLongObject(found, maxVal)
		}
		if !found || v > maxVal {
			maxVal = v
			found = true
		}
	}
}

func longStreamAverage(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.average: missing receiver")
	}
	_, src, errBlk := getLongStreamSource(params[0], "LongStream.average")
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
		sum += float64(v)
		cnt++
	}
}

func longStreamFindFirst(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.findFirst: missing receiver")
	}
	_, src, errBlk := getLongStreamSource(params[0], "LongStream.findFirst")
	if errBlk != nil {
		return errBlk
	}
	v, ok, errBlk := src.next()
	if errBlk != nil {
		return errBlk
	}
	return makeOptionalLongObject(ok, v)
}

func longStreamForEach(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.forEach: null argument")
	}
	_, src, errBlk := getLongStreamSource(args[0], "LongStream.forEach")
	if errBlk != nil {
		return errBlk
	}
	action, ok := args[1].(*object.Object)
	if !ok || action == nil || object.IsNull(action) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.forEach: action is null")
	}
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return nil
		}
		res, invoked := invokeFunctionalInterface(fs, action, "accept", "(J)V", v)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "LongStream.forEach: LongConsumer.accept not found")
		}
		if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
			return eb
		}
	}
}

func longStreamAnyMatch(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.anyMatch: null argument")
	}
	_, src, errBlk := getLongStreamSource(args[0], "LongStream.anyMatch")
	if errBlk != nil {
		return errBlk
	}
	pred, ok := args[1].(*object.Object)
	if !ok || pred == nil || object.IsNull(pred) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.anyMatch: predicate is null")
	}
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return types.JavaBoolFalse
		}
		res, invoked := invokeFunctionalInterface(fs, pred, "test", "(J)Z", v)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "LongStream.anyMatch: LongPredicate.test not found")
		}
		if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
			return eb
		}
		if b, ok := ghelpers.GetInt64Val(res); ok && b != types.JavaBoolFalse {
			return types.JavaBoolTrue
		}
	}
}

func longStreamAllMatch(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.allMatch: null argument")
	}
	_, src, errBlk := getLongStreamSource(args[0], "LongStream.allMatch")
	if errBlk != nil {
		return errBlk
	}
	pred, ok := args[1].(*object.Object)
	if !ok || pred == nil || object.IsNull(pred) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.allMatch: predicate is null")
	}
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return types.JavaBoolTrue
		}
		res, invoked := invokeFunctionalInterface(fs, pred, "test", "(J)Z", v)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "LongStream.allMatch: LongPredicate.test not found")
		}
		if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
			return eb
		}
		if b, ok := ghelpers.GetInt64Val(res); !ok || b == types.JavaBoolFalse {
			return types.JavaBoolFalse
		}
	}
}

func longStreamNoneMatch(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.noneMatch: null argument")
	}
	_, src, errBlk := getLongStreamSource(args[0], "LongStream.noneMatch")
	if errBlk != nil {
		return errBlk
	}
	pred, ok := args[1].(*object.Object)
	if !ok || pred == nil || object.IsNull(pred) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.noneMatch: predicate is null")
	}
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return types.JavaBoolTrue
		}
		res, invoked := invokeFunctionalInterface(fs, pred, "test", "(J)Z", v)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "LongStream.noneMatch: LongPredicate.test not found")
		}
		if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
			return eb
		}
		if b, ok := ghelpers.GetInt64Val(res); ok && b != types.JavaBoolFalse {
			return types.JavaBoolFalse
		}
	}
}

func longStreamReduceIdentity(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.reduce: null argument")
	}
	_, src, errBlk := getLongStreamSource(args[0], "LongStream.reduce")
	if errBlk != nil {
		return errBlk
	}
	acc, ok := ghelpers.GetInt64Val(args[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "LongStream.reduce: identity must be long")
	}
	op, ok := args[2].(*object.Object)
	if !ok || op == nil || object.IsNull(op) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.reduce: operator is null")
	}
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return acc
		}
		res, invoked := invokeFunctionalInterface(fs, op, "applyAsLong", "(JJ)J", acc, v)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "LongStream.reduce: LongBinaryOperator.applyAsLong not found")
		}
		if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
			return eb
		}
		acc, _ = ghelpers.GetInt64Val(res)
	}
}

func longStreamReduceOptional(params []any) any {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.reduce: null argument")
	}
	_, src, errBlk := getLongStreamSource(args[0], "LongStream.reduce")
	if errBlk != nil {
		return errBlk
	}
	op, ok := args[1].(*object.Object)
	if !ok || op == nil || object.IsNull(op) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "LongStream.reduce: operator is null")
	}
	var acc int64
	found := false
	for {
		v, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return makeOptionalLongObject(found, acc)
		}
		if !found {
			acc = v
			found = true
			continue
		}
		res, invoked := invokeFunctionalInterface(fs, op, "applyAsLong", "(JJ)J", acc, v)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "LongStream.reduce: LongBinaryOperator.applyAsLong not found")
		}
		if eb, isErr := res.(*ghelpers.GErrBlk); isErr {
			return eb
		}
		acc, _ = ghelpers.GetInt64Val(res)
	}
}
