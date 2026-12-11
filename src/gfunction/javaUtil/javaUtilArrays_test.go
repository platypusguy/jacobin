/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2025 by  the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaUtil

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/stringPool"
	"jacobin/src/types"
	"math"
	"testing"
)

func TestCopyOfObjectPointers_TooFewArguments(t *testing.T) {
	result := utilArraysCopyOf([]interface{}{}).(*ghelpers.GErrBlk)
	if result.ExceptionType != excNames.IllegalArgumentException || result.ErrMsg != "utilArraysCopyOf: too few arguments" {
		t.Errorf("Expected IllegalArgumentException for too few arguments")
	}
}

func TestCopyOfObjectPointers_NullArray(t *testing.T) {
	result := utilArraysCopyOf([]interface{}{nil, int64(5)}).(*ghelpers.GErrBlk)
	if result.ExceptionType != excNames.NullPointerException || result.ErrMsg != "utilArraysCopyOf: null array argument" {
		t.Errorf("Expected NullPointerException for null array argument")
	}
}

func TestCopyOfObjectPointers_NegativeLength(t *testing.T) {
	obj := object.MakeEmptyObject()
	result := utilArraysCopyOf([]interface{}{obj, int64(-1)}).(*ghelpers.GErrBlk)
	if result.ExceptionType != excNames.NegativeArraySizeException || result.ErrMsg != "utilArraysCopyOf: negative array length" {
		// if result != ghelpers.GetGErrBlk(excNames.NegativeArraySizeException, "copyOf: negative array length") {
		t.Errorf("Expected NegativeArraySizeException for negative array length")
	}
}

func TestCopyOfObjectPointers_CopyArray(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool() // needed for creation of array

	// Create a mock array object
	oldArray := object.Make1DimRefArray("Ljava/lang/Object;", 2)
	rawOldArray := oldArray.FieldTable["value"].Fvalue.([]*object.Object)
	rawOldArray[0] = object.StringObjectFromGoString("foo")
	rawOldArray[1] = object.StringObjectFromGoString("bar")

	// Test copying to a larger array
	result := utilArraysCopyOf([]interface{}{oldArray, int64(4)})
	newArray := result.(*object.Object).FieldTable["value"].Fvalue.([]*object.Object)
	if len(newArray) != 4 {
		t.Errorf("Expected new array length of 4, got %d", len(newArray))
	}

	if len(newArray) != 4 {
		t.Errorf("Expected new array length of 4, got %d", len(newArray))
	}

	if object.GoStringFromStringObject(newArray[0]) != "foo" || object.GoStringFromStringObject(newArray[1]) != "bar" {
		t.Errorf("Array elements not copied correctly")
	}
}

func TestCopyOfPrimitive_Int(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool()

	// Create a mock int array object [I
	oldArray := object.Make1DimArray(object.T_INT, 3)
	rawOldArray := oldArray.FieldTable["value"].Fvalue.([]int64)
	rawOldArray[0] = 10
	rawOldArray[1] = 20
	rawOldArray[2] = 30

	// Test copying to a larger array
	result := utilArraysCopyOfPrimitive([]interface{}{oldArray, int64(5)})
	resObj := result.(*object.Object)
	newArray := resObj.FieldTable["value"].Fvalue.([]int64)

	if len(newArray) != 5 {
		t.Errorf("Expected new array length of 5, got %d", len(newArray))
	}
	if newArray[0] != 10 || newArray[1] != 20 || newArray[2] != 30 || newArray[3] != 0 || newArray[4] != 0 {
		t.Errorf("Array elements not copied correctly: %v", newArray)
	}

	// Verify type preservation
	if resObj.FieldTable["value"].Ftype != types.IntArray {
		t.Errorf("Expected type %s, got %s", types.IntArray, resObj.FieldTable["value"].Ftype)
	}
}

func TestCopyOfPrimitive_Byte(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool()

	// Create a mock byte array object [B
	oldArray := object.Make1DimArray(object.T_BYTE, 2)
	rawOldArray := oldArray.FieldTable["value"].Fvalue.([]types.JavaByte)
	rawOldArray[0] = 1
	rawOldArray[1] = 2

	// Test copying to a smaller array
	result := utilArraysCopyOfPrimitive([]interface{}{oldArray, int64(1)})
	resObj := result.(*object.Object)
	newArray := resObj.FieldTable["value"].Fvalue.([]types.JavaByte)

	if len(newArray) != 1 {
		t.Errorf("Expected new array length of 1, got %d", len(newArray))
	}
	if newArray[0] != 1 {
		t.Errorf("Array elements not copied correctly: %v", newArray)
	}

	// Verify type preservation
	if resObj.FieldTable["value"].Ftype != types.JavaByteArray {
		t.Errorf("Expected type %s, got %s", types.JavaByteArray, resObj.FieldTable["value"].Ftype)
	}
}

func TestCopyOfPrimitive_Boolean(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool()

	// Create a mock boolean array object [Z
	oldArray := object.Make1DimArray(object.T_BOOLEAN, 2)
	rawOldArray := oldArray.FieldTable["value"].Fvalue.([]types.JavaByte)
	rawOldArray[0] = 1 // true
	rawOldArray[1] = 0 // false

	// Test copying to a larger array
	result := utilArraysCopyOfPrimitive([]interface{}{oldArray, int64(3)})
	resObj := result.(*object.Object)
	newArray := resObj.FieldTable["value"].Fvalue.([]types.JavaByte)

	if len(newArray) != 3 {
		t.Errorf("Expected new array length of 3, got %d", len(newArray))
	}
	if newArray[0] != 1 || newArray[1] != 0 || newArray[2] != 0 {
		t.Errorf("Array elements not copied correctly: %v", newArray)
	}

	// Verify type preservation
	if resObj.FieldTable["value"].Ftype != types.BoolArray {
		t.Errorf("Expected type %s, got %s", types.BoolArray, resObj.FieldTable["value"].Ftype)
	}
}

