/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaNet

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func makeTestURI(t *testing.T, raw string) *object.Object {
	t.Helper()
	res := uriCreate([]any{object.StringObjectFromGoString(raw)})
	obj, ok := res.(*object.Object)
	if !ok {
		t.Fatalf("uriCreate(%q) failed: %v", raw, res)
	}
	return obj
}

func makeTestCharset(name string) *object.Object {
	cls := "java/nio/charset/Charset"
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable["name"] = object.Field{
		Ftype:  types.StringClassRef,
		Fvalue: object.StringObjectFromGoString(name),
	}
	return obj
}

func TestLoad_Net_Http_HttpRequest_RegistersSignatures(t *testing.T) {
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()

	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)
	Load_Net_Http_HttpRequest()

	expectedMethods := []string{
		// java.net.http.HttpRequest
		"java/net/http/HttpRequest.<clinit>()V",
		"java/net/http/HttpRequest.<init>()V",
		"java/net/http/HttpRequest.bodyPublisher()Ljava/util/Optional;",
		"java/net/http/HttpRequest.equals(Ljava/lang/Object;)Z",
		"java/net/http/HttpRequest.expectContinue()Z",
		"java/net/http/HttpRequest.hashCode()I",
		"java/net/http/HttpRequest.headers()Ljava/net/http/HttpHeaders;",
		"java/net/http/HttpRequest.method()Ljava/lang/String;",
		"java/net/http/HttpRequest.newBuilder()Ljava/net/http/HttpRequest$Builder;",
		"java/net/http/HttpRequest.newBuilder(Ljava/net/URI;)Ljava/net/http/HttpRequest$Builder;",
		"java/net/http/HttpRequest.newBuilder(Ljava/net/http/HttpRequest;Ljava/util/function/BiPredicate;)Ljava/net/http/HttpRequest$Builder;",
		"java/net/http/HttpRequest.timeout()Ljava/util/Optional;",
		"java/net/http/HttpRequest.toString()Ljava/lang/String;",
		"java/net/http/HttpRequest.uri()Ljava/net/URI;",
		"java/net/http/HttpRequest.version()Ljava/util/Optional;",

		// java.net.http.HttpRequest$Builder
		"java/net/http/HttpRequest$Builder.<clinit>()V",
		"java/net/http/HttpRequest$Builder.DELETE()Ljava/net/http/HttpRequest$Builder;",
		"java/net/http/HttpRequest$Builder.GET()Ljava/net/http/HttpRequest$Builder;",
		"java/net/http/HttpRequest$Builder.HEAD()Ljava/net/http/HttpRequest$Builder;",
		"java/net/http/HttpRequest$Builder.POST(Ljava/net/http/HttpRequest$BodyPublisher;)Ljava/net/http/HttpRequest$Builder;",
		"java/net/http/HttpRequest$Builder.PUT(Ljava/net/http/HttpRequest$BodyPublisher;)Ljava/net/http/HttpRequest$Builder;",
		"java/net/http/HttpRequest$Builder.build()Ljava/net/http/HttpRequest;",
		"java/net/http/HttpRequest$Builder.copy()Ljava/net/http/HttpRequest$Builder;",
		"java/net/http/HttpRequest$Builder.expectContinue(Z)Ljava/net/http/HttpRequest$Builder;",
		"java/net/http/HttpRequest$Builder.header(Ljava/lang/String;Ljava/lang/String;)Ljava/net/http/HttpRequest$Builder;",
		"java/net/http/HttpRequest$Builder.headers([Ljava/lang/String;)Ljava/net/http/HttpRequest$Builder;",
		"java/net/http/HttpRequest$Builder.method(Ljava/lang/String;Ljava/net/http/HttpRequest$BodyPublisher;)Ljava/net/http/HttpRequest$Builder;",
		"java/net/http/HttpRequest$Builder.setHeader(Ljava/lang/String;Ljava/lang/String;)Ljava/net/http/HttpRequest$Builder;",
		"java/net/http/HttpRequest$Builder.timeout(Ljava/time/Duration;)Ljava/net/http/HttpRequest$Builder;",
		"java/net/http/HttpRequest$Builder.uri(Ljava/net/URI;)Ljava/net/http/HttpRequest$Builder;",
		"java/net/http/HttpRequest$Builder.version(Ljava/net/http/HttpClient$Version;)Ljava/net/http/HttpRequest$Builder;",

		// java.net.http.HttpRequest$BodyPublisher
		"java/net/http/HttpRequest$BodyPublisher.<clinit>()V",
		"java/net/http/HttpRequest$BodyPublisher.contentLength()J",

		// java.net.http.HttpRequest$BodyPublishers
		"java/net/http/HttpRequest$BodyPublishers.<clinit>()V",
		"java/net/http/HttpRequest$BodyPublishers.<init>()V",
		"java/net/http/HttpRequest$BodyPublishers.concat([Ljava/net/http/HttpRequest$BodyPublisher;)Ljava/net/http/HttpRequest$BodyPublisher;",
		"java/net/http/HttpRequest$BodyPublishers.fromPublisher(Ljava/util/concurrent/Flow$Publisher;)Ljava/net/http/HttpRequest$BodyPublisher;",
		"java/net/http/HttpRequest$BodyPublishers.fromPublisher(Ljava/util/concurrent/Flow$Publisher;J)Ljava/net/http/HttpRequest$BodyPublisher;",
		"java/net/http/HttpRequest$BodyPublishers.noBody()Ljava/net/http/HttpRequest$BodyPublisher;",
		"java/net/http/HttpRequest$BodyPublishers.ofByteArray([B)Ljava/net/http/HttpRequest$BodyPublisher;",
		"java/net/http/HttpRequest$BodyPublishers.ofByteArray([BII)Ljava/net/http/HttpRequest$BodyPublisher;",
		"java/net/http/HttpRequest$BodyPublishers.ofByteArrays(Ljava/lang/Iterable;)Ljava/net/http/HttpRequest$BodyPublisher;",
		"java/net/http/HttpRequest$BodyPublishers.ofFile(Ljava/nio/file/Path;)Ljava/net/http/HttpRequest$BodyPublisher;",
		"java/net/http/HttpRequest$BodyPublishers.ofInputStream(Ljava/util/function/Supplier;)Ljava/net/http/HttpRequest$BodyPublisher;",
		"java/net/http/HttpRequest$BodyPublishers.ofString(Ljava/lang/String;)Ljava/net/http/HttpRequest$BodyPublisher;",
		"java/net/http/HttpRequest$BodyPublishers.ofString(Ljava/lang/String;Ljava/nio/charset/Charset;)Ljava/net/http/HttpRequest$BodyPublisher;",

		// java.net.http.HttpHeaders
		"java/net/http/HttpHeaders.<clinit>()V",
		"java/net/http/HttpHeaders.firstValue(Ljava/lang/String;)Ljava/util/Optional;",
		"java/net/http/HttpHeaders.allValues(Ljava/lang/String;)Ljava/util/List;",
		"java/net/http/HttpHeaders.map()Ljava/util/Map;",
		"java/net/http/HttpHeaders.equals(Ljava/lang/Object;)Z",
		"java/net/http/HttpHeaders.hashCode()I",
		"java/net/http/HttpHeaders.toString()Ljava/lang/String;",
	}

	trapPtr := reflect.ValueOf(ghelpers.TrapFunction).Pointer()
	for _, sig := range expectedMethods {
		meth, ok := ghelpers.MethodSignatures[sig]
		if !ok {
			t.Errorf("missing signature: %s", sig)
			continue
		}
		if meth.GFunction == nil {
			t.Errorf("nil GFunction for signature: %s", sig)
			continue
		}
		if reflect.ValueOf(meth.GFunction).Pointer() == trapPtr {
			t.Errorf("signature %s is still trapped", sig)
		}
	}

	if len(ghelpers.MethodSignatures) != len(expectedMethods) {
		t.Errorf("expected %d signatures, got %d", len(expectedMethods), len(ghelpers.MethodSignatures))
	}
}

