/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaxNet

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"io"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/javaNet"
	"jacobin/src/gfunction/javaSecurity"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"math/big"
	"net"
	"strconv"
	"testing"
	"time"
)

func generateCAAndServerCert(t *testing.T) (*x509.Certificate, tls.Certificate) {
	t.Helper()
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("ca key gen failed: %v", err)
	}
	caTmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "Jacobin Test CA"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTmpl, caTmpl, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatalf("ca cert gen failed: %v", err)
	}
	caCert, err := x509.ParseCertificate(caDER)
	if err != nil {
		t.Fatalf("ca cert parse failed: %v", err)
	}

	srvKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("server key gen failed: %v", err)
	}
	srvTmpl := &x509.Certificate{
		SerialNumber: big.NewInt(2),
		Subject:      pkix.Name{CommonName: "localhost"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{"localhost"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
	}
	srvDER, err := x509.CreateCertificate(rand.Reader, srvTmpl, caCert, &srvKey.PublicKey, caKey)
	if err != nil {
		t.Fatalf("server cert gen failed: %v", err)
	}

	tlsCert := tls.Certificate{
		Certificate: [][]byte{srvDER, caDER},
		PrivateKey:  srvKey,
	}
	return caCert, tlsCert
}

func TestSSLSocketConnectTimeoutUsesHostnameAndRejectsUnresolvedAddress(t *testing.T) {
	globals.InitGlobals("test")
	socketClass := "javax/net/ssl/SSLSocket"
	socket := object.MakeEmptyObjectWithClassName(&socketClass)
	addressClass := "java/net/InetSocketAddress"
	address := object.MakeEmptyObjectWithClassName(&addressClass)
	address.FieldTable["hostname"] = object.Field{Ftype: "Ljava/lang/String;", Fvalue: "\x00"}
	address.FieldTable["port"] = object.Field{Ftype: "I", Fvalue: int64(0)}

	result := sslSocketConnectTimeout([]any{socket, address, int64(0)})
	if errBlk, ok := result.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.UnknownHostException {
		t.Fatalf("expected hostname field to be used for name resolution, got %v", result)
	}

	delete(address.FieldTable, "hostname")
	result = sslSocketConnectTimeout([]any{socket, address, int64(0)})
	if errBlk, ok := result.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.UnknownHostException {
		t.Fatalf("expected UnknownHostException for unresolved address, got %v", result)
	}
}

func TestTrustManagerFactoryAndSSLContextBasics(t *testing.T) {
	globals.InitGlobals("test")
	javaSecurity.Load_Security_Provider()
	javaSecurity.Load_Security_Cert_Certificate()
	javaSecurity.Load_Security_Cert_X509Certificate()
	javaSecurity.Load_Security_KeyStore()
	Load_Javax_Net_Ssl_Exceptions()
	Load_Javax_Net_Ssl_TrustManagerFactory()
	Load_Javax_Net_Ssl_SSLContext()
	Load_Javax_Net_Ssl_HandshakeCompletedListener()
	Load_Javax_Net_Ssl_HandshakeCompletedEvent()
	Load_Javax_Net_Ssl_SSLSocket()

	// TrustManagerFactory.getDefaultAlgorithm
	if alg := object.GoStringFromStringObject(tmfGetDefaultAlgorithm(nil).(*object.Object)); alg != "PKIX" {
		t.Fatalf("expected PKIX, got %s", alg)
	}

	// Unknown algorithm -> NoSuchAlgorithmException
	if res := tmfGetInstance([]any{object.StringObjectFromGoString("BADALG")}); res == nil {
		t.Fatalf("expected NoSuchAlgorithmException")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NoSuchAlgorithmException {
		t.Fatalf("expected NoSuchAlgorithmException, got %v", res)
	}

	// getTrustManagers before init -> IllegalStateException
	tmfObj := tmfGetInstance([]any{object.StringObjectFromGoString("PKIX")}).(*object.Object)
	if res := tmfGetTrustManagers([]any{tmfObj}); res == nil {
		t.Fatalf("expected IllegalStateException")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalStateException {
		t.Fatalf("expected IllegalStateException, got %v", res)
	}

	// SSLContext unknown protocol -> NoSuchAlgorithmException
	if res := sslContextGetInstance([]any{object.StringObjectFromGoString("BOGUS")}); res == nil {
		t.Fatalf("expected NoSuchAlgorithmException")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NoSuchAlgorithmException {
		t.Fatalf("expected NoSuchAlgorithmException, got %v", res)
	}

	// SSLContext.getSocketFactory before init -> IllegalStateException
	ctxObj := sslContextGetInstance([]any{object.StringObjectFromGoString("TLS")}).(*object.Object)
	if res := sslContextGetSocketFactory([]any{ctxObj}); res == nil {
		t.Fatalf("expected IllegalStateException")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalStateException {
		t.Fatalf("expected IllegalStateException, got %v", res)
	}

	// SSLContext.getDefault is already initialized
	defCtx := sslContextGetDefault(nil).(*object.Object)
	if sf := sslContextGetSocketFactory([]any{defCtx}); sf == nil {
		t.Fatalf("expected non-null SocketFactory from default SSLContext")
	} else if _, isErr := sf.(*ghelpers.GErrBlk); isErr {
		t.Fatalf("unexpected error from default SSLContext.getSocketFactory: %v", sf)
	}

	// SSLPeerUnverifiedException on unhandshaked session & HandshakeCompletedEvent
	unconnSock := makeSSLSocketObject(nil)
	invalidSess := sslSocketGetSession([]any{unconnSock}).(*object.Object)
	if valid := sslSessionIsValid([]any{invalidSess}); valid != types.JavaBoolFalse {
		t.Fatalf("expected unconnected session to be invalid")
	}
	if res := sslSessionGetPeerCertificates([]any{invalidSess}); res == nil {
		t.Fatalf("expected SSLPeerUnverifiedException")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.SSLPeerUnverifiedException {
		t.Fatalf("expected SSLPeerUnverifiedException, got %v", res)
	}

	evtObj := newHandshakeCompletedEventObject(unconnSock, invalidSess)
	if res := handshakeCompletedEventGetPeerCertificates([]any{evtObj}); res == nil {
		t.Fatalf("expected SSLPeerUnverifiedException from event")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.SSLPeerUnverifiedException {
		t.Fatalf("expected SSLPeerUnverifiedException, got %v", res)
	}
	if gotSock := handshakeCompletedEventGetSocket([]any{evtObj}); gotSock != unconnSock {
		t.Fatalf("expected event.getSocket() to return source socket")
	}
}

func TestSSLSocketEndToEndTLSHandshakeAndIO(t *testing.T) {
	globals.InitGlobals("test")
	javaSecurity.Load_Security_Provider()
	javaSecurity.Load_Security_Cert_Certificate()
	javaSecurity.Load_Security_Cert_X509Certificate()
	javaSecurity.Load_Security_KeyStore()
	Load_Javax_Net_Ssl_Exceptions()
	Load_Javax_Net_Ssl_TrustManagerFactory()
	Load_Javax_Net_Ssl_SSLContext()
	Load_Javax_Net_Ssl_HandshakeCompletedListener()
	Load_Javax_Net_Ssl_HandshakeCompletedEvent()
	Load_Javax_Net_Ssl_SSLSocket()

	caCert, srvTLSCert := generateCAAndServerCert(t)

	// Start local TLS echo server
	srvCfg := &tls.Config{
		Certificates: []tls.Certificate{srvTLSCert},
		MinVersion:   tls.VersionTLS12,
	}
	ln, err := tls.Listen("tcp", "127.0.0.1:0", srvCfg)
	if err != nil {
		t.Fatalf("tls.Listen failed: %v", err)
	}
	defer ln.Close()

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				_, _ = io.Copy(c, c)
			}(conn)
		}
	}()

	_, portStr, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(portStr)

	// Build KeyStore with trusted CA cert
	ksGetInst := ghelpers.MethodSignatures["java/security/KeyStore.getInstance(Ljava/lang/String;)Ljava/security/KeyStore;"].GFunction
	ksLoad := ghelpers.MethodSignatures["java/security/KeyStore.load(Ljava/io/InputStream;[C)V"].GFunction
	ksSetCert := ghelpers.MethodSignatures["java/security/KeyStore.setCertificateEntry(Ljava/lang/String;Ljava/security/cert/Certificate;)V"].GFunction

	ksObj := ksGetInst([]any{object.StringObjectFromGoString("JKS")}).(*object.Object)
	ksLoad([]any{ksObj, object.Null, object.Null})
	ksSetCert([]any{ksObj, object.StringObjectFromGoString("ca"), javaSecurity.NewX509CertificateObject(caCert)})

	// TrustManagerFactory -> SSLContext -> SSLSocketFactory
	tmfObj := tmfGetInstance([]any{object.StringObjectFromGoString("PKIX")}).(*object.Object)
	if res := tmfInitKeyStore([]any{tmfObj, ksObj}); res != nil {
		t.Fatalf("tmf.init(ks) failed: %v", res)
	}
	tmsObj := tmfGetTrustManagers([]any{tmfObj}).(*object.Object)

	ctxObj := sslContextGetInstance([]any{object.StringObjectFromGoString("TLS")}).(*object.Object)
	if res := sslContextInit([]any{ctxObj, object.Null, tmsObj, object.Null}); res != nil {
		t.Fatalf("sslContext.init failed: %v", res)
	}
	sfObj := sslContextGetSocketFactory([]any{ctxObj}).(*object.Object)

	// Create SSLSocket connected to local TLS server
	sockRes := sslSocketFactoryCreateSocketHostPort([]any{sfObj, object.StringObjectFromGoString("127.0.0.1"), int64(port)})
	if errBlk, isErr := sockRes.(*ghelpers.GErrBlk); isErr {
		t.Fatalf("createSocket failed: %v", errBlk)
	}
	sslSock := sockRes.(*object.Object)
	defer sslSocketClose([]any{sslSock})

	// Add and remove HandshakeCompletedListener validation
	if res := sslSocketAddHandshakeCompletedListener([]any{sslSock, object.Null}); res == nil {
		t.Fatalf("expected IllegalArgumentException for null listener")
	}
	dummyListener := object.MakeEmptyObject()
	if res := sslSocketAddHandshakeCompletedListener([]any{sslSock, dummyListener}); res != nil {
		t.Fatalf("addHandshakeCompletedListener failed: %v", res)
	}
	if res := sslSocketRemoveHandshakeCompletedListener([]any{sslSock, dummyListener}); res != nil {
		t.Fatalf("removeHandshakeCompletedListener failed: %v", res)
	}
	if res := sslSocketRemoveHandshakeCompletedListener([]any{sslSock, dummyListener}); res == nil {
		t.Fatalf("expected IllegalArgumentException removing unregistered listener")
	}

	// Restrict TLS options before the handshake and verify that they reach the TLS connection.
	if res := sslSocketSetEnabledProtocols([]any{sslSock, stringSliceToJavaStringArray([]string{"TLSv1.2"})}); res != nil {
		t.Fatalf("setEnabledProtocols failed: %v", res)
	}
	enabledCipherSuite := "TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384"
	if res := sslSocketSetEnabledCipherSuites([]any{sslSock, stringSliceToJavaStringArray([]string{enabledCipherSuite})}); res != nil {
		t.Fatalf("setEnabledCipherSuites failed: %v", res)
	}

	// Start TLS handshake
	if res := sslSocketStartHandshake([]any{sslSock}); res != nil {
		t.Fatalf("startHandshake failed: %v", res)
	}

	// Verify SSLSession & peer certificates
	sessObj := sslSocketGetSession([]any{sslSock}).(*object.Object)
	if valid := sslSessionIsValid([]any{sessObj}); valid != types.JavaBoolTrue {
		t.Fatalf("expected valid SSLSession after handshake")
	}
	proto := object.GoStringFromStringObject(sslSessionGetProtocol([]any{sessObj}).(*object.Object))
	cipher := object.GoStringFromStringObject(sslSessionGetCipherSuite([]any{sessObj}).(*object.Object))
	if proto != "TLSv1.2" {
		t.Fatalf("expected TLSv1.2 from enabled protocols, got %s", proto)
	}
	if cipher != enabledCipherSuite {
		t.Fatalf("expected enabled cipher suite %s, got %s", enabledCipherSuite, cipher)
	}

	peerCertsObj := sslSessionGetPeerCertificates([]any{sessObj}).(*object.Object)
	peerCerts := peerCertsObj.FieldTable["value"].Fvalue.([]*object.Object)
	if len(peerCerts) == 0 {
		t.Fatalf("expected non-empty peer certificate chain")
	}
	if x509Cert, ok := javaSecurity.GetX509Certificate(peerCerts[0]); !ok || x509Cert.Subject.CommonName != "localhost" {
		t.Fatalf("expected peer cert CN=localhost, got ok=%v cert=%v", ok, x509Cert)
	}

	// Encrypted echo over SSLSocket streams
	outStream := sslSocketGetOutputStream([]any{sslSock}).(*object.Object)
	inStream := sslSocketGetInputStream([]any{sslSock}).(*object.Object)

	msg := []byte("hello-tls-jacobin")
	msgObj := object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, object.JavaByteArrayFromGoByteArray(msg))
	if res := sslOutputStreamWriteBytes([]any{outStream, msgObj}); res != nil {
		t.Fatalf("SSLOutputStream.write failed: %v", res)
	}

	bufObj := object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, make([]types.JavaByte, len(msg)))
	readRes := sslInputStreamReadBytes([]any{inStream, bufObj})
	if errBlk, isErr := readRes.(*ghelpers.GErrBlk); isErr {
		t.Fatalf("SSLInputStream.read failed: %v", errBlk)
	}
	n := readRes.(int64)
	got := string(object.GoByteArrayFromJavaByteArray(bufObj.FieldTable["value"].Fvalue.([]types.JavaByte)[:n]))
	if got != "hello-tls-jacobin" {
		t.Fatalf("expected echo 'hello-tls-jacobin', got %q", got)
	}

	// Untrusted server handshake must fail with SSLHandshakeException
	emptyKS := ksGetInst([]any{object.StringObjectFromGoString("JKS")}).(*object.Object)
	ksLoad([]any{emptyKS, object.Null, object.Null})
	tmfEmpty := tmfGetInstance([]any{object.StringObjectFromGoString("PKIX")}).(*object.Object)
	tmfInitKeyStore([]any{tmfEmpty, emptyKS})
	ctxEmpty := sslContextGetInstance([]any{object.StringObjectFromGoString("TLS")}).(*object.Object)
	sslContextInit([]any{ctxEmpty, object.Null, tmfGetTrustManagers([]any{tmfEmpty}), object.Null})
	sfEmpty := sslContextGetSocketFactory([]any{ctxEmpty}).(*object.Object)
	badSock := sslSocketFactoryCreateSocketHostPort([]any{sfEmpty, object.StringObjectFromGoString("127.0.0.1"), int64(port)}).(*object.Object)
	defer sslSocketClose([]any{badSock})
	if res := sslSocketStartHandshake([]any{badSock}); res == nil {
		t.Fatalf("expected SSLHandshakeException for untrusted server cert")
	} else if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.SSLHandshakeException {
		t.Fatalf("expected SSLHandshakeException, got %v", res)
	}
}

func TestNewSSLSessionObjectFromConnectionState(t *testing.T) {
	globals.InitGlobals("test")
	javaSecurity.Load_Security_Cert_Certificate()
	javaSecurity.Load_Security_Cert_X509Certificate()
	Load_Javax_Net_Ssl_SSLSocket()

	if javaNet.SSLSessionFromTLSStateFunc == nil {
		t.Fatalf("expected javaxNet to register javaNet.SSLSessionFromTLSStateFunc")
	}
	if got := NewSSLSessionObjectFromConnectionState(nil, "example.com", 443, nil); got != nil {
		t.Fatalf("expected nil for nil ConnectionState, got %v", got)
	}

	caCert, srvTLSCert := generateCAAndServerCert(t)
	srvCert, err := x509.ParseCertificate(srvTLSCert.Certificate[0])
	if err != nil {
		t.Fatalf("failed to parse server cert: %v", err)
	}

	cs := &tls.ConnectionState{
		Version:          tls.VersionTLS13,
		CipherSuite:      tls.TLS_AES_128_GCM_SHA256,
		ServerName:       "example.com",
		PeerCertificates: []*x509.Certificate{srvCert, caCert},
	}

	sessObj := javaNet.SSLSessionFromTLSStateFunc(cs, "example.com", 443, []*x509.Certificate{caCert})
	if sessObj == nil {
		t.Fatalf("expected non-nil SSLSession object")
	}
	if valid := sslSessionIsValid([]any{sessObj}); valid != types.JavaBoolTrue {
		t.Fatalf("expected valid SSLSession, got %v", valid)
	}
	if proto := object.GoStringFromStringObject(sslSessionGetProtocol([]any{sessObj}).(*object.Object)); proto != "TLSv1.3" {
		t.Fatalf("expected protocol TLSv1.3, got %q", proto)
	}
	if suite := object.GoStringFromStringObject(sslSessionGetCipherSuite([]any{sessObj}).(*object.Object)); suite != "TLS_AES_128_GCM_SHA256" {
		t.Fatalf("expected cipher suite TLS_AES_128_GCM_SHA256, got %q", suite)
	}
	if host := object.GoStringFromStringObject(sslSessionGetPeerHost([]any{sessObj}).(*object.Object)); host != "example.com" {
		t.Fatalf("expected peerHost example.com, got %q", host)
	}
	if port := sslSessionGetPeerPort([]any{sessObj}); port != int64(443) {
		t.Fatalf("expected peerPort 443, got %v", port)
	}

	peerCertsObj := sslSessionGetPeerCertificates([]any{sessObj}).(*object.Object)
	peerCerts := peerCertsObj.FieldTable["value"].Fvalue.([]*object.Object)
	if len(peerCerts) != 2 {
		t.Fatalf("expected 2 peer certificates, got %d", len(peerCerts))
	}
	if x, ok := javaSecurity.GetX509Certificate(peerCerts[0]); !ok || x.Subject.CommonName != "localhost" {
		t.Fatalf("unexpected first peer cert: ok=%v cert=%v", ok, x)
	}

	localCertsObj := sslSessionGetLocalCertificates([]any{sessObj}).(*object.Object)
	localCerts := localCertsObj.FieldTable["value"].Fvalue.([]*object.Object)
	if len(localCerts) != 1 {
		t.Fatalf("expected 1 local certificate, got %d", len(localCerts))
	}
}
