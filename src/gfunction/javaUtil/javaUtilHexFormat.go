/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2024-2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaUtil

import (
	"container/list"
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/statics"
	"jacobin/src/types"
	"strings"
)

func Load_Util_HexFormat() {

	ghelpers.MethodSignatures["java/util/HexFormat.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  hexFormatClinit,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.delimiter()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  hfDelimiter,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.equals(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  hfEquals,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.formatHex(Ljava/lang/Appendable;[B)Ljava/lang/Appendable;"] =
		ghelpers.GMeth{
			ParamSlots:   2,
			NeedsContext: true,
			GFunction:    hfFormatHexAppendable,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.formatHex(Ljava/lang/Appendable;[BII)Ljava/lang/Appendable;"] =
		ghelpers.GMeth{
			ParamSlots:   4,
			NeedsContext: true,
			GFunction:    hfFormatHexAppendable,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.formatHex([B)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  hfFormatHexFromBytes,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.formatHex([BII)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  hfFormatHexFromBytes,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.fromHexDigit(I)I"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  hfFromHexDigit,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.fromHexDigits(Ljava/lang/CharSequence;)I"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  hfFromHexDigits,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.fromHexDigits(Ljava/lang/CharSequence;II)I"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  hfFromHexDigitsRange,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.fromHexDigitsToLong(Ljava/lang/CharSequence;)J"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  hfFromHexDigitsToLong,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.fromHexDigitsToLong(Ljava/lang/CharSequence;II)J"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  hfFromHexDigitsToLongRange,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.hashCode()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  hfHashCode,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.isHexDigit(I)Z"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  hfIsHexDigit,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.isUpperCase()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  hfIsUpperCase,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.of()Ljava/util/HexFormat;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  hfOf,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.ofDelimiter(Ljava/lang/String;)Ljava/util/HexFormat;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  hfOfDelimiter,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.parseHex(Ljava/lang/CharSequence;)[B"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  hfParseHexCharSequence,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.parseHex(Ljava/lang/CharSequence;II)[B"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  hfParseHexCharSequenceRange,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.parseHex([CII)[B"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  hfParseHexChars,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.prefix()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  hfPrefix,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.suffix()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  hfSuffix,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.toHexDigits(B)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  hfByteToHexDigits,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.toHexDigits(C)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  hfCharToHexDigits,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.toHexDigits(I)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  hfIntToHexDigits,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.toHexDigits(J)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  hfLongToHexDigits,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.toHexDigits(JI)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  hfLongToHexDigits,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.toHexDigits(Ljava/lang/Appendable;B)Ljava/lang/Appendable;"] =
		ghelpers.GMeth{
			ParamSlots:   2,
			NeedsContext: true,
			GFunction:    hfToHexDigitsAppendable,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.toHexDigits(S)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  hfShortToHexDigits,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.toHighHexDigit(I)C"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  hfToHighHexDigit,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.toLowHexDigit(I)C"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  hfToLowHexDigit,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  hfToString,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.withDelimiter(Ljava/lang/String;)Ljava/util/HexFormat;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  hfWithDelimiter,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.withLowerCase()Ljava/util/HexFormat;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  hfWithLowerCase,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.withPrefix(Ljava/lang/String;)Ljava/util/HexFormat;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  hfWithPrefix,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.withSuffix(Ljava/lang/String;)Ljava/util/HexFormat;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  hfWithSuffix,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.withUpperCase()Ljava/util/HexFormat;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  hfWithUpperCase,
		}
}

var (
	hfUppercaseDigits = []types.JavaByte{
		'0', '1', '2', '3', '4', '5', '6', '7',
		'8', '9', 'A', 'B', 'C', 'D', 'E', 'F',
	}
	hfLowercaseDigits = []types.JavaByte{
		'0', '1', '2', '3', '4', '5', '6', '7',
		'8', '9', 'a', 'b', 'c', 'd', 'e', 'f',
	}
)

// <clinit> for class HexFormat
func hexFormatClinit([]interface{}) interface{} {
	DIGITS := []types.JavaByte{
		-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
		-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
		-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
		0, 1, 2, 3, 4, 5, 6, 7, 8, 9, -1, -1, -1, -1, -1, -1,
		-1, 10, 11, 12, 13, 14, 15, -1, -1, -1, -1, -1, -1, -1, -1, -1,
		-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
		-1, 10, 11, 12, 13, 14, 15, -1, -1, -1, -1, -1, -1, -1, -1, -1,
		-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
		-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
		-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
		-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
		-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
		-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
		-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
		-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
		-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
	}
	statics.AddStatic("java/util/HexFormat.DIGITS", statics.Static{Type: types.JavaByteArray, Value: DIGITS})
	statics.AddStatic("java/util/HexFormat.UPPERCASE_DIGITS", statics.Static{Type: types.JavaByteArray, Value: hfUppercaseDigits})
	statics.AddStatic("java/util/HexFormat.LOWERCASE_DIGITS", statics.Static{Type: types.JavaByteArray, Value: hfLowercaseDigits})

	obj := mkHexFormatObject([]types.JavaByte{}, []types.JavaByte{}, []types.JavaByte{}, hfLowercaseDigits)
	statics.AddStatic("java/util/HexFormat.HEX_FORMAT", statics.Static{Type: "Ljava/util/HexFormat;", Value: obj})
	statics.AddStatic("java/util/HexFormat.EMPTY_BYTES", statics.Static{Type: types.JavaByteArray, Value: []types.JavaByte{}})
	statics.AddStatic("java/util/HexFormat.jla", statics.Static{Type: types.Int, Value: 42})

	return nil
}

// Make a new HexFormat object and return the object struct to caller.
func mkHexFormatObject(delimiter, prefix, suffix, digits []types.JavaByte) *object.Object {
	className := "java/util/HexFormat"
	obj := object.MakeEmptyObjectWithClassName(&className)

	obj.FieldTable["delimiter"] = object.Field{Ftype: types.JavaByteArray, Fvalue: delimiter}
	obj.FieldTable["prefix"] = object.Field{Ftype: types.JavaByteArray, Fvalue: prefix}
	obj.FieldTable["suffix"] = object.Field{Ftype: types.JavaByteArray, Fvalue: suffix}
	obj.FieldTable["digits"] = object.Field{Ftype: types.JavaByteArray, Fvalue: digits}

	return obj
}

func hfEnsureTemplate() *object.Object {
	if v := statics.GetStaticValue("java/util/HexFormat", "HEX_FORMAT"); v != nil {
		if obj, ok := v.(*object.Object); ok && obj != nil && !object.IsNull(obj) {
			return obj
		}
	}
	hexFormatClinit(nil)
	return statics.GetStaticValue("java/util/HexFormat", "HEX_FORMAT").(*object.Object)
}

func hfGetReceiver(params []interface{}, methodName string) (*object.Object, *ghelpers.GErrBlk) {
	if len(params) < 1 || params[0] == nil {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, methodName+": HexFormat receiver is null")
	}
	obj, ok := params[0].(*object.Object)
	if !ok || object.IsNull(obj) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, methodName+": HexFormat receiver is null")
	}
	return obj, nil
}

func hfGetDigits(obj *object.Object) []types.JavaByte {
	fld, ok := obj.FieldTable["digits"]
	if !ok || fld.Fvalue == nil {
		return hfLowercaseDigits
	}
	switch v := fld.Fvalue.(type) {
	case []types.JavaByte:
		if len(v) >= 16 {
			return v
		}
	case []byte:
		if len(v) >= 16 {
			return object.JavaByteArrayFromGoByteArray(v)
		}
	}
	return hfLowercaseDigits
}

func hfIsUpperCaseBool(obj *object.Object) bool {
	digits := hfGetDigits(obj)
	return digits[15] == 'F'
}

func hfExtractStringBytes(param interface{}, paramName string) ([]types.JavaByte, *ghelpers.GErrBlk) {
	if param == nil {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, paramName)
	}
	strObj, ok := param.(*object.Object)
	if !ok || object.IsNull(strObj) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, paramName)
	}
	fld, ok := strObj.FieldTable["value"]
	if !ok || fld.Fvalue == nil {
		return []types.JavaByte{}, nil
	}
	switch v := fld.Fvalue.(type) {
	case []types.JavaByte:
		return v, nil
	case []byte:
		return object.JavaByteArrayFromGoByteArray(v), nil
	default:
		return nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("%s: expected String, got value type %T", paramName, fld.Fvalue))
	}
}