func TestHttpRequestBuilderAndAccessors(t *testing.T) {
	globals.InitGlobals("test")
	ensureHttpClientVersionInited()

	uriObj := makeTestURI(t, "https://127.0.0.1:8443/echo")
	builder := httpRequestNewBuilderURI([]any{uriObj}).(*object.Object)

	durObj := makeTestDuration(5, 0)
	if res := httpRequestBuilderTimeout([]any{builder, durObj}); res != builder {
		t.Fatalf("timeout did not return builder: %v", res)
	}
	if res := httpRequestBuilderExpectContinue([]any{builder, types.JavaBoolTrue}); res != builder {
		t.Fatalf("expectContinue did not return builder: %v", res)
	}
	if res := httpRequestBuilderVersion([]any{builder, httpClientVersionInstances[0]}); res != builder {
		t.Fatalf("version did not return builder: %v", res)
	}
	if res := httpRequestBuilderHeader([]any{builder, object.StringObjectFromGoString("X-Test"), object.StringObjectFromGoString("one")}); res != builder {
		t.Fatalf("header 1 failed: %v", res)
	}
	if res := httpRequestBuilderHeader([]any{builder, object.StringObjectFromGoString("x-test"), object.StringObjectFromGoString("two")}); res != builder {
		t.Fatalf("header 2 failed: %v", res)
	}
	if res := httpRequestBuilderSetHeader([]any{builder, object.StringObjectFromGoString("Content-Type"), object.StringObjectFromGoString("text/plain; charset=utf-8")}); res != builder {
		t.Fatalf("setHeader failed: %v", res)
	}

	bp := httpBodyPublishersOfStringCharset([]any{
		object.StringObjectFromGoString("hello world"),
		makeTestCharset("UTF-8"),
	}).(*object.Object)
	if cl := httpBodyPublisherContentLength([]any{bp}); cl != int64(11) {
		t.Fatalf("expected contentLength 11, got %v", cl)
	}

	if res := httpRequestBuilderPost([]any{builder, bp}); res != builder {
		t.Fatalf("POST did not return builder: %v", res)
	}

	// Copy before mutating
	copiedBuilder := httpRequestBuilderCopy([]any{builder}).(*object.Object)
	httpRequestBuilderGet([]any{copiedBuilder})

	req := httpRequestBuilderBuild([]any{builder}).(*object.Object)
	reqCopy := httpRequestBuilderBuild([]any{copiedBuilder}).(*object.Object)

	if got := object.GoStringFromStringObject(httpRequestMethod([]any{req}).(*object.Object)); got != "POST" {
		t.Fatalf("expected POST, got %q", got)
	}
	if got := object.GoStringFromStringObject(httpRequestMethod([]any{reqCopy}).(*object.Object)); got != "GET" {
		t.Fatalf("expected copied builder to build GET, got %q", got)
	}
	if httpRequestURI([]any{req}) != uriObj {
		t.Fatalf("uri mismatch")
	}
	if httpRequestExpectContinue([]any{req}) != types.JavaBoolTrue {
		t.Fatalf("expected expectContinue=true")
	}
	if opt := httpRequestTimeout([]any{req}).(*object.Object); opt.FieldTable["value"].Fvalue != durObj {
		t.Fatalf("timeout Optional mismatch")
	}
	if opt := httpRequestVersion([]any{req}).(*object.Object); opt.FieldTable["value"].Fvalue != httpClientVersionInstances[0] {
		t.Fatalf("version Optional mismatch")
	}
	if opt := httpRequestBodyPublisher([]any{req}).(*object.Object); opt.FieldTable["value"].Fvalue != bp {
		t.Fatalf("bodyPublisher Optional mismatch")
	}

	hdrs := httpRequestHeaders([]any{req}).(*object.Object)
	fvOpt := httpHeadersFirstValue([]any{hdrs, object.StringObjectFromGoString("content-type")}).(*object.Object)
	if got := object.GoStringFromStringObject(fvOpt.FieldTable["value"].Fvalue.(*object.Object)); got != "text/plain; charset=utf-8" {
		t.Fatalf("firstValue mismatch: %q", got)
	}
	allList := httpHeadersAllValues([]any{hdrs, object.StringObjectFromGoString("X-TEST")}).(*object.Object)
	vals := allList.FieldTable["value"].Fvalue.([]any)
	if len(vals) != 2 {
		t.Fatalf("expected 2 values for X-Test, got %d", len(vals))
	}

	// equals / hashCode / toString
	req2 := httpRequestBuilderBuild([]any{builder}).(*object.Object)
	if httpRequestEquals([]any{req, req2}) != types.JavaBoolTrue {
		t.Fatalf("expected identical requests to be equal")
	}
	if httpRequestHashCode([]any{req}) != httpRequestHashCode([]any{req2}) {
		t.Fatalf("expected identical requests to have same hashCode")
	}
	if httpRequestEquals([]any{req, reqCopy}) != types.JavaBoolFalse {
		t.Fatalf("expected POST and GET requests not to be equal")
	}
	if got := object.GoStringFromStringObject(httpRequestToString([]any{req}).(*object.Object)); got != "https://127.0.0.1:8443/echo POST" {
		t.Fatalf("unexpected toString: %q", got)
	}
}

