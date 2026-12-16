/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaxNet

import (
	"container/list"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"jacobin/src/classloader"
	"jacobin/src/excNames"
	"jacobin/src/frames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/javaNet"
	"jacobin/src/gfunction/javaSecurity"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/stringPool"
	"jacobin/src/types"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	sslSocketClassName       = "javax/net/ssl/SSLSocket"
	sslSessionClassName      = "javax/net/ssl/SSLSession"
	sslInputStreamClassName  = "javax/net/ssl/SSLSocket$SSLInputStream"
	sslOutputStreamClassName = "javax/net/ssl/SSLSocket$SSLOutputStream"
	sslSocketStateFieldName  = "sslSocketState"
	sslSessionStateFieldName = "sslSessionState"
)

type sslSessionState struct {
	mu               sync.Mutex
	id               []byte
	cipherSuite      string
	protocol         string
	peerHost         string
	peerPort         int
	peerCerts        []*x509.Certificate
	localCerts       []*x509.Certificate
	creationTime     int64
	lastAccessedTime int64
	valid            bool
	values           map[string]any
}

func newInvalidSSLSessionState(host string, port int) *sslSessionState {
	now := time.Now().UnixMilli()
	return &sslSessionState{
		id:               []byte{},
		cipherSuite:      "SSL_NULL_WITH_NULL_NULL",
		protocol:         "NONE",
		peerHost:         host,
		peerPort:         port,
		creationTime:     now,
		lastAccessedTime: now,
		valid:            false,
		values:           make(map[string]any),
	}
}

func init() {
	javaNet.SSLSessionFromTLSStateFunc = NewSSLSessionObjectFromConnectionState
}

// NewSSLSessionObjectFromConnectionState constructs a valid javax/net/ssl/SSLSession
// object from a completed Go *tls.ConnectionState.
func NewSSLSessionObjectFromConnectionState(cs *tls.ConnectionState, peerHost string, peerPort int, localCerts []*x509.Certificate) *object.Object {
	if cs == nil {
		return nil
	}
	sessID := make([]byte, 32)
	_, _ = rand.Read(sessID)
	now := time.Now().UnixMilli()
	peerCerts := make([]*x509.Certificate, len(cs.PeerCertificates))
	copy(peerCerts, cs.PeerCertificates)
	var localCopy []*x509.Certificate
	if len(localCerts) > 0 {
		localCopy = make([]*x509.Certificate, len(localCerts))
		copy(localCopy, localCerts)
	}
	sessState := &sslSessionState{
		id:               sessID,
		cipherSuite:      tls.CipherSuiteName(cs.CipherSuite),
		protocol:         tlsVersionToJavaProtocol(cs.Version),
		peerHost:         peerHost,
		peerPort:         peerPort,
		peerCerts:        peerCerts,
		localCerts:       localCopy,
		creationTime:     now,
		lastAccessedTime: now,
		valid:            true,
		values:           make(map[string]any),
	}
	return newSSLSessionObjectFromState(sessState)
}

func newSSLSessionObjectFromState(st *sslSessionState) *object.Object {
	className := sslSessionClassName
	obj := object.MakeEmptyObjectWithClassName(&className)
	obj.FieldTable[sslSessionStateFieldName] = object.Field{Ftype: types.Ref, Fvalue: st}
	return obj
}

type sslSocketState struct {
	mu                   sync.Mutex
	tlsConfig            *tls.Config
	rawConn              net.Conn
	tlsConn              *tls.Conn
	host                 string
	port                 int
	localAddr            *object.Object
	localPort            int
	remoteAddr           *object.Object
	remotePort           int
	connected            bool
	closed               bool
	autoClose            bool
	handshakeDone        bool
	useClientMode        bool
	needClientAuth       bool
	wantClientAuth       bool
	enableSessionCreate  bool
	soTimeoutMs          int
	tcpNoDelay           bool
	keepAlive            bool
	enabledProtocols     []string
	enabledCipherSuites  []string
	listeners            []*object.Object
	session              *object.Object
	inStream             *object.Object
	outStream            *object.Object
}