func hfExtractByteArray(param interface{}, methodName string) ([]byte, *ghelpers.GErrBlk) {
	if param == nil {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, methodName+": bytes is null")
	}
	arrObj, ok := param.(*object.Object)
	if !ok || object.IsNull(arrObj) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, methodName+": bytes is null")
	}
	fld, ok := arrObj.FieldTable["value"]
	if !ok {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, methodName+": byte array missing value field")
	}
	switch v := fld.Fvalue.(type) {
	case []types.JavaByte:
		return object.GoByteArrayFromJavaByteArray(v), nil
	case []byte:
		return v, nil
	default:
		return nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("%s: Expected []types.JavaByte, observed %s", methodName, fld.Ftype))
	}
}

func hfJavaStringHash(s string) int32 {
	var h int32
	for _, r := range s {
		h = 31*h + int32(r)
	}
	return h
}

func hfToString(params []interface{}) interface{} {
	obj, errBlk := hfGetReceiver(params, "hfToString")
	if errBlk != nil {
		return errBlk
	}
	str := fmt.Sprintf("uppercase: %v, delimiter: \"%s\", prefix: \"%s\", suffix: \"%s\"",
		hfIsUpperCaseBool(obj),
		hfGetFieldString(obj, "delimiter"),
		hfGetFieldString(obj, "prefix"),
		hfGetFieldString(obj, "suffix"))
	return object.StringObjectFromGoString(str)
}

