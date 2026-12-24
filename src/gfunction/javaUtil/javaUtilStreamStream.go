/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaUtil

import (
	"container/list"
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/frames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/javaLang"
	"jacobin/src/object"
	"jacobin/src/types"
	"runtime"
	"sort"
	"strings"
	"sync"
)

// Load_Util_Stream_Stream registers java.util.stream.Stream G-functions.
func Load_Util_Stream_Stream() {
	ghelpers.MethodSignatures["java/util/stream/Stream.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	// Static factories
	ghelpers.MethodSignatures["java/util/stream/Stream.empty()Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: streamEmpty}
	ghelpers.MethodSignatures["java/util/stream/Stream.of(Ljava/lang/Object;)Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: streamOfSingle}
	ghelpers.MethodSignatures["java/util/stream/Stream.of([Ljava/lang/Object;)Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: streamOfVarargs}
	ghelpers.MethodSignatures["java/util/stream/Stream.ofNullable(Ljava/lang/Object;)Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: streamOfNullable}
	ghelpers.MethodSignatures["java/util/stream/Stream.concat(Ljava/util/stream/Stream;Ljava/util/stream/Stream;)Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: streamConcat}

	// BaseStream methods on Stream
	ghelpers.MethodSignatures["java/util/stream/Stream.isParallel()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: streamIsParallel}
	ghelpers.MethodSignatures["java/util/stream/Stream.sequential()Ljava/util/stream/BaseStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: streamSequential}
	ghelpers.MethodSignatures["java/util/stream/Stream.sequential()Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: streamSequential}
	ghelpers.MethodSignatures["java/util/stream/Stream.parallel()Ljava/util/stream/BaseStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: streamParallel}
	ghelpers.MethodSignatures["java/util/stream/Stream.parallel()Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: streamParallel}
	ghelpers.MethodSignatures["java/util/stream/Stream.unordered()Ljava/util/stream/BaseStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: streamUnordered}
	ghelpers.MethodSignatures["java/util/stream/Stream.unordered()Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: streamUnordered}
	ghelpers.MethodSignatures["java/util/stream/Stream.close()V"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: baseStreamClose}
	ghelpers.MethodSignatures["java/util/stream/Stream.onClose(Ljava/lang/Runnable;)Ljava/util/stream/BaseStream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: baseStreamOnClose}
	ghelpers.MethodSignatures["java/util/stream/Stream.iterator()Ljava/util/Iterator;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: streamIterator}

	// Intermediate operations
	ghelpers.MethodSignatures["java/util/stream/Stream.filter(Ljava/util/function/Predicate;)Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: streamFilter}
	ghelpers.MethodSignatures["java/util/stream/Stream.map(Ljava/util/function/Function;)Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: streamMap}
	ghelpers.MethodSignatures["java/util/stream/Stream.flatMap(Ljava/util/function/Function;)Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: streamFlatMap}
	ghelpers.MethodSignatures["java/util/stream/Stream.distinct()Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: streamDistinct}
	ghelpers.MethodSignatures["java/util/stream/Stream.sorted()Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 0, NeedsContext: true, GFunction: streamSorted}
	ghelpers.MethodSignatures["java/util/stream/Stream.sorted(Ljava/util/Comparator;)Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: streamSortedComparator}
	ghelpers.MethodSignatures["java/util/stream/Stream.peek(Ljava/util/function/Consumer;)Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: streamPeek}
	ghelpers.MethodSignatures["java/util/stream/Stream.limit(J)Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: streamLimit}
	ghelpers.MethodSignatures["java/util/stream/Stream.skip(J)Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: streamSkip}

	// Terminal operations
	ghelpers.MethodSignatures["java/util/stream/Stream.forEach(Ljava/util/function/Consumer;)V"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: streamForEach}
	ghelpers.MethodSignatures["java/util/stream/Stream.forEachOrdered(Ljava/util/function/Consumer;)V"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: streamForEach}
	ghelpers.MethodSignatures["java/util/stream/Stream.toArray()[Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: streamToArray}
	ghelpers.MethodSignatures["java/util/stream/Stream.toArray(Ljava/util/function/IntFunction;)[Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: streamToArrayGenerator}
	ghelpers.MethodSignatures["java/util/stream/Stream.toList()Ljava/util/List;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: streamToList}
	ghelpers.MethodSignatures["java/util/stream/Stream.count()J"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: streamCount}

	ghelpers.MethodSignatures["java/util/stream/Stream.reduce(Ljava/util/function/BinaryOperator;)Ljava/util/Optional;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: streamReduce1}
	ghelpers.MethodSignatures["java/util/stream/Stream.reduce(Ljava/lang/Object;Ljava/util/function/BinaryOperator;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 2, NeedsContext: true, GFunction: streamReduce2}
	ghelpers.MethodSignatures["java/util/stream/Stream.reduce(Ljava/lang/Object;Ljava/util/function/BiFunction;Ljava/util/function/BinaryOperator;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 3, NeedsContext: true, GFunction: streamReduce3}

	ghelpers.MethodSignatures["java/util/stream/Stream.collect(Ljava/util/stream/Collector;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: streamCollectCollector}
	ghelpers.MethodSignatures["java/util/stream/Stream.collect(Ljava/util/function/Supplier;Ljava/util/function/BiConsumer;Ljava/util/function/BiConsumer;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 3, NeedsContext: true, GFunction: streamCollect3}

	ghelpers.MethodSignatures["java/util/stream/Stream.anyMatch(Ljava/util/function/Predicate;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: streamAnyMatch}
	ghelpers.MethodSignatures["java/util/stream/Stream.allMatch(Ljava/util/function/Predicate;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: streamAllMatch}
	ghelpers.MethodSignatures["java/util/stream/Stream.noneMatch(Ljava/util/function/Predicate;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: streamNoneMatch}
	ghelpers.MethodSignatures["java/util/stream/Stream.findFirst()Ljava/util/Optional;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: streamFindFirst}
	ghelpers.MethodSignatures["java/util/stream/Stream.findAny()Ljava/util/Optional;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: streamFindFirst}
	ghelpers.MethodSignatures["java/util/stream/Stream.min(Ljava/util/Comparator;)Ljava/util/Optional;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: streamMin}
	ghelpers.MethodSignatures["java/util/stream/Stream.max(Ljava/util/Comparator;)Ljava/util/Optional;"] =
		ghelpers.GMeth{ParamSlots: 1, NeedsContext: true, GFunction: streamMax}
}

type streamSource struct {
	next func() (interface{}, bool, *ghelpers.GErrBlk)
}

func makeLazyStreamObject(next func() (interface{}, bool, *ghelpers.GErrBlk), parallel bool) *object.Object {
	streamObj := makeStreamObject(nil, parallel)
	streamObj.FieldTable[fieldStreamElements] = object.Field{Ftype: types.Ref, Fvalue: &streamSource{next: next}}
	return streamObj
}

func makeStreamObject(elems []interface{}, parallel bool) *object.Object {
	cls := classNameStream
	streamObj := object.MakeEmptyObjectWithClassName(&cls)
	copied := make([]interface{}, len(elems))
	copy(copied, elems)
	parVal := types.JavaBoolFalse
	if parallel {
		parVal = types.JavaBoolTrue
	}
	streamObj.FieldTable[fieldStreamElements] = object.Field{
		Ftype:  types.Ref,
		Fvalue: copied,
	}
	streamObj.FieldTable[fieldStreamParallel] = object.Field{
		Ftype:  types.Int,
		Fvalue: parVal,
	}
	streamObj.FieldTable[fieldStreamClosed] = object.Field{
		Ftype:  types.Int,
		Fvalue: types.JavaBoolFalse,
	}
	return streamObj
}

func getStreamMetadata(param interface{}) (*object.Object, bool, *ghelpers.GErrBlk) {
	streamObj, ok := param.(*object.Object)
	if !ok || streamObj == nil || object.IsNull(streamObj) {
		return nil, false, ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream receiver is null")
	}
	streamObj.ThMutex.RLock()
	parFld, hasPar := streamObj.FieldTable[fieldStreamParallel]
	streamObj.ThMutex.RUnlock()

	parallel := false
	if hasPar {
		if b, ok := ghelpers.GetInt64Val(parFld.Fvalue); ok && b != types.JavaBoolFalse {
			parallel = true
		}
	}
	return streamObj, parallel, nil
}

func getLazyStreamSource(streamObj *object.Object) *streamSource {
	streamObj.ThMutex.RLock()
	field := streamObj.FieldTable[fieldStreamElements]
	streamObj.ThMutex.RUnlock()
	src, _ := field.Fvalue.(*streamSource)
	return src
}

func getStreamElements(param interface{}) (*object.Object, []interface{}, bool, *ghelpers.GErrBlk) {
	streamObj, parallel, gerr := getStreamMetadata(param)
	if gerr != nil {
		return nil, nil, false, gerr
	}
	streamObj.ThMutex.RLock()
	elemFld, hasElems := streamObj.FieldTable[fieldStreamElements]
	streamObj.ThMutex.RUnlock()

	if !hasElems || elemFld.Fvalue == nil {
		return streamObj, nil, parallel, nil
	}
	switch s := elemFld.Fvalue.(type) {
	case *streamSource:
		var elems []interface{}
		for {
			elem, ok, errBlk := s.next()
			if errBlk != nil {
				return streamObj, nil, parallel, errBlk
			}
			if !ok {
				break
			}
			elems = append(elems, elem)
		}
		return streamObj, elems, parallel, nil
	case []interface{}:
		return streamObj, s, parallel, nil
	case []*object.Object:
		out := make([]interface{}, len(s))
		for i, e := range s {
			if e == nil {
				out[i] = object.Null
			} else {
				out[i] = e
			}
		}
		return streamObj, out, parallel, nil
	default:
		return streamObj, nil, parallel, nil
	}
}

// collectionStream and collectionParallelStream implement Collection/List/Set .stream() and .parallelStream().
func collectionStream(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 1 || args[0] == nil || object.IsNull(args[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Collection.stream: receiver is null")
	}
	coll, ok := args[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Collection.stream: invalid receiver")
	}
	elems, gerr := listExtractCollectionElements(coll, fs)
	if gerr != nil {
		return gerr
	}
	return makeStreamObject(elems, false)
}

func collectionParallelStream(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 1 || args[0] == nil || object.IsNull(args[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Collection.parallelStream: receiver is null")
	}
	coll, ok := args[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Collection.parallelStream: invalid receiver")
	}
	elems, gerr := listExtractCollectionElements(coll, fs)
	if gerr != nil {
		return gerr
	}
	return makeStreamObject(elems, true)
}

// ---------- Static factories ----------

func streamEmpty(_ []interface{}) interface{} {
	return makeStreamObject(nil, false)
}

func streamOfSingle(params []interface{}) interface{} {
	var elem interface{} = object.Null
	if len(params) >= 1 && params[0] != nil {
		elem = params[0]
	}
	return makeStreamObject([]interface{}{elem}, false)
}

func streamOfVarargs(params []interface{}) interface{} {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.of: values array is null")
	}
	arrObj, ok := params[0].(*object.Object)
	if !ok || arrObj == nil || object.IsNull(arrObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.of: values array is null")
	}
	arrObj.ThMutex.RLock()
	fld, exists := arrObj.FieldTable["value"]
	arrObj.ThMutex.RUnlock()
	if !exists || fld.Fvalue == nil {
		return makeStreamObject(nil, false)
	}
	switch s := fld.Fvalue.(type) {
	case []*object.Object:
		elems := make([]interface{}, len(s))
		for i, v := range s {
			if v == nil {
				elems[i] = object.Null
			} else {
				elems[i] = v
			}
		}
		return makeStreamObject(elems, false)
	case []interface{}:
		return makeStreamObject(s, false)
	default:
		return makeStreamObject(nil, false)
	}
}

func streamOfNullable(params []interface{}) interface{} {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return makeStreamObject(nil, false)
	}
	return makeStreamObject([]interface{}{params[0]}, false)
}

func streamConcat(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.concat: null stream")
	}
	_, elemsA, parA, gerr := getStreamElements(params[0])
	if gerr != nil {
		return gerr
	}
	_, elemsB, parB, gerr := getStreamElements(params[1])
	if gerr != nil {
		return gerr
	}
	combined := make([]interface{}, 0, len(elemsA)+len(elemsB))
	combined = append(combined, elemsA...)
	combined = append(combined, elemsB...)
	return makeStreamObject(combined, parA || parB)
}

// ---------- BaseStream methods ----------

func streamIsParallel(params []interface{}) interface{} {
	_, parallel, gerr := getStreamMetadata(params[0])
	if gerr != nil {
		return gerr
	}
	if parallel {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func streamSequential(params []interface{}) interface{} {
	streamObj, _, gerr := getStreamMetadata(params[0])
	if gerr != nil {
		return gerr
	}
	streamObj.ThMutex.Lock()
	streamObj.FieldTable[fieldStreamParallel] = object.Field{Ftype: types.Int, Fvalue: types.JavaBoolFalse}
	streamObj.ThMutex.Unlock()
	return streamObj
}

func streamParallel(params []interface{}) interface{} {
	streamObj, _, gerr := getStreamMetadata(params[0])
	if gerr != nil {
		return gerr
	}
	streamObj.ThMutex.Lock()
	streamObj.FieldTable[fieldStreamParallel] = object.Field{Ftype: types.Int, Fvalue: types.JavaBoolTrue}
	streamObj.ThMutex.Unlock()
	return streamObj
}

func streamUnordered(params []interface{}) interface{} {
	streamObj, _, gerr := getStreamMetadata(params[0])
	if gerr != nil {
		return gerr
	}
	return streamObj
}

func streamClose(params []interface{}) interface{} {
	streamObj, _, gerr := getStreamMetadata(params[0])
	if gerr != nil {
		return gerr
	}
	streamObj.ThMutex.Lock()
	streamObj.FieldTable[fieldStreamClosed] = object.Field{Ftype: types.Int, Fvalue: types.JavaBoolTrue}
	streamObj.ThMutex.Unlock()
	return nil
}

func streamIterator(params []interface{}) interface{} {
	_, elems, _, gerr := getStreamElements(params[0])
	if gerr != nil {
		return gerr
	}
	copied := make([]interface{}, len(elems))
	copy(copied, elems)
	listObj := object.MakePrimitiveObject("java/util/ArrayList", types.Ref, copied)
	return NewIterator(listObj)
}

// ---------- Parallel helper ----------

func streamRunParallelIndexed(n int, fn func(idx int, workerFS *list.List)) {
	workers := runtime.NumCPU()
	if workers < 1 {
		workers = 1
	}
	if workers > n {
		workers = n
	}
	jobs := make(chan int, n)
	for i := 0; i < n; i++ {
		jobs <- i
	}
	close(jobs)

	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			workerNum := cfWorkerSeq.Add(1)
			thObj, _, workerFS := createExecutorWorkerThreadAndFrameStack(0, workerNum)
			if workerFS != nil && workerFS.Front() != nil {
				if baseFr, ok := workerFS.Front().Value.(*frames.Frame); ok && baseFr != nil {
					baseFr.FrameStack = workerFS
				}
			}
			defer func() {
				if thObj != nil {
					_, _ = javaLang.SetThreadState(thObj, javaLang.TERMINATED)
				}
			}()
			for idx := range jobs {
				fn(idx, workerFS)
			}
		}()
	}
	wg.Wait()
}

// ---------- Intermediate operations ----------

func streamFilter(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.filter: null argument")
	}
	streamObj, parallel, gerr := getStreamMetadata(args[0])
	if gerr != nil {
		return gerr
	}
	pred, ok := args[1].(*object.Object)
	if !ok || pred == nil || object.IsNull(pred) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.filter: predicate is null")
	}
	if src := getLazyStreamSource(streamObj); src != nil {
		return makeLazyStreamObject(func() (interface{}, bool, *ghelpers.GErrBlk) {
			for {
				elem, ok, errBlk := src.next()
				if errBlk != nil || !ok {
					return nil, false, errBlk
				}
				res, invoked := invokeFunctionalInterface(fs, pred, "test", "(Ljava/lang/Object;)Z", elem)
				if !invoked {
					return nil, false, ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Stream.filter: Predicate.test not found")
				}
				if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
					return nil, false, errBlk
				}
				if b, ok := ghelpers.GetInt64Val(res); ok && b != types.JavaBoolFalse {
					return elem, true, nil
				}
			}
		}, parallel)
	}
	_, elems, _, gerr := getStreamElements(streamObj)
	if gerr != nil {
		return gerr
	}
	var out []interface{}
	for _, e := range elems {
		res, invoked := invokeFunctionalInterface(fs, pred, "test", "(Ljava/lang/Object;)Z", e)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Stream.filter: Predicate.test not found")
		}
		if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
			return errBlk
		}
		if b, ok := ghelpers.GetInt64Val(res); ok && b != types.JavaBoolFalse {
			out = append(out, e)
		}
	}
	return makeStreamObject(out, parallel)
}

func streamMap(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.map: null argument")
	}
	streamObj, parallel, gerr := getStreamMetadata(args[0])
	if gerr != nil {
		return gerr
	}
	mapper, ok := args[1].(*object.Object)
	if !ok || mapper == nil || object.IsNull(mapper) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.map: mapper is null")
	}
	if src := getLazyStreamSource(streamObj); src != nil {
		return makeLazyStreamObject(func() (interface{}, bool, *ghelpers.GErrBlk) {
			elem, ok, errBlk := src.next()
			if errBlk != nil || !ok {
				return nil, false, errBlk
			}
			res, invoked := invokeFunctionalInterface(fs, mapper, "apply", "(Ljava/lang/Object;)Ljava/lang/Object;", elem)
			if !invoked {
				return nil, false, ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Stream.map: Function.apply not found")
			}
			if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
				return nil, false, errBlk
			}
			if res == nil {
				res = object.Null
			}
			return res, true, nil
		}, parallel)
	}
	_, elems, _, gerr := getStreamElements(streamObj)
	if gerr != nil {
		return gerr
	}
	out := make([]interface{}, len(elems))
	if parallel && len(elems) > 1 && fs != nil {
		errs := make([]*ghelpers.GErrBlk, len(elems))
		streamRunParallelIndexed(len(elems), func(idx int, workerFS *list.List) {
			res, invoked := invokeFunctionalInterface(workerFS, mapper, "apply", "(Ljava/lang/Object;)Ljava/lang/Object;", elems[idx])
			if !invoked {
				errs[idx] = ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Stream.map: Function.apply not found")
				return
			}
			if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
				errs[idx] = errBlk
				return
			}
			if res == nil {
				res = object.Null
			}
			out[idx] = res
		})
		for _, e := range errs {
			if e != nil {
				return e
			}
		}
		return makeStreamObject(out, parallel)
	}
	for i, e := range elems {
		res, invoked := invokeFunctionalInterface(fs, mapper, "apply", "(Ljava/lang/Object;)Ljava/lang/Object;", e)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Stream.map: Function.apply not found")
		}
		if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
			return errBlk
		}
		if res == nil {
			res = object.Null
		}
		out[i] = res
	}
	return makeStreamObject(out, parallel)
}

func streamFlatMap(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.flatMap: null argument")
	}
	_, elems, parallel, gerr := getStreamElements(args[0])
	if gerr != nil {
		return gerr
	}
	mapper, ok := args[1].(*object.Object)
	if !ok || mapper == nil || object.IsNull(mapper) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.flatMap: mapper is null")
	}
	var out []interface{}
	for _, e := range elems {
		res, invoked := invokeFunctionalInterface(fs, mapper, "apply", "(Ljava/lang/Object;)Ljava/lang/Object;", e)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Stream.flatMap: Function.apply not found")
		}
		if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
			return errBlk
		}
		if res == nil || object.IsNull(res) {
			continue
		}
		_, subElems, _, subErr := getStreamElements(res)
		if subErr != nil {
			return subErr
		}
		out = append(out, subElems...)
	}
	return makeStreamObject(out, parallel)
}

func streamDistinct(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.distinct: null self")
	}
	_, elems, parallel, gerr := getStreamElements(args[0])
	if gerr != nil {
		return gerr
	}
	var out []interface{}
	for _, e := range elems {
		dup := false
		for _, seen := range out {
			eq, err := listElementsEqual(e, seen, fs)
			if err != nil {
				return err
			}
			if eq {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, e)
		}
	}
	return makeStreamObject(out, parallel)
}

func streamCompareElements(a, b interface{}, comp *object.Object, fs *list.List) (int64, *ghelpers.GErrBlk) {
	if comp != nil && !object.IsNull(comp) {
		res, invoked := invokeFunctionalInterface(fs, comp, "compare", "(Ljava/lang/Object;Ljava/lang/Object;)I", a, b)
		if !invoked {
			return 0, ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Stream.sorted: Comparator.compare not found")
		}
		if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
			return 0, errBlk
		}
		if cmp, ok := ghelpers.GetInt64Val(res); ok {
			return cmp, nil
		}
		return 0, nil
	}
	// Natural ordering
	if objA, okA := a.(*object.Object); okA && objA != nil && !object.IsNull(objA) {
		if objB, okB := b.(*object.Object); okB && objB != nil && !object.IsNull(objB) {
			if object.IsStringObject(objA) && object.IsStringObject(objB) {
				sA := object.GoStringFromStringObject(objA)
				sB := object.GoStringFromStringObject(objB)
				return int64(strings.Compare(sA, sB)), nil
			}
			if res, invoked := invokeFunctionalInterface(fs, objA, "compareTo", "(Ljava/lang/Object;)I", objB); invoked {
				if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
					return 0, errBlk
				}
				if cmp, ok := ghelpers.GetInt64Val(res); ok {
					return cmp, nil
				}
			}
		}
	}
	return int64(strings.Compare(fmt.Sprint(a), fmt.Sprint(b))), nil
}

func streamSorted(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.sorted: null self")
	}
	_, elems, parallel, gerr := getStreamElements(args[0])
	if gerr != nil {
		return gerr
	}
	out := make([]interface{}, len(elems))
	copy(out, elems)
	var sortErr *ghelpers.GErrBlk
	sort.SliceStable(out, func(i, j int) bool {
		if sortErr != nil {
			return false
		}
		cmp, err := streamCompareElements(out[i], out[j], nil, fs)
		if err != nil {
			sortErr = err
			return false
		}
		return cmp < 0
	})
	if sortErr != nil {
		return sortErr
	}
	return makeStreamObject(out, parallel)
}

func streamSortedComparator(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.sorted: null argument")
	}
	_, elems, parallel, gerr := getStreamElements(args[0])
	if gerr != nil {
		return gerr
	}
	comp, ok := args[1].(*object.Object)
	if !ok || comp == nil || object.IsNull(comp) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.sorted: comparator is null")
	}
	out := make([]interface{}, len(elems))
	copy(out, elems)
	var sortErr *ghelpers.GErrBlk
	sort.SliceStable(out, func(i, j int) bool {
		if sortErr != nil {
			return false
		}
		cmp, err := streamCompareElements(out[i], out[j], comp, fs)
		if err != nil {
			sortErr = err
			return false
		}
		return cmp < 0
	})
	if sortErr != nil {
		return sortErr
	}
	return makeStreamObject(out, parallel)
}

func streamPeek(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.peek: null argument")
	}
	streamObj, parallel, gerr := getStreamMetadata(args[0])
	if gerr != nil {
		return gerr
	}
	action, ok := args[1].(*object.Object)
	if !ok || action == nil || object.IsNull(action) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.peek: action is null")
	}
	if src := getLazyStreamSource(streamObj); src != nil {
		return makeLazyStreamObject(func() (interface{}, bool, *ghelpers.GErrBlk) {
			elem, ok, errBlk := src.next()
			if errBlk != nil || !ok {
				return nil, false, errBlk
			}
			res, invoked := invokeFunctionalInterface(fs, action, "accept", "(Ljava/lang/Object;)V", elem)
			if !invoked {
				return nil, false, ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Stream.peek: Consumer.accept not found")
			}
			if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
				return nil, false, errBlk
			}
			return elem, true, nil
		}, parallel)
	}
	_, elems, _, gerr := getStreamElements(streamObj)
	if gerr != nil {
		return gerr
	}
	for _, e := range elems {
		res, invoked := invokeFunctionalInterface(fs, action, "accept", "(Ljava/lang/Object;)V", e)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Stream.peek: Consumer.accept not found")
		}
		if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
			return errBlk
		}
	}
	return makeStreamObject(elems, parallel)
}

func streamLimit(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Stream.limit: insufficient arguments")
	}
	streamObj, parallel, gerr := getStreamMetadata(params[0])
	if gerr != nil {
		return gerr
	}
	maxSize, ok := ghelpers.GetInt64Val(params[1])
	if !ok || maxSize < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Stream.limit: negative maxSize")
	}
	streamObj.ThMutex.RLock()
	field := streamObj.FieldTable[fieldStreamElements]
	streamObj.ThMutex.RUnlock()
	if src, isLazy := field.Fvalue.(*streamSource); isLazy {
		remaining := maxSize
		return makeLazyStreamObject(func() (interface{}, bool, *ghelpers.GErrBlk) {
			if remaining == 0 {
				return nil, false, nil
			}
			elem, ok, errBlk := src.next()
			if ok {
				remaining--
			}
			return elem, ok, errBlk
		}, parallel)
	}
	_, elems, _, gerr := getStreamElements(streamObj)
	if gerr != nil {
		return gerr
	}
	if int64(len(elems)) <= maxSize {
		return makeStreamObject(elems, parallel)
	}
	return makeStreamObject(elems[:maxSize], parallel)
}

func streamSkip(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Stream.skip: insufficient arguments")
	}
	streamObj, parallel, gerr := getStreamMetadata(params[0])
	if gerr != nil {
		return gerr
	}
	n, ok := ghelpers.GetInt64Val(params[1])
	if !ok || n < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Stream.skip: negative n")
	}
	streamObj.ThMutex.RLock()
	field := streamObj.FieldTable[fieldStreamElements]
	streamObj.ThMutex.RUnlock()
	if src, isLazy := field.Fvalue.(*streamSource); isLazy {
		remaining := n
		done := false
		var sticky *ghelpers.GErrBlk
		return makeLazyStreamObject(func() (interface{}, bool, *ghelpers.GErrBlk) {
			if sticky != nil {
				return nil, false, sticky
			}
			if done {
				return nil, false, nil
			}
			for remaining > 0 {
				_, ok, errBlk := src.next()
				if errBlk != nil {
					sticky = errBlk
					return nil, false, errBlk
				}
				if !ok {
					done = true
					return nil, false, nil
				}
				remaining--
			}
			elem, ok, errBlk := src.next()
			if errBlk != nil {
				sticky = errBlk
			} else if !ok {
				done = true
			}
			return elem, ok, errBlk
		}, parallel)
	}
	_, elems, _, gerr := getStreamElements(streamObj)
	if gerr != nil {
		return gerr
	}
	if n >= int64(len(elems)) {
		return makeStreamObject(nil, parallel)
	}
	return makeStreamObject(elems[n:], parallel)
}

// ---------- Terminal operations ----------

func streamForEach(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.forEach: null argument")
	}
	_, elems, _, gerr := getStreamElements(args[0])
	if gerr != nil {
		return gerr
	}
	action, ok := args[1].(*object.Object)
	if !ok || action == nil || object.IsNull(action) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.forEach: action is null")
	}
	for _, e := range elems {
		res, invoked := invokeFunctionalInterface(fs, action, "accept", "(Ljava/lang/Object;)V", e)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Stream.forEach: Consumer.accept not found")
		}
		if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
			return errBlk
		}
	}
	return nil
}

func streamCount(params []any) any {
	_, elems, _, gerr := getStreamElements(params[0])
	if gerr != nil {
		return gerr
	}
	return int64(len(elems))
}

func streamToArray(params []any) any {
	_, elems, _, gerr := getStreamElements(params[0])
	if gerr != nil {
		return gerr
	}
	arrObj := object.Make1DimRefArray("java/lang/Object", int64(len(elems)))
	arr := arrObj.FieldTable["value"].Fvalue.([]*object.Object)
	for i, e := range elems {
		if e == nil || object.IsNull(e) {
			arr[i] = object.Null
		} else if obj, ok := e.(*object.Object); ok {
			arr[i] = obj
		} else {
			arr[i] = object.Null
		}
	}
	return arrObj
}

func streamToArrayGenerator(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.toArray: null argument")
	}
	_, elems, _, gerr := getStreamElements(args[0])
	if gerr != nil {
		return gerr
	}
	gen, ok := args[1].(*object.Object)
	if !ok || gen == nil || object.IsNull(gen) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.toArray: generator is null")
	}
	res, invoked := invokeFunctionalInterface(fs, gen, "apply", "(I)Ljava/lang/Object;", int64(len(elems)))
	if !invoked {
		return streamToArray([]any{args[0]})
	}
	if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
		return errBlk
	}
	arrObj, ok := res.(*object.Object)
	if !ok || arrObj == nil || object.IsNull(arrObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.toArray: generator returned null")
	}
	if fld, exists := arrObj.FieldTable["value"]; exists {
		if arr, ok := fld.Fvalue.([]*object.Object); ok && len(arr) >= len(elems) {
			for i, e := range elems {
				if e == nil || object.IsNull(e) {
					arr[i] = object.Null
				} else if obj, ok := e.(*object.Object); ok {
					arr[i] = obj
				}
			}
		}
	}
	return arrObj
}

