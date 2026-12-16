/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaNet

import (
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"testing"
)

func TestNetExceptions_Init(t *testing.T) {
	globals.InitGlobals("test")
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)

	Load_Net_Exceptions()

	classes := []string{
		"java/net/UnknownHostException",
		"java/net/ConnectException",
		"java/net/BindException",
		"java/net/NoRouteToHostException",
		"java/net/SocketTimeoutException",
		"java/net/MalformedURLException",
		"java/net/SocketException",
	}

	for _, cls := range classes {
		c := cls
		// Test no-arg init
		noArgSig := cls + ".<init>()V"
		gm, ok := ghelpers.MethodSignatures[noArgSig]
		if !ok {
			t.Fatalf("missing signature %s", noArgSig)
		}
		ex := object.MakeEmptyObjectWithClassName(&c)
		if res := gm.GFunction([]any{ex}); res != nil {
			t.Fatalf("%s returned error: %v", noArgSig, res)
		}
		if ex.FieldTable["detailMessage"].Fvalue != object.Null {
			t.Errorf("%s: expected null detailMessage, got %v", noArgSig, ex.FieldTable["detailMessage"].Fvalue)
		}

		// Test String-arg init
		strSig := cls + ".<init>(Ljava/lang/String;)V"
		gmStr, ok := ghelpers.MethodSignatures[strSig]
		if !ok {
			t.Fatalf("missing signature %s", strSig)
		}
		ex2 := object.MakeEmptyObjectWithClassName(&c)
		msg := object.StringObjectFromGoString("boom " + cls)
		if res := gmStr.GFunction([]any{ex2, msg}); res != nil {
			t.Fatalf("%s returned error: %v", strSig, res)
		}
		got := object.GoStringFromStringObject(ex2.FieldTable["detailMessage"].Fvalue.(*object.Object))
		if got != "boom "+cls {
			t.Errorf("%s: expected %q, got %q", strSig, "boom "+cls, got)
		}
	}

	// Test SocketException(String, Throwable)
	cls := "java/net/SocketException"
	ex := object.MakeEmptyObjectWithClassName(&cls)
	causeCls := "java/io/IOException"
	cause := object.MakeEmptyObjectWithClassName(&causeCls)
	msg := object.StringObjectFromGoString("wrapped")
	if res := socketExceptionInitStringThrowable([]any{ex, msg, cause}); res != nil {
		t.Fatalf("SocketException(String, Throwable) returned error: %v", res)
	}
	if object.GoStringFromStringObject(ex.FieldTable["detailMessage"].Fvalue.(*object.Object)) != "wrapped" {
		t.Errorf("unexpected detailMessage")
	}
	if ex.FieldTable["cause"].Fvalue != cause {
		t.Errorf("expected cause to match")
	}

	// Test URISyntaxException
	useCls := "java/net/URISyntaxException"
	use := object.MakeEmptyObjectWithClassName(&useCls)
	if res := uriSyntaxExceptionInit3([]any{use, object.StringObjectFromGoString("bad uri"), object.StringObjectFromGoString("Illegal character"), int64(3)}); res != nil {
		t.Fatalf("URISyntaxException(String, String, int) failed: %v", res)
	}
	if got := object.GoStringFromStringObject(uriSyntaxExceptionGetInput([]any{use}).(*object.Object)); got != "bad uri" {
		t.Errorf("getInput() = %q", got)
	}
	if got := object.GoStringFromStringObject(uriSyntaxExceptionGetReason([]any{use}).(*object.Object)); got != "Illegal character" {
		t.Errorf("getReason() = %q", got)
	}
	if got := uriSyntaxExceptionGetIndex([]any{use}).(int64); got != 3 {
		t.Errorf("getIndex() = %d, want 3", got)
	}
	if got := object.GoStringFromStringObject(uriSyntaxExceptionGetMessage([]any{use}).(*object.Object)); got != "Illegal character at index 3: bad uri" {
		t.Errorf("getMessage() = %q", got)
	}

	use2 := object.MakeEmptyObjectWithClassName(&useCls)
	if res := uriSyntaxExceptionInit2([]any{use2, object.StringObjectFromGoString("bad"), object.StringObjectFromGoString("Reason")}); res != nil {
		t.Fatalf("URISyntaxException(String, String) failed: %v", res)
	}
	if got := uriSyntaxExceptionGetIndex([]any{use2}).(int64); got != -1 {
		t.Errorf("getIndex() = %d, want -1", got)
	}
	if got := object.GoStringFromStringObject(uriSyntaxExceptionGetMessage([]any{use2}).(*object.Object)); got != "Reason: bad" {
		t.Errorf("getMessage() = %q", got)
	}
}
