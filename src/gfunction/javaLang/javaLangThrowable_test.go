/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2023 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaLang

import (
	"bytes"
	"container/list"
	"jacobin/src/classloader"
	"jacobin/src/excNames"
	"jacobin/src/frames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/javaIo"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/statics"
	"jacobin/src/stringPool"
	"jacobin/src/trace"
	"jacobin/src/types"
	"strings"
	"testing"
)

func TestThrowablePrintStackTraceJavaStreams(t *testing.T) {
	globals.InitGlobals("test")
	javaIo.Load_Io_PrintStream()
	name := "java/lang/Throwable"
	throwable := object.MakeEmptyObjectWithClassName(&name)
	throwable.FieldTable["detailMessage"] = object.Field{Fvalue: object.StringObjectFromGoString("boom")}
	for _, tc := range []struct {
		name  string
		print func([]interface{}) interface{}
	}{
		{"PrintStream", printStackTraceToPrintStream},
		{"PrintWriter", printStackTraceToPrintWriter},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			sink := &object.Object{FieldTable: map[string]object.Field{"value": {Fvalue: &output}}}
			stream := &object.Object{FieldTable: map[string]object.Field{"out": {Fvalue: sink}}}
			if result := tc.print([]interface{}{throwable, stream}); result != nil {
				t.Fatalf("unexpected result: %v", result)
			}
			if got := output.String(); got != "java/lang/Throwable: boom\n" {
				t.Errorf("unexpected output: %q", got)
			}
		})
	}
}

func TestThrowablePrintStackTraceInvalidDestination(t *testing.T) {
	globals.InitGlobals("test")
	javaIo.Load_Io_PrintStream()
	name := "java/lang/Throwable"
	throwable := object.MakeEmptyObjectWithClassName(&name)
	for _, print := range []func([]interface{}) interface{}{printStackTraceToPrintStream, printStackTraceToPrintWriter} {
		for _, destination := range []interface{}{nil, object.Null} {
			result := print([]interface{}{throwable, destination})
			if err, ok := result.(*ghelpers.GErrBlk); !ok || err.ExceptionType != excNames.NullPointerException {
				t.Errorf("expected NullPointerException, got %#v", result)
			}
		}
		result := print([]interface{}{throwable, &object.Object{}})
		if _, ok := result.(*ghelpers.GErrBlk); !ok {
			t.Errorf("expected error for unsupported destination, got %#v", result)
		}
	}
}

func TestThrowablePrintStackTraceByteArrayStream(t *testing.T) {
	globals.InitGlobals("test")
	javaIo.Load_Io_PrintStream()
	name := "java/lang/Throwable"
	throwable := object.MakeEmptyObjectWithClassName(&name)
	element := &object.Object{FieldTable: map[string]object.Field{
		"declaringClass": {Fvalue: "Example"},
		"methodName":     {Fvalue: "main"},
		"fileName":       {Fvalue: "Example.java"},
		"sourceLine":     {Fvalue: "12"},
	}}
	throwable.FieldTable["stackTrace"] = object.Field{Fvalue: &object.Object{FieldTable: map[string]object.Field{
		"value": {Fvalue: []*object.Object{element}},
	}}}
	sinkName := "java/io/ByteArrayOutputStream"
	sink := object.MakeEmptyObjectWithClassName(&sinkName)
	javaIo.ByteArrayOutputStreamInit([]interface{}{sink})
	stream := &object.Object{FieldTable: map[string]object.Field{"out": {Fvalue: sink}}}
	if result := printStackTraceToPrintStream([]interface{}{throwable, stream}); result != nil {
		t.Fatalf("unexpected result: %v", result)
	}
	got := object.GoStringFromStringObject(javaIo.ByteArrayOutputStreamToString([]interface{}{sink}).(*object.Object))
	if got != "java/lang/Throwable\n\tat Example.main(Example.java:12)\n" {
		t.Errorf("unexpected output: %q", got)
	}
}

func TestJavaLangThrowableClinit(t *testing.T) {
	statics.Statics = make(map[string]statics.Static)
	globals.InitStringPool()

	throwableClinit(nil)
	_, ok := statics.Statics["Throwable.UNASSIGNED_STACK"]
	if !ok {
		t.Error("JavaLangThrowableClinit: Throwable.UNASSIGNED_STACK not found")
	}

	_, ok = statics.Statics["Throwable.SUPPRESSED_SENTINEL"]
	if !ok {
		t.Error("JavaLangThrowableClinit: Throwable.SUPPRESSED_SENTINEL not found")
	}

	_, ok = statics.Statics["Throwable.EMPTY_THROWABLE_ARRAY"]
	if !ok {
		t.Error("Throwable.EMPTY_THROWABLE_ARRAY not found")
	}
}