func TestHttpRequestValidationErrors(t *testing.T) {
	globals.InitGlobals("test")

	// Missing URI on build()
	b := httpRequestNewBuilder(nil).(*object.Object)
	if gerr, ok := httpRequestBuilderBuild([]any{b}).(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.IllegalStateException {
		t.Fatalf("expected IllegalStateException on build without URI, got %v", gerr)
	}

	// Non-HTTP URI
	ftpURI := makeTestURI(t, "ftp://example.com/file")
	if gerr, ok := httpRequestNewBuilderURI([]any{ftpURI}).(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for ftp URI, got %v", gerr)
	}

	// Non-positive timeout
	zeroDur := makeTestDuration(0, 0)
	if gerr, ok := httpRequestBuilderTimeout([]any{b, zeroDur}).(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for zero timeout, got %v", gerr)
	}

	// Invalid header name
	if gerr, ok := httpRequestBuilderHeader([]any{b, object.StringObjectFromGoString("Bad Name"), object.StringObjectFromGoString("v")}).(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for bad header name, got %v", gerr)
	}

	// Odd-length headers(...)
	oddArr := object.MakePrimitiveObject("[Ljava/lang/String;", types.RefArray, []*object.Object{object.StringObjectFromGoString("OnlyKey")})
	if gerr, ok := httpRequestBuilderHeaders([]any{b, oddArr}).(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for odd headers array, got %v", gerr)
	}
}

func TestBodyPublishersAllVariants(t *testing.T) {
	globals.InitGlobals("test")

	// noBody
	nb := httpBodyPublishersNoBody(nil).(*object.Object)
	if httpBodyPublisherContentLength([]any{nb}) != int64(0) {
		t.Fatalf("noBody length should be 0")
	}

	// ofByteArray + range
	jb := object.JavaByteArrayFromGoByteArray([]byte("abcdef"))
	arrObj := object.MakePrimitiveObject("[B", "[B", jb)
	bpFull := httpBodyPublishersOfByteArray([]any{arrObj}).(*object.Object)
	if httpBodyPublisherContentLength([]any{bpFull}) != int64(6) {
		t.Fatalf("expected length 6")
	}
	bpRange := httpBodyPublishersOfByteArrayRange([]any{arrObj, int64(1), int64(3)}).(*object.Object)
	bRange, _ := getBodyPublisherBytes(bpRange)
	if string(bRange) != "bcd" {
		t.Fatalf("expected 'bcd', got %q", string(bRange))
	}
	if gerr, ok := httpBodyPublishersOfByteArrayRange([]any{arrObj, int64(4), int64(5)}).(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.IndexOutOfBoundsException {
		t.Fatalf("expected IndexOutOfBoundsException, got %v", gerr)
	}

	// concat
	bp1 := httpBodyPublishersOfString([]any{object.StringObjectFromGoString("foo")}).(*object.Object)
	bp2 := httpBodyPublishersOfString([]any{object.StringObjectFromGoString("bar")}).(*object.Object)
	pubArr := object.MakePrimitiveObject("[Ljava/net/http/HttpRequest$BodyPublisher;", types.RefArray, []*object.Object{bp1, bp2})
	bpCat := httpBodyPublishersConcat([]any{pubArr}).(*object.Object)
	if httpBodyPublisherContentLength([]any{bpCat}) != int64(6) {
		t.Fatalf("expected concat length 6")
	}
	catBytes, _ := getBodyPublisherBytes(bpCat)
	if string(catBytes) != "foobar" {
		t.Fatalf("expected 'foobar', got %q", string(catBytes))
	}

	// ofFile
	tmpFile := filepath.Join(t.TempDir(), "body.txt")
	if err := os.WriteFile(tmpFile, []byte("file-body"), 0644); err != nil {
		t.Fatalf("write temp file: %v", err)
	}
	pathCls := "java/nio/file/Path"
	pathObj := object.MakeEmptyObjectWithClassName(&pathCls)
	pathObj.FieldTable["value"] = object.Field{Ftype: types.StringClassName, Fvalue: object.StringObjectFromGoString(tmpFile)}
	bpFile := httpBodyPublishersOfFile([]any{pathObj}).(*object.Object)
	if httpBodyPublisherContentLength([]any{bpFile}) != int64(9) {
		t.Fatalf("expected file length 9")
	}
	fb, err := getBodyPublisherBytes(bpFile)
	if err != nil || string(fb) != "file-body" {
		t.Fatalf("expected 'file-body', got %q (err=%v)", string(fb), err)
	}

	// ofFile missing -> FileNotFoundException
	missingPath := object.MakeEmptyObjectWithClassName(&pathCls)
	missingPath.FieldTable["value"] = object.Field{Ftype: types.StringClassName, Fvalue: object.StringObjectFromGoString(filepath.Join(t.TempDir(), "missing.txt"))}
	if gerr, ok := httpBodyPublishersOfFile([]any{missingPath}).(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.FileNotFoundException {
		t.Fatalf("expected FileNotFoundException, got %v", gerr)
	}
}
