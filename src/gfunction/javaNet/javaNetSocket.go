/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by  the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaNet

import (
	"errors"
	"fmt"
	"io"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
	"net"
	"strings"
	"sync"
	"time"
)

const (
	socketClassName             = "java/net/Socket"
	socketInputStreamClassName  = "java/net/Socket$SocketInputStream"
	socketOutputStreamClassName = "java/net/Socket$SocketOutputStream"
	socketStateFieldName        = "socketState"
)

type socketState struct {
	mu             sync.Mutex
	conn           net.Conn
	bound          bool
	connected      bool
	closed         bool
	inputShutdown  bool
	outputShutdown bool

	localAddr  *object.Object
	localPort  int
	remoteAddr *object.Object
	remotePort int

	soTimeoutMs  int
	tcpNoDelay   bool
	keepAlive    bool
	reuseAddress bool
	oobInline    bool
	soLinger     int
	sendBufSize  int
	recvBufSize  int
	trafficClass int

	inStream  *object.Object
	outStream *object.Object
}

func newSocketState() *socketState {
	return &socketState{
		localPort:   -1,
		soLinger:    -1,
		sendBufSize: 65536,
		recvBufSize: 65536,
	}
}

func Load_Net_Socket() {

	ghelpers.MethodSignatures["java/net/Socket.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/net/Socket.<init>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketInitEmpty,
		}

	ghelpers.MethodSignatures["java/net/Socket.<init>(Ljava/lang/String;I)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  socketInitHostPort,
		}

	ghelpers.MethodSignatures["java/net/Socket.<init>(Ljava/net/InetAddress;I)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  socketInitAddrPort,
		}

	ghelpers.MethodSignatures["java/net/Socket.<init>(Ljava/lang/String;ILjava/net/InetAddress;I)V"] =
		ghelpers.GMeth{
			ParamSlots: 4,
			GFunction:  socketInitHostPortLocal,
		}

	ghelpers.MethodSignatures["java/net/Socket.<init>(Ljava/net/InetAddress;ILjava/net/InetAddress;I)V"] =
		ghelpers.GMeth{
			ParamSlots: 4,
			GFunction:  socketInitAddrPortLocal,
		}

	ghelpers.MethodSignatures["java/net/Socket.<init>(Ljava/net/Proxy;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  socketInitProxy,
		}

	ghelpers.MethodSignatures["java/net/Socket.bind(Ljava/net/SocketAddress;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  socketBind,
		}

	ghelpers.MethodSignatures["java/net/Socket.close()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketClose,
		}

	ghelpers.MethodSignatures["java/net/Socket.connect(Ljava/net/SocketAddress;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  socketConnect,
		}

	ghelpers.MethodSignatures["java/net/Socket.connect(Ljava/net/SocketAddress;I)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  socketConnectTimeout,
		}

	ghelpers.MethodSignatures["java/net/Socket.getChannel()Ljava/nio/channels/SocketChannel;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ReturnNull,
		}

	ghelpers.MethodSignatures["java/net/Socket.getInetAddress()Ljava/net/InetAddress;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketGetInetAddress,
		}

	ghelpers.MethodSignatures["java/net/Socket.getInputStream()Ljava/io/InputStream;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketGetInputStream,
		}

	ghelpers.MethodSignatures["java/net/Socket.getKeepAlive()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketGetKeepAlive,
		}

	ghelpers.MethodSignatures["java/net/Socket.getLocalAddress()Ljava/net/InetAddress;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketGetLocalAddress,
		}

	ghelpers.MethodSignatures["java/net/Socket.getLocalPort()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketGetLocalPort,
		}

	ghelpers.MethodSignatures["java/net/Socket.getLocalSocketAddress()Ljava/net/SocketAddress;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketGetLocalSocketAddress,
		}

	ghelpers.MethodSignatures["java/net/Socket.getOOBInline()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketGetOOBInline,
		}

	ghelpers.MethodSignatures["java/net/Socket.getOutputStream()Ljava/io/OutputStream;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketGetOutputStream,
		}

	ghelpers.MethodSignatures["java/net/Socket.getPort()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketGetPort,
		}

	ghelpers.MethodSignatures["java/net/Socket.getReceiveBufferSize()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketGetReceiveBufferSize,
		}

	ghelpers.MethodSignatures["java/net/Socket.getRemoteSocketAddress()Ljava/net/SocketAddress;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketGetRemoteSocketAddress,
		}

	ghelpers.MethodSignatures["java/net/Socket.getReuseAddress()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketGetReuseAddress,
		}

	ghelpers.MethodSignatures["java/net/Socket.getSendBufferSize()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketGetSendBufferSize,
		}

	ghelpers.MethodSignatures["java/net/Socket.getSoLinger()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketGetSoLinger,
		}

	ghelpers.MethodSignatures["java/net/Socket.getSoTimeout()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketGetSoTimeout,
		}

	ghelpers.MethodSignatures["java/net/Socket.getTcpNoDelay()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketGetTcpNoDelay,
		}

	ghelpers.MethodSignatures["java/net/Socket.getTrafficClass()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketGetTrafficClass,
		}

	ghelpers.MethodSignatures["java/net/Socket.isBound()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketIsBound,
		}

	ghelpers.MethodSignatures["java/net/Socket.isClosed()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketIsClosed,
		}

	ghelpers.MethodSignatures["java/net/Socket.isConnected()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketIsConnected,
		}

	ghelpers.MethodSignatures["java/net/Socket.isInputShutdown()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketIsInputShutdown,
		}

	ghelpers.MethodSignatures["java/net/Socket.isOutputShutdown()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketIsOutputShutdown,
		}

	ghelpers.MethodSignatures["java/net/Socket.sendUrgentData(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/net/Socket.setKeepAlive(Z)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  socketSetKeepAlive,
		}

	ghelpers.MethodSignatures["java/net/Socket.setOOBInline(Z)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  socketSetOOBInline,
		}

	ghelpers.MethodSignatures["java/net/Socket.setPerformancePreferences(III)V"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  ghelpers.JustReturn,
		}

	ghelpers.MethodSignatures["java/net/Socket.setReceiveBufferSize(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  socketSetReceiveBufferSize,
		}

	ghelpers.MethodSignatures["java/net/Socket.setReuseAddress(Z)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  socketSetReuseAddress,
		}

	ghelpers.MethodSignatures["java/net/Socket.setSendBufferSize(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  socketSetSendBufferSize,
		}

	ghelpers.MethodSignatures["java/net/Socket.setSocketImplFactory(Ljava/net/SocketImplFactory;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/net/Socket.setSoLinger(ZI)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  socketSetSoLinger,
		}

	ghelpers.MethodSignatures["java/net/Socket.setSoTimeout(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  socketSetSoTimeout,
		}

	ghelpers.MethodSignatures["java/net/Socket.setTcpNoDelay(Z)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  socketSetTcpNoDelay,
		}

	ghelpers.MethodSignatures["java/net/Socket.setTrafficClass(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  socketSetTrafficClass,
		}

	ghelpers.MethodSignatures["java/net/Socket.getOption(Ljava/net/SocketOption;)Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/net/Socket.setOption(Ljava/net/SocketOption;Ljava/lang/Object;)Ljava/net/Socket;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/net/Socket.supportedOptions()Ljava/util/Set;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/net/Socket.shutdownInput()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketShutdownInput,
		}

	ghelpers.MethodSignatures["java/net/Socket.shutdownOutput()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketShutdownOutput,
		}

	ghelpers.MethodSignatures["java/net/Socket.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  socketToString,
		}

	// java/net/Socket$SocketInputStream
	ghelpers.MethodSignatures["java/net/Socket$SocketInputStream.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}
	ghelpers.MethodSignatures["java/net/Socket$SocketInputStream.read()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: socketInputStreamReadByte}
	ghelpers.MethodSignatures["java/net/Socket$SocketInputStream.read([B)I"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: socketInputStreamReadBytes}
	ghelpers.MethodSignatures["java/net/Socket$SocketInputStream.read([BII)I"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: socketInputStreamReadRange}
	ghelpers.MethodSignatures["java/net/Socket$SocketInputStream.available()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: socketInputStreamAvailable}
	ghelpers.MethodSignatures["java/net/Socket$SocketInputStream.skip(J)J"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: socketInputStreamSkip}
	ghelpers.MethodSignatures["java/net/Socket$SocketInputStream.mark(I)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: ghelpers.JustReturn}
	ghelpers.MethodSignatures["java/net/Socket$SocketInputStream.markSupported()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ReturnFalse}
	ghelpers.MethodSignatures["java/net/Socket$SocketInputStream.reset()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: socketInputStreamReset}
	ghelpers.MethodSignatures["java/net/Socket$SocketInputStream.close()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: socketStreamClose}

	// java/net/Socket$SocketOutputStream
	ghelpers.MethodSignatures["java/net/Socket$SocketOutputStream.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}
	ghelpers.MethodSignatures["java/net/Socket$SocketOutputStream.write(I)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: socketOutputStreamWriteByte}
	ghelpers.MethodSignatures["java/net/Socket$SocketOutputStream.write([B)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: socketOutputStreamWriteBytes}
	ghelpers.MethodSignatures["java/net/Socket$SocketOutputStream.write([BII)V"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: socketOutputStreamWriteRange}
	ghelpers.MethodSignatures["java/net/Socket$SocketOutputStream.flush()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.JustReturn}
	ghelpers.MethodSignatures["java/net/Socket$SocketOutputStream.close()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: socketStreamClose}
}

func isConnectionRefused(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "connection refused") ||
		strings.Contains(msg, "actively refused")
}

func isAddressInUse(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "address already in use") ||
		strings.Contains(msg, "only one usage of each socket address") ||
		strings.Contains(msg, "cannot assign requested address")
}

func isNoRouteToHost(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "no route to host") ||
		strings.Contains(msg, "network is unreachable") ||
		strings.Contains(msg, "host is unreachable")
}

func classifyNetError(err error, defaultExc int) *ghelpers.GErrBlk {
	if err == nil {
		return nil
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return ghelpers.GetGErrBlk(excNames.SocketTimeoutException, err.Error())
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return ghelpers.GetGErrBlk(excNames.UnknownHostException, err.Error())
	}
	if isConnectionRefused(err) {
		return ghelpers.GetGErrBlk(excNames.ConnectException, err.Error())
	}
	if isAddressInUse(err) {
		return ghelpers.GetGErrBlk(excNames.BindException, err.Error())
	}
	if isNoRouteToHost(err) {
		return ghelpers.GetGErrBlk(excNames.NoRouteToHostException, err.Error())
	}
	if errors.Is(err, net.ErrClosed) {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket closed")
	}
	return ghelpers.GetGErrBlk(defaultExc, err.Error())
}

func getOrInitSocketState(self *object.Object) *socketState {
	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	if fld, ok := self.FieldTable[socketStateFieldName]; ok {
		if st, ok := fld.Fvalue.(*socketState); ok && st != nil {
			return st
		}
	}
	st := newSocketState()
	self.FieldTable[socketStateFieldName] = object.Field{Ftype: types.Ref, Fvalue: st}
	return st
}

func makeConnectedSocketObject(conn net.Conn) *object.Object {
	className := socketClassName
	obj := object.MakeEmptyObjectWithClassName(&className)
	st := newSocketState()
	st.conn = conn
	st.bound = true
	st.connected = true
	st.localAddr, st.localPort = netAddrToInetAndPort(conn.LocalAddr())
	st.remoteAddr, st.remotePort = netAddrToInetAndPort(conn.RemoteAddr())
	obj.FieldTable[socketStateFieldName] = object.Field{Ftype: types.Ref, Fvalue: st}
	return obj
}

func applySocketOptionsLocked(st *socketState) {
	tcpConn, ok := st.conn.(*net.TCPConn)
	if !ok || tcpConn == nil {
		return
	}
	_ = tcpConn.SetNoDelay(st.tcpNoDelay)
	_ = tcpConn.SetKeepAlive(st.keepAlive)
	if st.soLinger >= 0 {
		_ = tcpConn.SetLinger(st.soLinger)
	}
	if st.sendBufSize > 0 {
		_ = tcpConn.SetWriteBuffer(st.sendBufSize)
	}
	if st.recvBufSize > 0 {
		_ = tcpConn.SetReadBuffer(st.recvBufSize)
	}
}

func socketInitEmpty(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.<init>: null receiver")
	}
	self := params[0].(*object.Object)
	_ = getOrInitSocketState(self)
	return nil
}

func socketInitProxy(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.<init>: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Invalid Proxy")
	}
	self := params[0].(*object.Object)
	_ = getOrInitSocketState(self)
	return nil
}

func socketInitHostPort(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.<init>: null receiver")
	}
	self := params[0].(*object.Object)
	_ = getOrInitSocketState(self)
	port, _ := ghelpers.GetInt64Val(params[2])
	if errBlk := validatePort(port); errBlk != nil {
		return errBlk
	}
	var host string
	if params[1] != nil && !object.IsNull(params[1]) {
		hostObj, ok := params[1].(*object.Object)
		if !ok {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Socket.<init>: invalid host")
		}
		host = object.GoStringFromStringObject(hostObj)
	}
	addrs, errBlk := resolveHostToInetAddresses(host)
	if errBlk != nil {
		return errBlk
	}
	endpoint := makeInetSocketAddressObject(addrs[0], "", port)
	return socketConnectTimeout([]any{self, endpoint, int64(0)})
}

func socketInitAddrPort(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.<init>: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.<init>: null InetAddress")
	}
	self := params[0].(*object.Object)
	_ = getOrInitSocketState(self)
	port, _ := ghelpers.GetInt64Val(params[2])
	if errBlk := validatePort(port); errBlk != nil {
		return errBlk
	}
	addrObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Socket.<init>: invalid InetAddress")
	}
	endpoint := makeInetSocketAddressObject(addrObj, "", port)
	return socketConnectTimeout([]any{self, endpoint, int64(0)})
}

func socketInitHostPortLocal(params []any) any {
	if len(params) < 5 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.<init>: null receiver")
	}
	self := params[0].(*object.Object)
	_ = getOrInitSocketState(self)
	port, _ := ghelpers.GetInt64Val(params[2])
	if errBlk := validatePort(port); errBlk != nil {
		return errBlk
	}
	localPort, _ := ghelpers.GetInt64Val(params[4])
	if errBlk := validatePort(localPort); errBlk != nil {
		return errBlk
	}
	var host string
	if params[1] != nil && !object.IsNull(params[1]) {
		hostObj, ok := params[1].(*object.Object)
		if !ok {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Socket.<init>: invalid host")
		}
		host = object.GoStringFromStringObject(hostObj)
	}
	addrs, errBlk := resolveHostToInetAddresses(host)
	if errBlk != nil {
		return errBlk
	}
	var localAddr *object.Object
	if params[3] != nil && !object.IsNull(params[3]) {
		localAddr, _ = params[3].(*object.Object)
	}
	if localAddr == nil {
		localAddr = makeWildcardInetAddress()
	}
	bindAddr := makeInetSocketAddressObject(localAddr, "", localPort)
	if res := socketBind([]any{self, bindAddr}); res != nil {
		return res
	}
	endpoint := makeInetSocketAddressObject(addrs[0], "", port)
	return socketConnectTimeout([]any{self, endpoint, int64(0)})
}

func socketInitAddrPortLocal(params []any) any {
	if len(params) < 5 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.<init>: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.<init>: null InetAddress")
	}
	self := params[0].(*object.Object)
	_ = getOrInitSocketState(self)
	port, _ := ghelpers.GetInt64Val(params[2])
	if errBlk := validatePort(port); errBlk != nil {
		return errBlk
	}
	localPort, _ := ghelpers.GetInt64Val(params[4])
	if errBlk := validatePort(localPort); errBlk != nil {
		return errBlk
	}
	var localAddr *object.Object
	if params[3] != nil && !object.IsNull(params[3]) {
		localAddr, _ = params[3].(*object.Object)
	}
	if localAddr == nil {
		localAddr = makeWildcardInetAddress()
	}
	bindAddr := makeInetSocketAddressObject(localAddr, "", localPort)
	if res := socketBind([]any{self, bindAddr}); res != nil {
		return res
  }
  endpoint := makeInetSocketAddressObject(params[1].(*object.Object), "", port)
  return socketConnectTimeout([]any{self, endpoint, int64(0)})
}

func socketBind(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.bind: null receiver")
	}
	self := params[0].(*object.Object)
  st := getOrInitSocketState(self)
	st.mu.Lock()
	defer st.mu.Unlock()

	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
  if st.bound {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Already bound")
	}

	if params[1] == nil || object.IsNull(params[1]) {
		st.localAddr = makeWildcardInetAddress()
		st.localPort = 0
		st.bound = true
		return nil
	}
	epObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Unsupported address type")
	}
	addr, _, port, ok := extractInetSocketAddress(epObj)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Unsupported address type")
	}
	if addr == nil || object.IsNull(addr) {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Unresolved address")
	}
	st.localAddr = addr
  st.localPort = int(port)
  st.bound = true
  return nil
}