func TestCopyOfPrimitive_Float(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool()

	// Create a mock float array object [F
	oldArray := object.Make1DimArray(object.T_FLOAT, 2)
	rawOldArray := oldArray.FieldTable["value"].Fvalue.([]float64)
	rawOldArray[0] = 1.5
	rawOldArray[1] = 2.5

	// Test copying
	result := utilArraysCopyOfPrimitive([]interface{}{oldArray, int64(2)})
	resObj := result.(*object.Object)
	newArray := resObj.FieldTable["value"].Fvalue.([]float64)

	if len(newArray) != 2 {
		t.Errorf("Expected new array length of 2, got %d", len(newArray))
	}
	if newArray[0] != 1.5 || newArray[1] != 2.5 {
		t.Errorf("Array elements not copied correctly: %v", newArray)
	}

	// Verify type preservation
	if resObj.FieldTable["value"].Ftype != types.FloatArray {
		t.Errorf("Expected type %s, got %s", types.FloatArray, resObj.FieldTable["value"].Ftype)
	}
}

func TestCopyOfObjectWithClass(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool()

	// Create a mock array object [Ljava/lang/Object;
	oldArray := object.Make1DimRefArray("Ljava/lang/Object;", 2)
	rawOldArray := oldArray.FieldTable["value"].Fvalue.([]*object.Object)
	rawOldArray[0] = object.StringObjectFromGoString("one")
	rawOldArray[1] = object.StringObjectFromGoString("two")

	// Dummy class object
	classClassName := "java/lang/Class"
	classObj := object.MakeEmptyObjectWithClassName(&classClassName)

	// Test copying with 3 arguments
	result := utilArraysCopyOfObjectWithClass([]interface{}{oldArray, int64(3), classObj})
	resObj, ok := result.(*object.Object)
	if !ok {
		t.Fatalf("Expected *object.Object, got %T", result)
	}

	newArray := resObj.FieldTable["value"].Fvalue.([]*object.Object)
	if len(newArray) != 3 {
		t.Errorf("Expected length 3, got %d", len(newArray))
	}
	if object.GoStringFromStringObject(newArray[0]) != "one" || object.GoStringFromStringObject(newArray[1]) != "two" || newArray[2] != nil {
		t.Errorf("Elements not copied correctly")
	}
}

func TestCopyOf_UnsupportedType(t *testing.T) {
	globals.InitGlobals("test")

	// Create an object that is NOT an array (missing "value" field or wrong type in value field)
	obj := object.MakeEmptyObject()
	obj.FieldTable["value"] = object.Field{Ftype: "invalid", Fvalue: "not a slice"}

	result := utilArraysCopyOf([]interface{}{obj, int64(5)})
	err, ok := result.(*ghelpers.GErrBlk)
	if !ok || err.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("Expected IllegalArgumentException for unsupported array type, got %v", result)
	}
}

func TestArraysAsList(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool()

	// 1. Create a mock array object [Ljava/lang/Object;
	arrayObj := object.Make1DimRefArray("Ljava/lang/Object;", 3)
	rawArray := arrayObj.FieldTable["value"].Fvalue.([]*object.Object)
	s1 := object.StringObjectFromGoString("one")
	s2 := object.StringObjectFromGoString("two")
	rawArray[0] = s1
	rawArray[1] = s2
	rawArray[2] = nil // Arrays.asList allows nulls

	// 2. Call utilArraysAsList
	res := utilArraysAsList([]interface{}{arrayObj})
	listObj, ok := res.(*object.Object)
	if !ok {
		t.Fatalf("expected *object.Object, got %T", res)
	}

	// 3. Verify it's an ArrayList
	if className := object.GoStringFromStringPoolIndex(listObj.KlassName); className != "java/util/ArrayList" {
		t.Errorf("expected className java/util/ArrayList, got %s", className)
	}

	// 4. Verify elements
	al, err := GetArrayListFromObject(listObj)
	if err != nil {
		t.Fatalf("getArrayListFromObject failed: %v", err)
	}

	if len(al) != 3 {
		t.Errorf("expected size 3, got %d", len(al))
	}

	if al[0] != s1 || al[1] != s2 || al[2] != object.Null {
		t.Errorf("elements mismatch")
	}
}

func TestArraysEquals(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool()

	arr1 := object.Make1DimArray(object.T_INT, 3)
	v1 := arr1.FieldTable["value"].Fvalue.([]int64)
	v1[0], v1[1], v1[2] = 1, 2, 3

	arr2 := object.Make1DimArray(object.T_INT, 3)
	v2 := arr2.FieldTable["value"].Fvalue.([]int64)
	v2[0], v2[1], v2[2] = 1, 2, 3

	// Equal
	if utilArraysEquals([]interface{}{arr1, arr2}) != types.JavaBoolTrue {
		t.Errorf("Expected true for equal arrays")
	}

	// Not equal
	v2[2] = 9
	if utilArraysEquals([]interface{}{arr1, arr2}) != types.JavaBoolFalse {
		t.Errorf("Expected false for unequal arrays")
	}

	// Different types
	arr3 := object.Make1DimArray(object.T_BYTE, 3)
	if utilArraysEquals([]interface{}{arr1, arr3}) != types.JavaBoolFalse {
		t.Errorf("Expected false for different array types")
	}
}

func TestArraysEquals_TooFewArguments(t *testing.T) {
	result := utilArraysEquals([]interface{}{}).(*ghelpers.GErrBlk)
	if result.ExceptionType != excNames.IllegalArgumentException || result.ErrMsg != "utilArraysEquals: too few arguments" {
		t.Errorf("Expected IllegalArgumentException for too few arguments")
	}
}

func TestArraysEquals_BothNull(t *testing.T) {
	if utilArraysEquals([]interface{}{nil, nil}) != types.JavaBoolTrue {
		t.Errorf("Expected true when both arrays are nil")
	}
}

