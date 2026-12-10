/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2024 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaUtil

import (
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/statics"
	"jacobin/src/types"
)

// Implementation of some of the functions in in Java/lang/Class.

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

	ghelpers.MethodSignatures["java/util/HexFormat.fromHexDigits(Ljava/lang/CharSequence;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.fromHexDigit(I)I"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  hfFromHexDigit,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.fromHexDigits(Ljava/lang/CharSequence;II)V"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.fromHexDigitsToLong(Ljava/lang/CharSequence;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.fromHexDigitsToLong(Ljava/lang/CharSequence;II)V"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.hashCode()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.TrapFunction,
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

	ghelpers.MethodSignatures["java/util/HexFormat.parseHex([CII)[B"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  hfParseHexChars,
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

	ghelpers.MethodSignatures["java/util/HexFormat.isUpperCase()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.formatHex(Ljava/lang/StringBuilder;[B)Ljava/lang/StringBuilder;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/util/HexFormat.formatHex(Ljava/lang/StringBuilder;[BII)Ljava/lang/StringBuilder;"] =
		ghelpers.GMeth{
			ParamSlots: 4,
			GFunction:  ghelpers.TrapFunction,
		}

}

// <clinit> for class HexFormat
func hexFormatClinit(params []interface{}) interface{} {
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
	sDigits := statics.Static{Type: types.JavaByteArray, Value: DIGITS}
	statics.AddStatic("java/util/HexFormat.DIGITS", sDigits)

	UPPERCASE_DIGITS := []types.JavaByte{
		'0', '1', '2', '3', '4', '5', '6', '7',
		'8', '9', 'A', 'B', 'C', 'D', 'E', 'F',
	}
	sUppercaseDigits := statics.Static{Type: types.JavaByteArray, Value: UPPERCASE_DIGITS}
	statics.AddStatic("java/util/HexFormat.UPPERCASE_DIGITS", sUppercaseDigits)

	LOWERCASE_DIGITS := []types.JavaByte{
		'0', '1', '2', '3', '4', '5', '6', '7',
		'8', '9', 'a', 'b', 'c', 'd', 'e', 'f',
	}
	sLowercaseDigits := statics.Static{Type: types.JavaByteArray, Value: LOWERCASE_DIGITS}
	statics.AddStatic("java/util/HexFormat.LOWERCASE_DIGITS", sLowercaseDigits)

	obj := mkHexFormatObject([]types.JavaByte{}, []types.JavaByte{}, []types.JavaByte{}, LOWERCASE_DIGITS)
	sHexFormat := statics.Static{Type: "Ljava/util/HexFormat;", Value: obj}
	statics.AddStatic("java/util/HexFormat.HEX_FORMAT", sHexFormat)

	sEmptyBytes := statics.Static{Type: types.JavaByteArray, Value: []types.JavaByte{}}
	statics.AddStatic("java/util/HexFormat.EMPTY_BYTES", sEmptyBytes)

	sJavaLangAccess := statics.Static{Type: types.Int, Value: 42}
	statics.AddStatic("java/util/HexFormat.jla", sJavaLangAccess)

	return nil
}

// Make a new HexFormat object and return the object struct to caller.
func mkHexFormatObject(delimiter, prefix, suffix, digits []types.JavaByte) *object.Object {
	var fld object.Field
	className := "java/util/HexFormat"
	obj := object.MakeEmptyObjectWithClassName(&className)

	fld = object.Field{Ftype: types.JavaByteArray, Fvalue: delimiter}
	obj.FieldTable["delimiter"] = fld

	fld = object.Field{Ftype: types.JavaByteArray, Fvalue: prefix}
	obj.FieldTable["prefix"] = fld

	fld = object.Field{Ftype: types.JavaByteArray, Fvalue: suffix}
	obj.FieldTable["suffix"] = fld

	fld = object.Field{Ftype: types.JavaByteArray, Fvalue: digits}
	obj.FieldTable["digits"] = fld

	return obj
}

func hfToString(params []interface{}) interface{} {
	var delimiter, prefix, suffix, digits []types.JavaByte

	obj := params[0].(*object.Object)
	switch obj.FieldTable["delimiter"].Fvalue.(type) {
	case []types.JavaByte:
		delimiter = obj.FieldTable["delimiter"].Fvalue.([]types.JavaByte)
	case []byte:
		delimiter =
			object.JavaByteArrayFromGoByteArray(obj.FieldTable["delimiter"].Fvalue.([]byte))
	}

	switch obj.FieldTable["prefix"].Fvalue.(type) {
	case []types.JavaByte:

		prefix = obj.FieldTable["prefix"].Fvalue.([]types.JavaByte)
	case []byte:
		prefix = object.JavaByteArrayFromGoByteArray(obj.FieldTable["prefix"].Fvalue.([]byte))
	}

	switch obj.FieldTable["suffix"].Fvalue.(type) {
	case []types.JavaByte:
		suffix = obj.FieldTable["suffix"].Fvalue.([]types.JavaByte)
	case []byte:
		suffix =
			object.JavaByteArrayFromGoByteArray(obj.FieldTable["suffix"].Fvalue.([]byte))
	}

	switch obj.FieldTable["digits"].Fvalue.(type) {
	case []types.JavaByte:
		digits =
			obj.FieldTable["digits"].Fvalue.([]types.JavaByte)
	case []byte:
		digits =
			object.JavaByteArrayFromGoByteArray(obj.FieldTable["digits"].Fvalue.([]byte))
	}

	uppercase := (digits[15] == 'F')
	str := fmt.Sprintf("uppercase: %v, delimiter: \"%s\", prefix: \"%s\", suffix: \"%s\"",
		uppercase, object.GoStringFromJavaByteArray(delimiter),
		object.GoStringFromJavaByteArray(prefix),
		object.GoStringFromJavaByteArray(suffix))
	return object.StringObjectFromGoString(str)
}

func hfDelimiter(params []interface{}) interface{} {
	obj := params[0].(*object.Object)
	return object.StringObjectFromJavaByteArray(obj.FieldTable["delimiter"].Fvalue.([]types.JavaByte))
}

func hfPrefix(params []interface{}) interface{} {
	obj := params[0].(*object.Object)
	return object.StringObjectFromJavaByteArray(obj.FieldTable["prefix"].Fvalue.([]types.JavaByte))
}

func hfSuffix(params []interface{}) interface{} {
	obj := params[0].(*object.Object)
	return object.StringObjectFromJavaByteArray(obj.FieldTable["suffix"].Fvalue.([]types.JavaByte))
}

func hfByteToHexDigits(params []interface{}) interface{} {
	var str string
	obj := params[0].(*object.Object)
	primitive := params[1]
	input := primitive.(int64) % 256
	switch primitive.(type) {
	case int64:
		digits := obj.FieldTable["digits"].Fvalue.([]types.JavaByte)
		if digits[15] == 'F' { // uppercase
			str = fmt.Sprintf("%02X", uint64(input))
		} else { // lowercase
			str = fmt.Sprintf("%02x", uint64(input))
		}
	default:
		return ghelpers.TrapFunction(params)
	}
	return object.StringObjectFromGoString(str)
}

func hfCharToHexDigits(params []interface{}) interface{} {
	var str string
	obj := params[0].(*object.Object)
	primitive := params[1]
	input := primitive.(int64) % 256
	switch primitive.(type) {
	case int64:
		digits := obj.FieldTable["digits"].Fvalue.([]types.JavaByte)
		if digits[15] == 'F' { // uppercase
			str = fmt.Sprintf("%04X", uint64(input))
		} else { // lowercase
			str = fmt.Sprintf("%04x", uint64(input))
		}
	default:
		return ghelpers.TrapFunction(params)
	}
	return object.StringObjectFromGoString(str)
}

func hfIntToHexDigits(params []interface{}) interface{} {
	var str string
	obj := params[0].(*object.Object)
	primitive := params[1]
	input := primitive.(int64)
	switch primitive.(type) {
	case int64:
		digits := obj.FieldTable["digits"].Fvalue.([]types.JavaByte)
		if digits[15] == 'F' { // uppercase
			str = fmt.Sprintf("%08X", uint32(input))
		} else { // lowercase
			str = fmt.Sprintf("%08x", uint32(input))
		}
	default:
		return ghelpers.TrapFunction(params)
	}
	return object.StringObjectFromGoString(str)
}

func hfLongToHexDigits(params []interface{}) interface{} {
	var str string
	obj := params[0].(*object.Object)
	primitive := params[1]
	input := primitive.(int64)
	switch primitive.(type) {
	case int64:
		digits := obj.FieldTable["digits"].Fvalue.([]types.JavaByte)
		if digits[15] == 'F' { // uppercase
			str = fmt.Sprintf("%016X", uint64(input))
		} else { // lowercase
			str = fmt.Sprintf("%016x", uint64(input))
		}
		if len(params) > 2 {
			outlen := int(params[2].(int64))
			str = str[len(str)-outlen:]
		}
	default:
		return ghelpers.TrapFunction(params)
	}
	return object.StringObjectFromGoString(str)
}

func hfShortToHexDigits(params []interface{}) interface{} {
	var str string
	obj := params[0].(*object.Object)
	primitive := params[1]
	input := primitive.(int64)
	switch primitive.(type) {
	case int64:
		digits := obj.FieldTable["digits"].Fvalue.([]types.JavaByte)
		if digits[15] == 'F' { // uppercase
			str = fmt.Sprintf("%04X", uint64(input))
		} else { // lowercase
			str = fmt.Sprintf("%04x", uint64(input))
		}
	default:
		return ghelpers.TrapFunction(params)
	}
	return object.StringObjectFromGoString(str)
}

// Format a hex string from a byte slice.
// if the fromIndex and toIndex are given in params, use their values.
func hfFormatHexFromBytes(params []interface{}) interface{} {
	str := ""
	this := params[0].(*object.Object)
	digits := this.FieldTable["digits"].Fvalue.([]types.JavaByte)
	delimiter :=
		object.GoStringFromJavaByteArray(this.FieldTable["delimiter"].Fvalue.([]types.JavaByte))
	prefix :=
		object.GoStringFromJavaByteArray(this.FieldTable["prefix"].Fvalue.([]types.JavaByte))
	suffix :=
		object.GoStringFromJavaByteArray(this.FieldTable["suffix"].Fvalue.([]types.JavaByte))
	fld := params[1].(*object.Object).FieldTable["value"]
	var byteArray []byte
	switch fld.Fvalue.(type) {
	case []types.JavaByte:
		byteArray = object.GoByteArrayFromJavaByteArray(fld.Fvalue.([]types.JavaByte))
	default:
		errMsg := fmt.Sprintf("hfFormatHexFromBytes: Expected []types.JavaByte, observed %s", fld.Ftype)
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	var fromIndex int
	var toIndex int
	if len(params) > 2 {
		fromIndex = int(params[2].(int64))
		if fromIndex < 0 || fromIndex > len(byteArray) {
			errMsg := fmt.Sprintf("hfFormatHexFromBytes: from index out of range: %d", fromIndex)
			return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, errMsg)
		}
		toIndex = int(params[3].(int64))
		if toIndex < 0 || toIndex > len(byteArray) {
			errMsg := fmt.Sprintf("hfFormatHexFromBytes: to index out of range: %d", fromIndex)
			return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, errMsg)
		}
		if toIndex <= fromIndex {
			// According to the API, we are supposed to throw an exception:
			// "IndexOutOfBoundsException - if the array range is out of bounds"
			// But, Hotspot doesn't throw an exception in this case; it returns an empty String.
			//errMsg := fmt.Sprintf("hfFormatHexFromBytes: to index <= from index: %d", fromIndex)
			//return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, errMsg)
			return object.StringObjectFromGoString("")
		}
	} else {
		fromIndex = 0
		toIndex = len(byteArray)
	}
	for ix := fromIndex; ix < toIndex; ix++ {
		if digits[15] == 'F' { // uppercase
			str += fmt.Sprintf("%s%02X%s%s", prefix, byteArray[ix], suffix, delimiter)
		} else { // lowercase
			str += fmt.Sprintf("%s%02x%s%s", prefix, byteArray[ix], suffix, delimiter)
		}
	}
	str = str[:len(str)-len(delimiter)]
	return object.StringObjectFromGoString(str)
}