func socketConnect(params []any) any {
	if len(params) < 2 {
    return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "connect: The address can't be null")
  }
  return socketConnectTimeout([]any{params[0], params[1], int64(0)})
}

func socketConnectTimeout(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.connect: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "connect: The address can't be null")
	}
	timeoutMs, _ := ghelpers.GetInt64Val(params[2])
	if timeoutMs < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "connect: timeout can't be negative")
	}
	epObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Unsupported address type")
	}
	addr, hostname, port, ok := extractInetSocketAddress(epObj)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Unsupported address type")
	}
	if addr == nil || object.IsNull(addr) {
		return ghelpers.GetGErrBlk(excNames.UnknownHostException, hostname)
	}
	_, ip, ok := extractInetAddress(addr)
  if !ok {
		return ghelpers.GetGErrBlk(excNames.UnknownHostException, hostname)
	}

	self := params[0].(*object.Object)
	st := getOrInitSocketState(self)

	st.mu.Lock()
	if st.closed {
		st.mu.Unlock()
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	if st.connected {
		st.mu.Unlock()
		return ghelpers.GetGErrBlk(excNames.SocketException, "already connected")
	}
	var dialer net.Dialer
	if timeoutMs > 0 {
		dialer.Timeout = time.Duration(timeoutMs) * time.Millisecond
	}
	if st.bound && st.localAddr != nil {
		if _, lip, ok := extractInetAddress(st.localAddr); ok {
			dialer.LocalAddr = &net.TCPAddr{IP: lip, Port: st.localPort}
    }
	}
	st.mu.Unlock()

	target := net.JoinHostPort(ip.String(), fmt.Sprintf("%d", port))
	conn, err := dialer.Dial("tcp", target)
  if err != nil {
		return classifyNetError(err, excNames.SocketException)
	}

	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		_ = conn.Close()
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	st.conn = conn
	st.connected = true
	st.bound = true
	st.localAddr, st.localPort = netAddrToInetAndPort(conn.LocalAddr())
	st.remoteAddr = addr
  st.remotePort = int(port)
  applySocketOptionsLocked(st)
  return nil
}

