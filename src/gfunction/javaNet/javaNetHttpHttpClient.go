/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaNet

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/statics"
	"jacobin/src/types"
	"math"
	"net"
	"net/http"
	"net/http/httptrace"
	"strconv"
	"sync"
	"time"
)

const (
	httpClientClassName             = "java/net/http/HttpClient"
	httpClientBuilderClassName      = "java/net/http/HttpClient$Builder"
	httpClientRedirectClassName     = "java/net/http/HttpClient$Redirect"
	httpClientVersionClassName      = "java/net/http/HttpClient$Version"
	httpClientStateFieldName        = "httpClientState"
	httpClientBuilderStateFieldName = "httpClientBuilderState"
	sslContextStateFieldName        = "sslContextState"
)

type tlsConfigProvider interface {
	CloneTLSConfig() (*tls.Config, bool)
}

// SSLSessionFromTLSStateFunc constructs a javax/net/ssl/SSLSession object
// from a completed Go *tls.ConnectionState. Registered by javaxNet to avoid
// a circular import between javaNet and javaxNet.
var SSLSessionFromTLSStateFunc func(cs *tls.ConnectionState, peerHost string, peerPort int, localCerts []*x509.Certificate) *object.Object

type trackedNetConn struct {
	net.Conn
	mu         sync.Mutex
	localCerts []*x509.Certificate
}

func (c *trackedNetConn) setLocalCerts(certs []*x509.Certificate) {
	c.mu.Lock()
	c.localCerts = certs
	c.mu.Unlock()
}

func (c *trackedNetConn) getLocalCerts() []*x509.Certificate {
	c.mu.Lock()
	certs := c.localCerts
	c.mu.Unlock()
	return certs
}

func parseTLSCertificateChain(cert *tls.Certificate) []*x509.Certificate {
	if cert == nil || len(cert.Certificate) == 0 {
		return nil
	}
	chain := make([]*x509.Certificate, 0, len(cert.Certificate))
	for i, raw := range cert.Certificate {
		if i == 0 && cert.Leaf != nil {
			chain = append(chain, cert.Leaf)
			continue
		}
		if parsed, err := x509.ParseCertificate(raw); err == nil {
			chain = append(chain, parsed)
		}
	}
	if len(chain) == 0 {
		return nil
	}
	return chain
}

func selectClientCertificate(
	cri *tls.CertificateRequestInfo,
	origGetClientCert func(*tls.CertificateRequestInfo) (*tls.Certificate, error),
	certs []tls.Certificate,
) (*tls.Certificate, error) {
	if origGetClientCert != nil {
		return origGetClientCert(cri)
	}
	for i := range certs {
		c := &certs[i]
		if sErr := cri.SupportsCertificate(c); sErr != nil {
			continue
		}
		return c, nil
	}
	return new(tls.Certificate), nil
}

func makeDialTLSContext(
	dialer *net.Dialer,
	baseTLSCfg *tls.Config,
	handshakeTimeout time.Duration,
	allowHTTP2 bool,
) func(ctx context.Context, network, addr string) (net.Conn, error) {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		rawConn, err := dialer.DialContext(ctx, network, addr)
		if err != nil {
			return nil, err
		}
		tracked := &trackedNetConn{Conn: rawConn}

		var connCfg *tls.Config
		if baseTLSCfg != nil {
			connCfg = baseTLSCfg.Clone()
		} else {
			connCfg = &tls.Config{}
		}
		if connCfg.ServerName == "" {
			if host, _, splitErr := net.SplitHostPort(addr); splitErr == nil {
				connCfg.ServerName = host
			}
		}
		if !allowHTTP2 {
			protos := make([]string, 0, len(connCfg.NextProtos))
			for _, p := range connCfg.NextProtos {
				if p != "h2" {
					protos = append(protos, p)
				}
			}
			if len(protos) == 0 {
				protos = []string{"http/1.1"}
			}
			connCfg.NextProtos = protos
		} else if len(connCfg.NextProtos) == 0 {
			connCfg.NextProtos = []string{"h2", "http/1.1"}
		}

		if len(connCfg.Certificates) > 0 || connCfg.GetClientCertificate != nil {
			origGetClientCert := connCfg.GetClientCertificate
			certs := make([]tls.Certificate, len(connCfg.Certificates))
			copy(certs, connCfg.Certificates)
			connCfg.GetClientCertificate = func(cri *tls.CertificateRequestInfo) (*tls.Certificate, error) {
				chosen, cErr := selectClientCertificate(cri, origGetClientCert, certs)
				if cErr != nil {
					return nil, cErr
				}
				tracked.setLocalCerts(parseTLSCertificateChain(chosen))
				return chosen, nil
			}
		}

		tlsConn := tls.Client(tracked, connCfg)
		hsCtx := ctx
		var hsCancel context.CancelFunc
		if handshakeTimeout > 0 {
			hsCtx, hsCancel = context.WithTimeout(ctx, handshakeTimeout)
			defer hsCancel()
		}
		if err := tlsConn.HandshakeContext(hsCtx); err != nil {
			_ = rawConn.Close()
			return nil, err
		}
		return tlsConn, nil
	}
}

type httpClientBuilderState struct {
	mu                sync.Mutex
	authenticator     *object.Object
	connectTimeout    *object.Object
	connectTimeoutDur time.Duration
	hasConnectTimeout bool
	cookieHandler     *object.Object
	executor          *object.Object
	followRedirects   *object.Object
	localAddress      *object.Object
	priority          int32
	proxy             *object.Object
	sslContext        *object.Object
	sslParameters     *object.Object
	version           *object.Object
}

