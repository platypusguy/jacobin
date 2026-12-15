/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaIo

import (
	"container/list"
	"encoding/binary"
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
	"math"
	"unicode/utf16"
)

func Load_Io_DataOutputStream() {
	ghelpers.MethodSignatures["java/io/DataOutputStream.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/io/DataOutputStream.<init>(Ljava/io/OutputStream;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  dataOutputStreamInit,
		}

	ghelpers.MethodSignatures["java/io/DataOutputStream.close()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  dataOutputStreamClose,
		}

	ghelpers.MethodSignatures["java/io/DataOutputStream.flush()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  dataOutputStreamFlush,
		}

	ghelpers.MethodSignatures["java/io/DataOutputStream.size()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  dataOutputStreamSize,
		}

	ghelpers.MethodSignatures["java/io/DataOutputStream.write(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  dataOutputStreamWriteInt,
		}

	ghelpers.MethodSignatures["java/io/DataOutputStream.write([B)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  dataOutputStreamWriteByteArray,
		}

	ghelpers.MethodSignatures["java/io/DataOutputStream.write([BII)V"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  dataOutputStreamWriteRange,
		}

	ghelpers.MethodSignatures["java/io/DataOutputStream.writeBoolean(Z)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  dataOutputStreamWriteBoolean,
		}

	ghelpers.MethodSignatures["java/io/DataOutputStream.writeByte(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  dataOutputStreamWriteByte,
		}

	ghelpers.MethodSignatures["java/io/DataOutputStream.writeBytes(Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  dataOutputStreamWriteBytes,
		}

	ghelpers.MethodSignatures["java/io/DataOutputStream.writeChar(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  dataOutputStreamWriteChar,
		}

	ghelpers.MethodSignatures["java/io/DataOutputStream.writeChars(Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  dataOutputStreamWriteChars,
		}

	ghelpers.MethodSignatures["java/io/DataOutputStream.writeDouble(D)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  dataOutputStreamWriteDouble,
		}

	ghelpers.MethodSignatures["java/io/DataOutputStream.writeFloat(F)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  dataOutputStreamWriteFloat,
		}

	ghelpers.MethodSignatures["java/io/DataOutputStream.writeInt(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  dataOutputStreamWriteInt32,
		}

	ghelpers.MethodSignatures["java/io/DataOutputStream.writeLong(J)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  dataOutputStreamWriteLong,
		}

	ghelpers.MethodSignatures["java/io/DataOutputStream.writeShort(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  dataOutputStreamWriteShort,
		}

	ghelpers.MethodSignatures["java/io/DataOutputStream.writeUTF(Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  dataOutputStreamWriteUTF,
		}

	ghelpers.MethodSignatures["java/io/DataOutputStream.writeUTF(Ljava/lang/String;Ljava/io/DataOutput;)I"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  dataOutputStreamWriteUTFStatic,
		}
}

func dataOutputStreamInit(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DataOutputStream.<init>: null receiver")
	}
	self := params[0].(*object.Object)
	var out *object.Object
	if params[1] != nil && !object.IsNull(params[1]) {
		out = params[1].(*object.Object)
	}
	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	self.FieldTable["out"] = object.Field{Ftype: "Ljava/io/OutputStream;", Fvalue: out}
	self.FieldTable["written"] = object.Field{Ftype: "I", Fvalue: int64(0)}
	return nil
}

func dataOutputStreamGetOut(params []any, method string) (*object.Object, *object.Object, *ghelpers.GErrBlk) {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return nil, nil, ghelpers.GetGErrBlk(excNames.NullPointerException, method+": null receiver")
	}
	self, ok := params[0].(*object.Object)
	if !ok || self == nil || self.FieldTable == nil {
		return nil, nil, ghelpers.GetGErrBlk(excNames.NullPointerException, method+": null receiver")
	}
	outFld, ok := self.FieldTable["out"]
	if !ok || outFld.Fvalue == nil || object.IsNull(outFld.Fvalue) {
		return nil, nil, ghelpers.GetGErrBlk(excNames.NullPointerException, method+": underlying OutputStream is null")
	}
	out, ok := outFld.Fvalue.(*object.Object)
	if !ok || out == nil || object.IsNull(out) {
		return nil, nil, ghelpers.GetGErrBlk(excNames.NullPointerException, method+": underlying OutputStream is null")
	}
	return self, out, nil
}

