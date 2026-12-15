/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaUtil

import (
	"container/list"
	"fmt"
	"jacobin/src/classloader"
	"jacobin/src/excNames"
	"jacobin/src/frames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/stringPool"
	"jacobin/src/types"
	"strings"
)

const (
	classNameMatcher    = "java/util/regex/Matcher"
	classNameStream     = "java/util/stream/Stream"
	fieldMatcherState   = "matcherState"
	fieldMatcherPatObj  = "parentPattern"
	fieldStreamElements = "streamElements"
)

func makeMatcherObject(patObj *object.Object, pat *compiledRegexPattern, input string) *object.Object {
	cls := classNameMatcher
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable[fieldMatcherState] = object.Field{
		Ftype:  types.Ref,
		Fvalue: newRegexMatcherState(pat, input),
	}
	obj.FieldTable[fieldMatcherPatObj] = object.Field{
		Ftype:  types.Ref,
		Fvalue: patObj,
	}
	return obj
}

func Load_Util_Regex_Matcher() {

	ghelpers.MethodSignatures["java/util/regex/Matcher.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.pattern()Ljava/util/regex/Pattern;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matcherPattern,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.toMatchResult()Ljava/util/regex/MatchResult;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matcherToMatchResult,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.usePattern(Ljava/util/regex/Pattern;)Ljava/util/regex/Matcher;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  matcherUsePattern,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.reset()Ljava/util/regex/Matcher;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matcherReset,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.reset(Ljava/lang/CharSequence;)Ljava/util/regex/Matcher;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  matcherResetCharSequence,
		}

	// MatchResult interface methods on Matcher
	ghelpers.MethodSignatures["java/util/regex/Matcher.start()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matchResultStart,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.start(I)I"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  matchResultStartGroup,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.start(Ljava/lang/String;)I"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  matchResultStartName,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.end()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matchResultEnd,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.end(I)I"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  matchResultEndGroup,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.end(Ljava/lang/String;)I"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  matchResultEndName,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.group()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matchResultGroup,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.group(I)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  matchResultGroupIndex,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.group(Ljava/lang/String;)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  matchResultGroupName,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.groupCount()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matchResultGroupCount,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.namedGroups()Ljava/util/Map;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matchResultNamedGroups,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.hasMatch()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matchResultHasMatch,
		}

	// Matching operations
	ghelpers.MethodSignatures["java/util/regex/Matcher.matches()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matcherMatches,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.find()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matcherFind,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.find(I)Z"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  matcherFindStart,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.lookingAt()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matcherLookingAt,
		}

	// Replacement operations
	ghelpers.MethodSignatures["java/util/regex/Matcher.quoteReplacement(Ljava/lang/String;)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  matcherQuoteReplacement,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.appendReplacement(Ljava/lang/StringBuffer;Ljava/lang/String;)Ljava/util/regex/Matcher;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  matcherAppendReplacement,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.appendReplacement(Ljava/lang/StringBuilder;Ljava/lang/String;)Ljava/util/regex/Matcher;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  matcherAppendReplacement,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.appendTail(Ljava/lang/StringBuffer;)Ljava/lang/StringBuffer;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  matcherAppendTail,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.appendTail(Ljava/lang/StringBuilder;)Ljava/lang/StringBuilder;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  matcherAppendTail,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.replaceAll(Ljava/lang/String;)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  matcherReplaceAll,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.replaceFirst(Ljava/lang/String;)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  matcherReplaceFirst,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.replaceAll(Ljava/util/function/Function;)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    matcherReplaceAllFunction,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.replaceFirst(Ljava/util/function/Function;)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    matcherReplaceFirstFunction,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.results()Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matcherResults,
		}

	ghelpers.MethodSignatures["java/util/stream/Stream.count()J"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  streamCount,
		}

	ghelpers.MethodSignatures["java/util/stream/Stream.toArray()[Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  streamToArray,
		}

	// Region & bounds operations
	ghelpers.MethodSignatures["java/util/regex/Matcher.region(II)Ljava/util/regex/Matcher;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  matcherRegion,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.regionStart()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matcherRegionStart,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.regionEnd()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matcherRegionEnd,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.hasTransparentBounds()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matcherHasTransparentBounds,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.useTransparentBounds(Z)Ljava/util/regex/Matcher;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  matcherUseTransparentBounds,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.hasAnchoringBounds()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matcherHasAnchoringBounds,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.useAnchoringBounds(Z)Ljava/util/regex/Matcher;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  matcherUseAnchoringBounds,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matcherToString,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.hitEnd()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matcherHitEnd,
		}

	ghelpers.MethodSignatures["java/util/regex/Matcher.requireEnd()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matcherRequireEnd,
		}
}