func TestArraysEquals_OneNull(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool()

	arr1 := object.Make1DimArray(object.T_INT, 3)

	if utilArraysEquals([]interface{}{arr1, nil}) != types.JavaBoolFalse {
		t.Errorf("Expected false when one array is nil")
	}
	if utilArraysEquals([]interface{}{nil, arr1}) != types.JavaBoolFalse {
		t.Errorf("Expected false when one array is nil")
	}
}

func TestArraysEquals_ByteArrays(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool()

	arr1 := object.Make1DimArray(object.T_BYTE, 2)
	v1 := arr1.FieldTable["value"].Fvalue.([]types.JavaByte)
	v1[0], v1[1] = 10, 20

	arr2 := object.Make1DimArray(object.T_BYTE, 2)
	v2 := arr2.FieldTable["value"].Fvalue.([]types.JavaByte)
	v2[0], v2[1] = 10, 20

	if utilArraysEquals([]interface{}{arr1, arr2}) != types.JavaBoolTrue {
		t.Errorf("Expected true for equal byte arrays")
	}

	v2[1] = 99
	if utilArraysEquals([]interface{}{arr1, arr2}) != types.JavaBoolFalse {
		t.Errorf("Expected false for unequal byte arrays")
	}
}

func TestArraysEquals_FloatArrays(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool()

	arr1 := object.Make1DimArray(object.T_FLOAT, 2)
	v1 := arr1.FieldTable["value"].Fvalue.([]float64)
	v1[0], v1[1] = 1.5, 2.5

	arr2 := object.Make1DimArray(object.T_FLOAT, 2)
	v2 := arr2.FieldTable["value"].Fvalue.([]float64)
	v2[0], v2[1] = 1.5, 2.5

	if utilArraysEquals([]interface{}{arr1, arr2}) != types.JavaBoolTrue {
		t.Errorf("Expected true for equal float arrays")
	}

	v2[1] = 9.9
	if utilArraysEquals([]interface{}{arr1, arr2}) != types.JavaBoolFalse {
		t.Errorf("Expected false for unequal float arrays")
	}
}

func TestArraysEquals_DifferentLengths(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool()

	arr1 := object.Make1DimArray(object.T_INT, 2)
	arr2 := object.Make1DimArray(object.T_INT, 3)

	if utilArraysEquals([]interface{}{arr1, arr2}) != types.JavaBoolFalse {
		t.Errorf("Expected false for arrays of different lengths")
	}
}

func TestArraysEquals_ObjectArrays(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool()

	arr1 := object.Make1DimRefArray("Ljava/lang/Object;", 2)
	rawArr1 := arr1.FieldTable["value"].Fvalue.([]*object.Object)
	s1 := object.StringObjectFromGoString("foo")
	s2 := object.StringObjectFromGoString("bar")
	rawArr1[0] = s1
	rawArr1[1] = s2

	arr2 := object.Make1DimRefArray("Ljava/lang/Object;", 2)
	rawArr2 := arr2.FieldTable["value"].Fvalue.([]*object.Object)
	rawArr2[0] = s1
	rawArr2[1] = s2

	// Equal (same references)
	if utilArraysEquals([]interface{}{arr1, arr2}) != types.JavaBoolTrue {
		t.Errorf("Expected true for equal object arrays with same references")
	}

	// Not equal (different reference)
	rawArr2[1] = object.StringObjectFromGoString("baz")
	if utilArraysEquals([]interface{}{arr1, arr2}) != types.JavaBoolFalse {
		t.Errorf("Expected false for object arrays with different references")
	}

	// Different lengths
	arr3 := object.Make1DimRefArray("Ljava/lang/Object;", 1)
	if utilArraysEquals([]interface{}{arr1, arr3}) != types.JavaBoolFalse {
		t.Errorf("Expected false for object arrays of different lengths")
	}

	// Both containing nil elements
	arr4 := object.Make1DimRefArray("Ljava/lang/Object;", 2)
	rawArr4 := arr4.FieldTable["value"].Fvalue.([]*object.Object)
	rawArr4[0] = nil
	rawArr4[1] = nil
	arr5 := object.Make1DimRefArray("Ljava/lang/Object;", 2)
	rawArr5 := arr5.FieldTable["value"].Fvalue.([]*object.Object)
	rawArr5[0] = nil
	rawArr5[1] = nil
	if utilArraysEquals([]interface{}{arr4, arr5}) != types.JavaBoolTrue {
		t.Errorf("Expected true for object arrays with matching nil elements")
	}
}

func TestArraysEquals_DistinctEqualStringObjects(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool()

	arr1 := object.Make1DimRefArray("Ljava/lang/Object;", 1)
	rawArr1 := arr1.FieldTable["value"].Fvalue.([]*object.Object)
	rawArr1[0] = object.StringObjectFromGoString("hello")

	arr2 := object.Make1DimRefArray("Ljava/lang/Object;", 1)
	rawArr2 := arr2.FieldTable["value"].Fvalue.([]*object.Object)
	rawArr2[0] = object.StringObjectFromGoString("hello") // distinct object, same content

	if utilArraysEquals([]interface{}{arr1, arr2}) != types.JavaBoolTrue {
		t.Errorf("Expected true for distinct String objects with equal content")
	}

	rawArr2[0] = object.StringObjectFromGoString("world")
	if utilArraysEquals([]interface{}{arr1, arr2}) != types.JavaBoolFalse {
		t.Errorf("Expected false for String objects with different content")
	}
}

func TestArraysEquals_DistinctEqualBoxedIntegers(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool()

	arr1 := object.Make1DimRefArray("Ljava/lang/Object;", 1)
	rawArr1 := arr1.FieldTable["value"].Fvalue.([]*object.Object)
	rawArr1[0] = object.MakePrimitiveObject("java/lang/Integer", types.Int, int64(42))

	arr2 := object.Make1DimRefArray("Ljava/lang/Object;", 1)
	rawArr2 := arr2.FieldTable["value"].Fvalue.([]*object.Object)
	rawArr2[0] = object.MakePrimitiveObject("java/lang/Integer", types.Int, int64(42)) // distinct object, same value

	if utilArraysEquals([]interface{}{arr1, arr2}) != types.JavaBoolTrue {
		t.Errorf("Expected true for distinct boxed Integer objects with equal value")
	}

	rawArr2[0] = object.MakePrimitiveObject("java/lang/Integer", types.Int, int64(43))
	if utilArraysEquals([]interface{}{arr1, arr2}) != types.JavaBoolFalse {
		t.Errorf("Expected false for boxed Integer objects with different value")
	}
}