func streamToList(params []interface{}) interface{} {
	_, elems, _, gerr := getStreamElements(params[0])
	if gerr != nil {
		return gerr
	}
	copied := make([]interface{}, len(elems))
	copy(copied, elems)
	return object.MakePrimitiveObject("java/util/ArrayList", types.Ref, copied)
}

func streamReduce1(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.reduce: null argument")
	}
	_, elems, _, gerr := getStreamElements(args[0])
	if gerr != nil {
		return gerr
	}
	accumulator, ok := args[1].(*object.Object)
	if !ok || accumulator == nil || object.IsNull(accumulator) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.reduce: accumulator is null")
	}
	if len(elems) == 0 {
		return optionalEmpty(nil)
	}
	acc := elems[0]
	for i := 1; i < len(elems); i++ {
		res, invoked := invokeFunctionalInterface(fs, accumulator, "apply", "(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;", acc, elems[i])
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Stream.reduce: BinaryOperator.apply not found")
		}
		if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
			return errBlk
		}
		acc = res
	}
	if acc == nil || object.IsNull(acc) {
		return optionalEmpty(nil)
	}
	return object.MakePrimitiveObject(types.ClassNameOptional, types.Ref, acc)
}

func streamReduce2(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.reduce: null argument")
	}
	_, elems, _, gerr := getStreamElements(args[0])
	if gerr != nil {
		return gerr
	}
	identity := args[1]
	accumulator, ok := args[2].(*object.Object)
	if !ok || accumulator == nil || object.IsNull(accumulator) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.reduce: accumulator is null")
	}
	acc := identity
	for _, e := range elems {
		res, invoked := invokeFunctionalInterface(fs, accumulator, "apply", "(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;", acc, e)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Stream.reduce: BinaryOperator.apply not found")
		}
		if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
			return errBlk
		}
		acc = res
	}
	if acc == nil {
		return object.Null
	}
	return acc
}

