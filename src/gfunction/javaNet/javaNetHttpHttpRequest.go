/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaNet

import (
	"container/list"
	"encoding/binary"
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
)

const (
	httpRequestClassName        = "java/net/http/HttpRequest"
	httpRequestBuilderClassName = "java/net/http/HttpRequest$Builder"
	httpBodyPublisherClassName  = "java/net/http/HttpRequest$BodyPublisher"
	httpHeadersClassName        = "java/net/http/HttpHeaders"

	httpRequestStateFieldName        = "httpRequestState"
	httpRequestBuilderStateFieldName = "httpRequestBuilderState"
	httpBodyPublisherStateFieldName  = "httpBodyPublisherState"
	httpHeadersStateFieldName        = "httpHeadersState"
)

type httpHeaderEntry struct {
	name   string
	values []string
}

type httpHeadersState struct {
	entries []httpHeaderEntry
}

type httpRequestBuilderState struct {
	mu             sync.Mutex
	uri            *object.Object
	uriString      string
	method         string
	headers        []httpHeaderEntry
	timeout        *object.Object
	timeoutDur     time.Duration
	hasTimeout     bool
	expectContinue bool
	version        *object.Object
	bodyPublisher  *object.Object
}

type httpRequestState struct {
	uri            *object.Object
	uriString      string
	method         string
	headers        []httpHeaderEntry
	headersObj     *object.Object
	timeout        *object.Object
	timeoutDur     time.Duration
	hasTimeout     bool
	expectContinue bool
	version        *object.Object
	bodyPublisher  *object.Object
}

type httpBodyPublisherState struct {
	data          []byte
	filePath      string
	contentLength int64
	supplier      *object.Object
	publisher     *object.Object
}

func Load_Net_Http_HttpRequest() {

	// java.net.http.HttpRequest
	ghelpers.MethodSignatures["java/net/http/HttpRequest.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest.<init>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.JustReturn,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest.bodyPublisher()Ljava/util/Optional;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpRequestBodyPublisher,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest.equals(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpRequestEquals,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest.expectContinue()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpRequestExpectContinue,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest.hashCode()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpRequestHashCode,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest.headers()Ljava/net/http/HttpHeaders;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpRequestHeaders,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest.method()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpRequestMethod,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest.newBuilder()Ljava/net/http/HttpRequest$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpRequestNewBuilder,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest.newBuilder(Ljava/net/URI;)Ljava/net/http/HttpRequest$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpRequestNewBuilderURI,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest.newBuilder(Ljava/net/http/HttpRequest;Ljava/util/function/BiPredicate;)Ljava/net/http/HttpRequest$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  httpRequestNewBuilderCopy,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest.timeout()Ljava/util/Optional;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpRequestTimeout,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpRequestToString,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest.uri()Ljava/net/URI;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpRequestURI,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest.version()Ljava/util/Optional;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpRequestVersion,
		}

	// java.net.http.HttpRequest$Builder
	ghelpers.MethodSignatures["java/net/http/HttpRequest$Builder.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$Builder.DELETE()Ljava/net/http/HttpRequest$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpRequestBuilderDelete,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$Builder.GET()Ljava/net/http/HttpRequest$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpRequestBuilderGet,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$Builder.HEAD()Ljava/net/http/HttpRequest$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpRequestBuilderHead,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$Builder.POST(Ljava/net/http/HttpRequest$BodyPublisher;)Ljava/net/http/HttpRequest$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpRequestBuilderPost,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$Builder.PUT(Ljava/net/http/HttpRequest$BodyPublisher;)Ljava/net/http/HttpRequest$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpRequestBuilderPut,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$Builder.build()Ljava/net/http/HttpRequest;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpRequestBuilderBuild,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$Builder.copy()Ljava/net/http/HttpRequest$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpRequestBuilderCopy,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$Builder.expectContinue(Z)Ljava/net/http/HttpRequest$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpRequestBuilderExpectContinue,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$Builder.header(Ljava/lang/String;Ljava/lang/String;)Ljava/net/http/HttpRequest$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  httpRequestBuilderHeader,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$Builder.headers([Ljava/lang/String;)Ljava/net/http/HttpRequest$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpRequestBuilderHeaders,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$Builder.method(Ljava/lang/String;Ljava/net/http/HttpRequest$BodyPublisher;)Ljava/net/http/HttpRequest$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  httpRequestBuilderMethod,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$Builder.setHeader(Ljava/lang/String;Ljava/lang/String;)Ljava/net/http/HttpRequest$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  httpRequestBuilderSetHeader,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$Builder.timeout(Ljava/time/Duration;)Ljava/net/http/HttpRequest$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpRequestBuilderTimeout,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$Builder.uri(Ljava/net/URI;)Ljava/net/http/HttpRequest$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpRequestBuilderURI,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$Builder.version(Ljava/net/http/HttpClient$Version;)Ljava/net/http/HttpRequest$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpRequestBuilderVersion,
		}

	// java.net.http.HttpRequest$BodyPublisher
	ghelpers.MethodSignatures["java/net/http/HttpRequest$BodyPublisher.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$BodyPublisher.contentLength()J"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpBodyPublisherContentLength,
		}

	// java.net.http.HttpRequest$BodyPublishers
	ghelpers.MethodSignatures["java/net/http/HttpRequest$BodyPublishers.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$BodyPublishers.<init>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.JustReturn,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$BodyPublishers.concat([Ljava/net/http/HttpRequest$BodyPublisher;)Ljava/net/http/HttpRequest$BodyPublisher;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpBodyPublishersConcat,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$BodyPublishers.fromPublisher(Ljava/util/concurrent/Flow$Publisher;)Ljava/net/http/HttpRequest$BodyPublisher;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpBodyPublishersFromPublisher,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$BodyPublishers.fromPublisher(Ljava/util/concurrent/Flow$Publisher;J)Ljava/net/http/HttpRequest$BodyPublisher;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  httpBodyPublishersFromPublisherLength,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$BodyPublishers.noBody()Ljava/net/http/HttpRequest$BodyPublisher;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpBodyPublishersNoBody,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$BodyPublishers.ofByteArray([B)Ljava/net/http/HttpRequest$BodyPublisher;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpBodyPublishersOfByteArray,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$BodyPublishers.ofByteArray([BII)Ljava/net/http/HttpRequest$BodyPublisher;"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  httpBodyPublishersOfByteArrayRange,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$BodyPublishers.ofByteArrays(Ljava/lang/Iterable;)Ljava/net/http/HttpRequest$BodyPublisher;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpBodyPublishersOfByteArrays,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$BodyPublishers.ofFile(Ljava/nio/file/Path;)Ljava/net/http/HttpRequest$BodyPublisher;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpBodyPublishersOfFile,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$BodyPublishers.ofInputStream(Ljava/util/function/Supplier;)Ljava/net/http/HttpRequest$BodyPublisher;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpBodyPublishersOfInputStream,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$BodyPublishers.ofString(Ljava/lang/String;)Ljava/net/http/HttpRequest$BodyPublisher;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpBodyPublishersOfString,
		}

	ghelpers.MethodSignatures["java/net/http/HttpRequest$BodyPublishers.ofString(Ljava/lang/String;Ljava/nio/charset/Charset;)Ljava/net/http/HttpRequest$BodyPublisher;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  httpBodyPublishersOfStringCharset,
		}

	// java.net.http.HttpHeaders
	ghelpers.MethodSignatures["java/net/http/HttpHeaders.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/net/http/HttpHeaders.firstValue(Ljava/lang/String;)Ljava/util/Optional;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpHeadersFirstValue,
		}

	ghelpers.MethodSignatures["java/net/http/HttpHeaders.allValues(Ljava/lang/String;)Ljava/util/List;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpHeadersAllValues,
		}

	ghelpers.MethodSignatures["java/net/http/HttpHeaders.map()Ljava/util/Map;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpHeadersMap,
		}

	ghelpers.MethodSignatures["java/net/http/HttpHeaders.equals(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpHeadersEquals,
		}

	ghelpers.MethodSignatures["java/net/http/HttpHeaders.hashCode()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpHeadersHashCode,
		}

	ghelpers.MethodSignatures["java/net/http/HttpHeaders.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpHeadersToString,
		}
}