func TestArraysEquals_NonObjectParams(t *testing.T) {
	if utilArraysEquals([]interface{}{"not an object", "also not"}) != types.JavaBoolFalse {
		t.Errorf("Expected false when params are not *object.Object")
	}
}

func TestArraysEquals_MissingValueField(t *testing.T) {
	globals.InitGlobals("test")

	objA := object.MakeEmptyObject()
	objB := object.Make1DimArray(object.T_INT, 1)

	if utilArraysEquals([]interface{}{objA, objB}) != types.JavaBoolFalse {
		t.Errorf("Expected false when one object is missing the value field")
	}
	if utilArraysEquals([]interface{}{objB, objA}) != types.JavaBoolFalse {
		t.Errorf("Expected false when one object is missing the value field")
	}
}

func TestArraysToString(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool()

	arrObj := object.Make1DimArray(object.T_INT, 3)
	arr := arrObj.FieldTable["value"].Fvalue.([]int64)
	arr[0], arr[1], arr[2] = 1, 2, 3

	res := utilArraysToString([]interface{}{arrObj})
	strObj := res.(*object.Object)
	goStr := object.GoStringFromStringObject(strObj)
	if goStr != "[1, 2, 3]" {
		t.Errorf("Expected '[1, 2, 3]', got '%s'", goStr)
	}

	// Null
	res = utilArraysToString([]interface{}{nil})
	if object.GoStringFromStringObject(res.(*object.Object)) != "null" {
		t.Errorf("Expected 'null'")
	}
}

func TestCopyOfRange_MethodSignaturesRegistered(t *testing.T) {
	globals.InitGlobals("test")
	Load_Util_Arrays()

	expected := map[string]int{
		"java/util/Arrays.copyOfRange([BII)[B":                                            3,
		"java/util/Arrays.copyOfRange([CII)[C":                                            3,
		"java/util/Arrays.copyOfRange([DII)[D":                                            3,
		"java/util/Arrays.copyOfRange([FII)[F":                                            3,
		"java/util/Arrays.copyOfRange([III)[I":                                            3,
		"java/util/Arrays.copyOfRange([JII)[J":                                            3,
		"java/util/Arrays.copyOfRange([SII)[S":                                            3,
		"java/util/Arrays.copyOfRange([ZII)[Z":                                            3,
		"java/util/Arrays.copyOfRange([Ljava/lang/Object;II)[Ljava/lang/Object;":          3,
		"java/util/Arrays.copyOfRange([Ljava/lang/Object;IILjava/lang/Class;)[Ljava/lang/Object;": 4,
	}

	for sig, slots := range expected {
		gm, ok := ghelpers.MethodSignatures[sig]
		if !ok {
			t.Errorf("Expected method signature %s to be registered", sig)
			continue
		}
		if gm.ParamSlots != slots {
			t.Errorf("Expected %d ParamSlots for %s, got %d", slots, sig, gm.ParamSlots)
		}
		if gm.GFunction == nil {
			t.Errorf("Expected non-nil GFunction for %s", sig)
		}
	}
}

func TestCopyOfRange_Errors(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool()

	// Too few arguments
	res := utilArraysCopyOfRange([]interface{}{})
	errBlk, ok := res.(*ghelpers.GErrBlk)
	if !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("Expected IllegalArgumentException for too few arguments, got %v", res)
	}

	res = utilArraysCopyOfRangeObjectWithClass([]interface{}{nil, int64(0), int64(1)})
	errBlk, ok = res.(*ghelpers.GErrBlk)
	if !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("Expected IllegalArgumentException for too few arguments in 4-arg overload, got %v", res)
	}

	// Null array (nil and object.Null)
	for _, nullArg := range []interface{}{nil, object.Null} {
		res = utilArraysCopyOfRange([]interface{}{nullArg, int64(0), int64(1)})
		errBlk, ok = res.(*ghelpers.GErrBlk)
		if !ok || errBlk.ExceptionType != excNames.NullPointerException {
			t.Errorf("Expected NullPointerException for null array %v, got %v", nullArg, res)
		}
	}

	arr := object.Make1DimArray(object.T_INT, 3)

	// from > to -> IllegalArgumentException
	res = utilArraysCopyOfRangePrimitive([]interface{}{arr, int64(2), int64(1)})
	errBlk, ok = res.(*ghelpers.GErrBlk)
	if !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("Expected IllegalArgumentException when from > to, got %v", res)
	}

	// from < 0 and from > to -> IllegalArgumentException
	res = utilArraysCopyOfRangePrimitive([]interface{}{arr, int64(-1), int64(-3)})
	errBlk, ok = res.(*ghelpers.GErrBlk)
	if !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("Expected IllegalArgumentException when from < 0 and from > to, got %v", res)
	}

	// from < 0 (from <= to) -> ArrayIndexOutOfBoundsException
	res = utilArraysCopyOfRangePrimitive([]interface{}{arr, int64(-1), int64(2)})
	errBlk, ok = res.(*ghelpers.GErrBlk)
	if !ok || errBlk.ExceptionType != excNames.ArrayIndexOutOfBoundsException {
		t.Errorf("Expected ArrayIndexOutOfBoundsException when from < 0, got %v", res)
	}

	// from > length (from <= to) -> ArrayIndexOutOfBoundsException
	res = utilArraysCopyOfRangePrimitive([]interface{}{arr, int64(4), int64(5)})
	errBlk, ok = res.(*ghelpers.GErrBlk)
	if !ok || errBlk.ExceptionType != excNames.ArrayIndexOutOfBoundsException {
		t.Errorf("Expected ArrayIndexOutOfBoundsException when from > length, got %v", res)
	}

	// Null newType in 4-arg overload -> NullPointerException
	refArr := object.Make1DimRefArray("java/lang/Object;", 2)
	res = utilArraysCopyOfRangeObjectWithClass([]interface{}{refArr, int64(0), int64(1), object.Null})
	errBlk, ok = res.(*ghelpers.GErrBlk)
	if !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Errorf("Expected NullPointerException for null newType, got %v", res)
	}

	// Unsupported array type
	badObj := object.MakeEmptyObject()
	badObj.FieldTable["value"] = object.Field{Ftype: "invalid", Fvalue: "not a slice"}
	res = utilArraysCopyOfRange([]interface{}{badObj, int64(0), int64(1)})
	errBlk, ok = res.(*ghelpers.GErrBlk)
	if !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("Expected IllegalArgumentException for unsupported array type, got %v", res)
	}
}

