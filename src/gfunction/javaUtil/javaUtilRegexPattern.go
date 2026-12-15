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
	"jacobin/src/statics"
	"jacobin/src/types"
	"strings"
)

const (
	classNamePattern      = "java/util/regex/Pattern"
	fieldCompiledPattern  = "compiledPattern"
)

func Load_Util_Regex_Pattern() {

	ghelpers.MethodSignatures["java/util/regex/Pattern.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  patternClinit,
		}

	ghelpers.MethodSignatures["java/util/regex/Pattern.compile(Ljava/lang/String;)Ljava/util/regex/Pattern;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  patternCompile,
		}

	ghelpers.MethodSignatures["java/util/regex/Pattern.compile(Ljava/lang/String;I)Ljava/util/regex/Pattern;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  patternCompileFlags,
		}

	ghelpers.MethodSignatures["java/util/regex/Pattern.pattern()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  patternGetPattern,
		}

	ghelpers.MethodSignatures["java/util/regex/Pattern.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  patternGetPattern,
		}

	ghelpers.MethodSignatures["java/util/regex/Pattern.flags()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  patternFlags,
		}

	ghelpers.MethodSignatures["java/util/regex/Pattern.matcher(Ljava/lang/CharSequence;)Ljava/util/regex/Matcher;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  patternMatcher,
		}

	ghelpers.MethodSignatures["java/util/regex/Pattern.matches(Ljava/lang/String;Ljava/lang/CharSequence;)Z"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  patternMatches,
		}

	ghelpers.MethodSignatures["java/util/regex/Pattern.split(Ljava/lang/CharSequence;)[Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  patternSplit,
		}

	ghelpers.MethodSignatures["java/util/regex/Pattern.split(Ljava/lang/CharSequence;I)[Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  patternSplitLimit,
		}

	ghelpers.MethodSignatures["java/util/regex/Pattern.splitWithDelimiters(Ljava/lang/CharSequence;I)[Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  patternSplitWithDelimiters,
		}

	ghelpers.MethodSignatures["java/util/regex/Pattern.quote(Ljava/lang/String;)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  patternQuote,
		}

	ghelpers.MethodSignatures["java/util/regex/Pattern.namedGroups()Ljava/util/Map;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  patternNamedGroups,
		}

	ghelpers.MethodSignatures["java/util/regex/Pattern.asPredicate()Ljava/util/function/Predicate;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/util/regex/Pattern.asMatchPredicate()Ljava/util/function/Predicate;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/util/regex/Pattern.splitAsStream(Ljava/lang/CharSequence;)Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  ghelpers.TrapFunction,
		}
}

func patternClinit(_ []any) any {
	_ = statics.AddStatic("java/util/regex/Pattern.UNIX_LINES", statics.Static{Type: types.Int, Value: int64(RegexUnixLines)})
	_ = statics.AddStatic("java/util/regex/Pattern.CASE_INSENSITIVE", statics.Static{Type: types.Int, Value: int64(RegexCaseInsensitive)})
	_ = statics.AddStatic("java/util/regex/Pattern.COMMENTS", statics.Static{Type: types.Int, Value: int64(RegexComments)})
	_ = statics.AddStatic("java/util/regex/Pattern.MULTILINE", statics.Static{Type: types.Int, Value: int64(RegexMultiline)})
	_ = statics.AddStatic("java/util/regex/Pattern.LITERAL", statics.Static{Type: types.Int, Value: int64(RegexLiteral)})
	_ = statics.AddStatic("java/util/regex/Pattern.DOTALL", statics.Static{Type: types.Int, Value: int64(RegexDotAll)})
	_ = statics.AddStatic("java/util/regex/Pattern.UNICODE_CASE", statics.Static{Type: types.Int, Value: int64(RegexUnicodeCase)})
	_ = statics.AddStatic("java/util/regex/Pattern.CANON_EQ", statics.Static{Type: types.Int, Value: int64(RegexCanonEq)})
	_ = statics.AddStatic("java/util/regex/Pattern.UNICODE_CHARACTER_CLASS", statics.Static{Type: types.Int, Value: int64(RegexUnicodeCharacterClass)})
	return nil
}