// ----------------------- Internal Helpers -----------------------

func isValidHTTPToken(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c <= 0x20 || c >= 0x7f {
			return false
		}
		switch c {
		case '(', ')', '<', '>', '@', ',', ';', ':', '\\', '"', '/', '[', ']', '?', '=', '{', '}':
			return false
		}
	}
	return true
}

func isValidHeaderValue(v string) bool {
	for i := 0; i < len(v); i++ {
		c := v[i]
		if c == '\r' || c == '\n' || c == 0 {
			return false
		}
	}
	return true
}

func cloneHeaderEntries(entries []httpHeaderEntry) []httpHeaderEntry {
	if len(entries) == 0 {
		return nil
	}
	cp := make([]httpHeaderEntry, len(entries))
	for i, e := range entries {
		vals := make([]string, len(e.values))
		copy(vals, e.values)
		cp[i] = httpHeaderEntry{name: e.name, values: vals}
	}
	return cp
}

func appendHeaderEntry(entries []httpHeaderEntry, name, value string) []httpHeaderEntry {
	for i := range entries {
		if strings.EqualFold(entries[i].name, name) {
			entries[i].values = append(entries[i].values, value)
			return entries
		}
	}
	return append(entries, httpHeaderEntry{name: name, values: []string{value}})
}

func setHeaderEntry(entries []httpHeaderEntry, name, value string) []httpHeaderEntry {
	for i := range entries {
		if strings.EqualFold(entries[i].name, name) {
			entries[i].name = name
			entries[i].values = []string{value}
			return entries
		}
	}
	return append(entries, httpHeaderEntry{name: name, values: []string{value}})
}

