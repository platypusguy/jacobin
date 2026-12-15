/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaIo

import (
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
	"math"
)

func Load_Io_PushbackInputStream() {
	ghelpers.MethodSignatures["java/io/PushbackInputStream.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/io/PushbackInputStream.<init>(Ljava/io/InputStream;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  pushbackInputStreamInit,
		}

	ghelpers.MethodSignatures["java/io/PushbackInputStream.<init>(Ljava/io/InputStream;I)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  pushbackInputStreamInit,
		}

	ghelpers.MethodSignatures["java/io/PushbackInputStream.available()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  pushbackInputStreamAvailable,
		}

	ghelpers.MethodSignatures["java/io/PushbackInputStream.close()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  pushbackInputStreamClose,
		}

	ghelpers.MethodSignatures["java/io/PushbackInputStream.mark(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  ghelpers.JustReturn,
		}

	ghelpers.MethodSignatures["java/io/PushbackInputStream.markSupported()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ReturnFalse,
		}

	ghelpers.MethodSignatures["java/io/PushbackInputStream.read()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  pushbackInputStreamRead,
		}

	ghelpers.MethodSignatures["java/io/PushbackInputStream.read([B)I"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  pushbackInputStreamReadByteArray,
		}

	ghelpers.MethodSignatures["java/io/PushbackInputStream.read([BII)I"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  pushbackInputStreamReadRange,
		}

	ghelpers.MethodSignatures["java/io/PushbackInputStream.reset()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  pushbackInputStreamReset,
		}

	ghelpers.MethodSignatures["java/io/PushbackInputStream.skip(J)J"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  pushbackInputStreamSkip,
		}

	ghelpers.MethodSignatures["java/io/PushbackInputStream.transferTo(Ljava/io/OutputStream;)J"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  pushbackInputStreamTransferTo,
		}

	ghelpers.MethodSignatures["java/io/PushbackInputStream.unread(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  pushbackInputStreamUnreadByte,
		}

	ghelpers.MethodSignatures["java/io/PushbackInputStream.unread([B)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  pushbackInputStreamUnreadByteArray,
		}

	ghelpers.MethodSignatures["java/io/PushbackInputStream.unread([BII)V"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  pushbackInputStreamUnreadRange,
		}
}

func pushbackInputStreamInit(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "PushbackInputStream.<init>: null receiver")
	}
	self := params[0].(*object.Object)
	var in *object.Object
	if params[1] != nil && !object.IsNull(params[1]) {
		in = params[1].(*object.Object)
	}

	size := int64(1)
	if len(params) >= 3 {
		size = getInt64(params[2])
		if size <= 0 {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "size <= 0")
		}
	}

	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	self.FieldTable["in"] = object.Field{Ftype: "Ljava/io/InputStream;", Fvalue: in}
	self.FieldTable["buf"] = object.Field{Ftype: "[B", Fvalue: make([]types.JavaByte, size)}
	self.FieldTable["pos"] = object.Field{Ftype: "I", Fvalue: size}
	return nil
}

func pushbackEnsureOpen(self *object.Object) (*object.Object, []types.JavaByte, int64, *ghelpers.GErrBlk) {
	if self == nil || object.IsNull(self) {
		return nil, nil, 0, ghelpers.GetGErrBlk(excNames.NullPointerException, "PushbackInputStream: null receiver")
	}
	inFld, okIn := self.FieldTable["in"]
	bufFld, okBuf := self.FieldTable["buf"]
	if !okIn || inFld.Fvalue == nil || object.IsNull(inFld.Fvalue) || !okBuf || bufFld.Fvalue == nil {
		return nil, nil, 0, ghelpers.GetGErrBlk(excNames.IOException, "Stream closed")
	}
	in, ok := inFld.Fvalue.(*object.Object)
	if !ok || in == nil || object.IsNull(in) {
		return nil, nil, 0, ghelpers.GetGErrBlk(excNames.IOException, "Stream closed")
	}
	buf, ok := bufFld.Fvalue.([]types.JavaByte)
	if !ok || buf == nil {
		return nil, nil, 0, ghelpers.GetGErrBlk(excNames.IOException, "Stream closed")
	}
	pos := getInt64(self.FieldTable["pos"].Fvalue)
	return in, buf, pos, nil
}

