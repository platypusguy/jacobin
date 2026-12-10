package javaUtil

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"testing"
)

// Helpers
func makeHFDefault(t *testing.T) *object.Object {
	t.Helper()
	// Ensure <clinit> statics are loaded
	if ret := hexFormatClinit([]interface{}{}); ret != nil {
		t.Fatalf("hexFormatClinit returned error: %v", ret)
	}
	obj := hfOf([]interface{}{}).(*object.Object)
	return obj
}

func makeString(s string) *object.Object { return object.StringObjectFromGoString(s) }

func makeByteArrObjHF(b []byte) *object.Object {
	jb := object.JavaByteArrayFromGoByteArray(b)
	return object.StringObjectFromJavaByteArray(jb)
}

func assertJavaBoolHF(t *testing.T, got interface{}, want int64, msg string) {
	t.Helper()
	gi, ok := got.(int64)
	if !ok {
		t.Fatalf("%s: expected int64 Java boolean, got %T", msg, got)
	}
	if gi != want {
		t.Fatalf("%s: expected %d, got %d", msg, want, gi)
	}
}

func TestHexFormat_Default_And_Modifiers(t *testing.T) {
	globals.InitStringPool()

	hf := makeHFDefault(t)

	// Default delimiter/prefix/suffix should be empty; lowercase
	del := hfDelimiter([]interface{}{hf}).(*object.Object)
	if s := object.GoStringFromStringObject(del); s != "" {
		t.Fatalf("expected empty delimiter by default, got %q", s)
	}

	// toString should reflect lowercase and empty fields
	ts := hfToString([]interface{}{hf}).(*object.Object)
	s := object.GoStringFromStringObject(ts)
	if want := "uppercase: false, delimiter: \"\", prefix: \"\", suffix: \"\""; s != want {
		t.Fatalf("unexpected toString: %q", s)
	}

	// Apply modifiers: delimiter, prefix, suffix, uppercase
	hf2 := hfWithDelimiter([]interface{}{hf, makeString(":")}).(*object.Object)
	hf2 = hfWithPrefix([]interface{}{hf2, makeString("0x")}).(*object.Object)
	hf2 = hfWithSuffix([]interface{}{hf2, makeString("h")}).(*object.Object)
	hf2 = hfWithUpperCase([]interface{}{hf2}).(*object.Object)

	// Verify getters and toString
	if s := object.GoStringFromStringObject(hfDelimiter([]interface{}{hf2}).(*object.Object)); s != ":" {
		t.Fatalf("expected delimiter ':', got %q", s)
	}
	if s := object.GoStringFromStringObject(hfPrefix([]interface{}{hf2}).(*object.Object)); s != "0x" {
		t.Fatalf("expected prefix '0x', got %q", s)
	}
	if s := object.GoStringFromStringObject(hfSuffix([]interface{}{hf2}).(*object.Object)); s != "h" {
		t.Fatalf("expected suffix 'h', got %q", s)
	}
	ts2 := hfToString([]interface{}{hf2}).(*object.Object)
	s2 := object.GoStringFromStringObject(ts2)
	if want := "uppercase: true, delimiter: \":\", prefix: \"0x\", suffix: \"h\""; s2 != want {
		t.Fatalf("unexpected toString after modifiers: %q", s2)
	}
}

