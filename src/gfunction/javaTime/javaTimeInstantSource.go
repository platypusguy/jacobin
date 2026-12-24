/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaTime

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/statics"
	"jacobin/src/types"
	"time"
)

// Load_Time_InstantSource registers method signatures for java/time/InstantSource
// and its Clock inner implementations (Clock$SourceClock, Clock$SystemInstantSource).
func Load_Time_InstantSource() {
	ensureInstantSourceInited()

	ghelpers.MethodSignatures["java/time/Clock$SourceClock.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  instantSourceClinit,
		}

	ghelpers.MethodSignatures["java/time/Clock$SourceClock.<init>(Ljava/time/InstantSource;Ljava/time/ZoneId;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  sourceClockInit,
		}

	ghelpers.MethodSignatures["java/time/Clock$SourceClock.equals(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  clockEquals,
		}

	ghelpers.MethodSignatures["java/time/Clock$SourceClock.getZone()Ljava/time/ZoneId;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  clockGetZone,
		}

	ghelpers.MethodSignatures["java/time/Clock$SourceClock.hashCode()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  clockHashCode,
		}

	ghelpers.MethodSignatures["java/time/Clock$SourceClock.instant()Ljava/time/Instant;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  clockInstant,
		}

	ghelpers.MethodSignatures["java/time/Clock$SourceClock.millis()J"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  clockMillis,
		}

	ghelpers.MethodSignatures["java/time/Clock$SourceClock.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  clockToString,
		}

	ghelpers.MethodSignatures["java/time/Clock$SourceClock.withZone(Ljava/time/ZoneId;)Ljava/time/Clock;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  clockWithZone,
		}

	ghelpers.MethodSignatures["java/time/Clock$SystemInstantSource.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  instantSourceClinit,
		}

	ghelpers.MethodSignatures["java/time/Clock$SystemInstantSource.<init>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  systemInstantSourceInit,
		}

	ghelpers.MethodSignatures["java/time/Clock$SystemInstantSource.equals(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  systemInstantSourceEquals,
		}

	ghelpers.MethodSignatures["java/time/Clock$SystemInstantSource.hashCode()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  systemInstantSourceHashCode,
		}

	ghelpers.MethodSignatures["java/time/Clock$SystemInstantSource.instant()Ljava/time/Instant;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  systemInstantSourceInstant,
		}

	ghelpers.MethodSignatures["java/time/Clock$SystemInstantSource.millis()J"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  systemInstantSourceMillis,
		}

	ghelpers.MethodSignatures["java/time/Clock$SystemInstantSource.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  systemInstantSourceToString,
		}

	ghelpers.MethodSignatures["java/time/Clock$SystemInstantSource.withZone(Ljava/time/ZoneId;)Ljava/time/Clock;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  systemInstantSourceWithZone,
		}

	ghelpers.MethodSignatures["java/time/InstantSource.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  instantSourceClinit,
		}

	ghelpers.MethodSignatures["java/time/InstantSource.fixed(Ljava/time/Instant;)Ljava/time/InstantSource;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  instantSourceFixed,
		}

	ghelpers.MethodSignatures["java/time/InstantSource.instant()Ljava/time/Instant;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  instantSourceInstant,
		}

	ghelpers.MethodSignatures["java/time/InstantSource.millis()J"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  instantSourceMillis,
		}

	ghelpers.MethodSignatures["java/time/InstantSource.offset(Ljava/time/InstantSource;Ljava/time/Duration;)Ljava/time/InstantSource;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  instantSourceOffset,
		}

	ghelpers.MethodSignatures["java/time/InstantSource.system()Ljava/time/InstantSource;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  instantSourceSystem,
		}

	ghelpers.MethodSignatures["java/time/InstantSource.tick(Ljava/time/InstantSource;Ljava/time/Duration;)Ljava/time/InstantSource;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  instantSourceTick,
		}

	ghelpers.MethodSignatures["java/time/InstantSource.withZone(Ljava/time/ZoneId;)Ljava/time/Clock;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  instantSourceWithZone,
		}
}

var (
	classNameInstantSourceVal       = "java/time/InstantSource"
	classNameSystemInstantSourceVal = "java/time/Clock$SystemInstantSource"
	classNameSourceClockVal         = "java/time/Clock$SourceClock"
	systemInstantSourceInstance     *object.Object
)

func ensureInstantSourceInited() {
	ensureClockInited()
	if systemInstantSourceInstance != nil &&
		object.GoStringFromStringPoolIndex(systemInstantSourceInstance.KlassName) == classNameSystemInstantSourceVal {
		return
	}
	systemInstantSourceInstance = object.MakeEmptyObjectWithClassName(&classNameSystemInstantSourceVal)
	_ = statics.AddStatic(classNameSystemInstantSourceVal+".INSTANCE", statics.Static{
		Type:  "Ljava/time/Clock$SystemInstantSource;",
		Value: systemInstantSourceInstance,
	})
}

