/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaSecurity

import (
	"crypto/dsa"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"testing"
)

func TestLoad_Security_Signature(t *testing.T) {
	globals.InitGlobals("test")
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)
	Load_Security_Signature()

	methods := []string{
		"java/security/Signature.getInstance(Ljava/lang/String;)Ljava/security/Signature;",
		"java/security/Signature.initSign(Ljava/security/PrivateKey;)V",
		"java/security/Signature.initVerify(Ljava/security/PublicKey;)V",
		"java/security/Signature.sign()[B",
		"java/security/Signature.update([B)V",
		"java/security/Signature.verify([B)Z",
		"java/security/Signature.verify([BII)Z",
		"java/security/Signature.getAlgorithm()Ljava/lang/String;",
		"java/security/Signature.getProvider()Ljava/security/Provider;",
	}

	for _, m := range methods {
		if _, ok := ghelpers.MethodSignatures[m]; !ok {
			t.Errorf("Signature method signature not registered: %s", m)
		}
	}
}

func TestSignatureGFunctions_RSA(t *testing.T) {
	globals.InitGlobals("test")
	InitDefaultSecurityProvider()

	// 1. getInstance
	algoName := "SHA256withRSA"
	algoObj := object.StringObjectFromGoString(algoName)
	res := signatureGetInstance([]any{algoObj})
	sigObj, ok := res.(*object.Object)
	if !ok {
		t.Fatalf("signatureGetInstance failed: %v", res)
	}

	// 2. getAlgorithm
	gotAlgo := signatureGetAlgorithm([]any{sigObj})
	if object.GoStringFromStringObject(gotAlgo.(*object.Object)) != algoName {
		t.Errorf("Expected algorithm %s, got %v", algoName, gotAlgo)
	}

	// 3. initSign
	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa.GenerateKey failed: %v", err)
	}
	privKeyObj := NewGoRuntimeService("RSAPrivateKey", "RSA", types.ClassNameRSAPrivateKey)
	privKeyObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: privKey}

	res = signatureInitSign([]any{sigObj, privKeyObj})
	if res != nil {
		t.Fatalf("signatureInitSign failed: %v", res)
	}

	// 4. update
	data := []byte("hello world")
	dataObj := object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, object.JavaByteArrayFromGoByteArray(data))
	signatureUpdateBytes([]any{sigObj, dataObj})

	// 5. sign
	res = signatureSign([]any{sigObj})
	sigResultObj, ok := res.(*object.Object)
	if !ok {
		t.Fatalf("signatureSign failed: %v", res)
	}
	signatureBytes := object.GoByteArrayFromJavaByteArray(sigResultObj.FieldTable["value"].Fvalue.([]types.JavaByte))

	// 6. initVerify
	pubKeyObj := NewGoRuntimeService("RSAPublicKey", "RSA", types.ClassNameRSAPublicKey)
	pubKeyObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: &privKey.PublicKey}

	res = signatureInitVerify([]any{sigObj, pubKeyObj})
	if res != nil {
		t.Fatalf("signatureInitVerify failed: %v", res)
	}

	// 7. update again (for verification)
	signatureUpdateBytes([]any{sigObj, dataObj})

	// 8. verify
	res = signatureVerify([]any{sigObj, sigResultObj})
	assertSignatureResult(t, res, types.JavaBoolTrue, "RSA")

	// Test an invalid signature with the original message.
	invalidSigObj := makeInvalidSignatureObject(sigResultObj)
	res = signatureInitVerify([]any{sigObj, pubKeyObj})
	if res != nil {
		t.Fatalf("signatureInitVerify failed: %v", res)
	}
	res = signatureUpdateBytes([]any{sigObj, dataObj})
	if res != nil {
		t.Fatalf("signatureUpdateBytes failed: %v", res)
	}
	res = signatureVerify([]any{sigObj, invalidSigObj})
	assertSignatureResult(t, res, types.JavaBoolFalse, "RSA invalid signature")

	// Test a changed message independently from the invalid-signature check.
	changedDataObj := object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray,
		object.JavaByteArrayFromGoByteArray([]byte("hello world!")))
	res = signatureInitVerify([]any{sigObj, pubKeyObj})
	if res != nil {
		t.Fatalf("signatureInitVerify failed: %v", res)
	}
	res = signatureUpdateBytes([]any{sigObj, changedDataObj})
	if res != nil {
		t.Fatalf("signatureUpdateBytes failed: %v", res)
	}
	res = signatureVerify([]any{sigObj, sigResultObj})
	assertSignatureResult(t, res, types.JavaBoolFalse, "RSA changed message")

	// Verify a signature embedded in a larger byte array.
	rangedSignature := append([]byte{0x01, 0x02}, signatureBytes...)
	rangedSignature = append(rangedSignature, 0x03)
	rangedSignatureObj := object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray,
		object.JavaByteArrayFromGoByteArray(rangedSignature))
	res = signatureInitVerify([]any{sigObj, pubKeyObj})
	if res != nil {
		t.Fatalf("signatureInitVerify failed: %v", res)
	}
	res = signatureUpdateBytes([]any{sigObj, dataObj})
	if res != nil {
		t.Fatalf("signatureUpdateBytes failed: %v", res)
	}
	res = signatureVerifyRange([]any{sigObj, rangedSignatureObj, int64(2), int64(len(signatureBytes))})
	assertSignatureResult(t, res, types.JavaBoolTrue, "RSA range")

	invalidRangedSignature := append([]byte(nil), rangedSignature...)
	invalidRangedSignature[2] ^= 0xFF
	invalidRangedSignatureObj := object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray,
		object.JavaByteArrayFromGoByteArray(invalidRangedSignature))
	res = signatureInitVerify([]any{sigObj, pubKeyObj})
	if res != nil {
		t.Fatalf("signatureInitVerify failed: %v", res)
	}
	res = signatureUpdateBytes([]any{sigObj, dataObj})
	if res != nil {
		t.Fatalf("signatureUpdateBytes failed: %v", res)
	}
	res = signatureVerifyRange([]any{sigObj, invalidRangedSignatureObj, int64(2), int64(len(signatureBytes))})
	assertSignatureResult(t, res, types.JavaBoolFalse, "RSA invalid range signature")
}

