/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2023 by  the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaUtil

import (
	"container/list"
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/stringPool"
	"jacobin/src/types"
)

var classNameHashMap = "java/util/HashMap"
var classNameHashSet = "java/util/HashSet"
var fieldNameMap = "map"
var fieldNameObjBuckets = "$objBuckets"

func Load_Util_Hash_Map() {

	ghelpers.MethodSignatures["java/util/HashMap.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/util/HashMap.<init>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  hashmapInit,
		}

	ghelpers.MethodSignatures["java/util/HashMap.<init>(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  hashmapInit,
		}

	ghelpers.MethodSignatures["java/util/HashMap.<init>(IF)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  hashmapInit,
		}

	ghelpers.MethodSignatures["java/util/HashMap.<init>(Ljava/util/Map;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/util/HashMap.clear()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  hashmapInit,
		}

	ghelpers.MethodSignatures["java/util/HashMap.clone()Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  hashmapInit,
		}

	ghelpers.MethodSignatures["java/util/HashMap.compute(Ljava/lang/Object;Ljava/util/function/BiFunction;)Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/util/HashMap.computeIfAbsent(Ljava/lang/Object;Ljava/util/function/Function;)Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/util/HashMap.computeIfPresent(Ljava/lang/Object;Ljava/util/function/BiFunction;)Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/util/HashMap.containsKey(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			NeedsContext: true,
			GFunction:    hashmapContainsKey,
		}

	ghelpers.MethodSignatures["java/util/HashMap.containsValue(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/util/HashMap.equals(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/util/HashMap.entrySet()Ljava/util/Set;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  mapEntrySet,
		}

	ghelpers.MethodSignatures["java/util/HashMap.forEach(Ljava/util/function/BiConsumer;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/util/HashMap.get(Ljava/lang/Object;)Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			NeedsContext: true,
			GFunction:    hashmapGet,
		}

	ghelpers.MethodSignatures["java/util/HashMap.getOrDefault(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots:   2,
			NeedsContext: true,
			GFunction:    hashmapGetOrDefault,
		}

	ghelpers.MethodSignatures["java/util/HashMap.hashCode()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/util/HashMap.isEmpty()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  hashmapIsEmpty,
		}

	ghelpers.MethodSignatures["java/util/HashMap.iterator()Ljava/util/Iterator;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  setIterator,
		}

	ghelpers.MethodSignatures["java/util/HashMap.keySet()Ljava/util/Set;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  mapKeySet,
		}

	ghelpers.MethodSignatures["java/util/HashMap.merge(Ljava/lang/Object;Ljava/lang/Object;Ljava/util/function/BiFunction;)Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/util/HashMap.newHashMap(I)Ljava/util/HashMap;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  hashmapInit,
		}

	ghelpers.MethodSignatures["java/util/HashMap.put(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots:   2,
			NeedsContext: true,
			GFunction:    hashmapPut,
		}

	ghelpers.MethodSignatures["java/util/HashMap.putAll(Ljava/util/Map;)V"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			NeedsContext: true,
			GFunction:    hashmapPutAll,
		}

	ghelpers.MethodSignatures["java/util/HashMap.putIfAbsent(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/util/HashMap.remove(Ljava/lang/Object;)Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			NeedsContext: true,
			GFunction:    hashmapRemove,
		}

	ghelpers.MethodSignatures["java/util/HashMap.remove(Ljava/lang/Object;Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/util/HashMap.replace(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/util/HashMap.replace(Ljava/lang/Object;Ljava/lang/Object;Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/util/HashMap.replaceAll(Ljava/util/function/BiFunction;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/util/HashMap.size()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  hashmapSize,
		}

	ghelpers.MethodSignatures["java/util/HashMap.values()Ljava/util/Collection;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  mapValues,
		}

	ghelpers.MethodSignatures["java/util/HashMap.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.TrapFunction,
		}

}