func newSSLSocketState(cfg *tls.Config) *sslSocketState {
	var cfgCopy *tls.Config
	if cfg != nil {
		cfgCopy = cfg.Clone()
	} else {
		cfgCopy = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	return &sslSocketState{
		tlsConfig:           cfgCopy,
		localPort:           -1,
		autoClose:           true,
		useClientMode:       true,
		enableSessionCreate: true,
		enabledProtocols:    defaultSupportedProtocols(),
		enabledCipherSuites: defaultSupportedCipherSuites(),
	}
}

// Load_Javax_Net_Ssl_SSLSocket registers javax/net/ssl/SSLSocket,
// javax/net/ssl/SSLSession, and SSL socket streams.
func Load_Javax_Net_Ssl_SSLSocket() {
	javaNet.SSLSessionFromTLSStateFunc = NewSSLSessionObjectFromConnectionState

	// ---- javax/net/ssl/SSLSocket ----
	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.<init>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketInitEmpty}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.<init>(Ljava/lang/String;I)V"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: sslSocketInitHostPort}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.<init>(Ljava/net/InetAddress;I)V"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: sslSocketInitAddrPort}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.<init>(Ljava/lang/String;ILjava/net/InetAddress;I)V"] =
		ghelpers.GMeth{ParamSlots: 4, GFunction: sslSocketInitHostPortLocal}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.<init>(Ljava/net/InetAddress;ILjava/net/InetAddress;I)V"] =
		ghelpers.GMeth{ParamSlots: 4, GFunction: sslSocketInitAddrPortLocal}

	// TLS handshake & session
	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.startHandshake()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketStartHandshake, NeedsContext: true}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.getSession()Ljavax/net/ssl/SSLSession;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetSession, NeedsContext: true}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.getHandshakeSession()Ljavax/net/ssl/SSLSession;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetHandshakeSession}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.addHandshakeCompletedListener(Ljavax/net/ssl/HandshakeCompletedListener;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslSocketAddHandshakeCompletedListener}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.removeHandshakeCompletedListener(Ljavax/net/ssl/HandshakeCompletedListener;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslSocketRemoveHandshakeCompletedListener}

	// Cipher suites & protocols
	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.getSupportedCipherSuites()[Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetSupportedCipherSuites}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.getEnabledCipherSuites()[Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetEnabledCipherSuites}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.setEnabledCipherSuites([Ljava/lang/String;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslSocketSetEnabledCipherSuites}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.getSupportedProtocols()[Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetSupportedProtocols}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.getEnabledProtocols()[Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetEnabledProtocols}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.setEnabledProtocols([Ljava/lang/String;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslSocketSetEnabledProtocols}

	// Mode & auth
	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.setUseClientMode(Z)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslSocketSetUseClientMode}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.getUseClientMode()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetUseClientMode}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.setNeedClientAuth(Z)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslSocketSetNeedClientAuth}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.getNeedClientAuth()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetNeedClientAuth}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.setWantClientAuth(Z)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslSocketSetWantClientAuth}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.getWantClientAuth()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetWantClientAuth}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.setEnableSessionCreation(Z)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslSocketSetEnableSessionCreation}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.getEnableSessionCreation()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetEnableSessionCreation}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.getApplicationProtocol()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetApplicationProtocol}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.getHandshakeApplicationProtocol()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetApplicationProtocol}

	// Inherited java/net/Socket methods on SSLSocket
	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.connect(Ljava/net/SocketAddress;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslSocketConnect}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.connect(Ljava/net/SocketAddress;I)V"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: sslSocketConnectTimeout}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.getInputStream()Ljava/io/InputStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetInputStream}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.getOutputStream()Ljava/io/OutputStream;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetOutputStream}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.close()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketClose}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.isConnected()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketIsConnected}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.isClosed()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketIsClosed}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.isBound()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketIsConnected}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.getInetAddress()Ljava/net/InetAddress;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetInetAddress}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.getPort()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetPort}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.getLocalAddress()Ljava/net/InetAddress;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetLocalAddress}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.getLocalPort()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetLocalPort}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.setSoTimeout(I)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslSocketSetSoTimeout}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.getSoTimeout()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetSoTimeout}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.setTcpNoDelay(Z)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslSocketSetTcpNoDelay}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.getTcpNoDelay()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetTcpNoDelay}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.setKeepAlive(Z)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslSocketSetKeepAlive}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.getKeepAlive()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetKeepAlive}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocket.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketToString}

	// ---- SSLSocket$SSLInputStream & SSLSocket$SSLOutputStream ----
	ghelpers.MethodSignatures[sslInputStreamClassName+".read()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslInputStreamReadByte, NeedsContext: true}
	ghelpers.MethodSignatures[sslInputStreamClassName+".read([B)I"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslInputStreamReadBytes, NeedsContext: true}
	ghelpers.MethodSignatures[sslInputStreamClassName+".read([BII)I"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: sslInputStreamReadRange, NeedsContext: true}
	ghelpers.MethodSignatures[sslInputStreamClassName+".available()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslInputStreamAvailable}
	ghelpers.MethodSignatures[sslInputStreamClassName+".close()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslStreamClose}

	ghelpers.MethodSignatures[sslOutputStreamClassName+".write(I)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslOutputStreamWriteByte, NeedsContext: true}
	ghelpers.MethodSignatures[sslOutputStreamClassName+".write([B)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslOutputStreamWriteBytes, NeedsContext: true}
	ghelpers.MethodSignatures[sslOutputStreamClassName+".write([BII)V"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: sslOutputStreamWriteRange, NeedsContext: true}
	ghelpers.MethodSignatures[sslOutputStreamClassName+".flush()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.JustReturn}
	ghelpers.MethodSignatures[sslOutputStreamClassName+".close()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslStreamClose}

	// ---- javax/net/ssl/SSLSession ----
	ghelpers.MethodSignatures["javax/net/ssl/SSLSession.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSession.getCipherSuite()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSessionGetCipherSuite}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSession.getProtocol()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSessionGetProtocol}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSession.getPeerHost()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSessionGetPeerHost}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSession.getPeerPort()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSessionGetPeerPort}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSession.getPeerCertificates()[Ljava/security/cert/Certificate;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSessionGetPeerCertificates}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSession.getLocalCertificates()[Ljava/security/cert/Certificate;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSessionGetLocalCertificates}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSession.getPeerPrincipal()Ljava/security/Principal;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSessionGetPeerPrincipal}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSession.getLocalPrincipal()Ljava/security/Principal;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSessionGetLocalPrincipal}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSession.getId()[B"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSessionGetId}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSession.isValid()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSessionIsValid}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSession.invalidate()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSessionInvalidate}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSession.getCreationTime()J"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSessionGetCreationTime}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSession.getLastAccessedTime()J"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSessionGetLastAccessedTime}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSession.getApplicationBufferSize()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSessionGetAppBufferSize}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSession.getPacketBufferSize()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSessionGetPacketBufferSize}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSession.putValue(Ljava/lang/String;Ljava/lang/Object;)V"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: sslSessionPutValue}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSession.getValue(Ljava/lang/String;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslSessionGetValue}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSession.removeValue(Ljava/lang/String;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslSessionRemoveValue}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSession.getValueNames()[Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSessionGetValueNames}
}

func getOrInitSSLSocketState(self *object.Object) *sslSocketState {
	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	if fld, ok := self.FieldTable[sslSocketStateFieldName]; ok {
		if st, ok := fld.Fvalue.(*sslSocketState); ok && st != nil {
			return st
		}
	}
	st := newSSLSocketState(nil)
	self.FieldTable[sslSocketStateFieldName] = object.Field{Ftype: types.Ref, Fvalue: st}
	return st
}

func makeSSLSocketObject(cfg *tls.Config) *object.Object {
	className := sslSocketClassName
	obj := object.MakeEmptyObjectWithClassName(&className)
	st := newSSLSocketState(cfg)
	obj.FieldTable[sslSocketStateFieldName] = object.Field{Ftype: types.Ref, Fvalue: st}
	return obj
}

func netAddrToJavaInetAndPort(addr net.Addr) (*object.Object, int) {
	if addr == nil {
		return object.Null, 0
	}
	switch a := addr.(type) {
	case *net.TCPAddr:
		return javaNet.MakeInetAddressObjectFromIP("", a.IP), a.Port
	default:
		host, portStr, err := net.SplitHostPort(addr.String())
		if err != nil {
			return object.Null, 0
		}
		port, _ := strconv.Atoi(portStr)
		if ip := net.ParseIP(host); ip != nil {
			return javaNet.MakeInetAddressObjectFromIP("", ip), port
		}
		return object.Null, port
	}
}

func dialSSLSocket(sockObj *object.Object, host string, port int, localAddr string, timeoutMs int) *ghelpers.GErrBlk {
	if port < 0 || port > 65535 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("port out of range: %d", port))
	}
	st := getOrInitSSLSocketState(sockObj)
	dialer := &net.Dialer{}
	if timeoutMs > 0 {
		dialer.Timeout = time.Duration(timeoutMs) * time.Millisecond
	}
	if localAddr != "" {
		if laddr, err := net.ResolveTCPAddr("tcp", localAddr); err == nil {
			dialer.LocalAddr = laddr
		}
	}

	targetHost := host
	if targetHost == "" {
		targetHost = "127.0.0.1"
	}
	rawConn, err := dialer.Dial("tcp", net.JoinHostPort(targetHost, strconv.Itoa(port)))
	if err != nil {
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			return ghelpers.GetGErrBlk(excNames.SocketTimeoutException, err.Error())
		}
		var dnsErr *net.DNSError
		if errors.As(err, &dnsErr) {
			return ghelpers.GetGErrBlk(excNames.UnknownHostException, err.Error())
		}
		return ghelpers.GetGErrBlk(excNames.ConnectException, err.Error())
	}

	st.mu.Lock()
	defer st.mu.Unlock()
	cfg := st.tlsConfig.Clone()
	if cfg.ServerName == "" && host != "" {
		cfg.ServerName = host
	}
	st.rawConn = rawConn
	st.tlsConn = tls.Client(rawConn, cfg)
	st.host = host
	st.port = port
	st.connected = true
	st.localAddr, st.localPort = netAddrToJavaInetAndPort(rawConn.LocalAddr())
	st.remoteAddr, st.remotePort = netAddrToJavaInetAndPort(rawConn.RemoteAddr())
	return nil
}

