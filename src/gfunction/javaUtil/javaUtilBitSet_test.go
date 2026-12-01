/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaUtil

import (
	"container/list"
	"errors"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"testing"
)

func setupTestGlobals() *globals.Globals {
	globals.InitGlobals("test")
	g := globals.GetGlobalRef()
	g.FuncInstantiateClass = func(classname string, frameStack *list.List) (any, error) {
		return object.MakeEmptyObjectWithClassName(&classname), nil
	}
	return g
}

func TestBitSet_Basic(t *testing.T) {
	setupTestGlobals()

	self := object.MakeEmptyObjectWithClassName(new("java/util/BitSet"))
	bitsetInit([]interface{}{self})

	// Test isEmpty
	if bitsetIsEmpty([]interface{}{self}) != types.JavaBoolTrue {
		t.Errorf("Expected empty BitSet")
	}

	// Test set and get
	bitsetSet([]interface{}{self, int64(10)})
	if bitsetGet([]interface{}{self, int64(10)}) != types.JavaBoolTrue {
		t.Errorf("Expected bit 10 to be set")
	}
	if bitsetGet([]interface{}{self, int64(11)}) != types.JavaBoolFalse {
		t.Errorf("Expected bit 11 to be false")
	}

	// Test cardinality
	if bitsetCardinality([]interface{}{self}) != int64(1) {
		t.Errorf("Expected cardinality 1, got %d", bitsetCardinality([]interface{}{self}))
	}

	// Test clear
	bitsetClear([]interface{}{self, int64(10)})
	if bitsetGet([]interface{}{self, int64(10)}) != types.JavaBoolFalse {
		t.Errorf("Expected bit 10 to be cleared")
	}
	if bitsetIsEmpty([]interface{}{self}) != types.JavaBoolTrue {
		t.Errorf("Expected empty BitSet after clear")
	}
}

func TestBitSet_Range(t *testing.T) {
	setupTestGlobals()
	self := object.MakeEmptyObjectWithClassName(new("java/util/BitSet"))
	bitsetInit([]interface{}{self})

	bitsetSetRange([]interface{}{self, int64(10), int64(20)})
	for i := int64(10); i < 20; i++ {
		if bitsetGet([]interface{}{self, i}) != types.JavaBoolTrue {
			t.Errorf("Expected bit %d to be set", i)
		}
	}
	if bitsetGet([]interface{}{self, int64(9)}) != types.JavaBoolFalse {
		t.Errorf("Expected bit 9 to be false")
	}
	if bitsetGet([]interface{}{self, int64(20)}) != types.JavaBoolFalse {
		t.Errorf("Expected bit 20 to be false")
	}

	if bitsetCardinality([]interface{}{self}) != int64(10) {
		t.Errorf("Expected cardinality 10, got %d", bitsetCardinality([]interface{}{self}))
	}

	bitsetClearRange([]interface{}{self, int64(15), int64(25)})
	for i := int64(10); i < 15; i++ {
		if bitsetGet([]interface{}{self, i}) != types.JavaBoolTrue {
			t.Errorf("Expected bit %d to remain set", i)
		}
	}
	for i := int64(15); i < 25; i++ {
		if bitsetGet([]interface{}{self, i}) != types.JavaBoolFalse {
			t.Errorf("Expected bit %d to be cleared", i)
		}
	}
}

