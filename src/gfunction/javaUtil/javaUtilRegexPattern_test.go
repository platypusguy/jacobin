/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaUtil

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/statics"
	"jacobin/src/types"
	"testing"
)

func TestPatternClinitAndConstants(t *testing.T) {
	globals.InitGlobals("test")
	patternClinit(nil)

	expected := map[string]int64{
		"UNIX_LINES":              0x01,
		"CASE_INSENSITIVE":        0x02,
		"COMMENTS":                0x04,
		"MULTILINE":               0x08,
		"LITERAL":                 0x10,
		"DOTALL":                  0x20,
		"UNICODE_CASE":            0x40,
		"CANON_EQ":                0x80,
		"UNICODE_CHARACTER_CLASS": 0x100,
	}
	for name, want := range expected {
		got := statics.GetStaticValue("java/util/regex/Pattern", name)
		if got != want {
			t.Errorf("Pattern.%s: expected %d, got %v", name, want, got)
		}
	}
}

func TestPatternCompileAndAccessors(t *testing.T) {
	globals.InitGlobals("test")

	patRes := patternCompileFlags([]any{
		object.StringObjectFromGoString(`(?<num>\d+)`),
		int64(RegexCaseInsensitive | RegexMultiline),
	})
	patObj, ok := patRes.(*object.Object)
	if !ok {
		t.Fatalf("expected *object.Object, got %T (%v)", patRes, patRes)
	}

	gotPat := object.GoStringFromStringObject(patternGetPattern([]any{patObj}).(*object.Object))
	if gotPat != `(?<num>\d+)` {
		t.Fatalf("pattern() mismatch: got %q", gotPat)
	}

	gotFlags := patternFlags([]any{patObj}).(int64)
	if gotFlags != int64(RegexCaseInsensitive|RegexMultiline) {
		t.Fatalf("flags() mismatch: got %d", gotFlags)
	}

	// namedGroups()
	ngObj := patternNamedGroups([]any{patObj}).(*object.Object)
	hm := ngObj.FieldTable[fieldNameMap].Fvalue.(types.DefHashMap)
	intObj, ok := hm["num"].(*object.Object)
	if !ok || intObj.FieldTable["value"].Fvalue.(int64) != 1 {
		t.Fatalf("expected named group 'num' -> 1, got %v", hm["num"])
	}

	// Error cases
	if errBlk, ok := patternCompile([]any{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null regex, got %v", errBlk)
	}
	if errBlk, ok := patternCompileFlags([]any{object.StringObjectFromGoString("a"), int64(0x1000)}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IAE for unknown flag, got %v", errBlk)
	}
	if errBlk, ok := patternCompile([]any{object.StringObjectFromGoString("[unclosed")}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.PatternSyntaxException {
		t.Fatalf("expected PatternSyntaxException, got %v", errBlk)
	}
}

func TestPatternMatchesAndQuote(t *testing.T) {
	globals.InitGlobals("test")

	if res := patternMatches([]any{
		object.StringObjectFromGoString(`\d{3}-\d{4}`),
		object.StringObjectFromGoString("555-1234"),
	}); res != types.JavaBoolTrue {
		t.Fatalf("expected Pattern.matches to return true")
	}

	if res := patternMatches([]any{
		object.StringObjectFromGoString(`\d{3}-\d{4}`),
		object.StringObjectFromGoString("555-12345"),
	}); res != types.JavaBoolFalse {
		t.Fatalf("expected Pattern.matches to return false")
	}

	// Pattern.quote
	q1 := object.GoStringFromStringObject(patternQuote([]any{object.StringObjectFromGoString("a.b*c")}).(*object.Object))
	if q1 != `\Qa.b*c\E` {
		t.Fatalf("quote mismatch: got %q", q1)
	}
	q2 := object.GoStringFromStringObject(patternQuote([]any{object.StringObjectFromGoString(`a\Eb`)}).(*object.Object))
	if q2 != `\Qa\E\\E\Qb\E` {
		t.Fatalf("quote with \\E mismatch: got %q", q2)
	}
	// Verify quoted pattern matches the original string literally
	if res := patternMatches([]any{
		object.StringObjectFromGoString(q2),
		object.StringObjectFromGoString(`a\Eb`),
	}); res != types.JavaBoolTrue {
		t.Fatalf("expected quoted pattern %q to match original string", q2)
	}
}

func extractStringArray(t *testing.T, res any) []string {
	t.Helper()
	arrObj, ok := res.(*object.Object)
	if !ok {
		t.Fatalf("expected *object.Object array, got %T (%v)", res, res)
	}
	elems := arrObj.FieldTable["value"].Fvalue.([]*object.Object)
	out := make([]string, len(elems))
	for i, e := range elems {
		out[i] = object.GoStringFromStringObject(e)
	}
	return out
}

func TestPatternSplitAndSplitWithDelimiters(t *testing.T) {
	globals.InitGlobals("test")

	patObj := patternCompile([]any{object.StringObjectFromGoString(":")}).(*object.Object)
	input := object.StringObjectFromGoString("boo:and:foo::")

	// limit == 0 (discard trailing empty strings)
	s0 := extractStringArray(t, patternSplit([]any{patObj, input}))
	if len(s0) != 3 || s0[0] != "boo" || s0[1] != "and" || s0[2] != "foo" {
		t.Fatalf("split(0) mismatch: %v", s0)
	}

	// limit < 0 (keep trailing empty strings)
	sNeg := extractStringArray(t, patternSplitLimit([]any{patObj, input, int64(-1)}))
	if len(sNeg) != 5 || sNeg[3] != "" || sNeg[4] != "" {
		t.Fatalf("split(-1) mismatch: %v", sNeg)
	}

	// limit > 0
	s2 := extractStringArray(t, patternSplitLimit([]any{patObj, input, int64(2)}))
	if len(s2) != 2 || s2[0] != "boo" || s2[1] != "and:foo::" {
		t.Fatalf("split(2) mismatch: %v", s2)
	}

	// splitWithDelimiters
	sd := extractStringArray(t, patternSplitWithDelimiters([]any{patObj, object.StringObjectFromGoString("a:b:c"), int64(0)}))
	if len(sd) != 5 || sd[0] != "a" || sd[1] != ":" || sd[2] != "b" || sd[3] != ":" || sd[4] != "c" {
		t.Fatalf("splitWithDelimiters mismatch: %v", sd)
	}

	// Zero-width split on empty string -> [""]
	patEmpty := patternCompile([]any{object.StringObjectFromGoString("")}).(*object.Object)
	se := extractStringArray(t, patternSplit([]any{patEmpty, object.StringObjectFromGoString("")}))
	if len(se) != 1 || se[0] != "" {
		t.Fatalf("expected [\"\"] for \"\".split(\"\"), got %v", se)
	}
}