func headerEntriesFromHTTPHeader(hdr http.Header) []httpHeaderEntry {
	if len(hdr) == 0 {
		return nil
	}
	keys := make([]string, 0, len(hdr))
	for k := range hdr {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	entries := make([]httpHeaderEntry, 0, len(keys))
	for _, k := range keys {
		vals := make([]string, len(hdr[k]))
		copy(vals, hdr[k])
		entries = append(entries, httpHeaderEntry{name: k, values: vals})
	}
	return entries
}

func makeHttpHeadersObject(entries []httpHeaderEntry) *object.Object {
	cls := httpHeadersClassName
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable[httpHeadersStateFieldName] = object.Field{
		Ftype:  types.Ref,
		Fvalue: &httpHeadersState{entries: cloneHeaderEntries(entries)},
	}
	return obj
}

func getHttpHeadersState(obj *object.Object) (*httpHeadersState, bool) {
	if obj == nil || object.IsNull(obj) || obj.FieldTable == nil {
		return nil, false
	}
	fld, ok := obj.FieldTable[httpHeadersStateFieldName]
	if !ok {
		return nil, false
	}
	st, ok := fld.Fvalue.(*httpHeadersState)
	return st, ok && st != nil
}

func getHttpRequestBuilderState(obj *object.Object) (*httpRequestBuilderState, bool) {
	if obj == nil || object.IsNull(obj) || obj.FieldTable == nil {
		return nil, false
	}
	fld, ok := obj.FieldTable[httpRequestBuilderStateFieldName]
	if !ok {
		return nil, false
	}
	st, ok := fld.Fvalue.(*httpRequestBuilderState)
	return st, ok && st != nil
}

func getHttpRequestState(obj *object.Object) (*httpRequestState, bool) {
	if obj == nil || object.IsNull(obj) || obj.FieldTable == nil {
		return nil, false
	}
	fld, ok := obj.FieldTable[httpRequestStateFieldName]
	if !ok {
		return nil, false
	}
	st, ok := fld.Fvalue.(*httpRequestState)
	return st, ok && st != nil
}

func getBodyPublisherState(obj *object.Object) (*httpBodyPublisherState, bool) {
	if obj == nil || object.IsNull(obj) || obj.FieldTable == nil {
		return nil, false
	}
	fld, ok := obj.FieldTable[httpBodyPublisherStateFieldName]
	if !ok {
		return nil, false
	}
	st, ok := fld.Fvalue.(*httpBodyPublisherState)
	return st, ok && st != nil
}

func makeBodyPublisherObject(st *httpBodyPublisherState) *object.Object {
	cls := httpBodyPublisherClassName
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable[httpBodyPublisherStateFieldName] = object.Field{
		Ftype:  types.Ref,
		Fvalue: st,
	}
	return obj
}

func getBodyPublisherBytes(obj *object.Object) ([]byte, error) {
	if obj == nil || object.IsNull(obj) {
		return nil, nil
	}
	st, ok := getBodyPublisherState(obj)
	if !ok {
		return nil, nil
	}
	if st.filePath != "" {
		return os.ReadFile(st.filePath)
	}
	if st.data != nil {
		cp := make([]byte, len(st.data))
		copy(cp, st.data)
		return cp, nil
	}
	return nil, nil
}

func validateHTTPURI(uriObj *object.Object, caller string) (string, *ghelpers.GErrBlk) {
	if uriObj == nil || object.IsNull(uriObj) {
		return "", ghelpers.GetGErrBlk(excNames.NullPointerException, caller+": uri is null")
	}
	ud, ok := getURIData(uriObj)
	if !ok || ud == nil {
		return "", ghelpers.GetGErrBlk(excNames.IllegalArgumentException, caller+": invalid URI object")
	}
	if ud.scheme == nil {
		return "", ghelpers.GetGErrBlk(excNames.IllegalArgumentException, caller+": URI with undefined scheme")
	}
	scheme := strings.ToLower(*ud.scheme)
	if scheme != "http" && scheme != "https" {
		return "", ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("%s: invalid URI scheme %q", caller, *ud.scheme))
	}
	if ud.host == nil || *ud.host == "" {
		return "", ghelpers.GetGErrBlk(excNames.IllegalArgumentException, caller+": URI with no host")
	}
	return ud.raw, nil
}

func extractCharsetNameFromObject(csObj *object.Object) string {
	if csObj == nil || object.IsNull(csObj) || csObj.FieldTable == nil {
		return "UTF-8"
	}
	if fld, ok := csObj.FieldTable["name"]; ok {
		if sObj, ok := fld.Fvalue.(*object.Object); ok && sObj != nil && object.IsStringObject(sObj) {
			return strings.ToUpper(strings.TrimSpace(object.GoStringFromStringObject(sObj)))
		}
	}
	return "UTF-8"
}

func encodeStringWithCharset(s string, csObj *object.Object) []byte {
	name := extractCharsetNameFromObject(csObj)
	switch name {
	case "UTF-8", "UTF8":
		return []byte(s)
	case "US-ASCII", "ASCII":
		out := make([]byte, 0, len(s))
		for _, r := range s {
			if r <= 0x7f {
				out = append(out, byte(r))
			} else {
				out = append(out, '?')
			}
		}
		return out
	case "ISO-8859-1", "ISO8859_1", "LATIN1":
		out := make([]byte, 0, len(s))
		for _, r := range s {
			if r <= 0xff {
				out = append(out, byte(r))
			} else {
				out = append(out, '?')
			}
		}
		return out
	case "UTF-16BE":
		u16 := utf16.Encode([]rune(s))
		out := make([]byte, len(u16)*2)
		for i, v := range u16 {
			binary.BigEndian.PutUint16(out[i*2:], v)
		}
		return out
	case "UTF-16LE":
		u16 := utf16.Encode([]rune(s))
		out := make([]byte, len(u16)*2)
		for i, v := range u16 {
			binary.LittleEndian.PutUint16(out[i*2:], v)
		}
		return out
	case "UTF-16":
		u16 := utf16.Encode([]rune(s))
		out := make([]byte, 2+len(u16)*2)
		out[0], out[1] = 0xFE, 0xFF
		for i, v := range u16 {
			binary.BigEndian.PutUint16(out[2+i*2:], v)
		}
		return out
	default:
		return []byte(s)
	}
}

func decodeBytesWithCharset(b []byte, csObj *object.Object) string {
	name := extractCharsetNameFromObject(csObj)
	switch name {
	case "UTF-8", "UTF8":
		return string(b)
	case "US-ASCII", "ASCII":
		runes := make([]rune, len(b))
		for i, c := range b {
			if c <= 0x7f {
				runes[i] = rune(c)
			} else {
				runes[i] = '\uFFFD'
			}
		}
		return string(runes)
	case "ISO-8859-1", "ISO8859_1", "LATIN1":
		runes := make([]rune, len(b))
		for i, c := range b {
			runes[i] = rune(c)
		}
		return string(runes)
	case "UTF-16BE":
		n := len(b) / 2
		u16 := make([]uint16, n)
		for i := 0; i < n; i++ {
			u16[i] = binary.BigEndian.Uint16(b[i*2:])
		}
		return string(utf16.Decode(u16))
	case "UTF-16LE":
		n := len(b) / 2
		u16 := make([]uint16, n)
		for i := 0; i < n; i++ {
			u16[i] = binary.LittleEndian.Uint16(b[i*2:])
		}
		return string(utf16.Decode(u16))
	case "UTF-16":
		if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE {
			b = b[2:]
			n := len(b) / 2
			u16 := make([]uint16, n)
			for i := 0; i < n; i++ {
				u16[i] = binary.LittleEndian.Uint16(b[i*2:])
			}
			return string(utf16.Decode(u16))
		}
		if len(b) >= 2 && b[0] == 0xFE && b[1] == 0xFF {
			b = b[2:]
		}
		n := len(b) / 2
		u16 := make([]uint16, n)
		for i := 0; i < n; i++ {
			u16[i] = binary.BigEndian.Uint16(b[i*2:])
		}
		return string(utf16.Decode(u16))
	default:
		return string(b)
	}
}

