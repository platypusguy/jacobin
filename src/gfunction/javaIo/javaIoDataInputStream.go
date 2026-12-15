/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaIo

import (
	"encoding/binary"
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
	"math"
	"unicode/utf16"
)

func Load_Io_DataInputStream() {
	ghelpers.MethodSignatures["java/io/DataInputStream.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.<init>(Ljava/io/InputStream;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  dataInputStreamInit,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.available()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  dataInputStreamAvailable,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.close()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  dataInputStreamClose,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.mark(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  dataInputStreamMark,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.markSupported()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  dataInputStreamMarkSupported,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.read()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  dataInputStreamRead,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.read([B)I"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  dataInputStreamReadByteArray,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.read([BII)I"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  dataInputStreamReadRange,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.readBoolean()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  dataInputStreamReadBoolean,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.readByte()B"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  dataInputStreamReadByte,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.readChar()C"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  dataInputStreamReadChar,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.readDouble()D"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  dataInputStreamReadDouble,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.readFloat()F"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  dataInputStreamReadFloat,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.readFully([B)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  dataInputStreamReadFully,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.readFully([BII)V"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  dataInputStreamReadFullyRange,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.readInt()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  dataInputStreamReadInt,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.readLine()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  dataInputStreamReadLine,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.readLong()J"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  dataInputStreamReadLong,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.readShort()S"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  dataInputStreamReadShort,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.readUTF()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  dataInputStreamReadUTF,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.readUTF(Ljava/io/DataInput;)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  dataInputStreamReadUTFStatic,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.readUnsignedByte()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  dataInputStreamReadUnsignedByte,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.readUnsignedShort()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  dataInputStreamReadUnsignedShort,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.reset()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  dataInputStreamReset,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.skip(J)J"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  dataInputStreamSkip,
		}

	ghelpers.MethodSignatures["java/io/DataInputStream.skipBytes(I)I"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  dataInputStreamSkipBytes,
		}
}

func dataInputStreamInit(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DataInputStream.<init>: null receiver")
	}
	self := params[0].(*object.Object)
	var in *object.Object
	if params[1] != nil && !object.IsNull(params[1]) {
		in = params[1].(*object.Object)
	}
	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	self.FieldTable["in"] = object.Field{Ftype: "Ljava/io/InputStream;", Fvalue: in}
	return nil
}

func dataInputStreamGetIn(params []any, method string) (*object.Object, *ghelpers.GErrBlk) {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, method+": null receiver")
	}
	self, ok := params[0].(*object.Object)
	if !ok || self == nil || self.FieldTable == nil {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, method+": null receiver")
	}
	inFld, ok := self.FieldTable["in"]
	if !ok || inFld.Fvalue == nil || object.IsNull(inFld.Fvalue) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, method+": underlying InputStream is null")
	}
	in, ok := inFld.Fvalue.(*object.Object)
	if !ok || in == nil || object.IsNull(in) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, method+": underlying InputStream is null")
	}
	return in, nil
}

// dataInputReadExactBytes reads exactly n bytes from in into a Go byte slice, returning EOFException on premature EOF.
func dataInputReadExactBytes(in *object.Object, n int) ([]byte, *ghelpers.GErrBlk) {
	if n == 0 {
		return nil, nil
	}
	jbuf := make([]types.JavaByte, n)
	bufObj := object.MakePrimitiveObject("[B", types.JavaByteArray, jbuf)
	var total int64
	for total < int64(n) {
		res := inputStreamInvokeReadRange(in, bufObj, total, int64(n)-total)
		if errBlk, isErr := asGErrBlk(res); isErr {
			return nil, errBlk
		}
		count := getInt64(res)
		if count < 0 {
			return nil, ghelpers.GetGErrBlk(excNames.EOFException, "DataInputStream: EOF reached")
		}
		total += count
	}
	actual := bufObj.FieldTable["value"].Fvalue.([]types.JavaByte)
	out := make([]byte, n)
	for i := 0; i < n; i++ {
		out[i] = byte(actual[i])
	}
	return out, nil
}

func dataInputStreamAvailable(params []any) any {
	in, errBlk := dataInputStreamGetIn(params, "DataInputStream.available")
	if errBlk != nil {
		return errBlk
	}
	return invokeInputStreamAvailable(in)
}

func dataInputStreamClose(params []any) any {
	in, errBlk := dataInputStreamGetIn(params, "DataInputStream.close")
	if errBlk != nil {
		return errBlk
	}
	return invokeInputStreamClose(in)
}

func dataInputStreamMark(params []any) any {
	in, errBlk := dataInputStreamGetIn(params, "DataInputStream.mark")
	if errBlk != nil {
		return errBlk
	}
	return invokeInputStreamMark(in, getInt64(params[1]))
}