func pushbackInputStreamRead(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "PushbackInputStream.read: null receiver")
	}
	self := params[0].(*object.Object)
	in, buf, pos, errBlk := pushbackEnsureOpen(self)
	if errBlk != nil {
		return errBlk
	}
	if pos < int64(len(buf)) {
		b := int64(uint8(buf[pos]))
		self.FieldTable["pos"] = object.Field{Ftype: "I", Fvalue: pos + 1}
		return b
	}
	return inputStreamInvokeReadByte(in)
}

func pushbackInputStreamReadByteArray(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "PushbackInputStream.read: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "PushbackInputStream.read: null buffer")
	}
	bufObj := params[1].(*object.Object)
	javaBytes, ok := extractJavaByteSlice(bufObj)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "PushbackInputStream.read: byte array lacks value field")
	}
	return pushbackInputStreamReadRange([]any{params[0], bufObj, int64(0), int64(len(javaBytes))})
}

func pushbackInputStreamReadRange(params []any) any {
	if len(params) < 4 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "PushbackInputStream.read: null receiver")
	}
	self := params[0].(*object.Object)
	in, pbuf, pos, errBlk := pushbackEnsureOpen(self)
	if errBlk != nil {
		return errBlk
	}

	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "PushbackInputStream.read: null buffer")
	}
	dstObj := params[1].(*object.Object)
	dst, ok := extractJavaByteSlice(dstObj)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "PushbackInputStream.read: byte array lacks value field")
	}

	off := getInt64(params[2])
	lenVal := getInt64(params[3])
	if off < 0 || lenVal < 0 || lenVal > int64(len(dst))-off {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException,
			fmt.Sprintf("PushbackInputStream.read: offset=%d, length=%d, array length=%d", off, lenVal, len(dst)))
	}
	if lenVal == 0 {
		return int64(0)
	}

	avail := int64(len(pbuf)) - pos
	if avail > 0 {
		if lenVal < avail {
			avail = lenVal
		}
		copy(dst[off:off+avail], pbuf[pos:pos+avail])
		pos += avail
		self.FieldTable["pos"] = object.Field{Ftype: "I", Fvalue: pos}
		off += avail
		lenVal -= avail
	}
	if lenVal > 0 {
		res := inputStreamInvokeReadRange(in, dstObj, off, lenVal)
		if errB, isErr := asGErrBlk(res); isErr {
			if avail > 0 {
				return avail
			}
			return errB
		}
		n := getInt64(res)
		if n == -1 {
			if avail == 0 {
				return int64(-1)
			}
			return avail
		}
		return avail + n
	}
	return avail
}

func pushbackInputStreamUnreadByte(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "PushbackInputStream.unread: null receiver")
	}
	self := params[0].(*object.Object)
	_, buf, pos, errBlk := pushbackEnsureOpen(self)
	if errBlk != nil {
		return errBlk
	}
	if pos == 0 {
		return ghelpers.GetGErrBlk(excNames.IOException, "Push back buffer is full")
	}
	pos--
	buf[pos] = types.JavaByte(getInt64(params[1]))
	self.FieldTable["pos"] = object.Field{Ftype: "I", Fvalue: pos}
	return nil
}

func pushbackInputStreamUnreadByteArray(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "PushbackInputStream.unread: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "PushbackInputStream.unread: null buffer")
	}
	bufObj := params[1].(*object.Object)
	javaBytes, ok := extractJavaByteSlice(bufObj)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "PushbackInputStream.unread: byte array lacks value field")
	}
	return pushbackInputStreamUnreadRange([]any{params[0], bufObj, int64(0), int64(len(javaBytes))})
}