func wrapConnInSSLSocket(cfg *tls.Config, conn net.Conn, host string, port int, autoClose bool) *object.Object {
	sockObj := makeSSLSocketObject(cfg)
	st := getOrInitSSLSocketState(sockObj)
	st.mu.Lock()
	defer st.mu.Unlock()
	tlsCfg := st.tlsConfig.Clone()
	if tlsCfg.ServerName == "" && host != "" {
		tlsCfg.ServerName = host
	}
	st.rawConn = conn
	st.tlsConn = tls.Client(conn, tlsCfg)
	st.host = host
	st.port = port
	st.autoClose = autoClose
	st.connected = true
	if conn != nil {
		st.localAddr, st.localPort = netAddrToJavaInetAndPort(conn.LocalAddr())
		st.remoteAddr, st.remotePort = netAddrToJavaInetAndPort(conn.RemoteAddr())
	}
	return sockObj
}

func makeAcceptedSSLSocketObject(
	conn net.Conn,
	cfg *tls.Config,
	useClientMode bool,
	needClientAuth bool,
	wantClientAuth bool,
	enableSessionCreate bool,
	enabledProtocols []string,
	enabledCipherSuites []string,
) *object.Object {
	sockObj := makeSSLSocketObject(cfg)
	st := getOrInitSSLSocketState(sockObj)
	st.rawConn = conn
	st.autoClose = true
	st.connected = true
	st.useClientMode = useClientMode
	st.needClientAuth = needClientAuth
	st.wantClientAuth = wantClientAuth
	st.enableSessionCreate = enableSessionCreate
	if len(enabledProtocols) > 0 {
		st.enabledProtocols = append([]string(nil), enabledProtocols...)
	}
	if len(enabledCipherSuites) > 0 {
		st.enabledCipherSuites = append([]string(nil), enabledCipherSuites...)
	}
	if conn != nil {
		st.localAddr, st.localPort = netAddrToJavaInetAndPort(conn.LocalAddr())
		st.remoteAddr, st.remotePort = netAddrToJavaInetAndPort(conn.RemoteAddr())
		if tcpAddr, ok := conn.RemoteAddr().(*net.TCPAddr); ok && tcpAddr != nil {
			if tcpAddr.IP != nil {
				st.host = tcpAddr.IP.String()
			}
			st.port = tcpAddr.Port
		}
	}
	return sockObj
}

// ----------------------- SSLSocket Constructors -----------------------

func sslSocketInitEmpty(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.<init>: null receiver")
	}
	_ = getOrInitSSLSocketState(params[0].(*object.Object))
	return nil
}

func sslSocketInitHostPort(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.<init>: null receiver")
	}
	host := ""
	if params[1] != nil && !object.IsNull(params[1]) {
		host = object.GoStringFromStringObject(params[1].(*object.Object))
	}
	port, _ := ghelpers.GetInt64Val(params[2])
	if gerr := dialSSLSocket(params[0].(*object.Object), host, int(port), "", 0); gerr != nil {
		return gerr
	}
	return nil
}

func sslSocketInitAddrPort(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.<init>: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.<init>: null InetAddress")
	}
	hostName, ip, ok := javaNet.ExtractInetAddressInfo(params[1].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "SSLSocket.<init>: invalid InetAddress")
	}
	host := hostName
	if host == "" && ip != nil {
		host = ip.String()
	}
	port, _ := ghelpers.GetInt64Val(params[2])
	if gerr := dialSSLSocket(params[0].(*object.Object), host, int(port), "", 0); gerr != nil {
		return gerr
	}
	return nil
}

func sslSocketInitHostPortLocal(params []any) any {
	if len(params) < 5 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.<init>: null receiver")
	}
	host := ""
	if params[1] != nil && !object.IsNull(params[1]) {
		host = object.GoStringFromStringObject(params[1].(*object.Object))
	}
	port, _ := ghelpers.GetInt64Val(params[2])
	localAddrStr := ""
	if params[3] != nil && !object.IsNull(params[3]) {
		if _, ip, ok := javaNet.ExtractInetAddressInfo(params[3].(*object.Object)); ok && ip != nil {
			localPort, _ := ghelpers.GetInt64Val(params[4])
			localAddrStr = net.JoinHostPort(ip.String(), strconv.Itoa(int(localPort)))
		}
	}
	if gerr := dialSSLSocket(params[0].(*object.Object), host, int(port), localAddrStr, 0); gerr != nil {
		return gerr
	}
	return nil
}

func sslSocketInitAddrPortLocal(params []any) any {
	if len(params) < 5 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.<init>: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.<init>: null InetAddress")
	}
	hostName, ip, ok := javaNet.ExtractInetAddressInfo(params[1].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "SSLSocket.<init>: invalid InetAddress")
	}
	host := hostName
	if host == "" && ip != nil {
		host = ip.String()
	}
	port, _ := ghelpers.GetInt64Val(params[2])
	localAddrStr := ""
	if params[3] != nil && !object.IsNull(params[3]) {
		if _, lip, ok := javaNet.ExtractInetAddressInfo(params[3].(*object.Object)); ok && lip != nil {
			localPort, _ := ghelpers.GetInt64Val(params[4])
			localAddrStr = net.JoinHostPort(lip.String(), strconv.Itoa(int(localPort)))
		}
	}
	if gerr := dialSSLSocket(params[0].(*object.Object), host, int(port), localAddrStr, 0); gerr != nil {
		return gerr
	}
	return nil
}

// ----------------------- Handshake & Listener Dispatch -----------------------

func extractFsAndArgs(params []any) (*list.List, []any) {
	if len(params) > 0 {
		if fs, ok := params[0].(*list.List); ok {
			return fs, params[1:]
		}
	}
	return nil, params
}

