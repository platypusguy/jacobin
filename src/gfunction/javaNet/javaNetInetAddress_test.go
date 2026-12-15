package javaNet

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"testing"
)

func TestLoad_Net_InetAddress_RegistersAllMethods(t *testing.T) {
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)

	Load_Net_InetAddress()

	if len(ghelpers.MethodSignatures) == 0 {
		t.Fatalf("expected method signatures to be registered")
	}

	if _, ok := ghelpers.MethodSignatures["java/net/InetAddress.<clinit>()V"]; !ok {
		t.Fatalf("expected <clinit> to be registered")
	}

	getByName, ok := ghelpers.MethodSignatures["java/net/InetAddress.getByName(Ljava/lang/String;)Ljava/net/InetAddress;"]
	if !ok {
		t.Fatalf("expected getByName() to be registered")
	}
	if getByName.ParamSlots != 1 {
		t.Errorf("expected getByName() ParamSlots 1, got %d", getByName.ParamSlots)
	}
}

func TestInetAddress_LoopbackAndLiterals(t *testing.T) {
	globals.InitGlobals("test")

	lb := inetAddressGetLoopbackAddress(nil).(*object.Object)
	if got := object.GoStringFromStringObject(inetAddressGetHostAddress([]any{lb}).(*object.Object)); got != "127.0.0.1" {
		t.Fatalf("expected 127.0.0.1, got %q", got)
	}
	if got := object.GoStringFromStringObject(inetAddressToString([]any{lb}).(*object.Object)); got != "localhost/127.0.0.1" {
		t.Fatalf("expected localhost/127.0.0.1, got %q", got)
	}
	if inetAddressIsLoopbackAddress([]any{lb}) != types.JavaBoolTrue {
		t.Errorf("expected loopback true")
	}
	if inetAddressIsReachable([]any{lb, int64(1000)}) != types.JavaBoolTrue {
		t.Errorf("expected loopback reachable")
	}

	// getByName(null) returns loopback
	byNull := inetAddressGetByName([]any{object.Null}).(*object.Object)
	if inetAddressEquals([]any{lb, byNull}) != types.JavaBoolTrue {
		t.Errorf("expected getByName(null) to equal loopback")
	}

	// getByName with literal IPv4 has empty hostName in toString
	lit4 := inetAddressGetByName([]any{object.StringObjectFromGoString("127.0.0.1")}).(*object.Object)
	if got := object.GoStringFromStringObject(inetAddressToString([]any{lit4}).(*object.Object)); got != "/127.0.0.1" {
		t.Errorf("expected /127.0.0.1, got %q", got)
	}
	if inetAddressEquals([]any{lb, lit4}) != types.JavaBoolTrue {
		t.Errorf("expected 127.0.0.1 to equal loopback")
	}
	if inetAddressHashCode([]any{lb}) != inetAddressHashCode([]any{lit4}) {
		t.Errorf("expected equal InetAddresses to have identical hashCode")
	}

	// ofLiteral IPv6
	lit6 := inetAddressOfLiteral([]any{object.StringObjectFromGoString("::1")}).(*object.Object)
	if inetAddressIsLoopbackAddress([]any{lit6}) != types.JavaBoolTrue {
		t.Errorf("expected ::1 to be loopback")
	}
	if errBlk, ok := inetAddressOfLiteral([]any{object.StringObjectFromGoString("not-an-ip")}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("expected IllegalArgumentException for invalid literal, got %v", errBlk)
	}
	if errBlk, ok := inetAddressOfLiteral([]any{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NullPointerException for null literal, got %v", errBlk)
	}
}

func TestInetAddress_GetByAddressAndPredicates(t *testing.T) {
	globals.InitGlobals("test")

	// Valid IPv4
	raw := object.JavaByteArrayFromGoByteArray([]byte{192, 168, 1, 10})
	arrObj := object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, raw)
	addr := inetAddressGetByAddress([]any{arrObj}).(*object.Object)
	if got := object.GoStringFromStringObject(inetAddressGetHostAddress([]any{addr}).(*object.Object)); got != "192.168.1.10" {
		t.Fatalf("expected 192.168.1.10, got %q", got)
	}
	if inetAddressIsSiteLocalAddress([]any{addr}) != types.JavaBoolTrue {
		t.Errorf("expected 192.168.1.10 to be site-local")
	}
	if inetAddressIsMulticastAddress([]any{addr}) != types.JavaBoolFalse {
		t.Errorf("expected 192.168.1.10 not multicast")
	}

	// Multicast IPv4
	mcRaw := object.JavaByteArrayFromGoByteArray([]byte{224, 0, 0, 1})
	mcAddr := inetAddressGetByAddress([]any{object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, mcRaw)}).(*object.Object)
	if inetAddressIsMulticastAddress([]any{mcAddr}) != types.JavaBoolTrue {
		t.Errorf("expected 224.0.0.1 to be multicast")
	}
	if inetAddressIsMCLinkLocal([]any{mcAddr}) != types.JavaBoolTrue {
		t.Errorf("expected 224.0.0.1 to be MC link-local")
	}

	// Wildcard 0.0.0.0
	zero := makeWildcardInetAddress()
	if inetAddressIsAnyLocalAddress([]any{zero}) != types.JavaBoolTrue {
		t.Errorf("expected 0.0.0.0 to be anyLocal")
	}

	// Invalid byte array length -> UnknownHostException
	badRaw := object.JavaByteArrayFromGoByteArray([]byte{1, 2, 3})
	badArr := object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, badRaw)
	if errBlk, ok := inetAddressGetByAddress([]any{badArr}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.UnknownHostException {
		t.Errorf("expected UnknownHostException for 3-byte address, got %v", errBlk)
	}

	// UnknownHostException for unresolvable host
	if errBlk, ok := inetAddressGetByName([]any{object.StringObjectFromGoString("nonexistent.invalid.jacobin.test")}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.UnknownHostException {
		t.Errorf("expected UnknownHostException for invalid host, got %v", errBlk)
	}

	// getAllByName("127.0.0.1")
	allObj := inetAddressGetAllByName([]any{object.StringObjectFromGoString("127.0.0.1")}).(*object.Object)
	slice := allObj.FieldTable["value"].Fvalue.([]*object.Object)
	if len(slice) != 1 {
		t.Fatalf("expected 1 address, got %d", len(slice))
	}

	// Negative timeout for isReachable
	if errBlk, ok := inetAddressIsReachable([]any{addr, int64(-1)}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("expected IllegalArgumentException for negative timeout, got %v", errBlk)
	}
}