func hfDelimiter(params []interface{}) interface{} {
	obj, errBlk := hfGetReceiver(params, "hfDelimiter")
	if errBlk != nil {
		return errBlk
	}
	return object.StringObjectFromGoString(hfGetFieldString(obj, "delimiter"))
}

func hfPrefix(params []interface{}) interface{} {
	obj, errBlk := hfGetReceiver(params, "hfPrefix")
	if errBlk != nil {
		return errBlk
	}
	return object.StringObjectFromGoString(hfGetFieldString(obj, "prefix"))
}

func hfSuffix(params []interface{}) interface{} {
	obj, errBlk := hfGetReceiver(params, "hfSuffix")
	if errBlk != nil {
		return errBlk
	}
	return object.StringObjectFromGoString(hfGetFieldString(obj, "suffix"))
}

// "java/util/HexFormat.isUpperCase()Z"
func hfIsUpperCase(params []interface{}) interface{} {
	obj, errBlk := hfGetReceiver(params, "hfIsUpperCase")
	if errBlk != nil {
		return errBlk
	}
	if hfIsUpperCaseBool(obj) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

// "java/util/HexFormat.hashCode()I"
// Matches OpenJDK: 31 * Objects.hash(delimiter, prefix, suffix) + Boolean.hashCode(isUpperCase)
func hfHashCode(params []interface{}) interface{} {
	obj, errBlk := hfGetReceiver(params, "hfHashCode")
	if errBlk != nil {
		return errBlk
	}
	delim := hfGetFieldString(obj, "delimiter")
	prefix := hfGetFieldString(obj, "prefix")
	suffix := hfGetFieldString(obj, "suffix")

	var result int32 = 1
	result = 31*result + hfJavaStringHash(delim)
	result = 31*result + hfJavaStringHash(prefix)
	result = 31*result + hfJavaStringHash(suffix)

	var boolHash int32 = 1237
	if hfIsUpperCaseBool(obj) {
		boolHash = 1231
	}
	result = 31*result + boolHash
	return int64(result)
}

// "java/util/HexFormat.isHexDigit(I)Z"
func hfIsHexDigit(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfIsHexDigit: missing character parameter")
	}
	arg, ok := params[0].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("hfIsHexDigit: expected int, got %T", params[0]))
	}
	ch := int32(arg)
	if (ch >= '0' && ch <= '9') || (ch >= 'A' && ch <= 'F') || (ch >= 'a' && ch <= 'f') {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func hfByteToHexDigits(params []interface{}) interface{} {
	obj, errBlk := hfGetReceiver(params, "hfByteToHexDigits")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfByteToHexDigits: missing value")
	}
	input, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("hfByteToHexDigits: expected int64, got %T", params[1]))
	}
	var str string
	if hfIsUpperCaseBool(obj) {
		str = fmt.Sprintf("%02X", uint8(input))
	} else {
		str = fmt.Sprintf("%02x", uint8(input))
	}
	return object.StringObjectFromGoString(str)
}

func hfCharToHexDigits(params []interface{}) interface{} {
	obj, errBlk := hfGetReceiver(params, "hfCharToHexDigits")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfCharToHexDigits: missing value")
	}
	input, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("hfCharToHexDigits: expected int64, got %T", params[1]))
	}
	var str string
	if hfIsUpperCaseBool(obj) {
		str = fmt.Sprintf("%04X", uint16(input))
	} else {
		str = fmt.Sprintf("%04x", uint16(input))
	}
	return object.StringObjectFromGoString(str)
}

func hfIntToHexDigits(params []interface{}) interface{} {
	obj, errBlk := hfGetReceiver(params, "hfIntToHexDigits")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfIntToHexDigits: missing value")
	}
	input, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("hfIntToHexDigits: expected int64, got %T", params[1]))
	}
	var str string
	if hfIsUpperCaseBool(obj) {
		str = fmt.Sprintf("%08X", uint32(input))
	} else {
		str = fmt.Sprintf("%08x", uint32(input))
	}
	return object.StringObjectFromGoString(str)
}

func hfLongToHexDigits(params []interface{}) interface{} {
	obj, errBlk := hfGetReceiver(params, "hfLongToHexDigits")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfLongToHexDigits: missing value")
	}
	input, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("hfLongToHexDigits: expected int64, got %T", params[1]))
	}
	var str string
	if hfIsUpperCaseBool(obj) {
		str = fmt.Sprintf("%016X", uint64(input))
	} else {
		str = fmt.Sprintf("%016x", uint64(input))
	}
	if len(params) > 2 {
		digits64, ok := params[2].(int64)
		if !ok {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("hfLongToHexDigits: digits must be int, got %T", params[2]))
		}
		outlen := int(int32(digits64))
		if outlen < 0 || outlen > 16 {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("number of digits: %d", outlen))
		}
		str = str[len(str)-outlen:]
	}
	return object.StringObjectFromGoString(str)
}