// Initialise a hash map object to an empty state.
func hashmapInit(params []interface{}) interface{} {
	nilMap := make(types.DefHashMap)
	obj := params[0].(*object.Object)
	if obj.KlassName == 0 || obj.KlassName == types.InvalidStringIndex {
		obj.KlassName = object.StringPoolIndexFromGoString(classNameHashMap)
	}
	fld := obj.FieldTable[fieldNameMap]
	fld.Ftype = types.Ref
	fld.Fvalue = nilMap
	obj.FieldTable[fieldNameMap] = fld
	delete(obj.FieldTable, fieldNameObjBuckets)
	return nil
}

// An internal function to extract the HashMap key field value.
func _getKey(param interface{}) (interface{}, bool) {
	if param == object.Null {
		return object.Null, true
	}
	keyObj, ok := param.(*object.Object)
	if !ok || keyObj == nil {
		errMsg := "HashMap:_getKey: Key parameter is not an object"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg), false
	}
	if object.IsNull(keyObj) {
		return object.Null, true
	}
	if object.IsStringObject(keyObj) {
		return object.GoStringFromStringObject(keyObj), true
	}
	if fld, exists := keyObj.FieldTable[fieldNameValue]; exists {
		switch fld.Fvalue.(type) {
		case int64, float64:
			return fld.Fvalue, true
		}
	}
	return keyObj, true
}

func hmIsCustomObjKey(key interface{}) (*object.Object, bool) {
	keyObj, isObj := key.(*object.Object)
	if !isObj || object.IsNull(keyObj) {
		return nil, false
	}
	return keyObj, true
}

func hmObjectHashCode(fs *list.List, obj *object.Object) int32 {
	if obj == nil || object.IsNull(obj) {
		return 0
	}
	if fs != nil {
		if res, invoked := fjtInvokeUserJavaMethod(fs, obj, "hashCode", "()I"); invoked {
			if h, ok := res.(int64); ok {
				return int32(h)
			}
		}
	}
	return int32(obj.Mark.Hash)
}

func hmObjectEquals(fs *list.List, existing, candidate *object.Object) bool {
	if existing == candidate {
		return true
	}
	if existing == nil || candidate == nil || object.IsNull(existing) || object.IsNull(candidate) {
		return false
	}
	if fs != nil {
		if res, invoked := fjtInvokeUserJavaMethod(fs, existing, "equals", "(Ljava/lang/Object;)Z", candidate); invoked {
			if b, ok := res.(int64); ok {
				return b != types.JavaBoolFalse
			}
		}
	}
	return false
}

func hmFindCanonicalObjKey(this *object.Object, fs *list.List, keyObj *object.Object) (*object.Object, int32, bool) {
	h := hmObjectHashCode(fs, keyObj)
	fld, exists := this.FieldTable[fieldNameObjBuckets]
	if !exists {
		return nil, h, false
	}
	buckets, ok := fld.Fvalue.(map[int32][]*object.Object)
	if !ok || buckets == nil {
		return nil, h, false
	}
	for _, existing := range buckets[h] {
		if hmObjectEquals(fs, existing, keyObj) {
			return existing, h, true
		}
	}
	return nil, h, false
}

func hmPutObjectKey(this *object.Object, hm types.DefHashMap, fs *list.List, keyObj *object.Object, value interface{}) interface{} {
	if canonical, h, found := hmFindCanonicalObjKey(this, fs, keyObj); found {
		prev, exists := hm[canonical]
		hm[canonical] = value
		if !exists {
			return object.Null
		}
		return prev
	} else {
		var buckets map[int32][]*object.Object
		if fld, exists := this.FieldTable[fieldNameObjBuckets]; exists {
			buckets, _ = fld.Fvalue.(map[int32][]*object.Object)
		}
		if buckets == nil {
			buckets = make(map[int32][]*object.Object)
			this.FieldTable[fieldNameObjBuckets] = object.Field{Ftype: types.Ref, Fvalue: buckets}
		}
		buckets[h] = append(buckets[h], keyObj)
		hm[keyObj] = value
		return object.Null
	}
}