type httpClientState struct {
	mu                sync.Mutex
	authenticator     *object.Object
	connectTimeout    *object.Object
	connectTimeoutDur time.Duration
	hasConnectTimeout bool
	cookieHandler     *object.Object
	executor          *object.Object
	followRedirects   *object.Object
	localAddress      *object.Object
	priority          int32
	proxy             *object.Object
	sslContext        *object.Object
	sslParameters     *object.Object
	version           *object.Object
	dialer            *net.Dialer
	transport         *http.Transport
	client            *http.Client
	closed            bool
	terminated        bool
	terminatedCh      chan struct{}
}

var (
	httpClientRedirectMu        sync.Mutex
	httpClientRedirectInited    bool
	httpClientRedirectNames     = []string{"NEVER", "ALWAYS", "NORMAL"}
	httpClientRedirectInstances []*object.Object

	httpClientVersionMu        sync.Mutex
	httpClientVersionInited    bool
	httpClientVersionNames     = []string{"HTTP_1_1", "HTTP_2"}
	httpClientVersionInstances []*object.Object

	httpClientBuilderNoProxyMu sync.Mutex
	httpClientBuilderNoProxy   *object.Object
)

func Load_Net_Http_HttpClient() {

	// java.net.http.HttpClient
	ghelpers.MethodSignatures["java/net/http/HttpClient.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientClinit,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient.<init>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.JustReturn,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient.authenticator()Ljava/util/Optional;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientAuthenticator,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient.awaitTermination(Ljava/time/Duration;)Z"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpClientAwaitTermination,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient.close()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientClose,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient.connectTimeout()Ljava/util/Optional;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientConnectTimeout,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient.cookieHandler()Ljava/util/Optional;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientCookieHandler,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient.executor()Ljava/util/Optional;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientExecutor,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient.followRedirects()Ljava/net/http/HttpClient$Redirect;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientFollowRedirects,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient.isTerminated()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientIsTerminated,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient.newBuilder()Ljava/net/http/HttpClient$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientNewBuilder,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient.newHttpClient()Ljava/net/http/HttpClient;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientNewHttpClient,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient.newWebSocketBuilder()Ljava/net/http/WebSocket$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientNewWebSocketBuilder,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient.proxy()Ljava/util/Optional;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientProxy,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient.send(Ljava/net/http/HttpRequest;Ljava/net/http/HttpResponse$BodyHandler;)Ljava/net/http/HttpResponse;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  httpClientSend,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient.sendAsync(Ljava/net/http/HttpRequest;Ljava/net/http/HttpResponse$BodyHandler;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  httpClientSendAsync,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient.sendAsync(Ljava/net/http/HttpRequest;Ljava/net/http/HttpResponse$BodyHandler;Ljava/net/http/HttpResponse$PushPromiseHandler;)Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  httpClientSendAsync,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient.shutdown()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientShutdown,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient.shutdownNow()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientShutdownNow,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient.sslContext()Ljavax/net/ssl/SSLContext;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientSslContext,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient.sslParameters()Ljavax/net/ssl/SSLParameters;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientSslParameters,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient.version()Ljava/net/http/HttpClient$Version;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientVersion,
		}

	// java.net.http.HttpClient$Builder
	ghelpers.MethodSignatures["java/net/http/HttpClient$Builder.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientBuilderClinit,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Builder.authenticator(Ljava/net/Authenticator;)Ljava/net/http/HttpClient$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpClientBuilderAuthenticator,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Builder.build()Ljava/net/http/HttpClient;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientBuilderBuild,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Builder.connectTimeout(Ljava/time/Duration;)Ljava/net/http/HttpClient$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpClientBuilderConnectTimeout,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Builder.cookieHandler(Ljava/net/CookieHandler;)Ljava/net/http/HttpClient$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpClientBuilderCookieHandler,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Builder.executor(Ljava/util/concurrent/Executor;)Ljava/net/http/HttpClient$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpClientBuilderExecutor,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Builder.followRedirects(Ljava/net/http/HttpClient$Redirect;)Ljava/net/http/HttpClient$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpClientBuilderFollowRedirects,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Builder.localAddress(Ljava/net/InetAddress;)Ljava/net/http/HttpClient$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpClientBuilderLocalAddress,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Builder.priority(I)Ljava/net/http/HttpClient$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpClientBuilderPriority,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Builder.proxy(Ljava/net/ProxySelector;)Ljava/net/http/HttpClient$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpClientBuilderProxy,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Builder.sslContext(Ljavax/net/ssl/SSLContext;)Ljava/net/http/HttpClient$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpClientBuilderSslContext,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Builder.sslParameters(Ljavax/net/ssl/SSLParameters;)Ljava/net/http/HttpClient$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpClientBuilderSslParameters,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Builder.version(Ljava/net/http/HttpClient$Version;)Ljava/net/http/HttpClient$Builder;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpClientBuilderVersion,
		}

	// java.net.http.HttpClient$Redirect
	ghelpers.MethodSignatures["java/net/http/HttpClient$Redirect.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientRedirectClinit,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Redirect.<init>(Ljava/lang/String;I)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  httpClientEnumInit,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Redirect.$values()[Ljava/net/http/HttpClient$Redirect;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientRedirectValues,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Redirect.name()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientEnumName,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Redirect.ordinal()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientEnumOrdinal,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Redirect.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientEnumName,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Redirect.valueOf(Ljava/lang/String;)Ljava/net/http/HttpClient$Redirect;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpClientRedirectValueOf,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Redirect.values()[Ljava/net/http/HttpClient$Redirect;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientRedirectValues,
		}

	// java.net.http.HttpClient$Version
	ghelpers.MethodSignatures["java/net/http/HttpClient$Version.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientVersionClinit,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Version.<init>(Ljava/lang/String;I)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  httpClientEnumInit,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Version.$values()[Ljava/net/http/HttpClient$Version;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientVersionValues,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Version.name()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientEnumName,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Version.ordinal()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientEnumOrdinal,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Version.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientEnumName,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Version.valueOf(Ljava/lang/String;)Ljava/net/http/HttpClient$Version;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpClientVersionValueOf,
		}

	ghelpers.MethodSignatures["java/net/http/HttpClient$Version.values()[Ljava/net/http/HttpClient$Version;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpClientVersionValues,
		}
}

// ----------------------- Enum Helpers -----------------------

func ensureHttpClientRedirectInited() {
	httpClientRedirectMu.Lock()
	defer httpClientRedirectMu.Unlock()
	if httpClientRedirectInited {
		return
	}
	className := httpClientRedirectClassName
	httpClientRedirectInstances = make([]*object.Object, len(httpClientRedirectNames))
	for i, nm := range httpClientRedirectNames {
		obj := object.MakeEmptyObjectWithClassName(&className)
		obj.FieldTable["name"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(nm)}
		obj.FieldTable["ordinal"] = object.Field{Ftype: types.Int, Fvalue: int64(i)}
		httpClientRedirectInstances[i] = obj
		_ = statics.AddStatic(className+"."+nm, statics.Static{Type: "L" + className + ";", Value: obj})
	}
	httpClientRedirectInited = true
}

func ensureHttpClientVersionInited() {
	httpClientVersionMu.Lock()
	defer httpClientVersionMu.Unlock()
	if httpClientVersionInited {
		return
	}
	className := httpClientVersionClassName
	httpClientVersionInstances = make([]*object.Object, len(httpClientVersionNames))
	for i, nm := range httpClientVersionNames {
		obj := object.MakeEmptyObjectWithClassName(&className)
		obj.FieldTable["name"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(nm)}
		obj.FieldTable["ordinal"] = object.Field{Ftype: types.Int, Fvalue: int64(i)}
		httpClientVersionInstances[i] = obj
		_ = statics.AddStatic(className+"."+nm, statics.Static{Type: "L" + className + ";", Value: obj})
	}
	httpClientVersionInited = true
}

func ensureHttpClientBuilderNoProxy() *object.Object {
	httpClientBuilderNoProxyMu.Lock()
	defer httpClientBuilderNoProxyMu.Unlock()
	if httpClientBuilderNoProxy == nil {
		proxyClass := "java/net/ProxySelector"
		httpClientBuilderNoProxy = object.MakeEmptyObjectWithClassName(&proxyClass)
		_ = statics.AddStatic(httpClientBuilderClassName+".NO_PROXY", statics.Static{
			Type:  "Ljava/net/ProxySelector;",
			Value: httpClientBuilderNoProxy,
		})
	}
	return httpClientBuilderNoProxy
}

func httpClientClinit([]any) any {
	ensureHttpClientRedirectInited()
	ensureHttpClientVersionInited()
	return nil
}

func httpClientBuilderClinit([]any) any {
	ensureHttpClientBuilderNoProxy()
	return nil
}

func httpClientRedirectClinit([]any) any {
	ensureHttpClientRedirectInited()
	return nil
}

func httpClientVersionClinit([]any) any {
	ensureHttpClientVersionInited()
	return nil
}

func httpClientRedirectValues([]any) any {
	ensureHttpClientRedirectInited()
	arr := make([]*object.Object, len(httpClientRedirectInstances))
	copy(arr, httpClientRedirectInstances)
	return object.MakePrimitiveObject("[L"+httpClientRedirectClassName+";", types.RefArray, arr)
}

func httpClientVersionValues([]any) any {
	ensureHttpClientVersionInited()
	arr := make([]*object.Object, len(httpClientVersionInstances))
	copy(arr, httpClientVersionInstances)
	return object.MakePrimitiveObject("[L"+httpClientVersionClassName+";", types.RefArray, arr)
}

func httpClientRedirectValueOf(params []any) any {
	ensureHttpClientRedirectInited()
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient$Redirect.valueOf: name is null")
	}
	strObj, ok := params[0].(*object.Object)
	if !ok || !object.IsStringObject(strObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpClient$Redirect.valueOf: argument is not a String")
	}
	name := object.GoStringFromStringObject(strObj)
	for i, nm := range httpClientRedirectNames {
		if nm == name {
			return httpClientRedirectInstances[i]
		}
	}
	return ghelpers.GetGErrBlk(excNames.IllegalArgumentException,
		fmt.Sprintf("No enum constant java.net.http.HttpClient.Redirect.%s", name))
}