func extractJavaByteSlice(arrObj *object.Object) ([]byte, bool) {
	if arrObj == nil || object.IsNull(arrObj) || arrObj.FieldTable == nil {
		return nil, false
	}
	fld, ok := arrObj.FieldTable["value"]
	if !ok {
		return nil, false
	}
	switch v := fld.Fvalue.(type) {
	case []types.JavaByte:
		return object.GoByteArrayFromJavaByteArray(v), true
	case []byte:
		cp := make([]byte, len(v))
		copy(cp, v)
		return cp, true
	default:
		return nil, false
	}
}

func javaStringHashCode(s string) int32 {
	var h int32
	for _, r := range utf16.Encode([]rune(s)) {
		h = 31*h + int32(r)
	}
	return h
}

func headersEqual(a, b []httpHeaderEntry) bool {
	if len(a) != len(b) {
		return false
	}
	for _, ea := range a {
		found := false
		for _, eb := range b {
			if strings.EqualFold(ea.name, eb.name) {
				if len(ea.values) != len(eb.values) {
					return false
				}
				for i := range ea.values {
					if ea.values[i] != eb.values[i] {
						return false
					}
				}
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func headersHashCode(entries []httpHeaderEntry) int32 {
	var h int32
	for _, e := range entries {
		kh := javaStringHashCode(strings.ToLower(e.name))
		var vh int32 = 1
		for _, v := range e.values {
			vh = 31*vh + javaStringHashCode(v)
		}
		h += kh ^ vh
	}
	return h
}

// ----------------------- HttpRequest Factory Methods -----------------------

func makeHttpRequestBuilderObject(st *httpRequestBuilderState) *object.Object {
	cls := httpRequestBuilderClassName
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable[httpRequestBuilderStateFieldName] = object.Field{
		Ftype:  types.Ref,
		Fvalue: st,
	}
	return obj
}

func httpRequestNewBuilder([]any) any {
	return makeHttpRequestBuilderObject(&httpRequestBuilderState{
		method: "GET",
	})
}

func httpRequestNewBuilderURI(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpRequest.newBuilder: uri is null")
	}
	uriObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpRequest.newBuilder: argument is not a URI")
	}
	raw, errBlk := validateHTTPURI(uriObj, "HttpRequest.newBuilder")
	if errBlk != nil {
		return errBlk
	}
	return makeHttpRequestBuilderObject(&httpRequestBuilderState{
		uri:       uriObj,
		uriString: raw,
		method:    "GET",
	})
}

func httpRequestNewBuilderCopy(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpRequest.newBuilder: request is null")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpRequest.newBuilder: filter is null")
	}
	reqObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpRequest.newBuilder: invalid HttpRequest")
	}
	st, ok := getHttpRequestState(reqObj)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpRequest.newBuilder: uninitialized HttpRequest")
	}
	return makeHttpRequestBuilderObject(&httpRequestBuilderState{
		uri:            st.uri,
		uriString:      st.uriString,
		method:         st.method,
		headers:        cloneHeaderEntries(st.headers),
		timeout:        st.timeout,
		timeoutDur:     st.timeoutDur,
		hasTimeout:     st.hasTimeout,
		expectContinue: st.expectContinue,
		version:        st.version,
		bodyPublisher:  st.bodyPublisher,
	})
}

// ----------------------- HttpRequest$Builder Methods -----------------------

func requireRequestBuilder(params []any, caller string) (*object.Object, *httpRequestBuilderState, *ghelpers.GErrBlk) {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return nil, nil, ghelpers.GetGErrBlk(excNames.NullPointerException, caller+": null builder")
	}
	obj, ok := params[0].(*object.Object)
	if !ok {
		return nil, nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, caller+": invalid builder")
	}
	st, ok := getHttpRequestBuilderState(obj)
	if !ok {
		return nil, nil, ghelpers.GetGErrBlk(excNames.IllegalStateException, caller+": builder not initialized")
	}
	return obj, st, nil
}

func httpRequestBuilderURI(params []any) any {
	self, st, errBlk := requireRequestBuilder(params, "HttpRequest$Builder.uri")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpRequest$Builder.uri: uri is null")
	}
	uriObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpRequest$Builder.uri: argument is not a URI")
	}
	raw, errBlk := validateHTTPURI(uriObj, "HttpRequest$Builder.uri")
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	st.uri = uriObj
	st.uriString = raw
	st.mu.Unlock()
	return self
}

func httpRequestBuilderExpectContinue(params []any) any {
	self, st, errBlk := requireRequestBuilder(params, "HttpRequest$Builder.expectContinue")
	if errBlk != nil {
		return errBlk
	}
	val := false
	if len(params) >= 2 {
		if b, ok := params[1].(int64); ok && b != 0 {
			val = true
		}
	}
	st.mu.Lock()
	st.expectContinue = val
	st.mu.Unlock()
	return self
}

func httpRequestBuilderVersion(params []any) any {
	self, st, errBlk := requireRequestBuilder(params, "HttpRequest$Builder.version")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpRequest$Builder.version: version is null")
	}
	verObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpRequest$Builder.version: invalid Version")
	}
	st.mu.Lock()
	st.version = verObj
	st.mu.Unlock()
	return self
}

