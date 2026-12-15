/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaUtil

import (
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
)

const (
	classNameMatchResult = "java/util/regex/MatchResult"
	fieldMatchResultData = "matchResultData"
)

// regexMatchResultSnapshot is an immutable snapshot returned by Matcher.toMatchResult().
type regexMatchResultSnapshot struct {
	text        []rune
	first       int
	last        int
	groups      []int
	groupCount  int
	namedGroups map[string]int
}

func makeMatchResultObject(m *regexMatcherState) *object.Object {
	groupsCopy := make([]int, len(m.groups))
	copy(groupsCopy, m.groups)
	namedCopy := make(map[string]int, len(m.pattern.namedGroups))
	for k, v := range m.pattern.namedGroups {
		namedCopy[k] = v
	}
	textCopy := make([]rune, len(m.text))
	copy(textCopy, m.text)

	snap := &regexMatchResultSnapshot{
		text:        textCopy,
		first:       m.first,
		last:        m.last,
		groups:      groupsCopy,
		groupCount:  m.pattern.capturingGroups,
		namedGroups: namedCopy,
	}

	clsName := classNameMatchResult
	obj := object.MakeEmptyObjectWithClassName(&clsName)
	obj.FieldTable[fieldMatchResultData] = object.Field{
		Ftype:  types.Ref,
		Fvalue: snap,
	}
	return obj
}

func Load_Util_Regex_MatchResult() {

	ghelpers.MethodSignatures["java/util/regex/MatchResult.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/util/regex/MatchResult.start()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matchResultStart,
		}

	ghelpers.MethodSignatures["java/util/regex/MatchResult.start(I)I"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  matchResultStartGroup,
		}

	ghelpers.MethodSignatures["java/util/regex/MatchResult.start(Ljava/lang/String;)I"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  matchResultStartName,
		}

	ghelpers.MethodSignatures["java/util/regex/MatchResult.end()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matchResultEnd,
		}

	ghelpers.MethodSignatures["java/util/regex/MatchResult.end(I)I"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  matchResultEndGroup,
		}

	ghelpers.MethodSignatures["java/util/regex/MatchResult.end(Ljava/lang/String;)I"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  matchResultEndName,
		}

	ghelpers.MethodSignatures["java/util/regex/MatchResult.group()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matchResultGroup,
		}

	ghelpers.MethodSignatures["java/util/regex/MatchResult.group(I)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  matchResultGroupIndex,
		}

	ghelpers.MethodSignatures["java/util/regex/MatchResult.group(Ljava/lang/String;)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  matchResultGroupName,
		}

	ghelpers.MethodSignatures["java/util/regex/MatchResult.groupCount()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matchResultGroupCount,
		}

	ghelpers.MethodSignatures["java/util/regex/MatchResult.namedGroups()Ljava/util/Map;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matchResultNamedGroups,
		}

	ghelpers.MethodSignatures["java/util/regex/MatchResult.hasMatch()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  matchResultHasMatch,
		}
}

// extractMatchResultView returns unified match data from either a MatchResult snapshot or a Matcher object.
func extractMatchResultView(param any) (text []rune, first int, last int, groups []int, groupCount int, namedGroups map[string]int, errBlk *ghelpers.GErrBlk) {
	obj, ok := param.(*object.Object)
	if !ok || object.IsNull(obj) {
		return nil, -1, 0, nil, 0, nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "MatchResult: receiver is null")
	}
	if fld, ok := obj.FieldTable[fieldMatchResultData]; ok {
		if snap, ok := fld.Fvalue.(*regexMatchResultSnapshot); ok && snap != nil {
			return snap.text, snap.first, snap.last, snap.groups, snap.groupCount, snap.namedGroups, nil
		}
	}
	if fld, ok := obj.FieldTable[fieldMatcherState]; ok {
		if ms, ok := fld.Fvalue.(*regexMatcherState); ok && ms != nil {
			return ms.text, ms.first, ms.last, ms.groups, ms.pattern.capturingGroups, ms.pattern.namedGroups, nil
		}
	}
	return nil, -1, 0, nil, 0, nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "MatchResult: invalid receiver object")
}

func makeNamedGroupsHashMap(namedGroups map[string]int) *object.Object {
	cls := classNameHashMap
	obj := object.MakeEmptyObjectWithClassName(&cls)
	hm := make(types.DefHashMap, len(namedGroups))
	for name, idx := range namedGroups {
		hm[name] = object.MakePrimitiveObject("java/lang/Integer", types.Int, int64(idx))
	}
	obj.FieldTable[fieldNameMap] = object.Field{
		Ftype:  types.Ref,
		Fvalue: hm,
	}
	return obj
}

