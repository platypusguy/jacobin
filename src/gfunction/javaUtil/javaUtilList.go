/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2025 by  the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaUtil

import (
	"container/list"
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"math"
	"sort"
	"unicode/utf16"
	"unsafe"
)

func Load_Util_List() {

	ghelpers.MethodSignatures["java/util/List.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/util/List.add(ILjava/lang/Object;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  listAddAtIndex,
		}

	ghelpers.MethodSignatures["java/util/List.add(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  listAdd,
		}

	ghelpers.MethodSignatures["java/util/List.addAll(ILjava/util/Collection;)Z"] =
		ghelpers.GMeth{
			ParamSlots:   2,
			GFunction:    listAddAllAtIndex,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/util/List.addAll(Ljava/util/Collection;)Z"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    listAddAll,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/util/List.addFirst(Ljava/lang/Object;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  listAddFirst,
		}

	ghelpers.MethodSignatures["java/util/List.addLast(Ljava/lang/Object;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  listAddLast,
		}

	ghelpers.MethodSignatures["java/util/List.clear()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  listClear,
		}

	ghelpers.MethodSignatures["java/util/List.contains(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    listContains,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/util/List.containsAll(Ljava/util/Collection;)Z"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    listContainsAll,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/util/List.copyOf(Ljava/util/Collection;)Ljava/util/List;"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    listCopyOf,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/util/List.equals(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    listEquals,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/util/List.forEach(Ljava/util/function/Consumer;)V"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    listForEach,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/util/List.get(I)Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  listGet,
		}

	ghelpers.MethodSignatures["java/util/List.getFirst()Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  listGetFirst,
		}

	ghelpers.MethodSignatures["java/util/List.getLast()Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  listGetLast,
		}

	ghelpers.MethodSignatures["java/util/List.hashCode()I"] =
		ghelpers.GMeth{
			ParamSlots:   0,
			GFunction:    listHashCode,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/util/List.indexOf(Ljava/lang/Object;)I"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    listIndexOf,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/util/List.isEmpty()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  listIsEmpty,
		}

	ghelpers.MethodSignatures["java/util/List.iterator()Ljava/util/Iterator;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  listIterator,
		}

	ghelpers.MethodSignatures["java/util/List.lastIndexOf(Ljava/lang/Object;)I"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    listLastIndexOf,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/util/List.listIterator()Ljava/util/ListIterator;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  listListIterator,
		}

	ghelpers.MethodSignatures["java/util/List.listIterator(I)Ljava/util/ListIterator;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  listListIteratorWithIndex,
		}

	ghelpers.MethodSignatures["java/util/List.of()Ljava/util/List;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  listOf,
		}

	ghelpers.MethodSignatures["java/util/List.of(Ljava/lang/Object;)Ljava/util/List;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  listOf,
		}

	ghelpers.MethodSignatures["java/util/List.of(Ljava/lang/Object;Ljava/lang/Object;)Ljava/util/List;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  listOf,
		}

	ghelpers.MethodSignatures["java/util/List.of(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/util/List;"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  listOf,
		}

	ghelpers.MethodSignatures["java/util/List.of(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/util/List;"] =
		ghelpers.GMeth{
			ParamSlots: 4,
			GFunction:  listOf,
		}

	ghelpers.MethodSignatures["java/util/List.of(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/util/List;"] =
		ghelpers.GMeth{
			ParamSlots: 5,
			GFunction:  listOf,
		}

	ghelpers.MethodSignatures["java/util/List.of(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/util/List;"] =
		ghelpers.GMeth{
			ParamSlots: 6,
			GFunction:  listOf,
		}

	ghelpers.MethodSignatures["java/util/List.of(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/util/List;"] =
		ghelpers.GMeth{
			ParamSlots: 7,
			GFunction:  listOf,
		}

	ghelpers.MethodSignatures["java/util/List.of(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/util/List;"] =
		ghelpers.GMeth{
			ParamSlots: 8,
			GFunction:  listOf,
		}

	ghelpers.MethodSignatures["java/util/List.of(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/util/List;"] =
		ghelpers.GMeth{
			ParamSlots: 9,
			GFunction:  listOf,
		}

	ghelpers.MethodSignatures["java/util/List.of(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Ljava/util/List;"] =
		ghelpers.GMeth{
			ParamSlots: 10,
			GFunction:  listOf,
		}

	ghelpers.MethodSignatures["java/util/List.of([Ljava/lang/Object;)Ljava/util/List;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  listOfVarargs,
		}

	ghelpers.MethodSignatures["java/util/List.remove(I)Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  listRemoveAtIndex,
		}

	ghelpers.MethodSignatures["java/util/List.remove(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    listRemoveObject,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/util/List.removeAll(Ljava/util/Collection;)Z"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    listRemoveAll,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/util/List.removeFirst()Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  listRemoveFirst,
		}

	ghelpers.MethodSignatures["java/util/List.removeLast()Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  listRemoveLast,
		}

	ghelpers.MethodSignatures["java/util/List.replaceAll(Ljava/util/function/UnaryOperator;)V"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    listReplaceAll,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/util/List.retainAll(Ljava/util/Collection;)Z"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    listRetainAll,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/util/List.reversed()Ljava/util/List;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  listReversed,
		}

	ghelpers.MethodSignatures["java/util/List.set(ILjava/lang/Object;)Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  listSet,
		}

	ghelpers.MethodSignatures["java/util/List.size()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  listSize,
		}

	ghelpers.MethodSignatures["java/util/List.sort(Ljava/util/Comparator;)V"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    listSort,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/util/List.parallelStream()Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{
			ParamSlots:   0,
			NeedsContext: true,
			GFunction:    collectionParallelStream,
		}

	ghelpers.MethodSignatures["java/util/List.stream()Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{
			ParamSlots:   0,
			NeedsContext: true,
			GFunction:    collectionStream,
		}

	ghelpers.MethodSignatures["java/util/List.spliterator()Ljava/util/Spliterator;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  listSpliterator,
		}

	ghelpers.MethodSignatures["java/util/List.subList(II)Ljava/util/List;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  listSubList,
		}

	ghelpers.MethodSignatures["java/util/List.toArray()[Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  listToArray,
		}

	ghelpers.MethodSignatures["java/util/List.toArray([Ljava/lang/Object;)[Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  listToArrayTyped,
		}
}

func listSelfObject(args []interface{}, funcName string) (*object.Object, *ghelpers.GErrBlk) {
	if len(args) < 1 || args[0] == nil || object.IsNull(args[0]) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, funcName+": receiver is null")
	}
	self, ok := args[0].(*object.Object)
	if !ok {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, funcName+": invalid receiver argument")
	}
	return self, nil
}