func dataInputStreamMarkSupported(params []any) any {
	in, errBlk := dataInputStreamGetIn(params, "DataInputStream.markSupported")
	if errBlk != nil {
		return errBlk
	}
	return invokeInputStreamMarkSupported(in)
}

func dataInputStreamReset(params []any) any {
	in, errBlk := dataInputStreamGetIn(params, "DataInputStream.reset")
	if errBlk != nil {
		return errBlk
	}
	return invokeInputStreamReset(in)
}

func dataInputStreamSkip(params []any) any {
	in, errBlk := dataInputStreamGetIn(params, "DataInputStream.skip")
	if errBlk != nil {
		return errBlk
	}
	return inputStreamInvokeSkip(in, getInt64(params[1]))
}

func dataInputStreamRead(params []any) any {
	in, errBlk := dataInputStreamGetIn(params, "DataInputStream.read")
	if errBlk != nil {
		return errBlk
	}
	return inputStreamInvokeReadByte(in)
}

func dataInputStreamReadByteArray(params []any) any {
	in, errBlk := dataInputStreamGetIn(params, "DataInputStream.read")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DataInputStream.read: null buffer")
	}
	bufObj := params[1].(*object.Object)
	javaBytes, ok := extractJavaByteSlice(bufObj)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DataInputStream.read: byte array lacks value field")
	}
	return inputStreamInvokeReadRange(in, bufObj, 0, int64(len(javaBytes)))
}

func dataInputStreamReadRange(params []any) any {
	in, errBlk := dataInputStreamGetIn(params, "DataInputStream.read")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 4 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DataInputStream.read: null buffer")
	}
	bufObj := params[1].(*object.Object)
	javaBytes, ok := extractJavaByteSlice(bufObj)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DataInputStream.read: byte array lacks value field")
	}
	off := getInt64(params[2])
	lenVal := getInt64(params[3])
	if off < 0 || lenVal < 0 || lenVal > int64(len(javaBytes))-off {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException,
			fmt.Sprintf("DataInputStream.read: offset=%d, length=%d, array length=%d", off, lenVal, len(javaBytes)))
	}
	return inputStreamInvokeReadRange(in, bufObj, off, lenVal)
}

func dataInputStreamReadFully(params []any) any {
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DataInputStream.readFully: null buffer")
	}
	bufObj := params[1].(*object.Object)
	javaBytes, ok := extractJavaByteSlice(bufObj)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DataInputStream.readFully: byte array lacks value field")
	}
	return dataInputStreamReadFullyRange([]any{params[0], bufObj, int64(0), int64(len(javaBytes))})
}

func dataInputStreamReadFullyRange(params []any) any {
	in, errBlk := dataInputStreamGetIn(params, "DataInputStream.readFully")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 4 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DataInputStream.readFully: null buffer")
	}
	bufObj := params[1].(*object.Object)
	javaBytes, ok := extractJavaByteSlice(bufObj)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DataInputStream.readFully: byte array lacks value field")
	}
	off := getInt64(params[2])
	lenVal := getInt64(params[3])
	if off < 0 || lenVal < 0 || lenVal > int64(len(javaBytes))-off {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException,
			fmt.Sprintf("DataInputStream.readFully: offset=%d, length=%d, array length=%d", off, lenVal, len(javaBytes)))
	}
	var n int64
	for n < lenVal {
		res := inputStreamInvokeReadRange(in, bufObj, off+n, lenVal-n)
		if errB, isErr := asGErrBlk(res); isErr {
			return errB
		}
		count := getInt64(res)
		if count < 0 {
			return ghelpers.GetGErrBlk(excNames.EOFException, "DataInputStream.readFully: EOF reached")
		}
		n += count
	}
	return nil
}

func dataInputStreamSkipBytes(params []any) any {
	in, errBlk := dataInputStreamGetIn(params, "DataInputStream.skipBytes")
	if errBlk != nil {
		return errBlk
	}
	n := int64(int32(getInt64(params[1])))
	var total int64
	for total < n {
		res := inputStreamInvokeSkip(in, n-total)
		if errB, isErr := asGErrBlk(res); isErr {
			return errB
		}
		cur := getInt64(res)
		if cur <= 0 {
			break
		}
		total += cur
	}
	return int64(int32(total))
}

