/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package ghelpers

import (
	"bytes"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"testing"
)

func TestCharsetHelpers(t *testing.T) {
	globals.InitGlobals("test")

	if c, ok := CanonicalCharsetName("latin1"); !ok || c != "ISO-8859-1" {
		t.Fatalf("expected ISO-8859-1 for latin1, got %q (%v)", c, ok)
	}
	if c, ok := CanonicalCharsetName("utf8"); !ok || c != "UTF-8" {
		t.Fatalf("expected UTF-8 for utf8, got %q (%v)", c, ok)
	}
	if _, ok := CanonicalCharsetName("UNKNOWN-CHARSET"); ok {
		t.Fatalf("expected UNKNOWN-CHARSET to be unsupported")
	}

	// ExtractCharsetName
	cls := "java/nio/charset/Charset"
	csObj := object.MakeEmptyObjectWithClassName(&cls)
	csObj.FieldTable["name"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString("UTF-16BE")}
	if name, ok := ExtractCharsetName(csObj); !ok || name != "UTF-16BE" {
		t.Fatalf("expected UTF-16BE, got %q (%v)", name, ok)
	}

	// Round-trip UTF-8, ISO-8859-1, US-ASCII, UTF-16BE, UTF-16LE, UTF-16
	for _, cs := range []string{"UTF-8", "ISO-8859-1", "US-ASCII", "UTF-16BE", "UTF-16LE", "UTF-16"} {
		enc, ok := EncodeStringWithCharset("Hello 123", cs)
		if !ok {
			t.Fatalf("EncodeStringWithCharset failed for %s", cs)
		}
		dec, ok := DecodeBytesWithCharset(enc, cs)
		if !ok || dec != "Hello 123" {
			t.Fatalf("DecodeBytesWithCharset(%s) = %q (%v), want 'Hello 123'", cs, dec, ok)
		}
	}

	// ISO-8859-1 high byte round-trip
	isoBytes, ok := EncodeStringWithCharset("café", "ISO-8859-1")
	if !ok || !bytes.Equal(isoBytes, []byte{'c', 'a', 'f', 0xE9}) {
		t.Fatalf("unexpected ISO-8859-1 encoding: %x (%v)", isoBytes, ok)
	}
	decISO, ok := DecodeBytesWithCharset(isoBytes, "ISO-8859-1")
	if !ok || decISO != "café" {
		t.Fatalf("unexpected ISO-8859-1 decoding: %q (%v)", decISO, ok)
	}
}
