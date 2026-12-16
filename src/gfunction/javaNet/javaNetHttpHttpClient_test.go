/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaNet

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
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/statics"
	"jacobin/src/types"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"
)

func makeTestDuration(seconds int64, nanos int64) *object.Object {
	className := "java/time/Duration"
	obj := object.MakeEmptyObjectWithClassName(&className)
	obj.FieldTable["seconds"] = object.Field{Ftype: types.Long, Fvalue: seconds}
	obj.FieldTable["nanos"] = object.Field{Ftype: types.Int, Fvalue: nanos}
	return obj
}

type fakeTLSProvider struct {
	cfg *tls.Config
}

func (f *fakeTLSProvider) CloneTLSConfig() (*tls.Config, bool) {
	if f.cfg == nil {
		return nil, false
	}
	return f.cfg.Clone(), true
}

func TestLoad_Net_Http_HttpClient_RegistersSignatures(t *testing.T) {
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()

	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)
	Load_Net_Http_HttpClient()

	expectedMethods := []string{
		// java.net.http.HttpClient
		"java/net/http/HttpClient.<clinit>()V",
		"java/net/http/HttpClient.<init>()V",
		"java/net/http/HttpClient.authenticator()Ljava/util/Optional;",
		"java/net/http/HttpClient.awaitTermination(Ljava/time/Duration;)Z",
		"java/net/http/HttpClient.close()V",
		"java/net/http/HttpClient.connectTimeout()Ljava/util/Optional;",
		"java/net/http/HttpClient.cookieHandler()Ljava/util/Optional;",
		"java/net/http/HttpClient.executor()Ljava/util/Optional;",
		"java/net/http/HttpClient.followRedirects()Ljava/net/http/HttpClient$Redirect;",
		"java/net/http/HttpClient.isTerminated()Z",
		"java/net/http/HttpClient.newBuilder()Ljava/net/http/HttpClient$Builder;",
		"java/net/http/HttpClient.newHttpClient()Ljava/net/http/HttpClient;",
		"java/net/http/HttpClient.newWebSocketBuilder()Ljava/net/http/WebSocket$Builder;",
		"java/net/http/HttpClient.proxy()Ljava/util/Optional;",
		"java/net/http/HttpClient.send(Ljava/net/http/HttpRequest;Ljava/net/http/HttpResponse$BodyHandler;)Ljava/net/http/HttpResponse;",
		"java/net/http/HttpClient.sendAsync(Ljava/net/http/HttpRequest;Ljava/net/http/HttpResponse$BodyHandler;)Ljava/util/concurrent/CompletableFuture;",
		"java/net/http/HttpClient.sendAsync(Ljava/net/http/HttpRequest;Ljava/net/http/HttpResponse$BodyHandler;Ljava/net/http/HttpResponse$PushPromiseHandler;)Ljava/util/concurrent/CompletableFuture;",
		"java/net/http/HttpClient.shutdown()V",
		"java/net/http/HttpClient.shutdownNow()V",
		"java/net/http/HttpClient.sslContext()Ljavax/net/ssl/SSLContext;",
		"java/net/http/HttpClient.sslParameters()Ljavax/net/ssl/SSLParameters;",
		"java/net/http/HttpClient.version()Ljava/net/http/HttpClient$Version;",

		// java.net.http.HttpClient$Builder
		"java/net/http/HttpClient$Builder.<clinit>()V",
		"java/net/http/HttpClient$Builder.authenticator(Ljava/net/Authenticator;)Ljava/net/http/HttpClient$Builder;",
		"java/net/http/HttpClient$Builder.build()Ljava/net/http/HttpClient;",
		"java/net/http/HttpClient$Builder.connectTimeout(Ljava/time/Duration;)Ljava/net/http/HttpClient$Builder;",
		"java/net/http/HttpClient$Builder.cookieHandler(Ljava/net/CookieHandler;)Ljava/net/http/HttpClient$Builder;",
		"java/net/http/HttpClient$Builder.executor(Ljava/util/concurrent/Executor;)Ljava/net/http/HttpClient$Builder;",
		"java/net/http/HttpClient$Builder.followRedirects(Ljava/net/http/HttpClient$Redirect;)Ljava/net/http/HttpClient$Builder;",
		"java/net/http/HttpClient$Builder.localAddress(Ljava/net/InetAddress;)Ljava/net/http/HttpClient$Builder;",
		"java/net/http/HttpClient$Builder.priority(I)Ljava/net/http/HttpClient$Builder;",
		"java/net/http/HttpClient$Builder.proxy(Ljava/net/ProxySelector;)Ljava/net/http/HttpClient$Builder;",
		"java/net/http/HttpClient$Builder.sslContext(Ljavax/net/ssl/SSLContext;)Ljava/net/http/HttpClient$Builder;",
		"java/net/http/HttpClient$Builder.sslParameters(Ljavax/net/ssl/SSLParameters;)Ljava/net/http/HttpClient$Builder;",
		"java/net/http/HttpClient$Builder.version(Ljava/net/http/HttpClient$Version;)Ljava/net/http/HttpClient$Builder;",

		// java.net.http.HttpClient$Redirect
		"java/net/http/HttpClient$Redirect.<clinit>()V",
		"java/net/http/HttpClient$Redirect.<init>(Ljava/lang/String;I)V",
		"java/net/http/HttpClient$Redirect.$values()[Ljava/net/http/HttpClient$Redirect;",
		"java/net/http/HttpClient$Redirect.name()Ljava/lang/String;",
		"java/net/http/HttpClient$Redirect.ordinal()I",
		"java/net/http/HttpClient$Redirect.toString()Ljava/lang/String;",
		"java/net/http/HttpClient$Redirect.valueOf(Ljava/lang/String;)Ljava/net/http/HttpClient$Redirect;",
		"java/net/http/HttpClient$Redirect.values()[Ljava/net/http/HttpClient$Redirect;",

		// java.net.http.HttpClient$Version
		"java/net/http/HttpClient$Version.<clinit>()V",
		"java/net/http/HttpClient$Version.<init>(Ljava/lang/String;I)V",
		"java/net/http/HttpClient$Version.$values()[Ljava/net/http/HttpClient$Version;",
		"java/net/http/HttpClient$Version.name()Ljava/lang/String;",
		"java/net/http/HttpClient$Version.ordinal()I",
		"java/net/http/HttpClient$Version.toString()Ljava/lang/String;",
		"java/net/http/HttpClient$Version.valueOf(Ljava/lang/String;)Ljava/net/http/HttpClient$Version;",
		"java/net/http/HttpClient$Version.values()[Ljava/net/http/HttpClient$Version;",
	}

	trapPtr := reflect.ValueOf(ghelpers.TrapFunction).Pointer()
	for _, sig := range expectedMethods {
		meth, ok := ghelpers.MethodSignatures[sig]
		if !ok {
			t.Errorf("missing signature: %s", sig)
			continue
		}
		if meth.GFunction == nil {
			t.Errorf("nil GFunction for signature: %s", sig)
			continue
		}
		if reflect.ValueOf(meth.GFunction).Pointer() == trapPtr {
			t.Errorf("signature %s is still trapped", sig)
		}
	}

	if len(ghelpers.MethodSignatures) != len(expectedMethods) {
		t.Errorf("expected %d signatures, got %d", len(expectedMethods), len(ghelpers.MethodSignatures))
	}
}

