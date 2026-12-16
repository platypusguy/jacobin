/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaxNet

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/javaNet"
	"jacobin/src/gfunction/javaSecurity"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"net"
	"strings"
	"testing"
)

func initSSLServerSocketTestEnv() {
	globals.InitGlobals("test")
	javaSecurity.Load_Security_Provider()
	javaSecurity.Load_Security_Cert_X509Certificate()
	javaSecurity.Load_Security_KeyStore()
	javaNet.Load_Net_InetAddress()
	javaNet.Load_Net_InetSocketAddress()
	Load_Javax_Net_Ssl_Exceptions()
	Load_Javax_Net_Ssl_KeyManagerFactory()
	Load_Javax_Net_Ssl_TrustManagerFactory()
	Load_Javax_Net_Ssl_SSLContext()
	Load_Javax_Net_Ssl_SSLSocket()
	Load_Javax_Net_Ssl_SSLServerSocket()
}

func TestSSLServerSocketFactoryAndOptions(t *testing.T) {
	initSSLServerSocketTestEnv()

	// Uninitialized SSLContext.getServerSocketFactory -> IllegalStateException
	ctx := sslContextGetInstance([]any{object.StringObjectFromGoString("TLS")}).(*object.Object)
	if res := sslContextGetServerSocketFactory([]any{ctx}); res == nil {
		t.Fatalf("expected error on uninitialized SSLContext.getServerSocketFactory")
	} else if gerr, ok := res.(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.IllegalStateException {
		t.Fatalf("expected IllegalStateException, got %#v", res)
	}

	// Default factory
	defFactoryObj, ok := sslServerSocketFactoryGetDefault(nil).(*object.Object)
	if !ok || defFactoryObj == nil {
		t.Fatalf("expected default SSLServerSocketFactory object")
	}

	// Cipher suites on factory
	defSuites := sslSocketGetSupportedCipherSuites(nil).(*object.Object)
	if arr, ok := defSuites.FieldTable["value"].Fvalue.([]*object.Object); !ok || len(arr) == 0 {
		t.Fatalf("expected non-empty cipher suites")
	}

	// Unbound SSLServerSocket via createServerSocket()
	srvObj, ok := sslServerSocketFactoryCreateEmpty([]any{defFactoryObj}).(*object.Object)
	if !ok || srvObj == nil {
		t.Fatalf("expected SSLServerSocket object")
	}
	if sslServerSocketIsBound([]any{srvObj}) != types.JavaBoolFalse {
		t.Fatalf("expected unbound SSLServerSocket")
	}
	if sslServerSocketIsClosed([]any{srvObj}) != types.JavaBoolFalse {
		t.Fatalf("expected open SSLServerSocket")
	}
	if port := sslServerSocketGetLocalPort([]any{srvObj}).(int64); port != -1 {
		t.Fatalf("expected localPort -1 when unbound, got %d", port)
	}

	// Accept before bind -> SocketException
	if res := sslServerSocketAccept([]any{srvObj}); res == nil {
		t.Fatalf("expected error accepting on unbound socket")
	} else if gerr, ok := res.(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.SocketException {
		t.Fatalf("expected SocketException on unbound accept, got %#v", res)
	}

	// Socket options: reuseAddress, soTimeout, recvBufSize
	if res := sslServerSocketSetReuseAddress([]any{srvObj, types.JavaBoolTrue}); res != nil {
		t.Fatalf("setReuseAddress failed: %#v", res)
	}
	if sslServerSocketGetReuseAddress([]any{srvObj}) != types.JavaBoolTrue {
		t.Fatalf("expected reuseAddress true")
	}

	if res := sslServerSocketSetSoTimeout([]any{srvObj, int64(-1)}); res == nil {
		t.Fatalf("expected IllegalArgumentException for negative timeout")
	} else if gerr, ok := res.(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException, got %#v", res)
	}

	if res := sslServerSocketSetSoTimeout([]any{srvObj, int64(50)}); res != nil {
		t.Fatalf("setSoTimeout failed: %#v", res)
	}
	if got := sslServerSocketGetSoTimeout([]any{srvObj}).(int64); got != 50 {
		t.Fatalf("expected soTimeout 50, got %d", got)
	}

	if res := sslServerSocketSetReceiveBufferSize([]any{srvObj, int64(32768)}); res != nil {
		t.Fatalf("setReceiveBufferSize failed: %#v", res)
	}
	if got := sslServerSocketGetReceiveBufferSize([]any{srvObj}).(int64); got != 32768 {
		t.Fatalf("expected recvBufSize 32768, got %d", got)
	}

	// TLS options: protocols, client auth mutual exclusivity, client mode, session creation
	if sslServerSocketGetUseClientMode([]any{srvObj}) != types.JavaBoolFalse {
		t.Fatalf("expected default useClientMode false on SSLServerSocket")
	}
	if sslServerSocketGetEnableSessionCreation([]any{srvObj}) != types.JavaBoolTrue {
		t.Fatalf("expected default enableSessionCreation true")
	}
	sslServerSocketSetNeedClientAuth([]any{srvObj, types.JavaBoolTrue})
	if sslServerSocketGetNeedClientAuth([]any{srvObj}) != types.JavaBoolTrue ||
		sslServerSocketGetWantClientAuth([]any{srvObj}) != types.JavaBoolFalse {
		t.Fatalf("expected needClientAuth=true, wantClientAuth=false")
	}
	sslServerSocketSetWantClientAuth([]any{srvObj, types.JavaBoolTrue})
	if sslServerSocketGetWantClientAuth([]any{srvObj}) != types.JavaBoolTrue ||
		sslServerSocketGetNeedClientAuth([]any{srvObj}) != types.JavaBoolFalse {
		t.Fatalf("expected wantClientAuth=true, needClientAuth=false")
	}

	tls13Arr := stringSliceToJavaStringArray([]string{"TLSv1.3"})
	if res := sslServerSocketSetEnabledProtocols([]any{srvObj, tls13Arr}); res != nil {
		t.Fatalf("setEnabledProtocols(TLSv1.3) failed: %#v", res)
	}
	badProtoArr := stringSliceToJavaStringArray([]string{"SSLv2"})
	if res := sslServerSocketSetEnabledProtocols([]any{srvObj, badProtoArr}); res == nil {
		t.Fatalf("expected IllegalArgumentException for unsupported protocol")
	} else if gerr, ok := res.(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException, got %#v", res)
	}

	// Bind to 127.0.0.1:0
	loopback := javaNet.MakeInetAddressObjectFromIP("127.0.0.1", net.IPv4(127, 0, 0, 1))
	ep := javaNet.MakeInetSocketAddressObject(loopback, "", 0)
	if res := sslServerSocketBind([]any{srvObj, ep}); res != nil {
		t.Fatalf("bind failed: %#v", res)
	}
	if sslServerSocketIsBound([]any{srvObj}) != types.JavaBoolTrue {
		t.Fatalf("expected isBound=true after bind")
	}
	boundPort := sslServerSocketGetLocalPort([]any{srvObj}).(int64)
	if boundPort <= 0 {
		t.Fatalf("expected positive bound port, got %d", boundPort)
	}
	if strObj := sslServerSocketToString([]any{srvObj}).(*object.Object); !strings.Contains(object.GoStringFromStringObject(strObj), "SSLServerSocket[") {
		t.Fatalf("unexpected toString: %s", object.GoStringFromStringObject(strObj))
	}

	// Accept timeout should return SocketTimeoutException
	if res := sslServerSocketAccept([]any{srvObj}); res == nil {
		t.Fatalf("expected SocketTimeoutException on accept timeout")
	} else if gerr, ok := res.(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.SocketTimeoutException {
		t.Fatalf("expected SocketTimeoutException, got %#v", res)
	}

	// Close
	if res := sslServerSocketClose([]any{srvObj}); res != nil {
		t.Fatalf("close failed: %#v", res)
	}
	if sslServerSocketIsClosed([]any{srvObj}) != types.JavaBoolTrue {
		t.Fatalf("expected isClosed=true after close")
	}
	if res := sslServerSocketAccept([]any{srvObj}); res == nil {
		t.Fatalf("expected SocketException on closed socket accept")
	} else if gerr, ok := res.(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.SocketException {
		t.Fatalf("expected SocketException, got %#v", res)
	}

	// Factory createServerSocket(port) with invalid port -> IllegalArgumentException
	if res := sslServerSocketFactoryCreatePort([]any{defFactoryObj, int64(70000)}); res == nil {
		t.Fatalf("expected IllegalArgumentException for port 70000")
	} else if gerr, ok := res.(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException, got %#v", res)
	}
}

func TestSSLServerSocketEndToEndTLSHandshakeAndEcho(t *testing.T) {
	initSSLServerSocketTestEnv()

	// Build server KeyStore + KeyManagerFactory + SSLContext
	ksObj, caCert := makeTestKeyStoreWithServerKey(t, "PKCS12", "server-key", "changeit")
	kmf := kmfGetInstance([]any{object.StringObjectFromGoString("SunX509")}).(*object.Object)
	if res := kmfInitKeyStore([]any{kmf, ksObj, makeCharArrayObj("changeit")}); res != nil {
		t.Fatalf("KeyManagerFactory.init failed: %#v", res)
	}
	kms := kmfGetKeyManagers([]any{kmf})

	srvCtx := sslContextGetInstance([]any{object.StringObjectFromGoString("TLS")}).(*object.Object)
	if res := sslContextInit([]any{srvCtx, kms, object.Null, object.Null}); res != nil {
		t.Fatalf("server SSLContext.init failed: %#v", res)
	}
	srvFactory := sslContextGetServerSocketFactory([]any{srvCtx}).(*object.Object)

	loopback := javaNet.MakeInetAddressObjectFromIP("127.0.0.1", net.IPv4(127, 0, 0, 1))
	srvSockObj, ok := sslServerSocketFactoryCreatePortBacklogAddr([]any{srvFactory, int64(0), int64(10), loopback}).(*object.Object)
	if !ok || srvSockObj == nil {
		t.Fatalf("createServerSocket(0, 10, loopback) failed")
	}
	defer sslServerSocketClose([]any{srvSockObj})

	port := sslServerSocketGetLocalPort([]any{srvSockObj}).(int64)
	if port <= 0 {
		t.Fatalf("expected valid bound port, got %d", port)
	}

	// Build client TrustStore + TrustManagerFactory + SSLContext
	trustKs := ghelpers.MethodSignatures["java/security/KeyStore.getInstance(Ljava/lang/String;)Ljava/security/KeyStore;"].GFunction([]any{
		object.StringObjectFromGoString("PKCS12"),
	}).(*object.Object)
	ghelpers.MethodSignatures["java/security/KeyStore.load(Ljava/io/InputStream;[C)V"].GFunction([]any{
		trustKs, object.Null, object.Null,
	})
	ghelpers.MethodSignatures["java/security/KeyStore.setCertificateEntry(Ljava/lang/String;Ljava/security/cert/Certificate;)V"].GFunction([]any{
		trustKs, object.StringObjectFromGoString("ca"), javaSecurity.NewX509CertificateObject(caCert),
	})

	tmf := tmfGetInstance([]any{object.StringObjectFromGoString("PKIX")}).(*object.Object)
	if res := tmfInitKeyStore([]any{tmf, trustKs}); res != nil {
		t.Fatalf("TrustManagerFactory.init failed: %#v", res)
	}
	tms := tmfGetTrustManagers([]any{tmf})

	cliCtx := sslContextGetInstance([]any{object.StringObjectFromGoString("TLS")}).(*object.Object)
	if res := sslContextInit([]any{cliCtx, object.Null, tms, object.Null}); res != nil {
		t.Fatalf("client SSLContext.init failed: %#v", res)
	}
	cliFactory := sslContextGetSocketFactory([]any{cliCtx}).(*object.Object)

	// Run server accept + echo in a goroutine
	srvErrCh := make(chan any, 1)
	go func() {
		accepted := sslServerSocketAccept([]any{srvSockObj})
		acceptedObj, ok := accepted.(*object.Object)
		if !ok {
			srvErrCh <- accepted
			return
		}
		defer sslSocketClose([]any{acceptedObj})

		if sslSocketGetUseClientMode([]any{acceptedObj}) != types.JavaBoolFalse {
			srvErrCh <- "accepted SSLSocket should be in server mode (useClientMode=false)"
			return
		}

		inObj := sslSocketGetInputStream([]any{acceptedObj}).(*object.Object)
		outObj := sslSocketGetOutputStream([]any{acceptedObj}).(*object.Object)

		buf := object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, make([]types.JavaByte, 64))
		nRes := sslInputStreamReadBytes([]any{inObj, buf})
		n, ok := nRes.(int64)
		if !ok || n <= 0 {
			srvErrCh <- nRes
			return
		}

		// Verify server session after handshake
		sessObj := sslSocketGetSession([]any{acceptedObj}).(*object.Object)
		if sslSessionIsValid([]any{sessObj}) != types.JavaBoolTrue {
			srvErrCh <- "expected valid server SSLSession"
			return
		}
		localCerts := sslSessionGetLocalCertificates([]any{sessObj})
		if localCerts == object.Null {
			srvErrCh <- "expected non-null local certificates on server session"
			return
		}

		if wRes := sslOutputStreamWriteRange([]any{outObj, buf, int64(0), n}); wRes != nil {
			srvErrCh <- wRes
			return
		}
		srvErrCh <- nil
	}()

	// Client connects, writes "hello-tls", reads echo back
	cliSockRes := sslSocketFactoryCreateSocketHostPort([]any{cliFactory, object.StringObjectFromGoString("127.0.0.1"), port})
	cliSockObj, ok := cliSockRes.(*object.Object)
	if !ok {
		t.Fatalf("client createSocket failed: %#v", cliSockRes)
	}
	defer sslSocketClose([]any{cliSockObj})

	cliOut := sslSocketGetOutputStream([]any{cliSockObj}).(*object.Object)
	cliIn := sslSocketGetInputStream([]any{cliSockObj}).(*object.Object)

	msg := "hello-tls"
	msgArr := object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, object.JavaByteArrayFromGoByteArray([]byte(msg)))
	if wRes := sslOutputStreamWriteBytes([]any{cliOut, msgArr}); wRes != nil {
		t.Fatalf("client write failed: %#v", wRes)
	}

	replyBuf := object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, make([]types.JavaByte, 64))
	nRes := sslInputStreamReadBytes([]any{cliIn, replyBuf})
	n, ok := nRes.(int64)
	if !ok || n != int64(len(msg)) {
		t.Fatalf("client read failed: %#v", nRes)
	}
	got := string(object.GoByteArrayFromJavaByteArray(replyBuf.FieldTable["value"].Fvalue.([]types.JavaByte)[:n]))
	if got != msg {
		t.Fatalf("expected echoed %q, got %q", msg, got)
	}

	if srvErr := <-srvErrCh; srvErr != nil {
		t.Fatalf("server goroutine failed: %#v", srvErr)
	}
}