func httpClientVersionValueOf(params []any) any {
	ensureHttpClientVersionInited()
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient$Version.valueOf: name is null")
	}
	strObj, ok := params[0].(*object.Object)
	if !ok || !object.IsStringObject(strObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpClient$Version.valueOf: argument is not a String")
	}
	name := object.GoStringFromStringObject(strObj)
	for i, nm := range httpClientVersionNames {
		if nm == name {
			return httpClientVersionInstances[i]
		}
	}
	return ghelpers.GetGErrBlk(excNames.IllegalArgumentException,
		fmt.Sprintf("No enum constant java.net.http.HttpClient.Version.%s", name))
}

func httpClientEnumName(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Enum.name: null receiver")
	}
	obj, ok := params[0].(*object.Object)
	if !ok || obj.FieldTable == nil {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Enum.name: invalid receiver")
	}
	if fld, ok := obj.FieldTable["name"]; ok {
		if sObj, ok := fld.Fvalue.(*object.Object); ok {
			return sObj
		}
	}
	return object.StringObjectFromGoString("")
}

func httpClientEnumOrdinal(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Enum.ordinal: null receiver")
	}
	obj, ok := params[0].(*object.Object)
	if !ok || obj.FieldTable == nil {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Enum.ordinal: invalid receiver")
	}
	if fld, ok := obj.FieldTable["ordinal"]; ok {
		if ord, ok := fld.Fvalue.(int64); ok {
			return ord
		}
	}
	return int64(0)
}