func getMatcherState(param any) (*object.Object, *regexMatcherState, *ghelpers.GErrBlk) {
	obj, ok := param.(*object.Object)
	if !ok || object.IsNull(obj) {
		return nil, nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "Matcher receiver is null")
	}
	fld, ok := obj.FieldTable[fieldMatcherState]
	if !ok {
		return nil, nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Matcher object not initialized")
	}
	ms, ok := fld.Fvalue.(*regexMatcherState)
	if !ok || ms == nil {
		return nil, nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Matcher missing internal state")
	}
	return obj, ms, nil
}

func matcherPattern(params []any) any {
	obj, _, errBlk := getMatcherState(params[0])
	if errBlk != nil {
		return errBlk
	}
	fld, ok := obj.FieldTable[fieldMatcherPatObj]
	if !ok || fld.Fvalue == nil {
		return object.Null
	}
	return fld.Fvalue
}

func matcherToMatchResult(params []any) any {
	_, ms, errBlk := getMatcherState(params[0])
	if errBlk != nil {
		return errBlk
	}
	return makeMatchResultObject(ms)
}

func matcherUsePattern(params []any) any {
	obj, ms, errBlk := getMatcherState(params[0])
	if errBlk != nil {
		return errBlk
	}
	newPatObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(newPatObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Pattern cannot be null")
	}
	newPat, errBlk := getCompiledPattern(newPatObj)
	if errBlk != nil {
		return errBlk
	}
	ms.usePattern(newPat)
	obj.FieldTable[fieldMatcherPatObj] = object.Field{
		Ftype:  types.Ref,
		Fvalue: newPatObj,
	}
	return obj
}

func matcherReset(params []any) any {
	obj, ms, errBlk := getMatcherState(params[0])
	if errBlk != nil {
		return errBlk
	}
	ms.resetState()
	return obj
}

func matcherResetCharSequence(params []any) any {
	obj, ms, errBlk := getMatcherState(params[0])
	if errBlk != nil {
		return errBlk
	}
	input, errBlk := extractCharSequenceString(params[1])
	if errBlk != nil {
		return errBlk
	}
	ms.resetInput(input)
	return obj
}