func listGetElements(self *object.Object) ([]interface{}, *ghelpers.GErrBlk) {
	if self == nil || object.IsNull(self) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "List receiver is null")
	}
	field, exists := self.FieldTable["value"]
	if !exists {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "List storage not initialized")
	}
	switch value := field.Fvalue.(type) {
	case []interface{}:
		return value, nil
	case []*object.Object:
		var obj *object.Object
		out := make([]interface{}, 0, len(value))
		for ii := range value {
			obj = value[ii]
			out = append(out, obj)
		}
		return out, nil
	case *list.List:
		if value == nil {
			return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "List storage is null")
		}
		out := make([]interface{}, 0, value.Len())
		for el := value.Front(); el != nil; el = el.Next() {
			out = append(out, el.Value)
		}
		return out, nil
	default:
		return nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("unsupported List storage type: %T", field.Fvalue))
	}
}

func listSetElements(self *object.Object, elems []interface{}) *ghelpers.GErrBlk {
	field, exists := self.FieldTable["value"]
	if !exists {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "List storage not initialized")
	}
	switch v := field.Fvalue.(type) {
	case []*object.Object:
		self.FieldTable["value"] = object.Field{Ftype: field.Ftype, Fvalue: listToObjectSlice(elems)}
		return nil
	case []interface{}:
		self.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: elems}
		return nil
	case *list.List:
		if v == nil {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "List storage is null")
		}
		v.Init()
		for _, e := range elems {
			v.PushBack(e)
		}
		return nil
	default:
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("unsupported List storage type: %T", field.Fvalue))
	}
}

func listExtractCollectionElements(coll *object.Object, fs *list.List) ([]interface{}, *ghelpers.GErrBlk) {
	if coll == nil || object.IsNull(coll) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "Collection argument is null")
	}
	if view, err := treeSetViewFromObject(coll); err == nil {
		values, gerr := treeSetVisibleElementsWithContext(view, fs)
		if gerr != nil {
			return nil, gerr
		}
		out := make([]interface{}, len(values))
		for i, v := range values {
			out[i] = v
		}
		return out, nil
	}
	if field, ok := coll.FieldTable["bqState"]; ok {
		if st, ok := field.Fvalue.(*blockingQueueState); ok && st != nil {
			return st.snapshotElements(), nil
		}
	}
	if field, ok := coll.FieldTable["value"]; ok {
		switch values := field.Fvalue.(type) {
		case []interface{}:
			out := make([]interface{}, len(values))
			copy(out, values)
			return out, nil
		case []*object.Object:
			out := make([]interface{}, len(values))
			for i, v := range values {
				out[i] = v
			}
			return out, nil
		case *list.List:
			if values == nil {
				return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "LinkedList collection storage is null")
			}
			out := make([]interface{}, 0, values.Len())
			for el := values.Front(); el != nil; el = el.Next() {
				out = append(out, el.Value)
			}
			return out, nil
		}
	}
	if field, ok := coll.FieldTable["map"]; ok {
		if hm, ok := field.Fvalue.(types.DefHashMap); ok {
			out := make([]interface{}, 0, len(hm))
			for _, v := range hm {
				out = append(out, v)
			}
			return out, nil
		}
	}
	return nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "unsupported Collection representation")
}

func listIsNullValue(v interface{}) bool {
	if v == nil {
		return true
	}
	if obj, ok := v.(*object.Object); ok {
		return obj == nil || object.IsNull(obj)
	}
	return false
}