func socketClose(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return nil
	}
	self := params[0].(*object.Object)
	st := getOrInitSocketState(self)
	st.mu.Lock()
	if st.closed {
		st.mu.Unlock()
		return nil
	}
  st.closed = true
	conn := st.conn
	st.mu.Unlock()

	if conn != nil {
		if err := conn.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			return ghelpers.GetGErrBlk(excNames.IOException, err.Error())
    }
  }
  return nil
}

func socketShutdownInput(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.shutdownInput: null receiver")
	}
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	if !st.connected {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is not connected")
	}
	if st.inputShutdown {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket input is already shutdown")
	}
	if tcpConn, ok := st.conn.(*net.TCPConn); ok && tcpConn != nil {
		if err := tcpConn.CloseRead(); err != nil && !errors.Is(err, net.ErrClosed) {
			return classifyNetError(err, excNames.SocketException)
		}
  }
  st.inputShutdown = true
  return nil
}

func socketShutdownOutput(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.shutdownOutput: null receiver")
	}
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	if !st.connected {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is not connected")
	}
	if st.outputShutdown {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket output is already shutdown")
	}
	if tcpConn, ok := st.conn.(*net.TCPConn); ok && tcpConn != nil {
		if err := tcpConn.CloseWrite(); err != nil && !errors.Is(err, net.ErrClosed) {
			return classifyNetError(err, excNames.SocketException)
		}
  }
  st.outputShutdown = true
  return nil
}