func hfShortToHexDigits(params []interface{}) interface{} {
	obj, errBlk := hfGetReceiver(params, "hfShortToHexDigits")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfShortToHexDigits: missing value")
	}
	input, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("hfShortToHexDigits: expected int64, got %T", params[1]))
	}
	var str string
	if hfIsUpperCaseBool(obj) {
		str = fmt.Sprintf("%04X", uint16(input))
	} else {
		str = fmt.Sprintf("%04x", uint16(input))
	}
	return object.StringObjectFromGoString(str)
}

func hfFormatBytesToString(this *object.Object, byteArray []byte, fromIndex, toIndex int) string {
	if fromIndex == toIndex {
		return ""
	}
	upper := hfIsUpperCaseBool(this)
	delimiter := hfGetFieldString(this, "delimiter")
	prefix := hfGetFieldString(this, "prefix")
	suffix := hfGetFieldString(this, "suffix")

	var sb strings.Builder
	for ix := fromIndex; ix < toIndex; ix++ {
		if ix > fromIndex {
			sb.WriteString(delimiter)
		}
		sb.WriteString(prefix)
		if upper {
			fmt.Fprintf(&sb, "%02X", byteArray[ix])
		} else {
			fmt.Fprintf(&sb, "%02x", byteArray[ix])
		}
		sb.WriteString(suffix)
	}
	return sb.String()
}

func hfAppendToAppendable(fs *list.List, outObj *object.Object, text string, methodName string) *ghelpers.GErrBlk {
	className := object.GoStringFromStringPoolIndex(outObj.KlassName)
	if className == "java/lang/StringBuilder" || className == "java/lang/StringBuffer" {
		var existing []types.JavaByte
		if fld, ok := outObj.FieldTable["value"]; ok && fld.Fvalue != nil {
			switch v := fld.Fvalue.(type) {
			case []types.JavaByte:
				existing = v
			case []byte:
				existing = object.JavaByteArrayFromGoByteArray(v)
			}
		}
		if countFld, ok := outObj.FieldTable["count"]; ok {
			if c, ok := countFld.Fvalue.(int64); ok && c >= 0 && int(c) <= len(existing) {
				existing = existing[:c]
			}
		}
		addBytes := object.JavaByteArrayFromGoString(text)
		combined := make([]types.JavaByte, len(existing)+len(addBytes))
		copy(combined, existing)
		copy(combined[len(existing):], addBytes)
		newCount := int64(len(combined))
		outObj.FieldTable["value"] = object.Field{Ftype: types.JavaByteArray, Fvalue: combined}
		outObj.FieldTable["count"] = object.Field{Ftype: types.Int, Fvalue: newCount}
		if capFld, ok := outObj.FieldTable["capacity"]; ok {
			if capVal, ok := capFld.Fvalue.(int64); ok && newCount > capVal {
				outObj.FieldTable["capacity"] = object.Field{Ftype: types.Int, Fvalue: newCount + 16}
			}
		}
		return nil
	}

	strObj := object.StringObjectFromGoString(text)
	res, invoked := invokeFunctionalInterface(fs, outObj, "append", "(Ljava/lang/CharSequence;)Ljava/lang/Appendable;", strObj)
	if !invoked {
		return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, methodName+": Appendable.append(CharSequence) not found on "+className)
	}
	if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
		return errBlk
	}
	return nil
}

// Format a hex string from a byte slice.
// If fromIndex and toIndex are given in params, use their values.
func hfFormatHexFromBytes(params []interface{}) interface{} {
	this, errBlk := hfGetReceiver(params, "hfFormatHexFromBytes")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "hfFormatHexFromBytes: bytes is null")
	}
	byteArray, errBlk := hfExtractByteArray(params[1], "hfFormatHexFromBytes")
	if errBlk != nil {
		return errBlk
	}
	fromIndex := 0
	toIndex := len(byteArray)
	if len(params) > 2 {
		if len(params) < 4 {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfFormatHexFromBytes: missing index parameters")
		}
		f64, ok1 := params[2].(int64)
		t64, ok2 := params[3].(int64)
		if !ok1 || !ok2 {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfFormatHexFromBytes: invalid index parameters")
		}
		fromIndex = int(int32(f64))
		toIndex = int(int32(t64))
		if fromIndex < 0 || fromIndex > toIndex || toIndex > len(byteArray) {
			errMsg := fmt.Sprintf("hfFormatHexFromBytes: range [%d, %d) out of bounds for length %d", fromIndex, toIndex, len(byteArray))
			return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, errMsg)
		}
	}
	return object.StringObjectFromGoString(hfFormatBytesToString(this, byteArray, fromIndex, toIndex))
}