func httpRequestBuilderHeader(params []any) any {
	self, st, errBlk := requireRequestBuilder(params, "HttpRequest$Builder.header")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 3 || params[1] == nil || object.IsNull(params[1]) || params[2] == nil || object.IsNull(params[2]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpRequest$Builder.header: name or value is null")
	}
	nameObj, ok1 := params[1].(*object.Object)
	valObj, ok2 := params[2].(*object.Object)
	if !ok1 || !ok2 || !object.IsStringObject(nameObj) || !object.IsStringObject(valObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpRequest$Builder.header: name and value must be Strings")
	}
	name := object.GoStringFromStringObject(nameObj)
	val := object.GoStringFromStringObject(valObj)
	if !isValidHTTPToken(name) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("HttpRequest$Builder.header: invalid header name %q", name))
	}
	if !isValidHeaderValue(val) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("HttpRequest$Builder.header: invalid header value for %q", name))
	}
	st.mu.Lock()
	st.headers = appendHeaderEntry(st.headers, name, val)
	st.mu.Unlock()
	return self
}

func httpRequestBuilderSetHeader(params []any) any {
	self, st, errBlk := requireRequestBuilder(params, "HttpRequest$Builder.setHeader")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 3 || params[1] == nil || object.IsNull(params[1]) || params[2] == nil || object.IsNull(params[2]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpRequest$Builder.setHeader: name or value is null")
	}
	nameObj, ok1 := params[1].(*object.Object)
	valObj, ok2 := params[2].(*object.Object)
	if !ok1 || !ok2 || !object.IsStringObject(nameObj) || !object.IsStringObject(valObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpRequest$Builder.setHeader: name and value must be Strings")
	}
	name := object.GoStringFromStringObject(nameObj)
	val := object.GoStringFromStringObject(valObj)
	if !isValidHTTPToken(name) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("HttpRequest$Builder.setHeader: invalid header name %q", name))
	}
	if !isValidHeaderValue(val) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("HttpRequest$Builder.setHeader: invalid header value for %q", name))
	}
	st.mu.Lock()
	st.headers = setHeaderEntry(st.headers, name, val)
	st.mu.Unlock()
	return self
}

func httpRequestBuilderHeaders(params []any) any {
	self, st, errBlk := requireRequestBuilder(params, "HttpRequest$Builder.headers")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpRequest$Builder.headers: headers array is null")
	}
	arrObj, ok := params[1].(*object.Object)
	if !ok || arrObj.FieldTable == nil {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpRequest$Builder.headers: invalid headers array")
	}
	fld, ok := arrObj.FieldTable["value"]
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpRequest$Builder.headers: missing array value")
	}
	elems, ok := fld.Fvalue.([]*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpRequest$Builder.headers: expected String[]")
	}
	if len(elems) == 0 || len(elems)%2 != 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("HttpRequest$Builder.headers: wrong number of parameters: %d", len(elems)))
	}
	pairs := make([][2]string, 0, len(elems)/2)
	for i := 0; i < len(elems); i += 2 {
		if elems[i] == nil || object.IsNull(elems[i]) || elems[i+1] == nil || object.IsNull(elems[i+1]) {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpRequest$Builder.headers: null header name or value")
		}
		if !object.IsStringObject(elems[i]) || !object.IsStringObject(elems[i+1]) {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpRequest$Builder.headers: header name and value must be Strings")
		}
		name := object.GoStringFromStringObject(elems[i])
		val := object.GoStringFromStringObject(elems[i+1])
		if !isValidHTTPToken(name) {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("HttpRequest$Builder.headers: invalid header name %q", name))
		}
		if !isValidHeaderValue(val) {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("HttpRequest$Builder.headers: invalid header value for %q", name))
		}
		pairs = append(pairs, [2]string{name, val})
	}
	st.mu.Lock()
	for _, p := range pairs {
		st.headers = appendHeaderEntry(st.headers, p[0], p[1])
	}
	st.mu.Unlock()
	return self
}

func httpRequestBuilderTimeout(params []any) any {
	self, st, errBlk := requireRequestBuilder(params, "HttpRequest$Builder.timeout")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpRequest$Builder.timeout: duration is null")
	}
	durObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpRequest$Builder.timeout: argument is not a Duration")
	}
	dur, isPos, ok := extractJavaDuration(durObj)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpRequest$Builder.timeout: invalid Duration")
	}
	if !isPos {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpRequest$Builder.timeout: duration must be positive")
	}
	st.mu.Lock()
	st.timeout = durObj
	st.timeoutDur = dur
	st.hasTimeout = true
	st.mu.Unlock()
	return self
}

func httpRequestBuilderGet(params []any) any {
	self, st, errBlk := requireRequestBuilder(params, "HttpRequest$Builder.GET")
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	st.method = "GET"
	st.bodyPublisher = nil
	st.mu.Unlock()
	return self
}

func httpRequestBuilderDelete(params []any) any {
	self, st, errBlk := requireRequestBuilder(params, "HttpRequest$Builder.DELETE")
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	st.method = "DELETE"
	st.bodyPublisher = nil
	st.mu.Unlock()
	return self
}

func httpRequestBuilderHead(params []any) any {
	self, st, errBlk := requireRequestBuilder(params, "HttpRequest$Builder.HEAD")
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	st.method = "HEAD"
	st.bodyPublisher = nil
	st.mu.Unlock()
	return self
}

func httpRequestBuilderPost(params []any) any {
	self, st, errBlk := requireRequestBuilder(params, "HttpRequest$Builder.POST")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpRequest$Builder.POST: bodyPublisher is null")
	}
	bpObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpRequest$Builder.POST: invalid BodyPublisher")
	}
	st.mu.Lock()
	st.method = "POST"
	st.bodyPublisher = bpObj
	st.mu.Unlock()
	return self
}

func httpRequestBuilderPut(params []any) any {
	self, st, errBlk := requireRequestBuilder(params, "HttpRequest$Builder.PUT")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpRequest$Builder.PUT: bodyPublisher is null")
	}
	bpObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpRequest$Builder.PUT: invalid BodyPublisher")
	}
	st.mu.Lock()
	st.method = "PUT"
	st.bodyPublisher = bpObj
	st.mu.Unlock()
	return self
}