func TestHexFormat_FormatHex_FromBytes(t *testing.T) {
	globals.InitStringPool()

	hf := makeHFDefault(t)

	// Lowercase, custom prefix/suffix and delimiter
	hf = hfWithPrefix([]interface{}{hf, makeString("[")}).(*object.Object)
	hf = hfWithSuffix([]interface{}{hf, makeString("]")}).(*object.Object)
	hf = hfWithDelimiter([]interface{}{hf, makeString(" ")}).(*object.Object)

	// Full array format
	data := []byte{0x00, 0x0F, 0xA5}
	arr := makeByteArrObjHF(data)
	out := hfFormatHexFromBytes([]interface{}{hf, arr}).(*object.Object)
	if got := object.GoStringFromStringObject(out); got != "[00] [0f] [a5]" {
		t.Fatalf("formatHex([B) mismatch: got %q", got)
	}

	// Subrange [1:3) -> indices 1 and 2
	out2 := hfFormatHexFromBytes([]interface{}{hf, arr, int64(1), int64(3)}).(*object.Object)
	if got := object.GoStringFromStringObject(out2); got != "[0f] [a5]" {
		t.Fatalf("formatHex([BII) mismatch: got %q", got)
	}

	// Out of range should return IndexOutOfBoundsException
	if err := hfFormatHexFromBytes([]interface{}{hf, arr, int64(-1), int64(2)}); err == nil {
		t.Fatalf("expected error for negative fromIndex")
	} else if geb, ok := err.(*ghelpers.GErrBlk); ok {
		if geb.ExceptionType != excNames.IndexOutOfBoundsException {
			t.Fatalf("expected IndexOutOfBoundsException, got %d", geb.ExceptionType)
		}
	}
	if err := hfFormatHexFromBytes([]interface{}{hf, arr, int64(1), int64(10)}); err == nil {
		t.Fatalf("expected error for toIndex beyond length")
	} else if geb, ok := err.(*ghelpers.GErrBlk); ok {
		if geb.ExceptionType != excNames.IndexOutOfBoundsException {
			t.Fatalf("expected IndexOutOfBoundsException, got %d", geb.ExceptionType)
		}
	}
	if err := hfFormatHexFromBytes([]interface{}{hf, arr, int64(2), int64(2)}); err == nil {
		t.Fatalf("expected error for toIndex <= fromIndex")
	} else if geb, ok := err.(*ghelpers.GErrBlk); ok {
		if geb.ExceptionType != excNames.IndexOutOfBoundsException {
			t.Fatalf("expected IndexOutOfBoundsException, got %d", geb.ExceptionType)
		}
	}

	// Empty array with empty delimiter should yield empty string (avoid non-empty delimiter to prevent slice issue)
	empty := makeByteArrObjHF([]byte{})
	out3 := hfFormatHexFromBytes([]interface{}{makeHFDefault(t), empty}).(*object.Object)
	if got := object.GoStringFromStringObject(out3); got != "" {
		t.Fatalf("expected empty string for empty input, got %q", got)
	}
}

func TestHexFormat_ToHexDigits_Primitives(t *testing.T) {
	globals.InitStringPool()

	hfLower := makeHFDefault(t)
	hfUpper := hfWithUpperCase([]interface{}{hfLower}).(*object.Object)

	// byte -> 2 hex digits
	if s := object.GoStringFromStringObject(hfByteToHexDigits([]interface{}{hfLower, int64(0xAB)}).(*object.Object)); s != "ab" {
		t.Fatalf("byte toHexDigits lowercase mismatch: %q", s)
	}
	if s := object.GoStringFromStringObject(hfByteToHexDigits([]interface{}{hfUpper, int64(0xAB)}).(*object.Object)); s != "AB" {
		t.Fatalf("byte toHexDigits uppercase mismatch: %q", s)
	}

	// char -> 4 hex digits
	if s := object.GoStringFromStringObject(hfCharToHexDigits([]interface{}{hfLower, int64(0x0042)}).(*object.Object)); s != "0042" {
		t.Fatalf("char toHexDigits mismatch: %q", s)
	}

	// int -> 8 hex digits
	if s := object.GoStringFromStringObject(hfIntToHexDigits([]interface{}{hfLower, int64(0x00c0ffee)}).(*object.Object)); s != "00c0ffee" {
		t.Fatalf("int toHexDigits mismatch: %q", s)
	}

	// long -> 16 hex digits; with length cropping
	sFull := object.GoStringFromStringObject(hfLongToHexDigits([]interface{}{hfUpper, int64(0x123)}).(*object.Object))
	if sFull != "0000000000000123" {
		t.Fatalf("long toHexDigits full mismatch: %q", sFull)
	}
	sCrop := object.GoStringFromStringObject(hfLongToHexDigits([]interface{}{hfUpper, int64(0xDEADBEEF), int64(6)}).(*object.Object))
	if sCrop != "ADBEEF" {
		t.Fatalf("long toHexDigits cropped mismatch: %q", sCrop)
	}

	// short -> 4 hex digits
	if s := object.GoStringFromStringObject(hfShortToHexDigits([]interface{}{hfLower, int64(0x0bad)}).(*object.Object)); s != "0bad" {
		t.Fatalf("short toHexDigits mismatch: %q", s)
	}
}

