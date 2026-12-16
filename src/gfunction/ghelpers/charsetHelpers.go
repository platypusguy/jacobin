/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package ghelpers

import (
	"encoding/binary"
	"jacobin/src/object"
	"strings"
	"unicode/utf16"
)

// CanonicalCharsetName maps standard JDK charset names and common aliases to canonical names.
func CanonicalCharsetName(name string) (string, bool) {
	switch strings.ToUpper(strings.TrimSpace(name)) {
	case "UTF-8", "UTF8", "UNICODE-1-1-UTF-8":
		return "UTF-8", true
	case "US-ASCII", "ASCII", "ANSI_X3.4-1968", "ISO646-US", "UTF-7-ASCII", "CP367", "IBM367", "US":
		return "US-ASCII", true
	case "ISO-8859-1", "ISO8859-1", "ISO8859_1", "ISO_8859-1", "ISO_8859_1", "LATIN1", "L1", "8859_1", "CP819", "IBM819":
		return "ISO-8859-1", true
	case "UTF-16BE", "UTF16BE", "UTF_16BE", "UNICODEBIGUNMARKED":
		return "UTF-16BE", true
	case "UTF-16LE", "UTF16LE", "UTF_16LE", "UNICODELITTLEUNMARKED":
		return "UTF-16LE", true
	case "UTF-16", "UTF16", "UTF_16", "UNICODE":
		return "UTF-16", true
	default:
		return "", false
	}
}

// ExtractCharsetName extracts the canonical or raw charset name stored in a java/nio/charset/Charset object.
func ExtractCharsetName(charsetObj *object.Object) (string, bool) {
	if charsetObj == nil || object.IsNull(charsetObj) || charsetObj.FieldTable == nil {
		return "", false
	}
	fld, ok := charsetObj.FieldTable["name"]
	if !ok {
		return "", false
	}
	sObj, ok := fld.Fvalue.(*object.Object)
	if !ok || sObj == nil || !object.IsStringObject(sObj) {
		return "", false
	}
	return object.GoStringFromStringObject(sObj), true
}

// DecodeBytesWithCharset decodes raw bytes into a Go string using the given charset name.
// Returns (decoded, true) on success, or ("", false) if the charset is unsupported.
func DecodeBytesWithCharset(raw []byte, charsetName string) (string, bool) {
	canonical, ok := CanonicalCharsetName(charsetName)
	if !ok {
		return "", false
	}
	switch canonical {
	case "UTF-8":
		return string(raw), true
	case "ISO-8859-1":
		var b strings.Builder
		b.Grow(len(raw))
		for _, c := range raw {
			b.WriteRune(rune(c))
		}
		return b.String(), true
	case "US-ASCII":
		var b strings.Builder
		b.Grow(len(raw))
		for _, c := range raw {
			if c < 0x80 {
				b.WriteByte(c)
			} else {
				b.WriteRune('\uFFFD')
			}
		}
		return b.String(), true
	case "UTF-16BE":
		return decodeUTF16Bytes(raw, binary.BigEndian), true
	case "UTF-16LE":
		return decodeUTF16Bytes(raw, binary.LittleEndian), true
	case "UTF-16":
		order := binary.ByteOrder(binary.BigEndian)
		data := raw
		if len(data) >= 2 {
			if data[0] == 0xFE && data[1] == 0xFF {
				order = binary.BigEndian
				data = data[2:]
			} else if data[0] == 0xFF && data[1] == 0xFE {
				order = binary.LittleEndian
				data = data[2:]
			}
		}
		return decodeUTF16Bytes(data, order), true
	default:
		return "", false
	}
}

func decodeUTF16Bytes(raw []byte, order binary.ByteOrder) string {
	n := len(raw) / 2
	u16 := make([]uint16, n)
	for i := 0; i < n; i++ {
		u16[i] = order.Uint16(raw[2*i : 2*i+2])
	}
	return string(utf16.Decode(u16))
}

// EncodeStringWithCharset encodes a Go string into raw bytes using the given charset name.
// Returns (encoded, true) on success, or (nil, false) if the charset is unsupported.
func EncodeStringWithCharset(s string, charsetName string) ([]byte, bool) {
	canonical, ok := CanonicalCharsetName(charsetName)
	if !ok {
		return nil, false
	}
	switch canonical {
	case "UTF-8":
		return []byte(s), true
	case "ISO-8859-1":
		out := make([]byte, 0, len(s))
		for _, r := range s {
			if r <= 0xFF {
				out = append(out, byte(r))
			} else {
				out = append(out, '?')
			}
		}
		return out, true
	case "US-ASCII":
		out := make([]byte, 0, len(s))
		for _, r := range s {
			if r < 0x80 {
				out = append(out, byte(r))
			} else {
				out = append(out, '?')
			}
		}
		return out, true
	case "UTF-16BE":
		u16 := utf16.Encode([]rune(s))
		out := make([]byte, len(u16)*2)
		for i, v := range u16 {
			binary.BigEndian.PutUint16(out[2*i:], v)
		}
		return out, true
	case "UTF-16LE":
		u16 := utf16.Encode([]rune(s))
		out := make([]byte, len(u16)*2)
		for i, v := range u16 {
			binary.LittleEndian.PutUint16(out[2*i:], v)
		}
		return out, true
	case "UTF-16":
		u16 := utf16.Encode([]rune(s))
		out := make([]byte, 2+len(u16)*2)
		out[0] = 0xFE
		out[1] = 0xFF
		for i, v := range u16 {
			binary.BigEndian.PutUint16(out[2+2*i:], v)
		}
		return out, true
	default:
		return nil, false
	}
}