// "java/util/HexFormat.formatHex(Ljava/lang/Appendable;[B)Ljava/lang/Appendable;"
// "java/util/HexFormat.formatHex(Ljava/lang/Appendable;[BII)Ljava/lang/Appendable;"
func hfFormatHexAppendable(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	this, errBlk := hfGetReceiver(args, "hfFormatHexAppendable")
	if errBlk != nil {
		return errBlk
	}
	if len(args) < 2 || args[1] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "out")
	}
	outObj, ok := args[1].(*object.Object)
	if !ok || object.IsNull(outObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "out")
	}
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "bytes")
	}
	byteArray, errBlk := hfExtractByteArray(args[2], "hfFormatHexAppendable")
	if errBlk != nil {
		return errBlk
	}

	fromIndex := 0
	toIndex := len(byteArray)
	if len(args) > 3 {
		if len(args) < 5 {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfFormatHexAppendable: missing index parameters")
		}
		f64, ok1 := args[3].(int64)
		t64, ok2 := args[4].(int64)
		if !ok1 || !ok2 {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfFormatHexAppendable: invalid index parameters")
		}
		fromIndex = int(int32(f64))
		toIndex = int(int32(t64))
		if fromIndex < 0 || fromIndex > toIndex || toIndex > len(byteArray) {
			errMsg := fmt.Sprintf("hfFormatHexAppendable: range [%d, %d) out of bounds for length %d", fromIndex, toIndex, len(byteArray))
			return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, errMsg)
		}
	}

	formatted := hfFormatBytesToString(this, byteArray, fromIndex, toIndex)
	if formatted != "" {
		if errBlk := hfAppendToAppendable(fs, outObj, formatted, "hfFormatHexAppendable"); errBlk != nil {
			return errBlk
		}
	}
	return outObj
}

// "java/util/HexFormat.toHexDigits(Ljava/lang/Appendable;B)Ljava/lang/Appendable;"
func hfToHexDigitsAppendable(params []interface{}) interface{} {
	fs, args := fjtExtractFsAndArgs(params)
	this, errBlk := hfGetReceiver(args, "hfToHexDigitsAppendable")
	if errBlk != nil {
		return errBlk
	}
	if len(args) < 2 || args[1] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "out")
	}
	outObj, ok := args[1].(*object.Object)
	if !ok || object.IsNull(outObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "out")
	}
	if len(args) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfToHexDigitsAppendable: missing byte value")
	}
	val, ok := args[2].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("hfToHexDigitsAppendable: expected byte, got %T", args[2]))
	}
	var text string
	if hfIsUpperCaseBool(this) {
		text = fmt.Sprintf("%02X", uint8(val))
	} else {
		text = fmt.Sprintf("%02x", uint8(val))
	}
	if errBlk := hfAppendToAppendable(fs, outObj, text, "hfToHexDigitsAppendable"); errBlk != nil {
		return errBlk
	}
	return outObj
}

func hfFromHexDigit(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfFromHexDigit: missing character parameter")
	}
	arg, ok := params[0].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("hfFromHexDigit: expected int, got %T", params[0]))
	}
	ch := int32(arg)
	if ch >= '0' && ch <= '9' {
		return int64(ch - '0')
	}
	if ch >= 'A' && ch <= 'F' {
		return int64(ch - 'A' + 10)
	}
	if ch >= 'a' && ch <= 'f' {
		return int64(ch - 'a' + 10)
	}
	errMsg := fmt.Sprintf("hfFromHexDigit: Out of range: %d", ch)
	return ghelpers.GetGErrBlk(excNames.NumberFormatException, errMsg)
}

func hfParseHexDigitsUint64(runes []rune, maxDigits int) (uint64, *ghelpers.GErrBlk) {
	if len(runes) > maxDigits {
		errMsg := fmt.Sprintf("string length greater than %d: %d", maxDigits, len(runes))
		return 0, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	var value uint64
	for _, r := range runes {
		d, ok := hfHexDigitValue(r)
		if !ok {
			errMsg := fmt.Sprintf("not a hexadecimal digit: %q = %d", r, r)
			return 0, ghelpers.GetGErrBlk(excNames.NumberFormatException, errMsg)
		}
		value = (value << 4) | uint64(d)
	}
	return value, nil
}

// "java/util/HexFormat.fromHexDigits(Ljava/lang/CharSequence;)I"
func hfFromHexDigits(params []interface{}) interface{} {
	if len(params) < 1 || params[0] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "string is null")
	}
	csObj, ok := params[0].(*object.Object)
	if !ok || object.IsNull(csObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "string is null")
	}
	runes := []rune(hfCharSequenceToGoString(csObj))
	val, errBlk := hfParseHexDigitsUint64(runes, 8)
	if errBlk != nil {
		return errBlk
	}
	return int64(int32(val))
}

