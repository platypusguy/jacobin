/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaUtil

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/statics"
	"jacobin/src/types"
	"sync"
)

// Load_Util_Concurrent_Future_State registers java.util.concurrent.Future$State G-functions.
func Load_Util_Concurrent_Future_State() {
	ghelpers.MethodSignatures["java/util/concurrent/Future$State.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: futureStateClinit}

	ghelpers.MethodSignatures["java/util/concurrent/Future$State.compareTo(Ljava/lang/Enum;)I"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: futureStateCompareTo}

	ghelpers.MethodSignatures["java/util/concurrent/Future$State.compareTo(Ljava/lang/Object;)I"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: futureStateCompareTo}

	ghelpers.MethodSignatures["java/util/concurrent/Future$State.equals(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: futureStateEquals}

	ghelpers.MethodSignatures["java/util/concurrent/Future$State.hashCode()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: futureStateHashCode}

	ghelpers.MethodSignatures["java/util/concurrent/Future$State.name()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: futureStateName}

	ghelpers.MethodSignatures["java/util/concurrent/Future$State.ordinal()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: futureStateOrdinal}

	ghelpers.MethodSignatures["java/util/concurrent/Future$State.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: futureStateName}

	ghelpers.MethodSignatures["java/util/concurrent/Future$State.valueOf(Ljava/lang/String;)Ljava/util/concurrent/Future$State;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: futureStateValueOf}

	ghelpers.MethodSignatures["java/util/concurrent/Future$State.values()[Ljava/util/concurrent/Future$State;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: futureStateValues}
}

var futureStateClassName = "java/util/concurrent/Future$State"

var (
	futureStateNames = []string{"RUNNING", "SUCCESS", "FAILED", "CANCELLED"}
	futureStateMu    sync.Mutex
	futureStateObjs  []*object.Object
)

func ensureFutureStateInited() {
	futureStateMu.Lock()
	defer futureStateMu.Unlock()
	needCreate := len(futureStateObjs) != len(futureStateNames)
	if !needCreate {
		if object.GoStringFromStringPoolIndex(futureStateObjs[0].KlassName) != futureStateClassName {
			needCreate = true
		}
	}
	if needCreate {
		futureStateObjs = make([]*object.Object, len(futureStateNames))
		for i, nm := range futureStateNames {
			obj := object.MakeEmptyObjectWithClassName(&futureStateClassName)
			obj.FieldTable["name"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(nm)}
			obj.FieldTable["ordinal"] = object.Field{Ftype: types.Int, Fvalue: int64(i)}
			futureStateObjs[i] = obj
		}
	}
	for i, nm := range futureStateNames {
		_ = statics.AddStatic(futureStateClassName+"."+nm, statics.Static{
			Type:  "Ljava/util/concurrent/Future$State;",
			Value: futureStateObjs[i],
		})
	}
}

func getFutureStateByOrdinal(ord int) *object.Object {
	ensureFutureStateInited()
	if ord >= 0 && ord < len(futureStateObjs) {
		return futureStateObjs[ord]
	}
	return futureStateObjs[0]
}

func futureStateClinit(_ []interface{}) interface{} {
	ensureFutureStateInited()
	return nil
}

func futureStateValues(_ []interface{}) interface{} {
	ensureFutureStateInited()
	arr := object.Make1DimRefArray("Ljava/util/concurrent/Future$State;", int64(len(futureStateObjs)))
	raw := arr.FieldTable["value"].Fvalue.([]*object.Object)
	copy(raw, futureStateObjs)
	return arr
}

func futureStateValueOf(params []interface{}) interface{} {
	ensureFutureStateInited()
	if len(params) < 1 || params[0] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Future.State.valueOf: null name")
	}
	strObj, ok := params[0].(*object.Object)
	if !ok || object.IsNull(strObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Future.State.valueOf: null name")
	}
	name := object.GoStringFromStringObject(strObj)
	for i, nm := range futureStateNames {
		if nm == name {
			return futureStateObjs[i]
		}
	}
	return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "No enum constant java.util.concurrent.Future.State."+name)
}

func futureStateName(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Future.State.name: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Future.State.name: null self")
	}
	self.ThMutex.RLock()
	fld, exists := self.FieldTable["name"]
	self.ThMutex.RUnlock()
	if !exists {
		return object.Null
	}
	return fld.Fvalue
}

func futureStateOrdinal(params []interface{}) interface{} {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Future.State.ordinal: null self")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Future.State.ordinal: null self")
	}
	self.ThMutex.RLock()
	fld, exists := self.FieldTable["ordinal"]
	self.ThMutex.RUnlock()
	if !exists {
		return int64(0)
	}
	if ord, ok := ghelpers.GetInt64Val(fld.Fvalue); ok {
		return ord
	}
	return int64(0)
}

func futureStateEquals(params []interface{}) interface{} {
	if len(params) < 2 {
		return types.JavaBoolFalse
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Future.State.equals: null self")
	}
	other, ok := params[1].(*object.Object)
	if !ok || object.IsNull(other) {
		return types.JavaBoolFalse
	}
	if self == other {
		return types.JavaBoolTrue
	}
	if object.GoStringFromStringPoolIndex(other.KlassName) == futureStateClassName {
		o1 := futureStateOrdinal([]interface{}{self}).(int64)
		o2 := futureStateOrdinal([]interface{}{other}).(int64)
		if o1 == o2 {
			return types.JavaBoolTrue
		}
	}
	return types.JavaBoolFalse
}

func futureStateHashCode(params []interface{}) interface{} {
	return futureStateOrdinal(params)
}

func futureStateCompareTo(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Future.State.compareTo: insufficient arguments")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Future.State.compareTo: null self")
	}
	other, ok := params[1].(*object.Object)
	if !ok || object.IsNull(other) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Future.State.compareTo: null other")
	}
	if object.GoStringFromStringPoolIndex(other.KlassName) != futureStateClassName {
		return ghelpers.GetGErrBlk(excNames.ClassCastException, "Future.State.compareTo: incompatible object")
	}
	o1 := futureStateOrdinal([]interface{}{self}).(int64)
	o2 := futureStateOrdinal([]interface{}{other}).(int64)
	return o1 - o2
}