func httpRequestBuilderMethod(params []any) any {
	self, st, errBlk := requireRequestBuilder(params, "HttpRequest$Builder.method")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 3 || params[1] == nil || object.IsNull(params[1]) || params[2] == nil || object.IsNull(params[2]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpRequest$Builder.method: method or bodyPublisher is null")
	}
	methObj, ok1 := params[1].(*object.Object)
	bpObj, ok2 := params[2].(*object.Object)
	if !ok1 || !object.IsStringObject(methObj) || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpRequest$Builder.method: invalid arguments")
	}
	meth := object.GoStringFromStringObject(methObj)
	if !isValidHTTPToken(meth) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("HttpRequest$Builder.method: invalid method %q", meth))
	}
	st.mu.Lock()
	st.method = meth
	st.bodyPublisher = bpObj
	st.mu.Unlock()
	return self
}

func httpRequestBuilderCopy(params []any) any {
	_, st, errBlk := requireRequestBuilder(params, "HttpRequest$Builder.copy")
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	cp := &httpRequestBuilderState{
		uri:            st.uri,
		uriString:      st.uriString,
		method:         st.method,
		headers:        cloneHeaderEntries(st.headers),
		timeout:        st.timeout,
		timeoutDur:     st.timeoutDur,
		hasTimeout:     st.hasTimeout,
		expectContinue: st.expectContinue,
		version:        st.version,
		bodyPublisher:  st.bodyPublisher,
	}
	st.mu.Unlock()
	return makeHttpRequestBuilderObject(cp)
}

func httpRequestBuilderBuild(params []any) any {
	_, st, errBlk := requireRequestBuilder(params, "HttpRequest$Builder.build")
	if errBlk != nil {
		return errBlk
	}
	st.mu.Lock()
	defer st.mu.Unlock()

	if st.uri == nil || object.IsNull(st.uri) {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpRequest$Builder.build: uri is null")
	}
	method := st.method
	if method == "" {
		method = "GET"
	}
	hdrsCopy := cloneHeaderEntries(st.headers)
	reqState := &httpRequestState{
		uri:            st.uri,
		uriString:      st.uriString,
		method:         method,
		headers:        hdrsCopy,
		headersObj:     makeHttpHeadersObject(hdrsCopy),
		timeout:        st.timeout,
		timeoutDur:     st.timeoutDur,
		hasTimeout:     st.hasTimeout,
		expectContinue: st.expectContinue,
		version:        st.version,
		bodyPublisher:  st.bodyPublisher,
	}
	cls := httpRequestClassName
	reqObj := object.MakeEmptyObjectWithClassName(&cls)
	reqObj.FieldTable[httpRequestStateFieldName] = object.Field{
		Ftype:  types.Ref,
		Fvalue: reqState,
	}
	return reqObj
}

// ----------------------- HttpRequest Accessors -----------------------

func requireHttpRequest(params []any, caller string) (*httpRequestState, *ghelpers.GErrBlk) {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, caller+": null request")
	}
	obj, ok := params[0].(*object.Object)
	if !ok {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, caller+": invalid request")
	}
	st, ok := getHttpRequestState(obj)
	if !ok {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalStateException, caller+": request not initialized")
	}
	return st, nil
}

func httpRequestBodyPublisher(params []any) any {
	st, errBlk := requireHttpRequest(params, "HttpRequest.bodyPublisher")
	if errBlk != nil {
		return errBlk
	}
	return makeOptionalObject(st.bodyPublisher)
}

func httpRequestMethod(params []any) any {
	st, errBlk := requireHttpRequest(params, "HttpRequest.method")
	if errBlk != nil {
		return errBlk
	}
	return object.StringObjectFromGoString(st.method)
}

func httpRequestTimeout(params []any) any {
	st, errBlk := requireHttpRequest(params, "HttpRequest.timeout")
	if errBlk != nil {
		return errBlk
	}
	return makeOptionalObject(st.timeout)
}

func httpRequestExpectContinue(params []any) any {
	st, errBlk := requireHttpRequest(params, "HttpRequest.expectContinue")
	if errBlk != nil {
		return errBlk
	}
	if st.expectContinue {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func httpRequestURI(params []any) any {
	st, errBlk := requireHttpRequest(params, "HttpRequest.uri")
	if errBlk != nil {
		return errBlk
	}
	return st.uri
}

func httpRequestVersion(params []any) any {
	st, errBlk := requireHttpRequest(params, "HttpRequest.version")
	if errBlk != nil {
		return errBlk
	}
	return makeOptionalObject(st.version)
}

func httpRequestHeaders(params []any) any {
	st, errBlk := requireHttpRequest(params, "HttpRequest.headers")
	if errBlk != nil {
		return errBlk
	}
	if st.headersObj == nil {
		st.headersObj = makeHttpHeadersObject(st.headers)
	}
	return st.headersObj
}

func httpRequestEquals(params []any) any {
	st, errBlk := requireHttpRequest(params, "HttpRequest.equals")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return types.JavaBoolFalse
	}
	otherObj, ok := params[1].(*object.Object)
	if !ok {
		return types.JavaBoolFalse
	}
	other, ok := getHttpRequestState(otherObj)
	if !ok {
		return types.JavaBoolFalse
	}
	if st.method != other.method {
		return types.JavaBoolFalse
	}
	if st.uriString != other.uriString {
		return types.JavaBoolFalse
	}
	if !headersEqual(st.headers, other.headers) {
		return types.JavaBoolFalse
	}
	return types.JavaBoolTrue
}

func httpRequestHashCode(params []any) any {
	st, errBlk := requireHttpRequest(params, "HttpRequest.hashCode")
	if errBlk != nil {
		return errBlk
	}
	h := javaStringHashCode(st.method) + javaStringHashCode(st.uriString) + headersHashCode(st.headers)
	return int64(h)
}

func httpRequestToString(params []any) any {
	st, errBlk := requireHttpRequest(params, "HttpRequest.toString")
	if errBlk != nil {
		return errBlk
	}
	return object.StringObjectFromGoString(fmt.Sprintf("%s %s", st.uriString, st.method))
}

// ----------------------- HttpRequest$BodyPublisher & BodyPublishers -----------------------

func httpBodyPublisherContentLength(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BodyPublisher.contentLength: null receiver")
	}
	obj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BodyPublisher.contentLength: invalid receiver")
	}
	st, ok := getBodyPublisherState(obj)
	if !ok {
		return int64(-1)
	}
	return st.contentLength
}

