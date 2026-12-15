/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaUtil

import (
	"container/list"
	"jacobin/src/classloader"
	"jacobin/src/excNames"
	"jacobin/src/frames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"strings"
	"testing"
)

func makeTestStringBuilder(initial string) *object.Object {
	cls := "java/lang/StringBuilder"
	obj := object.MakeEmptyObjectWithClassName(&cls)
	jb := object.JavaByteArrayFromGoString(initial)
	obj.FieldTable["value"] = object.Field{Ftype: types.JavaByteArray, Fvalue: jb}
	obj.FieldTable["count"] = object.Field{Ftype: types.Int, Fvalue: int64(len(jb))}
	obj.FieldTable["capacity"] = object.Field{Ftype: types.Int, Fvalue: int64(len(jb) + 16)}
	return obj
}

func getTestStringBuilderString(sb *object.Object) string {
	jb := sb.FieldTable["value"].Fvalue.([]types.JavaByte)
	cnt := sb.FieldTable["count"].Fvalue.(int64)
	return object.GoStringFromJavaByteArray(jb[:cnt])
}

func TestMatcherFindGroupsAndMatchResult(t *testing.T) {
	globals.InitGlobals("test")

	patObj := patternCompile([]any{object.StringObjectFromGoString(`(?<key>\w+)=(?<val>\d+)?`)}).(*object.Object)
	mObj := patternMatcher([]any{patObj, object.StringObjectFromGoString("a=10 b= c=30")}).(*object.Object)

	// Before any match: hasMatch is false, start/end/group throw IllegalStateException
	if matchResultHasMatch([]any{mObj}) != types.JavaBoolFalse {
		t.Fatalf("expected hasMatch=false before find")
	}
	if errBlk, ok := matchResultStart([]any{mObj}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalStateException {
		t.Fatalf("expected IllegalStateException before match, got %v", errBlk)
	}

	// First match: a=10
	if matcherFind([]any{mObj}) != types.JavaBoolTrue {
		t.Fatalf("expected first find to succeed")
	}
	if matchResultHasMatch([]any{mObj}) != types.JavaBoolTrue {
		t.Fatalf("expected hasMatch=true")
	}
	if matchResultGroupCount([]any{mObj}).(int64) != 2 {
		t.Fatalf("expected groupCount=2")
	}
	if object.GoStringFromStringObject(matchResultGroup([]any{mObj}).(*object.Object)) != "a=10" {
		t.Fatalf("expected group() == 'a=10'")
	}
	if object.GoStringFromStringObject(matchResultGroupName([]any{mObj, object.StringObjectFromGoString("key")}).(*object.Object)) != "a" {
		t.Fatalf("expected group('key') == 'a'")
	}
	if object.GoStringFromStringObject(matchResultGroupIndex([]any{mObj, int64(2)}).(*object.Object)) != "10" {
		t.Fatalf("expected group(2) == '10'")
	}

	// Capture immutable MatchResult snapshot before advancing matcher
	mrObj := matcherToMatchResult([]any{mObj}).(*object.Object)

	// Second match: b= (optional group 2 does not participate)
	if matcherFind([]any{mObj}) != types.JavaBoolTrue {
		t.Fatalf("expected second find to succeed")
	}
	if matchResultGroupIndex([]any{mObj, int64(2)}) != object.Null {
		t.Fatalf("expected non-participating group 2 to return object.Null")
	}
	if matchResultStartGroup([]any{mObj, int64(2)}).(int64) != -1 {
		t.Fatalf("expected non-participating group start to be -1")
	}

	// Verify earlier MatchResult snapshot is unchanged!
	if object.GoStringFromStringObject(matchResultGroup([]any{mrObj}).(*object.Object)) != "a=10" {
		t.Fatalf("MatchResult snapshot mutated!")
	}
	if matchResultStartName([]any{mrObj, object.StringObjectFromGoString("val")}).(int64) != 2 {
		t.Fatalf("MatchResult start('val') mismatch")
	}
	if matchResultEndName([]any{mrObj, object.StringObjectFromGoString("val")}).(int64) != 4 {
		t.Fatalf("MatchResult end('val') mismatch")
	}

	// Out-of-bounds group & unknown group name errors
	if errBlk, ok := matchResultGroupIndex([]any{mObj, int64(5)}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IndexOutOfBoundsException {
		t.Fatalf("expected IndexOutOfBoundsException for group(5), got %v", errBlk)
	}
	if errBlk, ok := matchResultGroupName([]any{mObj, object.StringObjectFromGoString("nope")}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for unknown group name, got %v", errBlk)
	}
}

func TestMatcherReplaceAndAppendReplacement(t *testing.T) {
	globals.InitGlobals("test")

	patObj := patternCompile([]any{object.StringObjectFromGoString(`(?<word>[a-z]+)(\d+)`)}) .(*object.Object)
	mObj := patternMatcher([]any{patObj, object.StringObjectFromGoString("x1 y22 z333")}).(*object.Object)

	// replaceAll with numbered and named group references
	rAll := object.GoStringFromStringObject(matcherReplaceAll([]any{mObj, object.StringObjectFromGoString(`[${word}:$2]`)}).(*object.Object))
	if rAll != "[x:1] [y:22] [z:333]" {
		t.Fatalf("replaceAll mismatch: got %q", rAll)
	}

	// replaceFirst
	rFirst := object.GoStringFromStringObject(matcherReplaceFirst([]any{mObj, object.StringObjectFromGoString(`$1-$2`)}).(*object.Object))
	if rFirst != "x-1 y22 z333" {
		t.Fatalf("replaceFirst mismatch: got %q", rFirst)
	}

	// appendReplacement + appendTail with StringBuilder
	matcherReset([]any{mObj})
	sb := makeTestStringBuilder("")
	for matcherFind([]any{mObj}) == types.JavaBoolTrue {
		res := matcherAppendReplacement([]any{mObj, sb, object.StringObjectFromGoString(`<$0>`)})
		if _, isErr := res.(*ghelpers.GErrBlk); isErr {
			t.Fatalf("appendReplacement failed: %v", res)
		}
	}
	matcherAppendTail([]any{mObj, sb})
	if got := getTestStringBuilderString(sb); got != "<x1> <y22> <z333>" {
		t.Fatalf("appendReplacement/appendTail mismatch: got %q", got)
	}

	// quoteReplacement
	qr := object.GoStringFromStringObject(matcherQuoteReplacement([]any{object.StringObjectFromGoString(`$1\test`)}).(*object.Object))
	if qr != `\$1\\test` {
		t.Fatalf("quoteReplacement mismatch: got %q", qr)
	}
}

func TestMatcherRegionBoundsAndUsePattern(t *testing.T) {
	globals.InitGlobals("test")

	patObj := patternCompile([]any{object.StringObjectFromGoString(`\bcat\b`)}).(*object.Object)
	mObj := patternMatcher([]any{patObj, object.StringObjectFromGoString("xcatx")}).(*object.Object)

	// Region [1, 4] is "cat"
	matcherRegion([]any{mObj, int64(1), int64(4)})
	if matcherRegionStart([]any{mObj}).(int64) != 1 || matcherRegionEnd([]any{mObj}).(int64) != 4 {
		t.Fatalf("regionStart/regionEnd mismatch")
	}

	// Opaque bounds (default): \b sees region boundary as non-word -> matches "cat"
	if matcherHasTransparentBounds([]any{mObj}) != types.JavaBoolFalse {
		t.Fatalf("expected default transparentBounds=false")
	}
	if matcherMatches([]any{mObj}) != types.JavaBoolTrue {
		t.Fatalf("expected match with opaque bounds")
	}

	// Transparent bounds: \b sees 'x' outside region -> does NOT match
	matcherUseTransparentBounds([]any{mObj, types.JavaBoolTrue})
	if matcherHasTransparentBounds([]any{mObj}) != types.JavaBoolTrue {
		t.Fatalf("expected transparentBounds=true")
	}
	if matcherMatches([]any{mObj}) != types.JavaBoolFalse {
		t.Fatalf("expected no match with transparent bounds")
	}

	// usePattern
	newPat := patternCompile([]any{object.StringObjectFromGoString(`cat`)}).(*object.Object)
	matcherUsePattern([]any{mObj, newPat})
	if matcherPattern([]any{mObj}) != newPat {
		t.Fatalf("usePattern did not update pattern()")
	}
	if matcherMatches([]any{mObj}) != types.JavaBoolTrue {
		t.Fatalf("expected match with new pattern")
	}

	// lookingAt & find(start)
	matcherReset([]any{mObj})
	if matcherLookingAt([]any{mObj}) != types.JavaBoolFalse {
		t.Fatalf("lookingAt should be false for 'xcatx'")
	}
	if matcherFindStart([]any{mObj, int64(1)}) != types.JavaBoolTrue {
		t.Fatalf("find(1) should succeed")
	}

	// toString
	ts := object.GoStringFromStringObject(matcherToString([]any{mObj}).(*object.Object))
	if ts != "java.util.regex.Matcher[pattern=cat region=0,5 lastmatch=cat]" {
		t.Fatalf("toString mismatch: got %q", ts)
	}
}

func TestMatcherIndicesUseUTF16Offsets(t *testing.T) {
  globals.InitGlobals("test")

  patObj := patternCompile([]any{object.StringObjectFromGoString(`(?<letter>B)`)}).(*object.Object)
  mObj := patternMatcher([]any{patObj, object.StringObjectFromGoString("Aé😀B")}).(*object.Object)

  if matcherFind([]any{mObj}) != types.JavaBoolTrue {
    t.Fatalf("expected to find B after BMP and supplementary characters")
  }
  if got := matchResultStart([]any{mObj}).(int64); got != 4 {
    t.Fatalf("start() = %d, want UTF-16 index 4", got)
  }
  if got := matchResultEnd([]any{mObj}).(int64); got != 5 {
    t.Fatalf("end() = %d, want UTF-16 index 5", got)
  }
  if got := matchResultStartGroup([]any{mObj, int64(1)}).(int64); got != 4 {
    t.Fatalf("start(1) = %d, want UTF-16 index 4", got)
  }
  if got := matchResultEndGroup([]any{mObj, int64(1)}).(int64); got != 5 {
    t.Fatalf("end(1) = %d, want UTF-16 index 5", got)
  }
  if got := matchResultStartName([]any{mObj, object.StringObjectFromGoString("letter")}).(int64); got != 4 {
    t.Fatalf("start(\"letter\") = %d, want UTF-16 index 4", got)
  }
  if got := matchResultEndName([]any{mObj, object.StringObjectFromGoString("letter")}).(int64); got != 5 {
    t.Fatalf("end(\"letter\") = %d, want UTF-16 index 5", got)
  }

  matchResult := matcherToMatchResult([]any{mObj}).(*object.Object)
  if got := matchResultStart([]any{matchResult}).(int64); got != 4 {
    t.Fatalf("MatchResult.start() = %d, want UTF-16 index 4", got)
  }
  if got := matchResultEndGroup([]any{matchResult, int64(1)}).(int64); got != 5 {
    t.Fatalf("MatchResult.end(1) = %d, want UTF-16 index 5", got)
  }

  matcherRegion([]any{mObj, int64(2), int64(5)})
  if got := matcherRegionStart([]any{mObj}).(int64); got != 2 {
    t.Fatalf("regionStart() = %d, want UTF-16 index 2", got)
  }
  if got := matcherRegionEnd([]any{mObj}).(int64); got != 5 {
    t.Fatalf("regionEnd() = %d, want UTF-16 index 5", got)
  }
  if matcherFindStart([]any{mObj, int64(4)}) != types.JavaBoolTrue {
    t.Fatalf("find(4) should find B at UTF-16 index 4")
  }
  if got := matchResultStart([]any{mObj}).(int64); got != 4 {
    t.Fatalf("find(4) start() = %d, want UTF-16 index 4", got)
  }
  matcherRegion([]any{mObj, int64(2), int64(5)})
  matcherFind([]any{mObj})
  if got := object.GoStringFromStringObject(matcherToString([]any{mObj}).(*object.Object)); got != "java.util.regex.Matcher[pattern=(?<letter>B) region=2,5 lastmatch=B]" {
    t.Fatalf("toString() = %q, want UTF-16 region indices", got)
  }

  if got := matcherFindStart([]any{mObj, int64(5)}); got != types.JavaBoolFalse {
    t.Fatalf("find(5) at the UTF-16 input end = %v, want false", got)
  }
  if errBlk, ok := matcherFindStart([]any{mObj, int64(6)}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IndexOutOfBoundsException {
    t.Fatalf("find(6) should return IndexOutOfBoundsException, got %v", errBlk)
  }
  if errBlk, ok := matcherRegion([]any{mObj, int64(0), int64(6)}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IndexOutOfBoundsException {
    t.Fatalf("region end 6 should return IndexOutOfBoundsException, got %v", errBlk)
  }

  emojiPatObj := patternCompile([]any{object.StringObjectFromGoString(`(?<face>😀)`)}).(*object.Object)
  emojiMatcher := patternMatcher([]any{emojiPatObj, object.StringObjectFromGoString("Aé😀B")}).(*object.Object)
  if matcherFind([]any{emojiMatcher}) != types.JavaBoolTrue {
    t.Fatalf("expected to find supplementary character")
  }
  if got := matchResultStartName([]any{emojiMatcher, object.StringObjectFromGoString("face")}).(int64); got != 2 {
    t.Fatalf("supplementary group start = %d, want UTF-16 index 2", got)
  }
  if got := matchResultEndName([]any{emojiMatcher, object.StringObjectFromGoString("face")}).(int64); got != 4 {
    t.Fatalf("supplementary group end = %d, want UTF-16 index 4", got)
  }
}

func TestMatcherReplaceAllAndFirstFunction(t *testing.T) {
	globals.InitGlobals("test")
	classloader.InitMethodArea()

	patObj := patternCompile([]any{object.StringObjectFromGoString(`(?<word>a+)(b)?`)}).(*object.Object)
	mObj := patternMatcher([]any{patObj, object.StringObjectFromGoString("xxaa ab")}).(*object.Object)

	// 1. Null replacer -> NullPointerException
	if errBlk, ok := matcherReplaceAllFunction([]any{mObj, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null replacer in replaceAll, got %v", errBlk)
	}
	if errBlk, ok := matcherReplaceFirstFunction([]any{mObj, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null replacer in replaceFirst, got %v", errBlk)
	}

	// 2. G-function mock replacer: returns group(1).toUpperCase()
	fnClass := "com/test/UpperReplacer"
	fnSig := fnClass + ".apply(Ljava/lang/Object;)Ljava/lang/Object;"
	ghelpers.MethodSignatures[fnSig] = ghelpers.GMeth{
		ParamSlots: 1,
		GFunction: func(params []any) any {
			mr := params[1]
			g1 := matchResultGroupIndex([]any{mr, int64(1)}).(*object.Object)
			return object.StringObjectFromGoString(strings.ToUpper(object.GoStringFromStringObject(g1)))
		},
	}
	defer delete(ghelpers.MethodSignatures, fnSig)

	fnObj := object.MakeEmptyObjectWithClassName(&fnClass)
	resAll := object.GoStringFromStringObject(matcherReplaceAllFunction([]any{mObj, fnObj}).(*object.Object))
	if resAll != "xxAA A" {
		t.Fatalf("replaceAll(Function) mismatch: got %q, want %q", resAll, "xxAA A")
	}

	resFirst := object.GoStringFromStringObject(matcherReplaceFirstFunction([]any{mObj, fnObj}).(*object.Object))
	if resFirst != "xxAA ab" {
		t.Fatalf("replaceFirst(Function) mismatch: got %q, want %q", resFirst, "xxAA ab")
	}

	// 3. Replacer returning null -> NullPointerException
	nullFnClass := "com/test/NullReplacer"
	nullFnSig := nullFnClass + ".apply(Ljava/lang/Object;)Ljava/lang/Object;"
	ghelpers.MethodSignatures[nullFnSig] = ghelpers.GMeth{
		ParamSlots: 1,
		GFunction:  func(params []any) any { return object.Null },
	}
	defer delete(ghelpers.MethodSignatures, nullFnSig)
	nullFnObj := object.MakeEmptyObjectWithClassName(&nullFnClass)
	if errBlk, ok := matcherReplaceAllFunction([]any{mObj, nullFnObj}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE when replacer returns null, got %v", errBlk)
	}

	// 4. Replacer mutating matcher -> ConcurrentModificationException
	mutFnClass := "com/test/MutatingReplacer"
	mutFnSig := mutFnClass + ".apply(Ljava/lang/Object;)Ljava/lang/Object;"
	ghelpers.MethodSignatures[mutFnSig] = ghelpers.GMeth{
		ParamSlots: 1,
		GFunction: func(params []any) any {
			matcherReset([]any{params[1]})
			return object.StringObjectFromGoString("X")
		},
	}
	defer delete(ghelpers.MethodSignatures, mutFnSig)
	mutFnObj := object.MakeEmptyObjectWithClassName(&mutFnClass)
	if errBlk, ok := matcherReplaceAllFunction([]any{mObj, mutFnObj}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.ConcurrentModificationException {
		t.Fatalf("expected ConcurrentModificationException, got %v", errBlk)
	}

	// 5. Java bytecode callback path via FuncRunJavaFromG
	javaFnClass := "com/test/JavaReplacer"
	javaFnSig := javaFnClass + ".apply(Ljava/lang/Object;)Ljava/lang/Object;"
	classloader.AddEntry(&classloader.MTable, javaFnSig, classloader.MTentry{
		Meth:  classloader.JmEntry{},
		MType: 'J',
	})
	glob := globals.GetGlobalRef()
	prevRunJava := glob.FuncRunJavaFromG
	defer func() { glob.FuncRunJavaFromG = prevRunJava }()
	glob.FuncRunJavaFromG = func(stack *list.List, clName, methName, methType string, args ...any) {
		fr := stack.Front().Value.(*frames.Frame)
		g0 := matchResultGroup([]any{args[1]}).(*object.Object)
		out := object.StringObjectFromGoString("[" + object.GoStringFromStringObject(g0) + "]")
		fr.TOS++
		fr.OpStack[fr.TOS] = frames.SetOpRef(out)
	}
	fs := list.New()
	callerFr := frames.CreateFrame(4)
	fs.PushFront(callerFr)
	javaFnObj := object.MakeEmptyObjectWithClassName(&javaFnClass)
	resJava := object.GoStringFromStringObject(matcherReplaceAllFunction([]any{fs, mObj, javaFnObj}).(*object.Object))
	if resJava != "xx[aa] [ab]" {
		t.Fatalf("replaceAll(Function) via FuncRunJavaFromG mismatch: got %q", resJava)
	}
}

func TestMatcherResultsStream(t *testing.T) {
	globals.InitGlobals("test")

	patObj := patternCompile([]any{object.StringObjectFromGoString(`(?<word>a+)(b)?`)}).(*object.Object)
	mObj := patternMatcher([]any{patObj, object.StringObjectFromGoString("xxaa ab")}).(*object.Object)

	streamObj := matcherResults([]any{mObj}).(*object.Object)
	if cnt := streamCount([]any{streamObj}).(int64); cnt != 2 {
		t.Fatalf("expected results().count() == 2, got %d", cnt)
	}

	arrObj := streamToArray([]any{streamObj}).(*object.Object)
	elems := arrObj.FieldTable["value"].Fvalue.([]*object.Object)
	if len(elems) != 2 {
		t.Fatalf("expected 2 elements in toArray(), got %d", len(elems))
	}
	if got := object.GoStringFromStringObject(matchResultGroup([]any{elems[0]}).(*object.Object)); got != "aa" {
		t.Fatalf("expected first MatchResult group 'aa', got %q", got)
	}
	if got := object.GoStringFromStringObject(matchResultGroup([]any{elems[1]}).(*object.Object)); got != "ab" {
		t.Fatalf("expected second MatchResult group 'ab', got %q", got)
	}
}