func streamReduce3(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 4 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.reduce: null argument")
	}
	_, elems, _, gerr := getStreamElements(args[0])
	if gerr != nil {
		return gerr
	}
	identity := args[1]
	accumulator, ok := args[2].(*object.Object)
	if !ok || accumulator == nil || object.IsNull(accumulator) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.reduce: accumulator is null")
	}
	combiner, ok := args[3].(*object.Object)
	if !ok || combiner == nil || object.IsNull(combiner) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.reduce: combiner is null")
	}
	acc := identity
	for _, e := range elems {
		res, invoked := invokeFunctionalInterface(fs, accumulator, "apply", "(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;", acc, e)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Stream.reduce: BiFunction.apply not found")
		}
		if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
			return errBlk
		}
		acc = res
	}
	if acc == nil {
		return object.Null
	}
	return acc
}

func streamCollect3(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 4 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.collect: null argument")
	}
	_, elems, _, gerr := getStreamElements(args[0])
	if gerr != nil {
		return gerr
	}
	supplier, ok := args[1].(*object.Object)
	if !ok || supplier == nil || object.IsNull(supplier) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.collect: supplier is null")
	}
	accumulator, ok := args[2].(*object.Object)
	if !ok || accumulator == nil || object.IsNull(accumulator) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.collect: accumulator is null")
	}
	combiner, ok := args[3].(*object.Object)
	if !ok || combiner == nil || object.IsNull(combiner) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.collect: combiner is null")
	}
	container, invoked := invokeFunctionalInterface(fs, supplier, "get", "()Ljava/lang/Object;")
	if !invoked {
		return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Stream.collect: Supplier.get not found")
	}
	if errBlk, isErr := container.(*ghelpers.GErrBlk); isErr {
		return errBlk
	}
	for _, e := range elems {
		res, inv := invokeFunctionalInterface(fs, accumulator, "accept", "(Ljava/lang/Object;Ljava/lang/Object;)V", container, e)
		if !inv {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Stream.collect: BiConsumer.accept not found")
		}
		if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
			return errBlk
		}
	}
	if container == nil {
		return object.Null
	}
	return container
}

