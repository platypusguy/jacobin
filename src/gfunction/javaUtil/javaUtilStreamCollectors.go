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
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
	"strings"
)

const (
	classNameCollector  = "java/util/stream/Collector"
	classNameCollectors = "java/util/stream/Collectors"
	fieldCollectorState = "collectorState"
)

const (
	collectorKindToList   = 1
	collectorKindToSet    = 2
	collectorKindToMap    = 3
	collectorKindJoining  = 4
	collectorKindCounting = 5
)

type collectorState struct {
	kind          int
	keyMapper     *object.Object
	valueMapper   *object.Object
	mergeFunction *object.Object
	mapFactory    *object.Object
	delimiter     string
	prefix        string
	suffix        string
}

// Load_Util_Stream_Collectors registers java.util.stream.Collectors and java.util.stream.Collector G-functions.
func Load_Util_Stream_Collectors() {
	ghelpers.MethodSignatures["java/util/stream/Collector.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}
	ghelpers.MethodSignatures["java/util/stream/Collectors.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/util/stream/Collectors.toList()Ljava/util/stream/Collector;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: collectorsToList}
	ghelpers.MethodSignatures["java/util/stream/Collectors.toUnmodifiableList()Ljava/util/stream/Collector;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: collectorsToList}
	ghelpers.MethodSignatures["java/util/stream/Collectors.toSet()Ljava/util/stream/Collector;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: collectorsToSet}
	ghelpers.MethodSignatures["java/util/stream/Collectors.toUnmodifiableSet()Ljava/util/stream/Collector;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: collectorsToSet}

	ghelpers.MethodSignatures["java/util/stream/Collectors.toMap(Ljava/util/function/Function;Ljava/util/function/Function;)Ljava/util/stream/Collector;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: collectorsToMap2}
	ghelpers.MethodSignatures["java/util/stream/Collectors.toMap(Ljava/util/function/Function;Ljava/util/function/Function;Ljava/util/function/BinaryOperator;)Ljava/util/stream/Collector;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: collectorsToMap3}
	ghelpers.MethodSignatures["java/util/stream/Collectors.toMap(Ljava/util/function/Function;Ljava/util/function/Function;Ljava/util/function/BinaryOperator;Ljava/util/function/Supplier;)Ljava/util/stream/Collector;"] =
		ghelpers.GMeth{ParamSlots: 4, GFunction: collectorsToMap4}

	ghelpers.MethodSignatures["java/util/stream/Collectors.joining()Ljava/util/stream/Collector;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: collectorsJoining0}
	ghelpers.MethodSignatures["java/util/stream/Collectors.joining(Ljava/lang/CharSequence;)Ljava/util/stream/Collector;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: collectorsJoining1}
	ghelpers.MethodSignatures["java/util/stream/Collectors.joining(Ljava/lang/CharSequence;Ljava/lang/CharSequence;Ljava/lang/CharSequence;)Ljava/util/stream/Collector;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: collectorsJoining3}
	ghelpers.MethodSignatures["java/util/stream/Collectors.counting()Ljava/util/stream/Collector;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: collectorsCounting}
}

func makeCollectorObject(st *collectorState) *object.Object {
	cls := classNameCollector
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable[fieldCollectorState] = object.Field{
		Ftype:  types.Ref,
		Fvalue: st,
	}
	return obj
}

func collectorsToList(_ []interface{}) interface{} {
	return makeCollectorObject(&collectorState{kind: collectorKindToList})
}

func collectorsToSet(_ []interface{}) interface{} {
	return makeCollectorObject(&collectorState{kind: collectorKindToSet})
}

func collectorsToMap2(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Collectors.toMap: null argument")
	}
	km, ok := params[0].(*object.Object)
	if !ok || km == nil || object.IsNull(km) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Collectors.toMap: keyMapper is null")
	}
	vm, ok := params[1].(*object.Object)
	if !ok || vm == nil || object.IsNull(vm) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Collectors.toMap: valueMapper is null")
	}
	return makeCollectorObject(&collectorState{
		kind:        collectorKindToMap,
		keyMapper:   km,
		valueMapper: vm,
	})
}

func collectorsToMap3(params []interface{}) interface{} {
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Collectors.toMap: null argument")
	}
	km, ok := params[0].(*object.Object)
	if !ok || km == nil || object.IsNull(km) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Collectors.toMap: keyMapper is null")
	}
	vm, ok := params[1].(*object.Object)
	if !ok || vm == nil || object.IsNull(vm) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Collectors.toMap: valueMapper is null")
	}
	mf, ok := params[2].(*object.Object)
	if !ok || mf == nil || object.IsNull(mf) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Collectors.toMap: mergeFunction is null")
	}
	return makeCollectorObject(&collectorState{
		kind:          collectorKindToMap,
		keyMapper:     km,
		valueMapper:   vm,
		mergeFunction: mf,
	})
}

func collectorsToMap4(params []interface{}) interface{} {
	if len(params) < 4 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Collectors.toMap: null argument")
	}
	km, ok := params[0].(*object.Object)
	if !ok || km == nil || object.IsNull(km) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Collectors.toMap: keyMapper is null")
	}
	vm, ok := params[1].(*object.Object)
	if !ok || vm == nil || object.IsNull(vm) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Collectors.toMap: valueMapper is null")
	}
	mf, ok := params[2].(*object.Object)
	if !ok || mf == nil || object.IsNull(mf) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Collectors.toMap: mergeFunction is null")
	}
	fac, ok := params[3].(*object.Object)
	if !ok || fac == nil || object.IsNull(fac) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Collectors.toMap: mapFactory is null")
	}
	return makeCollectorObject(&collectorState{
		kind:          collectorKindToMap,
		keyMapper:     km,
		valueMapper:   vm,
		mergeFunction: mf,
		mapFactory:    fac,
	})
}

