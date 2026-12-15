/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaSecurity

import (
	"bytes"
	"crypto/dsa"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/x509"
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
)

const (
	certificateClassName     = "java/security/cert/Certificate"
	x509CertificateClassName = "java/security/cert/X509Certificate"
)

// Load_Security_Cert_Certificate registers java/security/cert/Certificate methods.
func Load_Security_Cert_Certificate() {

	ghelpers.MethodSignatures["java/security/cert/Certificate.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/security/cert/Certificate.<init>(Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  certificateInit,
		}

	ghelpers.MethodSignatures["java/security/cert/Certificate.getType()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  certificateGetType,
		}

	ghelpers.MethodSignatures["java/security/cert/Certificate.getEncoded()[B"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  certificateGetEncoded,
		}

	ghelpers.MethodSignatures["java/security/cert/Certificate.getPublicKey()Ljava/security/PublicKey;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  certificateGetPublicKey,
		}

	ghelpers.MethodSignatures["java/security/cert/Certificate.verify(Ljava/security/PublicKey;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  certificateVerify,
		}

	ghelpers.MethodSignatures["java/security/cert/Certificate.verify(Ljava/security/PublicKey;Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  certificateVerifyWithProviderName,
		}

	ghelpers.MethodSignatures["java/security/cert/Certificate.verify(Ljava/security/PublicKey;Ljava/security/Provider;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  certificateVerifyWithProvider,
		}

	ghelpers.MethodSignatures["java/security/cert/Certificate.equals(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  certificateEquals,
		}

	ghelpers.MethodSignatures["java/security/cert/Certificate.hashCode()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  certificateHashCode,
		}

	ghelpers.MethodSignatures["java/security/cert/Certificate.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  certificateToString,
		}
}

// NewX509CertificateObject wraps a Go *x509.Certificate as a java/security/cert/X509Certificate object.
func NewX509CertificateObject(cert *x509.Certificate) *object.Object {
	if cert == nil {
		return object.Null
	}
	className := x509CertificateClassName
	obj := object.MakeEmptyObjectWithClassName(&className)
	obj.FieldTable["type"] = object.Field{
		Ftype:  types.StringClassName,
		Fvalue: object.StringObjectFromGoString("X.509"),
	}
	obj.FieldTable["cert"] = object.Field{
		Ftype:  types.Ref,
		Fvalue: cert,
	}
	if len(cert.Raw) > 0 {
		rawCopy := make([]byte, len(cert.Raw))
		copy(rawCopy, cert.Raw)
		obj.FieldTable["encoded"] = object.Field{
			Ftype:  types.GoByteArray,
			Fvalue: rawCopy,
		}
	}
	return obj
}

// GetX509Certificate extracts the underlying *x509.Certificate from a Java Certificate object.
func GetX509Certificate(obj *object.Object) (*x509.Certificate, bool) {
	if obj == nil || object.IsNull(obj) || obj.FieldTable == nil {
		return nil, false
	}
	if fld, ok := obj.FieldTable["cert"]; ok {
		if cert, ok := fld.Fvalue.(*x509.Certificate); ok && cert != nil {
			return cert, true
		}
	}
	if fld, ok := obj.FieldTable["encoded"]; ok {
		var raw []byte
		switch v := fld.Fvalue.(type) {
		case []byte:
			raw = v
		case []types.JavaByte:
			raw = object.GoByteArrayFromJavaByteArray(v)
		}
		if len(raw) > 0 {
			if cert, err := x509.ParseCertificate(raw); err == nil {
				obj.FieldTable["cert"] = object.Field{Ftype: types.Ref, Fvalue: cert}
				return cert, true
			}
		}
	}
	return nil, false
}

// GetCertificateEncodedBytes returns the raw encoded bytes of a Java Certificate object.
func GetCertificateEncodedBytes(obj *object.Object) ([]byte, error) {
	if obj == nil || object.IsNull(obj) {
		return nil, fmt.Errorf("null certificate")
	}
	if cert, ok := GetX509Certificate(obj); ok && len(cert.Raw) > 0 {
		out := make([]byte, len(cert.Raw))
		copy(out, cert.Raw)
		return out, nil
	}
	if obj.FieldTable != nil {
		if fld, ok := obj.FieldTable["encoded"]; ok {
			switch v := fld.Fvalue.(type) {
			case []byte:
				out := make([]byte, len(v))
				copy(out, v)
				return out, nil
			case []types.JavaByte:
				return object.GoByteArrayFromJavaByteArray(v), nil
			}
		}
	}
	return nil, fmt.Errorf("certificate has no encoded form")
}

