/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaxNet

import (
	"crypto/tls"
	"errors"
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/javaNet"
	"jacobin/src/object"
	"jacobin/src/types"
	"net"
	"sync"
	"time"
)

const (
	sslServerSocketFactoryClassName = "javax/net/ssl/SSLServerSocketFactory"
	sslServerSocketClassName        = "javax/net/ssl/SSLServerSocket"
	sslServerFactoryStateFieldName  = "sslServerFactoryState"
	sslServerSocketStateFieldName   = "sslServerSocketState"
)

type sslServerSocketFactoryState struct {
	tlsConfig *tls.Config
}

type sslServerSocketState struct {
	mu                  sync.Mutex
	tlsConfig           *tls.Config
	listener            net.Listener
	bound               bool
	closed              bool
	localAddr           *object.Object
	localPort           int
	soTimeoutMs         int
	reuseAddress        bool
	recvBufSize         int
	useClientMode       bool
	needClientAuth      bool
	wantClientAuth      bool
	enableSessionCreate bool
	enabledProtocols    []string
	enabledCipherSuites []string
}

func newSSLServerSocketState(cfg *tls.Config) *sslServerSocketState {
	var cfgCopy *tls.Config
	if cfg != nil {
		cfgCopy = cfg.Clone()
	} else {
		cfgCopy = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	return &sslServerSocketState{
		tlsConfig:           cfgCopy,
		localPort:           -1,
		recvBufSize:         65536,
		useClientMode:       false,
		enableSessionCreate: true,
		enabledProtocols:    defaultSupportedProtocols(),
		enabledCipherSuites: defaultSupportedCipherSuites(),
	}
}

func getOrInitSSLServerSocketState(self *object.Object) *sslServerSocketState {
	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	if fld, ok := self.FieldTable[sslServerSocketStateFieldName]; ok {
		if st, ok := fld.Fvalue.(*sslServerSocketState); ok && st != nil {
			return st
		}
	}
	st := newSSLServerSocketState(nil)
	self.FieldTable[sslServerSocketStateFieldName] = object.Field{Ftype: types.Ref, Fvalue: st}
	return st
}

func makeSSLServerSocketObject(cfg *tls.Config) *object.Object {
	className := sslServerSocketClassName
	obj := object.MakeEmptyObjectWithClassName(&className)
	st := newSSLServerSocketState(cfg)
	obj.FieldTable[sslServerSocketStateFieldName] = object.Field{Ftype: types.Ref, Fvalue: st}
	return obj
}

func newSSLServerSocketFactoryObject(cfg *tls.Config) *object.Object {
	className := sslServerSocketFactoryClassName
	obj := object.MakeEmptyObjectWithClassName(&className)
	var cfgCopy *tls.Config
	if cfg != nil {
		cfgCopy = cfg.Clone()
	} else {
		cfgCopy = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	obj.FieldTable[sslServerFactoryStateFieldName] = object.Field{
		Ftype:  types.Ref,
		Fvalue: &sslServerSocketFactoryState{tlsConfig: cfgCopy},
	}
	return obj
}

func getSSLServerSocketFactoryConfig(obj *object.Object) *tls.Config {
	if obj != nil && !object.IsNull(obj) && obj.FieldTable != nil {
		if fld, ok := obj.FieldTable[sslServerFactoryStateFieldName]; ok {
			if st, ok := fld.Fvalue.(*sslServerSocketFactoryState); ok && st != nil && st.tlsConfig != nil {
				return st.tlsConfig.Clone()
			}
		}
	}
	return &tls.Config{MinVersion: tls.VersionTLS12}
}

// Load_Javax_Net_Ssl_SSLServerSocket registers javax/net/ServerSocketFactory,
// javax/net/ssl/SSLServerSocketFactory, and javax/net/ssl/SSLServerSocket methods.
func Load_Javax_Net_Ssl_SSLServerSocket() {
	// ---- javax/net/ServerSocketFactory ----
	ghelpers.MethodSignatures["javax/net/ServerSocketFactory.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["javax/net/ServerSocketFactory.<init>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.JustReturn}

	ghelpers.MethodSignatures["javax/net/ServerSocketFactory.getDefault()Ljavax/net/ServerSocketFactory;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslServerSocketFactoryGetDefault}

	registerServerSocketFactoryMethods("javax/net/ServerSocketFactory")

	// ---- javax/net/ssl/SSLServerSocketFactory ----
	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocketFactory.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocketFactory.<init>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.JustReturn}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocketFactory.getDefault()Ljavax/net/ServerSocketFactory;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslServerSocketFactoryGetDefault}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocketFactory.getDefaultCipherSuites()[Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetSupportedCipherSuites}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocketFactory.getSupportedCipherSuites()[Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetSupportedCipherSuites}

	registerServerSocketFactoryMethods("javax/net/ssl/SSLServerSocketFactory")

	// ---- javax/net/ssl/SSLServerSocket ----
	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.<init>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslServerSocketInitEmpty}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.<init>(I)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslServerSocketInitPort}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.<init>(II)V"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: sslServerSocketInitPortBacklog}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.<init>(IILjava/net/InetAddress;)V"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: sslServerSocketInitPortBacklogAddr}

	// Cipher suites & protocols
	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.getSupportedCipherSuites()[Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetSupportedCipherSuites}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.getEnabledCipherSuites()[Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslServerSocketGetEnabledCipherSuites}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.setEnabledCipherSuites([Ljava/lang/String;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslServerSocketSetEnabledCipherSuites}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.getSupportedProtocols()[Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetSupportedProtocols}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.getEnabledProtocols()[Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslServerSocketGetEnabledProtocols}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.setEnabledProtocols([Ljava/lang/String;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslServerSocketSetEnabledProtocols}

	// Mode & auth
	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.setNeedClientAuth(Z)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslServerSocketSetNeedClientAuth}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.getNeedClientAuth()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslServerSocketGetNeedClientAuth}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.setWantClientAuth(Z)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslServerSocketSetWantClientAuth}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.getWantClientAuth()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslServerSocketGetWantClientAuth}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.setUseClientMode(Z)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslServerSocketSetUseClientMode}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.getUseClientMode()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslServerSocketGetUseClientMode}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.setEnableSessionCreation(Z)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslServerSocketSetEnableSessionCreation}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.getEnableSessionCreation()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslServerSocketGetEnableSessionCreation}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.getSSLParameters()Ljavax/net/ssl/SSLParameters;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.TrapFunction}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.setSSLParameters(Ljavax/net/ssl/SSLParameters;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: ghelpers.TrapFunction}

	// Inherited java/net/ServerSocket methods
	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.accept()Ljava/net/Socket;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslServerSocketAccept}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.bind(Ljava/net/SocketAddress;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslServerSocketBind}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.bind(Ljava/net/SocketAddress;I)V"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: sslServerSocketBindBacklog}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.close()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslServerSocketClose}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.getChannel()Ljava/nio/channels/ServerSocketChannel;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ReturnNull}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.getInetAddress()Ljava/net/InetAddress;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslServerSocketGetInetAddress}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.getLocalPort()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslServerSocketGetLocalPort}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.getLocalSocketAddress()Ljava/net/SocketAddress;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslServerSocketGetLocalSocketAddress}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.getReceiveBufferSize()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslServerSocketGetReceiveBufferSize}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.getReuseAddress()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslServerSocketGetReuseAddress}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.getSoTimeout()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslServerSocketGetSoTimeout}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.isBound()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslServerSocketIsBound}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.isClosed()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslServerSocketIsClosed}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.setPerformancePreferences(III)V"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: ghelpers.JustReturn}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.setReceiveBufferSize(I)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslServerSocketSetReceiveBufferSize}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.setReuseAddress(Z)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslServerSocketSetReuseAddress}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.setSoTimeout(I)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslServerSocketSetSoTimeout}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslServerSocketToString}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.getOption(Ljava/net/SocketOption;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: ghelpers.TrapFunction}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.setOption(Ljava/net/SocketOption;Ljava/lang/Object;)Ljava/net/ServerSocket;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: ghelpers.TrapFunction}

	ghelpers.MethodSignatures["javax/net/ssl/SSLServerSocket.supportedOptions()Ljava/util/Set;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.TrapFunction}
}

