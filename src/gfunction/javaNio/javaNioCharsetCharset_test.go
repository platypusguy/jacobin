/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaNio

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/statics"
	"jacobin/src/types"
	"reflect"
	"testing"
)

func TestLoad_Nio_Charset_Charset_RegistersAllMethods(t *testing.T) {
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)

	Load_Nio_Charset_Charset()

	checks := []struct {
		key   string
		slots int
	}{
		{"java/nio/charset/Charset.<clinit>()V", 0},
		{"java/nio/charset/Charset.<init>(Ljava/lang/String;[Ljava/lang/String;)V", 2},
		{"java/nio/charset/Charset.aliases()Ljava/util/Set;", 0},
		{"java/nio/charset/Charset.availableCharsets()Ljava/util/SortedMap;", 0},
		{"java/nio/charset/Charset.canEncode()Z", 0},
		{"java/nio/charset/Charset.compareTo(Ljava/nio/charset/Charset;)I", 1},
		{"java/nio/charset/Charset.compareTo(Ljava/lang/Object;)I", 1},
		{"java/nio/charset/Charset.contains(Ljava/nio/charset/Charset;)Z", 1},
		{"java/nio/charset/Charset.decode(Ljava/nio/ByteBuffer;)Ljava/nio/CharBuffer;", 1},
		{"java/nio/charset/Charset.defaultCharset()Ljava/nio/charset/Charset;", 0},
		{"java/nio/charset/Charset.displayName()Ljava/lang/String;", 0},
		{"java/nio/charset/Charset.displayName(Ljava/util/Locale;)Ljava/lang/String;", 1},
		{"java/nio/charset/Charset.encode(Ljava/lang/String;)Ljava/nio/ByteBuffer;", 1},
		{"java/nio/charset/Charset.encode(Ljava/nio/CharBuffer;)Ljava/nio/ByteBuffer;", 1},
		{"java/nio/charset/Charset.equals(Ljava/lang/Object;)Z", 1},
		{"java/nio/charset/Charset.forName(Ljava/lang/String;)Ljava/nio/charset/Charset;", 1},
		{"java/nio/charset/Charset.forName(Ljava/lang/String;Ljava/nio/charset/Charset;)Ljava/nio/charset/Charset;", 2},
		{"java/nio/charset/Charset.hashCode()I", 0},
		{"java/nio/charset/Charset.isRegistered()Z", 0},
		{"java/nio/charset/Charset.isSupported(Ljava/lang/String;)Z", 1},
		{"java/nio/charset/Charset.name()Ljava/lang/String;", 0},
		{"java/nio/charset/Charset.newDecoder()Ljava/nio/charset/CharsetDecoder;", 0},
		{"java/nio/charset/Charset.newEncoder()Ljava/nio/charset/CharsetEncoder;", 0},
		{"java/nio/charset/Charset.toString()Ljava/lang/String;", 0},
		{"java/nio/charset/StandardCharsets.<clinit>()V", 0},
	}

	if len(ghelpers.MethodSignatures) != len(checks) {
		t.Fatalf("expected %d registered methods, got %d", len(checks), len(ghelpers.MethodSignatures))
	}

	trapPtr := reflect.ValueOf(ghelpers.TrapFunction).Pointer()
	for _, c := range checks {
		gm, ok := ghelpers.MethodSignatures[c.key]
		if !ok {
			t.Fatalf("missing MethodSignatures entry for %s", c.key)
		}
		if gm.ParamSlots != c.slots {
			t.Fatalf("%s ParamSlots expected %d, got %d", c.key, c.slots, gm.ParamSlots)
		}
		if gm.GFunction == nil {
			t.Fatalf("%s GFunction expected non-nil", c.key)
		}
		if reflect.ValueOf(gm.GFunction).Pointer() == trapPtr {
			t.Fatalf("%s should not be trapped", c.key)
		}
	}
}

func TestStandardCharsetsAndCharsetBasics(t *testing.T) {
	globals.InitGlobals("test")
	standardCharsetsInited = false
	charsetClinit(nil)

	utf8 := statics.GetStaticValue(standardCharsetsClassName, "UTF_8").(*object.Object)
	if utf8 == nil {
		t.Fatalf("StandardCharsets.UTF_8 not initialized")
	}
	nameObj := charsetName([]any{utf8}).(*object.Object)
	if got := object.GoStringFromStringObject(nameObj); got != "UTF-8" {
		t.Fatalf("expected UTF-8, got %q", got)
	}

	iso := charsetForName([]any{object.StringObjectFromGoString("latin1")}).(*object.Object)
	if got := object.GoStringFromStringObject(charsetName([]any{iso}).(*object.Object)); got != "ISO-8859-1" {
		t.Fatalf("expected ISO-8859-1, got %q", got)
	}

	fallback := charsetForNameFallback([]any{object.StringObjectFromGoString("no-such-charset"), iso}).(*object.Object)
	if fallback != iso {
		t.Fatalf("expected fallback charset to be returned")
	}

	if charsetIsSupported([]any{object.StringObjectFromGoString("utf-8")}) != types.JavaBoolTrue {
		t.Fatalf("expected utf-8 to be supported")
	}
	if charsetIsSupported([]any{object.StringObjectFromGoString("no-such-charset")}) != types.JavaBoolFalse {
		t.Fatalf("expected unknown charset to be unsupported")
	}
	if charsetEquals([]any{utf8, charsetDefaultCharset(nil)}) != types.JavaBoolTrue {
		t.Fatalf("expected UTF_8 to equal defaultCharset()")
	}
}

