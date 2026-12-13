/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2025 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaNio

import (
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"os"
	"testing"
)

func TestPathsInit(t *testing.T) {
	globals.InitGlobals("test")
	Load_Nio_File_Paths()

	gm, ok := ghelpers.MethodSignatures["java/nio/file/Paths.<init>()V"]
	if !ok {
		t.Fatalf("expected java/nio/file/Paths.<init>()V to be registered")
	}
	if gm.ParamSlots != 0 {
		t.Errorf("expected ParamSlots 0, got %d", gm.ParamSlots)
	}
	if gm.NeedsContext {
		t.Errorf("expected NeedsContext false")
	}

	// Valid receiver
	className := "java/nio/file/Paths"
	obj := object.MakeEmptyObjectWithClassName(&className)
	if res := gm.GFunction([]interface{}{obj}); res != nil {
		t.Fatalf("expected nil return on valid init, got %v", res)
	}

	// Missing receiver
	if res := gm.GFunction([]interface{}{}); res == nil {
		t.Errorf("expected NullPointerException for empty params, got nil")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NullPointerException for empty params, got %v", res)
	}

	// Nil receiver
	if res := gm.GFunction([]interface{}{nil}); res == nil {
		t.Errorf("expected NullPointerException for nil receiver, got nil")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NullPointerException for nil receiver, got %v", res)
	}

	// Null receiver
	if res := gm.GFunction([]interface{}{object.Null}); res == nil {
		t.Errorf("expected NullPointerException for Null receiver, got nil")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NullPointerException for Null receiver, got %v", res)
	}

	// Invalid receiver type
	if res := gm.GFunction([]interface{}{int64(42)}); res == nil {
		t.Errorf("expected NullPointerException for invalid receiver type, got nil")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NullPointerException for invalid receiver type, got %v", res)
	}
}

func TestPathsGet(t *testing.T) {
	testSep := string(os.PathSeparator)

	// Test 1: single string
	first := object.StringObjectFromGoString("a")
	res := pathsGet([]interface{}{first, nil}).(*object.Object)
	val := res.FieldTable["value"].Fvalue.(*object.Object)
	if object.GoStringFromStringObject(val) != "a" {
		t.Errorf("Expected 'a', got %s", object.GoStringFromStringObject(val))
	}

	// Test 2: multiple strings
	moreArr := []*object.Object{
		object.StringObjectFromGoString("b"),
		object.StringObjectFromGoString("c"),
	}
	moreObj := object.MakeArrayFromRawArray(moreArr)
	res2 := pathsGet([]interface{}{first, moreObj}).(*object.Object)
	val2 := res2.FieldTable["value"].Fvalue.(*object.Object)
	expected2 := fmt.Sprintf("a%sb%sc", testSep, testSep)
	if object.GoStringFromStringObject(val2) != expected2 {
		t.Errorf("Expected '%s', got %s", expected2, object.GoStringFromStringObject(val2))
	}

	// Test 3: first with separator
	firstWithSep := object.StringObjectFromGoString("a" + testSep)
	res3 := pathsGet([]interface{}{firstWithSep, moreObj}).(*object.Object)
	val3 := res3.FieldTable["value"].Fvalue.(*object.Object)
	if object.GoStringFromStringObject(val3) != expected2 {
		t.Errorf("Expected '%s', got %s", expected2, object.GoStringFromStringObject(val3))
	}

	// Test 4: empty more
	emptyMoreObj := object.MakeArrayFromRawArray([]*object.Object{})
	res4 := pathsGet([]interface{}{first, emptyMoreObj}).(*object.Object)
	val4 := res4.FieldTable["value"].Fvalue.(*object.Object)
	if object.GoStringFromStringObject(val4) != "a" {
		t.Errorf("Expected 'a', got %s", object.GoStringFromStringObject(val4))
	}
}