func TestCopyOfRange_PrimitiveIntAndPadding(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool()

	oldArray := object.Make1DimArray(object.T_INT, 5)
	rawOld := oldArray.FieldTable["value"].Fvalue.([]int64)
	for i := 0; i < 5; i++ {
		rawOld[i] = int64((i + 1) * 10) // [10, 20, 30, 40, 50]
	}

	// Middle slice [1, 4) -> [20, 30, 40]
	res := utilArraysCopyOfRangePrimitive([]interface{}{oldArray, int64(1), int64(4)}).(*object.Object)
	got := res.FieldTable["value"].Fvalue.([]int64)
	if len(got) != 3 || got[0] != 20 || got[1] != 30 || got[2] != 40 {
		t.Errorf("Expected [20, 30, 40], got %v", got)
	}
	if res.FieldTable["value"].Ftype != types.IntArray {
		t.Errorf("Expected type %s, got %s", types.IntArray, res.FieldTable["value"].Ftype)
	}

	// Verify independence from original
	got[0] = 999
	if rawOld[1] != 20 {
		t.Errorf("Expected original array to be unaffected, got %d", rawOld[1])
	}

	// Padding beyond original length: [3, 7) -> [40, 50, 0, 0]
	res = utilArraysCopyOfRangePrimitive([]interface{}{oldArray, int64(3), int64(7)}).(*object.Object)
	got = res.FieldTable["value"].Fvalue.([]int64)
	if len(got) != 4 || got[0] != 40 || got[1] != 50 || got[2] != 0 || got[3] != 0 {
		t.Errorf("Expected [40, 50, 0, 0], got %v", got)
	}

	// Empty slice with from == to == len
	res = utilArraysCopyOfRangePrimitive([]interface{}{oldArray, int64(5), int64(5)}).(*object.Object)
	got = res.FieldTable["value"].Fvalue.([]int64)
	if len(got) != 0 {
		t.Errorf("Expected empty array, got %v", got)
	}

	// from == len, to > len -> all zeros
	res = utilArraysCopyOfRangePrimitive([]interface{}{oldArray, int64(5), int64(8)}).(*object.Object)
	got = res.FieldTable["value"].Fvalue.([]int64)
	if len(got) != 3 || got[0] != 0 || got[1] != 0 || got[2] != 0 {
		t.Errorf("Expected [0, 0, 0], got %v", got)
	}
}

func TestCopyOfRange_PrimitiveAllTypes(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool()

	// byte[]
	byteArr := object.Make1DimArray(object.T_BYTE, 3)
	rawByte := byteArr.FieldTable["value"].Fvalue.([]types.JavaByte)
	rawByte[0], rawByte[1], rawByte[2] = 1, 2, 3
	res := utilArraysCopyOfRangePrimitive([]interface{}{byteArr, int64(1), int64(4)}).(*object.Object)
	gotByte := res.FieldTable["value"].Fvalue.([]types.JavaByte)
	if len(gotByte) != 3 || gotByte[0] != 2 || gotByte[1] != 3 || gotByte[2] != 0 || res.FieldTable["value"].Ftype != types.JavaByteArray {
		t.Errorf("Unexpected byte copyOfRange result: %v, type=%s", gotByte, res.FieldTable["value"].Ftype)
	}

	// boolean[]
	boolArr := object.Make1DimArray(object.T_BOOLEAN, 3)
	rawBool := boolArr.FieldTable["value"].Fvalue.([]types.JavaByte)
	rawBool[0], rawBool[1], rawBool[2] = 1, 0, 1
	res = utilArraysCopyOfRangePrimitive([]interface{}{boolArr, int64(1), int64(4)}).(*object.Object)
	gotBool := res.FieldTable["value"].Fvalue.([]types.JavaByte)
	if len(gotBool) != 3 || gotBool[0] != 0 || gotBool[1] != 1 || gotBool[2] != 0 || res.FieldTable["value"].Ftype != types.BoolArray {
		t.Errorf("Unexpected boolean copyOfRange result: %v, type=%s", gotBool, res.FieldTable["value"].Ftype)
	}

	// char[], short[], long[]
	for _, tc := range []struct {
		arrType uint8
		ftype   string
	}{
		{object.T_CHAR, types.CharArray},
		{object.T_SHORT, types.ShortArray},
		{object.T_LONG, types.LongArray},
	} {
		arr := object.Make1DimArray(tc.arrType, 3)
		raw := arr.FieldTable["value"].Fvalue.([]int64)
		raw[0], raw[1], raw[2] = 65, 66, 67
		res = utilArraysCopyOfRangePrimitive([]interface{}{arr, int64(1), int64(3)}).(*object.Object)
		got := res.FieldTable["value"].Fvalue.([]int64)
		if len(got) != 2 || got[0] != 66 || got[1] != 67 || res.FieldTable["value"].Ftype != tc.ftype {
			t.Errorf("Unexpected %s copyOfRange result: %v, type=%s", tc.ftype, got, res.FieldTable["value"].Ftype)
		}
	}

	// float[], double[]
	for _, tc := range []struct {
		arrType uint8
		ftype   string
	}{
		{object.T_FLOAT, types.FloatArray},
		{object.T_DOUBLE, types.DoubleArray},
	} {
		arr := object.Make1DimArray(tc.arrType, 3)
		raw := arr.FieldTable["value"].Fvalue.([]float64)
		raw[0], raw[1], raw[2] = 1.5, 2.5, 3.5
		res = utilArraysCopyOfRangePrimitive([]interface{}{arr, int64(1), int64(4)}).(*object.Object)
		got := res.FieldTable["value"].Fvalue.([]float64)
		if len(got) != 3 || got[0] != 2.5 || got[1] != 3.5 || got[2] != 0.0 || res.FieldTable["value"].Ftype != tc.ftype {
			t.Errorf("Unexpected %s copyOfRange result: %v, type=%s", tc.ftype, got, res.FieldTable["value"].Ftype)
		}
	}
}