func registerServerSocketFactoryMethods(className string) {
	ghelpers.MethodSignatures[className+".createServerSocket()Ljava/net/ServerSocket;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslServerSocketFactoryCreateEmpty}
	ghelpers.MethodSignatures[className+".createServerSocket(I)Ljava/net/ServerSocket;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslServerSocketFactoryCreatePort}
	ghelpers.MethodSignatures[className+".createServerSocket(II)Ljava/net/ServerSocket;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: sslServerSocketFactoryCreatePortBacklog}
	ghelpers.MethodSignatures[className+".createServerSocket(IILjava/net/InetAddress;)Ljava/net/ServerSocket;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: sslServerSocketFactoryCreatePortBacklogAddr}
}

// ----------------------- SSLContext.getServerSocketFactory -----------------------

func sslContextGetServerSocketFactory(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLContext.getServerSocketFactory: null receiver")
	}
	st, ok := getSSLContextState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "SSLContext is not initialized")
	}
	st.mu.Lock()
	initialized := st.initialized
	cfg := st.tlsConfig
	st.mu.Unlock()
	if !initialized {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "SSLContext is not initialized")
	}
	return newSSLServerSocketFactoryObject(cfg)
}

// ----------------------- SSLServerSocketFactory G-Functions -----------------------

func sslServerSocketFactoryGetDefault([]any) any {
	ctx := sslContextGetDefault(nil).(*object.Object)
	return sslContextGetServerSocketFactory([]any{ctx})
}