func isListObject(obj *object.Object) bool {
	if obj == nil || object.IsNull(obj) {
		return false
	}
	className := object.GoStringFromStringPoolIndex(obj.KlassName)
	switch className {
	case "java/util/ArrayList",
		"java/util/LinkedList",
		"java/util/Vector",
		"java/util/Stack",
		"java/util/List",
		"java/util/AbstractList",
		"java/util/Arrays$ArrayList":
		return true
	default:
		return false
	}
}

func listElementsEqual(argA, argB interface{}, fs *list.List) (bool, *ghelpers.GErrBlk) {
	if listIsNullValue(argA) || listIsNullValue(argB) {
		return listIsNullValue(argA) && listIsNullValue(argB), nil
	}
	switch a := argA.(type) {
	case *object.Object:
		bObj, ok := argB.(*object.Object)
		if !ok {
			return false, nil
		}
		if a == bObj {
			return true, nil
		}
		if object.IsStringObject(a) && object.IsStringObject(bObj) {
			return object.EqualStringObjects(a, bObj), nil
		}
		if isListObject(a) && isListObject(bObj) {
			aElems, aErr := listGetElements(a)
			bElems, bErr := listGetElements(bObj)
			if aErr == nil && bErr == nil {
				if len(aElems) != len(bElems) {
					return false, nil
				}
				for i := range aElems {
					eq, err := listElementsEqual(aElems[i], bElems[i], fs)
					if err != nil {
						return false, err
					}
					if !eq {
						return false, nil
					}
				}
				return true, nil
			}
		}
		if treeSetObjectsEqual(a, bObj) {
			return true, nil
		}
		if fs != nil {
			if res, invoked := loggingInvokeUserJavaMethod(fs, a, "equals", "(Ljava/lang/Object;)Z", bObj); invoked {
				if gerr, ok := res.(*ghelpers.GErrBlk); ok {
					return false, gerr
				}
				if bVal, ok := res.(int64); ok {
					return bVal != types.JavaBoolFalse, nil
				}
			}
		}
		return false, nil
	case int64:
		bInt, ok := argB.(int64)
		return ok && a == bInt, nil
	case float64:
		bFlt, ok := argB.(float64)
		if !ok {
			return false, nil
		}
		if math.IsNaN(a) && math.IsNaN(bFlt) {
			return true, nil
		}
		return a == bFlt, nil
	case bool:
		bBool, ok := argB.(bool)
		return ok && a == bBool, nil
	default:
		return argA == argB, nil
	}
}

func listElementHashCode(elem interface{}, fs *list.List) (int32, *ghelpers.GErrBlk) {
	if listIsNullValue(elem) {
		return 0, nil
	}
	switch v := elem.(type) {
	case *object.Object:
		if object.IsStringObject(v) {
			var h int32
			for _, u := range utf16.Encode([]rune(object.GoStringFromStringObject(v))) {
				h = 31*h + int32(u)
			}
			return h, nil
		}
		if isListObject(v) {
			subElems, err := listGetElements(v)
			if err == nil {
				return listComputeHashCode(subElems, fs)
			}
		}
		if fs != nil {
			if res, invoked := loggingInvokeUserJavaMethod(fs, v, "hashCode", "()I"); invoked {
				if gerr, ok := res.(*ghelpers.GErrBlk); ok {
					return 0, gerr
				}
				if iVal, ok := res.(int64); ok {
					return int32(iVal), nil
				}
			}
		}
		className := object.GoStringFromStringPoolIndex(v.KlassName)
		if className != "java/util/List" && className != "java/util/ArrayList" && className != "java/util/LinkedList" && className != "java/util/Vector" {
			sig := className + ".hashCode()I"
			if meth, ok := ghelpers.MethodSignatures[sig]; ok && meth.GFunction != nil {
				args := []interface{}{v}
				if meth.NeedsContext {
					args = []interface{}{fs, v}
				}
				res := meth.GFunction(args)
				if iVal, ok := res.(int64); ok {
					return int32(iVal), nil
				}
			}
		}
		if fld, ok := v.FieldTable["value"]; ok {
			switch fv := fld.Fvalue.(type) {
			case int64:
				if className == "java/lang/Long" {
					return int32(fv ^ (fv >> 32)), nil
				}
				if className == "java/lang/Boolean" {
					if fv != types.JavaBoolFalse {
						return 1231, nil
					}
					return 1237, nil
				}
				return int32(fv), nil
			case bool:
				if fv {
					return 1231, nil
				}
				return 1237, nil
			case float64:
				if className == "java/lang/Float" {
					return int32(math.Float32bits(float32(fv))), nil
				}
				bits := math.Float64bits(fv)
				return int32(bits ^ (bits >> 32)), nil
			}
		}
		ptr := uintptr(unsafe.Pointer(v))
		return int32(ptr ^ (ptr >> 32)), nil
	case int64:
		return int32(v), nil
	case bool:
		if v {
			return 1231, nil
		}
		return 1237, nil
	case float64:
		bits := math.Float64bits(v)
		return int32(bits ^ (bits >> 32)), nil
	default:
		return 0, nil
	}
}