func TestCopyOfRange_ObjectArray(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool()

	oldArray := object.Make1DimRefArray("java/lang/String;", 3)
	rawOld := oldArray.FieldTable["value"].Fvalue.([]*object.Object)
	rawOld[0] = object.StringObjectFromGoString("a")
	rawOld[1] = object.StringObjectFromGoString("b")
	rawOld[2] = object.StringObjectFromGoString("c")

	// [1, 4) -> ["b", "c", nil]
	res := utilArraysCopyOfRange([]interface{}{oldArray, int64(1), int64(4)}).(*object.Object)
	got := res.FieldTable["value"].Fvalue.([]*object.Object)
	if len(got) != 3 {
		t.Fatalf("Expected length 3, got %d", len(got))
	}
	if object.GoStringFromStringObject(got[0]) != "b" || object.GoStringFromStringObject(got[1]) != "c" || got[2] != nil {
		t.Errorf("Unexpected object array elements")
	}
	if res.FieldTable["value"].Ftype != "[Ljava/lang/String;" {
		t.Errorf("Expected type [Ljava/lang/String;, got %s", res.FieldTable["value"].Ftype)
	}
}

func TestCopyOfRange_ObjectWithClass(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool()

	oldArray := object.Make1DimRefArray("java/lang/Object;", 3)
	rawOld := oldArray.FieldTable["value"].Fvalue.([]*object.Object)
	rawOld[0] = object.StringObjectFromGoString("x")
	rawOld[1] = object.StringObjectFromGoString("y")
	rawOld[2] = object.StringObjectFromGoString("z")

	// Class object with name field "[Ljava.lang.String;"
	classClassName := "java/lang/Class"
	classObj := object.MakeEmptyObjectWithClassName(&classClassName)
	classObj.FieldTable["name"] = object.Field{
		Ftype:  types.StringClassRef,
		Fvalue: object.StringObjectFromGoString("[Ljava.lang.String;"),
	}

	res := utilArraysCopyOfRangeObjectWithClass([]interface{}{oldArray, int64(1), int64(4), classObj}).(*object.Object)
	got := res.FieldTable["value"].Fvalue.([]*object.Object)
	if len(got) != 3 {
		t.Fatalf("Expected length 3, got %d", len(got))
	}
	if object.GoStringFromStringObject(got[0]) != "y" || object.GoStringFromStringObject(got[1]) != "z" || got[2] != nil {
		t.Errorf("Unexpected object array elements")
	}
	if res.FieldTable["value"].Ftype != "[Ljava/lang/String;" {
		t.Errorf("Expected type [Ljava/lang/String;, got %s", res.FieldTable["value"].Ftype)
	}

	// Dummy Class object without name field falls back to original array type
	dummyClass := object.MakeEmptyObjectWithClassName(&classClassName)
	res = utilArraysCopyOfRangeObjectWithClass([]interface{}{oldArray, int64(0), int64(2), dummyClass}).(*object.Object)
	got = res.FieldTable["value"].Fvalue.([]*object.Object)
	if len(got) != 2 || object.GoStringFromStringObject(got[0]) != "x" || object.GoStringFromStringObject(got[1]) != "y" {
		t.Errorf("Unexpected elements with dummy Class object")
	}
	if res.FieldTable["value"].Ftype != "[Ljava/lang/Object;" {
		t.Errorf("Expected fallback type [Ljava/lang/Object;, got %s", res.FieldTable["value"].Ftype)
	}
}

func TestArraysEqualsRange_MethodSignaturesRegistered(t *testing.T) {
	globals.InitGlobals("test")
	Load_Util_Arrays()

	expected := []string{
		"java/util/Arrays.equals([BII[BII)Z",
		"java/util/Arrays.equals([CII[CII)Z",
		"java/util/Arrays.equals([DII[DII)Z",
		"java/util/Arrays.equals([FII[FII)Z",
		"java/util/Arrays.equals([III[III)Z",
		"java/util/Arrays.equals([JII[JII)Z",
		"java/util/Arrays.equals([SII[SII)Z",
		"java/util/Arrays.equals([ZII[ZII)Z",
		"java/util/Arrays.equals([Ljava/lang/Object;II[Ljava/lang/Object;II)Z",
	}

	for _, sig := range expected {
		gm, ok := ghelpers.MethodSignatures[sig]
		if !ok {
			t.Errorf("Expected method signature %s to be registered", sig)
			continue
		}
		if gm.ParamSlots != 6 {
			t.Errorf("Expected 6 ParamSlots for %s, got %d", sig, gm.ParamSlots)
		}
		if gm.GFunction == nil {
			t.Errorf("Expected non-nil GFunction for %s", sig)
		}
	}
}