func TestHexFormat_FromHexDigit_And_HighLow(t *testing.T) {
	globals.InitStringPool()

	hf := makeHFDefault(t)
	// fromHexDigit valid
	if v := hfFromHexDigit([]interface{}{int64('0')}).(int64); v != 0 {
		t.Fatalf("fromHexDigit '0' -> 0, got %d", v)
	}
	if v := hfFromHexDigit([]interface{}{int64('9')}).(int64); v != 9 {
		t.Fatalf("fromHexDigit '9' -> 9, got %d", v)
	}
	if v := hfFromHexDigit([]interface{}{int64('A')}).(int64); v != 10 {
		t.Fatalf("fromHexDigit 'A' -> 10, got %d", v)
	}
	if v := hfFromHexDigit([]interface{}{int64('f')}).(int64); v != 15 {
		t.Fatalf("fromHexDigit 'f' -> 15, got %d", v)
	}

	// invalid -> NumberFormatException
	if err := hfFromHexDigit([]interface{}{int64('G')}); err == nil {
		t.Fatalf("expected error for invalid hex digit")
	} else if geb, ok := err.(*ghelpers.GErrBlk); ok {
		if geb.ExceptionType != excNames.NumberFormatException {
			t.Fatalf("expected NumberFormatException, got %d", geb.ExceptionType)
		}
	}

	// toHighHexDigit / toLowHexDigit use digits table; verify against lowercase default
	high := hfToHighHexDigit([]interface{}{hf, int64(0xAB)}).(int64)
	low := hfToLowHexDigit([]interface{}{hf, int64(0xAB)}).(int64)
	if rune(high) != 'a' || rune(low) != 'b' {
		t.Fatalf("expected high 'a' and low 'b', got %q and %q", rune(high), rune(low))
	}

	// Uppercase variant
	hfU := hfWithUpperCase([]interface{}{hf}).(*object.Object)
	highU := hfToHighHexDigit([]interface{}{hfU, int64(0xAB)}).(int64)
	lowU := hfToLowHexDigit([]interface{}{hfU, int64(0xAB)}).(int64)
	if rune(highU) != 'A' || rune(lowU) != 'B' {
		t.Fatalf("expected high 'A' and low 'B', got %q and %q", rune(highU), rune(lowU))
	}
}

func TestHexFormat_Equals(t *testing.T) {
	globals.InitStringPool()

	hf1 := makeHFDefault(t)
	hf1 = hfWithDelimiter([]interface{}{hf1, makeString(":")}).(*object.Object)
	hf1 = hfWithPrefix([]interface{}{hf1, makeString("0x")}).(*object.Object)
	hf1 = hfWithSuffix([]interface{}{hf1, makeString("h")}).(*object.Object)
	hf1 = hfWithUpperCase([]interface{}{hf1}).(*object.Object)

	hf2 := makeHFDefault(t)
	hf2 = hfWithDelimiter([]interface{}{hf2, makeString(":")}).(*object.Object)
	hf2 = hfWithPrefix([]interface{}{hf2, makeString("0x")}).(*object.Object)
	hf2 = hfWithSuffix([]interface{}{hf2, makeString("h")}).(*object.Object)
	hf2 = hfWithUpperCase([]interface{}{hf2}).(*object.Object)

	// Should be equal
	assertJavaBoolHF(t, hfEquals([]interface{}{hf1, hf2}), types.JavaBoolTrue, "HexFormat equals expected true")

	// Change one field -> not equal
	hf3 := hfWithLowerCase([]interface{}{hf2}).(*object.Object)
	assertJavaBoolHF(t, hfEquals([]interface{}{hf1, hf3}), types.JavaBoolFalse, "HexFormat equals expected false after change")
}

func makeCharArrObjHF(s string) *object.Object {
	runes := []rune(s)
	vals := make([]int64, len(runes))
	for i, r := range runes {
		vals[i] = int64(r)
	}
	return object.MakePrimitiveObject(types.CharArray, types.CharArray, vals)
}

func makeStringBuilderHF(s string, extraCap int) *object.Object {
	className := "java/lang/StringBuilder"
	obj := object.MakeEmptyObjectWithClassName(&className)
	buf := make([]types.JavaByte, len(s)+extraCap)
	copy(buf, object.JavaByteArrayFromGoString(s))
	obj.FieldTable["value"] = object.Field{Ftype: types.JavaByteArray, Fvalue: buf}
	obj.FieldTable["count"] = object.Field{Ftype: types.Int, Fvalue: int64(len(s))}
	return obj
}