func streamAnyMatch(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.anyMatch: null argument")
	}
	streamObj, _, gerr := getStreamMetadata(args[0])
	if gerr != nil {
		return gerr
	}
	pred, ok := args[1].(*object.Object)
	if !ok || pred == nil || object.IsNull(pred) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.anyMatch: predicate is null")
	}
	if src := getLazyStreamSource(streamObj); src != nil {
		for {
			elem, ok, errBlk := src.next()
			if errBlk != nil {
				return errBlk
			}
			if !ok {
				return types.JavaBoolFalse
			}
			res, invoked := invokeFunctionalInterface(fs, pred, "test", "(Ljava/lang/Object;)Z", elem)
			if !invoked {
				return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Stream.anyMatch: Predicate.test not found")
			}
			if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
				return errBlk
			}
			if b, ok := ghelpers.GetInt64Val(res); ok && b != types.JavaBoolFalse {
				return types.JavaBoolTrue
			}
		}
	}
	_, elems, _, gerr := getStreamElements(streamObj)
	if gerr != nil {
		return gerr
	}
	for _, e := range elems {
		res, invoked := invokeFunctionalInterface(fs, pred, "test", "(Ljava/lang/Object;)Z", e)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Stream.anyMatch: Predicate.test not found")
		}
		if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
			return errBlk
		}
		if b, ok := ghelpers.GetInt64Val(res); ok && b != types.JavaBoolFalse {
			return types.JavaBoolTrue
		}
	}
	return types.JavaBoolFalse
}