func TestJavaLangThrowableFillInStackTraceWrongParmCount(t *testing.T) {
	globals.InitGlobals("test")
	trace.Init()

	params := []interface{}{1}
	err := FillInStackTrace(params)

	var retVal error
	switch err.(type) {
	case error:

		retVal = err.(error)
	default:

		t.Error("JavaLangThrowableFillInStack should have returned an error, but did not")
	}

	errMsg := retVal.Error()
	expPrefix := "FillInStackTrace: expected two parameters"
	if !strings.HasPrefix(errMsg, expPrefix) {
		t.Errorf("did not get expected error message: %s, observed: %s", expPrefix, errMsg)
	}
}

func TestJavaLangThrowableFillInStackTraceValid(t *testing.T) {
	globals.InitGlobals("test")
	trace.Init()

	classloader.InitMethodArea()

	// we need to pass in a pointer to a valid JVM stack, so put one together here
	f := frames.CreateFrame(2) // create a new frame
	f.Thread = 1
	f.MethName = "main"
	f.MethType = "([Ljava/lang/String;)V"

	clData := classloader.ClData{
		Name:            "",
		SuperclassIndex: types.StringPoolObjectIndex,
		Module:          "test module",
		Pkg:             "",
		Interfaces:      nil,
		Fields:          nil,
		MethodTable:     nil,
		Attributes:      nil,
		SourceFile:      "testClass.java",
		CP:              classloader.CPool{},
		Access:          classloader.AccessFlags{},
		ClInit:          0,
	}
	klass := classloader.Klass{Loader: "testLoader", Data: &clData}
	classloader.MethAreaInsert("java/testClass", &klass)
	f.ClName = "java/testClass"
	f.MethName = "java/testClass.test"

	jvmStack := frames.CreateFrameStack()
	_ = frames.PushFrame(jvmStack, f)

	// create a Throwable object
	str := "java/lang/Throwable"
	throw := object.MakeEmptyObjectWithClassName(&str)

	// set up instantiate function
	globPtr := globals.GetGlobalRef()

	// Enable functions call InstantiateClass through a global function variable. (This avoids circularity issues.)
	globPtr.FuncInstantiateClass = InstantiateFillIn

	params := []interface{}{jvmStack, throw}
	retVal := FillInStackTrace(params)

	// var retVal error
	switch retVal.(type) {
	case error:
		t.Errorf("JavaLangThrowableFillInStack threw an unexpected error: %s", retVal.(error).Error())
	}

	// now, validate the fields in the stackTraceElementlement (ste)
	x := retVal.(*object.Field).Fvalue.(*object.Object)
	xtt := x.FieldTable["value"].Fvalue.([]*object.Object)
	ste := xtt[0].FieldTable
	steDeclCl := ste["declaringClass"]
	if steDeclCl.Fvalue.(string) != "java/testClass" {
		t.Errorf("invalid STE entry for declaringClass: %s", steDeclCl)
	}

	steMethName := ste["methodName"]
	if steMethName.Fvalue.(string) != "java/testClass.test" {
		t.Errorf("invalid STE entry for methodName: %s", steMethName)
	}

	steFileName := ste["fileName"]
	if steFileName.Fvalue.(string) != "testClass.java" {
		t.Errorf("invalid STE entry for fileName: %s", steFileName)
	}

	steLoaderName := ste["classLoaderName"]
	if steLoaderName.Fvalue.(string) != "testLoader" {
		t.Errorf("invalid STE entry for classLoaderName: %s", steLoaderName)
	}
}

/*
	func TestMinimalThrowEx(t *testing.T) {
		globals.InitGlobals("test")
		trace.Init()

		classloader.InitMethodArea()

		// we need to pass in a pointer to a valid JVM stack, so put one together here
		f := frames.CreateFrame(2) // create a new frame
		f.Thread = 1
		f.MethName = "main"
		f.MethType = "([Ljava/lang/String;)V"

		clData := classloader.ClData{
			Name:        "",
			Superclass:  "",
			Module:      "test module",
			Pkg:         "",
			Interfaces:  nil,
			Fields:      nil,
			MethodTable: nil,
			Methods:     nil,
			Attributes:  nil,
			SourceFile:  "testClass.java",
			Bootstraps:  nil,
			CP:          classloader.CPool{},
			Access:      classloader.AccessFlags{},
			ClInit:      0,
		}
		klass := classloader.Klass{Loader: "testLoader", Data: &clData}
		classloader.MethAreaInsert("java/testClass", &klass)
		f.ClName = "java/testClass"
		f.MethName = "java/testClass.test"

		jvmStack := frames.CreateFrameStack()
		_ = frames.PushFrame(jvmStack, f)
		exceptions.ThrowEx(excNames.NullPointerException, "test of NPE", f)
	}
*/
func InstantiateFillIn(name string, _ *list.List) (any, error) {
	o := object.MakeEmptyObject()
	o.KlassName = stringPool.GetStringIndex(&name)
	return o, nil
}