// "java/util/HexFormat.fromHexDigits(Ljava/lang/CharSequence;II)I"
func hfFromHexDigitsRange(params []interface{}) interface{} {
	if len(params) < 1 || params[0] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "string is null")
	}
	csObj, ok := params[0].(*object.Object)
	if !ok || object.IsNull(csObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "string is null")
	}
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfFromHexDigitsRange: missing index parameters")
	}
	from64, ok1 := params[1].(int64)
	to64, ok2 := params[2].(int64)
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfFromHexDigitsRange: invalid index parameters")
	}
	fromIndex := int(int32(from64))
	toIndex := int(int32(to64))
	runes := []rune(hfCharSequenceToGoString(csObj))
	if fromIndex < 0 || fromIndex > toIndex || toIndex > len(runes) {
		errMsg := fmt.Sprintf("Range [%d, %d) out of bounds for length %d", fromIndex, toIndex, len(runes))
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, errMsg)
	}
	val, errBlk := hfParseHexDigitsUint64(runes[fromIndex:toIndex], 8)
	if errBlk != nil {
		return errBlk
	}
	return int64(int32(val))
}

// "java/util/HexFormat.fromHexDigitsToLong(Ljava/lang/CharSequence;)J"
func hfFromHexDigitsToLong(params []interface{}) interface{} {
	if len(params) < 1 || params[0] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "string is null")
	}
	csObj, ok := params[0].(*object.Object)
	if !ok || object.IsNull(csObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "string is null")
	}
	runes := []rune(hfCharSequenceToGoString(csObj))
	val, errBlk := hfParseHexDigitsUint64(runes, 16)
	if errBlk != nil {
		return errBlk
	}
	return int64(val)
}

// "java/util/HexFormat.fromHexDigitsToLong(Ljava/lang/CharSequence;II)J"
func hfFromHexDigitsToLongRange(params []interface{}) interface{} {
	if len(params) < 1 || params[0] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "string is null")
	}
	csObj, ok := params[0].(*object.Object)
	if !ok || object.IsNull(csObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "string is null")
	}
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfFromHexDigitsToLongRange: missing index parameters")
	}
	from64, ok1 := params[1].(int64)
	to64, ok2 := params[2].(int64)
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfFromHexDigitsToLongRange: invalid index parameters")
	}
	fromIndex := int(int32(from64))
	toIndex := int(int32(to64))
	runes := []rune(hfCharSequenceToGoString(csObj))
	if fromIndex < 0 || fromIndex > toIndex || toIndex > len(runes) {
		errMsg := fmt.Sprintf("Range [%d, %d) out of bounds for length %d", fromIndex, toIndex, len(runes))
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, errMsg)
	}
	val, errBlk := hfParseHexDigitsUint64(runes[fromIndex:toIndex], 16)
	if errBlk != nil {
		return errBlk
	}
	return int64(val)
}

func hfOf([]interface{}) interface{} {
	return object.CloneObject(hfEnsureTemplate())
}

func hfOfDelimiter(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "delimiter")
	}
	delimiter, errBlk := hfExtractStringBytes(params[0], "delimiter")
	if errBlk != nil {
		return errBlk
	}
	obj := object.CloneObject(hfEnsureTemplate())
	obj.FieldTable["delimiter"] = object.Field{Ftype: types.JavaByteArray, Fvalue: delimiter}
	return obj
}

func hfWithPrefix(params []interface{}) interface{} {
	obj1, errBlk := hfGetReceiver(params, "hfWithPrefix")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "prefix")
	}
	prefix, errBlk := hfExtractStringBytes(params[1], "prefix")
	if errBlk != nil {
		return errBlk
	}
	obj2 := object.CloneObject(obj1)
	obj2.FieldTable["prefix"] = object.Field{Ftype: types.JavaByteArray, Fvalue: prefix}
	return obj2
}

func hfWithSuffix(params []interface{}) interface{} {
	obj1, errBlk := hfGetReceiver(params, "hfWithSuffix")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "suffix")
	}
	suffix, errBlk := hfExtractStringBytes(params[1], "suffix")
	if errBlk != nil {
		return errBlk
	}
	obj2 := object.CloneObject(obj1)
	obj2.FieldTable["suffix"] = object.Field{Ftype: types.JavaByteArray, Fvalue: suffix}
	return obj2
}

func hfWithDelimiter(params []interface{}) interface{} {
	obj1, errBlk := hfGetReceiver(params, "hfWithDelimiter")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "delimiter")
	}
	delimiter, errBlk := hfExtractStringBytes(params[1], "delimiter")
	if errBlk != nil {
		return errBlk
	}
	obj2 := object.CloneObject(obj1)
	obj2.FieldTable["delimiter"] = object.Field{Ftype: types.JavaByteArray, Fvalue: delimiter}
	return obj2
}

func hfWithUpperCase(params []interface{}) interface{} {
	obj1, errBlk := hfGetReceiver(params, "hfWithUpperCase")
	if errBlk != nil {
		return errBlk
	}
	obj2 := object.CloneObject(obj1)
	obj2.FieldTable["digits"] = object.Field{Ftype: types.JavaByteArray, Fvalue: hfUppercaseDigits}
	return obj2
}