func sslServerSocketFactoryCreateEmpty(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLServerSocketFactory.createServerSocket: null receiver")
	}
	cfg := getSSLServerSocketFactoryConfig(params[0].(*object.Object))
	return makeSSLServerSocketObject(cfg)
}

func sslServerSocketFactoryCreatePort(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLServerSocketFactory.createServerSocket: null receiver")
	}
	return sslServerSocketFactoryCreatePortBacklogAddr([]any{params[0], params[1], int64(50), object.Null})
}

func sslServerSocketFactoryCreatePortBacklog(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLServerSocketFactory.createServerSocket: null receiver")
	}
	return sslServerSocketFactoryCreatePortBacklogAddr([]any{params[0], params[1], params[2], object.Null})
}

func sslServerSocketFactoryCreatePortBacklogAddr(params []any) any {
	if len(params) < 4 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLServerSocketFactory.createServerSocket: null receiver")
	}
	cfg := getSSLServerSocketFactoryConfig(params[0].(*object.Object))
	sockObj := makeSSLServerSocketObject(cfg)
	if res := sslServerSocketBindPortBacklogAddr(sockObj, params[1], params[2], params[3]); res != nil {
		return res
	}
	return sockObj
}

// ----------------------- SSLServerSocket Constructors -----------------------

func sslServerSocketInitEmpty(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLServerSocket.<init>: null receiver")
	}
	_ = getOrInitSSLServerSocketState(params[0].(*object.Object))
	return nil
}

func sslServerSocketInitPort(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLServerSocket.<init>: null receiver")
	}
	return sslServerSocketBindPortBacklogAddr(params[0].(*object.Object), params[1], int64(50), object.Null)
}

func sslServerSocketInitPortBacklog(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLServerSocket.<init>: null receiver")
	}
	return sslServerSocketBindPortBacklogAddr(params[0].(*object.Object), params[1], params[2], object.Null)
}

func sslServerSocketInitPortBacklogAddr(params []any) any {
	if len(params) < 4 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLServerSocket.<init>: null receiver")
	}
	return sslServerSocketBindPortBacklogAddr(params[0].(*object.Object), params[1], params[2], params[3])
}

func sslServerSocketBindPortBacklogAddr(self *object.Object, portParam, backlogParam, bindAddrParam any) any {
	port, _ := ghelpers.GetInt64Val(portParam)
	if port < 0 || port > 0xFFFF {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("port out of range:%d", port))
	}
	backlog, _ := ghelpers.GetInt64Val(backlogParam)
	if backlog < 1 {
		backlog = 50
	}
	var bindAddr *object.Object
	if bindAddrParam != nil && !object.IsNull(bindAddrParam) {
		var ok bool
		bindAddr, ok = bindAddrParam.(*object.Object)
		if !ok {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "SSLServerSocket: invalid bindAddr")
		}
	} else {
		bindAddr = javaNet.MakeWildcardInetAddress()
	}
	_ = getOrInitSSLServerSocketState(self)
	endpoint := javaNet.MakeInetSocketAddressObject(bindAddr, "", port)
	return sslServerSocketBindBacklog([]any{self, endpoint, backlog})
}