func matcherMatches(params []any) any {
	_, ms, errBlk := getMatcherState(params[0])
	if errBlk != nil {
		return errBlk
	}
	if ms.matches() {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func matcherFind(params []any) any {
	_, ms, errBlk := getMatcherState(params[0])
	if errBlk != nil {
		return errBlk
	}
	if ms.find() {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func matcherFindStart(params []any) any {
	_, ms, errBlk := getMatcherState(params[0])
	if errBlk != nil {
		return errBlk
	}
	start := int(params[1].(int64))
	if start < 0 || start > runeIndexToUTF16Index(ms.text, len(ms.text)) {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, "Illegal start index")
	}
	start = utf16IndexToRuneIndex(ms.text, start, true)
	if ms.findFrom(start) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func matcherLookingAt(params []any) any {
	_, ms, errBlk := getMatcherState(params[0])
	if errBlk != nil {
		return errBlk
	}
	if ms.lookingAt() {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func matcherQuoteReplacement(params []any) any {
	strObj, ok := params[0].(*object.Object)
	if !ok || object.IsNull(strObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Matcher.quoteReplacement: argument is null")
	}
	s := object.GoStringFromStringObject(strObj)
	if !strings.ContainsAny(s, `\$`) {
		return strObj
	}
	var sb strings.Builder
	for _, r := range s {
		if r == '\\' || r == '$' {
			sb.WriteByte('\\')
		}
		sb.WriteRune(r)
	}
	return object.StringObjectFromGoString(sb.String())
}

// expandReplacement expands Java replacement string escapes (\x, $g, ${name}).
func expandReplacement(ms *regexMatcherState, replacement string) (string, *ghelpers.GErrBlk) {
	runes := []rune(replacement)
	var sb strings.Builder
	cursor := 0
	for cursor < len(runes) {
		nextChar := runes[cursor]
		if nextChar == '\\' {
			cursor++
			if cursor == len(runes) {
				return "", ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "character to be escaped is missing")
			}
			sb.WriteRune(runes[cursor])
			cursor++
		} else if nextChar == '$' {
			cursor++
			if cursor == len(runes) {
				return "", ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Illegal group reference: group index is missing")
			}
			nextChar = runes[cursor]
			var refNum int
			if nextChar == '{' {
				cursor++
				var gsb strings.Builder
				for cursor < len(runes) && runes[cursor] != '}' {
					ch := runes[cursor]
					if !isASCIILetter(ch) && !isASCIIDigit(ch) {
						return "", ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "named capturing group is missing trailing '}'")
					}
					gsb.WriteRune(ch)
					cursor++
				}
				if gsb.Len() == 0 {
					return "", ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "named capturing group has 0 length name")
				}
				if cursor >= len(runes) || runes[cursor] != '}' {
					return "", ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "named capturing group is missing trailing '}'")
				}
				gname := gsb.String()
				if !isASCIILetter(rune(gname[0])) {
					return "", ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Capturing group name {"+gname+"} starts with non-letter")
				}
				idx, exists := ms.pattern.namedGroups[gname]
				if !exists {
					return "", ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "No group with name {"+gname+"}")
				}
				refNum = idx
				cursor++ // consume '}'
			} else {
				if !isASCIIDigit(nextChar) {
					return "", ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Illegal group reference")
				}
				refNum = int(nextChar - '0')
				if refNum > ms.pattern.capturingGroups {
					return "", ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, fmt.Sprintf("No group %d", refNum))
				}
				cursor++
				for cursor < len(runes) && isASCIIDigit(runes[cursor]) {
					nextRef := refNum*10 + int(runes[cursor]-'0')
					if nextRef > ms.pattern.capturingGroups {
						break
					}
					refNum = nextRef
					cursor++
				}
			}
			gs := ms.groups[refNum*2]
			ge := ms.groups[refNum*2+1]
			if gs >= 0 && ge >= 0 {
				sb.WriteString(string(ms.text[gs:ge]))
			}
		} else {
			sb.WriteRune(nextChar)
			cursor++
		}
	}
	return sb.String(), nil
}

func appendStringToJavaBuilder(sbObj *object.Object, s string) *ghelpers.GErrBlk {
	if sbObj == nil || object.IsNull(sbObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "StringBuilder/StringBuffer is null")
	}
	var cur []types.JavaByte
	if valFld, ok := sbObj.FieldTable["value"]; ok {
		if jb, ok := valFld.Fvalue.([]types.JavaByte); ok {
			cur = jb
		}
	}
	if cntFld, ok := sbObj.FieldTable["count"]; ok {
		if cnt, ok := cntFld.Fvalue.(int64); ok && cnt >= 0 && int(cnt) < len(cur) {
			cur = cur[:cnt]
		}
	}
	addBytes := object.JavaByteArrayFromGoString(s)
	cur = append(cur, addBytes...)
	newCount := int64(len(cur))
	sbObj.FieldTable["value"] = object.Field{Ftype: types.JavaByteArray, Fvalue: cur}
	sbObj.FieldTable["count"] = object.Field{Ftype: types.Int, Fvalue: newCount}
	if capFld, ok := sbObj.FieldTable["capacity"]; ok {
		if capVal, ok := capFld.Fvalue.(int64); ok && newCount > capVal {
			sbObj.FieldTable["capacity"] = object.Field{Ftype: types.Int, Fvalue: newCount + 16}
		}
	} else {
		sbObj.FieldTable["capacity"] = object.Field{Ftype: types.Int, Fvalue: newCount + 16}
	}
	return nil
}