func streamAllMatch(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.allMatch: null argument")
	}
	streamObj, _, gerr := getStreamMetadata(args[0])
	if gerr != nil {
		return gerr
	}
	pred, ok := args[1].(*object.Object)
	if !ok || pred == nil || object.IsNull(pred) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.allMatch: predicate is null")
	}
	if src := getLazyStreamSource(streamObj); src != nil {
		for {
			elem, ok, errBlk := src.next()
			if errBlk != nil {
				return errBlk
			}
			if !ok {
				return types.JavaBoolTrue
			}
			res, invoked := invokeFunctionalInterface(fs, pred, "test", "(Ljava/lang/Object;)Z", elem)
			if !invoked {
				return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Stream.allMatch: Predicate.test not found")
			}
			if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
				return errBlk
			}
			if b, ok := ghelpers.GetInt64Val(res); !ok || b == types.JavaBoolFalse {
				return types.JavaBoolFalse
			}
		}
	}
	_, elems, _, gerr := getStreamElements(streamObj)
	if gerr != nil {
		return gerr
	}
	for _, e := range elems {
		res, invoked := invokeFunctionalInterface(fs, pred, "test", "(Ljava/lang/Object;)Z", e)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Stream.allMatch: Predicate.test not found")
		}
		if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
			return errBlk
		}
		if b, ok := ghelpers.GetInt64Val(res); !ok || b == types.JavaBoolFalse {
			return types.JavaBoolFalse
		}
	}
	return types.JavaBoolTrue
}