func invokeHandshakeCompletedListener(fs *list.List, listenerObj, eventObj *object.Object) {
	if fs == nil || listenerObj == nil || object.IsNull(listenerObj) {
		return
	}
	const methodName = "handshakeCompleted"
	const methodType = "(Ljavax/net/ssl/HandshakeCompletedEvent;)V"

	currClass := object.GoStringFromStringPoolIndex(listenerObj.KlassName)
	for currClass != "" {
		specificFQN := currClass + "." + methodName + methodType
		mtEntry := classloader.GetMtableEntry(specificFQN)
		if mtEntry.Meth == nil {
			mtEntry, _ = classloader.FetchMethodAndCP(currClass, methodName, methodType)
		}
		if mtEntry.Meth != nil {
			if mtEntry.MType != 'J' {
				return
			}
			global := globals.GetGlobalRef()
			front := fs.Front()
			if global == nil || global.FuncRunJavaFromG == nil || front == nil {
				return
			}
			if _, ok := front.Value.(*frames.Frame); !ok {
				return
			}
			global.FuncRunJavaFromG(fs, currClass, methodName, methodType, listenerObj, eventObj)
			return
		}
		klass := classloader.MethAreaFetch(currClass)
		if klass == nil || klass.Data.SuperclassIndex == types.InvalidStringIndex {
			break
		}
		currClass = *stringPool.GetStringPointer(uint32(klass.Data.SuperclassIndex))
	}
}

func ensureHandshakeDone(fs *list.List, sockObj *object.Object) *ghelpers.GErrBlk {
	st := getOrInitSSLSocketState(sockObj)
	st.mu.Lock()
	if st.closed {
		st.mu.Unlock()
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	if !st.connected || st.rawConn == nil {
		st.mu.Unlock()
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is not connected")
	}
	if st.handshakeDone {
		st.mu.Unlock()
		return nil
	}

	// Build the TLS connection at handshake time so it uses the current socket settings.
	cfg := st.tlsConfig.Clone()
	cfg.CipherSuites = cipherSuiteIDs(st.enabledCipherSuites)
	var selectedClientCert *tls.Certificate
	var localCerts []*x509.Certificate
	if st.useClientMode {
		if cfg.ServerName == "" && st.host != "" {
			cfg.ServerName = st.host
		}
		if len(cfg.Certificates) > 0 || cfg.GetClientCertificate != nil {
			origGetClientCert := cfg.GetClientCertificate
			certs := make([]tls.Certificate, len(cfg.Certificates))
			copy(certs, cfg.Certificates)
			cfg.GetClientCertificate = func(cri *tls.CertificateRequestInfo) (*tls.Certificate, error) {
				var chosen *tls.Certificate
				var err error
				if origGetClientCert != nil {
					chosen, err = origGetClientCert(cri)
					if err != nil {
						return nil, err
					}
				} else {
					chosen = new(tls.Certificate)
					for i := range certs {
						c := &certs[i]
						if sErr := cri.SupportsCertificate(c); sErr != nil {
							continue
						}
						chosen = c
						break
					}
				}
				if chosen != nil && len(chosen.Certificate) > 0 {
					selectedClientCert = chosen
				} else {
					selectedClientCert = nil
				}
				return chosen, nil
			}
		}
		st.tlsConn = tls.Client(st.rawConn, cfg)
	} else {
		cfg.ServerName = ""
		if st.needClientAuth {
			cfg.ClientAuth = tls.RequireAndVerifyClientCert
		} else if st.wantClientAuth {
			cfg.ClientAuth = tls.VerifyClientCertIfGiven
		} else {
			cfg.ClientAuth = tls.NoClientCert
		}
		if len(cfg.Certificates) > 0 {
			for _, raw := range cfg.Certificates[0].Certificate {
				if c, err := x509.ParseCertificate(raw); err == nil {
					localCerts = append(localCerts, c)
				}
			}
		}
		st.tlsConn = tls.Server(st.rawConn, cfg)
	}
	tlsConn := st.tlsConn
	if st.soTimeoutMs > 0 {
		_ = tlsConn.SetDeadline(time.Now().Add(time.Duration(st.soTimeoutMs) * time.Millisecond))
	}
	st.mu.Unlock()

	err := tlsConn.Handshake()
	if st.soTimeoutMs > 0 {
		_ = tlsConn.SetDeadline(time.Time{})
	}
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.SSLHandshakeException, err.Error())
	}

	if selectedClientCert != nil {
		for i, raw := range selectedClientCert.Certificate {
			if i == 0 && selectedClientCert.Leaf != nil {
				localCerts = append(localCerts, selectedClientCert.Leaf)
				continue
			}
			if c, pErr := x509.ParseCertificate(raw); pErr == nil {
				localCerts = append(localCerts, c)
			}
		}
	}

	cs := tlsConn.ConnectionState()
	sessID := make([]byte, 32)
	_, _ = rand.Read(sessID)
	now := time.Now().UnixMilli()

	st.mu.Lock()
	sessState := &sslSessionState{
		id:               sessID,
		cipherSuite:      tls.CipherSuiteName(cs.CipherSuite),
		protocol:         tlsVersionToJavaProtocol(cs.Version),
		peerHost:         st.host,
		peerPort:         st.port,
		peerCerts:        cs.PeerCertificates,
		localCerts:       localCerts,
		creationTime:     now,
		lastAccessedTime: now,
		valid:            true,
		values:           make(map[string]any),
	}
	sessObj := newSSLSessionObjectFromState(sessState)
	st.session = sessObj
	st.handshakeDone = true
	listeners := make([]*object.Object, len(st.listeners))
	copy(listeners, st.listeners)
	st.mu.Unlock()

	if len(listeners) > 0 {
		eventObj := newHandshakeCompletedEventObject(sockObj, sessObj)
		for _, listener := range listeners {
			invokeHandshakeCompletedListener(fs, listener, eventObj)
		}
	}
	return nil
}

func sslSocketStartHandshake(params []any) any {
	fs, args := extractFsAndArgs(params)
	if len(args) < 1 || args[0] == nil || object.IsNull(args[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.startHandshake: null receiver")
	}
	if gerr := ensureHandshakeDone(fs, args[0].(*object.Object)); gerr != nil {
		return gerr
	}
	return nil
}

func sslSocketGetSession(params []any) any {
	fs, args := extractFsAndArgs(params)
	if len(args) < 1 || args[0] == nil || object.IsNull(args[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.getSession: null receiver")
	}
	sockObj := args[0].(*object.Object)
	st := getOrInitSSLSocketState(sockObj)
	st.mu.Lock()
	if st.session != nil {
		sess := st.session
		st.mu.Unlock()
		return sess
	}
	connected := st.connected && !st.closed && st.rawConn != nil
	host := st.host
	port := st.port
	st.mu.Unlock()

	if connected {
		if gerr := ensureHandshakeDone(fs, sockObj); gerr == nil {
			st.mu.Lock()
			sess := st.session
			st.mu.Unlock()
			if sess != nil {
				return sess
			}
		}
	}
	// Per JSSE spec: if handshake failed or not connected, return an invalid session
	return newSSLSessionObjectFromState(newInvalidSSLSessionState(host, port))
}

func sslSocketGetHandshakeSession(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.getHandshakeSession: null receiver")
	}
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.session != nil {
		return st.session
	}
	return object.Null
}

func sslSocketAddHandshakeCompletedListener(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.addHandshakeCompletedListener: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listener is null")
	}
	listener, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "invalid listener")
	}
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	st.listeners = append(st.listeners, listener)
	st.mu.Unlock()
	return nil
}