func socketGetInputStream(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.getInputStream: null receiver")
	}
	self := params[0].(*object.Object)
	st := getOrInitSocketState(self)
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	if !st.connected {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is not connected")
	}
	if st.inputShutdown {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket input is shutdown")
	}
	if st.inStream == nil {
		cls := socketInputStreamClassName
		inObj := object.MakeEmptyObjectWithClassName(&cls)
		inObj.FieldTable["socket"] = object.Field{Ftype: "Ljava/net/Socket;", Fvalue: self}
		inObj.FieldTable[socketStateFieldName] = object.Field{Ftype: types.Ref, Fvalue: st}
    st.inStream = inObj
  }
  return st.inStream
}

func socketGetOutputStream(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.getOutputStream: null receiver")
	}
	self := params[0].(*object.Object)
	st := getOrInitSocketState(self)
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	if !st.connected {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is not connected")
	}
	if st.outputShutdown {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket output is shutdown")
	}
	if st.outStream == nil {
		cls := socketOutputStreamClassName
		outObj := object.MakeEmptyObjectWithClassName(&cls)
		outObj.FieldTable["socket"] = object.Field{Ftype: "Ljava/net/Socket;", Fvalue: self}
		outObj.FieldTable[socketStateFieldName] = object.Field{Ftype: types.Ref, Fvalue: st}
    st.outStream = outObj
  }
  return st.outStream
}