func TestCharsetPreviouslyTrappedMethods(t *testing.T) {
	globals.InitGlobals("test")
	standardCharsetsInited = false
	codingErrorActionInited = false
	coderResultInited = false
	charsetClinit(nil)
	codingErrorActionClinit(nil)
	coderResultClinit(nil)

	utf8 := charsetForName([]any{object.StringObjectFromGoString("UTF-8")}).(*object.Object)
	ascii := charsetForName([]any{object.StringObjectFromGoString("US-ASCII")}).(*object.Object)
	iso := charsetForName([]any{object.StringObjectFromGoString("ISO-8859-1")}).(*object.Object)
	utf16 := charsetForName([]any{object.StringObjectFromGoString("UTF-16")}).(*object.Object)

	// aliases()
	aliasSetObj := charsetAliases([]any{utf8}).(*object.Object)
	hm := aliasSetObj.FieldTable["map"].Fvalue.(types.DefHashMap)
	if len(hm) < 2 {
		t.Fatalf("expected UTF-8 aliases, got %d", len(hm))
	}

	// availableCharsets()
	availMapObj := charsetAvailableCharsets(nil).(*object.Object)
	availMap := availMapObj.FieldTable["map"].Fvalue.(types.DefHashMap)
	if len(availMap) != 6 {
		t.Fatalf("expected 6 availableCharsets, got %d", len(availMap))
	}
	for _, k := range []string{"UTF-8", "US-ASCII", "ISO-8859-1", "UTF-16", "UTF-16BE", "UTF-16LE"} {
		if _, ok := availMap[k]; !ok {
			t.Fatalf("availableCharsets missing %s", k)
		}
	}

	// contains()
	if charsetContains([]any{utf8, ascii}) != types.JavaBoolTrue {
		t.Fatalf("UTF-8 should contain US-ASCII")
	}
	if charsetContains([]any{utf8, iso}) != types.JavaBoolTrue {
		t.Fatalf("UTF-8 should contain ISO-8859-1")
	}
	if charsetContains([]any{iso, ascii}) != types.JavaBoolTrue {
		t.Fatalf("ISO-8859-1 should contain US-ASCII")
	}
	if charsetContains([]any{iso, utf8}) != types.JavaBoolFalse {
		t.Fatalf("ISO-8859-1 should not contain UTF-8")
	}
	if charsetContains([]any{ascii, iso}) != types.JavaBoolFalse {
		t.Fatalf("US-ASCII should not contain ISO-8859-1")
	}
	if charsetContains([]any{ascii, object.Null}) != types.JavaBoolFalse {
		t.Fatalf("contains(null) should return false")
	}

	// newDecoder() / newEncoder()
	dec := charsetNewDecoder([]any{utf8}).(*object.Object)
	if object.GoStringFromStringPoolIndex(dec.KlassName) != charsetDecoderClassName {
		t.Fatalf("expected CharsetDecoder, got %s", object.GoStringFromStringPoolIndex(dec.KlassName))
	}
	enc := charsetNewEncoder([]any{utf8}).(*object.Object)
	if object.GoStringFromStringPoolIndex(enc.KlassName) != charsetEncoderClassName {
		t.Fatalf("expected CharsetEncoder, got %s", object.GoStringFromStringPoolIndex(enc.KlassName))
	}

	// encode(String) -> decode(ByteBuffer) round trip for UTF-8 and UTF-16
	src := "Hello, café 🌍!"
	bb := charsetEncodeString([]any{utf8, object.StringObjectFromGoString(src)}).(*object.Object)
	cb := charsetDecode([]any{utf8, bb}).(*object.Object)
	got := object.GoStringFromStringObject(charBufferToString([]any{cb}).(*object.Object))
	if got != src {
		t.Fatalf("UTF-8 round-trip mismatch: got %q, want %q", got, src)
	}
	if bufferRemaining([]any{bb}).(int64) != 0 {
		t.Fatalf("expected ByteBuffer to be fully consumed by Charset.decode")
	}

	// encode(CharBuffer) -> decode(ByteBuffer) for UTF-16
	srcCb := makeCharBufferFromGoString(src)
	bb16 := charsetEncodeCharBuffer([]any{utf16, srcCb}).(*object.Object)
	cb16 := charsetDecode([]any{utf16, bb16}).(*object.Object)
	got16 := object.GoStringFromStringObject(charBufferToString([]any{cb16}).(*object.Object))
	if got16 != src {
		t.Fatalf("UTF-16 round-trip mismatch: got %q, want %q", got16, src)
	}

	// Charset.encode replaces unmappable characters (does not throw)
	bbAscii := charsetEncodeString([]any{ascii, object.StringObjectFromGoString("AéB")}).(*object.Object)
	cbAscii := charsetDecode([]any{ascii, bbAscii}).(*object.Object)
	gotAscii := object.GoStringFromStringObject(charBufferToString([]any{cbAscii}).(*object.Object))
	if gotAscii != "A?B" {
		t.Fatalf("expected US-ASCII replacement 'A?B', got %q", gotAscii)
	}

	// Null argument checks
	if errBlk, ok := charsetDecode([]any{utf8, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for decode(null), got %#v", errBlk)
	}
	if errBlk, ok := charsetEncodeString([]any{utf8, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for encode((String)null), got %#v", errBlk)
	}
}
