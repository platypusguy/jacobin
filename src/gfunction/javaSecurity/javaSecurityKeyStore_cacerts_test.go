package javaSecurity

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"

	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"

	pkcs12 "software.sslmate.com/src/go-pkcs12"
)

func TestKeyStoreCacertsFormats(t *testing.T) {
	globals.InitGlobals("test")
	Load_Security_Provider()
	Load_Security_Cert_Certificate()
	Load_Security_Cert_X509Certificate()
	Load_Security_KeyStore()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		NotBefore:    time.Now(),
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	certs := []*x509.Certificate{cert}

	jks, err := encodeJKS(map[string]*keyStoreEntry{
		"ca": {creationDate: time.Now(), cert: NewX509CertificateObject(cert)},
	}, "changeit")
	if err != nil {
		t.Fatal(err)
	}
	passwordless, err := pkcs12.Passwordless.EncodeTrustStore(certs, "")
	if err != nil {
		t.Fatal(err)
	}
	protected, err := pkcs12.Modern.EncodeTrustStore(certs, "changeit")
	if err != nil {
		t.Fatal(err)
	}

	for name, data := range map[string][]byte{"JKS": jks, "PKCS12 password-less": passwordless, "PKCS12": protected} {
		st := &keyStoreState{}
		if gerr := loadKeyStoreFromBytes(st, data, "changeit", true); gerr != nil {
			t.Errorf("%s: %s", name, gerr.ErrMsg)
		} else if len(st.entries) != 1 {
			t.Errorf("%s: expected 1 entry, got %d", name, len(st.entries))
		}
	}

	if gerr := loadKeyStoreFromBytes(&keyStoreState{}, protected, "wrong", true); gerr == nil {
		t.Error("PKCS12 with wrong password: expected an error")
	}

	// Verify KeyStore.getInstance(File, char[]) detects both JKS and PKCS12 formats.
	dir := t.TempDir()
	for name, tc := range map[string]struct {
		data     []byte
		wantType string
	}{
		"cacerts-jks":          {data: jks, wantType: "JKS"},
		"cacerts-p12-nopass":   {data: passwordless, wantType: "PKCS12"},
		"cacerts-p12-pass":     {data: protected, wantType: "PKCS12"},
	} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, tc.data, 0600); err != nil {
			t.Fatal(err)
		}
		fileClass := "java/io/File"
		fileObj := object.MakeEmptyObjectWithClassName(&fileClass)
		fileObj.FieldTable[ghelpers.FilePath] = object.Field{
			Ftype:  types.Ref,
			Fvalue: object.JavaByteArrayFromGoString(p),
		}
		res := keyStoreGetInstanceFile([]any{fileObj, makeJavaCharArray("changeit")})
		ksObj, ok := res.(*object.Object)
		if !ok || ksObj == nil {
			t.Fatalf("%s: KeyStore.getInstance(File, char[]) failed: %v", name, res)
		}
		gotType := object.GoStringFromStringObject(keyStoreGetType([]any{ksObj}).(*object.Object))
		if gotType != tc.wantType {
			t.Errorf("%s: getType() = %q, want %q", name, gotType, tc.wantType)
		}
		gotCerts, err := GetKeyStoreCertificates(ksObj)
		if err != nil || len(gotCerts) != 1 {
			t.Errorf("%s: GetKeyStoreCertificates() = (%d, %v), want 1 cert", name, len(gotCerts), err)
		}
	}
}

