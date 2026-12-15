/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaSecurity

import (
	"encoding/pem"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"testing"
	"time"
)

func makeJavaCharArray(s string) *object.Object {
	chars := make([]int64, len(s))
	for i, r := range s {
		chars[i] = int64(r)
	}
	return object.MakePrimitiveObject(types.CharArray, types.CharArray, chars)
}

func makeByteArrayOutputStream() *object.Object {
	cn := "java/io/ByteArrayOutputStream"
	obj := object.MakeEmptyObjectWithClassName(&cn)
	obj.FieldTable["buf"] = object.Field{Ftype: "[B", Fvalue: make([]types.JavaByte, 32)}
	obj.FieldTable["count"] = object.Field{Ftype: "I", Fvalue: int64(0)}
	return obj
}

func makeByteArrayInputStream(raw []byte) *object.Object {
	cn := "java/io/ByteArrayInputStream"
	obj := object.MakeEmptyObjectWithClassName(&cn)
	obj.FieldTable["buf"] = object.Field{Ftype: "[B", Fvalue: object.JavaByteArrayFromGoByteArray(raw)}
	obj.FieldTable["pos"] = object.Field{Ftype: "I", Fvalue: int64(0)}
	obj.FieldTable["count"] = object.Field{Ftype: "I", Fvalue: int64(len(raw))}
	return obj
}

func TestJKSPasswordBytesUsesUTF16BE(t *testing.T) {
	got := jksPasswordBytes("päss😀")
	want := []byte{
		0x00, 'p',
		0x00, 0xE4,
		0x00, 's',
		0x00, 's',
		0xD8, 0x3D,
		0xDE, 0x00,
	}
	if string(got) != string(want) {
		t.Fatalf("jksPasswordBytes() = % x, want % x", got, want)
	}
}

