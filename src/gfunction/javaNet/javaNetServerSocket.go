/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by  the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaNet

import (
	"errors"
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
	"net"
	"sync"
	"time"
)

const serverSocketStateFieldName = "serverSocketState"

type serverSocketState struct {
	mu           sync.Mutex
	listener     net.Listener
	bound        bool
	closed       bool
	localAddr    *object.Object
	localPort    int
	soTimeoutMs  int
	reuseAddress bool
	recvBufSize  int
}

func newServerSocketState() *serverSocketState {
	return &serverSocketState{
		localPort:   -1,
		recvBufSize: 65536,
	}
}

func getOrInitServerSocketState(self *object.Object) *serverSocketState {
	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	if fld, ok := self.FieldTable[serverSocketStateFieldName]; ok {
		if st, ok := fld.Fvalue.(*serverSocketState); ok && st != nil {
			return st
		}
	}
	st := newServerSocketState()
	self.FieldTable[serverSocketStateFieldName] = object.Field{Ftype: types.Ref, Fvalue: st}
	return st
}

func Load_Net_ServerSocket() {

	ghelpers.MethodSignatures["java/net/ServerSocket.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.<init>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  serverSocketInitEmpty,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.<init>(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  serverSocketInitPort,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.<init>(II)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  serverSocketInitPortBacklog,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.<init>(IILjava/net/InetAddress;)V"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  serverSocketInitPortBacklogAddr,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.accept()Ljava/net/Socket;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  serverSocketAccept,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.bind(Ljava/net/SocketAddress;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  serverSocketBind,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.bind(Ljava/net/SocketAddress;I)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  serverSocketBindBacklog,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.close()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  serverSocketClose,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.getChannel()Ljava/nio/channels/ServerSocketChannel;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ReturnNull,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.getInetAddress()Ljava/net/InetAddress;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  serverSocketGetInetAddress,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.getLocalPort()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  serverSocketGetLocalPort,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.getLocalSocketAddress()Ljava/net/SocketAddress;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  serverSocketGetLocalSocketAddress,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.getReceiveBufferSize()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  serverSocketGetReceiveBufferSize,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.getReuseAddress()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  serverSocketGetReuseAddress,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.getSoTimeout()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  serverSocketGetSoTimeout,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.isBound()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  serverSocketIsBound,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.isClosed()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  serverSocketIsClosed,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.setPerformancePreferences(III)V"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  ghelpers.JustReturn,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.setReceiveBufferSize(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  serverSocketSetReceiveBufferSize,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.setReuseAddress(Z)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  serverSocketSetReuseAddress,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.getOption(Ljava/net/SocketOption;)Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.setOption(Ljava/net/SocketOption;Ljava/lang/Object;)Ljava/net/ServerSocket;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.supportedOptions()Ljava/util/Set;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.setSocketFactory(Ljava/net/SocketImplFactory;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.setSoTimeout(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  serverSocketSetSoTimeout,
		}

	ghelpers.MethodSignatures["java/net/ServerSocket.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  serverSocketToString,
		}
}

func serverSocketInitEmpty(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ServerSocket.<init>: null receiver")
	}
	_ = getOrInitServerSocketState(params[0].(*object.Object))
	return nil
}

func serverSocketInitPort(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ServerSocket.<init>: missing port")
	}
	return serverSocketInitPortBacklogAddr([]any{params[0], params[1], int64(50), object.Null})
}

func serverSocketInitPortBacklog(params []any) any {
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ServerSocket.<init>: missing arguments")
	}
	return serverSocketInitPortBacklogAddr([]any{params[0], params[1], params[2], object.Null})
}

func serverSocketInitPortBacklogAddr(params []any) any {
	if len(params) < 4 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ServerSocket.<init>: null receiver")
	}
	port, _ := ghelpers.GetInt64Val(params[1])
	if errBlk := validatePort(port); errBlk != nil {
		return errBlk
	}
	backlog, _ := ghelpers.GetInt64Val(params[2])
	if backlog < 1 {
		backlog = 50
	}
	var bindAddr *object.Object
	if params[3] != nil && !object.IsNull(params[3]) {
		var ok bool
		bindAddr, ok = params[3].(*object.Object)
		if !ok {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ServerSocket.<init>: invalid bindAddr")
		}
	} else {
		bindAddr = makeWildcardInetAddress()
	}

	self := params[0].(*object.Object)
	_ = getOrInitServerSocketState(self)
	endpoint := makeInetSocketAddressObject(bindAddr, "", port)
	return serverSocketBindBacklog([]any{self, endpoint, backlog})
}

func serverSocketBind(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ServerSocket.bind: missing endpoint")
	}
	return serverSocketBindBacklog([]any{params[0], params[1], int64(50)})
}