func streamNoneMatch(params []interface{}) interface{} {
	res := streamAnyMatch(params)
	if _, isErr := res.(*ghelpers.GErrBlk); isErr {
		return res
	}
	if b, ok := ghelpers.GetInt64Val(res); ok && b != types.JavaBoolFalse {
		return types.JavaBoolFalse
	}
	return types.JavaBoolTrue
}

func streamFindFirst(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.findFirst: null stream")
	}
	streamObj, _, gerr := getStreamMetadata(params[0])
	if gerr != nil {
		return gerr
	}
	if src := getLazyStreamSource(streamObj); src != nil {
		elem, ok, errBlk := src.next()
		if errBlk != nil {
			return errBlk
		}
		if !ok {
			return optionalEmpty(nil)
		}
		if elem == nil || object.IsNull(elem) {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.findFirst: element is null")
		}
		return object.MakePrimitiveObject(types.ClassNameOptional, types.Ref, elem)
	}
	_, elems, _, gerr := getStreamElements(streamObj)
	if gerr != nil {
		return gerr
	}
	if len(elems) == 0 {
		return optionalEmpty(nil)
	}
	if elems[0] == nil || object.IsNull(elems[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.findFirst: element is null")
	}
	return object.MakePrimitiveObject(types.ClassNameOptional, types.Ref, elems[0])
}