func getEnumName(obj *object.Object) string {
	if obj == nil || object.IsNull(obj) || obj.FieldTable == nil {
		return ""
	}
	if fld, ok := obj.FieldTable["name"]; ok {
		if sObj, ok := fld.Fvalue.(*object.Object); ok && sObj != nil {
			return object.GoStringFromStringObject(sObj)
		}
	}
	return ""
}

// ----------------------- Internal Helpers -----------------------

func makeOptionalObject(val *object.Object) *object.Object {
	opt := object.MakeEmptyObjectWithClassName(&types.ClassNameOptional)
	if val != nil && !object.IsNull(val) {
		opt.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: val}
	}
	return opt
}

// extractJavaDuration returns (goDuration, isPositive, ok) from a java/time/Duration object.
func extractJavaDuration(durObj *object.Object) (time.Duration, bool, bool) {
	if durObj == nil || object.IsNull(durObj) || durObj.FieldTable == nil {
		return 0, false, false
	}
	secFld, okSec := durObj.FieldTable["seconds"]
	nanoFld, okNano := durObj.FieldTable["nanos"]
	if !okSec || !okNano {
		return 0, false, false
	}
	seconds, ok1 := secFld.Fvalue.(int64)
	nanos, ok2 := nanoFld.Fvalue.(int64)
	if !ok1 || !ok2 {
		return 0, false, false
	}
	isPositive := seconds > 0 || (seconds == 0 && nanos > 0)
	if !isPositive {
		return 0, false, true
	}
	const maxSec = int64(math.MaxInt64 / int64(time.Second))
	if seconds >= maxSec {
		return time.Duration(math.MaxInt64), true, true
	}
	d := time.Duration(seconds)*time.Second + time.Duration(nanos)*time.Nanosecond
	if d < 0 {
		d = time.Duration(math.MaxInt64)
	}
	return d, true, true
}

func defaultSSLContextObject() *object.Object {
	if meth, ok := ghelpers.MethodSignatures["javax/net/ssl/SSLContext.getDefault()Ljavax/net/ssl/SSLContext;"]; ok && meth.GFunction != nil {
		if res := meth.GFunction(nil); res != nil {
			if ctxObj, ok := res.(*object.Object); ok && ctxObj != nil && !object.IsNull(ctxObj) {
				return ctxObj
			}
		}
	}
	className := "javax/net/ssl/SSLContext"
	return object.MakeEmptyObjectWithClassName(&className)
}

func extractTLSConfigFromSSLContext(ctxObj *object.Object) *tls.Config {
	if ctxObj != nil && !object.IsNull(ctxObj) && ctxObj.FieldTable != nil {
		if fld, ok := ctxObj.FieldTable[sslContextStateFieldName]; ok {
			if prov, ok := fld.Fvalue.(tlsConfigProvider); ok && prov != nil {
				if cfg, ok := prov.CloneTLSConfig(); ok && cfg != nil {
					return cfg
				}
			}
		}
	}
	return &tls.Config{MinVersion: tls.VersionTLS12}
}

func getHttpClientBuilderState(obj *object.Object) (*httpClientBuilderState, bool) {
	if obj == nil || object.IsNull(obj) || obj.FieldTable == nil {
		return nil, false
	}
	if fld, ok := obj.FieldTable[httpClientBuilderStateFieldName]; ok {
		if st, ok := fld.Fvalue.(*httpClientBuilderState); ok && st != nil {
			return st, true
		}
	}
	return nil, false
}

func getHttpClientState(obj *object.Object) (*httpClientState, bool) {
	if obj == nil || object.IsNull(obj) || obj.FieldTable == nil {
		return nil, false
	}
	if fld, ok := obj.FieldTable[httpClientStateFieldName]; ok {
		if st, ok := fld.Fvalue.(*httpClientState); ok && st != nil {
			return st, true
		}
	}
	return nil, false
}

// ----------------------- HttpClient Factory Methods -----------------------

func httpClientNewBuilder([]any) any {
	ensureHttpClientRedirectInited()
	ensureHttpClientVersionInited()
	ensureHttpClientBuilderNoProxy()
	className := httpClientBuilderClassName
	obj := object.MakeEmptyObjectWithClassName(&className)
	obj.FieldTable[httpClientBuilderStateFieldName] = object.Field{
		Ftype:  types.Ref,
		Fvalue: &httpClientBuilderState{},
	}
	return obj
}

func httpClientNewHttpClient([]any) any {
	builder := httpClientNewBuilder(nil)
	return httpClientBuilderBuild([]any{builder})
}

// ----------------------- HttpClient$Builder Methods -----------------------

func httpClientBuilderAuthenticator(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient$Builder.authenticator: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient$Builder.authenticator: authenticator is null")
	}
	self := params[0].(*object.Object)
	st, ok := getHttpClientBuilderState(self)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient$Builder.authenticator: invalid builder")
	}
	authObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpClient$Builder.authenticator: invalid authenticator")
	}
	st.mu.Lock()
	st.authenticator = authObj
	st.mu.Unlock()
	return self
}