// ----------------------- ServerSocket Lifecycle Methods -----------------------

func sslServerSocketBind(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "SSLServerSocket.bind: missing endpoint")
	}
	return sslServerSocketBindBacklog([]any{params[0], params[1], int64(50)})
}

func sslServerSocketBindBacklog(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLServerSocket.bind: null receiver")
	}
	self := params[0].(*object.Object)
	st := getOrInitSSLServerSocketState(self)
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
		addr = javaNet.MakeWildcardInetAddress()
		port = 0
	} else {
		epObj, ok := params[1].(*object.Object)
		if !ok {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Unsupported address type")
		}
		var hostname string
		addr, hostname, port, ok = javaNet.ExtractInetSocketAddressInfo(epObj)
		if !ok {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Unsupported address type")
		}
		if addr == nil || object.IsNull(addr) {
			return ghelpers.GetGErrBlk(excNames.SocketException, fmt.Sprintf("Unresolved address: %s", hostname))
		}
	}

	_, ip, ok := javaNet.ExtractInetAddressInfo(addr)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Invalid bind address")
	}

	listenAddr := net.JoinHostPort(ip.String(), fmt.Sprintf("%d", port))
	listener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.BindException, err.Error())
	}

	st.listener = listener
	st.bound = true
	_, boundPort := netAddrToJavaInetAndPort(listener.Addr())
	st.localAddr = addr
	st.localPort = boundPort
	return nil
}

func sslServerSocketAccept(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLServerSocket.accept: null receiver")
	}
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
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
	cfg := st.tlsConfig.Clone()
	useClientMode := st.useClientMode
	needClientAuth := st.needClientAuth
	wantClientAuth := st.wantClientAuth
	enableSessionCreate := st.enableSessionCreate
	enabledProtocols := append([]string(nil), st.enabledProtocols...)
	enabledCipherSuites := append([]string(nil), st.enabledCipherSuites...)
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
		return ghelpers.GetGErrBlk(excNames.SocketException, err.Error())
	}

	return makeAcceptedSSLSocketObject(
		conn,
		cfg,
		useClientMode,
		needClientAuth,
		wantClientAuth,
		enableSessionCreate,
		enabledProtocols,
		enabledCipherSuites,
	)
}

func sslServerSocketClose(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return nil
	}
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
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

func sslServerSocketGetInetAddress(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return object.Null
	}
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.bound || st.localAddr == nil {
		return object.Null
	}
	return st.localAddr
}

func sslServerSocketGetLocalPort(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return int64(-1)
	}
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.bound {
		return int64(-1)
	}
	return int64(st.localPort)
}

func sslServerSocketGetLocalSocketAddress(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return object.Null
	}
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.bound || st.localAddr == nil {
		return object.Null
	}
	return javaNet.MakeInetSocketAddressObject(st.localAddr, "", int64(st.localPort))
}

func sslServerSocketIsBound(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	bound := st.bound
	st.mu.Unlock()
	if bound {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func sslServerSocketIsClosed(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolTrue
	}
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	closed := st.closed
	st.mu.Unlock()
	if closed {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func sslServerSocketSetSoTimeout(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLServerSocket.setSoTimeout: null receiver")
	}
	timeout, _ := ghelpers.GetInt64Val(params[1])
	if timeout < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "timeout can't be negative")
	}
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	st.soTimeoutMs = int(timeout)
	return nil
}

func sslServerSocketGetSoTimeout(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return int64(0)
	}
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	return int64(st.soTimeoutMs)
}

func sslServerSocketSetReuseAddress(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLServerSocket.setReuseAddress: null receiver")
	}
	v, _ := ghelpers.GetInt64Val(params[1])
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	st.reuseAddress = v != 0
	return nil
}

func sslServerSocketGetReuseAddress(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	if st.reuseAddress {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func sslServerSocketSetReceiveBufferSize(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLServerSocket.setReceiveBufferSize: null receiver")
	}
	size, _ := ghelpers.GetInt64Val(params[1])
	if size <= 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "negative receive size")
	}
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	st.recvBufSize = int(size)
	return nil
}

func sslServerSocketGetReceiveBufferSize(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return int64(0)
	}
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	return int64(st.recvBufSize)
}

