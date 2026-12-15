/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaSecurity

import (
	"bytes"
	"crypto/x509"
	"encoding/asn1"
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/javaLang"
	"jacobin/src/object"
	"jacobin/src/types"
	"math"
	"math/big"
	"time"
)

const x500PrincipalClassName = "javax/security/auth/x500/X500Principal"

// Load_Security_Cert_X509Certificate registers java/security/cert/X509Certificate,
// javax/security/auth/x500/X500Principal, java/security/Principal, and certificate exceptions.
func Load_Security_Cert_X509Certificate() {

	// ---- java/security/cert/X509Certificate ----

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.<init>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x509CertificateInit}

	// Inherited Certificate methods on X509Certificate
	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getType()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: certificateGetType}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getEncoded()[B"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: certificateGetEncoded}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getPublicKey()Ljava/security/PublicKey;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: certificateGetPublicKey}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.verify(Ljava/security/PublicKey;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: certificateVerify}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.verify(Ljava/security/PublicKey;Ljava/lang/String;)V"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: certificateVerifyWithProviderName}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.verify(Ljava/security/PublicKey;Ljava/security/Provider;)V"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: certificateVerifyWithProvider}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.equals(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: certificateEquals}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.hashCode()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: certificateHashCode}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: certificateToString}

	// X509Certificate-specific methods
	ghelpers.MethodSignatures["java/security/cert/X509Certificate.checkValidity()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x509CheckValidityNow}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.checkValidity(Ljava/util/Date;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: x509CheckValidityDate}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getVersion()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x509GetVersion}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getSerialNumber()Ljava/math/BigInteger;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x509GetSerialNumber}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getIssuerDN()Ljava/security/Principal;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x509GetIssuerX500Principal}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getIssuerX500Principal()Ljavax/security/auth/x500/X500Principal;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x509GetIssuerX500Principal}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getSubjectDN()Ljava/security/Principal;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x509GetSubjectX500Principal}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getSubjectX500Principal()Ljavax/security/auth/x500/X500Principal;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x509GetSubjectX500Principal}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getNotBefore()Ljava/util/Date;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x509GetNotBefore}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getNotAfter()Ljava/util/Date;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x509GetNotAfter}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getTBSCertificate()[B"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x509GetTBSCertificate}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getSignature()[B"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x509GetSignature}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getSigAlgName()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x509GetSigAlgName}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getSigAlgOID()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x509GetSigAlgOID}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getSigAlgParams()[B"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ReturnNull}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getIssuerUniqueID()[Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ReturnNull}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getSubjectUniqueID()[Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ReturnNull}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getKeyUsage()[Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x509GetKeyUsage}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getExtendedKeyUsage()Ljava/util/List;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x509GetExtendedKeyUsage}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getBasicConstraints()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x509GetBasicConstraints}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getSubjectAlternativeNames()Ljava/util/Collection;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x509GetSubjectAlternativeNames}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getIssuerAlternativeNames()Ljava/util/Collection;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ReturnNull}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getCriticalExtensionOIDs()Ljava/util/Set;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x509GetCriticalExtensionOIDs}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getNonCriticalExtensionOIDs()Ljava/util/Set;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x509GetNonCriticalExtensionOIDs}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.getExtensionValue(Ljava/lang/String;)[B"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: x509GetExtensionValue}

	ghelpers.MethodSignatures["java/security/cert/X509Certificate.hasUnsupportedCriticalExtension()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ReturnFalse}

	// ---- javax/security/auth/x500/X500Principal & java/security/Principal ----

	ghelpers.MethodSignatures["javax/security/auth/x500/X500Principal.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["javax/security/auth/x500/X500Principal.<init>(Ljava/lang/String;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: x500PrincipalInitString}

	ghelpers.MethodSignatures["javax/security/auth/x500/X500Principal.<init>([B)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: x500PrincipalInitBytes}

	ghelpers.MethodSignatures["javax/security/auth/x500/X500Principal.getName()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x500PrincipalGetName}

	ghelpers.MethodSignatures["javax/security/auth/x500/X500Principal.getName(Ljava/lang/String;)Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: x500PrincipalGetNameFormat}

	ghelpers.MethodSignatures["javax/security/auth/x500/X500Principal.getEncoded()[B"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x500PrincipalGetEncoded}

	ghelpers.MethodSignatures["javax/security/auth/x500/X500Principal.equals(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: x500PrincipalEquals}

	ghelpers.MethodSignatures["javax/security/auth/x500/X500Principal.hashCode()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x500PrincipalHashCode}

	ghelpers.MethodSignatures["javax/security/auth/x500/X500Principal.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x500PrincipalGetName}

	ghelpers.MethodSignatures["java/security/Principal.getName()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x500PrincipalGetName}

	ghelpers.MethodSignatures["java/security/Principal.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x500PrincipalGetName}

	ghelpers.MethodSignatures["java/security/Principal.equals(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: x500PrincipalEquals}

	ghelpers.MethodSignatures["java/security/Principal.hashCode()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x500PrincipalHashCode}

	// ---- Certificate exceptions ----
	registerSimpleSecurityException("java/security/cert/CertificateException")
	registerSimpleSecurityException("java/security/cert/CertificateEncodingException")
	registerSimpleSecurityException("java/security/cert/CertificateExpiredException")
	registerSimpleSecurityException("java/security/cert/CertificateNotYetValidException")
	registerSimpleSecurityException("java/security/cert/CertificateParsingException")
}

func registerSimpleSecurityException(className string) {
	ghelpers.MethodSignatures[className+".<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}
	ghelpers.MethodSignatures[className+".<init>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: javaLang.ThrowableInitNull, NeedsContext: true}
	ghelpers.MethodSignatures[className+".<init>(Ljava/lang/String;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: javaLang.ThrowableInitString, NeedsContext: true}
	ghelpers.MethodSignatures[className+".<init>(Ljava/lang/Throwable;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: javaLang.ThrowableInitThrowable, NeedsContext: true}
}

// NewX500PrincipalObject creates an X500Principal object from a distinguished name and optional DER bytes.
func NewX500PrincipalObject(name string, raw []byte) *object.Object {
	className := x500PrincipalClassName
	obj := object.MakeEmptyObjectWithClassName(&className)
	obj.FieldTable["name"] = object.Field{
		Ftype:  types.StringClassName,
		Fvalue: object.StringObjectFromGoString(name),
	}
	if len(raw) > 0 {
		rawCopy := make([]byte, len(raw))
		copy(rawCopy, raw)
		obj.FieldTable["encoded"] = object.Field{Ftype: types.GoByteArray, Fvalue: rawCopy}
	}
	return obj
}

func newJavaDateObject(t time.Time) *object.Object {
	className := "java/util/Date"
	obj := object.MakeEmptyObjectWithClassName(&className)
	obj.FieldTable["value"] = object.Field{Ftype: types.Long, Fvalue: t.UnixMilli()}
	return obj
}

func requireX509Cert(params []any, method string) (*x509.Certificate, *ghelpers.GErrBlk) {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, method+": null receiver")
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, method+": invalid receiver")
	}
	cert, ok := GetX509Certificate(self)
	if !ok {
		return nil, ghelpers.GetGErrBlk(excNames.CertificateException, method+": no underlying X.509 certificate")
	}
	return cert, nil
}

// ----------------------- X509Certificate G-Functions -----------------------

func x509CertificateInit(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "X509Certificate.<init>: null receiver")
	}
	self := params[0].(*object.Object)
	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	self.FieldTable["type"] = object.Field{
		Ftype:  types.StringClassName,
		Fvalue: object.StringObjectFromGoString("X.509"),
	}
	return nil
}

func checkCertValidityAt(cert *x509.Certificate, t time.Time) any {
	if t.Before(cert.NotBefore) {
		return ghelpers.GetGErrBlk(excNames.CertificateNotYetValidException,
			fmt.Sprintf("NotBefore: %s", cert.NotBefore.UTC().Format(time.RFC3339)))
	}
	if t.After(cert.NotAfter) {
		return ghelpers.GetGErrBlk(excNames.CertificateExpiredException,
			fmt.Sprintf("NotAfter: %s", cert.NotAfter.UTC().Format(time.RFC3339)))
	}
	return nil
}

func x509CheckValidityNow(params []any) any {
	cert, gerr := requireX509Cert(params, "X509Certificate.checkValidity")
	if gerr != nil {
		return gerr
	}
	return checkCertValidityAt(cert, time.Now())
}

func x509CheckValidityDate(params []any) any {
	cert, gerr := requireX509Cert(params, "X509Certificate.checkValidity")
	if gerr != nil {
		return gerr
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "X509Certificate.checkValidity: null date")
	}
	dateObj, ok := params[1].(*object.Object)
	if !ok || dateObj.FieldTable == nil {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "X509Certificate.checkValidity: invalid Date")
	}
	fld, ok := dateObj.FieldTable["value"]
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "X509Certificate.checkValidity: Date missing value")
	}
	millis, ok := fld.Fvalue.(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "X509Certificate.checkValidity: Date value not long")
	}
	return checkCertValidityAt(cert, time.UnixMilli(millis))
}

func x509GetVersion(params []any) any {
	cert, gerr := requireX509Cert(params, "X509Certificate.getVersion")
	if gerr != nil {
		return gerr
	}
	return int64(cert.Version)
}

func x509GetSerialNumber(params []any) any {
	cert, gerr := requireX509Cert(params, "X509Certificate.getSerialNumber")
	if gerr != nil {
		return gerr
	}
	sn := new(big.Int)
	if cert.SerialNumber != nil {
		sn.Set(cert.SerialNumber)
	}
	return object.MakePrimitiveObject(types.ClassNameBigInteger, types.Ref, sn)
}

func x509GetIssuerX500Principal(params []any) any {
	cert, gerr := requireX509Cert(params, "X509Certificate.getIssuerX500Principal")
	if gerr != nil {
		return gerr
	}
	return NewX500PrincipalObject(cert.Issuer.String(), cert.RawIssuer)
}

func x509GetSubjectX500Principal(params []any) any {
	cert, gerr := requireX509Cert(params, "X509Certificate.getSubjectX500Principal")
	if gerr != nil {
		return gerr
	}
	return NewX500PrincipalObject(cert.Subject.String(), cert.RawSubject)
}

func x509GetNotBefore(params []any) any {
	cert, gerr := requireX509Cert(params, "X509Certificate.getNotBefore")
	if gerr != nil {
		return gerr
	}
	return newJavaDateObject(cert.NotBefore)
}

func x509GetNotAfter(params []any) any {
	cert, gerr := requireX509Cert(params, "X509Certificate.getNotAfter")
	if gerr != nil {
		return gerr
	}
	return newJavaDateObject(cert.NotAfter)
}

func x509GetTBSCertificate(params []any) any {
	cert, gerr := requireX509Cert(params, "X509Certificate.getTBSCertificate")
	if gerr != nil {
		return gerr
	}
	if len(cert.RawTBSCertificate) == 0 {
		return ghelpers.GetGErrBlk(excNames.CertificateEncodingException, "TBSCertificate not available")
	}
	out := make([]byte, len(cert.RawTBSCertificate))
	copy(out, cert.RawTBSCertificate)
	return object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, object.JavaByteArrayFromGoByteArray(out))
}

func x509GetSignature(params []any) any {
	cert, gerr := requireX509Cert(params, "X509Certificate.getSignature")
	if gerr != nil {
		return gerr
	}
	out := make([]byte, len(cert.Signature))
	copy(out, cert.Signature)
	return object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, object.JavaByteArrayFromGoByteArray(out))
}

func x509GetSigAlgName(params []any) any {
	cert, gerr := requireX509Cert(params, "X509Certificate.getSigAlgName")
	if gerr != nil {
		return gerr
	}
	return object.StringObjectFromGoString(x509SigAlgName(cert.SignatureAlgorithm))
}

func x509GetSigAlgOID(params []any) any {
	cert, gerr := requireX509Cert(params, "X509Certificate.getSigAlgOID")
	if gerr != nil {
		return gerr
	}
	return object.StringObjectFromGoString(x509SigAlgOID(cert.SignatureAlgorithm))
}

func x509GetKeyUsage(params []any) any {
	cert, gerr := requireX509Cert(params, "X509Certificate.getKeyUsage")
	if gerr != nil {
		return gerr
	}
	if cert.KeyUsage == 0 {
		return object.Null
	}
	// RFC 5280 KeyUsage bit ordering (9 bits):
	// 0: digitalSignature, 1: contentCommitment/nonRepudiation, 2: keyEncipherment,
	// 3: dataEncipherment, 4: keyAgreement, 5: keyCertSign, 6: cRLSign,
	// 7: encipherOnly, 8: decipherOnly
	bits := []x509.KeyUsage{
		x509.KeyUsageDigitalSignature,
		x509.KeyUsageContentCommitment,
		x509.KeyUsageKeyEncipherment,
		x509.KeyUsageDataEncipherment,
		x509.KeyUsageKeyAgreement,
		x509.KeyUsageCertSign,
		x509.KeyUsageCRLSign,
		x509.KeyUsageEncipherOnly,
		x509.KeyUsageDecipherOnly,
	}
	arr := make([]types.JavaByte, 9)
	for i, b := range bits {
		if cert.KeyUsage&b != 0 {
			arr[i] = types.JavaByte(1)
		}
	}
	return object.MakePrimitiveObject(types.BoolArray, types.BoolArray, arr)
}

func x509GetExtendedKeyUsage(params []any) any {
	cert, gerr := requireX509Cert(params, "X509Certificate.getExtendedKeyUsage")
	if gerr != nil {
		return gerr
	}
	if len(cert.ExtKeyUsage) == 0 && len(cert.UnknownExtKeyUsage) == 0 {
		return object.Null
	}
	items := make([]any, 0, len(cert.ExtKeyUsage)+len(cert.UnknownExtKeyUsage))
	for _, eku := range cert.ExtKeyUsage {
		if oid := extKeyUsageToOID(eku); oid != "" {
			items = append(items, object.StringObjectFromGoString(oid))
		}
	}
	for _, oid := range cert.UnknownExtKeyUsage {
		items = append(items, object.StringObjectFromGoString(oid.String()))
	}
	return object.MakePrimitiveObject("java/util/ArrayList", types.Ref, items)
}

func x509GetBasicConstraints(params []any) any {
	cert, gerr := requireX509Cert(params, "X509Certificate.getBasicConstraints")
	if gerr != nil {
		return gerr
	}
	if !cert.BasicConstraintsValid || !cert.IsCA {
		return int64(-1)
	}
	if cert.MaxPathLen < 0 || (cert.MaxPathLen == 0 && !cert.MaxPathLenZero) {
		return int64(math.MaxInt32)
	}
	return int64(cert.MaxPathLen)
}

func x509GetSubjectAlternativeNames(params []any) any {
	cert, gerr := requireX509Cert(params, "X509Certificate.getSubjectAlternativeNames")
	if gerr != nil {
		return gerr
	}
	var entries []any
	addEntry := func(typ int64, val string) {
		intObj := object.MakePrimitiveObject("java/lang/Integer", types.Int, typ)
		pair := []any{intObj, object.StringObjectFromGoString(val)}
		entries = append(entries, object.MakePrimitiveObject("java/util/ArrayList", types.Ref, pair))
	}
	for _, email := range cert.EmailAddresses {
		addEntry(1, email)
	}
	for _, dns := range cert.DNSNames {
		addEntry(2, dns)
	}
	for _, uri := range cert.URIs {
		addEntry(6, uri.String())
	}
	for _, ip := range cert.IPAddresses {
		addEntry(7, ip.String())
	}
	if len(entries) == 0 {
		return object.Null
	}
	return object.MakePrimitiveObject("java/util/ArrayList", types.Ref, entries)
}

func x509GetCriticalExtensionOIDs(params []any) any {
	cert, gerr := requireX509Cert(params, "X509Certificate.getCriticalExtensionOIDs")
	if gerr != nil {
		return gerr
	}
	setMap := make(map[any]any)
	for _, ext := range cert.Extensions {
		if ext.Critical {
			setMap[ext.Id.String()] = object.StringObjectFromGoString(ext.Id.String())
		}
	}
	return object.MakePrimitiveObject("java/util/HashSet", types.Ref, setMap)
}

func x509GetNonCriticalExtensionOIDs(params []any) any {
	cert, gerr := requireX509Cert(params, "X509Certificate.getNonCriticalExtensionOIDs")
	if gerr != nil {
		return gerr
	}
	setMap := make(map[any]any)
	for _, ext := range cert.Extensions {
		if !ext.Critical {
			setMap[ext.Id.String()] = object.StringObjectFromGoString(ext.Id.String())
		}
	}
	return object.MakePrimitiveObject("java/util/HashSet", types.Ref, setMap)
}

func x509GetExtensionValue(params []any) any {
	cert, gerr := requireX509Cert(params, "X509Certificate.getExtensionValue")
	if gerr != nil {
		return gerr
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return object.Null
	}
	oidStr := object.GoStringFromStringObject(params[1].(*object.Object))
	for _, ext := range cert.Extensions {
		if ext.Id.String() == oidStr {
			// Java spec: returns the DER-encoded OCTET STRING for the extension value.
			encoded, err := asn1.Marshal(ext.Value)
			if err != nil {
				return object.Null
			}
			return object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, object.JavaByteArrayFromGoByteArray(encoded))
		}
	}
	return object.Null
}

// ----------------------- X500Principal G-Functions -----------------------

func x500PrincipalInitString(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "X500Principal.<init>: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "X500Principal.<init>: null name")
	}
	self := params[0].(*object.Object)
	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	self.FieldTable["name"] = object.Field{Ftype: types.StringClassName, Fvalue: params[1]}
	return nil
}

func x500PrincipalInitBytes(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "X500Principal.<init>: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "X500Principal.<init>: null byte array")
	}
	self := params[0].(*object.Object)
	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	arrObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "X500Principal.<init>: invalid byte array")
	}
	var raw []byte
	switch v := arrObj.FieldTable["value"].Fvalue.(type) {
	case []types.JavaByte:
		raw = object.GoByteArrayFromJavaByteArray(v)
	case []byte:
		raw = make([]byte, len(v))
		copy(raw, v)
	default:
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "X500Principal.<init>: invalid byte array content")
	}
	self.FieldTable["encoded"] = object.Field{Ftype: types.GoByteArray, Fvalue: raw}
	self.FieldTable["name"] = object.Field{
		Ftype:  types.StringClassName,
		Fvalue: object.StringObjectFromGoString(string(raw)),
	}
	return nil
}