func httpBodyPublishersNoBody([]any) any {
	return makeBodyPublisherObject(&httpBodyPublisherState{
		data:          []byte{},
		contentLength: 0,
	})
}

func httpBodyPublishersOfString(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BodyPublishers.ofString: body is null")
	}
	strObj, ok := params[0].(*object.Object)
	if !ok || !object.IsStringObject(strObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BodyPublishers.ofString: body is not a String")
	}
	data := []byte(object.GoStringFromStringObject(strObj))
	return makeBodyPublisherObject(&httpBodyPublisherState{
		data:          data,
		contentLength: int64(len(data)),
	})
}

func httpBodyPublishersOfStringCharset(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BodyPublishers.ofString: body is null")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BodyPublishers.ofString: charset is null")
	}
	strObj, ok1 := params[0].(*object.Object)
	csObj, ok2 := params[1].(*object.Object)
	if !ok1 || !object.IsStringObject(strObj) || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BodyPublishers.ofString: invalid arguments")
	}
	data := encodeStringWithCharset(object.GoStringFromStringObject(strObj), csObj)
	return makeBodyPublisherObject(&httpBodyPublisherState{
		data:          data,
		contentLength: int64(len(data)),
	})
}

func httpBodyPublishersOfByteArray(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BodyPublishers.ofByteArray: buf is null")
	}
	arrObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BodyPublishers.ofByteArray: argument is not a byte[]")
	}
	raw, ok := extractJavaByteSlice(arrObj)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BodyPublishers.ofByteArray: invalid byte[]")
	}
	return makeBodyPublisherObject(&httpBodyPublisherState{
		data:          raw,
		contentLength: int64(len(raw)),
	})
}

func httpBodyPublishersOfByteArrayRange(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BodyPublishers.ofByteArray: buf is null")
	}
	arrObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BodyPublishers.ofByteArray: argument is not a byte[]")
	}
	raw, ok := extractJavaByteSlice(arrObj)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BodyPublishers.ofByteArray: invalid byte[]")
	}
	offset, ok1 := params[1].(int64)
	length, ok2 := params[2].(int64)
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BodyPublishers.ofByteArray: invalid offset or length")
	}
	if offset < 0 || length < 0 || offset+length > int64(len(raw)) {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException,
			fmt.Sprintf("BodyPublishers.ofByteArray: offset=%d length=%d out of bounds for length %d", offset, length, len(raw)))
	}
	slice := make([]byte, length)
	copy(slice, raw[offset:offset+length])
	return makeBodyPublisherObject(&httpBodyPublisherState{
		data:          slice,
		contentLength: length,
	})
}

func httpBodyPublishersOfByteArrays(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BodyPublishers.ofByteArrays: iter is null")
	}
	iterObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BodyPublishers.ofByteArrays: invalid Iterable")
	}
	var combined []byte
	if iterObj.FieldTable != nil {
		if fld, exists := iterObj.FieldTable["value"]; exists {
			switch v := fld.Fvalue.(type) {
			case []any:
				for _, elem := range v {
					if elemObj, ok := elem.(*object.Object); ok {
						if b, ok := extractJavaByteSlice(elemObj); ok {
							combined = append(combined, b...)
						}
					}
				}
			case *list.List:
				for e := v.Front(); e != nil; e = e.Next() {
					if elemObj, ok := e.Value.(*object.Object); ok {
						if b, ok := extractJavaByteSlice(elemObj); ok {
							combined = append(combined, b...)
						}
					}
				}
			}
		}
	}
	return makeBodyPublisherObject(&httpBodyPublisherState{
		data:          combined,
		contentLength: -1,
	})
}

func httpBodyPublishersOfFile(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BodyPublishers.ofFile: path is null")
	}
	pathObj, ok := params[0].(*object.Object)
	if !ok || pathObj.FieldTable == nil {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BodyPublishers.ofFile: invalid Path")
	}
	fld, ok := pathObj.FieldTable["value"]
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BodyPublishers.ofFile: Path has no value")
	}
	strObj, ok := fld.Fvalue.(*object.Object)
	if !ok || !object.IsStringObject(strObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BodyPublishers.ofFile: invalid Path string")
	}
	filePath := object.GoStringFromStringObject(strObj)
	info, err := os.Stat(filePath)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.FileNotFoundException, fmt.Sprintf("BodyPublishers.ofFile: %v", err))
	}
	if info.IsDir() {
		return ghelpers.GetGErrBlk(excNames.FileNotFoundException, fmt.Sprintf("BodyPublishers.ofFile: %s is a directory", filePath))
	}
	return makeBodyPublisherObject(&httpBodyPublisherState{
		filePath:      filePath,
		contentLength: info.Size(),
	})
}

func httpBodyPublishersOfInputStream(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BodyPublishers.ofInputStream: streamSupplier is null")
	}
	supObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BodyPublishers.ofInputStream: invalid Supplier")
	}
	return makeBodyPublisherObject(&httpBodyPublisherState{
		contentLength: -1,
		supplier:      supObj,
	})
}

func httpBodyPublishersFromPublisher(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BodyPublishers.fromPublisher: publisher is null")
	}
	pubObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BodyPublishers.fromPublisher: invalid Publisher")
	}
	st := &httpBodyPublisherState{
		contentLength: -1,
		publisher:     pubObj,
	}
	if inner, ok := getBodyPublisherState(pubObj); ok {
		st.data = inner.data
		st.filePath = inner.filePath
	}
	return makeBodyPublisherObject(st)
}