func dataOutputStreamIncCount(self *object.Object, value int64) {
	written := int64(0)
	if fld, ok := self.FieldTable["written"]; ok && fld.Fvalue != nil {
		written = getInt64(fld.Fvalue)
	}
	temp := written + value
	if temp < 0 || temp > int64(math.MaxInt32) {
		temp = int64(math.MaxInt32)
	}
	self.FieldTable["written"] = object.Field{Ftype: "I", Fvalue: temp}
}

func outputStreamInvokeWriteByte(out *object.Object, b int64) any {
	className := getObjectClassName(out)
	if className != "" {
		method := fmt.Sprintf("%s.write(I)V", className)
		if gmeth, ok := ghelpers.MethodSignatures[method]; ok && gmeth.GFunction != nil {
			var res any
			if gmeth.NeedsContext {
				res = gmeth.GFunction([]any{list.New(), out, b & 0xFF})
			} else {
				res = ghelpers.Invoke(method, []any{out, b & 0xFF})
			}
			if errBlk, isErr := asGErrBlk(res); !isErr || errBlk.ExceptionType != excNames.NoSuchMethodException {
				return res
			}
		}
	}
	if gmeth, ok := ghelpers.MethodSignatures["java/io/OutputStream.write(I)V"]; ok && gmeth.GFunction != nil {
		return gmeth.GFunction([]any{out, b & 0xFF})
	}
	return ghelpers.GetGErrBlk(excNames.IOException, "DataOutputStream: no write(I)V method found for OutputStream")
}

func outputStreamInvokeFlush(out *object.Object) any {
	className := getObjectClassName(out)
	if className != "" {
		method := fmt.Sprintf("%s.flush()V", className)
		if gmeth, ok := ghelpers.MethodSignatures[method]; ok && gmeth.GFunction != nil {
			res := ghelpers.Invoke(method, []any{out})
			if errBlk, isErr := asGErrBlk(res); !isErr || errBlk.ExceptionType != excNames.NoSuchMethodException {
				return res
			}
		}
	}
	if gmeth, ok := ghelpers.MethodSignatures["java/io/OutputStream.flush()V"]; ok && gmeth.GFunction != nil {
		return gmeth.GFunction([]any{out})
	}
	return nil
}

func outputStreamInvokeClose(out *object.Object) any {
	className := getObjectClassName(out)
	if className != "" {
		method := fmt.Sprintf("%s.close()V", className)
		if gmeth, ok := ghelpers.MethodSignatures[method]; ok && gmeth.GFunction != nil {
			res := ghelpers.Invoke(method, []any{out})
			if errBlk, isErr := asGErrBlk(res); !isErr || errBlk.ExceptionType != excNames.NoSuchMethodException {
				return res
			}
		}
	}
	if gmeth, ok := ghelpers.MethodSignatures["java/io/OutputStream.close()V"]; ok && gmeth.GFunction != nil {
		return gmeth.GFunction([]any{out})
	}
	return nil
}

func dataOutputWriteGoBytes(self *object.Object, out *object.Object, data []byte) any {
	if len(data) == 0 {
		return nil
	}
	jbuf := object.JavaByteArrayFromGoByteArray(data)
	bufObj := object.MakePrimitiveObject("[B", types.JavaByteArray, jbuf)
	if res := outputStreamInvokeWriteRange(out, bufObj, 0, int64(len(data))); res != nil {
		if errB, isErr := asGErrBlk(res); isErr {
			return errB
		}
	}
	dataOutputStreamIncCount(self, int64(len(data)))
	return nil
}

func dataOutputStreamWriteInt(params []any) any {
	self, out, errBlk := dataOutputStreamGetOut(params, "DataOutputStream.write")
	if errBlk != nil {
		return errBlk
	}
	b := getInt64(params[1])
	if res := outputStreamInvokeWriteByte(out, b); res != nil {
		if errB, isErr := asGErrBlk(res); isErr {
			return errB
		}
	}
	dataOutputStreamIncCount(self, 1)
	return nil
}

func dataOutputStreamWriteByteArray(params []any) any {
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DataOutputStream.write: null buffer")
	}
	bufObj := params[1].(*object.Object)
	javaBytes, ok := extractJavaByteSlice(bufObj)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DataOutputStream.write: byte array lacks value field")
	}
	return dataOutputStreamWriteRange([]any{params[0], bufObj, int64(0), int64(len(javaBytes))})
}

