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
	"jacobin/src/object"
	"jacobin/src/statics"
	"jacobin/src/types"
	"strings"
	"sync"
)

const (
	charsetClassName          = "java/nio/charset/Charset"
	standardCharsetsClassName = "java/nio/charset/StandardCharsets"
)

var (
	standardCharsetsMu     sync.Mutex
	standardCharsetsInited bool
	standardCharsetMap     map[string]*object.Object
)

var standardCharsetOrder = []string{
	"ISO-8859-1",
	"US-ASCII",
	"UTF-16",
	"UTF-16BE",
	"UTF-16LE",
	"UTF-8",
}

var standardCharsetAliases = map[string][]string{
	"UTF-8": {
		"UTF8", "unicode-1-1-utf-8",
	},
	"US-ASCII": {
		"ANSI_X3.4-1968", "cp367", "csASCII", "iso-ir-6", "ASCII",
		"iso_646.irv:1983", "ANSI_X3.4-1986", "ascii7", "default",
		"ISO_646.irv:1991", "ISO646-US", "IBM367", "646", "us",
	},
	"ISO-8859-1": {
		"819", "ISO8859-1", "l1", "ISO_8859-1:1987", "ISO_8859-1",
		"8859_1", "iso-ir-100", "latin1", "cp819", "ISO8859_1",
		"IBM819", "ISO_8859_1", "IBM-819", "csISOLatin1",
	},
	"UTF-16BE": {
		"UTF_16BE", "ISO-10646-UCS-2", "X-UTF-16BE", "UnicodeBigUnmarked",
	},
	"UTF-16LE": {
		"UTF_16LE", "X-UTF-16LE", "UnicodeLittleUnmarked",
	},
	"UTF-16": {
		"UTF_16", "unicode", "utf16", "UnicodeBig",
	},
}

// canonicalCharsetName maps common charset names and aliases to canonical JDK names.
func canonicalCharsetName(name string) (string, bool) {
	switch strings.ToUpper(strings.TrimSpace(name)) {
	case "UTF-8", "UTF8", "UNICODE-1-1-UTF-8":
		return "UTF-8", true
	case "US-ASCII", "ASCII", "ANSI_X3.4-1968", "ANSI_X3.4-1986", "ISO646-US", "UTF-7-ASCII",
		"CP367", "IBM367", "US", "CSASCII", "ISO-IR-6", "ISO_646.IRV:1983", "ISO_646.IRV:1991",
		"ASCII7", "DEFAULT", "646":
		return "US-ASCII", true
	case "ISO-8859-1", "ISO8859-1", "ISO8859_1", "ISO_8859-1", "ISO_8859_1", "ISO_8859-1:1987",
		"LATIN1", "L1", "8859_1", "819", "CP819", "IBM819", "IBM-819", "ISO-IR-100", "CSISOLATIN1":
		return "ISO-8859-1", true
	case "UTF-16BE", "UTF16BE", "UTF_16BE", "UNICODEBIGUNMARKED", "ISO-10646-UCS-2", "X-UTF-16BE":
		return "UTF-16BE", true
	case "UTF-16LE", "UTF16LE", "UTF_16LE", "UNICODELITTLEUNMARKED", "X-UTF-16LE":
		return "UTF-16LE", true
	case "UTF-16", "UTF16", "UTF_16", "UNICODE", "UNICODEBIG":
		return "UTF-16", true
	default:
		return "", false
	}
}

func makeCharsetObject(canonicalName string) *object.Object {
	cls := charsetClassName
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable["name"] = object.Field{
		Ftype:  types.StringClassRef,
		Fvalue: object.StringObjectFromGoString(canonicalName),
	}
	return obj
}

func ensureStandardCharsetsInited() {
	standardCharsetsMu.Lock()
	defer standardCharsetsMu.Unlock()
	if standardCharsetsInited {
		return
	}
	standardCharsetMap = make(map[string]*object.Object, 6)
	defs := []struct {
		fieldName     string
		canonicalName string
	}{
		{"US_ASCII", "US-ASCII"},
		{"ISO_8859_1", "ISO-8859-1"},
		{"UTF_8", "UTF-8"},
		{"UTF_16BE", "UTF-16BE"},
		{"UTF_16LE", "UTF-16LE"},
		{"UTF_16", "UTF-16"},
	}
	for _, d := range defs {
		csObj := makeCharsetObject(d.canonicalName)
		standardCharsetMap[d.canonicalName] = csObj
		_ = statics.AddStatic(standardCharsetsClassName+"."+d.fieldName, statics.Static{
			Type:  "L" + charsetClassName + ";",
			Value: csObj,
		})
	}
	standardCharsetsInited = true
}