func TestBitSet_Bitwise(t *testing.T) {
	setupTestGlobals()
	bs1 := object.MakeEmptyObjectWithClassName(new("java/util/BitSet"))
	bitsetInit([]interface{}{bs1})
	bitsetSetRange([]interface{}{bs1, int64(0), int64(10)})

	bs2 := object.MakeEmptyObjectWithClassName(new("java/util/BitSet"))
	bitsetInit([]interface{}{bs2})
	bitsetSetRange([]interface{}{bs2, int64(5), int64(15)})

	// Test Intersects
	if bitsetIntersects([]interface{}{bs1, bs2}) != types.JavaBoolTrue {
		t.Errorf("Expected intersection")
	}

	// Test And
	bsAnd := bitsetClone([]interface{}{list.New(), bs1}).(*object.Object)
	bitsetAnd([]interface{}{bsAnd, bs2})
	if bitsetCardinality([]interface{}{bsAnd}) != int64(5) {
		t.Errorf("Expected cardinality 5 after AND, got %d", bitsetCardinality([]interface{}{bsAnd}))
	}

	// Test Or
	bsOr := bitsetClone([]interface{}{list.New(), bs1}).(*object.Object)
	bitsetOr([]interface{}{bsOr, bs2})
	if bitsetCardinality([]interface{}{bsOr}) != int64(15) {
		t.Errorf("Expected cardinality 15 after OR, got %d", bitsetCardinality([]interface{}{bsOr}))
	}

	// Test Xor
	bsXor := bitsetClone([]interface{}{list.New(), bs1}).(*object.Object)
	bitsetXor([]interface{}{bsXor, bs2})
	if bitsetCardinality([]interface{}{bsXor}) != int64(10) {
		t.Errorf("Expected cardinality 10 after XOR, got %d", bitsetCardinality([]interface{}{bsXor}))
	}

	// Test AndNot
	bsAndNot := bitsetClone([]interface{}{list.New(), bs1}).(*object.Object)
	bitsetAndNot([]interface{}{bsAndNot, bs2})
	if bitsetCardinality([]interface{}{bsAndNot}) != int64(5) {
		t.Errorf("Expected cardinality 5 after ANDNOT, got %d", bitsetCardinality([]interface{}{bsAndNot}))
	}
}

func TestBitSet_Search(t *testing.T) {
	setupTestGlobals()
	self := object.MakeEmptyObjectWithClassName(new("java/util/BitSet"))
	bitsetInit([]interface{}{self})

	bitsetSet([]interface{}{self, int64(10)})
	bitsetSet([]interface{}{self, int64(20)})

	if bitsetNextSetBit([]interface{}{self, int64(0)}) != int64(10) {
		t.Errorf("Expected nextSetBit(0) = 10")
	}
	if bitsetNextSetBit([]interface{}{self, int64(11)}) != int64(20) {
		t.Errorf("Expected nextSetBit(11) = 20")
	}
	if bitsetNextSetBit([]interface{}{self, int64(21)}) != int64(-1) {
		t.Errorf("Expected nextSetBit(21) = -1")
	}

	if bitsetNextClearBit([]interface{}{self, int64(10)}) != int64(11) {
		t.Errorf("Expected nextClearBit(10) = 11")
	}

	if bitsetPreviousSetBit([]interface{}{self, int64(25)}) != int64(20) {
		t.Errorf("Expected previousSetBit(25) = 20")
	}
	if bitsetPreviousSetBit([]interface{}{self, int64(19)}) != int64(10) {
		t.Errorf("Expected previousSetBit(19) = 10")
	}
	if bitsetPreviousSetBit([]interface{}{self, int64(9)}) != int64(-1) {
		t.Errorf("Expected previousSetBit(9) = -1")
	}
}

func TestBitSet_Conversion(t *testing.T) {
	setupTestGlobals()
	self := object.MakeEmptyObjectWithClassName(new("java/util/BitSet"))
	bitsetInit([]interface{}{self})

	bitsetSet([]interface{}{self, int64(0)})
	bitsetSet([]interface{}{self, int64(10)})

	bytesObj, ok := bitsetToByteArray([]interface{}{self}).(*object.Object)
	if !ok {
		t.Fatalf("Expected Java byte array object")
	}
	bytes, ok := bytesObj.FieldTable["value"].Fvalue.([]types.JavaByte)
	if !ok || bytesObj.FieldTable["value"].Ftype != types.JavaByteArray {
		t.Fatalf("Expected byte[] value, got %T", bytesObj.FieldTable["value"].Fvalue)
	}
	if len(bytes) != 2 {
		t.Errorf("Expected 2 bytes, got %d", len(bytes))
	}
	if bytes[0] != 1 || bytes[1] != 4 {
		t.Errorf("Expected byte[] contents [1 4], got %v", bytes)
	}

	longsObj, ok := bitsetToLongArray([]interface{}{self}).(*object.Object)
	if !ok {
		t.Fatalf("Expected Java long array object")
	}
	longs, ok := longsObj.FieldTable["value"].Fvalue.([]int64)
	if !ok || longsObj.FieldTable["value"].Ftype != types.LongArray {
		t.Fatalf("Expected long[] value, got %T", longsObj.FieldTable["value"].Fvalue)
	}
	if len(longs) != 1 {
		t.Errorf("Expected 1 long, got %d", len(longs))
	}
	if longs[0] != 1025 {
		t.Errorf("Expected long[] contents [1025], got %v", longs)
	}

	sObj, ok := bitsetToString([]interface{}{self}).(*object.Object)
	if !ok {
		t.Fatalf("Expected Java String object")
	}
	s := object.GoStringFromStringObject(sObj)
	if s != "{0, 10}" {
		t.Errorf("Expected \"{0, 10}\", got %q", s)
	}
}

