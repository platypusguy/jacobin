/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaNio

import (
	"encoding/binary"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/statics"
	"jacobin/src/types"
	"sync"
)

const byteOrderClassName = "java/nio/ByteOrder"

var (
	byteOrderMu         sync.Mutex
	byteOrderInited     bool
	byteOrderBigEndian  *object.Object
	byteOrderLittleEnd  *object.Object
	hostIsBigEndian     bool
	hostEndianChecked   bool
)

func detectHostBigEndian() bool {
	if !hostEndianChecked {
		var buf [2]byte
		binary.NativeEndian.PutUint16(buf[:], 0x0102)
		hostIsBigEndian = (buf[0] == 0x01)
		hostEndianChecked = true
	}
	return hostIsBigEndian
}

func ensureByteOrderInited() {
	byteOrderMu.Lock()
	defer byteOrderMu.Unlock()
	if byteOrderInited {
		return
	}
	cls := byteOrderClassName
	big := object.MakeEmptyObjectWithClassName(&cls)
	big.FieldTable["name"] = object.Field{
		Ftype:  types.StringClassRef,
		Fvalue: object.StringObjectFromGoString("BIG_ENDIAN"),
	}
	little := object.MakeEmptyObjectWithClassName(&cls)
	little.FieldTable["name"] = object.Field{
		Ftype:  types.StringClassRef,
		Fvalue: object.StringObjectFromGoString("LITTLE_ENDIAN"),
	}

	byteOrderBigEndian = big
	byteOrderLittleEnd = little

	_ = statics.AddStatic(byteOrderClassName+".BIG_ENDIAN", statics.Static{
		Type:  "L" + byteOrderClassName + ";",
		Value: big,
	})
	_ = statics.AddStatic(byteOrderClassName+".LITTLE_ENDIAN", statics.Static{
		Type:  "L" + byteOrderClassName + ";",
		Value: little,
	})
	byteOrderInited = true
}

func getBigEndianOrder() *object.Object {
	ensureByteOrderInited()
	return byteOrderBigEndian
}

func getLittleEndianOrder() *object.Object {
	ensureByteOrderInited()
	return byteOrderLittleEnd
}

func getNativeByteOrder() *object.Object {
	ensureByteOrderInited()
	if detectHostBigEndian() {
		return byteOrderBigEndian
	}
	return byteOrderLittleEnd
}

func isBigEndianOrderObj(obj *object.Object) bool {
	ensureByteOrderInited()
	if obj == nil || object.IsNull(obj) {
		return false
	}
	if obj == byteOrderBigEndian {
		return true
	}
	if fld, ok := obj.FieldTable["name"]; ok {
		if sObj, ok := fld.Fvalue.(*object.Object); ok && object.IsStringObject(sObj) {
			return object.GoStringFromStringObject(sObj) == "BIG_ENDIAN"
		}
	}
	return false
}

func Load_Nio_ByteOrder() {
	ghelpers.MethodSignatures["java/nio/ByteOrder.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  byteOrderClinit,
		}

	ghelpers.MethodSignatures["java/nio/ByteOrder.nativeOrder()Ljava/nio/ByteOrder;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  byteOrderNativeOrder,
		}

	ghelpers.MethodSignatures["java/nio/ByteOrder.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  byteOrderToString,
		}

	ghelpers.MethodSignatures["java/nio/ByteOrder.equals(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  byteOrderEquals,
		}

	ghelpers.MethodSignatures["java/nio/ByteOrder.hashCode()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  byteOrderHashCode,
		}
}

func byteOrderClinit([]any) any {
	ensureByteOrderInited()
	return nil
}

func byteOrderNativeOrder([]any) any {
	return getNativeByteOrder()
}

func byteOrderToString(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ByteOrder.toString: null receiver")
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ByteOrder.toString: invalid receiver")
	}
	if fld, ok := self.FieldTable["name"]; ok {
		if sObj, ok := fld.Fvalue.(*object.Object); ok && object.IsStringObject(sObj) {
			return sObj
		}
	}
	return object.StringObjectFromGoString("BIG_ENDIAN")
}

func byteOrderEquals(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ByteOrder.equals: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return types.JavaBoolFalse
	}
	self, ok1 := params[0].(*object.Object)
	other, ok2 := params[1].(*object.Object)
	if !ok1 || !ok2 {
		return types.JavaBoolFalse
	}
	if self == other {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func byteOrderHashCode(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ByteOrder.hashCode: null receiver")
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return int64(0)
	}
	return int64(int32(self.Mark.Hash))
}