func getCharsetName(obj *object.Object) (string, bool) {
	if obj == nil || object.IsNull(obj) || obj.FieldTable == nil {
		return "", false
	}
	fld, ok := obj.FieldTable["name"]
	if !ok {
		return "", false
	}
	sObj, ok := fld.Fvalue.(*object.Object)
	if !ok || sObj == nil || !object.IsStringObject(sObj) {
		return "", false
	}
	return object.GoStringFromStringObject(sObj), true
}

func Load_Nio_Charset_Charset() {

	ghelpers.MethodSignatures["java/nio/charset/Charset.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  charsetClinit,
		}

	ghelpers.MethodSignatures["java/nio/charset/Charset.<init>(Ljava/lang/String;[Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  charsetInit,
		}

	ghelpers.MethodSignatures["java/nio/charset/Charset.aliases()Ljava/util/Set;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  charsetAliases,
		}

	ghelpers.MethodSignatures["java/nio/charset/Charset.availableCharsets()Ljava/util/SortedMap;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  charsetAvailableCharsets,
		}

	ghelpers.MethodSignatures["java/nio/charset/Charset.canEncode()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  charsetCanEncode,
		}

	ghelpers.MethodSignatures["java/nio/charset/Charset.compareTo(Ljava/nio/charset/Charset;)I"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  charsetCompareTo,
		}

	ghelpers.MethodSignatures["java/nio/charset/Charset.compareTo(Ljava/lang/Object;)I"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  charsetCompareTo,
		}

	ghelpers.MethodSignatures["java/nio/charset/Charset.contains(Ljava/nio/charset/Charset;)Z"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  charsetContains,
		}

	ghelpers.MethodSignatures["java/nio/charset/Charset.decode(Ljava/nio/ByteBuffer;)Ljava/nio/CharBuffer;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  charsetDecode,
		}

	ghelpers.MethodSignatures["java/nio/charset/Charset.defaultCharset()Ljava/nio/charset/Charset;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  charsetDefaultCharset,
		}

	ghelpers.MethodSignatures["java/nio/charset/Charset.displayName()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  charsetName,
		}

	ghelpers.MethodSignatures["java/nio/charset/Charset.displayName(Ljava/util/Locale;)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  charsetName,
		}

	ghelpers.MethodSignatures["java/nio/charset/Charset.encode(Ljava/lang/String;)Ljava/nio/ByteBuffer;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  charsetEncodeString,
		}

	ghelpers.MethodSignatures["java/nio/charset/Charset.encode(Ljava/nio/CharBuffer;)Ljava/nio/ByteBuffer;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  charsetEncodeCharBuffer,
		}

	ghelpers.MethodSignatures["java/nio/charset/Charset.equals(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  charsetEquals,
		}

	ghelpers.MethodSignatures["java/nio/charset/Charset.forName(Ljava/lang/String;)Ljava/nio/charset/Charset;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  charsetForName,
		}

	ghelpers.MethodSignatures["java/nio/charset/Charset.forName(Ljava/lang/String;Ljava/nio/charset/Charset;)Ljava/nio/charset/Charset;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  charsetForNameFallback,
		}

	ghelpers.MethodSignatures["java/nio/charset/Charset.hashCode()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  charsetHashCode,
		}

	ghelpers.MethodSignatures["java/nio/charset/Charset.isRegistered()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  charsetIsRegistered,
		}

	ghelpers.MethodSignatures["java/nio/charset/Charset.isSupported(Ljava/lang/String;)Z"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  charsetIsSupported,
		}

	ghelpers.MethodSignatures["java/nio/charset/Charset.name()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  charsetName,
		}

	ghelpers.MethodSignatures["java/nio/charset/Charset.newDecoder()Ljava/nio/charset/CharsetDecoder;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  charsetNewDecoder,
		}

	ghelpers.MethodSignatures["java/nio/charset/Charset.newEncoder()Ljava/nio/charset/CharsetEncoder;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  charsetNewEncoder,
		}

	ghelpers.MethodSignatures["java/nio/charset/Charset.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  charsetName,
		}

	ghelpers.MethodSignatures["java/nio/charset/StandardCharsets.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  charsetClinit,
		}
}

func charsetClinit([]any) any {
	ensureStandardCharsetsInited()
	return nil
}