func matcherAppendReplacement(params []any) any {
	obj, ms, errBlk := getMatcherState(params[0])
	if errBlk != nil {
		return errBlk
	}
	if ms.first < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "No match available")
	}
	sbObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(sbObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Matcher.appendReplacement: buffer is null")
	}
	replObj, ok := params[2].(*object.Object)
	if !ok || object.IsNull(replObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Matcher.appendReplacement: replacement is null")
	}
	replStr := object.GoStringFromStringObject(replObj)
	expanded, errBlk := expandReplacement(ms, replStr)
	if errBlk != nil {
		return errBlk
	}
	prefix := string(ms.text[ms.lastAppendPosition:ms.first])
	if errBlk := appendStringToJavaBuilder(sbObj, prefix+expanded); errBlk != nil {
		return errBlk
	}
	ms.lastAppendPosition = ms.last
	return obj
}

func matcherAppendTail(params []any) any {
	_, ms, errBlk := getMatcherState(params[0])
	if errBlk != nil {
		return errBlk
	}
	sbObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(sbObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Matcher.appendTail: buffer is null")
	}
	tail := string(ms.text[ms.lastAppendPosition:])
	if errBlk := appendStringToJavaBuilder(sbObj, tail); errBlk != nil {
		return errBlk
	}
	return sbObj
}

func matcherReplaceAll(params []any) any {
	_, ms, errBlk := getMatcherState(params[0])
	if errBlk != nil {
		return errBlk
	}
	replObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(replObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Matcher.replaceAll: replacement is null")
	}
	replStr := object.GoStringFromStringObject(replObj)
	ms.resetState()
	if !ms.find() {
		return object.StringObjectFromGoString(ms.textStr)
	}
	var sb strings.Builder
	for {
		expanded, errBlk := expandReplacement(ms, replStr)
		if errBlk != nil {
			return errBlk
		}
		sb.WriteString(string(ms.text[ms.lastAppendPosition:ms.first]))
		sb.WriteString(expanded)
		ms.lastAppendPosition = ms.last
		if !ms.find() {
			break
		}
	}
	sb.WriteString(string(ms.text[ms.lastAppendPosition:]))
	return object.StringObjectFromGoString(sb.String())
}

func matcherReplaceFirst(params []any) any {
	_, ms, errBlk := getMatcherState(params[0])
	if errBlk != nil {
		return errBlk
	}
	replObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(replObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Matcher.replaceFirst: replacement is null")
	}
	replStr := object.GoStringFromStringObject(replObj)
	ms.resetState()
	if !ms.find() {
		return object.StringObjectFromGoString(ms.textStr)
	}
	expanded, errBlk := expandReplacement(ms, replStr)
	if errBlk != nil {
		return errBlk
	}
	var sb strings.Builder
	sb.WriteString(string(ms.text[ms.lastAppendPosition:ms.first]))
	sb.WriteString(expanded)
	sb.WriteString(string(ms.text[ms.last:]))
	return object.StringObjectFromGoString(sb.String())
}

