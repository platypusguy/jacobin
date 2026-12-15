/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaUtil

import (
	"jacobin/src/globals"
	"jacobin/src/object"
	"strings"
	"testing"
)

func TestPatternSyntaxException(t *testing.T) {
	globals.InitGlobals("test")

	cls := classNamePatternSyntaxException
	excObj := object.MakeEmptyObjectWithClassName(&cls)

	desc := object.StringObjectFromGoString("Unclosed character class")
	pat := object.StringObjectFromGoString("abc[def")
	idx := int64(3)

	ret := patternSyntaxExceptionInit([]any{excObj, desc, pat, idx})
	if ret != nil {
		t.Fatalf("patternSyntaxExceptionInit returned unexpected error: %v", ret)
	}

	gotDesc := object.GoStringFromStringObject(patternSyntaxExceptionGetDescription([]any{excObj}).(*object.Object))
	if gotDesc != "Unclosed character class" {
		t.Fatalf("getDescription mismatch: got %q", gotDesc)
	}

	gotPat := object.GoStringFromStringObject(patternSyntaxExceptionGetPattern([]any{excObj}).(*object.Object))
	if gotPat != "abc[def" {
		t.Fatalf("getPattern mismatch: got %q", gotPat)
	}

	gotIdx := patternSyntaxExceptionGetIndex([]any{excObj}).(int64)
	if gotIdx != 3 {
		t.Fatalf("getIndex mismatch: got %d", gotIdx)
	}

	gotMsg := object.GoStringFromStringObject(patternSyntaxExceptionGetMessage([]any{excObj}).(*object.Object))
	if !strings.Contains(gotMsg, "Unclosed character class near index 3") ||
		!strings.Contains(gotMsg, "abc[def") ||
		!strings.Contains(gotMsg, "   ^") {
		t.Fatalf("getMessage mismatch: got %q", gotMsg)
	}

	// Negative index omits "near index" and caret line
	excObj2 := object.MakeEmptyObjectWithClassName(&cls)
	patternSyntaxExceptionInit([]any{excObj2, desc, pat, int64(-1)})
	gotMsg2 := object.GoStringFromStringObject(patternSyntaxExceptionGetMessage([]any{excObj2}).(*object.Object))
	if strings.Contains(gotMsg2, "near index") || strings.Contains(gotMsg2, "^") {
		t.Fatalf("expected no index/caret for index -1, got %q", gotMsg2)
	}

	// Hydrating fields from detailMessage when thrown via GErrBlk (without <init>)
	excObj3 := object.MakeEmptyObjectWithClassName(&cls)
	excObj3.FieldTable["detailMessage"] = object.Field{
		Ftype:  "Ljava/lang/String;",
		Fvalue: object.StringObjectFromGoString("Unclosed group near index 2\n(a\n  ^"),
	}
	if got := patternSyntaxExceptionGetIndex([]any{excObj3}).(int64); got != 2 {
		t.Fatalf("hydrated getIndex mismatch: got %d, want 2", got)
	}
	if got := object.GoStringFromStringObject(patternSyntaxExceptionGetDescription([]any{excObj3}).(*object.Object)); got != "Unclosed group" {
		t.Fatalf("hydrated getDescription mismatch: got %q", got)
	}
	if got := object.GoStringFromStringObject(patternSyntaxExceptionGetPattern([]any{excObj3}).(*object.Object)); got != "(a" {
		t.Fatalf("hydrated getPattern mismatch: got %q", got)
	}
}