func TestArraysEqualsRange_Errors(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool()

	arrA := object.Make1DimArray(object.T_INT, 4)
	arrB := object.Make1DimArray(object.T_INT, 4)

	// Too few arguments
	res := utilArraysEqualsRange([]interface{}{arrA, int64(0), int64(1)})
	errBlk, ok := res.(*ghelpers.GErrBlk)
	if !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("Expected IllegalArgumentException for too few arguments, got %v", res)
	}

	// Null array arguments (first, second, both; nil and object.Null)
	for _, pair := range [][2]interface{}{
		{nil, arrB},
		{arrA, nil},
		{nil, nil},
		{object.Null, arrB},
		{arrA, object.Null},
		{object.Null, object.Null},
	} {
		res = utilArraysEqualsRange([]interface{}{pair[0], int64(0), int64(0), pair[1], int64(0), int64(0)})
		errBlk, ok = res.(*ghelpers.GErrBlk)
		if !ok || errBlk.ExceptionType != excNames.NullPointerException {
			t.Errorf("Expected NullPointerException for (%v, %v), got %v", pair[0], pair[1], res)
		}
	}

	// aFrom > aTo -> IllegalArgumentException
	res = utilArraysEqualsRange([]interface{}{arrA, int64(3), int64(1), arrB, int64(0), int64(2)})
	errBlk, ok = res.(*ghelpers.GErrBlk)
	if !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("Expected IllegalArgumentException when aFrom > aTo, got %v", res)
	}

	// bFrom > bTo -> IllegalArgumentException (even if aLen != bLen)
	res = utilArraysEqualsRange([]interface{}{arrA, int64(0), int64(2), arrB, int64(3), int64(2)})
	errBlk, ok = res.(*ghelpers.GErrBlk)
	if !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("Expected IllegalArgumentException when bFrom > bTo, got %v", res)
	}

	// aFrom < 0 -> ArrayIndexOutOfBoundsException
	res = utilArraysEqualsRange([]interface{}{arrA, int64(-1), int64(2), arrB, int64(0), int64(3)})
	errBlk, ok = res.(*ghelpers.GErrBlk)
	if !ok || errBlk.ExceptionType != excNames.ArrayIndexOutOfBoundsException {
		t.Errorf("Expected ArrayIndexOutOfBoundsException when aFrom < 0, got %v", res)
	}

	// aTo > len(a) -> ArrayIndexOutOfBoundsException
	res = utilArraysEqualsRange([]interface{}{arrA, int64(0), int64(5), arrB, int64(0), int64(4)})
	errBlk, ok = res.(*ghelpers.GErrBlk)
	if !ok || errBlk.ExceptionType != excNames.ArrayIndexOutOfBoundsException {
		t.Errorf("Expected ArrayIndexOutOfBoundsException when aTo > len(a), got %v", res)
	}

	// bFrom < 0 -> ArrayIndexOutOfBoundsException
	res = utilArraysEqualsRange([]interface{}{arrA, int64(0), int64(2), arrB, int64(-1), int64(1)})
	errBlk, ok = res.(*ghelpers.GErrBlk)
	if !ok || errBlk.ExceptionType != excNames.ArrayIndexOutOfBoundsException {
		t.Errorf("Expected ArrayIndexOutOfBoundsException when bFrom < 0, got %v", res)
	}

	// bTo > len(b) -> ArrayIndexOutOfBoundsException
	res = utilArraysEqualsRange([]interface{}{arrA, int64(0), int64(1), arrB, int64(2), int64(5)})
	errBlk, ok = res.(*ghelpers.GErrBlk)
	if !ok || errBlk.ExceptionType != excNames.ArrayIndexOutOfBoundsException {
		t.Errorf("Expected ArrayIndexOutOfBoundsException when bTo > len(b), got %v", res)
	}

	// Unsupported backing array type
	badObj := object.MakeEmptyObject()
	badObj.FieldTable["value"] = object.Field{Ftype: "invalid", Fvalue: "not a slice"}
	res = utilArraysEqualsRange([]interface{}{badObj, int64(0), int64(0), badObj, int64(0), int64(0)})
	errBlk, ok = res.(*ghelpers.GErrBlk)
	if !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("Expected IllegalArgumentException for unsupported array type, got %v", res)
	}
}