func hfFromHexDigit(params []interface{}) interface{} {
	arg := params[0].(int64)
	if arg < 58 && arg > 47 { // range: '0' to '9'
		return arg - 48 // arg - '0'
	}
	if arg < 71 && arg > 64 { // range: 'A' to 'F'
		return arg - 55 // arg + 10 - 'A'
	}
	if arg < 103 && arg > 96 { // range: 'a' to 'f'
		return arg - 87 // arg + 10 - 'a'
	}
	errMsg := fmt.Sprintf("hfFromHexDigit: Out of range: %d", arg)
	return ghelpers.GetGErrBlk(excNames.NumberFormatException, errMsg)

}

func hfOf(params []interface{}) interface{} {
	template := statics.GetStaticValue("java/util/HexFormat", "HEX_FORMAT").(*object.Object)
	obj := object.CloneObject(template)
	return obj
}

func hfOfDelimiter(params []interface{}) interface{} {
	delimiter := params[0].(*object.Object).FieldTable["value"].Fvalue.([]types.JavaByte)
	template := statics.GetStaticValue("java/util/HexFormat", "HEX_FORMAT").(*object.Object)
	obj := object.CloneObject(template)
	fld := obj.FieldTable["delimiter"]
	fld.Fvalue = delimiter
	obj.FieldTable["delimiter"] = fld

	return obj
}