func TestHttpClientEnums(t *testing.T) {
	globals.InitGlobals("test")
	httpClientRedirectClinit(nil)
	httpClientVersionClinit(nil)

	// Redirect values & statics
	redirArrObj := httpClientRedirectValues(nil).(*object.Object)
	redirs := redirArrObj.FieldTable["value"].Fvalue.([]*object.Object)
	if len(redirs) != 3 {
		t.Fatalf("expected 3 Redirect values, got %d", len(redirs))
	}
	wantRedir := []string{"NEVER", "ALWAYS", "NORMAL"}
	for i, name := range wantRedir {
		if got := object.GoStringFromStringObject(httpClientEnumName([]any{redirs[i]}).(*object.Object)); got != name {
			t.Errorf("Redirect[%d].name() = %q, want %q", i, got, name)
		}
		if ord := httpClientEnumOrdinal([]any{redirs[i]}).(int64); ord != int64(i) {
			t.Errorf("Redirect[%d].ordinal() = %d, want %d", i, ord, i)
		}
		valOf := httpClientRedirectValueOf([]any{object.StringObjectFromGoString(name)})
		if valOf != redirs[i] {
			t.Errorf("Redirect.valueOf(%q) did not return singleton", name)
		}
		if st := statics.GetStaticValue(httpClientRedirectClassName, name); st != redirs[i] {
			t.Errorf("static Redirect.%s mismatch", name)
		}
	}

	// Redirect invalid valueOf
	if errBlk, ok := httpClientRedirectValueOf([]any{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NPE for Redirect.valueOf(null), got %#v", errBlk)
	}
	if errBlk, ok := httpClientRedirectValueOf([]any{object.StringObjectFromGoString("BOGUS")}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("expected IAE for Redirect.valueOf(BOGUS), got %#v", errBlk)
	}

	// Version values & statics
	verArrObj := httpClientVersionValues(nil).(*object.Object)
	vers := verArrObj.FieldTable["value"].Fvalue.([]*object.Object)
	if len(vers) != 2 {
		t.Fatalf("expected 2 Version values, got %d", len(vers))
	}
	wantVer := []string{"HTTP_1_1", "HTTP_2"}
	for i, name := range wantVer {
		if got := object.GoStringFromStringObject(httpClientEnumName([]any{vers[i]}).(*object.Object)); got != name {
			t.Errorf("Version[%d].name() = %q, want %q", i, got, name)
		}
		if ord := httpClientEnumOrdinal([]any{vers[i]}).(int64); ord != int64(i) {
			t.Errorf("Version[%d].ordinal() = %d, want %d", i, ord, i)
		}
		valOf := httpClientVersionValueOf([]any{object.StringObjectFromGoString(name)})
		if valOf != vers[i] {
			t.Errorf("Version.valueOf(%q) did not return singleton", name)
		}
	}
	if errBlk, ok := httpClientVersionValueOf([]any{object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NPE for Version.valueOf(null), got %#v", errBlk)
	}
	if errBlk, ok := httpClientVersionValueOf([]any{object.StringObjectFromGoString("HTTP_3")}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
		t.Errorf("expected IAE for Version.valueOf(HTTP_3), got %#v", errBlk)
	}
}

func TestHttpClientNewHttpClientDefaults(t *testing.T) {
	globals.InitGlobals("test")
	clientObj, ok := httpClientNewHttpClient(nil).(*object.Object)
	if !ok || clientObj == nil {
		t.Fatalf("expected *object.Object from newHttpClient(), got %T", clientObj)
	}
	if ver := getEnumName(httpClientVersion([]any{clientObj}).(*object.Object)); ver != "HTTP_2" {
		t.Errorf("default version = %q, want HTTP_2", ver)
	}
	if redir := getEnumName(httpClientFollowRedirects([]any{clientObj}).(*object.Object)); redir != "NEVER" {
		t.Errorf("default followRedirects = %q, want NEVER", redir)
	}
	for name, fn := range map[string]func([]any) any{
		"connectTimeout": httpClientConnectTimeout,
		"authenticator":  httpClientAuthenticator,
		"cookieHandler":  httpClientCookieHandler,
		"executor":       httpClientExecutor,
		"proxy":          httpClientProxy,
	} {
		opt := fn([]any{clientObj}).(*object.Object)
		if opt.FieldTable["value"].Fvalue != nil {
			t.Errorf("expected empty Optional for default %s", name)
		}
	}
	if ctx := httpClientSslContext([]any{clientObj}).(*object.Object); ctx == nil || object.IsNull(ctx) {
		t.Errorf("expected non-null default sslContext()")
	}
	if sp := httpClientSslParameters([]any{clientObj}).(*object.Object); sp == nil || object.IsNull(sp) {
		t.Errorf("expected non-null default sslParameters()")
	}
}

func TestHttpClientBuilderFluentAndSnapshot(t *testing.T) {
	globals.InitGlobals("test")
	builderObj := httpClientNewBuilder(nil).(*object.Object)

	// Configure SSLContext with custom tls.Config
	sslCtxClass := "javax/net/ssl/SSLContext"
	sslCtxObj := object.MakeEmptyObjectWithClassName(&sslCtxClass)
	sslCtxObj.FieldTable[sslContextStateFieldName] = object.Field{
		Ftype:  types.Ref,
		Fvalue: &fakeTLSProvider{cfg: &tls.Config{ServerName: "echo.local", MinVersion: tls.VersionTLS13}},
	}

	durObj := makeTestDuration(5, 0)
	authClass := "java/net/Authenticator"
	authObj := object.MakeEmptyObjectWithClassName(&authClass)
	chClass := "java/net/CookieHandler"
	chObj := object.MakeEmptyObjectWithClassName(&chClass)
	execClass := "java/util/concurrent/Executor"
	execObj := object.MakeEmptyObjectWithClassName(&execClass)
	spClass := "javax/net/ssl/SSLParameters"
	spObj := object.MakeEmptyObjectWithClassName(&spClass)
	noProxy := ensureHttpClientBuilderNoProxy()
	localAddr := makeInetAddressObject("127.0.0.1", net.ParseIP("127.0.0.1"))
	verHTTP11 := httpClientVersionValueOf([]any{object.StringObjectFromGoString("HTTP_1_1")}).(*object.Object)
	redirNormal := httpClientRedirectValueOf([]any{object.StringObjectFromGoString("NORMAL")}).(*object.Object)

	if res := httpClientBuilderSslContext([]any{builderObj, sslCtxObj}); res != builderObj {
		t.Fatalf("sslContext did not return builder: %#v", res)
	}
	if res := httpClientBuilderConnectTimeout([]any{builderObj, durObj}); res != builderObj {
		t.Fatalf("connectTimeout did not return builder: %#v", res)
	}
	if res := httpClientBuilderAuthenticator([]any{builderObj, authObj}); res != builderObj {
		t.Fatalf("authenticator did not return builder: %#v", res)
	}
	if res := httpClientBuilderCookieHandler([]any{builderObj, chObj}); res != builderObj {
		t.Fatalf("cookieHandler did not return builder: %#v", res)
	}
	if res := httpClientBuilderExecutor([]any{builderObj, execObj}); res != builderObj {
		t.Fatalf("executor did not return builder: %#v", res)
	}
	if res := httpClientBuilderFollowRedirects([]any{builderObj, redirNormal}); res != builderObj {
		t.Fatalf("followRedirects did not return builder: %#v", res)
	}
	if res := httpClientBuilderLocalAddress([]any{builderObj, localAddr}); res != builderObj {
		t.Fatalf("localAddress did not return builder: %#v", res)
	}
	if res := httpClientBuilderPriority([]any{builderObj, int64(128)}); res != builderObj {
		t.Fatalf("priority did not return builder: %#v", res)
	}
	if res := httpClientBuilderProxy([]any{builderObj, noProxy}); res != builderObj {
		t.Fatalf("proxy did not return builder: %#v", res)
	}
	if res := httpClientBuilderSslParameters([]any{builderObj, spObj}); res != builderObj {
		t.Fatalf("sslParameters did not return builder: %#v", res)
	}
	if res := httpClientBuilderVersion([]any{builderObj, verHTTP11}); res != builderObj {
		t.Fatalf("version did not return builder: %#v", res)
	}

	clientObj := httpClientBuilderBuild([]any{builderObj}).(*object.Object)

	// Mutate builder after build() to ensure snapshot isolation
	verHTTP2 := httpClientVersionValueOf([]any{object.StringObjectFromGoString("HTTP_2")}).(*object.Object)
	httpClientBuilderVersion([]any{builderObj, verHTTP2})
	httpClientBuilderLocalAddress([]any{builderObj, object.Null})

	if httpClientSslContext([]any{clientObj}) != sslCtxObj {
		t.Errorf("sslContext() did not return configured SSLContext")
	}
	if httpClientConnectTimeout([]any{clientObj}).(*object.Object).FieldTable["value"].Fvalue != durObj {
		t.Errorf("connectTimeout() did not return configured Duration")
	}
	if httpClientAuthenticator([]any{clientObj}).(*object.Object).FieldTable["value"].Fvalue != authObj {
		t.Errorf("authenticator() did not return configured Authenticator")
	}
	if httpClientCookieHandler([]any{clientObj}).(*object.Object).FieldTable["value"].Fvalue != chObj {
		t.Errorf("cookieHandler() did not return configured CookieHandler")
	}
	if httpClientExecutor([]any{clientObj}).(*object.Object).FieldTable["value"].Fvalue != execObj {
		t.Errorf("executor() did not return configured Executor")
	}
	if httpClientProxy([]any{clientObj}).(*object.Object).FieldTable["value"].Fvalue != noProxy {
		t.Errorf("proxy() did not return configured ProxySelector")
	}
	if httpClientSslParameters([]any{clientObj}) != spObj {
		t.Errorf("sslParameters() did not return configured SSLParameters")
	}
	if httpClientVersion([]any{clientObj}) != verHTTP11 {
		t.Errorf("version() was affected by builder mutation after build()")
	}
	if httpClientFollowRedirects([]any{clientObj}) != redirNormal {
		t.Errorf("followRedirects() did not return NORMAL")
	}

	// Verify underlying Go http.Transport and http.Client configuration
	st, ok := getHttpClientState(clientObj)
	if !ok || st.transport == nil || st.client == nil {
		t.Fatalf("expected initialized httpClientState with transport and client")
	}
	if st.transport.TLSClientConfig == nil || st.transport.TLSClientConfig.ServerName != "echo.local" || st.transport.TLSClientConfig.MinVersion != tls.VersionTLS13 {
		t.Errorf("TLSClientConfig not extracted from SSLContext: %+v", st.transport.TLSClientConfig)
	}
	if st.transport.ForceAttemptHTTP2 {
		t.Errorf("expected ForceAttemptHTTP2=false for HTTP_1_1")
	}
	if st.transport.Proxy != nil {
		t.Errorf("expected nil Proxy for NO_PROXY")
	}
	if st.connectTimeoutDur != 5*time.Second {
		t.Errorf("connectTimeoutDur = %v, want 5s", st.connectTimeoutDur)
	}

	// Check NORMAL redirect policy: HTTPS -> HTTP should NOT redirect; HTTPS -> HTTPS should redirect
	httpsURL, _ := url.Parse("https://example.com/a")
	httpURL, _ := url.Parse("http://example.com/b")
	if err := st.client.CheckRedirect(&http.Request{URL: httpURL}, []*http.Request{{URL: httpsURL}}); err != http.ErrUseLastResponse {
		t.Errorf("NORMAL policy should refuse HTTPS->HTTP redirect, got %v", err)
	}
	if err := st.client.CheckRedirect(&http.Request{URL: httpsURL}, []*http.Request{{URL: httpsURL}}); err != nil {
		t.Errorf("NORMAL policy should allow HTTPS->HTTPS redirect, got %v", err)
	}
}

func TestHttpClientBuilderValidationErrors(t *testing.T) {
	globals.InitGlobals("test")
	builderObj := httpClientNewBuilder(nil).(*object.Object)

	// Null argument checks
	nullChecks := map[string]func([]any) any{
		"authenticator":   httpClientBuilderAuthenticator,
		"connectTimeout":  httpClientBuilderConnectTimeout,
		"cookieHandler":   httpClientBuilderCookieHandler,
		"executor":        httpClientBuilderExecutor,
		"followRedirects": httpClientBuilderFollowRedirects,
		"proxy":           httpClientBuilderProxy,
		"sslContext":      httpClientBuilderSslContext,
		"sslParameters":   httpClientBuilderSslParameters,
		"version":         httpClientBuilderVersion,
	}
	for name, fn := range nullChecks {
		res := fn([]any{builderObj, object.Null})
		errBlk, ok := res.(*ghelpers.GErrBlk)
		if !ok || errBlk.ExceptionType != excNames.NullPointerException {
			t.Errorf("%s(null): expected NPE, got %#v", name, res)
		}
	}

	// Non-positive connectTimeout durations -> IllegalArgumentException
	for _, d := range []*object.Object{
		makeTestDuration(0, 0),
		makeTestDuration(-1, 0),
		makeTestDuration(-5, 500000000),
	} {
		res := httpClientBuilderConnectTimeout([]any{builderObj, d})
		errBlk, ok := res.(*ghelpers.GErrBlk)
		if !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
			t.Errorf("connectTimeout(non-positive): expected IAE, got %#v", res)
		}
	}

	// Priority bounds: 1..256 valid, outside -> IllegalArgumentException
	for _, bad := range []int64{-1, 0, 257, 1000} {
		res := httpClientBuilderPriority([]any{builderObj, bad})
		errBlk, ok := res.(*ghelpers.GErrBlk)
		if !ok || errBlk.ExceptionType != excNames.IllegalArgumentException {
			t.Errorf("priority(%d): expected IAE, got %#v", bad, res)
		}
	}
	for _, good := range []int64{1, 256} {
		if res := httpClientBuilderPriority([]any{builderObj, good}); res != builderObj {
			t.Errorf("priority(%d): expected builder, got %#v", good, res)
		}
	}
}

func TestHttpClientLifecycle(t *testing.T) {
	globals.InitGlobals("test")
	clientObj := httpClientNewHttpClient(nil).(*object.Object)

	if term := httpClientIsTerminated([]any{clientObj}); term != types.JavaBoolFalse {
		t.Fatalf("expected isTerminated()=false initially, got %v", term)
	}

	// awaitTermination with short timeout before shutdown -> false
	shortDur := makeTestDuration(0, 10_000_000) // 10ms
	if res := httpClientAwaitTermination([]any{clientObj, shortDur}); res != types.JavaBoolFalse {
		t.Fatalf("expected awaitTermination()=false before shutdown, got %v", res)
	}

	// Concurrent close() wakes awaitTermination()
	done := make(chan any, 1)
	go func() {
		done <- httpClientAwaitTermination([]any{clientObj, makeTestDuration(2, 0)})
	}()
	time.Sleep(15 * time.Millisecond)
	httpClientClose([]any{clientObj})

	if res := <-done; res != types.JavaBoolTrue {
		t.Fatalf("expected awaitTermination()=true after close(), got %v", res)
	}
	if term := httpClientIsTerminated([]any{clientObj}); term != types.JavaBoolTrue {
		t.Fatalf("expected isTerminated()=true after close(), got %v", term)
	}

	// Repeated shutdown/shutdownNow/close should be idempotent
	httpClientShutdown([]any{clientObj})
	httpClientShutdownNow([]any{clientObj})
	httpClientClose([]any{clientObj})

	// Null Duration -> NPE
	if errBlk, ok := httpClientAwaitTermination([]any{clientObj, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Errorf("expected NPE for awaitTermination(null), got %#v", errBlk)
	}
}

func TestHttpClientSendAndSendAsyncEndToEnd(t *testing.T) {
	globals.InitGlobals("test")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("X-Echo-Method", r.Method)
		w.Header().Set("X-Echo-Header", r.Header.Get("X-Client"))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	clientObj := httpClientNewHttpClient(nil).(*object.Object)
	defer httpClientClose([]any{clientObj})

	// Test newWebSocketBuilder()
	wsBuilder := httpClientNewWebSocketBuilder([]any{clientObj}).(*object.Object)
	if wsBuilder == nil || wsBuilder.FieldTable["httpClient"].Fvalue != clientObj {
		t.Fatalf("newWebSocketBuilder did not attach httpClient")
	}

	// Build POST request
	uriObj := makeTestURI(t, srv.URL+"/echo")
	reqBuilder := httpRequestNewBuilderURI([]any{uriObj}).(*object.Object)
	httpRequestBuilderHeader([]any{reqBuilder, object.StringObjectFromGoString("X-Client"), object.StringObjectFromGoString("jacobin")})
	bp := httpBodyPublishersOfString([]any{object.StringObjectFromGoString("ping-pong")}).(*object.Object)
	httpRequestBuilderPost([]any{reqBuilder, bp})
	reqObj := httpRequestBuilderBuild([]any{reqBuilder}).(*object.Object)

	// Synchronous send with BodyHandlers.ofString()
	strHandler := httpBodyHandlersOfString(nil).(*object.Object)
	respRes := httpClientSend([]any{clientObj, reqObj, strHandler})
	respObj, ok := respRes.(*object.Object)
	if !ok {
		t.Fatalf("HttpClient.send failed: %v", respRes)
	}
	if sc := httpResponseStatusCode([]any{respObj}); sc != int64(200) {
		t.Fatalf("expected status 200, got %v", sc)
	}
	if body := object.GoStringFromStringObject(httpResponseBody([]any{respObj}).(*object.Object)); body != "ping-pong" {
		t.Fatalf("expected body 'ping-pong', got %q", body)
	}
	respHdrs := httpResponseHeaders([]any{respObj}).(*object.Object)
	echoHdr := httpHeadersFirstValue([]any{respHdrs, object.StringObjectFromGoString("x-echo-header")}).(*object.Object)
	if got := object.GoStringFromStringObject(echoHdr.FieldTable["value"].Fvalue.(*object.Object)); got != "jacobin" {
		t.Fatalf("expected X-Echo-Header=jacobin, got %q", got)
	}

	// BodyHandlers.ofByteArray()
	baHandler := httpBodyHandlersOfByteArray(nil).(*object.Object)
	baResp := httpClientSend([]any{clientObj, reqObj, baHandler}).(*object.Object)
	baBody := httpResponseBody([]any{baResp}).(*object.Object)
	rawBytes, ok := extractJavaByteSlice(baBody)
	if !ok || string(rawBytes) != "ping-pong" {
		t.Fatalf("ofByteArray mismatch: %q (ok=%v)", string(rawBytes), ok)
	}

	// BodyHandlers.discarding() & replacing()
	discResp := httpClientSend([]any{clientObj, reqObj, httpBodyHandlersDiscarding(nil)}).(*object.Object)
	if httpResponseBody([]any{discResp}) != object.Null {
		t.Fatalf("expected null body for discarding()")
	}
	replVal := object.StringObjectFromGoString("replaced")
	replResp := httpClientSend([]any{clientObj, reqObj, httpBodyHandlersReplacing([]any{replVal})}).(*object.Object)
	if httpResponseBody([]any{replResp}) != replVal {
		t.Fatalf("expected replaced body")
	}

	// BodyHandlers.ofFile()
	outFile := filepath.Join(t.TempDir(), "resp.txt")
	pathCls := "java/nio/file/Path"
	pathObj := object.MakeEmptyObjectWithClassName(&pathCls)
	pathObj.FieldTable["value"] = object.Field{Ftype: types.StringClassName, Fvalue: object.StringObjectFromGoString(outFile)}
	fileHandler := httpBodyHandlersOfFile([]any{pathObj}).(*object.Object)
	fileResp := httpClientSend([]any{clientObj, reqObj, fileHandler}).(*object.Object)
	if httpResponseBody([]any{fileResp}) != pathObj {
		t.Fatalf("ofFile did not return Path object")
	}
	diskBytes, err := os.ReadFile(outFile)
	if err != nil || string(diskBytes) != "ping-pong" {
		t.Fatalf("ofFile content mismatch: %q (err=%v)", string(diskBytes), err)
	}

	// sendAsync (2-arg and 3-arg)
	futObj := httpClientSendAsync([]any{clientObj, reqObj, strHandler}).(*object.Object)
	futSt := futObj.FieldTable["futureState"].Fvalue.(*httpAsyncFutureState)
	select {
	case <-futSt.done:
	case <-time.After(3 * time.Second):
		t.Fatalf("sendAsync timed out")
	}
	if futSt.errBlk != nil {
		t.Fatalf("sendAsync error: %v", futSt.errBlk)
	}
	asyncResp := futSt.result.(*object.Object)
	if got := object.GoStringFromStringObject(httpResponseBody([]any{asyncResp}).(*object.Object)); got != "ping-pong" {
		t.Fatalf("sendAsync body mismatch: %q", got)
	}

	// Null validation & closed client error
	if gerr, ok := httpClientSend([]any{clientObj, object.Null, strHandler}).(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null request, got %v", gerr)
	}
	httpClientClose([]any{clientObj})
	if gerr, ok := httpClientSend([]any{clientObj, reqObj, strHandler}).(*ghelpers.GErrBlk); !ok || gerr.ExceptionType != excNames.IOException {
		t.Fatalf("expected IOException for closed client, got %v", gerr)
	}
}

func TestHttpClientSendPopulatesSSLSessionForHTTPS(t *testing.T) {
	globals.InitGlobals("test")

	tlsSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("secure-ok"))
	}))
	defer tlsSrv.Close()

	// Verify plain HTTP leaves sslSession empty
	plainSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("plain-ok"))
	}))
	defer plainSrv.Close()

	savedHook := SSLSessionFromTLSStateFunc
	defer func() { SSLSessionFromTLSStateFunc = savedHook }()

	var capturedCS *tls.ConnectionState
	var capturedHost string
	var capturedPort int
	sentinelCls := "javax/net/ssl/SSLSession"
	sentinelSession := object.MakeEmptyObjectWithClassName(&sentinelCls)
	SSLSessionFromTLSStateFunc = func(cs *tls.ConnectionState, peerHost string, peerPort int, localCerts []*x509.Certificate) *object.Object {
		capturedCS = cs
		capturedHost = peerHost
		capturedPort = peerPort
		return sentinelSession
	}

	// Build HttpClient trusting the test TLS server's certificate
	pool := x509.NewCertPool()
	pool.AddCert(tlsSrv.Certificate())
	sslCtxCls := "javax/net/ssl/SSLContext"
	sslCtxObj := object.MakeEmptyObjectWithClassName(&sslCtxCls)
	sslCtxObj.FieldTable[sslContextStateFieldName] = object.Field{
		Ftype:  types.Ref,
		Fvalue: &fakeTLSProvider{cfg: &tls.Config{RootCAs: pool}},
	}

	builder := httpClientNewBuilder(nil).(*object.Object)
	httpClientBuilderSslContext([]any{builder, sslCtxObj})
	clientObj := httpClientBuilderBuild([]any{builder}).(*object.Object)
	defer httpClientClose([]any{clientObj})

	strHandler := httpBodyHandlersOfString(nil).(*object.Object)

	// 1. HTTPS request populates Optional<SSLSession>
	httpsURI := makeTestURI(t, tlsSrv.URL+"/hello")
	httpsReqBuilder := httpRequestNewBuilderURI([]any{httpsURI}).(*object.Object)
	httpsReq := httpRequestBuilderBuild([]any{httpsReqBuilder}).(*object.Object)

	httpsResp := httpClientSend([]any{clientObj, httpsReq, strHandler}).(*object.Object)
	if sc := httpResponseStatusCode([]any{httpsResp}); sc != int64(200) {
		t.Fatalf("expected HTTPS status 200, got %v", sc)
	}
	optSSL := httpResponseSslSession([]any{httpsResp}).(*object.Object)
	if valFld, ok := optSSL.FieldTable["value"]; !ok || valFld.Fvalue != sentinelSession {
		t.Fatalf("expected present Optional<SSLSession> with sentinel session, got %#v", optSSL.FieldTable)
	}
	if capturedCS == nil || len(capturedCS.PeerCertificates) == 0 {
		t.Fatalf("expected non-nil tls.ConnectionState with peer certificates, got %#v", capturedCS)
	}
	if capturedHost != "127.0.0.1" {
		t.Fatalf("expected peerHost 127.0.0.1, got %q", capturedHost)
	}
	if capturedPort <= 0 {
		t.Fatalf("expected positive peerPort, got %d", capturedPort)
	}

	// 2. Plain HTTP request returns empty Optional<SSLSession>
	plainURI := makeTestURI(t, plainSrv.URL+"/hello")
	plainReqBuilder := httpRequestNewBuilderURI([]any{plainURI}).(*object.Object)
	plainReq := httpRequestBuilderBuild([]any{plainReqBuilder}).(*object.Object)

	plainResp := httpClientSend([]any{clientObj, plainReq, strHandler}).(*object.Object)
	plainOptSSL := httpResponseSslSession([]any{plainResp}).(*object.Object)
	if _, ok := plainOptSSL.FieldTable["value"]; ok {
		t.Fatalf("expected empty Optional<SSLSession> for plain HTTP, got %#v", plainOptSSL.FieldTable)
	}
}

