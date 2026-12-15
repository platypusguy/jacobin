package javaNet

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"testing"
)

func TestLoad_Net_InetSocketAddress_RegistersAllMethods(t *testing.T) {
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)

	Load_Net_InetSocketAddress()

	if _, ok := ghelpers.MethodSignatures["java/net/InetSocketAddress.<clinit>()V"]; !ok {
		t.Fatalf("expected <clinit> to be registered")
	}
	if _, ok := ghelpers.MethodSignatures["java/net/InetSocketAddress.<init>(I)V"]; !ok {
		t.Fatalf("expected <init>(I)V to be registered")
	}
	if _, ok := ghelpers.MethodSignatures["java/net/InetSocketAddress.getPort()I"]; !ok {
		t.Fatalf("expected getPort()I to be registered")
	}
}

func TestInetSocketAddress_ConstructorsAndMethods(t *testing.T) {
	globals.InitGlobals("test")

	cls := inetSocketAddressClassName
	// (int) constructor
	isa1 := object.MakeEmptyObjectWithClassName(&cls)
	if res := inetSocketAddressInitPort([]any{isa1, int64(8080)}); res != nil {
		t.Fatalf("init(port) failed: %v", res)
	}
	if inetSocketAddressGetPort([]any{isa1}) != int64(8080) {
		t.Errorf("expected port 8080, got %v", inetSocketAddressGetPort([]any{isa1}))
	}
	if inetSocketAddressIsUnresolved([]any{isa1}) != types.JavaBoolFalse {
		t.Errorf("expected resolved")
	}

	// Out of range port
	isaBad := object.MakeEmptyObjectWithClassName(&cls)
	if errBlk, ok := inetSocketAddressInitPort([]any{isaBad, int64(70000)}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("expected IllegalArgumentException for port 70000, got %v", errBlk)
	}

	// (String, int) resolved
	isa2 := object.MakeEmptyObjectWithClassName(&cls)
	if res := inetSocketAddressInitHostPort([]any{isa2, object.StringObjectFromGoString("127.0.0.1"), int64(9090)}); res != nil {
		t.Fatalf("init(host, port) failed: %v", res)
	}
	if inetSocketAddressIsUnresolved([]any{isa2}) != types.JavaBoolFalse {
		t.Errorf("expected 127.0.0.1:9090 resolved")
	}
	if got := object.GoStringFromStringObject(inetSocketAddressToString([]any{isa2}).(*object.Object)); got != "/127.0.0.1:9090" {
		t.Errorf("expected /127.0.0.1:9090, got %q", got)
	}

	// createUnresolved
	unres := inetSocketAddressCreateUnresolved([]any{object.StringObjectFromGoString("example.invalid"), int64(443)}).(*object.Object)
	if inetSocketAddressIsUnresolved([]any{unres}) != types.JavaBoolTrue {
		t.Errorf("expected unresolved")
	}
	if inetSocketAddressGetAddress([]any{unres}) != object.Null {
		t.Errorf("expected null address for unresolved")
	}
	if got := object.GoStringFromStringObject(inetSocketAddressGetHostString([]any{unres}).(*object.Object)); got != "example.invalid" {
		t.Errorf("expected example.invalid, got %q", got)
	}
	if got := object.GoStringFromStringObject(inetSocketAddressToString([]any{unres}).(*object.Object)); got != "example.invalid/<unresolved>:443" {
		t.Errorf("expected example.invalid/<unresolved>:443, got %q", got)
	}

	// equals and hashCode
	unres2 := inetSocketAddressCreateUnresolved([]any{object.StringObjectFromGoString("EXAMPLE.INVALID"), int64(443)}).(*object.Object)
	if inetSocketAddressEquals([]any{unres, unres2}) != types.JavaBoolTrue {
		t.Errorf("expected case-insensitive equality for unresolved InetSocketAddress")
	}
	if inetSocketAddressHashCode([]any{unres}) != inetSocketAddressHashCode([]any{unres2}) {
		t.Errorf("expected matching hashCodes")
	}
}