// Additional tests for Throwable constructors
func TestThrowableInitNull_SetsFieldsAndStack(t *testing.T) {
	globals.InitGlobals("test")
	trace.Init()
	classloader.InitMethodArea()

	// Build a minimal frame and stack
	f := frames.CreateFrame(2)
	f.Thread = 1
	f.MethName = "main"
	f.MethType = "([Ljava/lang/String;)V"
	clData := classloader.ClData{
		Name:            "",
		SuperclassIndex: types.StringPoolObjectIndex,
		Module:          "test module",
		Pkg:             "",
		Interfaces:      nil,
		Fields:          nil,
		MethodTable:     nil,
		Attributes:      nil,
		SourceFile:      "testClass.java",
		CP:              classloader.CPool{},
		Access:          classloader.AccessFlags{},
		ClInit:          0,
	}
	klass := classloader.Klass{Loader: "testLoader", Data: &clData}
	classloader.MethAreaInsert("java/testClass", &klass)
	f.ClName = "java/testClass"
	f.MethName = "java/testClass.test"
	jvmStack := frames.CreateFrameStack()
	_ = frames.PushFrame(jvmStack, f)

	// Throwable instance
	cls := "java/lang/Throwable"
	th := object.MakeEmptyObjectWithClassName(&cls)

	// set up instantiate function required by StackTraceElement.of()
	globPtr := globals.GetGlobalRef()
	globPtr.FuncInstantiateClass = InstantiateFillIn

	// Call constructor
	ret := ThrowableInitNull([]interface{}{jvmStack, th})
	if ret != nil {
		t.Errorf("ThrowableInitNull returned non-nil: %v", ret)
	}

	// Validate fields
	dm, ok := th.FieldTable["detailMessage"]
	if !ok || dm.Fvalue != object.Null {
		t.Errorf("detailMessage not null; got: %#v", dm)
	}
	cause, ok := th.FieldTable["cause"]
	if !ok || cause.Fvalue != object.Null {
		t.Errorf("cause not null; got: %#v", cause)
	}

	// Validate stack trace populated
	steArrField, ok := th.FieldTable["stackTrace"]
	if !ok {
		t.Fatalf("stackTrace field missing")
	}
	steArrayObj := steArrField.Fvalue.(*object.Object)
	entries := steArrayObj.FieldTable["value"].Fvalue.([]*object.Object)
	if len(entries) == 0 {
		t.Fatalf("stackTrace array empty")
	}
	ste := entries[0].FieldTable
	if ste["declaringClass"].Fvalue.(string) != "java/testClass" {
		t.Errorf("declaringClass mismatch: %v", ste["declaringClass"].Fvalue)
	}
	if ste["methodName"].Fvalue.(string) != "java/testClass.test" {
		t.Errorf("methodName mismatch: %v", ste["methodName"].Fvalue)
	}
	if ste["fileName"].Fvalue.(string) != "testClass.java" {
		t.Errorf("fileName mismatch: %v", ste["fileName"].Fvalue)
	}
	if ste["classLoaderName"].Fvalue.(string) != "testLoader" {
		t.Errorf("classLoaderName mismatch: %v", ste["classLoaderName"].Fvalue)
	}
}