func httpBodyPublishersFromPublisherLength(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BodyPublishers.fromPublisher: publisher is null")
	}
	pubObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BodyPublishers.fromPublisher: invalid Publisher")
	}
	cl, ok := params[1].(int64)
	if !ok || cl <= 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("BodyPublishers.fromPublisher: non-positive contentLength: %v", params[1]))
	}
	st := &httpBodyPublisherState{
		contentLength: cl,
		publisher:     pubObj,
	}
	if inner, ok := getBodyPublisherState(pubObj); ok {
		st.data = inner.data
		st.filePath = inner.filePath
	}
	return makeBodyPublisherObject(st)
}

func httpBodyPublishersConcat(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BodyPublishers.concat: publishers array is null")
	}
	arrObj, ok := params[0].(*object.Object)
	if !ok || arrObj.FieldTable == nil {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BodyPublishers.concat: invalid publishers array")
	}
	fld, ok := arrObj.FieldTable["value"]
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BodyPublishers.concat: missing array value")
	}
	elems, ok := fld.Fvalue.([]*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BodyPublishers.concat: expected BodyPublisher[]")
	}
	if len(elems) == 0 {
		return httpBodyPublishersNoBody(nil)
	}
	var combined []byte
	var totalLen int64
	unknownLen := false
	for _, elem := range elems {
		if elem == nil || object.IsNull(elem) {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "BodyPublishers.concat: null BodyPublisher element")
		}
		st, ok := getBodyPublisherState(elem)
		if !ok {
			unknownLen = true
			continue
		}
		if st.contentLength < 0 {
			unknownLen = true
		} else {
			totalLen += st.contentLength
		}
		b, err := getBodyPublisherBytes(elem)
		if err == nil && len(b) > 0 {
			combined = append(combined, b...)
		}
	}
	if unknownLen {
		totalLen = -1
	}
	return makeBodyPublisherObject(&httpBodyPublisherState{
		data:          combined,
		contentLength: totalLen,
	})
}

// ----------------------- HttpHeaders Methods -----------------------

func requireHttpHeaders(params []any, caller string) (*httpHeadersState, *ghelpers.GErrBlk) {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, caller+": null HttpHeaders")
	}
	obj, ok := params[0].(*object.Object)
	if !ok {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, caller+": invalid HttpHeaders")
	}
	st, ok := getHttpHeadersState(obj)
	if !ok {
		return &httpHeadersState{}, nil
	}
	return st, nil
}

func makeStringArrayListObject(vals []string) *object.Object {
	cls := "java/util/ArrayList"
	obj := object.MakeEmptyObjectWithClassName(&cls)
	slice := make([]any, len(vals))
	for i, v := range vals {
		slice[i] = object.StringObjectFromGoString(v)
	}
	obj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: slice}
	return obj
}

func httpHeadersFirstValue(params []any) any {
	st, errBlk := requireHttpHeaders(params, "HttpHeaders.firstValue")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpHeaders.firstValue: name is null")
	}
	nameObj, ok := params[1].(*object.Object)
	if !ok || !object.IsStringObject(nameObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpHeaders.firstValue: name is not a String")
	}
	name := object.GoStringFromStringObject(nameObj)
	for _, e := range st.entries {
		if strings.EqualFold(e.name, name) && len(e.values) > 0 {
			return makeOptionalObject(object.StringObjectFromGoString(e.values[0]))
		}
	}
	return makeOptionalObject(nil)
}

func httpHeadersAllValues(params []any) any {
	st, errBlk := requireHttpHeaders(params, "HttpHeaders.allValues")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpHeaders.allValues: name is null")
	}
	nameObj, ok := params[1].(*object.Object)
	if !ok || !object.IsStringObject(nameObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpHeaders.allValues: name is not a String")
	}
	name := object.GoStringFromStringObject(nameObj)
	for _, e := range st.entries {
		if strings.EqualFold(e.name, name) {
			return makeStringArrayListObject(e.values)
		}
	}
	return makeStringArrayListObject(nil)
}

func httpHeadersMap(params []any) any {
	st, errBlk := requireHttpHeaders(params, "HttpHeaders.map")
	if errBlk != nil {
		return errBlk
	}
	cls := "java/util/HashMap"
	obj := object.MakeEmptyObjectWithClassName(&cls)
	hm := make(types.DefHashMap, len(st.entries))
	for _, e := range st.entries {
		hm[e.name] = makeStringArrayListObject(e.values)
	}
	obj.FieldTable["map"] = object.Field{Ftype: types.Ref, Fvalue: hm}
	return obj
}

func httpHeadersEquals(params []any) any {
	st, errBlk := requireHttpHeaders(params, "HttpHeaders.equals")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return types.JavaBoolFalse
	}
	otherObj, ok := params[1].(*object.Object)
	if !ok {
		return types.JavaBoolFalse
	}
	other, ok := getHttpHeadersState(otherObj)
	if !ok {
		return types.JavaBoolFalse
	}
	if headersEqual(st.entries, other.entries) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func httpHeadersHashCode(params []any) any {
	st, errBlk := requireHttpHeaders(params, "HttpHeaders.hashCode")
	if errBlk != nil {
		return errBlk
	}
	return int64(headersHashCode(st.entries))
}

func httpHeadersToString(params []any) any {
	st, errBlk := requireHttpHeaders(params, "HttpHeaders.toString")
	if errBlk != nil {
		return errBlk
	}
	var sb strings.Builder
	sb.WriteString("{")
	for i, e := range st.entries {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(e.name)
		sb.WriteString("=[")
		sb.WriteString(strings.Join(e.values, ", "))
		sb.WriteString("]")
	}
	sb.WriteString("}")
	return object.StringObjectFromGoString(sb.String())
}