func sslServerSocketToString(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return object.StringObjectFromGoString("SSLServerSocket[unbound]")
	}
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.bound {
		return object.StringObjectFromGoString("SSLServerSocket[unbound]")
	}
	addrStr := "0.0.0.0/0.0.0.0"
	if st.localAddr != nil {
		if hn, ip, ok := javaNet.ExtractInetAddressInfo(st.localAddr); ok && ip != nil {
			addrStr = fmt.Sprintf("%s/%s", hn, ip.String())
		}
	}
	return object.StringObjectFromGoString(fmt.Sprintf("SSLServerSocket[addr=%s,localport=%d]", addrStr, st.localPort))
}

// ----------------------- SSLServerSocket TLS Configuration Methods -----------------------

func sslServerSocketGetEnabledCipherSuites(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLServerSocket.getEnabledCipherSuites: null receiver")
	}
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	suites := append([]string(nil), st.enabledCipherSuites...)
	st.mu.Unlock()
	return stringSliceToJavaStringArray(suites)
}

func sslServerSocketSetEnabledCipherSuites(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLServerSocket.setEnabledCipherSuites: null receiver")
	}
	suites, ok := javaStringArrayToGoSlice(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "suites cannot be null")
	}
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	st.enabledCipherSuites = suites
	st.mu.Unlock()
	return nil
}

func sslServerSocketGetEnabledProtocols(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLServerSocket.getEnabledProtocols: null receiver")
	}
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	protos := append([]string(nil), st.enabledProtocols...)
	st.mu.Unlock()
	return stringSliceToJavaStringArray(protos)
}

func sslServerSocketSetEnabledProtocols(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLServerSocket.setEnabledProtocols: null receiver")
	}
	protos, ok := javaStringArrayToGoSlice(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "protocols cannot be null")
	}
	var minVer uint16 = tls.VersionTLS13
	var maxVer uint16 = tls.VersionTLS10
	for _, p := range protos {
		var v uint16
		switch p {
		case "TLSv1.3":
			v = tls.VersionTLS13
		case "TLSv1.2":
			v = tls.VersionTLS12
		case "TLSv1.1":
			v = tls.VersionTLS11
		case "TLSv1":
			v = tls.VersionTLS10
		default:
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("Unsupported protocol: %s", p))
		}
		if v < minVer {
			minVer = v
		}
		if v > maxVer {
			maxVer = v
		}
	}
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	st.enabledProtocols = protos
	if len(protos) > 0 && st.tlsConfig != nil {
		st.tlsConfig.MinVersion = minVer
		st.tlsConfig.MaxVersion = maxVer
	}
	st.mu.Unlock()
	return nil
}

func sslServerSocketSetNeedClientAuth(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLServerSocket.setNeedClientAuth: null receiver")
	}
	v, _ := ghelpers.GetInt64Val(params[1])
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	st.needClientAuth = v != 0
	if st.needClientAuth {
		st.wantClientAuth = false
	}
	st.mu.Unlock()
	return nil
}

func sslServerSocketGetNeedClientAuth(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	v := st.needClientAuth
	st.mu.Unlock()
	if v {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func sslServerSocketSetWantClientAuth(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLServerSocket.setWantClientAuth: null receiver")
	}
	v, _ := ghelpers.GetInt64Val(params[1])
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	st.wantClientAuth = v != 0
	if st.wantClientAuth {
		st.needClientAuth = false
	}
	st.mu.Unlock()
	return nil
}

func sslServerSocketGetWantClientAuth(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	v := st.wantClientAuth
	st.mu.Unlock()
	if v {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func sslServerSocketSetUseClientMode(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLServerSocket.setUseClientMode: null receiver")
	}
	v, _ := ghelpers.GetInt64Val(params[1])
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	st.useClientMode = v != 0
	st.mu.Unlock()
	return nil
}

func sslServerSocketGetUseClientMode(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	v := st.useClientMode
	st.mu.Unlock()
	if v {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func sslServerSocketSetEnableSessionCreation(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLServerSocket.setEnableSessionCreation: null receiver")
	}
	v, _ := ghelpers.GetInt64Val(params[1])
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	st.enableSessionCreate = v != 0
	st.mu.Unlock()
	return nil
}

func sslServerSocketGetEnableSessionCreation(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	st := getOrInitSSLServerSocketState(params[0].(*object.Object))
	st.mu.Lock()
	v := st.enableSessionCreate
	st.mu.Unlock()
	if v {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}