func hmRemoveObjectKey(this *object.Object, hm types.DefHashMap, fs *list.List, keyObj *object.Object) interface{} {
	canonical, h, found := hmFindCanonicalObjKey(this, fs, keyObj)
	if !found {
		return object.Null
	}
	prev, exists := hm[canonical]
	delete(hm, canonical)
	if fld, ok := this.FieldTable[fieldNameObjBuckets]; ok {
		if buckets, ok := fld.Fvalue.(map[int32][]*object.Object); ok && buckets != nil {
			bucket := buckets[h]
			for i, existing := range bucket {
				if existing == canonical {
					bucket[i] = bucket[len(bucket)-1]
					bucket[len(bucket)-1] = nil
					bucket = bucket[:len(bucket)-1]
					if len(bucket) == 0 {
						delete(buckets, h)
					} else {
						buckets[h] = bucket
					}
					break
				}
			}
		}
	}
	if !exists {
		return object.Null
	}
	return prev
}

// Put inserts a key-value pair into the HashMap and returns the previous value or null.
func hashmapPut(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)

	if len(args) < 3 {
		errMsg := "hashmapPut: requires 3 parameters: HashMap, key, and value"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	this, ok := args[0].(*object.Object)
	if !ok || this == nil {
		errMsg := "hashmapPut: HashMap parameter is not an object"
		return ghelpers.GetGErrBlk(excNames.ClassCastException, errMsg)
	}

	actualKlassName := *stringPool.GetStringPointer(this.KlassName)
	if actualKlassName != classNameHashMap && actualKlassName != classNameHashSet {
		errMsg := fmt.Sprintf("hashmapPut: expected %s or %s, got %s", classNameHashMap, classNameHashSet, actualKlassName)
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	// Extract the key.
	key, ok := _getKey(args[1])
	if !ok {
		return key
	}

	// Use the value object as-is.
	value := args[2]

	// Get the current hash map.
	fld := this.FieldTable[fieldNameMap]
	hm, ok := fld.Fvalue.(types.DefHashMap)
	if !ok {
		errMsg := "hashmapPut: HashMap parameter is missing its \"value\" field"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	if keyObj, isObj := hmIsCustomObjKey(key); isObj {
		prevValue := hmPutObjectKey(this, hm, fs, keyObj, value)
		fld.Fvalue = hm
		this.FieldTable[fieldNameMap] = fld
		return prevValue
	}

	// Check for the previous value associated with the key.
	prevValue, exists := hm[key]
	if !exists {
		prevValue = object.Null
	}

	// Store the new key-value pair in the hash map.
	hm[key] = value
	fld.Fvalue = hm
	this.FieldTable[fieldNameMap] = fld

	// Return the previous value for that key.
	return prevValue
}

// Get a hash map entry. Return nil if there is not one that matches the key.
func hashmapGet(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)

	if len(args) < 2 {
		errMsg := "hashmapGet: Requires 2 parameters: HashMap and key"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	this, ok := args[0].(*object.Object)
	if !ok || this == nil {
		errMsg := "hashmapGet: The first parameter is not an object"
		return ghelpers.GetGErrBlk(excNames.ClassCastException, errMsg)
	}

	actualKlassName := *stringPool.GetStringPointer(this.KlassName)
	if actualKlassName != classNameHashMap && actualKlassName != classNameHashSet {
		errMsg := fmt.Sprintf("hashmapGet: expected %s or %s, got %s", classNameHashMap, classNameHashSet, actualKlassName)
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	// Extract the key.
	key, ok := _getKey(args[1])
	if !ok {
		return key
	}

	// Get the current hash map.
	fld := this.FieldTable[fieldNameMap]
	hm, ok := fld.Fvalue.(types.DefHashMap)
	if !ok {
		errMsg := "hashmapGet: The HashMap is not present"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	if keyObj, isObj := hmIsCustomObjKey(key); isObj {
		canonical, _, found := hmFindCanonicalObjKey(this, fs, keyObj)
		if !found {
			return object.Null
		}
		key = canonical
	}

	// Retrieve the field associated with the key
	value, exists := hm[key]
	if !exists {
		return object.Null
	}

	return value
}

// Get a hash map entry. If it is not present, return the default value.
func hashmapGetOrDefault(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)

	if len(args) < 3 {
		errMsg := "hashmapGetOrDefault: Requires 3 parameters: HashMap, key, and default value"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	this, ok := args[0].(*object.Object)
	if !ok || this == nil {
		errMsg := "hashmapGetOrDefault: The first parameter is not an object"
		return ghelpers.GetGErrBlk(excNames.ClassCastException, errMsg)
	}

	actualKlassName := *stringPool.GetStringPointer(this.KlassName)
	if actualKlassName != classNameHashMap && actualKlassName != classNameHashSet {
		errMsg := fmt.Sprintf("hashmapGetOrDefault: expected %s or %s, got %s", classNameHashMap, classNameHashSet, actualKlassName)
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	// Extract the key.
	key, ok := _getKey(args[1])
	if !ok {
		return key
	}

	// Get the current hash map.
	fld := this.FieldTable[fieldNameMap]
	hm, ok := fld.Fvalue.(types.DefHashMap)
	if !ok {
		errMsg := "hashmapGetOrDefault: The HashMap is not present"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	if keyObj, isObj := hmIsCustomObjKey(key); isObj {
		canonical, _, found := hmFindCanonicalObjKey(this, fs, keyObj)
		if !found {
			return args[2]
		}
		key = canonical
	}

	// Retrieve the field associated with the key
	value, exists := hm[key]
	if !exists {
		return args[2]
	}

	return value
}

// Remove a hash map entry. Return the removed value or nil if there is not one that matches the key.
func hashmapRemove(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)

	if len(args) < 2 {
		errMsg := "hashmapRemove: Requires 2 parameters: HashMap and key"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	this, ok := args[0].(*object.Object)
	if !ok || this == nil {
		errMsg := "hashmapRemove: The first parameter is not an object"
		return ghelpers.GetGErrBlk(excNames.ClassCastException, errMsg)
	}

	actualKlassName := *stringPool.GetStringPointer(this.KlassName)
	if actualKlassName != classNameHashMap && actualKlassName != classNameHashSet {
		errMsg := fmt.Sprintf("hashmapRemove: expected %s or %s, got %s", classNameHashMap, classNameHashSet, actualKlassName)
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	// Extract the key.
	key, ok := _getKey(args[1])
	if !ok {
		return key
	}

	// Get the current hash map.
	fld := this.FieldTable[fieldNameMap]
	hm, ok := fld.Fvalue.(types.DefHashMap)
	if !ok {
		errMsg := "hashmapRemove: The HashMap is not present"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	if keyObj, isObj := hmIsCustomObjKey(key); isObj {
		return hmRemoveObjectKey(this, hm, fs, keyObj)
	}

	// Retrieve the field associated with the key
	value, exists := hm[key]
	if !exists {
		return object.Null
	}

	// Delete key-value entry.
	delete(hm, key)

	// Return the deleted value object.
	return value
}

// Get the size of the hash map.
func hashmapSize(params []interface{}) interface{} {

	this, ok := params[0].(*object.Object)
	if !ok || this == nil {
		errMsg := "hashmapSize: The first parameter is not an object"
		return ghelpers.GetGErrBlk(excNames.ClassCastException, errMsg)
	}

	actualKlassName := *stringPool.GetStringPointer(this.KlassName)
	if actualKlassName != classNameHashMap && actualKlassName != classNameHashSet {
		errMsg := fmt.Sprintf("hashmapSize: expected %s or %s, got %s", classNameHashMap, classNameHashSet, actualKlassName)
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	// Get the current hash map.
	fld := this.FieldTable[fieldNameMap]
	hm, ok := fld.Fvalue.(types.DefHashMap)
	if !ok {
		errMsg := "hashmapSize: The HashMap is not present"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	// Return the current size.
	return int64(len(hm))
}

func hashmapIsEmpty(params []interface{}) interface{} {

	result := hashmapSize(params)
	switch result.(type) {
	case *ghelpers.GErrBlk:
		return result
	}

	if result.(int64) == 0 {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func hashmapPutAll(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)

	if len(args) < 2 {
		errMsg := "hashmapPutAll: requires 2 parameters: this HashMap and that HashMap"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	this, ok := args[0].(*object.Object)
	if !ok || this == nil {
		errMsg := "hashmapPutAll: The first parameter is not an object"
		return ghelpers.GetGErrBlk(excNames.ClassCastException, errMsg)
	}

	actualKlassName := *stringPool.GetStringPointer(this.KlassName)
	if actualKlassName != classNameHashMap && actualKlassName != classNameHashSet {
		errMsg := fmt.Sprintf("hashmapPutAll: expected %s or %s, got %s", classNameHashMap, classNameHashSet, actualKlassName)
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	// Get the hash map from this.
	thisFld := this.FieldTable[fieldNameMap]
	thisHmap, ok := thisFld.Fvalue.(types.DefHashMap)
	if !ok {
		errMsg := "hashmapPutAll: The HashMap is not present in the 1st parameter"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	that, ok := args[1].(*object.Object)
	if !ok {
		errMsg := "hashmapPutAll: The 2nd parameter is not an object"
		return ghelpers.GetGErrBlk(excNames.ClassCastException, errMsg)
	}

	if *stringPool.GetStringPointer(this.KlassName) != classNameHashMap {
		errMsg := "hashmapPutAll: The 2nd parameter is not a HashMap"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	// Get the hash map from that.
	thatFld := that.FieldTable[fieldNameMap]
	thatHmap, ok := thatFld.Fvalue.(types.DefHashMap)
	if !ok {
		errMsg := "hashmapPutAll: The HashMap is not present in the 2nd parameter"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	for key, value := range thatHmap {
		if keyObj, isObj := hmIsCustomObjKey(key); isObj {
			hmPutObjectKey(this, thisHmap, fs, keyObj, value)
		} else {
			thisHmap[key] = value
		}
	}

	return nil
}

// Does the hash map Have the given key?
func hashmapContainsKey(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)

	if len(args) < 2 {
		errMsg := "hashmapContainsKey: Requires 2 parameters: HashMap and key"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	this, ok := args[0].(*object.Object)
	if !ok || this == nil {
		errMsg := "hashmapContainsKey: The first parameter is not an object"
		return ghelpers.GetGErrBlk(excNames.ClassCastException, errMsg)
	}

	actualKlassName := *stringPool.GetStringPointer(this.KlassName)
	if actualKlassName != classNameHashMap && actualKlassName != classNameHashSet {
		errMsg := fmt.Sprintf("hashmapContainsKey: expected %s or %s, got %s", classNameHashMap, classNameHashSet, actualKlassName)
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	// Extract the key.
	key, ok := _getKey(args[1])
	if !ok {
		return key
	}

	// Get the current hash map.
	fld := this.FieldTable[fieldNameMap]
	hm, ok := fld.Fvalue.(types.DefHashMap)
	if !ok {
		errMsg := "hashmapContainsKey: The HashMap is not present"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	if keyObj, isObj := hmIsCustomObjKey(key); isObj {
		_, _, found := hmFindCanonicalObjKey(this, fs, keyObj)
		if found {
			return types.JavaBoolTrue
		}
		return types.JavaBoolFalse
	}

	// Retrieve the field associated with the key
	_, exists := hm[key]
	if exists {
		return types.JavaBoolTrue
	}

	return types.JavaBoolFalse
}