func dataOutputStreamWriteRange(params []any) any {
	self, out, errBlk := dataOutputStreamGetOut(params, "DataOutputStream.write")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 4 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DataOutputStream.write: null buffer")
	}
	bufObj := params[1].(*object.Object)
	javaBytes, ok := extractJavaByteSlice(bufObj)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DataOutputStream.write: byte array lacks value field")
	}
	off := getInt64(params[2])
	lenVal := getInt64(params[3])
	if off < 0 || lenVal < 0 || lenVal > int64(len(javaBytes))-off {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException,
			fmt.Sprintf("DataOutputStream.write: offset=%d, length=%d, array length=%d", off, lenVal, len(javaBytes)))
	}
	if lenVal == 0 {
		return nil
	}
	if res := outputStreamInvokeWriteRange(out, bufObj, off, lenVal); res != nil {
		if errB, isErr := asGErrBlk(res); isErr {
			return errB
		}
	}
	dataOutputStreamIncCount(self, lenVal)
	return nil
}

func dataOutputStreamFlush(params []any) any {
	_, out, errBlk := dataOutputStreamGetOut(params, "DataOutputStream.flush")
	if errBlk != nil {
		return errBlk
	}
	return outputStreamInvokeFlush(out)
}

func dataOutputStreamClose(params []any) any {
	_, out, errBlk := dataOutputStreamGetOut(params, "DataOutputStream.close")
	if errBlk != nil {
		return errBlk
	}
	flushErr := outputStreamInvokeFlush(out)
	closeErr := outputStreamInvokeClose(out)
	if flushErr != nil {
		if errB, isErr := asGErrBlk(flushErr); isErr {
			return errB
		}
	}
	return closeErr
}

func dataOutputStreamSize(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DataOutputStream.size: null receiver")
	}
	self := params[0].(*object.Object)
	if self.FieldTable != nil {
		if fld, ok := self.FieldTable["written"]; ok && fld.Fvalue != nil {
			return int64(int32(getInt64(fld.Fvalue)))
		}
	}
	return int64(0)
}

func dataOutputStreamWriteBoolean(params []any) any {
	self, out, errBlk := dataOutputStreamGetOut(params, "DataOutputStream.writeBoolean")
	if errBlk != nil {
		return errBlk
	}
	v, _ := ghelpers.GetInt64Val(params[1])
	var b int64
	if v != 0 {
		b = 1
	}
	if res := outputStreamInvokeWriteByte(out, b); res != nil {
		if errB, isErr := asGErrBlk(res); isErr {
			return errB
		}
	}
	dataOutputStreamIncCount(self, 1)
	return nil
}

func dataOutputStreamWriteByte(params []any) any {
	return dataOutputStreamWriteInt(params)
}

func dataOutputStreamWriteShort(params []any) any {
	self, out, errBlk := dataOutputStreamGetOut(params, "DataOutputStream.writeShort")
	if errBlk != nil {
		return errBlk
	}
	v := getInt64(params[1])
	var b [2]byte
	binary.BigEndian.PutUint16(b[:], uint16(v))
	return dataOutputWriteGoBytes(self, out, b[:])
}

func dataOutputStreamWriteChar(params []any) any {
	self, out, errBlk := dataOutputStreamGetOut(params, "DataOutputStream.writeChar")
	if errBlk != nil {
		return errBlk
	}
	v := getInt64(params[1])
	var b [2]byte
	binary.BigEndian.PutUint16(b[:], uint16(v))
	return dataOutputWriteGoBytes(self, out, b[:])
}

func dataOutputStreamWriteInt32(params []any) any {
	self, out, errBlk := dataOutputStreamGetOut(params, "DataOutputStream.writeInt")
	if errBlk != nil {
		return errBlk
	}
	v := getInt64(params[1])
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], uint32(v))
	return dataOutputWriteGoBytes(self, out, b[:])
}

func dataOutputStreamWriteLong(params []any) any {
	self, out, errBlk := dataOutputStreamGetOut(params, "DataOutputStream.writeLong")
	if errBlk != nil {
		return errBlk
	}
	v := getInt64(params[1])
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(v))
	return dataOutputWriteGoBytes(self, out, b[:])
}

func dataOutputStreamWriteFloat(params []any) any {
	self, out, errBlk := dataOutputStreamGetOut(params, "DataOutputStream.writeFloat")
	if errBlk != nil {
		return errBlk
	}
	var fv float32
	switch v := params[1].(type) {
	case float64:
		fv = float32(v)
	case float32:
		fv = v
	default:
		return ghelpers.WrongArgType("DataOutputStream.writeFloat", "float", params[1])
	}
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], math.Float32bits(fv))
	return dataOutputWriteGoBytes(self, out, b[:])
}