func socketGetInetAddress(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return object.Null
	}
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.connected || st.remoteAddr == nil {
    return object.Null
  }
  return st.remoteAddr
}

func socketGetLocalAddress(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return makeWildcardInetAddress()
	}
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.bound || st.localAddr == nil {
    return makeWildcardInetAddress()
  }
  return st.localAddr
}

func socketGetPort(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return int64(0)
	}
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.connected {
    return int64(0)
  }
  return int64(st.remotePort)
}

func socketGetLocalPort(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return int64(-1)
	}
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.bound {
    return int64(-1)
  }
  return int64(st.localPort)
}

func socketGetRemoteSocketAddress(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return object.Null
	}
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.connected || st.remoteAddr == nil {
    return object.Null
  }
  return makeInetSocketAddressObject(st.remoteAddr, "", int64(st.remotePort))
}

func socketGetLocalSocketAddress(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return object.Null
	}
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.bound || st.localAddr == nil {
    return object.Null
  }
  return makeInetSocketAddressObject(st.localAddr, "", int64(st.localPort))
}

func socketIsConnected(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	st := getOrInitSocketState(params[0].(*object.Object))
  st.mu.Lock()
  defer st.mu.Unlock()
  return boolToJava(st.connected)
}

func socketIsBound(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	st := getOrInitSocketState(params[0].(*object.Object))
  st.mu.Lock()
  defer st.mu.Unlock()
  return boolToJava(st.bound)
}

func socketIsClosed(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolTrue
	}
	st := getOrInitSocketState(params[0].(*object.Object))
  st.mu.Lock()
  defer st.mu.Unlock()
  return boolToJava(st.closed)
}

func socketIsInputShutdown(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	st := getOrInitSocketState(params[0].(*object.Object))
  st.mu.Lock()
  defer st.mu.Unlock()
  return boolToJava(st.inputShutdown)
}

func socketIsOutputShutdown(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	st := getOrInitSocketState(params[0].(*object.Object))
  st.mu.Lock()
  defer st.mu.Unlock()
  return boolToJava(st.outputShutdown)
}

func socketSetSoTimeout(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.setSoTimeout: null receiver")
	}
	timeout, _ := ghelpers.GetInt64Val(params[1])
	if timeout < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "timeout can't be negative")
	}
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
  }
  st.soTimeoutMs = int(timeout)
  return nil
}

func socketGetSoTimeout(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.getSoTimeout: null receiver")
	}
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
    return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
  }
  return int64(st.soTimeoutMs)
}