func TestKeyStorePKCS12KeyEntryAndTrustStoreRoundTrip(t *testing.T) {
	globals.InitGlobals("test")
	Load_Security_Provider()
	Load_Security_Cert_Certificate()
	Load_Security_Cert_X509Certificate()
	Load_Security_KeyStore()

	now := time.Now()
	caCert, _ := generateTestCertPair(t, now.Add(-time.Hour), now.Add(24*time.Hour), true)
	srvCert, srvPriv := generateTestCertPair(t, now.Add(-time.Hour), now.Add(24*time.Hour), false)

	caCertObj := NewX509CertificateObject(caCert)
	srvCertObj := NewX509CertificateObject(srvCert)
	srvPrivObj, err := PrivateKeyObjectFromGoKey(srvPriv)
	if err != nil {
		t.Fatalf("PrivateKeyObjectFromGoKey failed: %v", err)
	}

	// 1. PKCS12 keystore with private key + cert chain round-trip
	ks := keyStoreGetInstance([]any{object.StringObjectFromGoString("PKCS12")}).(*object.Object)
	if res := keyStoreLoad([]any{ks, object.Null, object.Null}); res != nil {
		t.Fatalf("PKCS12 load(null, null) failed: %v", res)
	}
	chainObj := object.MakePrimitiveObject("[Ljava/security/cert/Certificate;", types.RefArray, []*object.Object{srvCertObj, caCertObj})
	if res := keyStoreSetKeyEntry([]any{ks, object.StringObjectFromGoString("echo-server"), srvPrivObj, makeJavaCharArray("changeit"), chainObj}); res != nil {
		t.Fatalf("setKeyEntry failed: %v", res)
	}

	baos := makeByteArrayOutputStream()
	if res := keyStoreStore([]any{ks, baos, makeJavaCharArray("changeit")}); res != nil {
		t.Fatalf("PKCS12 KeyStore.store failed: %v", res)
	}
	count := baos.FieldTable["count"].Fvalue.(int64)
	p12Bytes := object.GoByteArrayFromJavaByteArray(baos.FieldTable["buf"].Fvalue.([]types.JavaByte)[:count])

	// Wrong password must fail with IOException
	ksBad := keyStoreGetInstance([]any{object.StringObjectFromGoString("PKCS12")}).(*object.Object)
	if res := keyStoreLoad([]any{ksBad, makeByteArrayInputStream(p12Bytes), makeJavaCharArray("wrong")}); res == nil {
		t.Fatalf("expected IOException for wrong PKCS12 password")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IOException {
		t.Fatalf("expected IOException, got %v", res)
	}

	// Correct password recovers key entry and chain
	ksLoaded := keyStoreGetInstance([]any{object.StringObjectFromGoString("PKCS12")}).(*object.Object)
	if res := keyStoreLoad([]any{ksLoaded, makeByteArrayInputStream(p12Bytes), makeJavaCharArray("changeit")}); res != nil {
		t.Fatalf("PKCS12 KeyStore.load failed: %v", res)
	}
	if sz := keyStoreSize([]any{ksLoaded}).(int64); sz != 1 {
		t.Fatalf("expected 1 entry, got %d", sz)
	}
	enumObj := keyStoreAliases([]any{ksLoaded}).(*object.Object)
	if enumerationHasMoreElements([]any{enumObj}) != types.JavaBoolTrue {
		t.Fatalf("expected at least one alias")
	}
	aliasObj := enumerationNextElement([]any{enumObj}).(*object.Object)
	if isKey := keyStoreIsKeyEntry([]any{ksLoaded, aliasObj}); isKey != types.JavaBoolTrue {
		t.Fatalf("expected isKeyEntry true")
	}
	recoveredKey := keyStoreGetKey([]any{ksLoaded, aliasObj, makeJavaCharArray("changeit")})
	if _, ok := recoveredKey.(*object.Object); !ok {
		t.Fatalf("expected recovered private key object, got %v", recoveredKey)
	}
	recoveredChain := keyStoreGetCertificateChain([]any{ksLoaded, aliasObj}).(*object.Object)
	certsSlice := recoveredChain.FieldTable["value"].Fvalue.([]*object.Object)
	if len(certsSlice) != 2 {
		t.Fatalf("expected chain length 2, got %d", len(certsSlice))
	}

	// 2. PKCS12 truststore round-trip
	ts := keyStoreGetInstance([]any{object.StringObjectFromGoString("pkcs12")}).(*object.Object)
	if res := keyStoreLoad([]any{ts, object.Null, object.Null}); res != nil {
		t.Fatalf("PKCS12 truststore load(null, null) failed: %v", res)
	}
	if res := keyStoreSetCertificateEntry([]any{ts, object.StringObjectFromGoString("my-ca"), caCertObj}); res != nil {
		t.Fatalf("setCertificateEntry failed: %v", res)
	}
	tsBaos := makeByteArrayOutputStream()
	if res := keyStoreStore([]any{ts, tsBaos, makeJavaCharArray("changeit")}); res != nil {
		t.Fatalf("PKCS12 truststore store failed: %v", res)
	}
	tsCount := tsBaos.FieldTable["count"].Fvalue.(int64)
	tsBytes := object.GoByteArrayFromJavaByteArray(tsBaos.FieldTable["buf"].Fvalue.([]types.JavaByte)[:tsCount])

	tsLoaded := keyStoreGetInstance([]any{object.StringObjectFromGoString("PKCS12")}).(*object.Object)
	if res := keyStoreLoad([]any{tsLoaded, makeByteArrayInputStream(tsBytes), makeJavaCharArray("changeit")}); res != nil {
		t.Fatalf("PKCS12 truststore load failed: %v", res)
	}
	gotCerts, err := GetKeyStoreCertificates(tsLoaded)
	if err != nil || len(gotCerts) != 1 {
		t.Fatalf("GetKeyStoreCertificates failed: len=%d err=%v", len(gotCerts), err)
	}
}