func TestSignatureGFunctions_ECDSA(t *testing.T) {
	globals.InitGlobals("test")
	InitDefaultSecurityProvider()

	algoName := "SHA256withECDSA"
	algoObj := object.StringObjectFromGoString(algoName)
	res := signatureGetInstance([]any{algoObj})
	sigObj := res.(*object.Object)

	privKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("ecdsa.GenerateKey failed: %v", err)
	}
	privKeyObj := NewGoRuntimeService("ECPrivateKey", "EC", types.ClassNameECPrivateKey)
	privKeyObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: privKey}

	signatureInitSign([]any{sigObj, privKeyObj})

	data := []byte("ecdsa test")
	dataObj := object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, object.JavaByteArrayFromGoByteArray(data))
	signatureUpdateBytes([]any{sigObj, dataObj})

	res = signatureSign([]any{sigObj})
	sigResultObj := res.(*object.Object)

	pubKeyObj := NewGoRuntimeService("ECPublicKey", "EC", types.ClassNameECPublicKey)
	pubKeyObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: &privKey.PublicKey}

	res = signatureInitVerify([]any{sigObj, pubKeyObj})
	if res != nil {
		t.Fatalf("signatureInitVerify failed: %v", res)
	}
	signatureUpdateBytes([]any{sigObj, dataObj})

	res = signatureVerify([]any{sigObj, sigResultObj})
	assertSignatureResult(t, res, types.JavaBoolTrue, "ECDSA")

	res = signatureInitVerify([]any{sigObj, pubKeyObj})
	if res != nil {
		t.Fatalf("signatureInitVerify failed: %v", res)
	}
	signatureUpdateBytes([]any{sigObj, dataObj})
	res = signatureVerify([]any{sigObj, makeInvalidSignatureObject(sigResultObj)})
	assertSignatureResult(t, res, types.JavaBoolFalse, "ECDSA invalid signature")
}