func hfWithPrefix(params []interface{}) interface{} {
	obj1 := params[0].(*object.Object)
	prefix := params[1].(*object.Object).FieldTable["value"].Fvalue.([]types.JavaByte)
	obj2 := object.CloneObject(obj1)
	fld := obj2.FieldTable["prefix"]
	fld.Fvalue = prefix
	obj2.FieldTable["prefix"] = fld
	return obj2
}

func hfWithSuffix(params []interface{}) interface{} {
	obj1 := params[0].(*object.Object)
	suffix := params[1].(*object.Object).FieldTable["value"].Fvalue.([]types.JavaByte)
	obj2 := object.CloneObject(obj1)
	fld := obj2.FieldTable["suffix"]
	fld.Fvalue = suffix
	obj2.FieldTable["suffix"] = fld
	return obj2
}

func hfWithDelimiter(params []interface{}) interface{} {
	obj1 := params[0].(*object.Object)
	delimiter := params[1].(*object.Object).FieldTable["value"].Fvalue.([]types.JavaByte)
	obj2 := object.CloneObject(obj1)
	fld := obj2.FieldTable["delimiter"]
	fld.Fvalue = delimiter
	obj2.FieldTable["delimiter"] = fld
	return obj2
}

func hfWithUpperCase(params []interface{}) interface{} {
	obj1 := params[0].(*object.Object)
	obj2 := object.CloneObject(obj1)
	fld := obj2.FieldTable["digits"]
	digits := statics.GetStaticValue("java/util/HexFormat", "UPPERCASE_DIGITS").([]types.JavaByte)
	fld.Fvalue = digits
	obj2.FieldTable["digits"] = fld
	return obj2
}