func x500PrincipalGetName(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "X500Principal.getName: null receiver")
	}
	self := params[0].(*object.Object)
	if self.FieldTable != nil {
		if fld, ok := self.FieldTable["name"]; ok && fld.Fvalue != nil {
			if sObj, ok := fld.Fvalue.(*object.Object); ok {
				return sObj
			}
		}
	}
	return object.StringObjectFromGoString("")
}

func x500PrincipalGetNameFormat(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "X500Principal.getName: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "X500Principal.getName: null format")
	}
	format := object.GoStringFromStringObject(params[1].(*object.Object))
	switch format {
	case "RFC2253", "RFC1779", "CANONICAL":
		return x500PrincipalGetName(params[:1])
	default:
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "invalid format specified: "+format)
	}
}

func x500PrincipalGetEncoded(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "X500Principal.getEncoded: null receiver")
	}
	self := params[0].(*object.Object)
	if self.FieldTable != nil {
		if fld, ok := self.FieldTable["encoded"]; ok {
			if raw, ok := fld.Fvalue.([]byte); ok && len(raw) > 0 {
				out := make([]byte, len(raw))
				copy(out, raw)
				return object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, object.JavaByteArrayFromGoByteArray(out))
			}
		}
	}
	nameObj := x500PrincipalGetName(params).(*object.Object)
	raw := []byte(object.GoStringFromStringObject(nameObj))
	return object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, object.JavaByteArrayFromGoByteArray(raw))
}