func TestSignatureGFunctions_DSA(t *testing.T) {
	globals.InitGlobals("test")
	InitDefaultSecurityProvider()

	algoName := "SHA256withDSA"
	algoObj := object.StringObjectFromGoString(algoName)
	res := signatureGetInstance([]any{algoObj})
	sigObj := res.(*object.Object)

	params := new(dsa.Parameters)
	if err := dsa.GenerateParameters(params, rand.Reader, dsa.L2048N256); err != nil {
		t.Fatalf("dsa.GenerateParameters failed: %v", err)
	}
	privKey := new(dsa.PrivateKey)
	privKey.Parameters = *params
	if err := dsa.GenerateKey(privKey, rand.Reader); err != nil {
		t.Fatalf("dsa.GenerateKey failed: %v", err)
	}

	privKeyObj := NewGoRuntimeService("DSAPrivateKey", "DSA", types.ClassNameDSAPrivateKey)
	privKeyObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: privKey}

	signatureInitSign([]any{sigObj, privKeyObj})

	data := []byte("dsa test")
	dataObj := object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, object.JavaByteArrayFromGoByteArray(data))
	signatureUpdateBytes([]any{sigObj, dataObj})

	res = signatureSign([]any{sigObj})
	sigResultObj := res.(*object.Object)

	pubKeyObj := NewGoRuntimeService("DSAPublicKey", "DSA", types.ClassNameDSAPublicKey)
	pubKeyObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: &privKey.PublicKey}

	res = signatureInitVerify([]any{sigObj, pubKeyObj})
	if res != nil {
		t.Fatalf("signatureInitVerify failed: %v", res)
	}
	signatureUpdateBytes([]any{sigObj, dataObj})

	res = signatureVerify([]any{sigObj, sigResultObj})
	assertSignatureResult(t, res, types.JavaBoolTrue, "DSA")

	res = signatureInitVerify([]any{sigObj, pubKeyObj})
	if res != nil {
		t.Fatalf("signatureInitVerify failed: %v", res)
	}
	signatureUpdateBytes([]any{sigObj, dataObj})
	res = signatureVerify([]any{sigObj, makeInvalidSignatureObject(sigResultObj)})
	assertSignatureResult(t, res, types.JavaBoolFalse, "DSA invalid signature")
}

func TestSignatureGFunctions_Ed25519(t *testing.T) {
	globals.InitGlobals("test")
	InitDefaultSecurityProvider()

	algoName := "Ed25519"
	algoObj := object.StringObjectFromGoString(algoName)
	res := signatureGetInstance([]any{algoObj})
	sigObj := res.(*object.Object)

	pubKey, privKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("ed25519.GenerateKey failed: %v", err)
	}

	privKeyObj := NewGoRuntimeService("Ed25519", "Ed25519", types.ClassNameEdECPrivateKey)
	privKeyObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: privKey}

	signatureInitSign([]any{sigObj, privKeyObj})

	data := []byte("ed25519 test")
	dataObj := object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, object.JavaByteArrayFromGoByteArray(data))
	signatureUpdateBytes([]any{sigObj, dataObj})

	res = signatureSign([]any{sigObj})
	sigResultObj := res.(*object.Object)

	pubKeyObj := NewGoRuntimeService("Ed25519", "Ed25519", types.ClassNameEdECPublicKey)
	pubKeyObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: pubKey}

	res = signatureInitVerify([]any{sigObj, pubKeyObj})
	if res != nil {
		t.Fatalf("signatureInitVerify failed: %v", res)
	}
	signatureUpdateBytes([]any{sigObj, dataObj})

	res = signatureVerify([]any{sigObj, sigResultObj})
	assertSignatureResult(t, res, types.JavaBoolTrue, "Ed25519")

	res = signatureInitVerify([]any{sigObj, pubKeyObj})
	if res != nil {
		t.Fatalf("signatureInitVerify failed: %v", res)
	}
	signatureUpdateBytes([]any{sigObj, dataObj})
	res = signatureVerify([]any{sigObj, makeInvalidSignatureObject(sigResultObj)})
	assertSignatureResult(t, res, types.JavaBoolFalse, "Ed25519 invalid signature")
}

