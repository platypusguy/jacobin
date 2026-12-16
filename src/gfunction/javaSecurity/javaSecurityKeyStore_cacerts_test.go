package javaSecurity

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"math/big"
	"testing"
	"time"

	"jacobin/src/globals"

	pkcs12 "software.sslmate.com/src/go-pkcs12"
)

func TestKeyStoreCacertsFormats(t *testing.T) {
	globals.InitGlobals("test")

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
}