func listComputeHashCode(elems []interface{}, fs *list.List) (int32, *ghelpers.GErrBlk) {
	var hashCode int32 = 1
	for _, e := range elems {
		eh, err := listElementHashCode(e, fs)
		if err != nil {
			return 0, err
		}
		hashCode = 31*hashCode + eh
	}
	return hashCode, nil
}

func listInvokeFunctionalMethod(fs *list.List, target *object.Object, methodName, methodDesc string, arg interface{}) (interface{}, bool) {
	if fs != nil {
		global := globals.GetGlobalRef()
		if global != nil && global.FuncRunJavaFromG != nil {
			if res, invoked := loggingInvokeUserJavaMethod(fs, target, methodName, methodDesc, arg); invoked {
				return res, true
			}
		}
	}
	className := object.GoStringFromStringPoolIndex(target.KlassName)
	sig := className + "." + methodName + methodDesc
	if meth, ok := ghelpers.MethodSignatures[sig]; ok && meth.GFunction != nil {
		callArgs := []interface{}{target, arg}
		if meth.NeedsContext {
			callArgs = []interface{}{fs, target, arg}
		}
		return meth.GFunction(callArgs), true
	}
	return nil, false
}

func listAdd(params []interface{}) interface{} {
	self, gerr := listSelfObject(params, "listAdd")
	if gerr != nil {
		return gerr
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listAdd: missing element argument")
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	elems = append(elems, params[1])
	if gerr = listSetElements(self, elems); gerr != nil {
		return gerr
	}
	return types.JavaBoolTrue
}

func listAddAtIndex(params []interface{}) interface{} {
	self, gerr := listSelfObject(params, "listAddAtIndex")
	if gerr != nil {
		return gerr
	}
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listAddAtIndex: missing arguments")
	}
	index, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listAddAtIndex: invalid index argument")
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	if index < 0 || index > int64(len(elems)) {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, fmt.Sprintf("Index: %d, Size: %d", index, len(elems)))
	}
	elems = append(elems, nil)
	copy(elems[index+1:], elems[index:])
	elems[index] = params[2]
	if gerr = listSetElements(self, elems); gerr != nil {
		return gerr
	}
	return nil
}

func listAddAll(params []interface{}) interface{} {
	fs, args := loggingExtractFsAndArgs(params)
	self, gerr := listSelfObject(args, "listAddAll")
	if gerr != nil {
		return gerr
	}
	if len(args) < 2 || args[1] == nil || object.IsNull(args[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "listAddAll: collection is null")
	}
	coll, ok := args[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listAddAll: invalid collection argument")
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	toAdd, gerr := listExtractCollectionElements(coll, fs)
	if gerr != nil {
		return gerr
	}
	if len(toAdd) == 0 {
		return types.JavaBoolFalse
	}
	elems = append(elems, toAdd...)
	if gerr = listSetElements(self, elems); gerr != nil {
		return gerr
	}
	return types.JavaBoolTrue
}

func listAddAllAtIndex(params []interface{}) interface{} {
	fs, args := loggingExtractFsAndArgs(params)
	self, gerr := listSelfObject(args, "listAddAllAtIndex")
	if gerr != nil {
		return gerr
	}
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listAddAllAtIndex: missing arguments")
	}
	index, ok := ghelpers.GetInt64Val(args[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listAddAllAtIndex: invalid index argument")
	}
	if args[2] == nil || object.IsNull(args[2]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "listAddAllAtIndex: collection is null")
	}
	coll, ok := args[2].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listAddAllAtIndex: invalid collection argument")
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	if index < 0 || index > int64(len(elems)) {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, fmt.Sprintf("Index: %d, Size: %d", index, len(elems)))
	}
	toAdd, gerr := listExtractCollectionElements(coll, fs)
	if gerr != nil {
		return gerr
	}
	if len(toAdd) == 0 {
		return types.JavaBoolFalse
	}
	idx := int(index)
	result := make([]interface{}, 0, len(elems)+len(toAdd))
	result = append(result, elems[:idx]...)
	result = append(result, toAdd...)
	result = append(result, elems[idx:]...)
	if gerr = listSetElements(self, result); gerr != nil {
		return gerr
	}
	return types.JavaBoolTrue
}