func httpClientBuilderConnectTimeout(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient$Builder.connectTimeout: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient$Builder.connectTimeout: duration is null")
	}
	self := params[0].(*object.Object)
	st, ok := getHttpClientBuilderState(self)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient$Builder.connectTimeout: invalid builder")
	}
	durObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpClient$Builder.connectTimeout: invalid duration")
	}
	goDur, isPositive, ok := extractJavaDuration(durObj)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpClient$Builder.connectTimeout: invalid Duration object")
	}
	if !isPositive {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Invalid duration: duration must be positive")
	}
	st.mu.Lock()
	st.connectTimeout = durObj
	st.connectTimeoutDur = goDur
	st.hasConnectTimeout = true
	st.mu.Unlock()
	return self
}

func httpClientBuilderCookieHandler(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient$Builder.cookieHandler: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient$Builder.cookieHandler: cookieHandler is null")
	}
	self := params[0].(*object.Object)
	st, ok := getHttpClientBuilderState(self)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient$Builder.cookieHandler: invalid builder")
	}
	chObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpClient$Builder.cookieHandler: invalid cookieHandler")
	}
	st.mu.Lock()
	st.cookieHandler = chObj
	st.mu.Unlock()
	return self
}

func httpClientBuilderExecutor(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient$Builder.executor: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient$Builder.executor: executor is null")
	}
	self := params[0].(*object.Object)
	st, ok := getHttpClientBuilderState(self)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient$Builder.executor: invalid builder")
	}
	execObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpClient$Builder.executor: invalid executor")
	}
	st.mu.Lock()
	st.executor = execObj
	st.mu.Unlock()
	return self
}

func httpClientBuilderFollowRedirects(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient$Builder.followRedirects: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient$Builder.followRedirects: policy is null")
	}
	self := params[0].(*object.Object)
	st, ok := getHttpClientBuilderState(self)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient$Builder.followRedirects: invalid builder")
	}
	redirObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpClient$Builder.followRedirects: invalid policy")
	}
	st.mu.Lock()
	st.followRedirects = redirObj
	st.mu.Unlock()
	return self
}

func httpClientBuilderLocalAddress(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient$Builder.localAddress: null receiver")
	}
	self := params[0].(*object.Object)
	st, ok := getHttpClientBuilderState(self)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient$Builder.localAddress: invalid builder")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		st.mu.Lock()
		st.localAddress = nil
		st.mu.Unlock()
		return self
	}
	addrObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpClient$Builder.localAddress: invalid InetAddress")
	}
	st.mu.Lock()
	st.localAddress = addrObj
	st.mu.Unlock()
	return self
}

func httpClientBuilderPriority(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient$Builder.priority: null receiver")
	}
	self := params[0].(*object.Object)
	st, ok := getHttpClientBuilderState(self)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient$Builder.priority: invalid builder")
	}
	prio, ok := params[1].(int64)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpClient$Builder.priority: invalid priority")
	}
	p32 := int32(prio)
	if p32 < 1 || p32 > 256 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException,
			fmt.Sprintf("priority must be between 1 and 256 inclusive: %d", p32))
	}
	st.mu.Lock()
	st.priority = p32
	st.mu.Unlock()
	return self
}

func httpClientBuilderProxy(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient$Builder.proxy: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient$Builder.proxy: proxySelector is null")
	}
	self := params[0].(*object.Object)
	st, ok := getHttpClientBuilderState(self)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient$Builder.proxy: invalid builder")
	}
	proxyObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpClient$Builder.proxy: invalid proxySelector")
	}
	st.mu.Lock()
	st.proxy = proxyObj
	st.mu.Unlock()
	return self
}

func httpClientBuilderSslContext(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient$Builder.sslContext: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient$Builder.sslContext: sslContext is null")
	}
	self := params[0].(*object.Object)
	st, ok := getHttpClientBuilderState(self)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient$Builder.sslContext: invalid builder")
	}
	ctxObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpClient$Builder.sslContext: invalid sslContext")
	}
	st.mu.Lock()
	st.sslContext = ctxObj
	st.mu.Unlock()
	return self
}

func httpClientBuilderSslParameters(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient$Builder.sslParameters: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient$Builder.sslParameters: sslParameters is null")
	}
	self := params[0].(*object.Object)
	st, ok := getHttpClientBuilderState(self)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient$Builder.sslParameters: invalid builder")
	}
	spObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpClient$Builder.sslParameters: invalid sslParameters")
	}
	st.mu.Lock()
	st.sslParameters = spObj
	st.mu.Unlock()
	return self
}

func httpClientBuilderVersion(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient$Builder.version: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient$Builder.version: version is null")
	}
	self := params[0].(*object.Object)
	st, ok := getHttpClientBuilderState(self)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient$Builder.version: invalid builder")
	}
	verObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpClient$Builder.version: invalid version")
	}
	st.mu.Lock()
	st.version = verObj
	st.mu.Unlock()
	return self
}

