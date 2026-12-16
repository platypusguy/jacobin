/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaxNet

import (
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/util"
	"testing"
)

func loadAllJavaxNet() {
	globals.InitGlobals("test")
	Load_Javax_Net_Ssl_Exceptions()
	Load_Javax_Net_Ssl_HandshakeCompletedListener()
	Load_Javax_Net_Ssl_HandshakeCompletedEvent()
	Load_Javax_Net_Ssl_KeyManagerFactory()
	Load_Javax_Net_Ssl_TrustManagerFactory()
	Load_Javax_Net_Ssl_SSLContext()
	Load_Javax_Net_Ssl_SSLSocket()
	Load_Javax_Net_Ssl_SSLServerSocket()
}

func TestJavaxNetParamSlotsConsistency(t *testing.T) {
	// Save and restore the global ghelpers.MethodSignatures map to avoid test pollution
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)

	loadAllJavaxNet()

	var mismatches []string
	for k, v := range ghelpers.MethodSignatures {
		_, _, methType := util.ParseFQN(k)
		params := util.ParseIncomingParamsFromMethTypeString(methType)
		expectedSlots := len(params)
		if v.ParamSlots != expectedSlots {
			t.Errorf("Signature mismatch for %s: ParamSlots is %d, expected %d (params: %v)", k, v.ParamSlots, expectedSlots, params)
			mismatches = append(mismatches, k)
		}
	}
	t.Logf("Total javax/net signatures checked: %d, mismatches: %d", len(ghelpers.MethodSignatures), len(mismatches))
	if len(mismatches) > 0 {
		t.Fatalf("Found %d ParamSlots mismatches", len(mismatches))
	}
}