func listAddFirst(params []interface{}) interface{} {
	self, gerr := listSelfObject(params, "listAddFirst")
	if gerr != nil {
		return gerr
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listAddFirst: missing element argument")
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	elems = append(elems, nil)
	copy(elems[1:], elems[0:])
	elems[0] = params[1]
	if gerr = listSetElements(self, elems); gerr != nil {
		return gerr
	}
	return nil
}

func listAddLast(params []interface{}) interface{} {
	self, gerr := listSelfObject(params, "listAddLast")
	if gerr != nil {
		return gerr
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listAddLast: missing element argument")
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	elems = append(elems, params[1])
	if gerr = listSetElements(self, elems); gerr != nil {
		return gerr
	}
	return nil
}

func listClear(params []interface{}) interface{} {
	self, gerr := listSelfObject(params, "listClear")
	if gerr != nil {
		return gerr
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	elems = elems[:0]
	if gerr = listSetElements(self, elems); gerr != nil {
		return gerr
	}
	return nil
}

func listContains(params []interface{}) interface{} {
	res := listIndexOf(params)
	if _, ok := res.(*ghelpers.GErrBlk); ok {
		return res
	}
	if idx, ok := res.(int64); ok && idx >= 0 {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func listContainsAll(params []interface{}) interface{} {
	fs, args := loggingExtractFsAndArgs(params)
	self, gerr := listSelfObject(args, "listContainsAll")
	if gerr != nil {
		return gerr
	}
	if len(args) < 2 || args[1] == nil || object.IsNull(args[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "listContainsAll: collection is null")
	}
	coll, ok := args[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listContainsAll: invalid collection argument")
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	targets, gerr := listExtractCollectionElements(coll, fs)
	if gerr != nil {
		return gerr
	}
	for _, target := range targets {
		found := false
		for _, e := range elems {
			eq, err := listElementsEqual(target, e, fs)
			if err != nil {
				return err
			}
			if eq {
				found = true
				break
			}
		}
		if !found {
			return types.JavaBoolFalse
		}
	}
	return types.JavaBoolTrue
}

func listCopyOf(params []interface{}) interface{} {
	fs, args := loggingExtractFsAndArgs(params)
	if len(args) < 1 || args[0] == nil || object.IsNull(args[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "List.copyOf: collection is null")
	}
	coll, ok := args[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "List.copyOf: invalid collection argument")
	}
	elems, gerr := listExtractCollectionElements(coll, fs)
	if gerr != nil {
		return gerr
	}
	for _, e := range elems {
		if listIsNullValue(e) {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "List.copyOf: null element")
		}
	}
	copied := make([]interface{}, len(elems))
	copy(copied, elems)
	return object.MakePrimitiveObject("java/util/ArrayList", types.Ref, copied)
}

func listEquals(params []interface{}) interface{} {
	fs, args := loggingExtractFsAndArgs(params)
	self, gerr := listSelfObject(args, "listEquals")
	if gerr != nil {
		return gerr
	}
	if len(args) < 2 || listIsNullValue(args[1]) {
		return types.JavaBoolFalse
	}
	other, ok := args[1].(*object.Object)
	if !ok {
		return types.JavaBoolFalse
	}
	if self == other {
		return types.JavaBoolTrue
	}
	if !isListObject(other) {
		return types.JavaBoolFalse
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	otherElems, gerr := listGetElements(other)
	if gerr != nil {
		return types.JavaBoolFalse
	}
	if len(elems) != len(otherElems) {
		return types.JavaBoolFalse
	}
	for i := range elems {
		eq, err := listElementsEqual(elems[i], otherElems[i], fs)
		if err != nil {
			return err
		}
		if !eq {
			return types.JavaBoolFalse
		}
	}
	return types.JavaBoolTrue
}

func listForEach(params []interface{}) interface{} {
	fs, args := loggingExtractFsAndArgs(params)
	self, gerr := listSelfObject(args, "listForEach")
	if gerr != nil {
		return gerr
	}
	if len(args) < 2 || args[1] == nil || object.IsNull(args[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "List.forEach: action is null")
	}
	action, ok := args[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "List.forEach: invalid Consumer argument")
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	for _, e := range elems {
		res, invoked := listInvokeFunctionalMethod(fs, action, "accept", "(Ljava/lang/Object;)V", e)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "List.forEach: Consumer.accept implementation not found")
		}
		if gerr, ok := res.(*ghelpers.GErrBlk); ok {
			return gerr
		}
	}
	return nil
}

func listGet(params []interface{}) interface{} {
	self, gerr := listSelfObject(params, "listGet")
	if gerr != nil {
		return gerr
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listGet: missing index argument")
	}
	index, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listGet: invalid index argument")
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	if index < 0 || index >= int64(len(elems)) {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, fmt.Sprintf("Index: %d, Size: %d", index, len(elems)))
	}
	return elems[index]
}

func listGetFirst(params []interface{}) interface{} {
	self, gerr := listSelfObject(params, "listGetFirst")
	if gerr != nil {
		return gerr
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	if len(elems) == 0 {
		return ghelpers.GetGErrBlk(excNames.NoSuchElementException, "List.getFirst: list is empty")
	}
	return elems[0]
}

func listGetLast(params []interface{}) interface{} {
	self, gerr := listSelfObject(params, "listGetLast")
	if gerr != nil {
		return gerr
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	if len(elems) == 0 {
		return ghelpers.GetGErrBlk(excNames.NoSuchElementException, "List.getLast: list is empty")
	}
	return elems[len(elems)-1]
}

func listHashCode(params []interface{}) interface{} {
	fs, args := loggingExtractFsAndArgs(params)
	self, gerr := listSelfObject(args, "listHashCode")
	if gerr != nil {
		return gerr
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	h, gerr := listComputeHashCode(elems, fs)
	if gerr != nil {
		return gerr
	}
	return int64(h)
}

func listIndexOf(params []interface{}) interface{} {
	fs, args := loggingExtractFsAndArgs(params)
	self, gerr := listSelfObject(args, "listIndexOf")
	if gerr != nil {
		return gerr
	}
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listIndexOf: missing target argument")
	}
	target := args[1]
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	for i, e := range elems {
		eq, err := listElementsEqual(target, e, fs)
		if err != nil {
			return err
		}
		if eq {
			return int64(i)
		}
	}
	return int64(-1)
}

func listIsEmpty(params []interface{}) interface{} {
	self, gerr := listSelfObject(params, "listIsEmpty")
	if gerr != nil {
		return gerr
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	if len(elems) == 0 {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func listIterator(params []interface{}) interface{} {
	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listIterator: Invalid self argument")
	}
	return NewIterator(self)
}

func listLastIndexOf(params []interface{}) interface{} {
	fs, args := loggingExtractFsAndArgs(params)
	self, gerr := listSelfObject(args, "listLastIndexOf")
	if gerr != nil {
		return gerr
	}
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listLastIndexOf: missing target argument")
	}
	target := args[1]
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	for i := len(elems) - 1; i >= 0; i-- {
		eq, err := listElementsEqual(target, elems[i], fs)
		if err != nil {
			return err
		}
		if eq {
			return int64(i)
		}
	}
	return int64(-1)
}

func listListIterator(params []interface{}) interface{} {
	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listIterator: Invalid self argument")
	}
	return NewListIterator(self, 0)
}

func listListIteratorWithIndex(params []interface{}) interface{} {
	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listIterator: Invalid self argument")
	}
	index, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listIterator: Invalid index argument")
	}
	return NewListIterator(self, int(index))
}

func listOf(params []interface{}) interface{} {
	// Java List.of(...) returns an unmodifiable list.
	// In Java, List.of(...) also forbids null elements.
	for _, p := range params {
		if p == nil || p == object.Null {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "List.of: null element")
		}
	}

	// We'll return an ArrayList for now as a minimal implementation.
	// Copy params to a new slice to ensure it's independent.
	list := make([]interface{}, len(params))
	copy(list, params)

	listObj := object.MakePrimitiveObject("java/util/ArrayList", types.Ref, list)
	return listObj
}

func listOfVarargs(params []interface{}) interface{} {
	if len(params) == 0 {
		return listOf([]interface{}{})
	}

	arrayObj, ok := params[0].(*object.Object)
	if !ok || arrayObj == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "List.of: array is null")
	}

	field, ok := arrayObj.FieldTable["value"]
	if !ok {
		return listOf([]interface{}{})
	}

	// Reference arrays store elements as []*object.Object
	elements, ok := field.Fvalue.([]*object.Object)
	if !ok {
		// Try []interface{} just in case
		elements2, ok2 := field.Fvalue.([]interface{})
		if !ok2 {
			return listOf([]interface{}{})
		}
		return listOf(elements2)
	}

	// Convert []*object.Object to []interface{}
	ifaceElements := make([]interface{}, len(elements))
	for i, e := range elements {
		ifaceElements[i] = e
	}

	return listOf(ifaceElements)
}