func pushbackInputStreamUnreadRange(params []any) any {
	if len(params) < 4 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "PushbackInputStream.unread: null receiver")
	}
	self := params[0].(*object.Object)
	_, pbuf, pos, errBlk := pushbackEnsureOpen(self)
	if errBlk != nil {
		return errBlk
	}

	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "PushbackInputStream.unread: null buffer")
	}
	srcObj := params[1].(*object.Object)
	src, ok := extractJavaByteSlice(srcObj)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "PushbackInputStream.unread: byte array lacks value field")
	}

	off := getInt64(params[2])
	lenVal := getInt64(params[3])
	if off < 0 || lenVal < 0 || lenVal > int64(len(src))-off {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException,
			fmt.Sprintf("PushbackInputStream.unread: offset=%d, length=%d, array length=%d", off, lenVal, len(src)))
	}
	if lenVal > pos {
		return ghelpers.GetGErrBlk(excNames.IOException, "Push back buffer is full")
	}
	pos -= lenVal
	copy(pbuf[pos:pos+lenVal], src[off:off+lenVal])
	self.FieldTable["pos"] = object.Field{Ftype: "I", Fvalue: pos}
	return nil
}

func pushbackInputStreamAvailable(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "PushbackInputStream.available: null receiver")
	}
	self := params[0].(*object.Object)
	in, buf, pos, errBlk := pushbackEnsureOpen(self)
	if errBlk != nil {
		return errBlk
	}
	n := int64(len(buf)) - pos
	res := invokeInputStreamAvailable(in)
	if errB, isErr := asGErrBlk(res); isErr {
		return errB
	}
	avail := getInt64(res)
	if n > int64(math.MaxInt32)-avail {
		return int64(math.MaxInt32)
	}
	return n + avail
}

func pushbackInputStreamSkip(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "PushbackInputStream.skip: null receiver")
	}
	self := params[0].(*object.Object)
	in, buf, pos, errBlk := pushbackEnsureOpen(self)
	if errBlk != nil {
		return errBlk
	}
	n := getInt64(params[1])
	if n <= 0 {
		return int64(0)
	}

	pskip := int64(len(buf)) - pos
	if pskip > 0 {
		if n < pskip {
			pskip = n
		}
		pos += pskip
		self.FieldTable["pos"] = object.Field{Ftype: "I", Fvalue: pos}
		n -= pskip
	}
	if n > 0 {
		res := inputStreamInvokeSkip(in, n)
		if errB, isErr := asGErrBlk(res); isErr {
			return errB
		}
		pskip += getInt64(res)
	}
	return pskip
}

func pushbackInputStreamReset(params []any) any {
	return ghelpers.GetGErrBlk(excNames.IOException, "mark/reset not supported")
}

func pushbackInputStreamClose(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return nil
	}
	self := params[0].(*object.Object)
	inFld, ok := self.FieldTable["in"]
	if !ok || inFld.Fvalue == nil || object.IsNull(inFld.Fvalue) {
		return nil
	}
	in, ok := inFld.Fvalue.(*object.Object)
	self.FieldTable["in"] = object.Field{Ftype: "Ljava/io/InputStream;", Fvalue: nil}
	self.FieldTable["buf"] = object.Field{Ftype: "[B", Fvalue: nil}
	if ok && in != nil && !object.IsNull(in) {
		return invokeInputStreamClose(in)
	}
	return nil
}