func generateTestCAAndClientCert(t *testing.T, caCN, clientCN string) (*x509.Certificate, tls.Certificate) {
	t.Helper()
	now := time.Now()
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate CA key: %v", err)
	}
	caTmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: caCN},
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTmpl, caTmpl, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatalf("create CA cert: %v", err)
	}
	caCert, err := x509.ParseCertificate(caDER)
	if err != nil {
		t.Fatalf("parse CA cert: %v", err)
	}

	clientKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate client key: %v", err)
	}
	clientTmpl := &x509.Certificate{
		SerialNumber: big.NewInt(2),
		Subject:      pkix.Name{CommonName: clientCN},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	clientDER, err := x509.CreateCertificate(rand.Reader, clientTmpl, caCert, &clientKey.PublicKey, caKey)
	if err != nil {
		t.Fatalf("create client cert: %v", err)
	}
	clientLeaf, err := x509.ParseCertificate(clientDER)
	if err != nil {
		t.Fatalf("parse client cert: %v", err)
	}
	return caCert, tls.Certificate{
		Certificate: [][]byte{clientDER, caDER},
		PrivateKey:  clientKey,
		Leaf:        clientLeaf,
	}
}

func TestHttpClientSSLSessionLocalCerts(t *testing.T) {
	globals.InitGlobals("test")

	// Generate two distinct CA + client cert pairs.
	_, clientCertA := generateTestCAAndClientCert(t, "Client-CA-A", "client-a")
	caB, clientCertB := generateTestCAAndClientCert(t, "Client-CA-B", "client-b")

	// Server 1: 1-way TLS (never requests a client cert).
	oneWaySrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("one-way"))
	}))
	defer oneWaySrv.Close()

	// Server 2: 2-way TLS requiring a client cert signed by caB (so Go must pick Certificates[1], not [0]).
	var serverSawMu sync.Mutex
	var serverSawClientCN string
	twoWaySrv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirect-to-one-way" {
			http.Redirect(w, r, oneWaySrv.URL+"/landed", http.StatusFound)
			return
		}
		if r.TLS != nil && len(r.TLS.PeerCertificates) > 0 {
			serverSawMu.Lock()
			serverSawClientCN = r.TLS.PeerCertificates[0].Subject.CommonName
			serverSawMu.Unlock()
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("two-way"))
	}))
	clientCAPool := x509.NewCertPool()
	clientCAPool.AddCert(caB)
	twoWaySrv.TLS = &tls.Config{
		ClientAuth: tls.RequireAndVerifyClientCert,
		ClientCAs:  clientCAPool,
	}
	twoWaySrv.StartTLS()
	defer twoWaySrv.Close()

	// Capture localCerts per SSLSession object via the hook.
	savedHook := SSLSessionFromTLSStateFunc
	defer func() { SSLSessionFromTLSStateFunc = savedHook }()

	SSLSessionFromTLSStateFunc = func(cs *tls.ConnectionState, peerHost string, peerPort int, localCerts []*x509.Certificate) *object.Object {
		cls := "javax/net/ssl/SSLSession"
		obj := object.MakeEmptyObjectWithClassName(&cls)
		obj.FieldTable["capturedLocalCerts"] = object.Field{Ftype: types.Ref, Fvalue: localCerts}
		return obj
	}

	getCapturedLocalCerts := func(resp *object.Object) []*x509.Certificate {
		opt := httpResponseSslSession([]any{resp}).(*object.Object)
		valFld, ok := opt.FieldTable["value"]
		if !ok {
			t.Fatalf("expected present Optional<SSLSession>")
		}
		sessObj := valFld.Fvalue.(*object.Object)
		return sessObj.FieldTable["capturedLocalCerts"].Fvalue.([]*x509.Certificate)
	}

	// Build HttpClient with both [clientCertA, clientCertB] configured and trusting both test servers.
	rootPool := x509.NewCertPool()
	rootPool.AddCert(oneWaySrv.Certificate())
	rootPool.AddCert(twoWaySrv.Certificate())

	sslCtxCls := "javax/net/ssl/SSLContext"
	sslCtxObj := object.MakeEmptyObjectWithClassName(&sslCtxCls)
	sslCtxObj.FieldTable[sslContextStateFieldName] = object.Field{
		Ftype: types.Ref,
		Fvalue: &fakeTLSProvider{cfg: &tls.Config{
			RootCAs:      rootPool,
			Certificates: []tls.Certificate{clientCertA, clientCertB},
		}},
	}

	ensureHttpClientRedirectInited()
	builder := httpClientNewBuilder(nil).(*object.Object)
	httpClientBuilderSslContext([]any{builder, sslCtxObj})
	httpClientBuilderFollowRedirects([]any{builder, httpClientRedirectInstances[2]}) // NORMAL
	clientObj := httpClientBuilderBuild([]any{builder}).(*object.Object)
	defer httpClientClose([]any{clientObj})

	strHandler := httpBodyHandlersOfString(nil).(*object.Object)

	// Case 1: 1-way TLS with KeyManager certs configured -> localCerts must be nil.
	oneWayReq := httpRequestBuilderBuild([]any{httpRequestNewBuilderURI([]any{makeTestURI(t, oneWaySrv.URL+"/one")}).(*object.Object)}).(*object.Object)
	oneWayResp := httpClientSend([]any{clientObj, oneWayReq, strHandler}).(*object.Object)
	if sc := httpResponseStatusCode([]any{oneWayResp}); sc != int64(200) {
		t.Fatalf("expected 1-way status 200, got %v", sc)
	}
	if lc := getCapturedLocalCerts(oneWayResp); lc != nil {
		t.Fatalf("expected nil localCerts for 1-way TLS, got %d certs (CN=%q)", len(lc), lc[0].Subject.CommonName)
	}

	// Case 2: 2-way TLS with multiple key entries -> Go picks clientCertB ([1]), not clientCertA ([0]).
	twoWayReq := httpRequestBuilderBuild([]any{httpRequestNewBuilderURI([]any{makeTestURI(t, twoWaySrv.URL+"/two")}).(*object.Object)}).(*object.Object)
	twoWayResp := httpClientSend([]any{clientObj, twoWayReq, strHandler}).(*object.Object)
	if sc := httpResponseStatusCode([]any{twoWayResp}); sc != int64(200) {
		t.Fatalf("expected 2-way status 200, got %v", sc)
	}
	serverSawMu.Lock()
	sawCN := serverSawClientCN
	serverSawMu.Unlock()
	if sawCN != "client-b" {
		t.Fatalf("expected server to receive client-b, got %q", sawCN)
	}
	lc2 := getCapturedLocalCerts(twoWayResp)
	if len(lc2) != 2 || lc2[0].Subject.CommonName != "client-b" {
		t.Fatalf("expected localCerts=[client-b, Client-CA-B], got %v", lc2)
	}

	// Case 3: Keep-alive connection reuse on 2-way TLS still reports client-b.
	twoWayResp2 := httpClientSend([]any{clientObj, twoWayReq, strHandler}).(*object.Object)
	if sc := httpResponseStatusCode([]any{twoWayResp2}); sc != int64(200) {
		t.Fatalf("expected reused 2-way status 200, got %v", sc)
	}
	lc2Reused := getCapturedLocalCerts(twoWayResp2)
	if len(lc2Reused) != 2 || lc2Reused[0].Subject.CommonName != "client-b" {
		t.Fatalf("expected reused connection localCerts=[client-b, Client-CA-B], got %v", lc2Reused)
	}

	// Case 4: Redirect from 2-way TLS server to 1-way TLS server must not leak client-b.
	redirReq := httpRequestBuilderBuild([]any{httpRequestNewBuilderURI([]any{makeTestURI(t, twoWaySrv.URL+"/redirect-to-one-way")}).(*object.Object)}).(*object.Object)
	redirResp := httpClientSend([]any{clientObj, redirReq, strHandler}).(*object.Object)
	if sc := httpResponseStatusCode([]any{redirResp}); sc != int64(200) {
		t.Fatalf("expected redirected status 200, got %v", sc)
	}
	if lcRedir := getCapturedLocalCerts(redirResp); lcRedir != nil {
		t.Fatalf("expected nil localCerts after redirect to 1-way TLS, got %v", lcRedir)
	}

	// Case 5: Concurrent 1-way and 2-way requests on the same HttpClient have no cross-talk or races.
	var wg sync.WaitGroup
	errCh := make(chan string, 16)
	for i := 0; i < 4; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			r := httpClientSend([]any{clientObj, oneWayReq, strHandler}).(*object.Object)
			if lc := getCapturedLocalCerts(r); lc != nil {
				errCh <- "concurrent 1-way request got non-nil localCerts"
			}
		}()
		go func() {
			defer wg.Done()
			r := httpClientSend([]any{clientObj, twoWayReq, strHandler}).(*object.Object)
			lc := getCapturedLocalCerts(r)
			if len(lc) != 2 || lc[0].Subject.CommonName != "client-b" {
				errCh <- "concurrent 2-way request did not get client-b"
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for msg := range errCh {
		t.Fatal(msg)
	}
}