func listRemoveAtIndex(params []interface{}) interface{} {
	self, gerr := listSelfObject(params, "listRemoveAtIndex")
	if gerr != nil {
		return gerr
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listRemoveAtIndex: missing index argument")
	}
	index, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listRemoveAtIndex: invalid index argument")
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	if index < 0 || index >= int64(len(elems)) {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, fmt.Sprintf("Index: %d, Size: %d", index, len(elems)))
	}
	oldVal := elems[index]
	elems = append(elems[:index], elems[index+1:]...)
	if gerr = listSetElements(self, elems); gerr != nil {
		return gerr
	}
	return oldVal
}

func listRemoveObject(params []interface{}) interface{} {
	fs, args := loggingExtractFsAndArgs(params)
	self, gerr := listSelfObject(args, "listRemoveObject")
	if gerr != nil {
		return gerr
	}
	if len(args) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listRemoveObject: missing target argument")
	}
	target := args[1]
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	for i, e := range elems {
		eq, err := listElementsEqual(target, e, fs)
		if err != nil {
			return err
		}
		if eq {
			elems = append(elems[:i], elems[i+1:]...)
			if gerr = listSetElements(self, elems); gerr != nil {
				return gerr
			}
			return types.JavaBoolTrue
		}
	}
	return types.JavaBoolFalse
}