func serverSocketBindBacklog(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ServerSocket.bind: null receiver")
	}
	self := params[0].(*object.Object)
	st := getOrInitServerSocketState(self)
	st.mu.Lock()
	defer st.mu.Unlock()

	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	if st.bound {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Already bound")
	}

	var addr *object.Object
	var port int64
	if params[1] == nil || object.IsNull(params[1]) {
		addr = makeWildcardInetAddress()
		port = 0
	} else {
		epObj, ok := params[1].(*object.Object)
		if !ok {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Unsupported address type")
		}
		var hostname string
		addr, hostname, port, ok = extractInetSocketAddress(epObj)
		if !ok {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Unsupported address type")
		}
		if addr == nil || object.IsNull(addr) {
			return ghelpers.GetGErrBlk(excNames.SocketException, fmt.Sprintf("Unresolved address: %s", hostname))
		}
	}

	_, ip, ok := extractInetAddress(addr)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Invalid bind address")
	}

	listenAddr := net.JoinHostPort(ip.String(), fmt.Sprintf("%d", port))
	listener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return classifyNetError(err, excNames.BindException)
	}

	st.listener = listener
	st.bound = true
	_, boundPort := netAddrToInetAndPort(listener.Addr())
	st.localAddr = addr
	st.localPort = boundPort
	return nil
}

func serverSocketAccept(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ServerSocket.accept: null receiver")
	}
	st := getOrInitServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	if st.closed {
		st.mu.Unlock()
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	if !st.bound || st.listener == nil {
		st.mu.Unlock()
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is not bound yet")
	}
	listener := st.listener
	timeoutMs := st.soTimeoutMs
	st.mu.Unlock()

	if tcpListener, ok := listener.(*net.TCPListener); ok {
		if timeoutMs > 0 {
			_ = tcpListener.SetDeadline(time.Now().Add(time.Duration(timeoutMs) * time.Millisecond))
		} else {
			_ = tcpListener.SetDeadline(time.Time{})
		}
	}

	conn, err := listener.Accept()
	if err != nil {
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			return ghelpers.GetGErrBlk(excNames.SocketTimeoutException, "Accept timed out")
		}
		st.mu.Lock()
		closed := st.closed
		st.mu.Unlock()
		if closed || errors.Is(err, net.ErrClosed) {
			return ghelpers.GetGErrBlk(excNames.SocketException, "Socket closed")
		}
		return classifyNetError(err, excNames.SocketException)
	}

	return makeConnectedSocketObject(conn)
}

func serverSocketClose(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return nil
	}
	st := getOrInitServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	if st.closed {
		st.mu.Unlock()
		return nil
	}
	st.closed = true
	listener := st.listener
	st.mu.Unlock()

	if listener != nil {
		if err := listener.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			return ghelpers.GetGErrBlk(excNames.IOException, err.Error())
		}
	}
	return nil
}

func serverSocketGetInetAddress(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return object.Null
	}
	st := getOrInitServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.bound || st.localAddr == nil {
		return object.Null
	}
	return st.localAddr
}

func serverSocketGetLocalPort(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return int64(-1)
	}
	st := getOrInitServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.bound {
		return int64(-1)
	}
	return int64(st.localPort)
}

func serverSocketGetLocalSocketAddress(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return object.Null
	}
	st := getOrInitServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.bound || st.localAddr == nil {
		return object.Null
	}
	return makeInetSocketAddressObject(st.localAddr, "", int64(st.localPort))
}

func serverSocketIsBound(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	st := getOrInitServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	return boolToJava(st.bound)
}

func serverSocketIsClosed(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolTrue
	}
	st := getOrInitServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	return boolToJava(st.closed)
}

func serverSocketSetSoTimeout(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ServerSocket.setSoTimeout: null receiver")
	}
	timeout, _ := ghelpers.GetInt64Val(params[1])
	if timeout < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "timeout can't be negative")
	}
	st := getOrInitServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	st.soTimeoutMs = int(timeout)
	return nil
}

func serverSocketGetSoTimeout(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ServerSocket.getSoTimeout: null receiver")
	}
	st := getOrInitServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	return int64(st.soTimeoutMs)
}

func serverSocketSetReuseAddress(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ServerSocket.setReuseAddress: null receiver")
	}
	onVal, _ := ghelpers.GetInt64Val(params[1])
	st := getOrInitServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	st.reuseAddress = onVal != 0
	return nil
}

func serverSocketGetReuseAddress(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ServerSocket.getReuseAddress: null receiver")
	}
	st := getOrInitServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	return boolToJava(st.reuseAddress)
}

func serverSocketSetReceiveBufferSize(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ServerSocket.setReceiveBufferSize: null receiver")
	}
	size, _ := ghelpers.GetInt64Val(params[1])
	if size <= 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "negative receive size")
	}
	st := getOrInitServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	st.recvBufSize = int(size)
	return nil
}

func serverSocketGetReceiveBufferSize(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "ServerSocket.getReceiveBufferSize: null receiver")
	}
	st := getOrInitServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	return int64(st.recvBufSize)
}

func serverSocketToString(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return object.StringObjectFromGoString("ServerSocket[unbound]")
	}
	st := getOrInitServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.bound || st.localAddr == nil {
		return object.StringObjectFromGoString("ServerSocket[unbound]")
	}
	addrStr := object.GoStringFromStringObject(inetAddressToString([]any{st.localAddr}).(*object.Object))
	return object.StringObjectFromGoString(fmt.Sprintf("ServerSocket[addr=%s,localport=%d]", addrStr, st.localPort))
}