func httpClientBuilderBuild(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient$Builder.build: null receiver")
	}
	builderObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpClient$Builder.build: invalid builder")
	}
	bst, ok := getHttpClientBuilderState(builderObj)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient$Builder.build: invalid builder state")
	}

	ensureHttpClientRedirectInited()
	ensureHttpClientVersionInited()
	noProxy := ensureHttpClientBuilderNoProxy()

	bst.mu.Lock()
	st := &httpClientState{
		authenticator:     bst.authenticator,
		connectTimeout:    bst.connectTimeout,
		connectTimeoutDur: bst.connectTimeoutDur,
		hasConnectTimeout: bst.hasConnectTimeout,
		cookieHandler:     bst.cookieHandler,
		executor:          bst.executor,
		followRedirects:   bst.followRedirects,
		localAddress:      bst.localAddress,
		priority:          bst.priority,
		proxy:             bst.proxy,
		sslContext:        bst.sslContext,
		sslParameters:     bst.sslParameters,
		version:           bst.version,
		terminatedCh:      make(chan struct{}),
	}
	bst.mu.Unlock()

	if st.followRedirects == nil {
		st.followRedirects = httpClientRedirectInstances[0] // NEVER
	}
	if st.version == nil {
		st.version = httpClientVersionInstances[1] // HTTP_2
	}
	if st.sslContext == nil {
		st.sslContext = defaultSSLContextObject()
	}

	dialTimeout := 30 * time.Second
	if st.hasConnectTimeout {
		dialTimeout = st.connectTimeoutDur
	}
	dialer := &net.Dialer{
		Timeout:   dialTimeout,
		KeepAlive: 30 * time.Second,
	}
	if st.localAddress != nil {
		if _, ip, ok := extractInetAddress(st.localAddress); ok && len(ip) > 0 {
			dialer.LocalAddr = &net.TCPAddr{IP: ip}
		}
	}

	tlsCfg := extractTLSConfigFromSSLContext(st.sslContext)
	allowHTTP2 := getEnumName(st.version) != "HTTP_1_1"
	tr := &http.Transport{
		DialContext:           dialer.DialContext,
		DialTLSContext:        makeDialTLSContext(dialer, tlsCfg, dialTimeout, allowHTTP2),
		TLSClientConfig:       tlsCfg,
		ForceAttemptHTTP2:     allowHTTP2,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   dialTimeout,
		ExpectContinueTimeout: 1 * time.Second,
	}
	if getEnumName(st.version) == "HTTP_1_1" {
		tr.TLSNextProto = make(map[string]func(authority string, c *tls.Conn) http.RoundTripper)
	}
	if st.proxy != noProxy {
		tr.Proxy = http.ProxyFromEnvironment
	}

	redirectPolicy := getEnumName(st.followRedirects)
	httpClient := &http.Client{
		Transport: tr,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			switch redirectPolicy {
			case "NEVER":
				return http.ErrUseLastResponse
			case "NORMAL":
				if len(via) > 0 && via[len(via)-1].URL.Scheme == "https" && req.URL.Scheme == "http" {
					return http.ErrUseLastResponse
				}
				if len(via) >= 10 {
					return fmt.Errorf("stopped after 10 redirects")
				}
				return nil
			default: // ALWAYS
				if len(via) >= 10 {
					return fmt.Errorf("stopped after 10 redirects")
				}
				return nil
			}
		},
	}

	st.dialer = dialer
	st.transport = tr
	st.client = httpClient

	className := httpClientClassName
	clientObj := object.MakeEmptyObjectWithClassName(&className)
	clientObj.FieldTable[httpClientStateFieldName] = object.Field{
		Ftype:  types.Ref,
		Fvalue: st,
	}
	return clientObj
}

// ----------------------- HttpClient Instance Methods -----------------------

func httpClientAuthenticator(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient.authenticator: null receiver")
	}
	st, ok := getHttpClientState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient.authenticator: invalid client")
	}
	return makeOptionalObject(st.authenticator)
}

func httpClientConnectTimeout(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient.connectTimeout: null receiver")
	}
	st, ok := getHttpClientState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient.connectTimeout: invalid client")
	}
	return makeOptionalObject(st.connectTimeout)
}

func httpClientCookieHandler(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient.cookieHandler: null receiver")
	}
	st, ok := getHttpClientState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient.cookieHandler: invalid client")
	}
	return makeOptionalObject(st.cookieHandler)
}

func httpClientExecutor(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient.executor: null receiver")
	}
	st, ok := getHttpClientState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient.executor: invalid client")
	}
	return makeOptionalObject(st.executor)
}

func httpClientFollowRedirects(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient.followRedirects: null receiver")
	}
	st, ok := getHttpClientState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient.followRedirects: invalid client")
	}
	if st.followRedirects == nil {
		ensureHttpClientRedirectInited()
		return httpClientRedirectInstances[0]
	}
	return st.followRedirects
}

func httpClientProxy(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient.proxy: null receiver")
	}
	st, ok := getHttpClientState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient.proxy: invalid client")
	}
	return makeOptionalObject(st.proxy)
}

func httpClientSslContext(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient.sslContext: null receiver")
	}
	st, ok := getHttpClientState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient.sslContext: invalid client")
	}
	if st.sslContext == nil {
		return defaultSSLContextObject()
	}
	return st.sslContext
}

func httpClientSslParameters(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient.sslParameters: null receiver")
	}
	st, ok := getHttpClientState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient.sslParameters: invalid client")
	}
	if st.sslParameters != nil {
		return st.sslParameters
	}
	className := "javax/net/ssl/SSLParameters"
	return object.MakeEmptyObjectWithClassName(&className)
}

func httpClientVersion(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient.version: null receiver")
	}
	st, ok := getHttpClientState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient.version: invalid client")
	}
	if st.version == nil {
		ensureHttpClientVersionInited()
		return httpClientVersionInstances[1]
	}
	return st.version
}

func terminateHttpClient(st *httpClientState) {
	st.mu.Lock()
	tr := st.transport
	alreadyTerminated := st.terminated
	st.closed = true
	st.terminated = true
	if !alreadyTerminated && st.terminatedCh != nil {
		close(st.terminatedCh)
	}
	st.mu.Unlock()
	if tr != nil {
		tr.CloseIdleConnections()
	}
}