func TestKeyStoreLifecycleAndJKSRoundTrip(t *testing.T) {
	globals.InitGlobals("test")
	Load_Security_Provider()
	Load_Security_Cert_Certificate()
	Load_Security_Cert_X509Certificate()
	Load_Security_KeyStore()

	// getDefaultType
	defType := object.GoStringFromStringObject(keyStoreGetDefaultType(nil).(*object.Object))
	if defType != "jks" {
		t.Fatalf("expected default type jks, got %s", defType)
	}

	// getInstance invalid type -> KeyStoreException
	if res := keyStoreGetInstance([]any{object.StringObjectFromGoString("NOSUCHTYPE")}); res == nil {
		t.Fatalf("expected KeyStoreException for unknown type")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.KeyStoreException {
		t.Fatalf("expected KeyStoreException, got %v", res)
	}

	// PKCS12 is not supported and must fail with a clear KeyStoreException.
	if res := keyStoreGetInstance([]any{object.StringObjectFromGoString("PKCS12")}); res == nil {
		t.Fatalf("expected KeyStoreException for unsupported PKCS12 type")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.KeyStoreException || errBlk.ErrMsg != "KeyStore type PKCS12 is not supported" {
		t.Fatalf("expected clear KeyStoreException for PKCS12, got %v", res)
	}

	// getInstance JKS
	ksObj := keyStoreGetInstance([]any{object.StringObjectFromGoString("JKS")}).(*object.Object)
	if got := object.GoStringFromStringObject(keyStoreGetType([]any{ksObj}).(*object.Object)); got != "JKS" {
		t.Fatalf("expected type JKS, got %s", got)
	}

	// Uninitialized KeyStore must throw KeyStoreException
	if res := keyStoreSize([]any{ksObj}); res == nil {
		t.Fatalf("expected KeyStoreException on uninitialized keystore")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.KeyStoreException {
		t.Fatalf("expected KeyStoreException, got %v", res)
	}

	// load(null, null) initializes empty KeyStore
	if res := keyStoreLoad([]any{ksObj, object.Null, object.Null}); res != nil {
		t.Fatalf("expected load(null, null) to succeed, got %v", res)
	}
	if sz := keyStoreSize([]any{ksObj}).(int64); sz != 0 {
		t.Fatalf("expected size 0, got %d", sz)
	}

	// Generate CA cert and server cert/key
	now := time.Now()
	caCert, _ := generateTestCertPair(t, now.Add(-time.Hour), now.Add(24*time.Hour), true)
	srvCert, srvPriv := generateTestCertPair(t, now.Add(-time.Hour), now.Add(24*time.Hour), false)

	caCertObj := NewX509CertificateObject(caCert)
	srvCertObj := NewX509CertificateObject(srvCert)
	srvPrivObj, err := PrivateKeyObjectFromGoKey(srvPriv)
	if err != nil {
		t.Fatalf("PrivateKeyObjectFromGoKey failed: %v", err)
	}

	// setCertificateEntry
	if res := keyStoreSetCertificateEntry([]any{ksObj, object.StringObjectFromGoString("MyCA"), caCertObj}); res != nil {
		t.Fatalf("setCertificateEntry failed: %v", res)
	}
	if contains := keyStoreContainsAlias([]any{ksObj, object.StringObjectFromGoString("myca")}); contains != types.JavaBoolTrue {
		t.Fatalf("expected case-insensitive alias match")
	}
	if isCert := keyStoreIsCertificateEntry([]any{ksObj, object.StringObjectFromGoString("myca")}); isCert != types.JavaBoolTrue {
		t.Fatalf("expected isCertificateEntry true")
	}
	if isKey := keyStoreIsKeyEntry([]any{ksObj, object.StringObjectFromGoString("myca")}); isKey != types.JavaBoolFalse {
		t.Fatalf("expected isKeyEntry false")
	}

	// setKeyEntry without chain must fail per KeyStore standard
	if res := keyStoreSetKeyEntry([]any{ksObj, object.StringObjectFromGoString("srv"), srvPrivObj, makeJavaCharArray("keypass"), object.Null}); res == nil {
		t.Fatalf("expected KeyStoreException when private key has no cert chain")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.KeyStoreException {
		t.Fatalf("expected KeyStoreException, got %v", res)
	}

	// setKeyEntry with cert chain and distinct key password
	chainObj := object.MakePrimitiveObject("[Ljava/security/cert/Certificate;", types.RefArray, []*object.Object{srvCertObj})
	if res := keyStoreSetKeyEntry([]any{ksObj, object.StringObjectFromGoString("srv"), srvPrivObj, makeJavaCharArray("keypass"), chainObj}); res != nil {
		t.Fatalf("setKeyEntry failed: %v", res)
	}
	if sz := keyStoreSize([]any{ksObj}).(int64); sz != 2 {
		t.Fatalf("expected size 2, got %d", sz)
	}

	// aliases() Enumeration
	enumObj := keyStoreAliases([]any{ksObj}).(*object.Object)
	var aliases []string
	for enumerationHasMoreElements([]any{enumObj}) == types.JavaBoolTrue {
		aObj := enumerationNextElement([]any{enumObj}).(*object.Object)
		aliases = append(aliases, object.GoStringFromStringObject(aObj))
	}
	if len(aliases) != 2 {
		t.Fatalf("expected 2 aliases, got %v", aliases)
	}

	// store() to ByteArrayOutputStream with store password "storepass"
	baos := makeByteArrayOutputStream()
	if res := keyStoreStore([]any{ksObj, baos, makeJavaCharArray("storepass")}); res != nil {
		t.Fatalf("KeyStore.store failed: %v", res)
	}
	count := baos.FieldTable["count"].Fvalue.(int64)
	jksBytes := object.GoByteArrayFromJavaByteArray(baos.FieldTable["buf"].Fvalue.([]types.JavaByte)[:count])

	// Reload into a fresh KeyStore with WRONG store password -> IOException
	ksBad := keyStoreGetInstance([]any{object.StringObjectFromGoString("JKS")}).(*object.Object)
	if res := keyStoreLoad([]any{ksBad, makeByteArrayInputStream(jksBytes), makeJavaCharArray("wrongpass")}); res == nil {
		t.Fatalf("expected IOException for wrong store password")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IOException {
		t.Fatalf("expected IOException, got %v", res)
	}

	// Reload with correct store password
	ksReloaded := keyStoreGetInstance([]any{object.StringObjectFromGoString("JKS")}).(*object.Object)
	if res := keyStoreLoad([]any{ksReloaded, makeByteArrayInputStream(jksBytes), makeJavaCharArray("storepass")}); res != nil {
		t.Fatalf("KeyStore.load failed: %v", res)
	}
	if sz := keyStoreSize([]any{ksReloaded}).(int64); sz != 2 {
		t.Fatalf("expected reloaded size 2, got %d", sz)
	}

	// Recover private key with WRONG key password -> UnrecoverableKeyException
	if res := keyStoreGetKey([]any{ksReloaded, object.StringObjectFromGoString("srv"), makeJavaCharArray("storepass")}); res == nil {
		t.Fatalf("expected UnrecoverableKeyException for wrong key password")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.UnrecoverableKeyException {
		t.Fatalf("expected UnrecoverableKeyException, got %v", res)
	}

	// Recover private key with CORRECT distinct key password
	recKeyObj := keyStoreGetKey([]any{ksReloaded, object.StringObjectFromGoString("srv"), makeJavaCharArray("keypass")}).(*object.Object)
	if recKey, err := GoPrivateKeyFromObject(recKeyObj); err != nil || recKey == nil {
		t.Fatalf("expected valid recovered private key, err=%v", err)
	}

	// Verify trusted cert survived roundtrip and getCertificateAlias works
	aliasObj := keyStoreGetCertificateAlias([]any{ksReloaded, caCertObj}).(*object.Object)
	if got := object.GoStringFromStringObject(aliasObj); got != "myca" {
		t.Fatalf("expected alias myca, got %s", got)
	}

	// deleteEntry
	keyStoreDeleteEntry([]any{ksReloaded, object.StringObjectFromGoString("myca")})
	if sz := keyStoreSize([]any{ksReloaded}).(int64); sz != 1 {
		t.Fatalf("expected size 1 after delete, got %d", sz)
	}

	// Load PEM stream directly
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caCert.Raw})
	ksPem := keyStoreGetInstance([]any{object.StringObjectFromGoString("JKS")}).(*object.Object)
	if res := keyStoreLoad([]any{ksPem, makeByteArrayInputStream(pemBytes), object.Null}); res != nil {
		t.Fatalf("KeyStore.load(PEM) failed: %v", res)
	}
	certs, err := GetKeyStoreCertificates(ksPem)
	if err != nil || len(certs) != 1 || !certs[0].Equal(caCert) {
		t.Fatalf("expected 1 matching CA cert from PEM load, err=%v, certs=%v", err, certs)
	}

	// Load raw DER X.509 cert directly
	ksDer := keyStoreGetInstance([]any{object.StringObjectFromGoString("JKS")}).(*object.Object)
	if res := keyStoreLoad([]any{ksDer, makeByteArrayInputStream(caCert.Raw), object.Null}); res != nil {
		t.Fatalf("KeyStore.load(DER) failed: %v", res)
	}
	derCerts, err := GetKeyStoreCertificates(ksDer)
	if err != nil || len(derCerts) != 1 || !derCerts[0].Equal(caCert) {
		t.Fatalf("expected 1 matching CA cert from DER load, err=%v", err)
	}
}