func dataInputStreamReadBoolean(params []any) any {
	in, errBlk := dataInputStreamGetIn(params, "DataInputStream.readBoolean")
	if errBlk != nil {
		return errBlk
	}
	res := inputStreamInvokeReadByte(in)
	if errB, isErr := asGErrBlk(res); isErr {
		return errB
	}
	ch := getInt64(res)
	if ch < 0 {
		return ghelpers.GetGErrBlk(excNames.EOFException, "DataInputStream.readBoolean: EOF reached")
	}
	if ch != 0 {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func dataInputStreamReadByte(params []any) any {
	in, errBlk := dataInputStreamGetIn(params, "DataInputStream.readByte")
	if errBlk != nil {
		return errBlk
	}
	res := inputStreamInvokeReadByte(in)
	if errB, isErr := asGErrBlk(res); isErr {
		return errB
	}
	ch := getInt64(res)
	if ch < 0 {
		return ghelpers.GetGErrBlk(excNames.EOFException, "DataInputStream.readByte: EOF reached")
	}
	return int64(int8(ch))
}

func dataInputStreamReadUnsignedByte(params []any) any {
	in, errBlk := dataInputStreamGetIn(params, "DataInputStream.readUnsignedByte")
	if errBlk != nil {
		return errBlk
	}
	res := inputStreamInvokeReadByte(in)
	if errB, isErr := asGErrBlk(res); isErr {
		return errB
	}
	ch := getInt64(res)
	if ch < 0 {
		return ghelpers.GetGErrBlk(excNames.EOFException, "DataInputStream.readUnsignedByte: EOF reached")
	}
	return int64(uint8(ch))
}

func dataInputStreamReadShort(params []any) any {
	in, errBlk := dataInputStreamGetIn(params, "DataInputStream.readShort")
	if errBlk != nil {
		return errBlk
	}
	b, errBlk := dataInputReadExactBytes(in, 2)
	if errBlk != nil {
		return errBlk
	}
	return int64(int16(binary.BigEndian.Uint16(b)))
}

func dataInputStreamReadUnsignedShort(params []any) any {
	in, errBlk := dataInputStreamGetIn(params, "DataInputStream.readUnsignedShort")
	if errBlk != nil {
		return errBlk
	}
	b, errBlk := dataInputReadExactBytes(in, 2)
	if errBlk != nil {
		return errBlk
	}
	return int64(binary.BigEndian.Uint16(b))
}

func dataInputStreamReadChar(params []any) any {
	in, errBlk := dataInputStreamGetIn(params, "DataInputStream.readChar")
	if errBlk != nil {
		return errBlk
	}
	b, errBlk := dataInputReadExactBytes(in, 2)
	if errBlk != nil {
		return errBlk
	}
	return int64(binary.BigEndian.Uint16(b))
}

func dataInputStreamReadInt(params []any) any {
	in, errBlk := dataInputStreamGetIn(params, "DataInputStream.readInt")
	if errBlk != nil {
		return errBlk
	}
	b, errBlk := dataInputReadExactBytes(in, 4)
	if errBlk != nil {
		return errBlk
	}
	return int64(int32(binary.BigEndian.Uint32(b)))
}

func dataInputStreamReadLong(params []any) any {
	in, errBlk := dataInputStreamGetIn(params, "DataInputStream.readLong")
	if errBlk != nil {
		return errBlk
	}
	b, errBlk := dataInputReadExactBytes(in, 8)
	if errBlk != nil {
		return errBlk
	}
	return int64(binary.BigEndian.Uint64(b))
}

func dataInputStreamReadFloat(params []any) any {
	in, errBlk := dataInputStreamGetIn(params, "DataInputStream.readFloat")
	if errBlk != nil {
		return errBlk
	}
	b, errBlk := dataInputReadExactBytes(in, 4)
	if errBlk != nil {
		return errBlk
	}
	return float64(math.Float32frombits(binary.BigEndian.Uint32(b)))
}

func dataInputStreamReadDouble(params []any) any {
	in, errBlk := dataInputStreamGetIn(params, "DataInputStream.readDouble")
	if errBlk != nil {
		return errBlk
	}
	b, errBlk := dataInputReadExactBytes(in, 8)
	if errBlk != nil {
		return errBlk
	}
	return math.Float64frombits(binary.BigEndian.Uint64(b))
}

func dataInputStreamReadLine(params []any) any {
	in, errBlk := dataInputStreamGetIn(params, "DataInputStream.readLine")
	if errBlk != nil {
		return errBlk
	}
	self := params[0].(*object.Object)

	var runes []rune
	for {
		res := inputStreamInvokeReadByte(in)
		if errB, isErr := asGErrBlk(res); isErr {
			return errB
		}
		c := getInt64(res)
		if c == -1 {
			if len(runes) == 0 {
				return object.Null
			}
			break
		}
		if c == '\n' {
			break
		}
		if c == '\r' {
			res2 := inputStreamInvokeReadByte(in)
			if errB, isErr := asGErrBlk(res2); isErr {
				return errB
			}
			c2 := getInt64(res2)
			if c2 != '\n' && c2 != -1 {
				if getObjectClassName(in) != "java/io/PushbackInputStream" {
					pbClassName := "java/io/PushbackInputStream"
					pb := object.MakeEmptyObjectWithClassName(&pbClassName)
					if initErr := pushbackInputStreamInit([]any{pb, in}); initErr != nil {
						return initErr
					}
					in = pb
					self.FieldTable["in"] = object.Field{Ftype: "Ljava/io/InputStream;", Fvalue: in}
				}
				if unreadErr := pushbackInputStreamUnreadByte([]any{in, c2}); unreadErr != nil {
					return unreadErr
				}
			}
			break
		}
		runes = append(runes, rune(c&0xFF))
	}
	return object.StringObjectFromGoString(string(runes))
}

func dataInputStreamReadUTF(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DataInputStream.readUTF: null receiver")
	}
	return dataInputStreamReadUTFStatic([]any{params[0]})
}

// java/io/DataInputStream.readUTF(Ljava/io/DataInput;)Ljava/lang/String;
func dataInputStreamReadUTFStatic(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DataInputStream.readUTF: null DataInput")
	}
	inObj, ok := params[0].(*object.Object)
	if !ok || inObj == nil || object.IsNull(inObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DataInputStream.readUTF: null DataInput")
	}

	className := getObjectClassName(inObj)

	// Read 2-byte unsigned length via DataInput.readUnsignedShort()
	var lenRes any
	if className == "java/io/DataInputStream" {
		lenRes = dataInputStreamReadUnsignedShort([]any{inObj})
	} else {
		method := fmt.Sprintf("%s.readUnsignedShort()I", className)
		lenRes = ghelpers.Invoke(method, []any{inObj})
	}
	if errB, isErr := asGErrBlk(lenRes); isErr {
		return errB
	}
	utflen := int(getInt64(lenRes))

	// Read utflen bytes via DataInput.readFully([BII)V
	jbuf := make([]types.JavaByte, utflen)
	if utflen > 0 {
		bufObj := object.MakePrimitiveObject("[B", types.JavaByteArray, jbuf)
		var rfRes any
		if className == "java/io/DataInputStream" {
			rfRes = dataInputStreamReadFullyRange([]any{inObj, bufObj, int64(0), int64(utflen)})
		} else {
			method := fmt.Sprintf("%s.readFully([BII)V", className)
			rfRes = ghelpers.Invoke(method, []any{inObj, bufObj, int64(0), int64(utflen)})
		}
		if errB, isErr := asGErrBlk(rfRes); isErr {
			return errB
		}
		jbuf = bufObj.FieldTable["value"].Fvalue.([]types.JavaByte)
	}

	str, errBlk := decodeModifiedUTF8(jbuf)
	if errBlk != nil {
		return errBlk
	}
	return object.StringObjectFromGoString(str)
}

