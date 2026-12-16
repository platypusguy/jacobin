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
	"testing"
)

func strObj(s string) *object.Object {
	return object.StringObjectFromGoString(s)
}

func goStr(v any) string {
	if v == nil || object.IsNull(v) {
		return "<null>"
	}
	return object.GoStringFromStringObject(v.(*object.Object))
}

func TestURI_SignaturesRegistered(t *testing.T) {
	globals.InitGlobals("test")
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)

	Load_Net_URI()

	expected := []string{
		"java/net/URI.<clinit>()V",
		"java/net/URI.<init>(Ljava/lang/String;)V",
		"java/net/URI.<init>(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;ILjava/lang/String;Ljava/lang/String;Ljava/lang/String;)V",
		"java/net/URI.<init>(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)V",
		"java/net/URI.<init>(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)V",
		"java/net/URI.<init>(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)V",
		"java/net/URI.<init>(Ljava/lang/String;Ljava/lang/String;)V",
		"java/net/URI.create(Ljava/lang/String;)Ljava/net/URI;",
		"java/net/URI.parseServerAuthority()Ljava/net/URI;",
		"java/net/URI.normalize()Ljava/net/URI;",
		"java/net/URI.resolve(Ljava/net/URI;)Ljava/net/URI;",
		"java/net/URI.resolve(Ljava/lang/String;)Ljava/net/URI;",
		"java/net/URI.relativize(Ljava/net/URI;)Ljava/net/URI;",
		"java/net/URI.toURL()Ljava/net/URL;",
		"java/net/URI.getScheme()Ljava/lang/String;",
		"java/net/URI.isAbsolute()Z",
		"java/net/URI.isOpaque()Z",
		"java/net/URI.getRawSchemeSpecificPart()Ljava/lang/String;",
		"java/net/URI.getSchemeSpecificPart()Ljava/lang/String;",
		"java/net/URI.getRawAuthority()Ljava/lang/String;",
		"java/net/URI.getAuthority()Ljava/lang/String;",
		"java/net/URI.getRawUserInfo()Ljava/lang/String;",
		"java/net/URI.getUserInfo()Ljava/lang/String;",
		"java/net/URI.getHost()Ljava/lang/String;",
		"java/net/URI.getPort()I",
		"java/net/URI.getRawPath()Ljava/lang/String;",
		"java/net/URI.getPath()Ljava/lang/String;",
		"java/net/URI.getRawQuery()Ljava/lang/String;",
		"java/net/URI.getQuery()Ljava/lang/String;",
		"java/net/URI.getRawFragment()Ljava/lang/String;",
		"java/net/URI.getFragment()Ljava/lang/String;",
		"java/net/URI.equals(Ljava/lang/Object;)Z",
		"java/net/URI.hashCode()I",
		"java/net/URI.compareTo(Ljava/net/URI;)I",
		"java/net/URI.compareTo(Ljava/lang/Object;)I",
		"java/net/URI.toString()Ljava/lang/String;",
		"java/net/URI.toASCIIString()Ljava/lang/String;",
	}
	for _, sig := range expected {
		if _, ok := ghelpers.MethodSignatures[sig]; !ok {
			t.Errorf("missing URI signature: %s", sig)
		}
	}
}

func TestURI_CreateAndComponents(t *testing.T) {
	globals.InitGlobals("test")

	raw := "https://user%20name:pass@127.0.0.1:8443/echo/a%20b?k=v%2B1&x=2#frag%20ment"
	uObj := uriCreate([]any{strObj(raw)}).(*object.Object)

	if got := goStr(uriToString([]any{uObj})); got != raw {
		t.Errorf("toString() = %q, want %q", got, raw)
	}
	if got := goStr(uriGetScheme([]any{uObj})); got != "https" {
		t.Errorf("getScheme() = %q, want https", got)
	}
	if uriIsAbsolute([]any{uObj}) != types.JavaBoolTrue {
		t.Errorf("expected isAbsolute() == true")
	}
	if uriIsOpaque([]any{uObj}) != types.JavaBoolFalse {
		t.Errorf("expected isOpaque() == false")
	}
	if got := goStr(uriGetRawUserInfo([]any{uObj})); got != "user%20name:pass" {
		t.Errorf("getRawUserInfo() = %q", got)
	}
	if got := goStr(uriGetUserInfo([]any{uObj})); got != "user name:pass" {
		t.Errorf("getUserInfo() = %q", got)
	}
	if got := goStr(uriGetHost([]any{uObj})); got != "127.0.0.1" {
		t.Errorf("getHost() = %q", got)
	}
	if got := uriGetPort([]any{uObj}).(int64); got != 8443 {
		t.Errorf("getPort() = %d, want 8443", got)
	}
	if got := goStr(uriGetRawPath([]any{uObj})); got != "/echo/a%20b" {
		t.Errorf("getRawPath() = %q", got)
	}
	if got := goStr(uriGetPath([]any{uObj})); got != "/echo/a b" {
		t.Errorf("getPath() = %q", got)
	}
	if got := goStr(uriGetRawQuery([]any{uObj})); got != "k=v%2B1&x=2" {
		t.Errorf("getRawQuery() = %q", got)
	}
	if got := goStr(uriGetQuery([]any{uObj})); got != "k=v+1&x=2" {
		t.Errorf("getQuery() = %q", got)
	}
	if got := goStr(uriGetRawFragment([]any{uObj})); got != "frag%20ment" {
		t.Errorf("getRawFragment() = %q", got)
	}
	if got := goStr(uriGetFragment([]any{uObj})); got != "frag ment" {
		t.Errorf("getFragment() = %q", got)
	}
	if got, ok := GetURIString(uObj); !ok || got != raw {
		t.Errorf("GetURIString() = (%q, %v)", got, ok)
	}
}