func hfWithLowerCase(params []interface{}) interface{} {
	obj1 := params[0].(*object.Object)
	obj2 := object.CloneObject(obj1)
	fld := obj2.FieldTable["digits"]
	digits := statics.GetStaticValue("java/util/HexFormat", "LOWERCASE_DIGITS").([]types.JavaByte)
	fld.Fvalue = digits
	obj2.FieldTable["digits"] = fld
	return obj2
}

func hfToHighHexDigit(params []interface{}) interface{} {
	obj := params[0].(*object.Object)
	digits := obj.FieldTable["digits"].Fvalue.([]types.JavaByte)
	arg := params[1].(int64) % 256
	return int64(digits[arg>>4])
}

func hfToLowHexDigit(params []interface{}) interface{} {
	obj := params[0].(*object.Object)
	digits := obj.FieldTable["digits"].Fvalue.([]types.JavaByte)
	arg := params[1].(int64) % 256
	return int64(digits[arg&0x0f])
}

// Helper function for hfEquals.
func hfEqualsHelper(this, that *object.Object, fieldName string) bool {
	f1, ok := this.FieldTable[fieldName].Fvalue.([]types.JavaByte)
	if !ok {
		return false
	}
	f2, ok := that.FieldTable[fieldName].Fvalue.([]types.JavaByte)
	if !ok {
		return false
	}
	if len(f1) != len(f2) {
		return false
	}

	if object.GoStringFromJavaByteArray(f1) != object.GoStringFromJavaByteArray(f2) {
		return false
	}

	return true
}