func socketSetTcpNoDelay(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.setTcpNoDelay: null receiver")
	}
	onVal, _ := ghelpers.GetInt64Val(params[1])
	on := onVal != 0
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	st.tcpNoDelay = on
	if tcpConn, ok := st.conn.(*net.TCPConn); ok && tcpConn != nil {
		if err := tcpConn.SetNoDelay(on); err != nil {
			return classifyNetError(err, excNames.SocketException)
    }
  }
  return nil
}

func socketGetTcpNoDelay(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.getTcpNoDelay: null receiver")
	}
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
    return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
  }
  return boolToJava(st.tcpNoDelay)
}

func socketSetKeepAlive(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.setKeepAlive: null receiver")
	}
	onVal, _ := ghelpers.GetInt64Val(params[1])
	on := onVal != 0
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	st.keepAlive = on
	if tcpConn, ok := st.conn.(*net.TCPConn); ok && tcpConn != nil {
		if err := tcpConn.SetKeepAlive(on); err != nil {
			return classifyNetError(err, excNames.SocketException)
    }
  }
  return nil
}

func socketGetKeepAlive(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.getKeepAlive: null receiver")
	}
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
    return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
  }
  return boolToJava(st.keepAlive)
}

func socketSetReuseAddress(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.setReuseAddress: null receiver")
	}
	onVal, _ := ghelpers.GetInt64Val(params[1])
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
  }
  st.reuseAddress = onVal != 0
  return nil
}

func socketGetReuseAddress(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.getReuseAddress: null receiver")
	}
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
    return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
  }
  return boolToJava(st.reuseAddress)
}

func socketSetOOBInline(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.setOOBInline: null receiver")
	}
	onVal, _ := ghelpers.GetInt64Val(params[1])
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
  }
  st.oobInline = onVal != 0
  return nil
}

func socketGetOOBInline(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.getOOBInline: null receiver")
	}
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
    return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
  }
  return boolToJava(st.oobInline)
}

func socketSetSoLinger(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.setSoLinger: null receiver")
	}
	onVal, _ := ghelpers.GetInt64Val(params[1])
	linger, _ := ghelpers.GetInt64Val(params[2])
	on := onVal != 0
	if on && linger < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Invalid value for SO_LINGER")
	}
	if linger > 65535 {
		linger = 65535
	}
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	if on {
		st.soLinger = int(linger)
	} else {
		st.soLinger = -1
	}
	if tcpConn, ok := st.conn.(*net.TCPConn); ok && tcpConn != nil {
		if err := tcpConn.SetLinger(st.soLinger); err != nil {
			return classifyNetError(err, excNames.SocketException)
    }
  }
  return nil
}

func socketGetSoLinger(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.getSoLinger: null receiver")
	}
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
    return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
  }
  return int64(st.soLinger)
}

func socketSetSendBufferSize(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.setSendBufferSize: null receiver")
	}
	size, _ := ghelpers.GetInt64Val(params[1])
	if size <= 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "negative send size")
	}
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	st.sendBufSize = int(size)
	if tcpConn, ok := st.conn.(*net.TCPConn); ok && tcpConn != nil {
    _ = tcpConn.SetWriteBuffer(int(size))
  }
  return nil
}

func socketGetSendBufferSize(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.getSendBufferSize: null receiver")
	}
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
    return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
  }
  return int64(st.sendBufSize)
}

func socketSetReceiveBufferSize(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.setReceiveBufferSize: null receiver")
	}
	size, _ := ghelpers.GetInt64Val(params[1])
	if size <= 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "invalid receive size")
	}
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	st.recvBufSize = int(size)
	if tcpConn, ok := st.conn.(*net.TCPConn); ok && tcpConn != nil {
    _ = tcpConn.SetReadBuffer(int(size))
  }
  return nil
}

func socketGetReceiveBufferSize(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.getReceiveBufferSize: null receiver")
	}
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
    return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
  }
  return int64(st.recvBufSize)
}

func socketSetTrafficClass(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.setTrafficClass: null receiver")
	}
	tc, _ := ghelpers.GetInt64Val(params[1])
	if tc < 0 || tc > 255 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "tc is not in range 0 -- 255")
	}
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
  }
  st.trafficClass = int(tc)
  return nil
}

func socketGetTrafficClass(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Socket.getTrafficClass: null receiver")
	}
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
    return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
  }
  return int64(st.trafficClass)
}

func socketToString(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return object.StringObjectFromGoString("Socket[unconnected]")
	}
	st := getOrInitSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.connected && st.remoteAddr != nil {
		addrStr := object.GoStringFromStringObject(inetAddressToString([]any{st.remoteAddr}).(*object.Object))
    return object.StringObjectFromGoString(fmt.Sprintf("Socket[addr=%s,port=%d,localport=%d]", addrStr, st.remotePort, st.localPort))
  }
  return object.StringObjectFromGoString("Socket[unconnected]")
}

// =========================================================================
// Socket$SocketInputStream & Socket$SocketOutputStream
// =========================================================================