func TestURI_IPv6AndOpaqueAndRelative(t *testing.T) {
	globals.InitGlobals("test")

	// IPv6 literal keeps brackets in getHost()
	v6 := uriCreate([]any{strObj("https://[::1]:9000/test")}).(*object.Object)
	if got := goStr(uriGetHost([]any{v6})); got != "[::1]" {
		t.Errorf("IPv6 getHost() = %q, want [::1]", got)
	}
	if got := uriGetPort([]any{v6}).(int64); got != 9000 {
		t.Errorf("IPv6 getPort() = %d, want 9000", got)
	}

	// Opaque URI
	opaque := uriCreate([]any{strObj("mailto:java-net@www.example.com#top")}).(*object.Object)
	if uriIsAbsolute([]any{opaque}) != types.JavaBoolTrue || uriIsOpaque([]any{opaque}) != types.JavaBoolTrue {
		t.Errorf("expected opaque absolute URI")
	}
	if got := goStr(uriGetSSP([]any{opaque})); got != "java-net@www.example.com" {
		t.Errorf("opaque SSP = %q", got)
	}
	if uriGetPath([]any{opaque}) != object.Null || uriGetHost([]any{opaque}) != object.Null {
		t.Errorf("opaque URI should have null path and host")
	}
	if uriGetPort([]any{opaque}).(int64) != -1 {
		t.Errorf("opaque URI port should be -1")
	}

	// Relative URI
	rel := uriCreate([]any{strObj("docs/guide.html?v=1")}).(*object.Object)
	if uriIsAbsolute([]any{rel}) != types.JavaBoolFalse || uriIsOpaque([]any{rel}) != types.JavaBoolFalse {
		t.Errorf("expected relative non-opaque URI")
	}
	if uriGetScheme([]any{rel}) != object.Null {
		t.Errorf("relative URI should have null scheme")
	}
	if got := goStr(uriGetPath([]any{rel})); got != "docs/guide.html" {
		t.Errorf("relative path = %q", got)
	}

	// file:///tmp/test has null authority
	fileURI := uriCreate([]any{strObj("file:///tmp/test")}).(*object.Object)
	if uriGetRawAuthority([]any{fileURI}) != object.Null {
		t.Errorf("expected null authority for file:///tmp/test, got %v", fileURI)
	}
	if got := goStr(uriGetPath([]any{fileURI})); got != "/tmp/test" {
		t.Errorf("file URI path = %q", got)
	}
}

func TestURI_MultiArgConstructorsAndASCII(t *testing.T) {
	globals.InitGlobals("test")

	cls := uriClassName
	u7 := object.MakeEmptyObjectWithClassName(&cls)
	if res := uriInit7([]any{u7, strObj("https"), strObj("u s"), strObj("example.com"), int64(443), strObj("/a b"), strObj("q=1 2"), strObj("f g")}); res != nil {
		t.Fatalf("uriInit7 failed: %v", res)
	}
	if got := goStr(uriToString([]any{u7})); got != "https://u%20s@example.com:443/a%20b?q=1%202#f%20g" {
		t.Errorf("uriInit7 toString() = %q", got)
	}

	u4 := object.MakeEmptyObjectWithClassName(&cls)
	if res := uriInit4([]any{u4, strObj("http"), strObj("::1"), strObj("/p"), object.Null}); res != nil {
		t.Fatalf("uriInit4 IPv6 failed: %v", res)
	}
	if got := goStr(uriToString([]any{u4})); got != "http://[::1]/p" {
		t.Errorf("uriInit4 IPv6 toString() = %q", got)
	}

	u3 := object.MakeEmptyObjectWithClassName(&cls)
	if res := uriInit3([]any{u3, strObj("urn"), strObj("isbn:0451450523"), object.Null}); res != nil {
		t.Fatalf("uriInit3 failed: %v", res)
	}
	if uriIsOpaque([]any{u3}) != types.JavaBoolTrue {
		t.Errorf("expected urn to be opaque")
	}

	// Non-ASCII toASCIIString
	uUni := uriCreate([]any{strObj("https://example.com/caf\u00e9")}).(*object.Object)
	if got := goStr(uriToASCIIString([]any{uUni})); got != "https://example.com/caf%C3%A9" {
		t.Errorf("toASCIIString() = %q", got)
	}
}