func extractCharSequenceString(param any) (string, *ghelpers.GErrBlk) {
	obj, ok := param.(*object.Object)
	if !ok || object.IsNull(obj) {
		return "", ghelpers.GetGErrBlk(excNames.NullPointerException, "CharSequence argument is null")
	}
	if object.IsStringObject(obj) {
		return object.GoStringFromStringObject(obj), nil
	}
	clsName := object.GoStringFromStringPoolIndex(obj.KlassName)
	if clsName == "java/lang/StringBuilder" || clsName == "java/lang/StringBuffer" {
		valFld, hasVal := obj.FieldTable["value"]
		if hasVal {
			if jb, ok := valFld.Fvalue.([]types.JavaByte); ok {
				if cntFld, hasCnt := obj.FieldTable["count"]; hasCnt {
					if cnt, ok := cntFld.Fvalue.(int64); ok && cnt >= 0 && int(cnt) <= len(jb) {
						return object.GoStringFromJavaByteArray(jb[:cnt]), nil
					}
				}
				return object.GoStringFromJavaByteArray(jb), nil
			}
		}
	}
	return object.StringifyAnythingGo(obj), nil
}

func makePatternObject(compiled *compiledRegexPattern) *object.Object {
	cls := classNamePattern
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable[fieldCompiledPattern] = object.Field{
		Ftype:  types.Ref,
		Fvalue: compiled,
	}
	return obj
}

func getCompiledPattern(param any) (*compiledRegexPattern, *ghelpers.GErrBlk) {
	obj, ok := param.(*object.Object)
	if !ok || object.IsNull(obj) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "Pattern receiver is null")
	}
	fld, ok := obj.FieldTable[fieldCompiledPattern]
	if !ok {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Pattern object not initialized")
	}
	pat, ok := fld.Fvalue.(*compiledRegexPattern)
	if !ok || pat == nil {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Pattern object missing compiled pattern")
	}
	return pat, nil
}

func compilePatternHelper(regexObj any, flags int) (*object.Object, *ghelpers.GErrBlk) {
	strObj, ok := regexObj.(*object.Object)
	if !ok || object.IsNull(strObj) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "Pattern.compile: regex is null")
	}
	if flags & ^RegexAllFlags != 0 {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException,
			fmt.Sprintf("Unknown flag 0x%x", flags))
	}
	regexStr := object.GoStringFromStringObject(strObj)
	compiled, synErr := compileRegexPattern(regexStr, flags)
	if synErr != nil {
		return nil, ghelpers.GetGErrBlk(excNames.PatternSyntaxException, synErr.Error())
	}
	return makePatternObject(compiled), nil
}

func patternCompile(params []any) any {
	patObj, errBlk := compilePatternHelper(params[0], 0)
	if errBlk != nil {
		return errBlk
	}
	return patObj
}

func patternCompileFlags(params []any) any {
	flags := int(params[1].(int64))
	patObj, errBlk := compilePatternHelper(params[0], flags)
	if errBlk != nil {
		return errBlk
	}
	return patObj
}

func patternGetPattern(params []any) any {
	pat, errBlk := getCompiledPattern(params[0])
	if errBlk != nil {
		return errBlk
	}
	return object.StringObjectFromGoString(pat.pattern)
}

func patternFlags(params []any) any {
	pat, errBlk := getCompiledPattern(params[0])
	if errBlk != nil {
		return errBlk
	}
	return int64(pat.flags)
}

func patternMatcher(params []any) any {
	patObj, ok := params[0].(*object.Object)
	if !ok || object.IsNull(patObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Pattern.matcher: pattern is null")
	}
	pat, errBlk := getCompiledPattern(patObj)
	if errBlk != nil {
		return errBlk
	}
	input, errBlk := extractCharSequenceString(params[1])
	if errBlk != nil {
		return errBlk
	}
	return makeMatcherObject(patObj, pat, input)
}