func instantSourceClinit([]any) any {
	ensureInstantSourceInited()
	return nil
}

func isClockObject(obj *object.Object) bool {
	if obj == nil || object.IsNull(obj) {
		return false
	}
	kName := object.GoStringFromStringPoolIndex(obj.KlassName)
	switch kName {
	case classNameClockVal,
		classNameSystemClockVal,
		classNameFixedClockVal,
		classNameOffsetClockVal,
		classNameTickClockVal,
		classNameSourceClockVal:
		return true
	}
	if obj.FieldTable != nil {
		if _, hasType := obj.FieldTable["clockType"]; hasType {
			return true
		}
	}
	return false
}

func isSystemInstantSourceObject(obj *object.Object) bool {
	if obj == nil || object.IsNull(obj) {
		return false
	}
	return object.GoStringFromStringPoolIndex(obj.KlassName) == classNameSystemInstantSourceVal
}

func createSourceClock(baseSource, zoneObj *object.Object) *object.Object {
	obj := object.MakeEmptyObjectWithClassName(&classNameSourceClockVal)
	obj.FieldTable["baseSource"] = object.Field{Ftype: types.Ref, Fvalue: baseSource}
	obj.FieldTable["zone"] = object.Field{Ftype: types.Ref, Fvalue: zoneObj}
	obj.FieldTable["clockType"] = object.Field{Ftype: types.Int, Fvalue: int64(clockTypeSource)}
	return obj
}

// ---------- java/time/InstantSource static methods ----------

// "java/time/InstantSource.system()Ljava/time/InstantSource;"
func instantSourceSystem([]any) any {
	ensureInstantSourceInited()
	return systemInstantSourceInstance
}

// "java/time/InstantSource.fixed(Ljava/time/Instant;)Ljava/time/InstantSource;"
func instantSourceFixed(params []any) any {
	ensureInstantSourceInited()
	if len(params) < 1 || params[0] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "fixedInstant")
	}
	instObj, ok := params[0].(*object.Object)
	if !ok || object.IsNull(instObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "fixedInstant")
	}
	return createFixedClock(instObj, zoneOffsetUTC)
}

// "java/time/InstantSource.offset(Ljava/time/InstantSource;Ljava/time/Duration;)Ljava/time/InstantSource;"
func instantSourceOffset(params []any) any {
	ensureInstantSourceInited()
	if len(params) < 1 || params[0] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "baseSource")
	}
	baseSource, ok := params[0].(*object.Object)
	if !ok || object.IsNull(baseSource) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "baseSource")
	}
	if len(params) < 2 || params[1] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "offsetDuration")
	}
	offsetDur, ok := params[1].(*object.Object)
	if !ok || object.IsNull(offsetDur) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "offsetDuration")
	}

	baseClockRes := instantSourceWithZone([]any{baseSource, zoneOffsetUTC})
	if errBlk, isErr := baseClockRes.(*ghelpers.GErrBlk); isErr {
		return errBlk
	}
	return clockOffset([]any{baseClockRes.(*object.Object), offsetDur})
}

// "java/time/InstantSource.tick(Ljava/time/InstantSource;Ljava/time/Duration;)Ljava/time/InstantSource;"
func instantSourceTick(params []any) any {
	ensureInstantSourceInited()
	if len(params) < 1 || params[0] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "baseSource")
	}
	baseSource, ok := params[0].(*object.Object)
	if !ok || object.IsNull(baseSource) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "baseSource")
	}
	if len(params) < 2 || params[1] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "tickDuration")
	}
	tickDur, ok := params[1].(*object.Object)
	if !ok || object.IsNull(tickDur) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "tickDuration")
	}

	baseClockRes := instantSourceWithZone([]any{baseSource, zoneOffsetUTC})
	if errBlk, isErr := baseClockRes.(*ghelpers.GErrBlk); isErr {
		return errBlk
	}
	return clockTick([]any{baseClockRes.(*object.Object), tickDur})
}

// ---------- java/time/InstantSource instance methods ----------

// "java/time/InstantSource.instant()Ljava/time/Instant;"
func instantSourceInstant(params []any) any {
	if len(params) < 1 || params[0] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "InstantSource.instant: self is null")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "InstantSource.instant: self is null")
	}
	if isSystemInstantSourceObject(self) {
		return systemInstantSourceInstant([]any{self})
	}
	if isClockObject(self) {
		return clockInstant([]any{self})
	}
	return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "InstantSource.instant: unsupported InstantSource implementation")
}