func TestThrowableInitString_SetsMessageAndStack(t *testing.T) {
	globals.InitGlobals("test")
	trace.Init()
	classloader.InitMethodArea()

	// Build frame and stack
	f := frames.CreateFrame(2)
	f.Thread = 1
	f.MethName = "main"
	f.MethType = "([Ljava/lang/String;)V"
	clData := classloader.ClData{
		Name:            "",
		SuperclassIndex: types.StringPoolObjectIndex,
		Module:          "test module",
		Pkg:             "",
		Interfaces:      nil,
		Fields:          nil,
		MethodTable:     nil,
		Attributes:      nil,
		SourceFile:      "testClass.java",
		CP:              classloader.CPool{},
		Access:          classloader.AccessFlags{},
		ClInit:          0,
	}
	klass := classloader.Klass{Loader: "testLoader", Data: &clData}
	classloader.MethAreaInsert("java/testClass", &klass)
	f.ClName = "java/testClass"
	f.MethName = "java/testClass.test"
	jvmStack := frames.CreateFrameStack()
	_ = frames.PushFrame(jvmStack, f)

	// Throwable and message
	cls := "java/lang/Throwable"
	th := object.MakeEmptyObjectWithClassName(&cls)
	msg := object.StringObjectFromGoString("hello")

	// set up instantiate function required by StackTraceElement.of()
	globPtr := globals.GetGlobalRef()
	globPtr.FuncInstantiateClass = InstantiateFillIn

	// Call constructor
	ret := ThrowableInitString([]interface{}{jvmStack, th, msg})
	if ret != nil {
		t.Errorf("ThrowableInitString returned non-nil: %v", ret)
	}

	// Validate message stored
	dm, ok := th.FieldTable["detailMessage"]
	if !ok {
		t.Fatalf("detailMessage field missing")
	}
	if object.GoStringFromStringObject(dm.Fvalue.(*object.Object)) != "hello" {
		t.Errorf("detailMessage content mismatch")
	}
	cause, ok := th.FieldTable["cause"]
	if !ok || cause.Fvalue != object.Null {
		t.Errorf("cause not null; got: %#v", cause)
	}

	// Validate stack trace populated
	steArrField, ok := th.FieldTable["stackTrace"]
	if !ok {
		t.Fatalf("stackTrace field missing")
	}
	steArrayObj := steArrField.Fvalue.(*object.Object)
	entries := steArrayObj.FieldTable["value"].Fvalue.([]*object.Object)
	if len(entries) == 0 {
		t.Fatalf("stackTrace array empty")
	}
	ste := entries[0].FieldTable
	if ste["declaringClass"].Fvalue.(string) != "java/testClass" {
		t.Errorf("declaringClass mismatch: %v", ste["declaringClass"].Fvalue)
	}
	if ste["methodName"].Fvalue.(string) != "java/testClass.test" {
		t.Errorf("methodName mismatch: %v", ste["methodName"].Fvalue)
	}
	if ste["fileName"].Fvalue.(string) != "testClass.java" {
		t.Errorf("fileName mismatch: %v", ste["fileName"].Fvalue)
	}
	if ste["classLoaderName"].Fvalue.(string) != "testLoader" {
		t.Errorf("classLoaderName mismatch: %v", ste["classLoaderName"].Fvalue)
	}
}

func TestThrowableToString(t *testing.T) {
	globals.InitGlobals("test")
	trace.Init()

	// 1. Without detailMessage
	cls1 := "java/lang/Throwable"
	th1 := object.MakeEmptyObjectWithClassName(&cls1)
	res1 := throwableToString([]interface{}{th1})
	if resObj, ok := res1.(*object.Object); !ok {
		t.Fatalf("throwableToString returned non-object: %v", res1)
	} else {
		str := object.GoStringFromStringObject(resObj)
		if str != "java.lang.Throwable" {
			t.Errorf("expected 'java.lang.Throwable', got '%s'", str)
		}
	}

	// 2. With detailMessage
	cls2 := "java/lang/NullPointerException"
	th2 := object.MakeEmptyObjectWithClassName(&cls2)
	th2.FieldTable["detailMessage"] = object.Field{
		Ftype:  types.StringClassName,
		Fvalue: object.StringObjectFromGoString("value is null"),
	}
	res2 := throwableToString([]interface{}{th2})
	if resObj, ok := res2.(*object.Object); !ok {
		t.Fatalf("throwableToString returned non-object: %v", res2)
	} else {
		str := object.GoStringFromStringObject(resObj)
		if str != "java.lang.NullPointerException: value is null" {
			t.Errorf("expected 'java.lang.NullPointerException: value is null', got '%s'", str)
		}
	}

	// 3. With null detailMessage
	cls3 := "java/lang/IllegalArgumentException"
	th3 := object.MakeEmptyObjectWithClassName(&cls3)
	th3.FieldTable["detailMessage"] = object.Field{
		Ftype:  types.StringClassName,
		Fvalue: object.Null,
	}
	res3 := throwableToString([]interface{}{th3})
	if resObj, ok := res3.(*object.Object); !ok {
		t.Fatalf("throwableToString returned non-object: %v", res3)
	} else {
		str := object.GoStringFromStringObject(resObj)
		if str != "java.lang.IllegalArgumentException" {
			t.Errorf("expected 'java.lang.IllegalArgumentException', got '%s'", str)
		}
	}

	// 4. Custom exception class
	cls4 := "com/example/MyCustomException"
	th4 := object.MakeEmptyObjectWithClassName(&cls4)
	th4.FieldTable["detailMessage"] = object.Field{
		Ftype:  types.StringClassName,
		Fvalue: object.StringObjectFromGoString("custom message"),
	}
	res4 := throwableToString([]interface{}{th4})
	if resObj, ok := res4.(*object.Object); !ok {
		t.Fatalf("throwableToString returned non-object: %v", res4)
	} else {
		str := object.GoStringFromStringObject(resObj)
		if str != "com.example.MyCustomException: custom message" {
			t.Errorf("expected 'com.example.MyCustomException: custom message', got '%s'", str)
		}
	}
}