func hfWithLowerCase(params []interface{}) interface{} {
	obj1, errBlk := hfGetReceiver(params, "hfWithLowerCase")
	if errBlk != nil {
		return errBlk
	}
	obj2 := object.CloneObject(obj1)
	obj2.FieldTable["digits"] = object.Field{Ftype: types.JavaByteArray, Fvalue: hfLowercaseDigits}
	return obj2
}

func hfToHighHexDigit(params []interface{}) interface{} {
	obj, errBlk := hfGetReceiver(params, "hfToHighHexDigit")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfToHighHexDigit: missing value")
	}
	arg, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("hfToHighHexDigit: expected int, got %T", params[1]))
	}
	digits := hfGetDigits(obj)
	return int64(digits[(uint64(arg)>>4)&0x0f])
}

func hfToLowHexDigit(params []interface{}) interface{} {
	obj, errBlk := hfGetReceiver(params, "hfToLowHexDigit")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfToLowHexDigit: missing value")
	}
	arg, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("hfToLowHexDigit: expected int, got %T", params[1]))
	}
	digits := hfGetDigits(obj)
	return int64(digits[uint64(arg)&0x0f])
}

// Returns true if the other object is a HexFormat and the parameters uppercase, delimiter, prefix, and suffix are equal;
// otherwise false.
func hfEquals(params []interface{}) interface{} {
	this, errBlk := hfGetReceiver(params, "hfEquals")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil {
		return types.JavaBoolFalse
	}
	that, ok := params[1].(*object.Object)
	if !ok || object.IsNull(that) {
		return types.JavaBoolFalse
	}
	if that.KlassName != this.KlassName {
		return types.JavaBoolFalse
	}
	if hfIsUpperCaseBool(this) != hfIsUpperCaseBool(that) {
		return types.JavaBoolFalse
	}
	if hfGetFieldString(this, "prefix") != hfGetFieldString(that, "prefix") {
		return types.JavaBoolFalse
	}
	if hfGetFieldString(this, "suffix") != hfGetFieldString(that, "suffix") {
		return types.JavaBoolFalse
	}
	if hfGetFieldString(this, "delimiter") != hfGetFieldString(that, "delimiter") {
		return types.JavaBoolFalse
	}
	return types.JavaBoolTrue
}

// Helper to extract a string field (delimiter, prefix, suffix) from a HexFormat object.
func hfGetFieldString(obj *object.Object, fieldName string) string {
	fld, ok := obj.FieldTable[fieldName]
	if !ok || fld.Fvalue == nil {
		return ""
	}
	switch v := fld.Fvalue.(type) {
	case []types.JavaByte:
		return object.GoStringFromJavaByteArray(v)
	case []byte:
		return string(v)
	default:
		return ""
	}
}

// Helper to extract a Go string from a Java CharSequence object.
func hfCharSequenceToGoString(csObj *object.Object) string {
	if object.IsStringObject(csObj) {
		return object.GoStringFromStringObject(csObj)
	}
	className := object.GoStringFromStringPoolIndex(csObj.KlassName)
	if className == "java/lang/StringBuilder" || className == "java/lang/StringBuffer" {
		if fld, ok := csObj.FieldTable["value"]; ok && fld.Fvalue != nil {
			var byteArray []types.JavaByte
			switch v := fld.Fvalue.(type) {
			case []types.JavaByte:
				byteArray = v
			case []byte:
				byteArray = object.JavaByteArrayFromGoByteArray(v)
			}
			if countFld, ok := csObj.FieldTable["count"]; ok {
				if count, ok := countFld.Fvalue.(int64); ok && count >= 0 && int(count) <= len(byteArray) {
					return object.GoStringFromJavaByteArray(byteArray[:count])
				}
			}
			return object.GoStringFromJavaByteArray(byteArray)
		}
	}
	return object.StringifyAnythingGo(csObj)
}

// Helper to decode a single hex digit rune (case-insensitive).
func hfHexDigitValue(r rune) (int, bool) {
	switch {
	case r >= '0' && r <= '9':
		return int(r - '0'), true
	case r >= 'A' && r <= 'F':
		return int(r-'A') + 10, true
	case r >= 'a' && r <= 'f':
		return int(r-'a') + 10, true
	default:
		return 0, false
	}
}