func streamMin(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.min: null argument")
	}
	_, elems, _, gerr := getStreamElements(args[0])
	if gerr != nil {
		return gerr
	}
	comp, ok := args[1].(*object.Object)
	if !ok || comp == nil || object.IsNull(comp) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.min: comparator is null")
	}
	if len(elems) == 0 {
		return optionalEmpty(nil)
	}
	best := elems[0]
	for i := 1; i < len(elems); i++ {
		cmp, err := streamCompareElements(elems[i], best, comp, fs)
		if err != nil {
			return err
		}
		if cmp < 0 {
			best = elems[i]
		}
	}
	if best == nil || object.IsNull(best) {
		return optionalEmpty(nil)
	}
	return object.MakePrimitiveObject(types.ClassNameOptional, types.Ref, best)
}

func streamMax(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.max: null argument")
	}
	_, elems, _, gerr := getStreamElements(args[0])
	if gerr != nil {
		return gerr
	}
	comp, ok := args[1].(*object.Object)
	if !ok || comp == nil || object.IsNull(comp) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.max: comparator is null")
	}
	if len(elems) == 0 {
		return optionalEmpty(nil)
	}
	best := elems[0]
	for i := 1; i < len(elems); i++ {
		cmp, err := streamCompareElements(elems[i], best, comp, fs)
		if err != nil {
			return err
		}
		if cmp > 0 {
			best = elems[i]
		}
	}
	if best == nil || object.IsNull(best) {
		return optionalEmpty(nil)
	}
	return object.MakePrimitiveObject(types.ClassNameOptional, types.Ref, best)
}