func collectorExtractCharSequence(param interface{}, argName string) (string, *ghelpers.GErrBlk) {
	if param == nil || object.IsNull(param) {
		return "", ghelpers.GetGErrBlk(excNames.NullPointerException, "Collectors.joining: "+argName+" is null")
	}
	obj, ok := param.(*object.Object)
	if !ok || obj == nil || object.IsNull(obj) {
		return "", ghelpers.GetGErrBlk(excNames.NullPointerException, "Collectors.joining: "+argName+" is null")
	}
	if object.IsStringObject(obj) {
		return object.GoStringFromStringObject(obj), nil
	}
	if fld, exists := obj.FieldTable["value"]; exists {
		switch v := fld.Fvalue.(type) {
		case []types.JavaByte:
			return object.GoStringFromJavaByteArray(v), nil
		case []byte:
			return string(v), nil
		}
	}
	return fmt.Sprint(param), nil
}

func collectorsJoining0(_ []interface{}) interface{} {
	return makeCollectorObject(&collectorState{kind: collectorKindJoining})
}

func collectorsJoining1(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Collectors.joining: delimiter is null")
	}
	delim, gerr := collectorExtractCharSequence(params[0], "delimiter")
	if gerr != nil {
		return gerr
	}
	return makeCollectorObject(&collectorState{
		kind:      collectorKindJoining,
		delimiter: delim,
	})
}

func collectorsJoining3(params []interface{}) interface{} {
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Collectors.joining: null argument")
	}
	delim, gerr := collectorExtractCharSequence(params[0], "delimiter")
	if gerr != nil {
		return gerr
	}
	prefix, gerr := collectorExtractCharSequence(params[1], "prefix")
	if gerr != nil {
		return gerr
	}
	suffix, gerr := collectorExtractCharSequence(params[2], "suffix")
	if gerr != nil {
		return gerr
	}
	return makeCollectorObject(&collectorState{
		kind:      collectorKindJoining,
		delimiter: delim,
		prefix:    prefix,
		suffix:    suffix,
	})
}

func collectorsCounting(_ []interface{}) interface{} {
	return makeCollectorObject(&collectorState{kind: collectorKindCounting})
}

func streamCollectCollector(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.collect: null argument")
	}
	_, elems, parallel, gerr := getStreamElements(args[0])
	if gerr != nil {
		return gerr
	}
	collectorObj, ok := args[1].(*object.Object)
	if !ok || collectorObj == nil || object.IsNull(collectorObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.collect: collector is null")
	}

	collectorObj.ThMutex.RLock()
	stFld, hasState := collectorObj.FieldTable[fieldCollectorState]
	collectorObj.ThMutex.RUnlock()

	if hasState {
		if st, ok := stFld.Fvalue.(*collectorState); ok && st != nil {
			return runBuiltInCollector(fs, elems, parallel, st)
		}
	}

	// Fallback for custom Java Collector implementations
	return runCustomCollector(fs, elems, collectorObj)
}