// Helper to compare two rune slices for exact equality.
func hfRunesEqual(a, b []rune) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Common implementation for parsing a rune slice into a Java byte[] according to HexFormat settings.
func hfParseHexRunes(this *object.Object, runes []rune) interface{} {
	length := len(runes)
	if length == 0 {
		return object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, []types.JavaByte{})
	}

	prefix := []rune(hfGetFieldString(this, "prefix"))
	suffix := []rune(hfGetFieldString(this, "suffix"))
	delimiter := []rune(hfGetFieldString(this, "delimiter"))

	prefixLen := len(prefix)
	suffixLen := len(suffix)
	delimLen := len(delimiter)
	valueChars := prefixLen + 2 + suffixLen
	stride := valueChars + delimLen

	if length < valueChars || (length-valueChars)%stride != 0 {
		errMsg := fmt.Sprintf("hfParseHex: input length %d is not valid for format", length)
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	numBytes := (length-valueChars)/stride + 1
	out := make([]types.JavaByte, numBytes)
	pos := 0

	for i := 0; i < numBytes; i++ {
		if i > 0 && delimLen > 0 {
			if !hfRunesEqual(runes[pos:pos+delimLen], delimiter) {
				errMsg := fmt.Sprintf("hfParseHex: expected delimiter %q at index %d", string(delimiter), pos)
				return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
			}
			pos += delimLen
		}
		if prefixLen > 0 {
			if !hfRunesEqual(runes[pos:pos+prefixLen], prefix) {
				errMsg := fmt.Sprintf("hfParseHex: expected prefix %q at index %d", string(prefix), pos)
				return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
			}
			pos += prefixLen
		}

		hi, ok1 := hfHexDigitValue(runes[pos])
		lo, ok2 := hfHexDigitValue(runes[pos+1])
		if !ok1 || !ok2 {
			errMsg := fmt.Sprintf("hfParseHex: invalid hexadecimal digits at index %d", pos)
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
		}
		out[i] = types.JavaByte(byte((hi << 4) | lo))
		pos += 2

		if suffixLen > 0 {
			if !hfRunesEqual(runes[pos:pos+suffixLen], suffix) {
				errMsg := fmt.Sprintf("hfParseHex: expected suffix %q at index %d", string(suffix), pos)
				return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
			}
			pos += suffixLen
		}
	}

	return object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, out)
}

// java/util/HexFormat.parseHex(Ljava/lang/CharSequence;)[B
func hfParseHexCharSequence(params []interface{}) interface{} {
	this, errBlk := hfGetReceiver(params, "hfParseHexCharSequence")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "hfParseHexCharSequence: string is null")
	}
	csObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(csObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "hfParseHexCharSequence: string is null")
	}

	runes := []rune(hfCharSequenceToGoString(csObj))
	return hfParseHexRunes(this, runes)
}

// java/util/HexFormat.parseHex(Ljava/lang/CharSequence;II)[B
func hfParseHexCharSequenceRange(params []interface{}) interface{} {
	this, errBlk := hfGetReceiver(params, "hfParseHexCharSequenceRange")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "hfParseHexCharSequenceRange: string is null")
	}
	csObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(csObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "hfParseHexCharSequenceRange: string is null")
	}
	if len(params) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfParseHexCharSequenceRange: missing index parameters")
	}

	from64, ok1 := params[2].(int64)
	to64, ok2 := params[3].(int64)
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfParseHexCharSequenceRange: invalid index parameters")
	}
	fromIndex := int(int32(from64))
	toIndex := int(int32(to64))

	runes := []rune(hfCharSequenceToGoString(csObj))
	if fromIndex < 0 || fromIndex > toIndex || toIndex > len(runes) {
		errMsg := fmt.Sprintf("hfParseHexCharSequenceRange: range [%d, %d) out of bounds for length %d", fromIndex, toIndex, len(runes))
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, errMsg)
	}

	return hfParseHexRunes(this, runes[fromIndex:toIndex])
}

// java/util/HexFormat.parseHex([CII)[B
func hfParseHexChars(params []interface{}) interface{} {
	this, errBlk := hfGetReceiver(params, "hfParseHexChars")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "hfParseHexChars: char array is null")
	}
	charArrObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(charArrObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "hfParseHexChars: char array is null")
	}

	fld, ok := charArrObj.FieldTable["value"]
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfParseHexChars: missing value field in char array")
	}
	charSlice, ok := fld.Fvalue.([]int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("hfParseHexChars: expected []int64, observed %T", fld.Fvalue))
	}
	if len(params) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfParseHexChars: missing index parameters")
	}

	from64, ok1 := params[2].(int64)
	to64, ok2 := params[3].(int64)
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfParseHexChars: invalid index parameters")
	}
	fromIndex := int(int32(from64))
	toIndex := int(int32(to64))

	if fromIndex < 0 || fromIndex > toIndex || toIndex > len(charSlice) {
		errMsg := fmt.Sprintf("hfParseHexChars: range [%d, %d) out of bounds for length %d", fromIndex, toIndex, len(charSlice))
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, errMsg)
	}

	subLen := toIndex - fromIndex
	runes := make([]rune, subLen)
	for i := 0; i < subLen; i++ {
		runes[i] = rune(charSlice[fromIndex+i])
	}

	return hfParseHexRunes(this, runes)
}
