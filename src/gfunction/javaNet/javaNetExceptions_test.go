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
}
