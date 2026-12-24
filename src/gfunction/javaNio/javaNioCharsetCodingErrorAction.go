/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaNio

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/statics"
	"jacobin/src/types"
	"sync"
)

const codingErrorActionClassName = "java/nio/charset/CodingErrorAction"

var (
	codingErrorActionMu      sync.Mutex
	codingErrorActionInited  bool
	codingErrorActionIgnore  *object.Object
	codingErrorActionReplace *object.Object
	codingErrorActionReport  *object.Object
)

func ensureCodingErrorActionInited() {
	codingErrorActionMu.Lock()
	defer codingErrorActionMu.Unlock()
	if codingErrorActionInited {
		return
	}
	makeAction := func(name string) *object.Object {
		cls := codingErrorActionClassName
		obj := object.MakeEmptyObjectWithClassName(&cls)
		obj.FieldTable["name"] = object.Field{
			Ftype:  types.StringClassRef,
			Fvalue: object.StringObjectFromGoString(name),
		}
		_ = statics.AddStatic(codingErrorActionClassName+"."+name, statics.Static{
			Type:  "L" + codingErrorActionClassName + ";",
			Value: obj,
		})
		return obj
	}
	codingErrorActionIgnore = makeAction("IGNORE")
	codingErrorActionReplace = makeAction("REPLACE")
	codingErrorActionReport = makeAction("REPORT")
	codingErrorActionInited = true
}

func getCodingErrorActionIgnore() *object.Object {
	ensureCodingErrorActionInited()
	return codingErrorActionIgnore
}

func getCodingErrorActionReplace() *object.Object {
	ensureCodingErrorActionInited()
	return codingErrorActionReplace
}

func getCodingErrorActionReport() *object.Object {
	ensureCodingErrorActionInited()
	return codingErrorActionReport
}

func getCodingErrorActionName(obj *object.Object) (string, bool) {
	if obj == nil || object.IsNull(obj) || obj.FieldTable == nil {
		return "", false
	}
	fld, ok := obj.FieldTable["name"]
	if !ok {
		return "", false
	}
	sObj, ok := fld.Fvalue.(*object.Object)
	if !ok || sObj == nil || !object.IsStringObject(sObj) {
		return "", false
	}
	return object.GoStringFromStringObject(sObj), true
}

func Load_Nio_Charset_CodingErrorAction() {
	ghelpers.MethodSignatures["java/nio/charset/CodingErrorAction.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  codingErrorActionClinit,
		}

	ghelpers.MethodSignatures["java/nio/charset/CodingErrorAction.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  codingErrorActionToString,
		}

	ghelpers.MethodSignatures["java/nio/charset/CodingErrorAction.equals(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  codingErrorActionEquals,
		}

	ghelpers.MethodSignatures["java/nio/charset/CodingErrorAction.hashCode()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  codingErrorActionHashCode,
		}
}

func codingErrorActionClinit([]any) any {
	ensureCodingErrorActionInited()
	return nil
}

func codingErrorActionToString(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CodingErrorAction.toString: null receiver")
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CodingErrorAction.toString: invalid receiver")
	}
	name, ok := getCodingErrorActionName(self)
	if !ok {
		return object.StringObjectFromGoString("REPORT")
	}
	return object.StringObjectFromGoString(name)
}

func codingErrorActionEquals(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CodingErrorAction.equals: null receiver")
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
	n1, ok1 := getCodingErrorActionName(self)
	n2, ok2 := getCodingErrorActionName(other)
	if ok1 && ok2 && n1 == n2 && object.GoStringFromStringPoolIndex(other.KlassName) == codingErrorActionClassName {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func codingErrorActionHashCode(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CodingErrorAction.hashCode: null receiver")
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return int64(0)
	}
	return int64(int32(self.Mark.Hash))
}