func pushbackInputStreamTransferTo(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "PushbackInputStream.transferTo: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "PushbackInputStream.transferTo: null OutputStream")
	}
	self := params[0].(*object.Object)
	out := params[1].(*object.Object)
	in, buf, pos, errBlk := pushbackEnsureOpen(self)
	if errBlk != nil {
		return errBlk
	}

	var transferred int64
	avail := int64(len(buf)) - pos
	if avail > 0 {
		bufObj := object.MakePrimitiveObject("[B", types.JavaByteArray, buf)
		if res := outputStreamInvokeWriteRange(out, bufObj, pos, avail); res != nil {
			if errB, isErr := asGErrBlk(res); isErr {
				return errB
			}
		}
		self.FieldTable["pos"] = object.Field{Ftype: "I", Fvalue: int64(len(buf))}
		transferred += avail
	}

	res := inputStreamTransferTo([]any{in, out})
	if errB, isErr := asGErrBlk(res); isErr {
		return errB
	}
	return transferred + getInt64(res)
}

func extractJavaByteSlice(arrObj *object.Object) ([]types.JavaByte, bool) {
	if arrObj == nil || object.IsNull(arrObj) || arrObj.FieldTable == nil {
		return nil, false
	}
	fld, ok := arrObj.FieldTable["value"]
	if !ok || fld.Fvalue == nil {
		return nil, false
	}
	if b, ok := fld.Fvalue.([]types.JavaByte); ok {
		return b, true
	}
	return nil, false
}

func invokeInputStreamAvailable(in *object.Object) any {
	className := getObjectClassName(in)
	if className != "" {
		method := fmt.Sprintf("%s.available()I", className)
		if gmeth, ok := ghelpers.MethodSignatures[method]; ok && gmeth.GFunction != nil {
			res := ghelpers.Invoke(method, []any{in})
			if errBlk, isErr := asGErrBlk(res); !isErr || errBlk.ExceptionType != excNames.NoSuchMethodException {
				return res
			}
		}
	}
	return int64(0)
}

func invokeInputStreamClose(in *object.Object) any {
	className := getObjectClassName(in)
	if className != "" {
		method := fmt.Sprintf("%s.close()V", className)
		if gmeth, ok := ghelpers.MethodSignatures[method]; ok && gmeth.GFunction != nil {
			res := ghelpers.Invoke(method, []any{in})
			if errBlk, isErr := asGErrBlk(res); !isErr || errBlk.ExceptionType != excNames.NoSuchMethodException {
				return res
			}
		}
	}
	return nil
}

func invokeInputStreamMark(in *object.Object, readlimit int64) any {
	className := getObjectClassName(in)
	if className != "" {
		method := fmt.Sprintf("%s.mark(I)V", className)
		if gmeth, ok := ghelpers.MethodSignatures[method]; ok && gmeth.GFunction != nil {
			res := ghelpers.Invoke(method, []any{in, readlimit})
			if errBlk, isErr := asGErrBlk(res); !isErr || errBlk.ExceptionType != excNames.NoSuchMethodException {
				return res
			}
		}
	}
	return nil
}

func invokeInputStreamMarkSupported(in *object.Object) any {
	className := getObjectClassName(in)
	if className != "" {
		method := fmt.Sprintf("%s.markSupported()Z", className)
		if gmeth, ok := ghelpers.MethodSignatures[method]; ok && gmeth.GFunction != nil {
			res := ghelpers.Invoke(method, []any{in})
			if errBlk, isErr := asGErrBlk(res); !isErr || errBlk.ExceptionType != excNames.NoSuchMethodException {
				return res
			}
		}
	}
	return types.JavaBoolFalse
}

func invokeInputStreamReset(in *object.Object) any {
	className := getObjectClassName(in)
	if className != "" {
		method := fmt.Sprintf("%s.reset()V", className)
		if gmeth, ok := ghelpers.MethodSignatures[method]; ok && gmeth.GFunction != nil {
			res := ghelpers.Invoke(method, []any{in})
			if errBlk, isErr := asGErrBlk(res); !isErr || errBlk.ExceptionType != excNames.NoSuchMethodException {
				return res
			}
		}
	}
	return ghelpers.GetGErrBlk(excNames.IOException, "mark/reset not supported")
}