func TestURI_NormalizeResolveRelativize(t *testing.T) {
	globals.InitGlobals("test")

	u := uriCreate([]any{strObj("https://example.com/a/b/../c/./d")}).(*object.Object)
	norm := uriNormalize([]any{u}).(*object.Object)
	if got := goStr(uriToString([]any{norm})); got != "https://example.com/a/c/d" {
		t.Errorf("normalize() = %q", got)
	}

	base := uriCreate([]any{strObj("https://example.com/a/b/c")}).(*object.Object)
	res1 := uriResolveString([]any{base, strObj("../d/e")}).(*object.Object)
	if got := goStr(uriToString([]any{res1})); got != "https://example.com/a/d/e" {
		t.Errorf("resolve(../d/e) = %q", got)
	}
	res2 := uriResolveString([]any{base, strObj("/root")}).(*object.Object)
	if got := goStr(uriToString([]any{res2})); got != "https://example.com/root" {
		t.Errorf("resolve(/root) = %q", got)
	}

	dirBase := uriCreate([]any{strObj("https://example.com/a/b/")}).(*object.Object)
	child := uriCreate([]any{strObj("https://example.com/a/b/c/d?x=1")}).(*object.Object)
	rel := uriRelativize([]any{dirBase, child}).(*object.Object)
	if got := goStr(uriToString([]any{rel})); got != "c/d?x=1" {
		t.Errorf("relativize() = %q", got)
	}
}

func TestURI_EqualsHashCodeCompareTo(t *testing.T) {
	globals.InitGlobals("test")

	a := uriCreate([]any{strObj("HTTPS://Example.COM:443/a%2fb")}).(*object.Object)
	b := uriCreate([]any{strObj("https://example.com:443/a%2Fb")}).(*object.Object)
	c := uriCreate([]any{strObj("https://example.com:8443/a%2Fb")}).(*object.Object)

	if uriEquals([]any{a, b}) != types.JavaBoolTrue {
		t.Errorf("expected a.equals(b) == true")
	}
	if uriHashCode([]any{a}).(int64) != uriHashCode([]any{b}).(int64) {
		t.Errorf("expected equal URIs to have equal hashCode")
	}
	if uriEquals([]any{a, c}) != types.JavaBoolFalse {
		t.Errorf("expected a.equals(c) == false")
	}
	if uriCompareTo([]any{a, c}).(int64) >= 0 {
		t.Errorf("expected a.compareTo(c) < 0")
	}
	if uriCompareTo([]any{c, a}).(int64) <= 0 {
		t.Errorf("expected c.compareTo(a) > 0")
	}
}

func TestURI_Errors(t *testing.T) {
	globals.InitGlobals("test")

	// Null string -> NullPointerException
	if res := uriCreate([]any{object.Null}); res == nil {
		t.Fatalf("expected NPE")
	} else if gerr, ok := res.(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE, got %v", res)
	}

	// Invalid URI in create -> IllegalArgumentException
	if res := uriCreate([]any{strObj("http://exa mple.com")}); res == nil {
		t.Fatalf("expected IAE")
	} else if gerr, ok := res.(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IAE, got %v", res)
	}

	// Invalid URI in constructor -> URISyntaxException
	cls := uriClassName
	u := object.MakeEmptyObjectWithClassName(&cls)
	if res := uriInitString([]any{u, strObj("http://exa mple.com")}); res == nil {
		t.Fatalf("expected URISyntaxException")
	} else if gerr, ok := res.(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.URISyntaxException {
		t.Fatalf("expected URISyntaxException, got %v", res)
	}

	// Malformed percent escape -> URISyntaxException
	if res := uriInitString([]any{u, strObj("https://example.com/%2")}); res == nil {
		t.Fatalf("expected URISyntaxException")
	} else if gerr, ok := res.(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.URISyntaxException {
		t.Fatalf("expected URISyntaxException, got %v", res)
	}

	// Relative path in absolute URI -> URISyntaxException
	if res := uriInit7([]any{u, strObj("http"), object.Null, strObj("example.com"), int64(-1), strObj("rel"), object.Null, object.Null}); res == nil {
		t.Fatalf("expected URISyntaxException")
	} else if gerr, ok := res.(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.URISyntaxException {
		t.Fatalf("expected URISyntaxException, got %v", res)
	}
}