func TestArraysEqualsRange_AllPrimitiveTypes(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool()

	// byte[] and boolean[]
	for _, arrType := range []uint8{object.T_BYTE, object.T_BOOLEAN} {
		a := object.Make1DimArray(arrType, 5)
		b := object.Make1DimArray(arrType, 6)
		va := a.FieldTable["value"].Fvalue.([]types.JavaByte)
		vb := b.FieldTable["value"].Fvalue.([]types.JavaByte)
		va[0], va[1], va[2], va[3], va[4] = 0, 1, 0, 1, 0
		vb[0], vb[1], vb[2], vb[3], vb[4], vb[5] = 1, 1, 1, 0, 1, 1

		// a[1:4] == [1,0,1], b[2:5] == [1,0,1] -> true
		if utilArraysEqualsRange([]interface{}{a, int64(1), int64(4), b, int64(2), int64(5)}) != types.JavaBoolTrue {
			t.Errorf("Expected true for equal %d ranges", arrType)
		}
		// a[0:3] == [0,1,0], b[2:5] == [1,0,1] -> false
		if utilArraysEqualsRange([]interface{}{a, int64(0), int64(3), b, int64(2), int64(5)}) != types.JavaBoolFalse {
			t.Errorf("Expected false for unequal %d ranges", arrType)
		}
		// Different lengths -> false
		if utilArraysEqualsRange([]interface{}{a, int64(1), int64(4), b, int64(2), int64(4)}) != types.JavaBoolFalse {
			t.Errorf("Expected false for different length %d ranges", arrType)
		}
		// Empty ranges at end -> true
		if utilArraysEqualsRange([]interface{}{a, int64(5), int64(5), b, int64(6), int64(6)}) != types.JavaBoolTrue {
			t.Errorf("Expected true for empty %d ranges", arrType)
		}
	}

	// char[], short[], int[], long[]
	for _, arrType := range []uint8{object.T_CHAR, object.T_SHORT, object.T_INT, object.T_LONG} {
		a := object.Make1DimArray(arrType, 5)
		b := object.Make1DimArray(arrType, 5)
		va := a.FieldTable["value"].Fvalue.([]int64)
		vb := b.FieldTable["value"].Fvalue.([]int64)
		va[0], va[1], va[2], va[3], va[4] = 10, 20, 30, 40, 50
		vb[0], vb[1], vb[2], vb[3], vb[4] = 99, 99, 20, 30, 40

		if utilArraysEqualsRange([]interface{}{a, int64(1), int64(4), b, int64(2), int64(5)}) != types.JavaBoolTrue {
			t.Errorf("Expected true for equal %d ranges", arrType)
		}
		if utilArraysEqualsRange([]interface{}{a, int64(1), int64(4), b, int64(1), int64(4)}) != types.JavaBoolFalse {
			t.Errorf("Expected false for unequal %d ranges", arrType)
		}
		if utilArraysEqualsRange([]interface{}{a, int64(0), int64(2), b, int64(2), int64(5)}) != types.JavaBoolFalse {
			t.Errorf("Expected false for different length %d ranges", arrType)
		}
		if utilArraysEqualsRange([]interface{}{a, int64(2), int64(2), b, int64(0), int64(0)}) != types.JavaBoolTrue {
			t.Errorf("Expected true for empty %d ranges", arrType)
		}
	}

	// float[], double[]
	for _, arrType := range []uint8{object.T_FLOAT, object.T_DOUBLE} {
		a := object.Make1DimArray(arrType, 4)
		b := object.Make1DimArray(arrType, 4)
		va := a.FieldTable["value"].Fvalue.([]float64)
		vb := b.FieldTable["value"].Fvalue.([]float64)
		va[0], va[1], va[2], va[3] = 1.5, 2.5, 3.5, 4.5
		vb[0], vb[1], vb[2], vb[3] = 0.0, 1.5, 2.5, 3.5

		if utilArraysEqualsRange([]interface{}{a, int64(0), int64(3), b, int64(1), int64(4)}) != types.JavaBoolTrue {
			t.Errorf("Expected true for equal %d ranges", arrType)
		}
		if utilArraysEqualsRange([]interface{}{a, int64(0), int64(3), b, int64(0), int64(3)}) != types.JavaBoolFalse {
			t.Errorf("Expected false for unequal %d ranges", arrType)
		}
		if utilArraysEqualsRange([]interface{}{a, int64(4), int64(4), b, int64(0), int64(0)}) != types.JavaBoolTrue {
			t.Errorf("Expected true for empty %d ranges", arrType)
		}
	}
}

func TestArraysEqualsRange_FloatAndDoubleSpecialValues(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool()

	posZero := 0.0
	negZero := math.Copysign(0.0, -1.0)
	nan := math.NaN()
	posInf := math.Inf(1)
	negInf := math.Inf(-1)

	for _, arrType := range []uint8{object.T_FLOAT, object.T_DOUBLE} {
		a := object.Make1DimArray(arrType, 4)
		b := object.Make1DimArray(arrType, 4)
		va := a.FieldTable["value"].Fvalue.([]float64)
		vb := b.FieldTable["value"].Fvalue.([]float64)

		// NaN == NaN, -0.0 == -0.0, +Inf == +Inf -> true
		va[0], va[1], va[2], va[3] = nan, negZero, posInf, negInf
		vb[0], vb[1], vb[2], vb[3] = nan, negZero, posInf, negInf
		if utilArraysEqualsRange([]interface{}{a, int64(0), int64(4), b, int64(0), int64(4)}) != types.JavaBoolTrue {
			t.Errorf("Expected true for identical special float values (type %d)", arrType)
		}

		// +0.0 vs -0.0 -> false per Java Arrays.equals spec
		vb[1] = posZero
		if utilArraysEqualsRange([]interface{}{a, int64(1), int64(2), b, int64(1), int64(2)}) != types.JavaBoolFalse {
			t.Errorf("Expected false for -0.0 vs +0.0 (type %d)", arrType)
		}

		// NaN vs 1.0 -> false
		vb[0] = 1.0
		if utilArraysEqualsRange([]interface{}{a, int64(0), int64(1), b, int64(0), int64(1)}) != types.JavaBoolFalse {
			t.Errorf("Expected false for NaN vs 1.0 (type %d)", arrType)
		}

		// +Inf vs -Inf -> false
		if utilArraysEqualsRange([]interface{}{a, int64(2), int64(3), b, int64(3), int64(4)}) != types.JavaBoolFalse {
			t.Errorf("Expected false for +Inf vs -Inf (type %d)", arrType)
		}
	}
}

func TestArraysEqualsRange_ObjectArray(t *testing.T) {
	globals.InitGlobals("test")
	stringPool.PreloadArrayClassesToStringPool()

	a := object.Make1DimRefArray("java/lang/Object;", 4)
	b := object.Make1DimRefArray("java/lang/Object;", 4)
	va := a.FieldTable["value"].Fvalue.([]*object.Object)
	vb := b.FieldTable["value"].Fvalue.([]*object.Object)

	va[0] = object.StringObjectFromGoString("ignore")
	va[1] = object.StringObjectFromGoString("hello")
	va[2] = nil
	va[3] = object.StringObjectFromGoString("world")

	vb[0] = object.StringObjectFromGoString("hello")
	vb[1] = nil
	vb[2] = object.StringObjectFromGoString("world")
	vb[3] = object.StringObjectFromGoString("other")

	if utilArraysEqualsRange([]interface{}{a, int64(1), int64(4), b, int64(0), int64(3)}) != types.JavaBoolTrue {
		t.Errorf("Expected true for equal Object[] ranges")
	}
	if utilArraysEqualsRange([]interface{}{a, int64(0), int64(3), b, int64(0), int64(3)}) != types.JavaBoolFalse {
		t.Errorf("Expected false for unequal Object[] ranges")
	}
	if utilArraysEqualsRange([]interface{}{a, int64(1), int64(3), b, int64(0), int64(3)}) != types.JavaBoolFalse {
		t.Errorf("Expected false for different length Object[] ranges")
	}
}