func httpClientShutdown(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient.shutdown: null receiver")
	}
	st, ok := getHttpClientState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient.shutdown: invalid client")
	}
	terminateHttpClient(st)
	return nil
}

func httpClientShutdownNow(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient.shutdownNow: null receiver")
	}
	st, ok := getHttpClientState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient.shutdownNow: invalid client")
	}
	terminateHttpClient(st)
	return nil
}

func httpClientClose(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient.close: null receiver")
	}
	st, ok := getHttpClientState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient.close: invalid client")
	}
	terminateHttpClient(st)
	return nil
}

func httpClientIsTerminated(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient.isTerminated: null receiver")
	}
	st, ok := getHttpClientState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient.isTerminated: invalid client")
	}
	st.mu.Lock()
	term := st.terminated
	st.mu.Unlock()
	if term {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func httpClientAwaitTermination(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient.awaitTermination: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient.awaitTermination: duration is null")
	}
	st, ok := getHttpClientState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient.awaitTermination: invalid client")
	}
	durObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpClient.awaitTermination: invalid duration")
	}
	goDur, isPositive, ok := extractJavaDuration(durObj)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpClient.awaitTermination: invalid Duration object")
	}
	st.mu.Lock()
	if st.terminated {
		st.mu.Unlock()
		return types.JavaBoolTrue
	}
	ch := st.terminatedCh
	st.mu.Unlock()

	if !isPositive || ch == nil {
		return types.JavaBoolFalse
	}

	timer := time.NewTimer(goDur)
	defer timer.Stop()
	select {
	case <-ch:
		return types.JavaBoolTrue
	case <-timer.C:
		return types.JavaBoolFalse
	}
}

func httpClientEnumInit(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Enum.<init>: null receiver")
	}
	obj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Enum.<init>: invalid receiver")
	}
	if obj.FieldTable == nil {
		obj.FieldTable = make(map[string]object.Field)
	}
	if nameObj, ok := params[1].(*object.Object); ok && nameObj != nil {
		obj.FieldTable["name"] = object.Field{Ftype: types.StringClassRef, Fvalue: nameObj}
	}
	if ord, ok := params[2].(int64); ok {
		obj.FieldTable["ordinal"] = object.Field{Ftype: types.Int, Fvalue: ord}
	}
	return nil
}

func httpClientNewWebSocketBuilder(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HttpClient.newWebSocketBuilder: null receiver")
	}
	clientObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HttpClient.newWebSocketBuilder: invalid receiver")
	}
	if _, ok := getHttpClientState(clientObj); !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient.newWebSocketBuilder: client not initialized")
	}
	cls := "java/net/http/WebSocket$Builder"
	wsBuilder := object.MakeEmptyObjectWithClassName(&cls)
	wsBuilder.FieldTable["httpClient"] = object.Field{Ftype: types.Ref, Fvalue: clientObj}
	return wsBuilder
}

type httpAsyncFutureState struct {
	mu        sync.Mutex
	done      chan struct{}
	result    any
	errBlk    *ghelpers.GErrBlk
	cancelled bool
}