func sslSocketRemoveHandshakeCompletedListener(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.removeHandshakeCompletedListener: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listener is null")
	}
	listener, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "invalid listener")
	}
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	for i, l := range st.listeners {
		if l == listener {
			st.listeners = append(st.listeners[:i], st.listeners[i+1:]...)
			return nil
		}
	}
	return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "listener not registered")
}

// ----------------------- Cipher Suites & Protocols -----------------------

func defaultSupportedProtocols() []string {
	return []string{"TLSv1.3", "TLSv1.2"}
}

func defaultSupportedCipherSuites() []string {
	suites := tls.CipherSuites()
	out := make([]string, 0, len(suites))
	for _, s := range suites {
		out = append(out, s.Name)
	}
	return out
}

func cipherSuiteIDs(names []string) []uint16 {
	ids := make([]uint16, 0, len(names))
	for _, name := range names {
		for _, suite := range tls.CipherSuites() {
			if suite.Name == name {
				ids = append(ids, suite.ID)
				break
			}
		}
	}
	return ids
}

func tlsVersionToJavaProtocol(v uint16) string {
	switch v {
	case tls.VersionTLS13:
		return "TLSv1.3"
	case tls.VersionTLS12:
		return "TLSv1.2"
	case tls.VersionTLS11:
		return "TLSv1.1"
	case tls.VersionTLS10:
		return "TLSv1"
	default:
		return "NONE"
	}
}

func stringSliceToJavaStringArray(items []string) *object.Object {
	objs := make([]*object.Object, len(items))
	for i, s := range items {
		objs[i] = object.StringObjectFromGoString(s)
	}
	return object.MakePrimitiveObject("[Ljava/lang/String;", types.RefArray, objs)
}

func javaStringArrayToGoSlice(param any) ([]string, bool) {
	if param == nil || object.IsNull(param) {
		return nil, false
	}
	arrObj, ok := param.(*object.Object)
	if !ok || arrObj.FieldTable == nil {
		return nil, false
	}
	fld, ok := arrObj.FieldTable["value"]
	if !ok {
		return nil, false
	}
	objs, ok := fld.Fvalue.([]*object.Object)
	if !ok {
		return nil, false
	}
	out := make([]string, len(objs))
	for i, o := range objs {
		if o != nil && !object.IsNull(o) {
			out[i] = object.GoStringFromStringObject(o)
		}
	}
	return out, true
}

func sslSocketGetSupportedCipherSuites([]any) any {
	return stringSliceToJavaStringArray(defaultSupportedCipherSuites())
}

func sslSocketGetEnabledCipherSuites(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.getEnabledCipherSuites: null receiver")
	}
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	suites := append([]string(nil), st.enabledCipherSuites...)
	st.mu.Unlock()
	return stringSliceToJavaStringArray(suites)
}

func sslSocketSetEnabledCipherSuites(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.setEnabledCipherSuites: null receiver")
	}
	suites, ok := javaStringArrayToGoSlice(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "suites cannot be null")
	}
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	st.enabledCipherSuites = suites
	st.mu.Unlock()
	return nil
}

func sslSocketGetSupportedProtocols([]any) any {
	return stringSliceToJavaStringArray(defaultSupportedProtocols())
}

func sslSocketGetEnabledProtocols(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.getEnabledProtocols: null receiver")
	}
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	protos := append([]string(nil), st.enabledProtocols...)
	st.mu.Unlock()
	return stringSliceToJavaStringArray(protos)
}

func sslSocketSetEnabledProtocols(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.setEnabledProtocols: null receiver")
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
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Unsupported protocol: "+p)
		}
		if v < minVer {
			minVer = v
		}
		if v > maxVer {
			maxVer = v
		}
	}
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	st.enabledProtocols = protos
	if len(protos) > 0 && st.tlsConfig != nil {
		st.tlsConfig.MinVersion = minVer
		st.tlsConfig.MaxVersion = maxVer
	}
	st.mu.Unlock()
	return nil
}

// ----------------------- Mode & Auth -----------------------

func sslSocketSetUseClientMode(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.setUseClientMode: null receiver")
	}
	v, _ := ghelpers.GetInt64Val(params[1])
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	if st.handshakeDone {
		st.mu.Unlock()
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Cannot change mode after SSL traffic has started")
	}
	st.useClientMode = v != 0
	st.mu.Unlock()
	return nil
}

func sslSocketGetUseClientMode(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.getUseClientMode: null receiver")
	}
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	v := st.useClientMode
	st.mu.Unlock()
	if v {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func sslSocketSetNeedClientAuth(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.setNeedClientAuth: null receiver")
	}
	v, _ := ghelpers.GetInt64Val(params[1])
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	st.needClientAuth = v != 0
	if st.needClientAuth {
		st.wantClientAuth = false
	}
	st.mu.Unlock()
	return nil
}

func sslSocketGetNeedClientAuth(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.getNeedClientAuth: null receiver")
	}
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	v := st.needClientAuth
	st.mu.Unlock()
	if v {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func sslSocketSetWantClientAuth(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.setWantClientAuth: null receiver")
	}
	v, _ := ghelpers.GetInt64Val(params[1])
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	st.wantClientAuth = v != 0
	if st.wantClientAuth {
		st.needClientAuth = false
	}
	st.mu.Unlock()
	return nil
}

func sslSocketGetWantClientAuth(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.getWantClientAuth: null receiver")
	}
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	v := st.wantClientAuth
	st.mu.Unlock()
	if v {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func sslSocketSetEnableSessionCreation(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.setEnableSessionCreation: null receiver")
	}
	v, _ := ghelpers.GetInt64Val(params[1])
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	st.enableSessionCreate = v != 0
	st.mu.Unlock()
	return nil
}

func sslSocketGetEnableSessionCreation(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.getEnableSessionCreation: null receiver")
	}
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	v := st.enableSessionCreate
	st.mu.Unlock()
	if v {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func sslSocketGetApplicationProtocol(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.getApplicationProtocol: null receiver")
	}
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	tlsConn := st.tlsConn
	done := st.handshakeDone
	st.mu.Unlock()
	if tlsConn != nil && done {
		return object.StringObjectFromGoString(tlsConn.ConnectionState().NegotiatedProtocol)
	}
	return object.StringObjectFromGoString("")
}

// ----------------------- Inherited Socket Methods on SSLSocket -----------------------

func sslSocketConnect(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "SSLSocket.connect: missing endpoint")
	}
	return sslSocketConnectTimeout([]any{params[0], params[1], int64(0)})
}