func matchResultStart(params []any) any {
	text, first, _, _, _, _, errBlk := extractMatchResultView(params[0])
	if errBlk != nil {
		return errBlk
	}
	if first < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "No match available")
	}
	return int64(runeIndexToUTF16Index(text, first))
}

func matchResultStartGroup(params []any) any {
	text, first, _, groups, groupCount, _, errBlk := extractMatchResultView(params[0])
	if errBlk != nil {
		return errBlk
	}
	if first < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "No match available")
	}
	g := int(params[1].(int64))
	if g < 0 || g > groupCount {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, fmt.Sprintf("No group %d", g))
	}
	return int64(runeIndexToUTF16Index(text, groups[g*2]))
}

func matchResultStartName(params []any) any {
	text, first, _, groups, _, namedGroups, errBlk := extractMatchResultView(params[0])
	if errBlk != nil {
		return errBlk
	}
	if first < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "No match available")
	}
	nameObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(nameObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Null group name")
	}
	name := object.GoStringFromStringObject(nameObj)
	g, exists := namedGroups[name]
	if !exists {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("No group with name <%s>", name))
	}
	return int64(runeIndexToUTF16Index(text, groups[g*2]))
}

func matchResultEnd(params []any) any {
	text, first, last, _, _, _, errBlk := extractMatchResultView(params[0])
	if errBlk != nil {
		return errBlk
	}
	if first < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "No match available")
	}
	return int64(runeIndexToUTF16Index(text, last))
}

func matchResultEndGroup(params []any) any {
	text, first, _, groups, groupCount, _, errBlk := extractMatchResultView(params[0])
	if errBlk != nil {
		return errBlk
	}
	if first < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "No match available")
	}
	g := int(params[1].(int64))
	if g < 0 || g > groupCount {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, fmt.Sprintf("No group %d", g))
	}
	return int64(runeIndexToUTF16Index(text, groups[g*2+1]))
}

func matchResultEndName(params []any) any {
	text, first, _, groups, _, namedGroups, errBlk := extractMatchResultView(params[0])
	if errBlk != nil {
		return errBlk
	}
	if first < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "No match available")
	}
	nameObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(nameObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Null group name")
	}
	name := object.GoStringFromStringObject(nameObj)
	g, exists := namedGroups[name]
	if !exists {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("No group with name <%s>", name))
	}
	return int64(runeIndexToUTF16Index(text, groups[g*2+1]))
}

func matchResultGroup(params []any) any {
	text, first, last, _, _, _, errBlk := extractMatchResultView(params[0])
	if errBlk != nil {
		return errBlk
	}
	if first < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "No match found")
	}
	return object.StringObjectFromGoString(string(text[first:last]))
}

func matchResultGroupIndex(params []any) any {
	text, first, _, groups, groupCount, _, errBlk := extractMatchResultView(params[0])
	if errBlk != nil {
		return errBlk
	}
	if first < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "No match found")
	}
	g := int(params[1].(int64))
	if g < 0 || g > groupCount {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, fmt.Sprintf("No group %d", g))
	}
	s := groups[g*2]
	e := groups[g*2+1]
	if s < 0 || e < 0 {
		return object.Null
	}
	return object.StringObjectFromGoString(string(text[s:e]))
}

func matchResultGroupName(params []any) any {
	text, first, _, groups, _, namedGroups, errBlk := extractMatchResultView(params[0])
	if errBlk != nil {
		return errBlk
	}
	if first < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "No match found")
	}
	nameObj, ok := params[1].(*object.Object)
	if !ok || object.IsNull(nameObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Null group name")
	}
	name := object.GoStringFromStringObject(nameObj)
	g, exists := namedGroups[name]
	if !exists {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("No group with name <%s>", name))
	}
	s := groups[g*2]
	e := groups[g*2+1]
	if s < 0 || e < 0 {
		return object.Null
	}
	return object.StringObjectFromGoString(string(text[s:e]))
}

func matchResultGroupCount(params []any) any {
	_, _, _, _, groupCount, _, errBlk := extractMatchResultView(params[0])
	if errBlk != nil {
		return errBlk
	}
	return int64(groupCount)
}

func matchResultNamedGroups(params []any) any {
	_, _, _, _, _, namedGroups, errBlk := extractMatchResultView(params[0])
	if errBlk != nil {
		return errBlk
	}
	return makeNamedGroupsHashMap(namedGroups)
}

func matchResultHasMatch(params []any) any {
	_, first, _, _, _, _, errBlk := extractMatchResultView(params[0])
	if errBlk != nil {
		return errBlk
	}
	if first >= 0 {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}