func dataOutputStreamWriteDouble(params []any) any {
	self, out, errBlk := dataOutputStreamGetOut(params, "DataOutputStream.writeDouble")
	if errBlk != nil {
		return errBlk
	}
	var dv float64
	switch v := params[1].(type) {
	case float64:
		dv = v
	case float32:
		dv = float64(v)
	default:
		return ghelpers.WrongArgType("DataOutputStream.writeDouble", "double", params[1])
	}
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], math.Float64bits(dv))
	return dataOutputWriteGoBytes(self, out, b[:])
}

func dataOutputStreamWriteBytes(params []any) any {
	self, out, errBlk := dataOutputStreamGetOut(params, "DataOutputStream.writeBytes")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DataOutputStream.writeBytes: null String")
	}
	s := object.GoStringFromStringObject(params[1].(*object.Object))
	u16 := utf16.Encode([]rune(s))
	b := make([]byte, len(u16))
	for i, c := range u16 {
		b[i] = byte(c)
	}
	return dataOutputWriteGoBytes(self, out, b)
}

func dataOutputStreamWriteChars(params []any) any {
	self, out, errBlk := dataOutputStreamGetOut(params, "DataOutputStream.writeChars")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DataOutputStream.writeChars: null String")
	}
	s := object.GoStringFromStringObject(params[1].(*object.Object))
	u16 := utf16.Encode([]rune(s))
	b := make([]byte, len(u16)*2)
	for i, c := range u16 {
		binary.BigEndian.PutUint16(b[i*2:], c)
	}
	return dataOutputWriteGoBytes(self, out, b)
}

func encodeModifiedUTF8(str string) ([]byte, *ghelpers.GErrBlk) {
	u16 := utf16.Encode([]rune(str))
	var utflen int
	for _, c := range u16 {
		if c >= 0x0001 && c <= 0x007F {
			utflen++
		} else if c > 0x07FF {
			utflen += 3
		} else {
			utflen += 2
		}
	}
	if utflen > 65535 {
		return nil, ghelpers.GetGErrBlk(excNames.UTFDataFormatException, fmt.Sprintf("encoded string too long: %d bytes", utflen))
	}

	bytearr := make([]byte, utflen+2)
	binary.BigEndian.PutUint16(bytearr[0:2], uint16(utflen))
	count := 2
	for _, c := range u16 {
		if c >= 0x0001 && c <= 0x007F {
			bytearr[count] = byte(c)
			count++
		} else if c > 0x07FF {
			bytearr[count] = byte(0xE0 | ((c >> 12) & 0x0F))
			bytearr[count+1] = byte(0x80 | ((c >> 6) & 0x3F))
			bytearr[count+2] = byte(0x80 | (c & 0x3F))
			count += 3
		} else {
			bytearr[count] = byte(0xC0 | ((c >> 6) & 0x1F))
			bytearr[count+1] = byte(0x80 | (c & 0x3F))
			count += 2
		}
	}
	return bytearr, nil
}

func dataOutputStreamWriteUTF(params []any) any {
	self, out, errBlk := dataOutputStreamGetOut(params, "DataOutputStream.writeUTF")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DataOutputStream.writeUTF: null String")
	}
	str := object.GoStringFromStringObject(params[1].(*object.Object))
	bytearr, errBlk := encodeModifiedUTF8(str)
	if errBlk != nil {
		return errBlk
	}
	return dataOutputWriteGoBytes(self, out, bytearr)
}

// static int writeUTF(String str, DataOutput out) throws IOException
func dataOutputStreamWriteUTFStatic(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DataOutputStream.writeUTF: null String")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DataOutputStream.writeUTF: null DataOutput")
	}
	str := object.GoStringFromStringObject(params[0].(*object.Object))
	outObj, ok := params[1].(*object.Object)
	if !ok || outObj == nil || object.IsNull(outObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "DataOutputStream.writeUTF: null DataOutput")
	}

	bytearr, errBlk := encodeModifiedUTF8(str)
	if errBlk != nil {
		return errBlk
	}

	jbuf := object.JavaByteArrayFromGoByteArray(bytearr)
	bufObj := object.MakePrimitiveObject("[B", types.JavaByteArray, jbuf)
	className := getObjectClassName(outObj)

	var res any
	if className == "java/io/DataOutputStream" {
		res = dataOutputStreamWriteRange([]any{outObj, bufObj, int64(0), int64(len(bytearr))})
	} else {
		res = outputStreamInvokeWriteRange(outObj, bufObj, 0, int64(len(bytearr)))
	}
	if errB, isErr := asGErrBlk(res); isErr {
		return errB
	}
	return int64(len(bytearr))
}