func sslSocketConnectTimeout(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.connect: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "SSLSocket.connect: null endpoint")
	}
	timeout, _ := ghelpers.GetInt64Val(params[2])
	if timeout < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "timeout can't be negative")
	}
	epObj, ok := params[1].(*object.Object)
	if !ok || epObj.FieldTable == nil {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "unsupported address type")
	}
	var host string
	if hFld, ok := epObj.FieldTable["hostname"]; ok {
		if s, ok := hFld.Fvalue.(string); ok {
			host = s
		}
	}
	if host == "" {
		if aFld, ok := epObj.FieldTable["addr"]; ok {
			if aObj, ok := aFld.Fvalue.(*object.Object); ok {
				if hn, ip, ok := javaNet.ExtractInetAddressInfo(aObj); ok {
					if hn != "" {
						host = hn
					} else if ip != nil {
						host = ip.String()
					}
				}
			}
		}
	}
	if host == "" {
		return ghelpers.GetGErrBlk(excNames.UnknownHostException, "SSLSocket.connect: unresolved address")
	}
	var port int64
	if pFld, ok := epObj.FieldTable["port"]; ok {
		port, _ = ghelpers.GetInt64Val(pFld.Fvalue)
	}
	if gerr := dialSSLSocket(params[0].(*object.Object), host, int(port), "", int(timeout)); gerr != nil {
		return gerr
	}
	return nil
}

func sslSocketGetInputStream(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.getInputStream: null receiver")
	}
	sockObj := params[0].(*object.Object)
	st := getOrInitSSLSocketState(sockObj)
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	if !st.connected {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is not connected")
	}
	if st.inStream == nil {
		cn := sslInputStreamClassName
		inObj := object.MakeEmptyObjectWithClassName(&cn)
		inObj.FieldTable[sslSocketStateFieldName] = object.Field{Ftype: types.Ref, Fvalue: st}
		inObj.FieldTable["socket"] = object.Field{Ftype: types.Ref, Fvalue: sockObj}
		if st.tlsConn != nil {
			inObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: st.tlsConn}
		}
		st.inStream = inObj
	}
	return st.inStream
}

func sslSocketGetOutputStream(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.getOutputStream: null receiver")
	}
	sockObj := params[0].(*object.Object)
	st := getOrInitSSLSocketState(sockObj)
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is closed")
	}
	if !st.connected {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket is not connected")
	}
	if st.outStream == nil {
		cn := sslOutputStreamClassName
		outObj := object.MakeEmptyObjectWithClassName(&cn)
		outObj.FieldTable[sslSocketStateFieldName] = object.Field{Ftype: types.Ref, Fvalue: st}
		outObj.FieldTable["socket"] = object.Field{Ftype: types.Ref, Fvalue: sockObj}
		if st.tlsConn != nil {
			outObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: st.tlsConn}
		}
		st.outStream = outObj
	}
	return st.outStream
}

func sslSocketClose(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return nil
	}
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	if st.closed {
		st.mu.Unlock()
		return nil
	}
	st.closed = true
	tlsConn := st.tlsConn
	rawConn := st.rawConn
	autoClose := st.autoClose
	st.mu.Unlock()

	if tlsConn != nil {
		_ = tlsConn.Close()
	}
	if autoClose && rawConn != nil {
		_ = rawConn.Close()
	}
	return nil
}

func sslSocketIsConnected(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	c := st.connected
	st.mu.Unlock()
	if c {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func sslSocketIsClosed(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolTrue
	}
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	c := st.closed
	st.mu.Unlock()
	if c {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func sslSocketGetInetAddress(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return object.Null
	}
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.connected || st.remoteAddr == nil {
		return object.Null
	}
	return st.remoteAddr
}

func sslSocketGetPort(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return int64(0)
	}
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.connected {
		return int64(0)
	}
	return int64(st.remotePort)
}

func sslSocketGetLocalAddress(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return object.Null
	}
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.localAddr == nil {
		return javaNet.MakeInetAddressObjectFromIP("0.0.0.0", net.IPv4zero)
	}
	return st.localAddr
}

func sslSocketGetLocalPort(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return int64(-1)
	}
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	return int64(st.localPort)
}

func sslSocketSetSoTimeout(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.setSoTimeout: null receiver")
	}
	t, _ := ghelpers.GetInt64Val(params[1])
	if t < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "timeout can't be negative")
	}
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	st.soTimeoutMs = int(t)
	st.mu.Unlock()
	return nil
}

func sslSocketGetSoTimeout(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return int64(0)
	}
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	t := st.soTimeoutMs
	st.mu.Unlock()
	return int64(t)
}

func sslSocketSetTcpNoDelay(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.setTcpNoDelay: null receiver")
	}
	v, _ := ghelpers.GetInt64Val(params[1])
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	st.tcpNoDelay = v != 0
	if tc, ok := st.rawConn.(*net.TCPConn); ok && tc != nil {
		_ = tc.SetNoDelay(st.tcpNoDelay)
	}
	st.mu.Unlock()
	return nil
}

