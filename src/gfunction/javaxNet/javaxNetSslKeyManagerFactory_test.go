/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaxNet

import (
	"crypto/x509"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/javaSecurity"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"testing"
)

func makeCharArrayObj(s string) *object.Object {
	runes := []rune(s)
	vals := make([]int64, len(runes))
	for i, r := range runes {
		vals[i] = int64(r)
	}
	return object.MakePrimitiveObject("[C", types.CharArray, vals)
}

func makeTestKeyStoreWithServerKey(t *testing.T, ksType string, alias string, keyPass string) (*object.Object, *x509.Certificate) {
	t.Helper()
	caCert, srvTLSCert := generateCAAndServerCert(t)

	srvCert, err := x509.ParseCertificate(srvTLSCert.Certificate[0])
	if err != nil {
		t.Fatalf("parse server cert: %v", err)
	}
	caCertObj := javaSecurity.NewX509CertificateObject(caCert)
	srvCertObj := javaSecurity.NewX509CertificateObject(srvCert)
	srvKeyObj, err := javaSecurity.PrivateKeyObjectFromGoKey(srvTLSCert.PrivateKey)
	if err != nil {
		t.Fatalf("PrivateKeyObjectFromGoKey: %v", err)
	}

	getInst := ghelpers.MethodSignatures["java/security/KeyStore.getInstance(Ljava/lang/String;)Ljava/security/KeyStore;"].GFunction
	ksLoad := ghelpers.MethodSignatures["java/security/KeyStore.load(Ljava/io/InputStream;[C)V"].GFunction
	setKeyEntry := ghelpers.MethodSignatures["java/security/KeyStore.setKeyEntry(Ljava/lang/String;Ljava/security/Key;[C[Ljava/security/cert/Certificate;)V"].GFunction

	ksRes := getInst([]any{object.StringObjectFromGoString(ksType)})
	ksObj, ok := ksRes.(*object.Object)
	if !ok {
		t.Fatalf("KeyStore.getInstance(%s) failed: %v", ksType, ksRes)
	}
	if err := ksLoad([]any{ksObj, object.Null, object.Null}); err != nil {
		t.Fatalf("KeyStore.load(null, null) failed: %v", err)
	}
	chainArr := object.MakePrimitiveObject("[Ljava/security/cert/Certificate;", types.RefArray, []*object.Object{srvCertObj, caCertObj})
	var pwObj any = object.Null
	if keyPass != "" {
		pwObj = makeCharArrayObj(keyPass)
	}
	if err := setKeyEntry([]any{ksObj, object.StringObjectFromGoString(alias), srvKeyObj, pwObj, chainArr}); err != nil {
		t.Fatalf("KeyStore.setKeyEntry failed: %v", err)
	}
	return ksObj, caCert
}