func decodeModifiedUTF8(bytearr []types.JavaByte) (string, *ghelpers.GErrBlk) {
	utflen := len(bytearr)
	chararr := make([]uint16, 0, utflen)
	count := 0

	for count < utflen {
		c := int(byte(bytearr[count]))
		if c > 127 {
			break
		}
		count++
		chararr = append(chararr, uint16(c))
	}

	for count < utflen {
		c := int(byte(bytearr[count]))
		switch c >> 4 {
		case 0, 1, 2, 3, 4, 5, 6, 7:
			// 0xxxxxxx
			count++
			chararr = append(chararr, uint16(c))
		case 12, 13:
			// 110x xxxx   10xx xxxx
			count += 2
			if count > utflen {
				return "", ghelpers.GetGErrBlk(excNames.UTFDataFormatException, "malformed input: partial character at end")
			}
			char2 := int(byte(bytearr[count-1]))
			if (char2 & 0xC0) != 0x80 {
				return "", ghelpers.GetGErrBlk(excNames.UTFDataFormatException, fmt.Sprintf("malformed input around byte %d", count))
			}
			chararr = append(chararr, uint16(((c&0x1F)<<6)|(char2&0x3F)))
		case 14:
			// 1110 xxxx  10xx xxxx  10xx xxxx
			count += 3
			if count > utflen {
				return "", ghelpers.GetGErrBlk(excNames.UTFDataFormatException, "malformed input: partial character at end")
			}
			char2 := int(byte(bytearr[count-2]))
			char3 := int(byte(bytearr[count-1]))
			if ((char2 & 0xC0) != 0x80) || ((char3 & 0xC0) != 0x80) {
				return "", ghelpers.GetGErrBlk(excNames.UTFDataFormatException, fmt.Sprintf("malformed input around byte %d", count-1))
			}
			chararr = append(chararr, uint16(((c&0x0F)<<12)|((char2&0x3F)<<6)|(char3&0x3F)))
		default:
			// 10xx xxxx, 1111 xxxx
			return "", ghelpers.GetGErrBlk(excNames.UTFDataFormatException, fmt.Sprintf("malformed input around byte %d", count))
		}
	}

	return string(utf16.Decode(chararr)), nil
}