func runBuiltInCollector(fs *list.List, elems []interface{}, parallel bool, st *collectorState) interface{} {
	switch st.kind {
	case collectorKindToList:
		copied := make([]interface{}, len(elems))
		copy(copied, elems)
		return object.MakePrimitiveObject("java/util/ArrayList", types.Ref, copied)

	case collectorKindToSet:
		setObj := object.MakeEmptyObjectWithClassName(&classNameHashSet)
		if ret := hashmapInit([]any{setObj}); ret != nil {
			return ret
		}
		for _, e := range elems {
			if ret := hashsetAdd([]any{setObj, e}); ret != nil {
				if errBlk, isErr := ret.(*ghelpers.GErrBlk); isErr {
					return errBlk
				}
			}
		}
		return setObj

	case collectorKindCounting:
		return object.MakePrimitiveObject("java/lang/Long", types.Long, int64(len(elems)))

	case collectorKindJoining:
		var sb strings.Builder
		sb.WriteString(st.prefix)
		for i, e := range elems {
			if i > 0 {
				sb.WriteString(st.delimiter)
			}
			s, gerr := collectorExtractCharSequence(e, "element")
			if gerr != nil {
				return gerr
			}
			sb.WriteString(s)
		}
		sb.WriteString(st.suffix)
		return object.StringObjectFromGoString(sb.String())

	case collectorKindToMap:
		return runToMapCollector(fs, elems, parallel, st)

	default:
		return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Stream.collect: unsupported collector kind")
	}
}

func runToMapCollector(fs *list.List, elems []interface{}, parallel bool, st *collectorState) interface{} {
	type kvPair struct {
		key interface{}
		val interface{}
		err *ghelpers.GErrBlk
	}

	pairs := make([]kvPair, len(elems))

	evalOne := func(idx int, execFS *list.List) {
		kRes, kInv := invokeFunctionalInterface(execFS, st.keyMapper, "apply", "(Ljava/lang/Object;)Ljava/lang/Object;", elems[idx])
		if !kInv {
			pairs[idx].err = ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Collectors.toMap: keyMapper.apply not found")
			return
		}
		if errBlk, isErr := kRes.(*ghelpers.GErrBlk); isErr {
			pairs[idx].err = errBlk
			return
		}
		vRes, vInv := invokeFunctionalInterface(execFS, st.valueMapper, "apply", "(Ljava/lang/Object;)Ljava/lang/Object;", elems[idx])
		if !vInv {
			pairs[idx].err = ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Collectors.toMap: valueMapper.apply not found")
			return
		}
		if errBlk, isErr := vRes.(*ghelpers.GErrBlk); isErr {
			pairs[idx].err = errBlk
			return
		}
		if vRes == nil || object.IsNull(vRes) {
			pairs[idx].err = ghelpers.GetGErrBlk(excNames.NullPointerException, "Collectors.toMap: mapped value is null")
			return
		}
		if kRes == nil {
			kRes = object.Null
		}
		pairs[idx].key = kRes
		pairs[idx].val = vRes
	}

	if parallel && len(elems) > 1 && fs != nil {
		streamRunParallelIndexed(len(elems), evalOne)
	} else {
		for i := range elems {
			evalOne(i, fs)
			if pairs[i].err != nil {
				return pairs[i].err
			}
		}
	}

	for i := range pairs {
		if pairs[i].err != nil {
			return pairs[i].err
		}
	}

	var mapObj *object.Object
	if st.mapFactory != nil && !object.IsNull(st.mapFactory) {
		mRes, inv := invokeFunctionalInterface(fs, st.mapFactory, "get", "()Ljava/lang/Object;")
		if !inv {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Collectors.toMap: mapFactory.get not found")
		}
		if errBlk, isErr := mRes.(*ghelpers.GErrBlk); isErr {
			return errBlk
		}
		mObj, ok := mRes.(*object.Object)
		if !ok || mObj == nil || object.IsNull(mObj) {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "Collectors.toMap: mapFactory returned null")
		}
		mapObj = mObj
	} else {
		mapObj = object.MakeEmptyObjectWithClassName(&classNameHashMap)
		if ret := hashmapInit([]any{mapObj}); ret != nil {
			return ret
		}
	}

	for _, p := range pairs {
		var getParams []any
		if fs != nil {
			getParams = []any{fs, mapObj, p.key}
		} else {
			getParams = []any{mapObj, p.key}
		}
		existing := mapGet(getParams)
		if errBlk, isErr := existing.(*ghelpers.GErrBlk); isErr {
			return errBlk
		}
		valToPut := p.val
		if existing != nil && !object.IsNull(existing) {
			if st.mergeFunction == nil || object.IsNull(st.mergeFunction) {
				return ghelpers.GetGErrBlk(excNames.IllegalStateException,
					fmt.Sprintf("Duplicate key %v (attempted merging values %v and %v)", p.key, existing, p.val))
			}
			merged, inv := invokeFunctionalInterface(fs, st.mergeFunction, "apply", "(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;", existing, p.val)
			if !inv {
				return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Collectors.toMap: mergeFunction.apply not found")
			}
			if errBlk, isErr := merged.(*ghelpers.GErrBlk); isErr {
				return errBlk
			}
			if merged == nil || object.IsNull(merged) {
				hmRemoveParams := []any{mapObj, p.key}
				if fs != nil {
					hmRemoveParams = []any{fs, mapObj, p.key}
				}
				if r, isErr := mapRemove(hmRemoveParams).(*ghelpers.GErrBlk); isErr {
					return r
				}
				continue
			}
			valToPut = merged
		}
		var putParams []any
		if fs != nil {
			putParams = []any{fs, mapObj, p.key, valToPut}
		} else {
			putParams = []any{mapObj, p.key, valToPut}
		}
		if ret := mapPut(putParams); ret != nil {
			if errBlk, isErr := ret.(*ghelpers.GErrBlk); isErr {
				return errBlk
			}
		}
	}

	return mapObj
}

