/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaSecurity

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"math/big"
	"net"
	"testing"
	"time"
)

func generateTestCertPair(t *testing.T, notBefore, notAfter time.Time, isCA bool) (*x509.Certificate, *rsa.PrivateKey) {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa.GenerateKey failed: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(123456789),
		Subject: pkix.Name{
			CommonName:   "test.jacobin.org",
			Organization: []string{"Jacobin VM"},
		},
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  isCA,
		DNSNames:              []string{"localhost", "test.jacobin.org"},
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1")},
		EmailAddresses:        []string{"dev@jacobin.org"},
	}
	if isCA {
		tmpl.KeyUsage |= x509.KeyUsageCertSign
		tmpl.MaxPathLen = 2
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatalf("x509.CreateCertificate failed: %v", err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("x509.ParseCertificate failed: %v", err)
	}
	return cert, priv
}

func TestCertificateAndX509CertificateMethods(t *testing.T) {
	globals.InitGlobals("test")
	Load_Security_Cert_Certificate()
	Load_Security_Cert_X509Certificate()

	now := time.Now().Truncate(time.Second)
	cert, _ := generateTestCertPair(t, now.Add(-time.Hour), now.Add(24*time.Hour), true)
	certObj := NewX509CertificateObject(cert)

	// getType
	typObj := certificateGetType([]any{certObj}).(*object.Object)
	if got := object.GoStringFromStringObject(typObj); got != "X.509" {
		t.Fatalf("expected type X.509, got %s", got)
	}

	// getEncoded
	encObj := certificateGetEncoded([]any{certObj}).(*object.Object)
	encBytes := object.GoByteArrayFromJavaByteArray(encObj.FieldTable["value"].Fvalue.([]types.JavaByte))
	if len(encBytes) != len(cert.Raw) {
		t.Fatalf("expected encoded len %d, got %d", len(cert.Raw), len(encBytes))
	}

	// getPublicKey & verify (valid)
	pubObj := certificateGetPublicKey([]any{certObj}).(*object.Object)
	if res := certificateVerify([]any{certObj, pubObj}); res != nil {
		t.Fatalf("expected valid self-signed verify to return nil, got %v", res)
	}

	// verify with wrong key -> SignatureException
	otherKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	wrongPubObj, _ := PublicKeyObjectFromGoKey(&otherKey.PublicKey)
	if res := certificateVerify([]any{certObj, wrongPubObj}); res == nil {
		t.Fatalf("expected verify with wrong key to fail")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.SignatureException {
		t.Fatalf("expected SignatureException, got %v", res)
	}

	// verify with null key -> InvalidKeyException
	if res := certificateVerify([]any{certObj, object.Null}); res == nil {
		t.Fatalf("expected verify with null key to fail")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.InvalidKeyException {
		t.Fatalf("expected InvalidKeyException, got %v", res)
	}

	// equals & hashCode
	certObj2 := NewX509CertificateObject(cert)
	if eq := certificateEquals([]any{certObj, certObj2}); eq != types.JavaBoolTrue {
		t.Fatalf("expected identical certs to be equal")
	}
	if h1, h2 := certificateHashCode([]any{certObj}), certificateHashCode([]any{certObj2}); h1 != h2 {
		t.Fatalf("expected identical hashCodes, got %v != %v", h1, h2)
	}

	// X509 methods
	if v := x509GetVersion([]any{certObj}).(int64); v != 3 {
		t.Fatalf("expected X.509 version 3, got %d", v)
	}
	snObj := x509GetSerialNumber([]any{certObj}).(*object.Object)
	if sn := snObj.FieldTable["value"].Fvalue.(*big.Int); sn.Int64() != 123456789 {
		t.Fatalf("expected serial 123456789, got %s", sn.String())
	}

	subjObj := x509GetSubjectX500Principal([]any{certObj}).(*object.Object)
	subjName := object.GoStringFromStringObject(x500PrincipalGetName([]any{subjObj}).(*object.Object))
	if subjName == "" {
		t.Fatalf("expected non-empty subject principal name")
	}
	issObj := x509GetIssuerX500Principal([]any{certObj}).(*object.Object)
	if eq := x500PrincipalEquals([]any{subjObj, issObj}); eq != types.JavaBoolTrue {
		t.Fatalf("expected self-signed subject and issuer principals to be equal")
	}

	// checkValidity() now
	if res := x509CheckValidityNow([]any{certObj}); res != nil {
		t.Fatalf("expected valid cert checkValidity() to pass, got %v", res)
	}

	// checkValidity(Date) before notBefore -> CertificateNotYetValidException
	pastDate := newJavaDateObject(now.Add(-48 * time.Hour))
	if res := x509CheckValidityDate([]any{certObj, pastDate}); res == nil {
		t.Fatalf("expected CertificateNotYetValidException")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.CertificateNotYetValidException {
		t.Fatalf("expected CertificateNotYetValidException, got %v", res)
	}

	// checkValidity(Date) after notAfter -> CertificateExpiredException
	futureDate := newJavaDateObject(now.Add(48 * time.Hour))
	if res := x509CheckValidityDate([]any{certObj, futureDate}); res == nil {
		t.Fatalf("expected CertificateExpiredException")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.CertificateExpiredException {
		t.Fatalf("expected CertificateExpiredException, got %v", res)
	}

	// getBasicConstraints -> 2 (CA with MaxPathLen=2)
	if bc := x509GetBasicConstraints([]any{certObj}).(int64); bc != 2 {
		t.Fatalf("expected basicConstraints 2, got %d", bc)
	}

	// getKeyUsage -> 9-element boolean array with digitalSignature (0) & keyCertSign (5) set
	kuObj := x509GetKeyUsage([]any{certObj}).(*object.Object)
	kuArr := kuObj.FieldTable["value"].Fvalue.([]types.JavaByte)
	if len(kuArr) != 9 || kuArr[0] != 1 || kuArr[5] != 1 {
		t.Fatalf("unexpected keyUsage array: %v", kuArr)
	}

	// getExtendedKeyUsage -> contains serverAuth OID 1.3.6.1.5.5.7.3.1
	ekuObj := x509GetExtendedKeyUsage([]any{certObj}).(*object.Object)
	ekuItems := ekuObj.FieldTable["value"].Fvalue.([]any)
	if len(ekuItems) != 1 || object.GoStringFromStringObject(ekuItems[0].(*object.Object)) != "1.3.6.1.5.5.7.3.1" {
		t.Fatalf("unexpected EKU list: %v", ekuItems)
	}

	// getSubjectAlternativeNames
	sanObj := x509GetSubjectAlternativeNames([]any{certObj}).(*object.Object)
	sanItems := sanObj.FieldTable["value"].Fvalue.([]any)
	if len(sanItems) < 3 {
		t.Fatalf("expected at least 3 SAN entries (email, dns, ip), got %d", len(sanItems))
	}

	// getSigAlgName & OID
	algName := object.GoStringFromStringObject(x509GetSigAlgName([]any{certObj}).(*object.Object))
	algOID := object.GoStringFromStringObject(x509GetSigAlgOID([]any{certObj}).(*object.Object))
	if algName == "" || algOID == "" {
		t.Fatalf("expected non-empty sigAlgName (%q) and sigAlgOID (%q)", algName, algOID)
	}

	// toString
	strObj := certificateToString([]any{certObj}).(*object.Object)
	if s := object.GoStringFromStringObject(strObj); s == "" {
		t.Fatalf("expected non-empty toString()")
	}
}