func TestBitSet_ValueOf(t *testing.T) {
	setupTestGlobals()
	frameStack := list.New()

	// Test valueOf(long[])
	initialLongs := []int64{0b1011} // bits 0, 1, 3 are set. value 11.
	longArray := object.MakeEmptyObjectWithClassName(new("long[]"))
	longArray.FieldTable["value"] = object.Field{Ftype: types.LongArray, Fvalue: initialLongs}

	resLongs := bitsetValueOfLongs([]interface{}{frameStack, longArray})
	bsLongs := resLongs.(*object.Object)

	if bitsetGet([]interface{}{bsLongs, int64(0)}) != types.JavaBoolTrue ||
		bitsetGet([]interface{}{bsLongs, int64(1)}) != types.JavaBoolTrue ||
		bitsetGet([]interface{}{bsLongs, int64(2)}) != types.JavaBoolFalse ||
		bitsetGet([]interface{}{bsLongs, int64(3)}) != types.JavaBoolTrue {
		t.Errorf("valueOf(long[]) failed")
	}

	// Test valueOf(byte[])
	initialBytes := []int8{0b1011} // bits 0, 1, 3 are set. value 11.
	byteArray := object.MakeEmptyObjectWithClassName(new("byte[]"))
	byteArray.FieldTable["value"] = object.Field{Ftype: types.JavaByteArray, Fvalue: initialBytes}

	resBytes := bitsetValueOfBytes([]interface{}{frameStack, byteArray})
	bsBytes := resBytes.(*object.Object)

	if bitsetGet([]interface{}{bsBytes, int64(0)}) != types.JavaBoolTrue ||
		bitsetGet([]interface{}{bsBytes, int64(1)}) != types.JavaBoolTrue ||
		bitsetGet([]interface{}{bsBytes, int64(2)}) != types.JavaBoolFalse ||
		bitsetGet([]interface{}{bsBytes, int64(3)}) != types.JavaBoolTrue {
		t.Errorf("valueOf(byte[]) failed")
	}

	// Test valueOf([J) with raw slice
	rawLongs := []int64{0x1, 0x2}
	resRawLongs := bitsetValueOfLongs([]interface{}{frameStack, rawLongs})
	bsRawLongs := resRawLongs.(*object.Object)
	bitsRawLongs, _ := getBitsFromObject(bsRawLongs)
	if len(bitsRawLongs) != 2 || bitsRawLongs[0] != 1 || bitsRawLongs[1] != 2 {
		t.Errorf("valueOf([J) with raw slice failed: %v", bitsRawLongs)
	}

	// Test valueOf([B) with raw slice and byte[] vs uint8[]
	rawBytes := []byte{0x1, 0x2}
	resRawBytes := bitsetValueOfBytes([]interface{}{frameStack, rawBytes})
	bsRawBytes := resRawBytes.(*object.Object)
	bitsRawBytes, _ := getBitsFromObject(bsRawBytes)
	if len(bitsRawBytes) != 1 || bitsRawBytes[0] != 0x0201 {
		t.Errorf("valueOf([B) with raw []byte failed: %x", bitsRawBytes[0])
	}
}