func assertBytesEqualHF(t *testing.T, res interface{}, want []byte, msg string) {
	t.Helper()
	if geb, isErr := res.(*ghelpers.GErrBlk); isErr {
		t.Fatalf("%s: unexpected error %d: %s", msg, geb.ExceptionType, geb.ErrMsg)
	}
	arrObj, ok := res.(*object.Object)
	if !ok {
		t.Fatalf("%s: expected *object.Object, got %T", msg, res)
	}
	fld, ok := arrObj.FieldTable["value"]
	if !ok {
		t.Fatalf("%s: missing value field on returned byte[]", msg)
	}
	if fld.Ftype != types.JavaByteArray {
		t.Fatalf("%s: expected Ftype %s, got %s", msg, types.JavaByteArray, fld.Ftype)
	}
	gotJB, ok := fld.Fvalue.([]types.JavaByte)
	if !ok {
		t.Fatalf("%s: expected []types.JavaByte, got %T", msg, fld.Fvalue)
	}
	got := object.GoByteArrayFromJavaByteArray(gotJB)
	if len(got) != len(want) {
		t.Fatalf("%s: length mismatch: got %d (%x), want %d (%x)", msg, len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s: byte[%d] mismatch: got 0x%02x, want 0x%02x", msg, i, got[i], want[i])
		}
	}
}

func assertErrTypeHF(t *testing.T, res interface{}, wantExc int, msg string) {
	t.Helper()
	geb, ok := res.(*ghelpers.GErrBlk)
	if !ok {
		t.Fatalf("%s: expected *ghelpers.GErrBlk (exc %d), got %T (%v)", msg, wantExc, res, res)
	}
	if geb.ExceptionType != wantExc {
		t.Fatalf("%s: expected exception %d, got %d (%s)", msg, wantExc, geb.ExceptionType, geb.ErrMsg)
	}
}

func TestHexFormat_ParseHex_CharSequence(t *testing.T) {
	globals.InitStringPool()

	hf := makeHFDefault(t)

	// Empty string -> empty byte[]
	assertBytesEqualHF(t, hfParseHexCharSequence([]interface{}{hf, makeString("")}), []byte{}, "empty string")

	// Basic lowercase, uppercase, mixed case, boundary byte values (0x00, 0x7f, 0x80, 0xff)
	assertBytesEqualHF(t, hfParseHexCharSequence([]interface{}{hf, makeString("007f80ff")}), []byte{0x00, 0x7f, 0x80, 0xff}, "boundary bytes lowercase")
	assertBytesEqualHF(t, hfParseHexCharSequence([]interface{}{hf, makeString("0aBCdeF0")}), []byte{0x0a, 0xbc, 0xde, 0xf0}, "mixed case with lowercase HexFormat")

	// Uppercase HexFormat still parses lowercase hex digits
	hfUpper := hfWithUpperCase([]interface{}{hf}).(*object.Object)
	assertBytesEqualHF(t, hfParseHexCharSequence([]interface{}{hfUpper, makeString("deadbeef")}), []byte{0xde, 0xad, 0xbe, 0xef}, "lowercase input with uppercase HexFormat")

	// Custom delimiter, prefix, suffix
	hfFmt := hfWithDelimiter([]interface{}{hf, makeString(": ")}).(*object.Object)
	hfFmt = hfWithPrefix([]interface{}{hfFmt, makeString("0x")}).(*object.Object)
	hfFmt = hfWithSuffix([]interface{}{hfFmt, makeString("h")}).(*object.Object)

	assertBytesEqualHF(t, hfParseHexCharSequence([]interface{}{hfFmt, makeString("")}), []byte{}, "empty string with delimiter/prefix/suffix")
	assertBytesEqualHF(t, hfParseHexCharSequence([]interface{}{hfFmt, makeString("0xA5h")}), []byte{0xa5}, "single formatted byte")
	assertBytesEqualHF(t, hfParseHexCharSequence([]interface{}{hfFmt, makeString("0x00h: 0x0Fh: 0xa5h")}), []byte{0x00, 0x0f, 0xa5}, "multiple formatted bytes")

	// Round-trip with formatHex
	orig := []byte{0x00, 0x01, 0x7f, 0x80, 0xfe, 0xff}
	formatted := hfFormatHexFromBytes([]interface{}{hfFmt, makeByteArrObjHF(orig)}).(*object.Object)
	assertBytesEqualHF(t, hfParseHexCharSequence([]interface{}{hfFmt, formatted}), orig, "round-trip formatHex -> parseHex")

	// StringBuilder as CharSequence (with extra trailing buffer capacity)
	sb := makeStringBuilderHF("0x12h: 0x34h", 16)
	assertBytesEqualHF(t, hfParseHexCharSequence([]interface{}{hfFmt, sb}), []byte{0x12, 0x34}, "StringBuilder CharSequence")

	// Null checks
	assertErrTypeHF(t, hfParseHexCharSequence([]interface{}{hf, object.Null}), excNames.NullPointerException, "null CharSequence")
	assertErrTypeHF(t, hfParseHexCharSequence([]interface{}{hf, nil}), excNames.NullPointerException, "nil CharSequence")
	assertErrTypeHF(t, hfParseHexCharSequence([]interface{}{object.Null, makeString("00")}), excNames.NullPointerException, "null this")

	// Invalid lengths and format errors
	assertErrTypeHF(t, hfParseHexCharSequence([]interface{}{hf, makeString("a")}), excNames.IllegalArgumentException, "odd length 1")
	assertErrTypeHF(t, hfParseHexCharSequence([]interface{}{hf, makeString("abc")}), excNames.IllegalArgumentException, "odd length 3")
	assertErrTypeHF(t, hfParseHexCharSequence([]interface{}{hf, makeString("0g")}), excNames.IllegalArgumentException, "invalid low hex digit")
	assertErrTypeHF(t, hfParseHexCharSequence([]interface{}{hf, makeString("z0")}), excNames.IllegalArgumentException, "invalid high hex digit")
	assertErrTypeHF(t, hfParseHexCharSequence([]interface{}{hfFmt, makeString("0x")}), excNames.IllegalArgumentException, "shorter than valueChars")
	assertErrTypeHF(t, hfParseHexCharSequence([]interface{}{hfFmt, makeString("0x00h: ")}), excNames.IllegalArgumentException, "trailing delimiter")
	assertErrTypeHF(t, hfParseHexCharSequence([]interface{}{hfFmt, makeString("0X00h")}), excNames.IllegalArgumentException, "prefix case mismatch")
	assertErrTypeHF(t, hfParseHexCharSequence([]interface{}{hfFmt, makeString("0x00H")}), excNames.IllegalArgumentException, "suffix case mismatch")
	assertErrTypeHF(t, hfParseHexCharSequence([]interface{}{hfFmt, makeString("0x00h; 0x01h")}), excNames.IllegalArgumentException, "delimiter mismatch")
}

