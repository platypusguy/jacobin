package javaNet

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"testing"
)

func TestLoad_Net_Socket_RegistersAllMethods(t *testing.T) {
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)

	Load_Net_Socket()

	if len(ghelpers.MethodSignatures) == 0 {
		t.Fatalf("expected method signatures to be registered")
	}

	clinit, ok := ghelpers.MethodSignatures["java/net/Socket.<clinit>()V"]
	if !ok {
		t.Fatalf("expected <clinit> to be registered")
	}
	if clinit.ParamSlots != 0 {
		t.Errorf("expected <clinit> ParamSlots 0, got %d", clinit.ParamSlots)
	}

	for key, gm := range ghelpers.MethodSignatures {
		if key == "java/net/Socket.<clinit>()V" {
			continue
		}
		if gm.GFunction == nil {
			t.Errorf("entry %q has nil GFunction", key)
		}
	}

	closeMeth, ok := ghelpers.MethodSignatures["java/net/Socket.close()V"]
	if !ok {
		t.Fatalf("expected close() to be registered")
	}
	if closeMeth.ParamSlots != 0 {
		t.Errorf("expected close() ParamSlots 0, got %d", closeMeth.ParamSlots)
	}
}

func TestSocket_ClientServerLoopbackAndTimeouts(t *testing.T) {
	globals.InitGlobals("test")

	ssCls := "java/net/ServerSocket"
	ss := object.MakeEmptyObjectWithClassName(&ssCls)
	loopback := makeLoopbackInetAddress()
	if res := serverSocketInitPortBacklogAddr([]any{ss, int64(0), int64(10), loopback}); res != nil {
		t.Fatalf("ServerSocket init failed: %v", res)
	}
	defer serverSocketClose([]any{ss})
	port := serverSocketGetLocalPort([]any{ss}).(int64)

	acceptedCh := make(chan any, 1)
	go func() {
		acceptedCh <- serverSocketAccept([]any{ss})
	}()

	sockCls := socketClassName
	client := object.MakeEmptyObjectWithClassName(&sockCls)
	if res := socketInitHostPort([]any{client, object.StringObjectFromGoString("127.0.0.1"), port}); res != nil {
		t.Fatalf("Socket connect failed: %v", res)
	}
	defer socketClose([]any{client})

	if socketIsConnected([]any{client}) != types.JavaBoolTrue {
		t.Fatalf("expected client connected")
	}
	if socketIsBound([]any{client}) != types.JavaBoolTrue {
		t.Fatalf("expected client bound")
	}
	if socketGetPort([]any{client}) != port {
		t.Errorf("expected remote port %d, got %v", port, socketGetPort([]any{client}))
	}

	acceptedRes := <-acceptedCh
	serverClient, ok := acceptedRes.(*object.Object)
	if !ok {
		t.Fatalf("accept failed: %v", acceptedRes)
	}
	defer socketClose([]any{serverClient})

	// Client writes "HELLO" -> Server reads it
	cOut := socketGetOutputStream([]any{client}).(*object.Object)
	sIn := socketGetInputStream([]any{serverClient}).(*object.Object)

	payload := object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, object.JavaByteArrayFromGoByteArray([]byte("HELLO")))
	if res := socketOutputStreamWriteBytes([]any{cOut, payload}); res != nil {
		t.Fatalf("write failed: %v", res)
	}

	readBuf := object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, make([]types.JavaByte, 5))
	var total int64
	for total < 5 {
		res := socketInputStreamReadRange([]any{sIn, readBuf, total, 5 - total})
		n, ok := res.(int64)
		if !ok || n <= 0 {
			t.Fatalf("read failed: %v", res)
		}
		total += n
	}
	got := string(object.GoByteArrayFromJavaByteArray(readBuf.FieldTable["value"].Fvalue.([]types.JavaByte)))
	if got != "HELLO" {
		t.Fatalf("expected HELLO, got %q", got)
	}

	// Server read timeout -> SocketTimeoutException
	if res := socketSetSoTimeout([]any{serverClient, int64(50)}); res != nil {
		t.Fatalf("setSoTimeout failed: %v", res)
	}
	timeoutRes := socketInputStreamReadByte([]any{sIn})
	if errBlk, ok := timeoutRes.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.SocketTimeoutException {
		t.Fatalf("expected SocketTimeoutException, got %v", timeoutRes)
	}

	// Client shutdownOutput -> Server sees EOF (-1)
	if res := socketSetSoTimeout([]any{serverClient, int64(1000)}); res != nil {
		t.Fatalf("setSoTimeout failed: %v", res)
	}
	if res := socketShutdownOutput([]any{client}); res != nil {
		t.Fatalf("shutdownOutput failed: %v", res)
	}
	if socketIsOutputShutdown([]any{client}) != types.JavaBoolTrue {
		t.Errorf("expected output shutdown")
	}
	if eofRes := socketInputStreamReadByte([]any{sIn}); eofRes != int64(-1) {
		t.Fatalf("expected EOF (-1), got %v", eofRes)
	}

	// Socket options round-trip
	if res := socketSetTcpNoDelay([]any{client, types.JavaBoolTrue}); res != nil {
		t.Fatalf("setTcpNoDelay failed: %v", res)
	}
	if socketGetTcpNoDelay([]any{client}) != types.JavaBoolTrue {
		t.Errorf("expected tcpNoDelay true")
	}
	if res := socketSetKeepAlive([]any{client, types.JavaBoolTrue}); res != nil {
		t.Fatalf("setKeepAlive failed: %v", res)
	}
	if socketGetKeepAlive([]any{client}) != types.JavaBoolTrue {
		t.Errorf("expected keepAlive true")
	}
	if res := socketSetSoLinger([]any{client, types.JavaBoolTrue, int64(5)}); res != nil {
		t.Fatalf("setSoLinger failed: %v", res)
	}
	if socketGetSoLinger([]any{client}) != int64(5) {
		t.Errorf("expected soLinger 5, got %v", socketGetSoLinger([]any{client}))
	}
}

func TestSocket_ConnectRefusedAndUnknownHost(t *testing.T) {
	globals.InitGlobals("test")

	// Find a guaranteed-unused port by binding and immediately closing a ServerSocket.
	ssCls := "java/net/ServerSocket"
	ss := object.MakeEmptyObjectWithClassName(&ssCls)
	if res := serverSocketInitPortBacklogAddr([]any{ss, int64(0), int64(1), makeLoopbackInetAddress()}); res != nil {
		t.Fatalf("temp ServerSocket failed: %v", res)
	}
	closedPort := serverSocketGetLocalPort([]any{ss}).(int64)
	_ = serverSocketClose([]any{ss})

	// Connecting to closed port -> ConnectException
	sockCls := socketClassName
	s := object.MakeEmptyObjectWithClassName(&sockCls)
	res := socketInitHostPort([]any{s, object.StringObjectFromGoString("127.0.0.1"), closedPort})
	if errBlk, ok := res.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.ConnectException {
		t.Fatalf("expected ConnectException on refused port, got %v", res)
	}

	// Connecting to unresolved InetSocketAddress -> UnknownHostException
	s2 := object.MakeEmptyObjectWithClassName(&sockCls)
	_ = socketInitEmpty([]any{s2})
	unres := inetSocketAddressCreateUnresolved([]any{object.StringObjectFromGoString("no.such.host.invalid"), int64(80)}).(*object.Object)
	res2 := socketConnect([]any{s2, unres})
	if errBlk, ok := res2.(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.UnknownHostException {
		t.Fatalf("expected UnknownHostException for unresolved endpoint, got %v", res2)
	}
}