func TestBitSet_ContextAwareAllocations(t *testing.T) {
	g := setupTestGlobals()
	Load_Util_BitSet()

	signatures := []string{
		"java/util/BitSet.get(II)Ljava/util/BitSet;",
		"java/util/BitSet.clone()Ljava/lang/Object;",
		"java/util/BitSet.valueOf([B)Ljava/util/BitSet;",
		"java/util/BitSet.valueOf([J)Ljava/util/BitSet;",
	}
	for _, signature := range signatures {
		if !ghelpers.MethodSignatures[signature].NeedsContext {
			t.Errorf("Expected %s to require frame context", signature)
		}
	}

	frameStack := list.New()
	var instantiatedStacks []*list.List
	g.FuncInstantiateClass = func(classname string, fs *list.List) (any, error) {
		instantiatedStacks = append(instantiatedStacks, fs)
		return object.MakeEmptyObjectWithClassName(&classname), nil
	}

	self := object.MakeEmptyObjectWithClassName(new("java/util/BitSet"))
	setBitsToObject(self, []uint64{3})
	bitsetClone([]interface{}{frameStack, self})
	bitsetGetRange([]interface{}{frameStack, self, int64(0), int64(2)})

	longArray := object.MakeEmptyObjectWithClassName(new("[J"))
	longArray.FieldTable["value"] = object.Field{Ftype: types.LongArray, Fvalue: []int64{3}}
	bitsetValueOfLongs([]interface{}{frameStack, longArray})

	byteArray := object.MakeEmptyObjectWithClassName(new("[B"))
	byteArray.FieldTable["value"] = object.Field{Ftype: types.JavaByteArray, Fvalue: []types.JavaByte{3}}
	bitsetValueOfBytes([]interface{}{frameStack, byteArray})

	if len(instantiatedStacks) != len(signatures) {
		t.Fatalf("Expected %d class allocations, got %d", len(signatures), len(instantiatedStacks))
	}
	for i, fs := range instantiatedStacks {
		if fs != frameStack {
			t.Errorf("Allocation %d received frame stack %p, want %p", i, fs, frameStack)
		}
	}
}

func TestBitSet_AllocationErrors(t *testing.T) {
	g := setupTestGlobals()
	frameStack := list.New()
	self := object.MakeEmptyObjectWithClassName(new("java/util/BitSet"))
	setBitsToObject(self, []uint64{1})
	longArray := object.MakeEmptyObjectWithClassName(new("[J"))
	longArray.FieldTable["value"] = object.Field{Ftype: types.LongArray, Fvalue: []int64{1}}
	byteArray := object.MakeEmptyObjectWithClassName(new("[B"))
	byteArray.FieldTable["value"] = object.Field{Ftype: types.JavaByteArray, Fvalue: []types.JavaByte{1}}

	g.FuncInstantiateClass = func(string, *list.List) (any, error) {
		return nil, errors.New("test allocation failure")
	}
	calls := []struct {
		name string
		call func() interface{}
	}{
		{name: "clone", call: func() interface{} { return bitsetClone([]interface{}{frameStack, self}) }},
		{name: "get range", call: func() interface{} { return bitsetGetRange([]interface{}{frameStack, self, int64(0), int64(1)}) }},
		{name: "valueOf(byte[])", call: func() interface{} { return bitsetValueOfBytes([]interface{}{frameStack, byteArray}) }},
		{name: "valueOf(long[])", call: func() interface{} { return bitsetValueOfLongs([]interface{}{frameStack, longArray}) }},
	}
	for _, test := range calls {
		if _, ok := test.call().(*ghelpers.GErrBlk); !ok {
			t.Errorf("%s should return a G-function error block on allocation failure", test.name)
		}
	}
}

func TestBitSet_ValueOfNullAndEmptyArrays(t *testing.T) {
	setupTestGlobals()
	frameStack := list.New()
	for name, call := range map[string]func([]interface{}) interface{}{
		"byte[]": bitsetValueOfBytes,
		"long[]": bitsetValueOfLongs,
	} {
		if _, ok := call([]interface{}{frameStack, object.Null}).(*ghelpers.GErrBlk); !ok {
			t.Errorf("valueOf(%s) with null should return a G-function error block", name)
		}
	}

	emptyLongs := object.MakeEmptyObjectWithClassName(new("[J"))
	emptyLongs.FieldTable["value"] = object.Field{Ftype: types.LongArray, Fvalue: []int64{}}
	emptyLongResult, ok := bitsetValueOfLongs([]interface{}{frameStack, emptyLongs}).(*object.Object)
	if !ok || len(mustGetBitsetBits(t, emptyLongResult)) != 0 {
		t.Fatalf("valueOf(empty long[]) should return an empty BitSet")
	}

	emptyBytes := object.MakeEmptyObjectWithClassName(new("[B"))
	emptyBytes.FieldTable["value"] = object.Field{Ftype: types.JavaByteArray, Fvalue: []types.JavaByte{}}
	emptyByteResult, ok := bitsetValueOfBytes([]interface{}{frameStack, emptyBytes}).(*object.Object)
	if !ok || len(mustGetBitsetBits(t, emptyByteResult)) != 0 {
		t.Fatalf("valueOf(empty byte[]) should return an empty BitSet")
	}
}