// PublicKeyObjectFromGoKey converts a Go crypto public key into a Jacobin PublicKey object.
func PublicKeyObjectFromGoKey(pub any) (*object.Object, error) {
	if pub == nil {
		return nil, fmt.Errorf("nil public key")
	}
	var className string
	var alg string
	switch pub.(type) {
	case *rsa.PublicKey:
		className = types.ClassNameRSAPublicKey
		alg = "RSA"
	case *ecdsa.PublicKey:
		className = types.ClassNameECPublicKey
		alg = "EC"
	case ed25519.PublicKey:
		className = types.ClassNameEdECPublicKey
		alg = "Ed25519"
	case *dsa.PublicKey:
		className = types.ClassNameDSAPublicKey
		alg = "DSA"
	default:
		className = types.ClassNamePublicKey
		alg = "Unknown"
	}
	obj := object.MakeEmptyObjectWithClassName(&className)
	obj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: pub}
	obj.FieldTable["algorithm"] = object.Field{
		Ftype:  types.StringClassName,
		Fvalue: object.StringObjectFromGoString(alg),
	}
	return obj, nil
}

// PrivateKeyObjectFromGoKey converts a Go crypto private key into a Jacobin PrivateKey object.
func PrivateKeyObjectFromGoKey(priv any) (*object.Object, error) {
	if priv == nil {
		return nil, fmt.Errorf("nil private key")
	}
	var className string
	var alg string
	switch priv.(type) {
	case *rsa.PrivateKey:
		className = types.ClassNameRSAPrivateKey
		alg = "RSA"
	case *ecdsa.PrivateKey:
		className = types.ClassNameECPrivateKey
		alg = "EC"
	case ed25519.PrivateKey:
		className = types.ClassNameEdECPrivateKey
		alg = "Ed25519"
	case *dsa.PrivateKey:
		className = types.ClassNameDSAPrivateKey
		alg = "DSA"
	default:
		className = types.ClassNamePrivateKey
		alg = "Unknown"
	}
	obj := object.MakeEmptyObjectWithClassName(&className)
	obj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: priv}
	obj.FieldTable["algorithm"] = object.Field{
		Ftype:  types.StringClassName,
		Fvalue: object.StringObjectFromGoString(alg),
	}
	return obj, nil
}

// GoPublicKeyFromObject extracts the underlying Go crypto public key from a Jacobin PublicKey object.
func GoPublicKeyFromObject(obj *object.Object) (any, error) {
	if obj == nil || object.IsNull(obj) || obj.FieldTable == nil {
		return nil, fmt.Errorf("null public key")
	}
	fld, ok := obj.FieldTable["value"]
	if !ok || fld.Fvalue == nil {
		return nil, fmt.Errorf("public key has no value field")
	}
	return fld.Fvalue, nil
}

// GoPrivateKeyFromObject extracts the underlying Go crypto private key from a Jacobin PrivateKey object.
func GoPrivateKeyFromObject(obj *object.Object) (any, error) {
	if obj == nil || object.IsNull(obj) || obj.FieldTable == nil {
		return nil, fmt.Errorf("null private key")
	}
	fld, ok := obj.FieldTable["value"]
	if !ok || fld.Fvalue == nil {
		return nil, fmt.Errorf("private key has no value field")
	}
	return fld.Fvalue, nil
}

// ----------------------- Certificate G-Functions -----------------------

func certificateInit(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Certificate.<init>: null receiver")
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Certificate.<init>: invalid receiver")
	}
	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	typeObj := object.Null
	if params[1] != nil && !object.IsNull(params[1]) {
		if sObj, ok := params[1].(*object.Object); ok {
			typeObj = sObj
		}
	}
	self.FieldTable["type"] = object.Field{Ftype: types.StringClassName, Fvalue: typeObj}
	return nil
}