func executeHttpSend(
	st *httpClientState,
	reqObj *object.Object,
	reqSt *httpRequestState,
	handlerObj *object.Object,
) (*object.Object, *ghelpers.GErrBlk) {
	st.mu.Lock()
	closed := st.closed || st.terminated
	goClient := st.client
	baseTransport := st.transport
	baseDialer := st.dialer
	st.mu.Unlock()

	if closed {
		return nil, ghelpers.GetGErrBlk(excNames.IOException, "HttpClient.send: client is closed")
	}
	if goClient == nil {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalStateException, "HttpClient.send: client not initialized")
	}

	bodyBytes, err := getBodyPublisherBytes(reqSt.bodyPublisher)
	if err != nil {
		return nil, ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("HttpClient.send: failed reading request body: %v", err))
	}

	ctx := context.Background()
	var cancel context.CancelFunc
	if reqSt.hasTimeout && reqSt.timeoutDur > 0 {
		ctx, cancel = context.WithTimeout(ctx, reqSt.timeoutDur)
		defer cancel()
	}
	var finalLocalCertsMu sync.Mutex
	var finalLocalCerts []*x509.Certificate
	ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
		GotConn: func(info httptrace.GotConnInfo) {
			var certs []*x509.Certificate
			if tc, ok := info.Conn.(*tls.Conn); ok {
				if tracked, ok := tc.NetConn().(*trackedNetConn); ok {
					certs = tracked.getLocalCerts()
				}
			}
			finalLocalCertsMu.Lock()
			finalLocalCerts = certs
			finalLocalCertsMu.Unlock()
		},
	})

	var bodyReader io.Reader
	if len(bodyBytes) > 0 {
		bodyReader = bytes.NewReader(bodyBytes)
	}

	httpReq, err := http.NewRequestWithContext(ctx, reqSt.method, reqSt.uriString, bodyReader)
	if err != nil {
		return nil, ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("HttpClient.send: failed to create request: %v", err))
	}
	if reqSt.bodyPublisher != nil && !object.IsNull(reqSt.bodyPublisher) {
		httpReq.ContentLength = int64(len(bodyBytes))
	}

	hasExpect := false
	for _, h := range reqSt.headers {
		for _, v := range h.values {
			httpReq.Header.Add(h.name, v)
		}
		if h.name == "Expect" || h.name == "expect" {
			hasExpect = true
		}
	}
	if reqSt.expectContinue && !hasExpect {
		httpReq.Header.Set("Expect", "100-continue")
	}

	execClient := goClient
	if reqSt.version != nil && getEnumName(reqSt.version) == "HTTP_1_1" && baseTransport != nil && baseTransport.ForceAttemptHTTP2 {
		trClone := baseTransport.Clone()
		trClone.ForceAttemptHTTP2 = false
		trClone.TLSNextProto = make(map[string]func(authority string, c *tls.Conn) http.RoundTripper)
		if baseDialer != nil {
			trClone.DialTLSContext = makeDialTLSContext(baseDialer, trClone.TLSClientConfig, trClone.TLSHandshakeTimeout, false)
		}
		execClient = &http.Client{
			Transport:     trClone,
			CheckRedirect: goClient.CheckRedirect,
		}
	}

	resp, err := execClient.Do(httpReq)
	if err != nil {
		return nil, ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("HttpClient.send: %v", err))
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("HttpClient.send: failed reading response body: %v", err))
	}

	bodyVal, errBlk := applyHttpBodyHandler(handlerObj, respBytes)
	if errBlk != nil {
		return nil, errBlk
	}

	ensureHttpClientVersionInited()
	respVersion := httpClientVersionInstances[0] // HTTP_1_1
	if resp.ProtoMajor >= 2 {
		respVersion = httpClientVersionInstances[1] // HTTP_2
	}

	respURI := reqSt.uri
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL := resp.Request.URL.String()
		if finalURL != "" && finalURL != reqSt.uriString {
			if parsed, pErr := parseURI(finalURL); pErr == nil && parsed != nil {
				respURI = makeURIObject(parsed)
			}
		}
	}

	var sslSessionObj *object.Object
	if resp.TLS != nil && SSLSessionFromTLSStateFunc != nil {
		peerHost := resp.TLS.ServerName
		peerPort := -1
		if resp.Request != nil && resp.Request.URL != nil {
			if h := resp.Request.URL.Hostname(); h != "" {
				peerHost = h
			}
			if pStr := resp.Request.URL.Port(); pStr != "" {
				if p, pErr := strconv.Atoi(pStr); pErr == nil {
					peerPort = p
				}
			} else if resp.Request.URL.Scheme == "https" {
				peerPort = 443
			}
		}
		finalLocalCertsMu.Lock()
		localCerts := finalLocalCerts
		finalLocalCertsMu.Unlock()
		sslSessionObj = SSLSessionFromTLSStateFunc(resp.TLS, peerHost, peerPort, localCerts)
	}

	respObj := makeHttpResponseObject(&httpResponseState{
		statusCode: int32(resp.StatusCode),
		request:    reqObj,
		headers:    makeHttpHeadersObject(headerEntriesFromHTTPHeader(resp.Header)),
		body:       bodyVal,
		sslSession: sslSessionObj,
		uri:        respURI,
		version:    respVersion,
	})
	return respObj, nil
}

func validateSendArgs(params []any, caller string) (*httpClientState, *object.Object, *httpRequestState, *object.Object, *ghelpers.GErrBlk) {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return nil, nil, nil, nil, ghelpers.GetGErrBlk(excNames.NullPointerException, caller+": null client")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return nil, nil, nil, nil, ghelpers.GetGErrBlk(excNames.NullPointerException, caller+": request is null")
	}
	if params[2] == nil || object.IsNull(params[2]) {
		return nil, nil, nil, nil, ghelpers.GetGErrBlk(excNames.NullPointerException, caller+": responseBodyHandler is null")
	}
	clientObj, ok := params[0].(*object.Object)
	if !ok {
		return nil, nil, nil, nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, caller+": invalid client")
	}
	clientSt, ok := getHttpClientState(clientObj)
	if !ok {
		return nil, nil, nil, nil, ghelpers.GetGErrBlk(excNames.IllegalStateException, caller+": client not initialized")
	}
	reqObj, ok := params[1].(*object.Object)
	if !ok {
		return nil, nil, nil, nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, caller+": invalid request")
	}
	reqSt, ok := getHttpRequestState(reqObj)
	if !ok {
		return nil, nil, nil, nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, caller+": request not initialized")
	}
	handlerObj, ok := params[2].(*object.Object)
	if !ok {
		return nil, nil, nil, nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, caller+": invalid responseBodyHandler")
	}
	return clientSt, reqObj, reqSt, handlerObj, nil
}

func httpClientSend(params []any) any {
	clientSt, reqObj, reqSt, handlerObj, errBlk := validateSendArgs(params, "HttpClient.send")
	if errBlk != nil {
		return errBlk
	}
	respObj, errBlk := executeHttpSend(clientSt, reqObj, reqSt, handlerObj)
	if errBlk != nil {
		return errBlk
	}
	return respObj
}

func httpClientSendAsync(params []any) any {
	clientSt, reqObj, reqSt, handlerObj, errBlk := validateSendArgs(params, "HttpClient.sendAsync")
	if errBlk != nil {
		return errBlk
	}
	futureSt := &httpAsyncFutureState{
		done: make(chan struct{}),
	}
	cls := "java/util/concurrent/CompletableFuture"
	futureObj := object.MakeEmptyObjectWithClassName(&cls)
	futureObj.FieldTable["futureState"] = object.Field{
		Ftype:  types.Ref,
		Fvalue: futureSt,
	}

	go func() {
		respObj, sendErr := executeHttpSend(clientSt, reqObj, reqSt, handlerObj)
		futureSt.mu.Lock()
		futureSt.result = respObj
		futureSt.errBlk = sendErr
		close(futureSt.done)
		futureSt.mu.Unlock()
	}()

	return futureObj
}