func sslSocketGetTcpNoDelay(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	v := st.tcpNoDelay
	st.mu.Unlock()
	if v {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func sslSocketSetKeepAlive(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocket.setKeepAlive: null receiver")
	}
	v, _ := ghelpers.GetInt64Val(params[1])
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	st.keepAlive = v != 0
	if tc, ok := st.rawConn.(*net.TCPConn); ok && tc != nil {
		_ = tc.SetKeepAlive(st.keepAlive)
	}
	st.mu.Unlock()
	return nil
}

func sslSocketGetKeepAlive(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	v := st.keepAlive
	st.mu.Unlock()
	if v {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func sslSocketToString(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return object.StringObjectFromGoString("SSLSocket[unconnected]")
	}
	st := getOrInitSSLSocketState(params[0].(*object.Object))
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.connected {
		return object.StringObjectFromGoString(fmt.Sprintf("SSLSocket[host=%s,port=%d,localport=%d]", st.host, st.port, st.localPort))
	}
	return object.StringObjectFromGoString("SSLSocket[unconnected]")
}

// ----------------------- SSLSocket Streams -----------------------

func getSSLStreamSocket(streamObj *object.Object) (*sslSocketState, *object.Object) {
	if streamObj == nil || object.IsNull(streamObj) || streamObj.FieldTable == nil {
		return nil, nil
	}
	var st *sslSocketState
	if fld, ok := streamObj.FieldTable[sslSocketStateFieldName]; ok {
		st, _ = fld.Fvalue.(*sslSocketState)
	}
	var sockObj *object.Object
	if fld, ok := streamObj.FieldTable["socket"]; ok {
		sockObj, _ = fld.Fvalue.(*object.Object)
	}
	return st, sockObj
}

func sslStreamClose(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return nil
	}
	_, sockObj := getSSLStreamSocket(params[0].(*object.Object))
	if sockObj != nil {
		return sslSocketClose([]any{sockObj})
	}
	return nil
}

func sslInputStreamAvailable([]any) any {
	return int64(0)
}

func sslInputStreamReadByte(params []any) any {
	fs, args := extractFsAndArgs(params)
	if len(args) < 1 || args[0] == nil || object.IsNull(args[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLInputStream.read: null receiver")
	}
	st, sockObj := getSSLStreamSocket(args[0].(*object.Object))
	if st == nil || sockObj == nil {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket closed")
	}
	if gerr := ensureHandshakeDone(fs, sockObj); gerr != nil {
		return gerr
	}
	st.mu.Lock()
	conn := st.tlsConn
	timeoutMs := st.soTimeoutMs
	st.mu.Unlock()
	if timeoutMs > 0 {
		_ = conn.SetReadDeadline(time.Now().Add(time.Duration(timeoutMs) * time.Millisecond))
		defer func() { _ = conn.SetReadDeadline(time.Time{}) }()
	}
	var buf [1]byte
	n, err := conn.Read(buf[:])
	if n > 0 {
		return int64(buf[0])
	}
	if errors.Is(err, io.EOF) {
		return int64(-1)
	}
	return classifySSLError(err)
}

func sslInputStreamReadBytes(params []any) any {
	fs, args := extractFsAndArgs(params)
	if len(args) < 2 || args[0] == nil || object.IsNull(args[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLInputStream.read: null receiver")
	}
	if args[1] == nil || object.IsNull(args[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLInputStream.read: null buffer")
	}
	bufObj := args[1].(*object.Object)
	jb, ok := bufObj.FieldTable["value"].Fvalue.([]types.JavaByte)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLInputStream.read: invalid byte array")
	}
	callArgs := []any{args[0], bufObj, int64(0), int64(len(jb))}
	if fs != nil {
		callArgs = append([]any{fs}, callArgs...)
	}
	return sslInputStreamReadRange(callArgs)
}

func sslInputStreamReadRange(params []any) any {
	fs, args := extractFsAndArgs(params)
	if len(args) < 4 || args[0] == nil || object.IsNull(args[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLInputStream.read: null receiver")
	}
	if args[1] == nil || object.IsNull(args[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLInputStream.read: null buffer")
	}
	bufObj := args[1].(*object.Object)
	jb, ok := bufObj.FieldTable["value"].Fvalue.([]types.JavaByte)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLInputStream.read: invalid byte array")
	}
	off, _ := ghelpers.GetInt64Val(args[2])
	length, _ := ghelpers.GetInt64Val(args[3])
	if off < 0 || length < 0 || length > int64(len(jb))-off {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, "SSLInputStream.read: invalid offset/length")
	}
	if length == 0 {
		return int64(0)
	}
	st, sockObj := getSSLStreamSocket(args[0].(*object.Object))
	if st == nil || sockObj == nil {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket closed")
	}
	if gerr := ensureHandshakeDone(fs, sockObj); gerr != nil {
		return gerr
	}
	st.mu.Lock()
	conn := st.tlsConn
	timeoutMs := st.soTimeoutMs
	st.mu.Unlock()
	if timeoutMs > 0 {
		_ = conn.SetReadDeadline(time.Now().Add(time.Duration(timeoutMs) * time.Millisecond))
		defer func() { _ = conn.SetReadDeadline(time.Time{}) }()
	}
	tmp := make([]byte, length)
	n, err := conn.Read(tmp)
	if n > 0 {
		for i := 0; i < n; i++ {
			jb[off+int64(i)] = types.JavaByte(tmp[i])
		}
		return int64(n)
	}
	if errors.Is(err, io.EOF) {
		return int64(-1)
	}
	return classifySSLError(err)
}

func sslOutputStreamWriteByte(params []any) any {
	fs, args := extractFsAndArgs(params)
	if len(args) < 2 || args[0] == nil || object.IsNull(args[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLOutputStream.write: null receiver")
	}
	b, _ := ghelpers.GetInt64Val(args[1])
	st, sockObj := getSSLStreamSocket(args[0].(*object.Object))
	if st == nil || sockObj == nil {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket closed")
	}
	if gerr := ensureHandshakeDone(fs, sockObj); gerr != nil {
		return gerr
	}
	st.mu.Lock()
	conn := st.tlsConn
	st.mu.Unlock()
	if _, err := conn.Write([]byte{byte(b & 0xFF)}); err != nil {
		return classifySSLError(err)
	}
	return nil
}

func sslOutputStreamWriteBytes(params []any) any {
	fs, args := extractFsAndArgs(params)
	if len(args) < 2 || args[0] == nil || object.IsNull(args[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLOutputStream.write: null receiver")
	}
	if args[1] == nil || object.IsNull(args[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLOutputStream.write: null buffer")
	}
	bufObj := args[1].(*object.Object)
	jb, ok := bufObj.FieldTable["value"].Fvalue.([]types.JavaByte)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLOutputStream.write: invalid byte array")
	}
	callArgs := []any{args[0], bufObj, int64(0), int64(len(jb))}
	if fs != nil {
		callArgs = append([]any{fs}, callArgs...)
	}
	return sslOutputStreamWriteRange(callArgs)
}

func sslOutputStreamWriteRange(params []any) any {
	fs, args := extractFsAndArgs(params)
	if len(args) < 4 || args[0] == nil || object.IsNull(args[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLOutputStream.write: null receiver")
	}
	if args[1] == nil || object.IsNull(args[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLOutputStream.write: null buffer")
	}
	bufObj := args[1].(*object.Object)
	jb, ok := bufObj.FieldTable["value"].Fvalue.([]types.JavaByte)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLOutputStream.write: invalid byte array")
	}
	off, _ := ghelpers.GetInt64Val(args[2])
	length, _ := ghelpers.GetInt64Val(args[3])
	if off < 0 || length < 0 || length > int64(len(jb))-off {
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, "SSLOutputStream.write: invalid offset/length")
	}
	if length == 0 {
		return nil
	}
	st, sockObj := getSSLStreamSocket(args[0].(*object.Object))
	if st == nil || sockObj == nil {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket closed")
	}
	if gerr := ensureHandshakeDone(fs, sockObj); gerr != nil {
		return gerr
	}
	st.mu.Lock()
	conn := st.tlsConn
	st.mu.Unlock()
	goBytes := object.GoByteArrayFromJavaByteArray(jb[off : off+length])
	if _, err := conn.Write(goBytes); err != nil {
		return classifySSLError(err)
	}
	return nil
}

func classifySSLError(err error) *ghelpers.GErrBlk {
	if err == nil {
		return nil
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return ghelpers.GetGErrBlk(excNames.SocketTimeoutException, err.Error())
	}
	if errors.Is(err, net.ErrClosed) || strings.Contains(strings.ToLower(err.Error()), "closed") {
		return ghelpers.GetGErrBlk(excNames.SocketException, "Socket closed")
	}
	return ghelpers.GetGErrBlk(excNames.SSLException, err.Error())
}

// ----------------------- SSLSession G-Functions -----------------------

func getSSLSessionState(obj *object.Object) (*sslSessionState, bool) {
	if obj == nil || object.IsNull(obj) || obj.FieldTable == nil {
		return nil, false
	}
	if fld, ok := obj.FieldTable[sslSessionStateFieldName]; ok {
		if st, ok := fld.Fvalue.(*sslSessionState); ok && st != nil {
			return st, true
		}
	}
	return nil, false
}

func sslSessionGetCipherSuite(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return object.StringObjectFromGoString("SSL_NULL_WITH_NULL_NULL")
	}
	st, ok := getSSLSessionState(params[0].(*object.Object))
	if !ok {
		return object.StringObjectFromGoString("SSL_NULL_WITH_NULL_NULL")
	}
	st.mu.Lock()
	cs := st.cipherSuite
	st.mu.Unlock()
	return object.StringObjectFromGoString(cs)
}

func sslSessionGetProtocol(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return object.StringObjectFromGoString("NONE")
	}
	st, ok := getSSLSessionState(params[0].(*object.Object))
	if !ok {
		return object.StringObjectFromGoString("NONE")
	}
	st.mu.Lock()
	p := st.protocol
	st.mu.Unlock()
	return object.StringObjectFromGoString(p)
}

func sslSessionGetPeerHost(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return object.Null
	}
	st, ok := getSSLSessionState(params[0].(*object.Object))
	if !ok || st.peerHost == "" {
		return object.Null
	}
	return object.StringObjectFromGoString(st.peerHost)
}

func sslSessionGetPeerPort(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return int64(-1)
	}
	st, ok := getSSLSessionState(params[0].(*object.Object))
	if !ok {
		return int64(-1)
	}
	return int64(st.peerPort)
}

func sslSessionGetPeerCertificates(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.SSLPeerUnverifiedException, "peer not authenticated")
	}
	st, ok := getSSLSessionState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.SSLPeerUnverifiedException, "peer not authenticated")
	}
	st.mu.Lock()
	certs := st.peerCerts
	st.mu.Unlock()
	if len(certs) == 0 {
		return ghelpers.GetGErrBlk(excNames.SSLPeerUnverifiedException, "peer not authenticated")
	}
	arr := make([]*object.Object, len(certs))
	for i, c := range certs {
		arr[i] = javaSecurity.NewX509CertificateObject(c)
	}
	return object.MakePrimitiveObject("[Ljava/security/cert/Certificate;", types.RefArray, arr)
}