// matcherInvokeReplacer dynamically dispatches Function.apply(MatchResult) -> String
// on a user-supplied Java class or G-function.
func matcherInvokeReplacer(fs *list.List, fnObj *object.Object, matcherObj *object.Object) (any, bool, *ghelpers.GErrBlk) {
	objClassName := object.GoStringFromStringPoolIndex(fnObj.KlassName)
	descriptors := []string{
		"(Ljava/lang/Object;)Ljava/lang/Object;",
		"(Ljava/util/regex/MatchResult;)Ljava/lang/String;",
	}

	currClass := objClassName
	for currClass != "" {
		for _, desc := range descriptors {
			specificFQN := currClass + ".apply" + desc

			if gm, ok := ghelpers.MethodSignatures[specificFQN]; ok {
				callParams := []any{fnObj, matcherObj}
				if gm.NeedsContext {
					callParams = append([]any{fs}, callParams...)
				}
				res := gm.GFunction(callParams)
				if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
					return nil, false, errBlk
				}
				return res, false, nil
			}

			mtEntry := classloader.GetMtableEntry(specificFQN)
			if mtEntry.Meth == nil {
				mtEntry, _ = classloader.FetchMethodAndCP(currClass, "apply", desc)
			}
			if mtEntry.Meth == nil {
				continue
			}

			if mtEntry.MType == 'G' {
				gm := mtEntry.Meth.(ghelpers.GMeth)
				callParams := []any{fnObj, matcherObj}
				if gm.NeedsContext {
					callParams = append([]any{fs}, callParams...)
				}
				res := gm.GFunction(callParams)
				if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
					return nil, false, errBlk
				}
				return res, false, nil
			}

			if mtEntry.MType == 'J' {
				global := globals.GetGlobalRef()
				if fs == nil || global == nil || global.FuncRunJavaFromG == nil || fs.Front() == nil {
					return nil, false, ghelpers.GetGErrBlk(excNames.IllegalStateException,
						"Matcher replacer callback requires active JVM frame stack")
				}
				callerFrame, ok := fs.Front().Value.(*frames.Frame)
				if !ok || callerFrame == nil {
					return nil, false, ghelpers.GetGErrBlk(excNames.IllegalStateException,
						"Matcher replacer callback: invalid caller frame")
				}
				callerTOS := callerFrame.TOS
				callerPC := callerFrame.PC

				global.FuncRunJavaFromG(fs, currClass, "apply", desc, fnObj, matcherObj)

				front := fs.Front()
				if front == nil {
					return nil, true, nil
				}
				fr, ok := front.Value.(*frames.Frame)
				if !ok || fr == nil || fr != callerFrame || fr.PC != callerPC {
					return nil, true, nil
				}
				if fr.TOS <= callerTOS || fr.TOS < 0 || fr.TOS >= len(fr.OpStack) {
					return object.Null, false, nil
				}
				op := fr.OpStack[fr.TOS]
				fr.TOS--
				if op.Cat != frames.OpRef {
					return nil, false, ghelpers.GetGErrBlk(excNames.ClassCastException,
						"Matcher replacer Function.apply did not return a reference")
				}
				if op.Ref == nil {
					return object.Null, false, nil
				}
				return op.Ref, false, nil
			}
		}

		klass := classloader.MethAreaFetch(currClass)
		if klass == nil || klass.Data == nil || klass.Data.SuperclassIndex == types.InvalidStringIndex || klass.Data.SuperclassIndex == 0 {
			break
		}
		nextPtr := stringPool.GetStringPointer(uint32(klass.Data.SuperclassIndex))
		if nextPtr == nil || *nextPtr == "" || *nextPtr == currClass {
			break
		}
		currClass = *nextPtr
	}

	return nil, false, ghelpers.GetGErrBlk(excNames.NoSuchMethodError,
		fmt.Sprintf("%s.apply(Ljava/lang/Object;)Ljava/lang/Object;", objClassName))
}