func runCustomCollector(fs *list.List, elems []interface{}, collectorObj *object.Object) interface{} {
	suppObjRes, inv := invokeFunctionalInterface(fs, collectorObj, "supplier", "()Ljava/util/function/Supplier;")
	if !inv {
		return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Stream.collect: Collector.supplier not found")
	}
	if errBlk, isErr := suppObjRes.(*ghelpers.GErrBlk); isErr {
		return errBlk
	}
	suppObj, ok := suppObjRes.(*object.Object)
	if !ok || suppObj == nil || object.IsNull(suppObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.collect: supplier is null")
	}

	accObjRes, inv := invokeFunctionalInterface(fs, collectorObj, "accumulator", "()Ljava/util/function/BiConsumer;")
	if !inv {
		return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Stream.collect: Collector.accumulator not found")
	}
	if errBlk, isErr := accObjRes.(*ghelpers.GErrBlk); isErr {
		return errBlk
	}
	accObj, ok := accObjRes.(*object.Object)
	if !ok || accObj == nil || object.IsNull(accObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.collect: accumulator is null")
	}

	container, inv := invokeFunctionalInterface(fs, suppObj, "get", "()Ljava/lang/Object;")
	if !inv {
		return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Stream.collect: Supplier.get not found")
	}
	if errBlk, isErr := container.(*ghelpers.GErrBlk); isErr {
		return errBlk
	}

	for _, e := range elems {
		res, inv := invokeFunctionalInterface(fs, accObj, "accept", "(Ljava/lang/Object;Ljava/lang/Object;)V", container, e)
		if !inv {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "Stream.collect: BiConsumer.accept not found")
		}
		if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
			return errBlk
		}
	}

	finObjRes, inv := invokeFunctionalInterface(fs, collectorObj, "finisher", "()Ljava/util/function/Function;")
	if inv && finObjRes != nil {
		if errBlk, isErr := finObjRes.(*ghelpers.GErrBlk); isErr {
			return errBlk
		}
		if finObj, ok := finObjRes.(*object.Object); ok && finObj != nil && !object.IsNull(finObj) {
			out, inv := invokeFunctionalInterface(fs, finObj, "apply", "(Ljava/lang/Object;)Ljava/lang/Object;", container)
			if inv {
				if errBlk, isErr := out.(*ghelpers.GErrBlk); isErr {
					return errBlk
				}
				if out == nil {
					return object.Null
				}
				return out
			}
		}
	}

	if container == nil {
		return object.Null
	}
	return container
}