func sslSessionGetLocalCertificates(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return object.Null
	}
	st, ok := getSSLSessionState(params[0].(*object.Object))
	if !ok {
		return object.Null
	}
	st.mu.Lock()
	certs := st.localCerts
	st.mu.Unlock()
	if len(certs) == 0 {
		return object.Null
	}
	arr := make([]*object.Object, len(certs))
	for i, c := range certs {
		arr[i] = javaSecurity.NewX509CertificateObject(c)
	}
	return object.MakePrimitiveObject("[Ljava/security/cert/Certificate;", types.RefArray, arr)
}

func sslSessionGetPeerPrincipal(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.SSLPeerUnverifiedException, "peer not authenticated")
	}
	st, ok := getSSLSessionState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.SSLPeerUnverifiedException, "peer not authenticated")
	}
	st.mu.Lock()
	certs := st.peerCerts
	st.mu.Unlock()
	if len(certs) == 0 {
		return ghelpers.GetGErrBlk(excNames.SSLPeerUnverifiedException, "peer not authenticated")
	}
	return javaSecurity.NewX500PrincipalObject(certs[0].Subject.String(), certs[0].RawSubject)
}

func sslSessionGetLocalPrincipal(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return object.Null
	}
	st, ok := getSSLSessionState(params[0].(*object.Object))
	if !ok {
		return object.Null
	}
	st.mu.Lock()
	certs := st.localCerts
	st.mu.Unlock()
	if len(certs) == 0 {
		return object.Null
	}
	return javaSecurity.NewX500PrincipalObject(certs[0].Subject.String(), certs[0].RawSubject)
}

func sslSessionGetId(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, []types.JavaByte{})
	}
	st, ok := getSSLSessionState(params[0].(*object.Object))
	if !ok {
		return object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, []types.JavaByte{})
	}
	st.mu.Lock()
	idCopy := make([]byte, len(st.id))
	copy(idCopy, st.id)
	st.mu.Unlock()
	return object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, object.JavaByteArrayFromGoByteArray(idCopy))
}

func sslSessionIsValid(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	st, ok := getSSLSessionState(params[0].(*object.Object))
	if !ok {
		return types.JavaBoolFalse
	}
	st.mu.Lock()
	v := st.valid
	st.mu.Unlock()
	if v {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func sslSessionInvalidate(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return nil
	}
	st, ok := getSSLSessionState(params[0].(*object.Object))
	if ok {
		st.mu.Lock()
		st.valid = false
		st.mu.Unlock()
	}
	return nil
}

func sslSessionGetCreationTime(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return int64(0)
	}
	st, ok := getSSLSessionState(params[0].(*object.Object))
	if !ok {
		return int64(0)
	}
	return st.creationTime
}

func sslSessionGetLastAccessedTime(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return int64(0)
	}
	st, ok := getSSLSessionState(params[0].(*object.Object))
	if !ok {
		return int64(0)
	}
	st.mu.Lock()
	t := st.lastAccessedTime
	st.mu.Unlock()
	return t
}

func sslSessionGetAppBufferSize([]any) any {
	return int64(16384)
}

func sslSessionGetPacketBufferSize([]any) any {
	return int64(16645)
}

func sslSessionPutValue(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSession.putValue: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) || params[2] == nil || object.IsNull(params[2]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "arguments cannot be null")
	}
	st, ok := getSSLSessionState(params[0].(*object.Object))
	if !ok {
		return nil
	}
	name := object.GoStringFromStringObject(params[1].(*object.Object))
	st.mu.Lock()
	st.values[name] = params[2]
	st.mu.Unlock()
	return nil
}

func sslSessionGetValue(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSession.getValue: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "argument cannot be null")
	}
	st, ok := getSSLSessionState(params[0].(*object.Object))
	if !ok {
		return object.Null
	}
	name := object.GoStringFromStringObject(params[1].(*object.Object))
	st.mu.Lock()
	val, exists := st.values[name]
	st.mu.Unlock()
	if !exists || val == nil {
		return object.Null
	}
	return val
}

func sslSessionRemoveValue(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSession.removeValue: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "argument cannot be null")
	}
	st, ok := getSSLSessionState(params[0].(*object.Object))
	if !ok {
		return nil
	}
	name := object.GoStringFromStringObject(params[1].(*object.Object))
	st.mu.Lock()
	delete(st.values, name)
	st.mu.Unlock()
	return nil
}

func sslSessionGetValueNames(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return stringSliceToJavaStringArray(nil)
	}
	st, ok := getSSLSessionState(params[0].(*object.Object))
	if !ok {
		return stringSliceToJavaStringArray(nil)
	}
	st.mu.Lock()
	names := make([]string, 0, len(st.values))
	for k := range st.values {
		names = append(names, k)
	}
	st.mu.Unlock()
	return stringSliceToJavaStringArray(names)
}