func matcherReplaceAllFunction(params []any) any {
	fs, realParams := loggingExtractFsAndArgs(params)
	if len(realParams) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Matcher.replaceAll(Function): missing arguments")
	}
	obj, ms, errBlk := getMatcherState(realParams[0])
	if errBlk != nil {
		return errBlk
	}
	replacerObj, ok := realParams[1].(*object.Object)
	if !ok || replacerObj == nil || object.IsNull(replacerObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Matcher.replaceAll: replacer is null")
	}
	ms.resetState()
	if !ms.find() {
		return object.StringObjectFromGoString(ms.textStr)
	}
	var sb strings.Builder
	for {
		ec := ms.modCount
		res, unwound, callErr := matcherInvokeReplacer(fs, replacerObj, obj)
		if callErr != nil {
			return callErr
		}
		if unwound {
			return nil
		}
		if ms.modCount != ec {
			return ghelpers.GetGErrBlk(excNames.ConcurrentModificationException, "Matcher modified during replaceAll")
		}
		replObj, ok := res.(*object.Object)
		if !ok || replObj == nil || object.IsNull(replObj) {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "Matcher.replaceAll: replacement is null")
		}
		if !object.IsStringObject(replObj) {
			return ghelpers.GetGErrBlk(excNames.ClassCastException, "Matcher.replaceAll: replacer must return String")
		}
		replStr := object.GoStringFromStringObject(replObj)
		expanded, expErr := expandReplacement(ms, replStr)
		if expErr != nil {
			return expErr
		}
		sb.WriteString(string(ms.text[ms.lastAppendPosition:ms.first]))
		sb.WriteString(expanded)
		ms.lastAppendPosition = ms.last
		if !ms.find() {
			break
		}
	}
	sb.WriteString(string(ms.text[ms.lastAppendPosition:]))
	return object.StringObjectFromGoString(sb.String())
}

func matcherReplaceFirstFunction(params []any) any {
	fs, realParams := loggingExtractFsAndArgs(params)
	if len(realParams) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Matcher.replaceFirst(Function): missing arguments")
	}
	obj, ms, errBlk := getMatcherState(realParams[0])
	if errBlk != nil {
		return errBlk
	}
	replacerObj, ok := realParams[1].(*object.Object)
	if !ok || replacerObj == nil || object.IsNull(replacerObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Matcher.replaceFirst: replacer is null")
	}
	ms.resetState()
	if !ms.find() {
		return object.StringObjectFromGoString(ms.textStr)
	}
	ec := ms.modCount
	res, unwound, callErr := matcherInvokeReplacer(fs, replacerObj, obj)
	if callErr != nil {
		return callErr
	}
	if unwound {
		return nil
	}
	if ms.modCount != ec {
		return ghelpers.GetGErrBlk(excNames.ConcurrentModificationException, "Matcher modified during replaceFirst")
	}
	replObj, ok := res.(*object.Object)
	if !ok || replObj == nil || object.IsNull(replObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Matcher.replaceFirst: replacement is null")
	}
	if !object.IsStringObject(replObj) {
		return ghelpers.GetGErrBlk(excNames.ClassCastException, "Matcher.replaceFirst: replacer must return String")
	}
	replStr := object.GoStringFromStringObject(replObj)
	expanded, expErr := expandReplacement(ms, replStr)
	if expErr != nil {
		return expErr
	}
	var sb strings.Builder
	sb.WriteString(string(ms.text[ms.lastAppendPosition:ms.first]))
	sb.WriteString(expanded)
	ms.lastAppendPosition = ms.last
	sb.WriteString(string(ms.text[ms.lastAppendPosition:]))
	return object.StringObjectFromGoString(sb.String())
}

func matcherResults(params []any) any {
	_, ms, errBlk := getMatcherState(params[0])
	if errBlk != nil {
		return errBlk
	}
	var results []*object.Object
	for ms.find() {
		results = append(results, makeMatchResultObject(ms))
	}
	cls := classNameStream
	streamObj := object.MakeEmptyObjectWithClassName(&cls)
	streamObj.FieldTable[fieldStreamElements] = object.Field{
		Ftype:  types.Ref,
		Fvalue: results,
	}
	return streamObj
}