// Returns true if the other object is a HexFormat and the parameters uppercase, delimiter, prefix, and suffix are equal;
// otherwise false.
func hfEquals(params []interface{}) interface{} {

	this := params[0].(*object.Object)
	that := params[1].(*object.Object)
	if that.KlassName != this.KlassName {
		return types.JavaBoolFalse
	}
	ok := hfEqualsHelper(this, that, "digits")
	if !ok {
		return types.JavaBoolFalse
	}
	ok = hfEqualsHelper(this, that, "prefix")
	if !ok {
		return types.JavaBoolFalse
	}
	ok = hfEqualsHelper(this, that, "suffix")
	if !ok {
		return types.JavaBoolFalse
	}
	ok = hfEqualsHelper(this, that, "delimiter")
	if !ok {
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
	this, ok := params[0].(*object.Object)
	if !ok || object.IsNull(this) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "hfParseHexCharSequence: HexFormat object is null")
	}
	if params[1] == nil {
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
	this, ok := params[0].(*object.Object)
	if !ok || object.IsNull(this) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "hfParseHexCharSequenceRange: HexFormat object is null")
	}
	if params[1] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "hfParseHexCharSequenceRange: string is null")
	}
	csObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(csObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "hfParseHexCharSequenceRange: string is null")
	}

	fromIndex, ok1 := params[2].(int64)
	toIndex, ok2 := params[3].(int64)
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfParseHexCharSequenceRange: invalid index parameters")
	}

	runes := []rune(hfCharSequenceToGoString(csObj))
	if fromIndex < 0 || fromIndex > toIndex || toIndex > int64(len(runes)) {
		errMsg := fmt.Sprintf("hfParseHexCharSequenceRange: range [%d, %d) out of bounds for length %d", fromIndex, toIndex, len(runes))
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, errMsg)
	}

	return hfParseHexRunes(this, runes[fromIndex:toIndex])
}

// java/util/HexFormat.parseHex([CII)[B
func hfParseHexChars(params []interface{}) interface{} {
	this, ok := params[0].(*object.Object)
	if !ok || object.IsNull(this) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "hfParseHexChars: HexFormat object is null")
	}
	if params[1] == nil {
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

	fromIndex, ok1 := params[2].(int64)
	toIndex, ok2 := params[3].(int64)
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hfParseHexChars: invalid index parameters")
	}

	if fromIndex < 0 || fromIndex > toIndex || toIndex > int64(len(charSlice)) {
		errMsg := fmt.Sprintf("hfParseHexChars: range [%d, %d) out of bounds for length %d", fromIndex, toIndex, len(charSlice))
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, errMsg)
	}

	subLen := int(toIndex - fromIndex)
	runes := make([]rune, subLen)
	for i := 0; i < subLen; i++ {
		runes[i] = rune(charSlice[int(fromIndex)+i])
	}

	return hfParseHexRunes(this, runes)
}