func certificateGetType(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Certificate.getType: null receiver")
	}
	self := params[0].(*object.Object)
	if self.FieldTable != nil {
		if fld, ok := self.FieldTable["type"]; ok && fld.Fvalue != nil {
			if sObj, ok := fld.Fvalue.(*object.Object); ok && !object.IsNull(sObj) {
				return sObj
			}
		}
	}
	if _, ok := GetX509Certificate(self); ok {
		return object.StringObjectFromGoString("X.509")
	}
	return object.Null
}

func certificateGetEncoded(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Certificate.getEncoded: null receiver")
	}
	self := params[0].(*object.Object)
	raw, err := GetCertificateEncodedBytes(self)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.CertificateEncodingException, err.Error())
	}
	return object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, object.JavaByteArrayFromGoByteArray(raw))
}

func certificateGetPublicKey(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Certificate.getPublicKey: null receiver")
	}
	self := params[0].(*object.Object)
	cert, ok := GetX509Certificate(self)
	if !ok {
		return object.Null
	}
	pubObj, err := PublicKeyObjectFromGoKey(cert.PublicKey)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.CertificateException, err.Error())
	}
	return pubObj
}

func certificateVerify(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Certificate.verify: null receiver")
	}
	self := params[0].(*object.Object)
	cert, ok := GetX509Certificate(self)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.CertificateException, "Certificate.verify: no underlying X.509 certificate")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.InvalidKeyException, "Certificate.verify: null public key")
	}
	pubObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.InvalidKeyException, "Certificate.verify: invalid public key object")
	}
	goKey, err := GoPublicKeyFromObject(pubObj)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.InvalidKeyException, err.Error())
	}

	issuer := &x509.Certificate{PublicKey: goKey}
	if err := issuer.CheckSignature(cert.SignatureAlgorithm, cert.RawTBSCertificate, cert.Signature); err != nil {
		return ghelpers.GetGErrBlk(excNames.SignatureException, fmt.Sprintf("Certificate signature verification failed: %s", err.Error()))
	}
	return nil
}

func certificateVerifyWithProviderName(params []any) any {
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Certificate.verify: missing parameters")
	}
	return certificateVerify(params[:2])
}

func certificateVerifyWithProvider(params []any) any {
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Certificate.verify: missing parameters")
	}
	return certificateVerify(params[:2])
}

func certificateEquals(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return types.JavaBoolFalse
	}
	self := params[0].(*object.Object)
	other, ok := params[1].(*object.Object)
	if !ok {
		return types.JavaBoolFalse
	}
	if self == other {
		return types.JavaBoolTrue
	}
	b1, err1 := GetCertificateEncodedBytes(self)
	b2, err2 := GetCertificateEncodedBytes(other)
	if err1 != nil || err2 != nil {
		return types.JavaBoolFalse
	}
	if bytes.Equal(b1, b2) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func certificateHashCode(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return int64(0)
	}
	self := params[0].(*object.Object)
	raw, err := GetCertificateEncodedBytes(self)
	if err != nil {
		return int64(0)
	}
	var h int32 = 0
	for i := 1; i < len(raw); i++ {
		h += int32(int8(raw[i])) * int32(i)
	}
	return int64(h)
}

func certificateToString(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return object.StringObjectFromGoString("Certificate[null]")
	}
	self := params[0].(*object.Object)
	if cert, ok := GetX509Certificate(self); ok {
		s := fmt.Sprintf("X.509 Certificate[\n  Subject: %s\n  Issuer: %s\n  Serial: %s\n  Validity: [%s to %s]\n  SigAlg: %s\n]",
			cert.Subject.String(),
			cert.Issuer.String(),
			cert.SerialNumber.String(),
			cert.NotBefore.UTC().Format("2006-01-02T15:04:05Z"),
			cert.NotAfter.UTC().Format("2006-01-02T15:04:05Z"),
			x509SigAlgName(cert.SignatureAlgorithm),
		)
		return object.StringObjectFromGoString(s)
	}
	typeStr := "Unknown"
	if tObj, ok := certificateGetType(params).(*object.Object); ok && !object.IsNull(tObj) {
		typeStr = object.GoStringFromStringObject(tObj)
	}
	return object.StringObjectFromGoString(fmt.Sprintf("Certificate[type=%s]", typeStr))
}