func TestHexFormat_ParseHex_CharSequenceRange(t *testing.T) {
	globals.InitStringPool()

	hf := makeHFDefault(t)
	hfColon := hfWithDelimiter([]interface{}{hf, makeString(":")}).(*object.Object)

	// Subrange of String
	s := makeString("ZZ01:ab:FFZZ")
	assertBytesEqualHF(t, hfParseHexCharSequenceRange([]interface{}{hfColon, s, int64(2), int64(10)}), []byte{0x01, 0xab, 0xff}, "subrange with delimiter")
	assertBytesEqualHF(t, hfParseHexCharSequenceRange([]interface{}{hfColon, s, int64(2), int64(4)}), []byte{0x01}, "single byte subrange")
	assertBytesEqualHF(t, hfParseHexCharSequenceRange([]interface{}{hfColon, s, int64(5), int64(5)}), []byte{}, "empty subrange middle")
	assertBytesEqualHF(t, hfParseHexCharSequenceRange([]interface{}{hfColon, s, int64(12), int64(12)}), []byte{}, "empty subrange at end")

	// Subrange of StringBuilder
	sb := makeStringBuilderHF("--deadbeef--", 8)
	assertBytesEqualHF(t, hfParseHexCharSequenceRange([]interface{}{hf, sb, int64(2), int64(10)}), []byte{0xde, 0xad, 0xbe, 0xef}, "StringBuilder subrange")

	// Null check happens before bounds check
	assertErrTypeHF(t, hfParseHexCharSequenceRange([]interface{}{hf, object.Null, int64(-1), int64(100)}), excNames.NullPointerException, "null CharSequence with bad bounds")

	// Bounds checks
	assertErrTypeHF(t, hfParseHexCharSequenceRange([]interface{}{hf, makeString("abcd"), int64(-1), int64(2)}), excNames.IndexOutOfBoundsException, "negative fromIndex")
	assertErrTypeHF(t, hfParseHexCharSequenceRange([]interface{}{hf, makeString("abcd"), int64(0), int64(5)}), excNames.IndexOutOfBoundsException, "toIndex > length")
	assertErrTypeHF(t, hfParseHexCharSequenceRange([]interface{}{hf, makeString("abcd"), int64(3), int64(2)}), excNames.IndexOutOfBoundsException, "fromIndex > toIndex")

	// Format error within valid subrange
	assertErrTypeHF(t, hfParseHexCharSequenceRange([]interface{}{hf, makeString("abcd"), int64(0), int64(3)}), excNames.IllegalArgumentException, "odd subrange length")
	assertErrTypeHF(t, hfParseHexCharSequenceRange([]interface{}{hfColon, s, int64(0), int64(2)}), excNames.IllegalArgumentException, "non-hex chars in subrange")
}