func patternMatches(params []any) any {
	patObj, errBlk := compilePatternHelper(params[0], 0)
	if errBlk != nil {
		return errBlk
	}
	pat, _ := getCompiledPattern(patObj)
	input, errBlk := extractCharSequenceString(params[1])
	if errBlk != nil {
		return errBlk
	}
	ms := newRegexMatcherState(pat, input)
	if ms.matches() {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func patternSplit(params []any) any {
	return patternSplitImpl(params[0], params[1], 0, false)
}

func patternSplitLimit(params []any) any {
	limit := int(params[2].(int64))
	return patternSplitImpl(params[0], params[1], limit, false)
}

func patternSplitWithDelimiters(params []any) any {
	limit := int(params[2].(int64))
	return patternSplitImpl(params[0], params[1], limit, true)
}

// patternSplitImpl follows the exact JDK 21 Pattern.split / Pattern.splitWithDelimiters algorithm.
func patternSplitImpl(patParam any, inputParam any, limit int, withDelimiters bool) any {
	pat, errBlk := getCompiledPattern(patParam)
	if errBlk != nil {
		return errBlk
	}
	input, errBlk := extractCharSequenceString(inputParam)
	if errBlk != nil {
		return errBlk
	}

	ms := newRegexMatcherState(pat, input)
	runes := ms.text
	index := 0
	matchLimited := limit > 0
	var matchList []string

	for ms.find() {
		if !matchLimited || len(matchList) < limit-1 {
			if index == 0 && index == ms.first && ms.first == ms.last {
				// No empty leading substring included for zero-width match at the beginning of the input.
				continue
			}
			matchList = append(matchList, string(runes[index:ms.first]))
			index = ms.last
			if withDelimiters {
				matchList = append(matchList, string(runes[ms.first:ms.last]))
			}
		} else if len(matchList) == limit-1 {
			matchList = append(matchList, string(runes[index:]))
			index = ms.last
		}
	}

	// If no match was found, return a 1-element array containing the input string.
	if index == 0 {
		out := []*object.Object{object.StringObjectFromGoString(input)}
		return object.MakePrimitiveObject("[Ljava/lang/String;", types.RefArray, out)
	}

	// Add remaining segment.
	if !matchLimited || len(matchList) < limit {
		matchList = append(matchList, string(runes[index:]))
	}

	// Discard trailing empty strings when limit == 0.
	resultSize := len(matchList)
	if limit == 0 {
		for resultSize > 0 && matchList[resultSize-1] == "" {
			resultSize--
		}
	}

	out := make([]*object.Object, resultSize)
	for i := 0; i < resultSize; i++ {
		out[i] = object.StringObjectFromGoString(matchList[i])
	}
	return object.MakePrimitiveObject("[Ljava/lang/String;", types.RefArray, out)
}

func patternQuote(params []any) any {
	strObj, ok := params[0].(*object.Object)
	if !ok || object.IsNull(strObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Pattern.quote: argument is null")
	}
	s := object.GoStringFromStringObject(strObj)
	slashEIndex := strings.Index(s, `\E`)
	if slashEIndex == -1 {
		return object.StringObjectFromGoString(`\Q` + s + `\E`)
	}
	var sb strings.Builder
	sb.WriteString(`\Q`)
	current := 0
	for {
		idx := strings.Index(s[current:], `\E`)
		if idx == -1 {
			break
		}
		sb.WriteString(s[current : current+idx])
		sb.WriteString(`\E\\E\Q`)
		current += idx + 2
	}
	sb.WriteString(s[current:])
	sb.WriteString(`\E`)
	return object.StringObjectFromGoString(sb.String())
}

func patternNamedGroups(params []any) any {
	pat, errBlk := getCompiledPattern(params[0])
	if errBlk != nil {
		return errBlk
	}
	return makeNamedGroupsHashMap(pat.namedGroups)
}