func x500PrincipalEquals(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) || params[1] == nil || object.IsNull(params[1]) {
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
	if b1, ok1 := self.FieldTable["encoded"].Fvalue.([]byte); ok1 && len(b1) > 0 {
		if b2, ok2 := other.FieldTable["encoded"].Fvalue.([]byte); ok2 && len(b2) > 0 {
			if bytes.Equal(b1, b2) {
				return types.JavaBoolTrue
			}
			return types.JavaBoolFalse
		}
	}
	n1 := object.GoStringFromStringObject(x500PrincipalGetName([]any{self}).(*object.Object))
	n2 := object.GoStringFromStringObject(x500PrincipalGetName([]any{other}).(*object.Object))
	if n1 == n2 {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func x500PrincipalHashCode(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return int64(0)
	}
	n := object.GoStringFromStringObject(x500PrincipalGetName(params).(*object.Object))
	var h int32
	for _, c := range n {
		h = 31*h + c
	}
	return int64(h)
}

// ----------------------- OID / Algorithm helpers -----------------------

func x509SigAlgName(alg x509.SignatureAlgorithm) string {
	switch alg {
	case x509.MD2WithRSA:
		return "MD2withRSA"
	case x509.MD5WithRSA:
		return "MD5withRSA"
	case x509.SHA1WithRSA:
		return "SHA1withRSA"
	case x509.SHA256WithRSA:
		return "SHA256withRSA"
	case x509.SHA384WithRSA:
		return "SHA384withRSA"
	case x509.SHA512WithRSA:
		return "SHA512withRSA"
	case x509.DSAWithSHA1:
		return "SHA1withDSA"
	case x509.DSAWithSHA256:
		return "SHA256withDSA"
	case x509.ECDSAWithSHA1:
		return "SHA1withECDSA"
	case x509.ECDSAWithSHA256:
		return "SHA256withECDSA"
	case x509.ECDSAWithSHA384:
		return "SHA384withECDSA"
	case x509.ECDSAWithSHA512:
		return "SHA512withECDSA"
	case x509.SHA256WithRSAPSS:
		return "SHA256withRSA/PSS"
	case x509.SHA384WithRSAPSS:
		return "SHA384withRSA/PSS"
	case x509.SHA512WithRSAPSS:
		return "SHA512withRSA/PSS"
	case x509.PureEd25519:
		return "Ed25519"
	default:
		return alg.String()
	}
}

func x509SigAlgOID(alg x509.SignatureAlgorithm) string {
	switch alg {
	case x509.MD2WithRSA:
		return "1.2.840.113549.1.1.2"
	case x509.MD5WithRSA:
		return "1.2.840.113549.1.1.4"
	case x509.SHA1WithRSA:
		return "1.2.840.113549.1.1.5"
	case x509.SHA256WithRSA:
		return "1.2.840.113549.1.1.11"
	case x509.SHA384WithRSA:
		return "1.2.840.113549.1.1.12"
	case x509.SHA512WithRSA:
		return "1.2.840.113549.1.1.13"
	case x509.DSAWithSHA1:
		return "1.2.840.10040.4.3"
	case x509.DSAWithSHA256:
		return "2.16.840.1.101.3.4.3.2"
	case x509.ECDSAWithSHA1:
		return "1.2.840.10045.4.1"
	case x509.ECDSAWithSHA256:
		return "1.2.840.10045.4.3.2"
	case x509.ECDSAWithSHA384:
		return "1.2.840.10045.4.3.3"
	case x509.ECDSAWithSHA512:
		return "1.2.840.10045.4.3.4"
	case x509.SHA256WithRSAPSS, x509.SHA384WithRSAPSS, x509.SHA512WithRSAPSS:
		return "1.2.840.113549.1.1.10"
	case x509.PureEd25519:
		return "1.3.101.112"
	default:
		return ""
	}
}

func extKeyUsageToOID(eku x509.ExtKeyUsage) string {
	switch eku {
	case x509.ExtKeyUsageAny:
		return "2.5.29.37.0"
	case x509.ExtKeyUsageServerAuth:
		return "1.3.6.1.5.5.7.3.1"
	case x509.ExtKeyUsageClientAuth:
		return "1.3.6.1.5.5.7.3.2"
	case x509.ExtKeyUsageCodeSigning:
		return "1.3.6.1.5.5.7.3.3"
	case x509.ExtKeyUsageEmailProtection:
		return "1.3.6.1.5.5.7.3.4"
	case x509.ExtKeyUsageIPSECEndSystem:
		return "1.3.6.1.5.5.7.3.5"
	case x509.ExtKeyUsageIPSECTunnel:
		return "1.3.6.1.5.5.7.3.6"
	case x509.ExtKeyUsageIPSECUser:
		return "1.3.6.1.5.5.7.3.7"
	case x509.ExtKeyUsageTimeStamping:
		return "1.3.6.1.5.5.7.3.8"
	case x509.ExtKeyUsageOCSPSigning:
		return "1.3.6.1.5.5.7.3.9"
	default:
		return ""
	}
}