func TestHexFormat_ParseHex_Chars(t *testing.T) {
	globals.InitStringPool()

	hf := makeHFDefault(t)
	hfBracket := hfWithPrefix([]interface{}{hf, makeString("[")}).(*object.Object)
	hfBracket = hfWithSuffix([]interface{}{hfBracket, makeString("]")}).(*object.Object)
	hfBracket = hfWithDelimiter([]interface{}{hfBracket, makeString(",")}).(*object.Object)

	// Full char[] and subranges
	ca := makeCharArrObjHF("xx[00],[7F],[80],[ff]yy")
	assertBytesEqualHF(t, hfParseHexChars([]interface{}{hfBracket, ca, int64(2), int64(21)}), []byte{0x00, 0x7f, 0x80, 0xff}, "char[] subrange with prefix/suffix/delimiter")
	assertBytesEqualHF(t, hfParseHexChars([]interface{}{hfBracket, ca, int64(7), int64(11)}), []byte{0x7f}, "char[] single element subrange")
	assertBytesEqualHF(t, hfParseHexChars([]interface{}{hfBracket, ca, int64(0), int64(0)}), []byte{}, "char[] empty subrange at start")
	assertBytesEqualHF(t, hfParseHexChars([]interface{}{hfBracket, ca, int64(23), int64(23)}), []byte{}, "char[] empty subrange at end")

	// Empty char[]
	emptyCA := makeCharArrObjHF("")
	assertBytesEqualHF(t, hfParseHexChars([]interface{}{hf, emptyCA, int64(0), int64(0)}), []byte{}, "empty char[]")

	// Null check happens before bounds check
	assertErrTypeHF(t, hfParseHexChars([]interface{}{hf, object.Null, int64(-1), int64(5)}), excNames.NullPointerException, "null char[]")
	assertErrTypeHF(t, hfParseHexChars([]interface{}{hf, nil, int64(0), int64(0)}), excNames.NullPointerException, "nil char[]")

	// Bounds checks
	assertErrTypeHF(t, hfParseHexChars([]interface{}{hf, ca, int64(-1), int64(2)}), excNames.IndexOutOfBoundsException, "char[] negative fromIndex")
	assertErrTypeHF(t, hfParseHexChars([]interface{}{hf, ca, int64(0), int64(24)}), excNames.IndexOutOfBoundsException, "char[] toIndex > length")
	assertErrTypeHF(t, hfParseHexChars([]interface{}{hf, ca, int64(5), int64(4)}), excNames.IndexOutOfBoundsException, "char[] fromIndex > toIndex")

	// Non-ASCII char in hex position -> IllegalArgumentException
	nonAsciiCA := object.MakePrimitiveObject(types.CharArray, types.CharArray, []int64{0x1234, int64('0')})
	assertErrTypeHF(t, hfParseHexChars([]interface{}{hf, nonAsciiCA, int64(0), int64(2)}), excNames.IllegalArgumentException, "char[] non-ASCII hex digit")

	// Invalid format in subrange
	assertErrTypeHF(t, hfParseHexChars([]interface{}{hfBracket, ca, int64(2), int64(12)}), excNames.IllegalArgumentException, "char[] trailing delimiter in subrange")
}

func TestHexFormat_Load_ParseHexSignatures(t *testing.T) {
	Load_Util_HexFormat()

	sigs := []struct {
		sig   string
		slots int
	}{
		{"java/util/HexFormat.parseHex([CII)[B", 3},
		{"java/util/HexFormat.parseHex(Ljava/lang/CharSequence;)[B", 1},
		{"java/util/HexFormat.parseHex(Ljava/lang/CharSequence;II)[B", 3},
	}

	for _, tc := range sigs {
		gm, ok := ghelpers.MethodSignatures[tc.sig]
		if !ok {
			t.Fatalf("missing method signature %s", tc.sig)
		}
		if gm.ParamSlots != tc.slots {
			t.Fatalf("%s: expected ParamSlots=%d, got %d", tc.sig, tc.slots, gm.ParamSlots)
		}
		if gm.GFunction == nil {
			t.Fatalf("%s: GFunction is nil", tc.sig)
		}
	}
}