func streamCount(params []any) any {
	streamObj, ok := params[0].(*object.Object)
	if !ok || streamObj == nil || object.IsNull(streamObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.count: receiver is null")
	}
	fld, ok := streamObj.FieldTable[fieldStreamElements]
	if !ok || fld.Fvalue == nil {
		return int64(0)
	}
	elems, ok := fld.Fvalue.([]*object.Object)
	if !ok {
		return int64(0)
	}
	return int64(len(elems))
}

func streamToArray(params []any) any {
	streamObj, ok := params[0].(*object.Object)
	if !ok || streamObj == nil || object.IsNull(streamObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Stream.toArray: receiver is null")
	}
	var elems []*object.Object
	if fld, ok := streamObj.FieldTable[fieldStreamElements]; ok && fld.Fvalue != nil {
		elems, _ = fld.Fvalue.([]*object.Object)
	}
	arrObj := object.Make1DimRefArray("java/lang/Object", int64(len(elems)))
	arr := arrObj.FieldTable["value"].Fvalue.([]*object.Object)
	copy(arr, elems)
	return arrObj
}

func matcherRegion(params []any) any {
	obj, ms, errBlk := getMatcherState(params[0])
	if errBlk != nil {
		return errBlk
	}
	start := int(params[1].(int64))
	end := int(params[2].(int64))
	textLen := runeIndexToUTF16Index(ms.text, len(ms.text))
	if start < 0 || start > textLen {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, "start")
	}
	if end < 0 || end > textLen {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, "end")
	}
	if start > end {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, "start > end")
	}
	start = utf16IndexToRuneIndex(ms.text, start, true)
	end = utf16IndexToRuneIndex(ms.text, end, false)
	if start > end {
		end = start
	}
	ms.resetState()
	ms.from = start
	ms.to = end
	ms.lookbehindTo = end
	return obj
}

func matcherRegionStart(params []any) any {
	_, ms, errBlk := getMatcherState(params[0])
	if errBlk != nil {
		return errBlk
	}
	return int64(runeIndexToUTF16Index(ms.text, ms.from))
}

func matcherRegionEnd(params []any) any {
	_, ms, errBlk := getMatcherState(params[0])
	if errBlk != nil {
		return errBlk
	}
	return int64(runeIndexToUTF16Index(ms.text, ms.to))
}

func matcherHasTransparentBounds(params []any) any {
	_, ms, errBlk := getMatcherState(params[0])
	if errBlk != nil {
		return errBlk
	}
	if ms.transparentBounds {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func matcherUseTransparentBounds(params []any) any {
	obj, ms, errBlk := getMatcherState(params[0])
	if errBlk != nil {
		return errBlk
	}
	ms.transparentBounds = params[1].(int64) != 0
	return obj
}

func matcherHasAnchoringBounds(params []any) any {
	_, ms, errBlk := getMatcherState(params[0])
	if errBlk != nil {
		return errBlk
	}
	if ms.anchoringBounds {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func matcherUseAnchoringBounds(params []any) any {
	obj, ms, errBlk := getMatcherState(params[0])
	if errBlk != nil {
		return errBlk
	}
	ms.anchoringBounds = params[1].(int64) != 0
	return obj
}

func matcherToString(params []any) any {
	_, ms, errBlk := getMatcherState(params[0])
	if errBlk != nil {
		return errBlk
	}
	lastMatch := ""
	if ms.first >= 0 {
		lastMatch = string(ms.text[ms.first:ms.last])
	}
	s := fmt.Sprintf("java.util.regex.Matcher[pattern=%s region=%d,%d lastmatch=%s]",
		ms.pattern.pattern, runeIndexToUTF16Index(ms.text, ms.from), runeIndexToUTF16Index(ms.text, ms.to), lastMatch)
	return object.StringObjectFromGoString(s)
}

func matcherHitEnd(params []any) any {
	_, ms, errBlk := getMatcherState(params[0])
	if errBlk != nil {
		return errBlk
	}
	if ms.hitEnd {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func matcherRequireEnd(params []any) any {
	_, ms, errBlk := getMatcherState(params[0])
	if errBlk != nil {
		return errBlk
	}
	if ms.requireEnd {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}
