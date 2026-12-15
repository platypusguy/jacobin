/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaUtil

import (
	"container/list"
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/javaLang"
	"jacobin/src/object"
	"jacobin/src/types"
	"strconv"
	"strings"
)

const (
	classNamePatternSyntaxException = "java/util/regex/PatternSyntaxException"
	fieldPatternSyntaxInit          = "$pseInit"
)

func Load_Util_Regex_PatternSyntaxException() {

	ghelpers.MethodSignatures["java/util/regex/PatternSyntaxException.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/util/regex/PatternSyntaxException.<init>(Ljava/lang/String;Ljava/lang/String;I)V"] =
		ghelpers.GMeth{
			ParamSlots:   3,
			GFunction:    patternSyntaxExceptionInit,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/util/regex/PatternSyntaxException.getDescription()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  patternSyntaxExceptionGetDescription,
		}

	ghelpers.MethodSignatures["java/util/regex/PatternSyntaxException.getIndex()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  patternSyntaxExceptionGetIndex,
		}

	ghelpers.MethodSignatures["java/util/regex/PatternSyntaxException.getPattern()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  patternSyntaxExceptionGetPattern,
		}

	ghelpers.MethodSignatures["java/util/regex/PatternSyntaxException.getMessage()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  patternSyntaxExceptionGetMessage,
		}
}

// PatternSyntaxException(String desc, String regex, int index)
func patternSyntaxExceptionInit(params []any) any {
	var frameStack *list.List
	var thisObj, descObj, regexObj *object.Object
	var index int64

	switch len(params) {
	case 5:
		frameStack, _ = params[0].(*list.List)
		thisObj, _ = params[1].(*object.Object)
		descObj, _ = params[2].(*object.Object)
		regexObj, _ = params[3].(*object.Object)
		index, _ = params[4].(int64)
	case 4:
		thisObj, _ = params[0].(*object.Object)
		descObj, _ = params[1].(*object.Object)
		regexObj, _ = params[2].(*object.Object)
		index, _ = params[3].(int64)
	default:
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException,
			fmt.Sprintf("patternSyntaxExceptionInit: expected 4 or 5 params, got %d", len(params)))
	}

	if thisObj == nil || object.IsNull(thisObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "patternSyntaxExceptionInit: this is null")
	}

	if descObj == nil {
		descObj = object.Null
	}
	if regexObj == nil {
		regexObj = object.Null
	}

	thisObj.FieldTable["desc"] = object.Field{Ftype: types.StringClassName, Fvalue: descObj}
	thisObj.FieldTable["pattern"] = object.Field{Ftype: types.StringClassName, Fvalue: regexObj}
	thisObj.FieldTable["index"] = object.Field{Ftype: types.Int, Fvalue: index}
	thisObj.FieldTable[fieldPatternSyntaxInit] = object.Field{Ftype: types.Bool, Fvalue: true}

	msg := buildPatternSyntaxExceptionMessage(descObj, regexObj, index)
	thisObj.FieldTable["detailMessage"] = object.Field{
		Ftype:  types.StringClassName,
		Fvalue: object.StringObjectFromGoString(msg),
	}
	thisObj.FieldTable["cause"] = object.Field{Ftype: types.ClassNameThrowable, Fvalue: object.Null}

	if frameStack != nil {
		_ = javaLang.FillInStackTrace([]any{frameStack, thisObj})
	}
	return nil
}

func buildPatternSyntaxExceptionMessage(descObj, patternObj *object.Object, index int64) string {
	desc := ""
	if descObj != nil && !object.IsNull(descObj) {
		desc = object.GoStringFromStringObject(descObj)
	}
	pattern := ""
	if patternObj != nil && !object.IsNull(patternObj) {
		pattern = object.GoStringFromStringObject(patternObj)
	}
	return formatPatternSyntaxMessage(desc, pattern, int(index))
}

// ensurePatternSyntaxFields hydrates desc/pattern/index from detailMessage when
// PatternSyntaxException was instantiated by VM exception throwing (GErrBlk)
// rather than via PatternSyntaxException.<init>(String, String, int).
func ensurePatternSyntaxFields(thisObj *object.Object) {
	if _, ok := thisObj.FieldTable[fieldPatternSyntaxInit]; ok {
		return
	}
	dmFld, ok := thisObj.FieldTable["detailMessage"]
	if !ok {
		return
	}
	dmObj, ok := dmFld.Fvalue.(*object.Object)
	if !ok || dmObj == nil || object.IsNull(dmObj) || !object.IsStringObject(dmObj) {
		return
	}
	msg := object.GoStringFromStringObject(dmObj)
	lines := strings.Split(msg, "\n")
	firstLine := lines[0]

	desc := firstLine
	idx := int64(-1)
	if pos := strings.LastIndex(firstLine, " near index "); pos >= 0 {
		if parsed, err := strconv.Atoi(strings.TrimSpace(firstLine[pos+len(" near index "):])); err == nil {
			desc = firstLine[:pos]
			idx = int64(parsed)
		}
	}

	var patternObj *object.Object = object.Null
	if len(lines) >= 2 {
		patternObj = object.StringObjectFromGoString(lines[1])
	}

	thisObj.FieldTable["desc"] = object.Field{Ftype: types.StringClassName, Fvalue: object.StringObjectFromGoString(desc)}
	thisObj.FieldTable["pattern"] = object.Field{Ftype: types.StringClassName, Fvalue: patternObj}
	thisObj.FieldTable["index"] = object.Field{Ftype: types.Int, Fvalue: idx}
	thisObj.FieldTable[fieldPatternSyntaxInit] = object.Field{Ftype: types.Bool, Fvalue: true}
}

func patternSyntaxExceptionGetDescription(params []any) any {
	thisObj, ok := params[0].(*object.Object)
	if !ok || object.IsNull(thisObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "getDescription: this is null")
	}
	ensurePatternSyntaxFields(thisObj)
	fld, ok := thisObj.FieldTable["desc"]
	if !ok || fld.Fvalue == nil {
		return object.Null
	}
	return fld.Fvalue
}

func patternSyntaxExceptionGetIndex(params []any) any {
	thisObj, ok := params[0].(*object.Object)
	if !ok || object.IsNull(thisObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "getIndex: this is null")
	}
	ensurePatternSyntaxFields(thisObj)
	fld, ok := thisObj.FieldTable["index"]
	if !ok {
		return int64(-1)
	}
	idx, ok := fld.Fvalue.(int64)
	if !ok {
		return int64(-1)
	}
	return idx
}

func patternSyntaxExceptionGetPattern(params []any) any {
	thisObj, ok := params[0].(*object.Object)
	if !ok || object.IsNull(thisObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "getPattern: this is null")
	}
	ensurePatternSyntaxFields(thisObj)
	fld, ok := thisObj.FieldTable["pattern"]
	if !ok || fld.Fvalue == nil {
		return object.Null
	}
	return fld.Fvalue
}

func patternSyntaxExceptionGetMessage(params []any) any {
	thisObj, ok := params[0].(*object.Object)
	if !ok || object.IsNull(thisObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "getMessage: this is null")
	}
	ensurePatternSyntaxFields(thisObj)
	descObj, _ := thisObj.FieldTable["desc"].Fvalue.(*object.Object)
	patternObj, _ := thisObj.FieldTable["pattern"].Fvalue.(*object.Object)
	index, _ := thisObj.FieldTable["index"].Fvalue.(int64)
	msg := buildPatternSyntaxExceptionMessage(descObj, patternObj, index)
	return object.StringObjectFromGoString(msg)
}