func getStreamSocketState(streamObj *object.Object) (*socketState, *object.Object) {
	if streamObj == nil || object.IsNull(streamObj) || streamObj.FieldTable == nil {
		return nil, nil
	}
	var st *socketState
	if fld, ok := streamObj.FieldTable[socketStateFieldName]; ok {
		st, _ = fld.Fvalue.(*socketState)
	}
	var sockObj *object.Object
	if fld, ok := streamObj.FieldTable["socket"]; ok {
    sockObj, _ = fld.Fvalue.(*object.Object)
  }
  return st, sockObj
}

func socketStreamClose(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return nil
	}
	_, sockObj := getStreamSocketState(params[0].(*object.Object))
	if sockObj != nil {
    return socketClose([]any{sockObj})
  }
  return nil
}

func socketInputStreamReadByte(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SocketInputStream.read: null receiver")
	}
	st, _ := getStreamSocketState(params[0].(*object.Object))
	if st == nil {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket closed")
	}
	st.mu.Lock()
	if st.closed {
		st.mu.Unlock()
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket closed")
	}
	if st.inputShutdown {
		st.mu.Unlock()
		return int64(-1)
	}
  conn := st.conn
	timeoutMs := st.soTimeoutMs
	st.mu.Unlock()

	if conn == nil {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is not connected")
	}
	if timeoutMs > 0 {
		_ = conn.SetReadDeadline(time.Now().Add(time.Duration(timeoutMs) * time.Millisecond))
	} else {
		_ = conn.SetReadDeadline(time.Time{})
	}
	var buf [1]byte
	n, err := conn.Read(buf[:])
	if n > 0 {
		return int64(buf[0])
	}
	if errors.Is(err, io.EOF) {
		return int64(-1)
	}
	if err != nil {
    return classifyNetError(err, excNames.SocketException)
  }
  return int64(-1)
}

func socketInputStreamReadBytes(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SocketInputStream.read: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SocketInputStream.read: null buffer")
	}
	bufObj := params[1].(*object.Object)
	javaBytes, ok := bufObj.FieldTable["value"].Fvalue.([]types.JavaByte)
	if !ok {
    return ghelpers.GetGErrBlk(excNames.NullPointerException, "SocketInputStream.read: byte array lacks value field")
  }
  return socketInputStreamReadRange([]any{params[0], bufObj, int64(0), int64(len(javaBytes))})
}

func socketInputStreamReadRange(params []any) any {
	if len(params) < 4 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SocketInputStream.read: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SocketInputStream.read: null buffer")
	}
	bufObj := params[1].(*object.Object)
	javaBytes, ok := bufObj.FieldTable["value"].Fvalue.([]types.JavaByte)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SocketInputStream.read: byte array lacks value field")
	}
	off, _ := ghelpers.GetInt64Val(params[2])
	length, _ := ghelpers.GetInt64Val(params[3])
	if off < 0 || length < 0 || length > int64(len(javaBytes))-off {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException,
			fmt.Sprintf("SocketInputStream.read: off=%d, len=%d, array len=%d", off, length, len(javaBytes)))
	}
	st, _ := getStreamSocketState(params[0].(*object.Object))
	if st == nil {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket closed")
	}
	st.mu.Lock()
	if st.closed {
		st.mu.Unlock()
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket closed")
	}
	if st.inputShutdown {
		st.mu.Unlock()
		return int64(-1)
	}
	if length == 0 {
		st.mu.Unlock()
		return int64(0)
	}
  conn := st.conn
	timeoutMs := st.soTimeoutMs
	st.mu.Unlock()

	if conn == nil {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is not connected")
	}
	if timeoutMs > 0 {
		_ = conn.SetReadDeadline(time.Now().Add(time.Duration(timeoutMs) * time.Millisecond))
  } else {
		_ = conn.SetReadDeadline(time.Time{})
	}

	tmp := make([]byte, length)
	n, err := conn.Read(tmp)
	if n > 0 {
		for i := 0; i < n; i++ {
			javaBytes[off+int64(i)] = types.JavaByte(tmp[i])
		}
		return int64(n)
	}
	if errors.Is(err, io.EOF) {
		return int64(-1)
	}
	if err != nil {
    return classifyNetError(err, excNames.SocketException)
  }
  return int64(-1)
}

func socketInputStreamAvailable(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SocketInputStream.available: null receiver")
	}
	st, _ := getStreamSocketState(params[0].(*object.Object))
	if st == nil {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket closed")
	}
	st.mu.Lock()
	closed := st.closed
	st.mu.Unlock()
	if closed {
    return ghelpers.GetGErrBlk(excNames.SocketException, "Socket closed")
  }
  return int64(0)
}