func charsetInit(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Charset.<init>: null receiver")
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Charset.<init>: invalid receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Charset.<init>: null canonical name")
	}
	nameObj, ok := params[1].(*object.Object)
	if !ok || !object.IsStringObject(nameObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Charset.<init>: invalid canonical name")
	}
	name := object.GoStringFromStringObject(nameObj)
	if strings.TrimSpace(name) == "" {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Charset.<init>: empty canonical name")
	}
	self.FieldTable["name"] = object.Field{
		Ftype:  types.StringClassRef,
		Fvalue: nameObj,
	}
	if params[2] != nil && !object.IsNull(params[2]) {
		if arrObj, ok := params[2].(*object.Object); ok {
			if fld, ok := arrObj.FieldTable["value"]; ok {
				if elems, ok := fld.Fvalue.([]*object.Object); ok {
					aliases := make([]string, 0, len(elems))
					for _, el := range elems {
						if el != nil && !object.IsNull(el) && object.IsStringObject(el) {
							aliases = append(aliases, object.GoStringFromStringObject(el))
						}
					}
					self.FieldTable["$aliases"] = object.Field{
						Ftype:  types.Ref,
						Fvalue: aliases,
					}
				}
			}
		}
	}
	return nil
}

func charsetDefaultCharset([]any) any {
	ensureStandardCharsetsInited()
	return standardCharsetMap["UTF-8"]
}

func charsetForName(params []any) any {
	ensureStandardCharsetsInited()
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Charset.forName: charset name is null")
	}
	strObj, ok := params[0].(*object.Object)
	if !ok || !object.IsStringObject(strObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Charset.forName: charset name is not a String")
	}
	raw := object.GoStringFromStringObject(strObj)
	if strings.TrimSpace(raw) == "" {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Charset.forName: empty charset name")
	}
	canonical, ok := canonicalCharsetName(raw)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("Charset.forName: unsupported charset %q", raw))
	}
	return standardCharsetMap[canonical]
}

func charsetForNameFallback(params []any) any {
	ensureStandardCharsetsInited()
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Charset.forName: charset name is null")
	}
	strObj, ok := params[0].(*object.Object)
	if !ok || !object.IsStringObject(strObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Charset.forName: charset name is not a String")
	}
	raw := object.GoStringFromStringObject(strObj)
	if canonical, ok := canonicalCharsetName(raw); ok {
		return standardCharsetMap[canonical]
	}
	if params[1] == nil {
		return object.Null
	}
	return params[1]
}

func charsetIsSupported(params []any) any {
	ensureStandardCharsetsInited()
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Charset.isSupported: charset name is null")
	}
	strObj, ok := params[0].(*object.Object)
	if !ok || !object.IsStringObject(strObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Charset.isSupported: charset name is not a String")
	}
	raw := object.GoStringFromStringObject(strObj)
	if strings.TrimSpace(raw) == "" {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Charset.isSupported: empty charset name")
	}
	if _, ok := canonicalCharsetName(raw); ok {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func charsetAliases(params []any) any {
	ensureStandardCharsetsInited()
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Charset.aliases: null receiver")
	}
	obj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Charset.aliases: invalid receiver")
	}
	if fld, ok := obj.FieldTable["$aliases"]; ok {
		if customAliases, ok := fld.Fvalue.([]string); ok {
			return ghelpers.CreateStringSet(customAliases)
		}
	}
	name, ok := getCharsetName(obj)
	if !ok {
		return ghelpers.CreateEmptySet()
	}
	if aliases, ok := standardCharsetAliases[name]; ok {
		return ghelpers.CreateStringSet(aliases)
	}
	return ghelpers.CreateEmptySet()
}

func charsetAvailableCharsets([]any) any {
	ensureStandardCharsetsInited()
	mapClassName := "java/util/HashMap"
	mapObj := object.MakeEmptyObjectWithClassName(&mapClassName)
	hm := make(types.DefHashMap, len(standardCharsetOrder))
	for _, name := range standardCharsetOrder {
		hm[name] = standardCharsetMap[name]
	}
	mapObj.FieldTable["map"] = object.Field{
		Ftype:  types.Ref,
		Fvalue: hm,
	}
	return mapObj
}

func charsetContains(params []any) any {
	ensureStandardCharsetsInited()
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Charset.contains: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return types.JavaBoolFalse
	}
	self, ok1 := params[0].(*object.Object)
	other, ok2 := params[1].(*object.Object)
	if !ok1 || !ok2 {
		return types.JavaBoolFalse
	}
	n1, ok1 := getCharsetName(self)
	n2, ok2 := getCharsetName(other)
	if !ok1 || !ok2 {
		return types.JavaBoolFalse
	}
	if strings.EqualFold(n1, n2) {
		return types.JavaBoolTrue
	}
	switch n1 {
	case "UTF-8", "UTF-16", "UTF-16BE", "UTF-16LE":
		switch n2 {
		case "US-ASCII", "ISO-8859-1", "UTF-8", "UTF-16", "UTF-16BE", "UTF-16LE":
			return types.JavaBoolTrue
		}
	case "ISO-8859-1":
		if n2 == "US-ASCII" {
			return types.JavaBoolTrue
		}
	}
	return types.JavaBoolFalse
}