func TestKeyManagerFactoryAndX509KeyManager(t *testing.T) {
	globals.InitGlobals("test")
	javaSecurity.Load_Security_Provider()
	javaSecurity.Load_Security_Cert_Certificate()
	javaSecurity.Load_Security_Cert_X509Certificate()
	javaSecurity.Load_Security_KeyStore()
	Load_Javax_Net_Ssl_Exceptions()
	Load_Javax_Net_Ssl_KeyManagerFactory()
	Load_Javax_Net_Ssl_TrustManagerFactory()
	Load_Javax_Net_Ssl_SSLContext()

	// getDefaultAlgorithm
	algObj := kmfGetDefaultAlgorithm(nil).(*object.Object)
	if got := object.GoStringFromStringObject(algObj); got != "SunX509" {
		t.Fatalf("expected default algorithm SunX509, got %q", got)
	}

	// getInstance error cases
	if errBlk, ok := kmfGetInstance([]any{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null algorithm, got %v", errBlk)
	}
	if errBlk, ok := kmfGetInstance([]any{object.StringObjectFromGoString("NO_SUCH_ALG")}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NoSuchAlgorithmException {
		t.Fatalf("expected NoSuchAlgorithmException, got %v", errBlk)
	}
	if errBlk, ok := kmfGetInstanceProviderName([]any{object.StringObjectFromGoString("SunX509"), object.StringObjectFromGoString("")}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for empty provider name, got %v", errBlk)
	}
	if errBlk, ok := kmfGetInstanceProvider([]any{object.StringObjectFromGoString("SunX509"), object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for null provider, got %v", errBlk)
	}

	// getInstance with default algorithm & PKIX
	kmf := kmfGetInstance([]any{algObj}).(*object.Object)
	if got := object.GoStringFromStringObject(kmfGetAlgorithm([]any{kmf}).(*object.Object)); got != "SunX509" {
		t.Fatalf("expected algorithm SunX509, got %q", got)
	}
	if prov := kmfGetProvider([]any{kmf}); prov == nil || object.IsNull(prov) {
		t.Fatalf("expected non-null provider")
	}

	// getKeyManagers before init -> IllegalStateException
	if errBlk, ok := kmfGetKeyManagers([]any{kmf}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalStateException {
		t.Fatalf("expected IllegalStateException before init, got %v", errBlk)
	}

	// init with uninitialized KeyStore -> KeyStoreException
	uninitKS := ghelpers.MethodSignatures["java/security/KeyStore.getInstance(Ljava/lang/String;)Ljava/security/KeyStore;"].GFunction([]any{object.StringObjectFromGoString("PKCS12")}).(*object.Object)
	if errBlk, ok := kmfInitKeyStore([]any{kmf, uninitKS, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.KeyStoreException {
		t.Fatalf("expected KeyStoreException for uninitialized keystore, got %v", errBlk)
	}

	// init with wrong password -> UnrecoverableKeyException
	ksObj, _ := makeTestKeyStoreWithServerKey(t, "PKCS12", "server", "secret123")
	if errBlk, ok := kmfInitKeyStore([]any{kmf, ksObj, makeCharArrayObj("wrong")}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.UnrecoverableKeyException {
		t.Fatalf("expected UnrecoverableKeyException for wrong password, got %v", errBlk)
	}

	// init with correct password
	if res := kmfInitKeyStore([]any{kmf, ksObj, makeCharArrayObj("secret123")}); res != nil {
		t.Fatalf("kmf.init failed: %v", res)
	}

	// getKeyManagers
	kmsArr := kmfGetKeyManagers([]any{kmf}).(*object.Object)
	kms := kmsArr.FieldTable["value"].Fvalue.([]*object.Object)
	if len(kms) != 1 {
		t.Fatalf("expected 1 KeyManager, got %d", len(kms))
	}
	km := kms[0]

	// X509KeyManager alias & key/chain lookups (EC key generated by generateCAAndServerCert)
	srvAliasesObj := x509KeyManagerGetAliases([]any{km, object.StringObjectFromGoString("EC"), object.Null}).(*object.Object)
	srvAliases := srvAliasesObj.FieldTable["value"].Fvalue.([]*object.Object)
	if len(srvAliases) != 1 || object.GoStringFromStringObject(srvAliases[0]) != "server" {
		t.Fatalf("unexpected server aliases: %v", srvAliases)
	}

	if none := x509KeyManagerGetAliases([]any{km, object.StringObjectFromGoString("RSA"), object.Null}); !object.IsNull(none) {
		t.Fatalf("expected null for non-matching RSA key type, got %v", none)
	}

	chosenServer := x509KeyManagerChooseServerAlias([]any{km, object.StringObjectFromGoString("EC"), object.Null, object.Null}).(*object.Object)
	if got := object.GoStringFromStringObject(chosenServer); got != "server" {
		t.Fatalf("expected chosen server alias 'server', got %q", got)
	}

	keyTypesArr := object.MakePrimitiveObject("[Ljava/lang/String;", types.RefArray, []*object.Object{
		object.StringObjectFromGoString("RSA"),
		object.StringObjectFromGoString("EC"),
	})
	chosenClient := x509KeyManagerChooseClientAlias([]any{km, keyTypesArr, object.Null, object.Null}).(*object.Object)
	if got := object.GoStringFromStringObject(chosenClient); got != "server" {
		t.Fatalf("expected chosen client alias 'server', got %q", got)
	}

	chainObj := x509KeyManagerGetCertificateChain([]any{km, object.StringObjectFromGoString("server")}).(*object.Object)
	chain := chainObj.FieldTable["value"].Fvalue.([]*object.Object)
	if len(chain) != 2 {
		t.Fatalf("expected 2 certs in chain, got %d", len(chain))
	}

	privObj := x509KeyManagerGetPrivateKey([]any{km, object.StringObjectFromGoString("server")}).(*object.Object)
	if privObj == nil || object.IsNull(privObj) {
		t.Fatalf("expected non-null PrivateKey")
	}

	if missing := x509KeyManagerGetPrivateKey([]any{km, object.StringObjectFromGoString("nope")}); !object.IsNull(missing) {
		t.Fatalf("expected null for unknown alias, got %v", missing)
	}

	// SSLContext.init with KeyManagers wires tlsConfig.Certificates
	ctx := sslContextGetInstance([]any{object.StringObjectFromGoString("TLS")}).(*object.Object)
	if res := sslContextInit([]any{ctx, kmsArr, object.Null, object.Null}); res != nil {
		t.Fatalf("SSLContext.init failed: %v", res)
	}
	ctxState, ok := getSSLContextState(ctx)
	if !ok || !ctxState.initialized {
		t.Fatalf("expected initialized SSLContext")
	}
	if len(ctxState.tlsConfig.Certificates) != 1 {
		t.Fatalf("expected 1 tls.Certificate in SSLContext, got %d", len(ctxState.tlsConfig.Certificates))
	}
	if len(ctxState.tlsConfig.Certificates[0].Certificate) != 2 {
		t.Fatalf("expected 2 DER certs in tls.Certificate, got %d", len(ctxState.tlsConfig.Certificates[0].Certificate))
	}

	// init(null, null) and init(ManagerFactoryParameters)
	kmf2 := kmfGetInstance([]any{object.StringObjectFromGoString("PKIX")}).(*object.Object)
	if res := kmfInitKeyStore([]any{kmf2, object.Null, object.Null}); res != nil {
		t.Fatalf("kmf.init(null, null) failed: %v", res)
	}
	if errBlk, ok := kmfInitSpec([]any{kmf2, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.InvalidAlgorithmParameterException {
		t.Fatalf("expected InvalidAlgorithmParameterException for null spec, got %v", errBlk)
	}
}
