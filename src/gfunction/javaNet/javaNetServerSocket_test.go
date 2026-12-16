package javaNet

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"runtime"
	"testing"
)

func TestLoad_Net_ServerSocket_RegistersAllMethods(t *testing.T) {
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)

	Load_Net_ServerSocket()

	if len(ghelpers.MethodSignatures) == 0 {
		t.Fatalf("expected method signatures to be registered")
	}

	if _, ok := ghelpers.MethodSignatures["java/net/ServerSocket.<clinit>()V"]; !ok {
		t.Fatalf("expected <clinit> to be registered")
	}

	accept, ok := ghelpers.MethodSignatures["java/net/ServerSocket.accept()Ljava/net/Socket;"]
	if !ok {
		t.Fatalf("expected accept() to be registered")
	}
	if accept.GFunction == nil {
		t.Errorf("accept() GFunction should not be nil")
	}
}

func TestServerSocket_BindTimeoutAndBindConflict(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Skipping test on Windows")
	}

	globals.InitGlobals("test")

	cls := "java/net/ServerSocket"
	ss := object.MakeEmptyObjectWithClassName(&cls)
	loopback := makeLoopbackInetAddress()
	if res := serverSocketInitPort([]any{ss, int64(0), int64(50), loopback}); res != nil {
		t.Fatalf("ServerSocket(0) failed: %v", res)
	}
	defer serverSocketClose([]any{ss})

	if serverSocketIsBound([]any{ss}) != types.JavaBoolTrue {
		t.Fatalf("expected ServerSocket to be bound")
	}
	if serverSocketIsClosed([]any{ss}) != types.JavaBoolFalse {
		t.Fatalf("expected ServerSocket not closed")
	}
	port := serverSocketGetLocalPort([]any{ss}).(int64)
	if port <= 0 {
		t.Fatalf("expected ephemeral port > 0, got %d", port)
	}

	// Accept timeout -> SocketTimeoutException
	if res := serverSocketSetSoTimeout([]any{ss, int64(50)}); res != nil {
		t.Fatalf("setSoTimeout failed: %v", res)
	}
	if got := serverSocketGetSoTimeout([]any{ss}); got != int64(50) {
		t.Fatalf("expected timeout 50, got %v", got)
	}
	acceptRes := serverSocketAccept([]any{ss})
	if errBlk, ok := acceptRes.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.SocketTimeoutException {
		t.Fatalf("expected SocketTimeoutException on accept timeout, got %v", acceptRes)
	}

	// Binding a second ServerSocket to the same port -> BindException
	ss2 := object.MakeEmptyObjectWithClassName(&cls)
	bindRes := serverSocketInitPort([]any{ss2, port, int64(50), loopback})
	if errBlk, ok := bindRes.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.BindException {
		t.Fatalf("expected BindException on port conflict, got %v", bindRes)
	}

	// Close and verify closed state
	if res := serverSocketClose([]any{ss}); res != nil {
		t.Fatalf("close failed: %v", res)
	}
	if serverSocketIsClosed([]any{ss}) != types.JavaBoolTrue {
		t.Errorf("expected closed")
	}
	if errBlk, ok := serverSocketAccept([]any{ss}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.SocketException {
		t.Errorf("expected SocketException on accept after close, got %v", errBlk)
	}
}