func TestBitSet_MultiwordConversionAndCloneIndependence(t *testing.T) {
	g := setupTestGlobals()
	frameStack := list.New()
	self := object.MakeEmptyObjectWithClassName(new("java/util/BitSet"))
	bitsetInit([]interface{}{self})
	for _, index := range []int64{0, 63, 64, 127, 130} {
		bitsetSet([]interface{}{self, index})
	}

	longsObj, ok := bitsetToLongArray([]interface{}{self}).(*object.Object)
	if !ok {
		t.Fatalf("Expected long[] object")
	}
	longs := longsObj.FieldTable["value"].Fvalue.([]int64)
	if len(longs) != 3 || uint64(longs[0]) != 0x8000000000000001 || uint64(longs[1]) != 0x8000000000000001 || longs[2] != 4 {
		t.Fatalf("Unexpected multiword long[] contents: %#v", longs)
	}
	longsArray := object.MakeEmptyObjectWithClassName(new("[J"))
	longsArray.FieldTable["value"] = object.Field{Ftype: types.LongArray, Fvalue: longs}
	fromLongs, ok := bitsetValueOfLongs([]interface{}{frameStack, longsArray}).(*object.Object)
	if !ok {
		t.Fatalf("valueOf(long[]) did not return BitSet")
	}
	for _, index := range []int64{0, 63, 64, 127, 130} {
		if bitsetGet([]interface{}{fromLongs, index}) != types.JavaBoolTrue {
			t.Errorf("valueOf(long[]) lost bit %d", index)
		}
	}

	bytesObj, ok := bitsetToByteArray([]interface{}{self}).(*object.Object)
	if !ok {
		t.Fatalf("Expected byte[] object")
	}
	bytes := bytesObj.FieldTable["value"].Fvalue.([]types.JavaByte)
	if len(bytes) != 17 || bytes[0] != 1 || bytes[7] != -128 || bytes[8] != 1 || bytes[15] != -128 || bytes[16] != 4 {
		t.Fatalf("Unexpected multiword byte[] contents: %v", bytes)
	}
	bytesArray := object.MakeEmptyObjectWithClassName(new("[B"))
	bytesArray.FieldTable["value"] = object.Field{Ftype: types.JavaByteArray, Fvalue: bytes}
	fromBytes, ok := bitsetValueOfBytes([]interface{}{frameStack, bytesArray}).(*object.Object)
	if !ok {
		t.Fatalf("valueOf(byte[]) did not return BitSet")
	}
	for _, index := range []int64{0, 63, 64, 127, 130} {
		if bitsetGet([]interface{}{fromBytes, index}) != types.JavaBoolTrue {
			t.Errorf("valueOf(byte[]) lost bit %d", index)
		}
	}

	g.FuncInstantiateClass = func(classname string, _ *list.List) (any, error) {
		return object.MakeEmptyObjectWithClassName(&classname), nil
	}
	clone, ok := bitsetClone([]interface{}{frameStack, self}).(*object.Object)
	if !ok {
		t.Fatalf("clone did not return BitSet")
	}
	bitsetSet([]interface{}{clone, int64(1)})
	if bitsetGet([]interface{}{self, int64(1)}) != types.JavaBoolFalse {
		t.Fatal("Mutating clone changed the original BitSet")
	}
}

func mustGetBitsetBits(t *testing.T, self *object.Object) []uint64 {
	t.Helper()
	bits, err := getBitsFromObject(self)
	if err != nil {
		t.Fatalf("Could not read BitSet storage: %v", err)
	}
	return bits
}
