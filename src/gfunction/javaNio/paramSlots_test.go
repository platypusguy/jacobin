/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaNio

import (
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/util"
	"strings"
	"testing"
)

func loadAllJavaNio() {
	globals.InitGlobals("test")
	Load_Nio_Buffer()
	Load_Nio_ByteBuffer()
	Load_Nio_ByteOrder()
	Load_Nio_CharBuffer()
	Load_Nio_Channels_ServerSocketChannel()
	Load_Nio_Charset_CharacterCodingException()
	Load_Nio_Charset_Charset()
	Load_Nio_Charset_CharsetDecoder()
	Load_Nio_Charset_CharsetEncoder()
	Load_Nio_Charset_CoderResult()
	Load_Nio_Charset_CodingErrorAction()
	Load_Nio_File_Attribute_BasicFileAttributes()
	Load_Nio_File_Attribute_FileTime()
	Load_Nio_File_Files()
	Load_Nio_File_FileVisitResult()
	Load_Nio_File_FileVisitor()
	Load_Nio_File_SimpleFileVisitor()
	Load_Nio_File_Path()
	Load_Nio_File_Paths()
	Load_Traps_Java_Nio()
}

const classPrefix = "java/nio/"

func TestJavaNioParamSlotsConsistency(t *testing.T) {
	// Save and restore the global ghelpers.MethodSignatures map to avoid test pollution
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)

	loadAllJavaNio()

	var mismatches []string
	for k, v := range ghelpers.MethodSignatures {
		if !strings.HasPrefix(k, classPrefix) {
			continue
		}
		_, _, methType := util.ParseFQN(k)
		params := util.ParseIncomingParamsFromMethTypeString(methType)
		expectedSlots := len(params)
		if v.ParamSlots != expectedSlots {
			t.Errorf("Signature mismatch for %s: ParamSlots is %d, expected %d (params: %v)", k, v.ParamSlots, expectedSlots, params)
			mismatches = append(mismatches, k)
		}
	}
	t.Logf("Total %s signatures checked: %d, mismatches: %d", classPrefix, len(ghelpers.MethodSignatures), len(mismatches))
	if len(mismatches) > 0 {
		t.Fatalf("Found %d ParamSlots mismatches", len(mismatches))
	}
}