func charsetNewDecoder(params []any) any {
	ensureStandardCharsetsInited()
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Charset.newDecoder: null receiver")
	}
	obj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Charset.newDecoder: invalid receiver")
	}
	return makeCharsetDecoderForCharset(obj)
}

func charsetNewEncoder(params []any) any {
	ensureStandardCharsetsInited()
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Charset.newEncoder: null receiver")
	}
	obj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Charset.newEncoder: invalid receiver")
	}
	return makeCharsetEncoderForCharset(obj)
}

func charsetDecode(params []any) any {
	ensureStandardCharsetsInited()
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Charset.decode: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Charset.decode: null ByteBuffer")
	}
	csObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Charset.decode: invalid receiver")
	}
	dec := makeCharsetDecoderForCharset(csObj)
	replaceAction := getCodingErrorActionReplace()
	charsetDecoderOnMalformedInput([]any{dec, replaceAction})
	charsetDecoderOnUnmappableCharacter([]any{dec, replaceAction})
	return charsetDecoderDecodeOneShot([]any{dec, params[1]})
}

func charsetEncodeCharBuffer(params []any) any {
	ensureStandardCharsetsInited()
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Charset.encode(CharBuffer): null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Charset.encode(CharBuffer): null CharBuffer")
	}
	csObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Charset.encode(CharBuffer): invalid receiver")
	}
	enc := makeCharsetEncoderForCharset(csObj)
	replaceAction := getCodingErrorActionReplace()
	charsetEncoderOnMalformedInput([]any{enc, replaceAction})
	charsetEncoderOnUnmappableCharacter([]any{enc, replaceAction})
	return charsetEncoderEncodeOneShot([]any{enc, params[1]})
}

func charsetEncodeString(params []any) any {
	ensureStandardCharsetsInited()
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Charset.encode(String): null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Charset.encode(String): null String")
	}
	strObj, ok := params[1].(*object.Object)
	if !ok || !object.IsStringObject(strObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Charset.encode(String): invalid String")
	}
	cb := makeCharBufferFromGoString(object.GoStringFromStringObject(strObj))
	return charsetEncodeCharBuffer([]any{params[0], cb})
}

func charsetName(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Charset.name: null receiver")
	}
	obj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Charset.name: invalid receiver")
	}
	name, ok := getCharsetName(obj)
	if !ok {
		return object.StringObjectFromGoString("UTF-8")
	}
	return object.StringObjectFromGoString(name)
}

func charsetCanEncode(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Charset.canEncode: null receiver")
	}
	return types.JavaBoolTrue
}

func charsetIsRegistered(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Charset.isRegistered: null receiver")
	}
	obj, ok := params[0].(*object.Object)
	if !ok {
		return types.JavaBoolFalse
	}
	name, ok := getCharsetName(obj)
	if !ok {
		return types.JavaBoolTrue
	}
	if strings.HasPrefix(name, "X-") || strings.HasPrefix(name, "x-") {
		return types.JavaBoolFalse
	}
	return types.JavaBoolTrue
}

func charsetEquals(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Charset.equals: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return types.JavaBoolFalse
	}
	self, ok1 := params[0].(*object.Object)
	other, ok2 := params[1].(*object.Object)
	if !ok1 || !ok2 {
		return types.JavaBoolFalse
	}
	n1, ok1 := getCharsetName(self)
	n2, ok2 := getCharsetName(other)
	if !ok1 || !ok2 {
		return types.JavaBoolFalse
	}
	if strings.EqualFold(n1, n2) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func charsetHashCode(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Charset.hashCode: null receiver")
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return int64(0)
	}
	name, _ := getCharsetName(self)
	var h int32
	for i := 0; i < len(name); i++ {
		h = 31*h + int32(name[i])
	}
	return int64(h)
}

func charsetCompareTo(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Charset.compareTo: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Charset.compareTo: null argument")
	}
	self, ok1 := params[0].(*object.Object)
	other, ok2 := params[1].(*object.Object)
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.ClassCastException, "Charset.compareTo: invalid Charset")
	}
	n1, _ := getCharsetName(self)
	n2, _ := getCharsetName(other)
	u1 := strings.ToUpper(n1)
	u2 := strings.ToUpper(n2)
	if u1 < u2 {
		return int64(-1)
	}
	if u1 > u2 {
		return int64(1)
	}
	return int64(0)
}