// "java/time/InstantSource.millis()J"
func instantSourceMillis(params []any) any {
	if len(params) < 1 || params[0] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "InstantSource.millis: self is null")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "InstantSource.millis: self is null")
	}
	if isSystemInstantSourceObject(self) {
		return systemInstantSourceMillis([]any{self})
	}
	if isClockObject(self) {
		return clockMillis([]any{self})
	}
	instRes := instantSourceInstant([]any{self})
	if errBlk, isErr := instRes.(*ghelpers.GErrBlk); isErr {
		return errBlk
	}
	return instantToEpochMilli([]any{instRes.(*object.Object)})
}

// "java/time/InstantSource.withZone(Ljava/time/ZoneId;)Ljava/time/Clock;"
func instantSourceWithZone(params []any) any {
	ensureInstantSourceInited()
	if len(params) < 1 || params[0] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "InstantSource.withZone: self is null")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "InstantSource.withZone: self is null")
	}
	if len(params) < 2 || params[1] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "zone")
	}
	zoneObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(zoneObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "zone")
	}

	if isSystemInstantSourceObject(self) {
		return createSystemClock(zoneObj)
	}
	if isClockObject(self) {
		return clockWithZone([]any{self, zoneObj})
	}
	return createSourceClock(self, zoneObj)
}

// ---------- java/time/Clock$SystemInstantSource methods ----------

func systemInstantSourceInit([]any) any {
	ensureInstantSourceInited()
	return nil
}

func systemInstantSourceInstant(params []any) any {
	if len(params) < 1 || params[0] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SystemInstantSource.instant: self is null")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SystemInstantSource.instant: self is null")
	}
	now := time.Now().UTC()
	return createInstant(now.Unix(), int64(now.Nanosecond()))
}

func systemInstantSourceMillis(params []any) any {
	if len(params) < 1 || params[0] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SystemInstantSource.millis: self is null")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SystemInstantSource.millis: self is null")
	}
	return time.Now().UnixMilli()
}

func systemInstantSourceWithZone(params []any) any {
	ensureInstantSourceInited()
	if len(params) < 1 || params[0] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SystemInstantSource.withZone: self is null")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SystemInstantSource.withZone: self is null")
	}
	if len(params) < 2 || params[1] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "zone")
	}
	zoneObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(zoneObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "zone")
	}
	return createSystemClock(zoneObj)
}

func systemInstantSourceEquals(params []any) any {
	if len(params) < 2 || params[0] == nil || params[1] == nil {
		return types.JavaBoolFalse
	}
	self, ok1 := params[0].(*object.Object)
	other, ok2 := params[1].(*object.Object)
	if !ok1 || !ok2 || object.IsNull(self) || object.IsNull(other) {
		return types.JavaBoolFalse
	}
	return types.ConvertGoBoolToJavaBool(isSystemInstantSourceObject(self) && isSystemInstantSourceObject(other))
}

func systemInstantSourceHashCode(params []any) any {
	if len(params) < 1 || params[0] == nil {
		return int64(0)
	}
	if self, ok := params[0].(*object.Object); !ok || object.IsNull(self) {
		return int64(0)
	}
	return int64(670035812)
}

func systemInstantSourceToString(params []any) any {
	if len(params) < 1 || params[0] == nil {
		return object.StringObjectFromGoString("null")
	}
	if self, ok := params[0].(*object.Object); !ok || object.IsNull(self) {
		return object.StringObjectFromGoString("null")
	}
	return object.StringObjectFromGoString("SystemInstantSource")
}

// ---------- java/time/Clock$SourceClock constructor ----------

func sourceClockInit(params []any) any {
	ensureInstantSourceInited()
	if len(params) < 1 || params[0] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SourceClock.<init>: self is null")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SourceClock.<init>: self is null")
	}
	if len(params) < 2 || params[1] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "baseSource")
	}
	baseSource, ok := params[1].(*object.Object)
	if !ok || object.IsNull(baseSource) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "baseSource")
	}
	if len(params) < 3 || params[2] == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "zone")
	}
	zoneObj, ok := params[2].(*object.Object)
	if !ok || object.IsNull(zoneObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "zone")
	}
	self.FieldTable["baseSource"] = object.Field{Ftype: types.Ref, Fvalue: baseSource}
	self.FieldTable["zone"] = object.Field{Ftype: types.Ref, Fvalue: zoneObj}
	self.FieldTable["clockType"] = object.Field{Ftype: types.Int, Fvalue: int64(clockTypeSource)}
	return nil
}