func socketInputStreamSkip(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SocketInputStream.skip: null receiver")
	}
	n, _ := ghelpers.GetInt64Val(params[1])
	if n <= 0 {
		return int64(0)
	}
	chunkSize := n
	if chunkSize > 2048 {
		chunkSize = 2048
	}
	bufObj := object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, make([]types.JavaByte, chunkSize))
	var skipped int64
	for skipped < n {
		toRead := n - skipped
		if toRead > chunkSize {
			toRead = chunkSize
		}
		res := socketInputStreamReadRange([]any{params[0], bufObj, int64(0), toRead})
		if errBlk, ok := res.(*ghelpers.GErrBlk); ok {
			if skipped > 0 {
				return skipped
			}
			return errBlk
		}
		r, _ := ghelpers.GetInt64Val(res)
		if r <= 0 {
			break
		}
    skipped += r
  }
  return skipped
}

func socketInputStreamReset([]any) any {
  return ghelpers.GetGErrBlk(excNames.IOException, "mark/reset not supported")
}

func socketOutputStreamWriteByte(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SocketOutputStream.write: null receiver")
	}
	b, _ := ghelpers.GetInt64Val(params[1])
	st, _ := getStreamSocketState(params[0].(*object.Object))
	if st == nil {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket closed")
	}
	st.mu.Lock()
	if st.closed {
		st.mu.Unlock()
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket closed")
	}
	if st.outputShutdown {
		st.mu.Unlock()
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket output is shutdown")
  }
	conn := st.conn
	st.mu.Unlock()

	if conn == nil {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is not connected")
	}
	if _, err := conn.Write([]byte{byte(b & 0xFF)}); err != nil {
    return classifyNetError(err, excNames.SocketException)
  }
  return nil
}

func socketOutputStreamWriteBytes(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SocketOutputStream.write: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SocketOutputStream.write: null buffer")
	}
	bufObj := params[1].(*object.Object)
	javaBytes, ok := bufObj.FieldTable["value"].Fvalue.([]types.JavaByte)
	if !ok {
    return ghelpers.GetGErrBlk(excNames.NullPointerException, "SocketOutputStream.write: byte array lacks value field")
  }
  return socketOutputStreamWriteRange([]any{params[0], bufObj, int64(0), int64(len(javaBytes))})
}

func socketOutputStreamWriteRange(params []any) any {
	if len(params) < 4 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SocketOutputStream.write: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SocketOutputStream.write: null buffer")
	}
	bufObj := params[1].(*object.Object)
	javaBytes, ok := bufObj.FieldTable["value"].Fvalue.([]types.JavaByte)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SocketOutputStream.write: byte array lacks value field")
	}
	off, _ := ghelpers.GetInt64Val(params[2])
	length, _ := ghelpers.GetInt64Val(params[3])
	if off < 0 || length < 0 || length > int64(len(javaBytes))-off {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException,
			fmt.Sprintf("SocketOutputStream.write: off=%d, len=%d, array len=%d", off, length, len(javaBytes)))
	}
	st, _ := getStreamSocketState(params[0].(*object.Object))
	if st == nil {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket closed")
	}
	st.mu.Lock()
	if st.closed {
		st.mu.Unlock()
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket closed")
	}
	if st.outputShutdown {
		st.mu.Unlock()
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket output is shutdown")
	}
	if length == 0 {
		st.mu.Unlock()
		return nil
  }
	conn := st.conn
	st.mu.Unlock()

	if conn == nil {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is not connected")
	}
	goBytes := object.GoByteArrayFromJavaByteArray(javaBytes[off : off+length])
	if _, err := conn.Write(goBytes); err != nil {
    return classifyNetError(err, excNames.SocketException)
  }
  return nil
}

// GetSocketConn returns the underlying net.Conn of a java/net/Socket object, if connected.
func GetSocketConn(sockObj *object.Object) net.Conn {
	if sockObj == nil || object.IsNull(sockObj) {
		return nil
	}
	st := getOrInitSocketState(sockObj)
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return nil
	}
	return st.conn
}

// ExtractInetAddressInfo returns (hostName, ip, ok) from a java/net/InetAddress object.
func ExtractInetAddressInfo(addrObj *object.Object) (string, net.IP, bool) {
	return extractInetAddress(addrObj)
}

// MakeInetAddressObjectFromIP constructs a java/net/InetAddress object from hostName and net.IP.
func MakeInetAddressObjectFromIP(hostName string, ip net.IP) *object.Object {
	return makeInetAddressObject(hostName, ip)
}

// MakeWildcardInetAddress constructs the wildcard 0.0.0.0 java/net/InetAddress object.
func MakeWildcardInetAddress() *object.Object {
	return makeWildcardInetAddress()
}

// ExtractInetSocketAddressInfo returns (addrObj, hostname, port, ok) from a java/net/InetSocketAddress object.
func ExtractInetSocketAddressInfo(obj *object.Object) (*object.Object, string, int64, bool) {
	return extractInetSocketAddress(obj)
}

// MakeInetSocketAddressObject constructs a java/net/InetSocketAddress object.
func MakeInetSocketAddressObject(addr *object.Object, hostname string, port int64) *object.Object {
	return makeInetSocketAddressObject(addr, hostname, port)
}