func listRemoveAll(params []interface{}) interface{} {
	fs, args := loggingExtractFsAndArgs(params)
	self, gerr := listSelfObject(args, "listRemoveAll")
	if gerr != nil {
		return gerr
	}
	if len(args) < 2 || args[1] == nil || object.IsNull(args[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "listRemoveAll: collection is null")
	}
	coll, ok := args[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listRemoveAll: invalid collection argument")
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	targets, gerr := listExtractCollectionElements(coll, fs)
	if gerr != nil {
		return gerr
	}
	kept := make([]interface{}, 0, len(elems))
	changed := false
	for _, e := range elems {
		remove := false
		for _, t := range targets {
			eq, err := listElementsEqual(e, t, fs)
			if err != nil {
				return err
			}
			if eq {
				remove = true
				break
			}
		}
		if remove {
			changed = true
		} else {
			kept = append(kept, e)
		}
	}
	if changed {
		if gerr = listSetElements(self, kept); gerr != nil {
			return gerr
		}
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func listRemoveFirst(params []interface{}) interface{} {
	self, gerr := listSelfObject(params, "listRemoveFirst")
	if gerr != nil {
		return gerr
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	if len(elems) == 0 {
		return ghelpers.GetGErrBlk(excNames.NoSuchElementException, "List.removeFirst: list is empty")
	}
	first := elems[0]
	elems = elems[1:]
	if gerr = listSetElements(self, elems); gerr != nil {
		return gerr
	}
	return first
}

func listRemoveLast(params []interface{}) interface{} {
	self, gerr := listSelfObject(params, "listRemoveLast")
	if gerr != nil {
		return gerr
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	if len(elems) == 0 {
		return ghelpers.GetGErrBlk(excNames.NoSuchElementException, "List.removeLast: list is empty")
	}
	last := elems[len(elems)-1]
	elems = elems[:len(elems)-1]
	if gerr = listSetElements(self, elems); gerr != nil {
		return gerr
	}
	return last
}

func listReplaceAll(params []interface{}) interface{} {
	fs, args := loggingExtractFsAndArgs(params)
	self, gerr := listSelfObject(args, "listReplaceAll")
	if gerr != nil {
		return gerr
	}
	if len(args) < 2 || args[1] == nil || object.IsNull(args[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "List.replaceAll: operator is null")
	}
	operator, ok := args[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "List.replaceAll: invalid UnaryOperator argument")
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	for i, e := range elems {
		res, invoked := listInvokeFunctionalMethod(fs, operator, "apply", "(Ljava/lang/Object;)Ljava/lang/Object;", e)
		if !invoked {
			return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "List.replaceAll: UnaryOperator.apply implementation not found")
		}
		if gerr, ok := res.(*ghelpers.GErrBlk); ok {
			return gerr
		}
		elems[i] = res
	}
	if gerr = listSetElements(self, elems); gerr != nil {
		return gerr
	}
	return nil
}

func listRetainAll(params []interface{}) interface{} {
	fs, args := loggingExtractFsAndArgs(params)
	self, gerr := listSelfObject(args, "listRetainAll")
	if gerr != nil {
		return gerr
	}
	if len(args) < 2 || args[1] == nil || object.IsNull(args[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "listRetainAll: collection is null")
	}
	coll, ok := args[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listRetainAll: invalid collection argument")
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	targets, gerr := listExtractCollectionElements(coll, fs)
	if gerr != nil {
		return gerr
	}
	kept := make([]interface{}, 0, len(elems))
	changed := false
	for _, e := range elems {
		keep := false
		for _, t := range targets {
			eq, err := listElementsEqual(e, t, fs)
			if err != nil {
				return err
			}
			if eq {
				keep = true
				break
			}
		}
		if keep {
			kept = append(kept, e)
		} else {
			changed = true
		}
	}
	if changed {
		if gerr = listSetElements(self, kept); gerr != nil {
			return gerr
		}
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func listReversed(params []interface{}) interface{} {
	self, gerr := listSelfObject(params, "listReversed")
	if gerr != nil {
		return gerr
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	n := len(elems)
	rev := make([]interface{}, n)
	for i := 0; i < n; i++ {
		rev[i] = elems[n-1-i]
	}
	return object.MakePrimitiveObject("java/util/ArrayList", types.Ref, rev)
}

func listSet(params []interface{}) interface{} {
	self, gerr := listSelfObject(params, "listSet")
	if gerr != nil {
		return gerr
	}
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listSet: missing arguments")
	}
	index, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listSet: invalid index argument")
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	if index < 0 || index >= int64(len(elems)) {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, fmt.Sprintf("Index: %d, Size: %d", index, len(elems)))
	}
	oldVal := elems[index]
	elems[index] = params[2]
	if gerr = listSetElements(self, elems); gerr != nil {
		return gerr
	}
	return oldVal
}

func listSize(params []interface{}) interface{} {
	self, gerr := listSelfObject(params, "listSize")
	if gerr != nil {
		return gerr
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	return int64(len(elems))
}

func listSort(params []interface{}) interface{} {
	fs, args := loggingExtractFsAndArgs(params)
	self, gerr := listSelfObject(args, "listSort")
	if gerr != nil {
		return gerr
	}
	var comparator *object.Object
	if len(args) > 1 && args[1] != nil && !object.IsNull(args[1]) {
		comp, ok := args[1].(*object.Object)
		if !ok {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "List.sort: invalid Comparator argument")
		}
		comparator = comp
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	if len(elems) <= 1 {
		return nil
	}

	var sortErr *ghelpers.GErrBlk
	sort.SliceStable(elems, func(i, j int) bool {
		if sortErr != nil {
			return false
		}
		var leftObj, rightObj *object.Object
		if elems[i] == nil {
			leftObj = object.Null
		} else if o, ok := elems[i].(*object.Object); ok {
			leftObj = o
		} else {
			sortErr = ghelpers.GetGErrBlk(excNames.ClassCastException, "List.sort: element is not an Object")
			return false
		}
		if elems[j] == nil {
			rightObj = object.Null
		} else if o, ok := elems[j].(*object.Object); ok {
			rightObj = o
		} else {
			sortErr = ghelpers.GetGErrBlk(excNames.ClassCastException, "List.sort: element is not an Object")
			return false
		}
		cmp, err := treeSetCompareJava(comparator, leftObj, rightObj, fs)
		if err != nil {
			sortErr = err
			return false
		}
		return cmp < 0
	})
	if sortErr != nil {
		return sortErr
	}
	if gerr = listSetElements(self, elems); gerr != nil {
		return gerr
	}
	return nil
}

func listSpliterator(params []interface{}) interface{} {
	self, gerr := listSelfObject(params, "listSpliterator")
	if gerr != nil {
		return gerr
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	spliteratorClassName := "java/util/Spliterator"
	sp := object.MakeEmptyObjectWithClassName(&spliteratorClassName)
	sp.FieldTable["collection"] = object.Field{Ftype: types.NonArrayObject, Fvalue: self}
	sp.FieldTable["index"] = object.Field{Ftype: types.Int, Fvalue: int64(0)}
	sp.FieldTable["fence"] = object.Field{Ftype: types.Int, Fvalue: int64(len(elems))}
	// ORDERED (0x10) | SIZED (0x40) | SUBSIZED (0x4000)
	sp.FieldTable["characteristics"] = object.Field{Ftype: types.Int, Fvalue: int64(0x4050)}
	return sp
}

func listSubList(params []interface{}) interface{} {
	self, gerr := listSelfObject(params, "listSubList")
	if gerr != nil {
		return gerr
	}
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listSubList: missing index arguments")
	}
	fromIndex, ok1 := ghelpers.GetInt64Val(params[1])
	toIndex, ok2 := ghelpers.GetInt64Val(params[2])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listSubList: invalid index argument")
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	if fromIndex < 0 || toIndex > int64(len(elems)) {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, fmt.Sprintf("fromIndex: %d, toIndex: %d, size: %d", fromIndex, toIndex, len(elems)))
	}
	if fromIndex > toIndex {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("fromIndex(%d) > toIndex(%d)", fromIndex, toIndex))
	}
	sub := make([]interface{}, toIndex-fromIndex)
	copy(sub, elems[fromIndex:toIndex])
	return object.MakePrimitiveObject("java/util/ArrayList", types.Ref, sub)
}

func listToObjectSlice(elems []interface{}) []*object.Object {
	out := make([]*object.Object, len(elems))
	for i, e := range elems {
		if listIsNullValue(e) {
			out[i] = object.Null
		} else if obj, ok := e.(*object.Object); ok {
			out[i] = obj
		} else {
			out[i] = object.Null
		}
	}
	return out
}

func listToArray(params []interface{}) interface{} {
	self, gerr := listSelfObject(params, "listToArray")
	if gerr != nil {
		return gerr
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	arr := listToObjectSlice(elems)
	return object.MakePrimitiveObject(types.ObjectArrayClassName, types.ObjectArrayClassName, arr)
}

func listToArrayTyped(params []interface{}) interface{} {
	self, gerr := listSelfObject(params, "listToArrayTyped")
	if gerr != nil {
		return gerr
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "List.toArray: target array is null")
	}
	targetArray, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "List.toArray: invalid target array argument")
	}
	elems, gerr := listGetElements(self)
	if gerr != nil {
		return gerr
	}
	targetClassName := object.GoStringFromStringPoolIndex(targetArray.KlassName)
	if field, exists := targetArray.FieldTable["value"]; exists {
		switch dst := field.Fvalue.(type) {
		case []*object.Object:
			if len(dst) >= len(elems) {
				for i, e := range elems {
					if listIsNullValue(e) {
						dst[i] = object.Null
					} else if obj, ok := e.(*object.Object); ok {
						dst[i] = obj
					} else {
						dst[i] = object.Null
					}
				}
				if len(dst) > len(elems) {
					dst[len(elems)] = object.Null
				}
				return targetArray
			}
		case []interface{}:
			if len(dst) >= len(elems) {
				copy(dst, elems)
				if len(dst) > len(elems) {
					dst[len(elems)] = object.Null
				}
				return targetArray
			}
		}
	}
	arr := listToObjectSlice(elems)
	return object.MakePrimitiveObject(targetClassName, targetClassName, arr)
}