func TestSignature_UpdateVariants(t *testing.T) {
	globals.InitGlobals("test")
	InitDefaultSecurityProvider()

	sigObj := signatureGetInstance([]any{object.StringObjectFromGoString("SHA256withRSA")}).(*object.Object)

	// Update byte
	signatureUpdateByte([]any{sigObj, int64('h')})
	signatureUpdateByte([]any{sigObj, int64('e')})

	// Update range
	data := []byte("ZZhelloZZ")
	dataObj := object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, object.JavaByteArrayFromGoByteArray(data))
	signatureUpdateBytesRange([]any{sigObj, dataObj, int64(2), int64(5)})

	buffer := sigObj.FieldTable["buffer"].Fvalue.([]types.JavaByte)
	got := string(object.GoByteArrayFromJavaByteArray(buffer))
	if got != "hehello" {
		t.Errorf("Expected buffer 'hehello', got '%s'", got)
	}
}

func TestSignature_InvalidParams(t *testing.T) {
	globals.InitGlobals("test")
	InitDefaultSecurityProvider()

	sigObj := signatureGetInstance([]any{object.StringObjectFromGoString("SHA256withRSA")}).(*object.Object)

	// Test calling sign without initSign
	res := signatureSign([]any{sigObj})
	if err, ok := res.(*ghelpers.GErrBlk); !ok || err.ExceptionType != excNames.SignatureException {
		t.Errorf("Expected SignatureException when signing without init, got %v", res)
	}

	// Test verify and range verification without initVerify.
	res = signatureVerify([]any{sigObj, object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, []types.JavaByte{})})
	assertSignatureError(t, res, excNames.SignatureException, "verify without init")
	res = signatureVerifyRange([]any{sigObj,
		object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, []types.JavaByte{}), int64(0), int64(0)})
	assertSignatureError(t, res, excNames.SignatureException, "range verify without init")

	// Test invalid verify arguments and range bounds.
	res = signatureVerify([]any{sigObj})
	assertSignatureError(t, res, excNames.IllegalArgumentException, "verify argument count")
	res = signatureVerifyRange([]any{sigObj})
	assertSignatureError(t, res, excNames.IllegalArgumentException, "range verify argument count")
	res = signatureVerifyRange([]any{sigObj,
		object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, []types.JavaByte{}), int64(-1), int64(0)})
	assertSignatureError(t, res, excNames.ArrayIndexOutOfBoundsException, "range verify bounds")

	// Test initSign with wrong key type
	privKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	ecPrivKeyObj := NewGoRuntimeService("ECPrivateKey", "EC", types.ClassNameECPrivateKey)
	ecPrivKeyObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: privKey}

	res = signatureInitSign([]any{sigObj, ecPrivKeyObj})
	if err, ok := res.(*ghelpers.GErrBlk); !ok || err.ExceptionType != excNames.InvalidKeyException {
		t.Errorf("Expected InvalidKeyException for mismatched key, got %v", res)
	}

	// Test unsupported algorithm
	res = signatureGetInstance([]any{object.StringObjectFromGoString("FOO")})
	if err, ok := res.(*ghelpers.GErrBlk); !ok || err.ExceptionType != excNames.NoSuchAlgorithmException {
		t.Errorf("Expected NoSuchAlgorithmException for FOO, got %v", res)
	}
}

func assertSignatureResult(t *testing.T, result any, expected int64, algorithm string) {
	t.Helper()
	got, ok := result.(int64)
	if !ok || got != expected {
		t.Errorf("%s signatureVerify returned %T(%v), want Java boolean %d", algorithm, result, result, expected)
	}
}

func assertSignatureError(t *testing.T, result any, exceptionType int, testName string) {
	t.Helper()
	err, ok := result.(*ghelpers.GErrBlk)
	if !ok || err.ExceptionType != exceptionType {
		t.Errorf("%s: expected exception %d, got %v", testName, exceptionType, result)
	}
}

func makeInvalidSignatureObject(signatureObj *object.Object) *object.Object {
	signatureBytes := object.GoByteArrayFromJavaByteArray(signatureObj.FieldTable["value"].Fvalue.([]types.JavaByte))
	invalidSignature := append([]byte(nil), signatureBytes...)
	invalidSignature[0] ^= 0xFF
	return object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray,
		object.JavaByteArrayFromGoByteArray(invalidSignature))
}
