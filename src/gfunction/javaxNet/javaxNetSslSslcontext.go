/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaxNet

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/javaNet"
	"jacobin/src/object"
	"jacobin/src/types"
	"net"
	"strconv"
	"strings"
	"sync"
)

const (
	sslContextClassName       = "javax/net/ssl/SSLContext"
	sslSocketFactoryClassName = "javax/net/ssl/SSLSocketFactory"
	sslContextStateFieldName  = "sslContextState"
	sslFactoryStateFieldName  = "sslFactoryState"
)

type sslContextState struct {
	mu          sync.Mutex
	protocol    string
	provider    *object.Object
	initialized bool
	tlsConfig   *tls.Config
}

// CloneTLSConfig returns a cloned *tls.Config if this SSLContext has been initialized.
func (st *sslContextState) CloneTLSConfig() (*tls.Config, bool) {
	if st == nil {
		return nil, false
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.initialized || st.tlsConfig == nil {
		return nil, false
	}
	return st.tlsConfig.Clone(), true
}

type sslSocketFactoryState struct {
	tlsConfig *tls.Config
}

var (
	defaultSSLContextMu sync.Mutex
	defaultSSLContext   *object.Object
)

func Load_Javax_Net_Ssl_SSLContext() {

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.<init>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.TrapFunction}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.<init>(Ljavax/net/ssl/SSLContextSpi;Ljava/security/Provider;Ljava/lang/String;)V"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: sslContextInitProtected}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.<init>(Ljavax/net/ssl/SSLContextSpi;Ljava/security/Provider;Ljava/lang/String;Z)V"] =
		ghelpers.GMeth{ParamSlots: 4, GFunction: sslContextInitProtected}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.createSSLEngine()Ljavax/net/ssl/SSLEngine;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.TrapFunction}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.createSSLEngine(Ljava/lang/String;I)Ljavax/net/ssl/SSLEngine;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: ghelpers.TrapFunction}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.engineCreateSSLEngine()Ljavax/net/ssl/SSLEngine;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.TrapFunction}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.engineCreateSSLEngine(Ljava/lang/String;I)Ljavax/net/ssl/SSLEngine;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: ghelpers.TrapFunction}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.engineGetClientSessionContext()Ljavax/net/ssl/SSLSessionContext;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.TrapFunction}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.engineGetServerSessionContext()Ljavax/net/ssl/SSLSessionContext;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.TrapFunction}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.engineGetSocketFactory()Ljavax/net/ssl/SSLSocketFactory;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslContextGetSocketFactory}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.engineGetServerSocketFactory()Ljavax/net/ssl/SSLServerSocketFactory;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslContextGetServerSocketFactory}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.getClientSessionContext()Ljavax/net/ssl/SSLSessionContext;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.TrapFunction}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.getDefault()Ljavax/net/ssl/SSLContext;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslContextGetDefault}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.getDefaultSSLParameters()Ljavax/net/ssl/SSLParameters;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.TrapFunction}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.getInstance(Ljava/lang/String;)Ljavax/net/ssl/SSLContext;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslContextGetInstance}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.getInstance(Ljava/lang/String;Ljava/lang/String;)Ljavax/net/ssl/SSLContext;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: sslContextGetInstanceProviderName}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.getInstance(Ljava/lang/String;Ljava/security/Provider;)Ljavax/net/ssl/SSLContext;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: sslContextGetInstanceProvider}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.getProtocol()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslContextGetProtocol}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.getProvider()Ljava/security/Provider;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslContextGetProvider}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.getServerSessionContext()Ljavax/net/ssl/SSLSessionContext;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.TrapFunction}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.getServerSocketFactory()Ljavax/net/ssl/SSLServerSocketFactory;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslContextGetServerSocketFactory}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.getSocketFactory()Ljavax/net/ssl/SSLSocketFactory;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslContextGetSocketFactory}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.getSupportedSSLParameters()Ljavax/net/ssl/SSLParameters;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.TrapFunction}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.init([Ljavax/net/ssl/KeyManager;[Ljavax/net/ssl/TrustManager;Ljava/security/SecureRandom;)V"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: sslContextInit}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.engineInit([Ljavax/net/ssl/KeyManager;[Ljavax/net/ssl/TrustManager;Ljava/security/SecureRandom;)V"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: sslContextInit}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.engineGetDefaultSSLParameters()Ljavax/net/ssl/SSLParameters;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.TrapFunction}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.engineGetSupportedSSLParameters()Ljavax/net/ssl/SSLParameters;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.TrapFunction}

	ghelpers.MethodSignatures["javax/net/ssl/SSLContext.setDefault(Ljavax/net/ssl/SSLContext;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: sslContextSetDefault}

	// ---- javax/net/ssl/SSLSocketFactory & javax/net/SocketFactory ----
	ghelpers.MethodSignatures["javax/net/ssl/SSLSocketFactory.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocketFactory.getDefault()Ljavax/net/SocketFactory;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketFactoryGetDefault}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocketFactory.getDefaultCipherSuites()[Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetSupportedCipherSuites}

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocketFactory.getSupportedCipherSuites()[Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketGetSupportedCipherSuites}

	registerSocketFactoryMethods("javax/net/ssl/SSLSocketFactory")
	registerSocketFactoryMethods("javax/net/SocketFactory")

	ghelpers.MethodSignatures["javax/net/ssl/SSLSocketFactory.createSocket(Ljava/net/Socket;Ljava/lang/String;IZ)Ljava/net/Socket;"] =
		ghelpers.GMeth{ParamSlots: 4, GFunction: sslSocketFactoryCreateSocketWrap}
}

func registerSocketFactoryMethods(className string) {
	ghelpers.MethodSignatures[className+".createSocket()Ljava/net/Socket;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: sslSocketFactoryCreateSocketEmpty}
	ghelpers.MethodSignatures[className+".createSocket(Ljava/lang/String;I)Ljava/net/Socket;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: sslSocketFactoryCreateSocketHostPort}
	ghelpers.MethodSignatures[className+".createSocket(Ljava/net/InetAddress;I)Ljava/net/Socket;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: sslSocketFactoryCreateSocketAddrPort}
	ghelpers.MethodSignatures[className+".createSocket(Ljava/lang/String;ILjava/net/InetAddress;I)Ljava/net/Socket;"] =
		ghelpers.GMeth{ParamSlots: 4, GFunction: sslSocketFactoryCreateSocketHostPortLocal}
	ghelpers.MethodSignatures[className+".createSocket(Ljava/net/InetAddress;ILjava/net/InetAddress;I)Ljava/net/Socket;"] =
		ghelpers.GMeth{ParamSlots: 4, GFunction: sslSocketFactoryCreateSocketAddrPortLocal}
}

func isSupportedSSLProtocol(proto string) bool {
	switch strings.ToUpper(strings.TrimSpace(proto)) {
	case "TLS", "TLSV1", "TLSV1.1", "TLSV1.2", "TLSV1.3", "SSL", "SSLV3", "DEFAULT":
		return true
	default:
		return false
	}
}

func protocolToTLSVersions(proto string) (uint16, uint16) {
	switch strings.ToUpper(strings.TrimSpace(proto)) {
	case "TLSV1.3":
		return tls.VersionTLS13, tls.VersionTLS13
	case "TLSV1.2":
		return tls.VersionTLS12, tls.VersionTLS12
	case "TLSV1.1":
		return tls.VersionTLS11, tls.VersionTLS11
	case "TLSV1":
		return tls.VersionTLS10, tls.VersionTLS10
	default:
		return tls.VersionTLS12, tls.VersionTLS13
	}
}

func newSSLContextObject(protocol string, provider *object.Object, autoInit bool) *object.Object {
	className := sslContextClassName
	obj := object.MakeEmptyObjectWithClassName(&className)
	if provider == nil || object.IsNull(provider) {
		provider = ghelpers.GetDefaultSecurityProvider()
	}
	minV, maxV := protocolToTLSVersions(protocol)
	st := &sslContextState{
		protocol:    protocol,
		provider:    provider,
		initialized: autoInit,
		tlsConfig: &tls.Config{
			MinVersion: minV,
			MaxVersion: maxV,
		},
	}
	if autoInit {
		if pool, err := x509.SystemCertPool(); err == nil && pool != nil {
			st.tlsConfig.RootCAs = pool
		}
	}
	obj.FieldTable[sslContextStateFieldName] = object.Field{Ftype: types.Ref, Fvalue: st}
	return obj
}

func getSSLContextState(obj *object.Object) (*sslContextState, bool) {
	if obj == nil || object.IsNull(obj) || obj.FieldTable == nil {
		return nil, false
	}
	if fld, ok := obj.FieldTable[sslContextStateFieldName]; ok {
		if st, ok := fld.Fvalue.(*sslContextState); ok && st != nil {
			return st, true
		}
	}
	return nil, false
}

// ----------------------- SSLContext G-Functions -----------------------

func sslContextInitProtected(params []any) any {
	if len(params) < 4 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLContext.<init>: null receiver")
	}
	self := params[0].(*object.Object)
	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	provObj, _ := params[2].(*object.Object)
	if provObj == nil || object.IsNull(provObj) {
		provObj = ghelpers.GetDefaultSecurityProvider()
	}
	proto := "TLS"
	if params[3] != nil && !object.IsNull(params[3]) {
		proto = object.GoStringFromStringObject(params[3].(*object.Object))
	}
	minV, maxV := protocolToTLSVersions(proto)
	st := &sslContextState{
		protocol: proto,
		provider: provObj,
		tlsConfig: &tls.Config{
			MinVersion: minV,
			MaxVersion: maxV,
		},
	}
	self.FieldTable[sslContextStateFieldName] = object.Field{Ftype: types.Ref, Fvalue: st}
	return nil
}

func sslContextGetDefault([]any) any {
	defaultSSLContextMu.Lock()
	defer defaultSSLContextMu.Unlock()
	if defaultSSLContext == nil {
		defaultSSLContext = newSSLContextObject("Default", ghelpers.GetDefaultSecurityProvider(), true)
	}
	return defaultSSLContext
}

func sslContextSetDefault(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLContext.setDefault: null context")
	}
	ctxObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "SSLContext.setDefault: invalid context")
	}
	defaultSSLContextMu.Lock()
	defaultSSLContext = ctxObj
	defaultSSLContextMu.Unlock()
	return nil
}

func sslContextGetInstance(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLContext.getInstance: null protocol")
	}
	proto := object.GoStringFromStringObject(params[0].(*object.Object))
	if !isSupportedSSLProtocol(proto) {
		return ghelpers.GetGErrBlk(excNames.NoSuchAlgorithmException, fmt.Sprintf("%s SSLContext not available", proto))
	}
	autoInit := strings.EqualFold(proto, "Default")
	return newSSLContextObject(proto, ghelpers.GetDefaultSecurityProvider(), autoInit)
}

func sslContextGetInstanceProviderName(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLContext.getInstance: null protocol")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "SSLContext.getInstance: null provider name")
	}
	provName := object.GoStringFromStringObject(params[1].(*object.Object))
	if strings.TrimSpace(provName) == "" {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "SSLContext.getInstance: empty provider name")
	}
	return sslContextGetInstance(params[:1])
}

func sslContextGetInstanceProvider(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLContext.getInstance: null protocol")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "SSLContext.getInstance: null provider")
	}
	proto := object.GoStringFromStringObject(params[0].(*object.Object))
	if !isSupportedSSLProtocol(proto) {
		return ghelpers.GetGErrBlk(excNames.NoSuchAlgorithmException, fmt.Sprintf("%s SSLContext not available", proto))
	}
	provObj, _ := params[1].(*object.Object)
	autoInit := strings.EqualFold(proto, "Default")
	return newSSLContextObject(proto, provObj, autoInit)
}

func sslContextGetProtocol(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLContext.getProtocol: null receiver")
	}
	st, ok := getSSLContextState(params[0].(*object.Object))
	if !ok {
		return object.Null
	}
	return object.StringObjectFromGoString(st.protocol)
}

func sslContextGetProvider(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLContext.getProvider: null receiver")
	}
	st, ok := getSSLContextState(params[0].(*object.Object))
	if !ok || st.provider == nil {
		return ghelpers.GetDefaultSecurityProvider()
	}
	return st.provider
}

func sslContextInit(params []any) any {
	if len(params) < 4 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLContext.init: null receiver")
	}
	st, ok := getSSLContextState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.KeyManagementException, "SSLContext.init: invalid receiver")
	}
	st.mu.Lock()
	defer st.mu.Unlock()

	minV, maxV := protocolToTLSVersions(st.protocol)
	cfg := &tls.Config{
		MinVersion: minV,
		MaxVersion: maxV,
	}

	// Extract KeyManagers (params[1])
	if params[1] != nil && !object.IsNull(params[1]) {
		if arrObj, ok := params[1].(*object.Object); ok && arrObj.FieldTable != nil {
			if kms, ok := arrObj.FieldTable["value"].Fvalue.([]*object.Object); ok {
				for _, km := range kms {
					if kmSt, ok := getKeyManagerState(km); ok && len(kmSt.tlsCerts) > 0 {
						cfg.Certificates = append(cfg.Certificates, kmSt.tlsCerts...)
					}
				}
			}
		}
	}

	// Extract TrustManagers (params[2])
	if params[2] != nil && !object.IsNull(params[2]) {
		if arrObj, ok := params[2].(*object.Object); ok && arrObj.FieldTable != nil {
			if tms, ok := arrObj.FieldTable["value"].Fvalue.([]*object.Object); ok {
				for _, tm := range tms {
					if tmSt, ok := getTrustManagerState(tm); ok && tmSt.pool != nil {
						cfg.RootCAs = tmSt.pool
						cfg.ClientCAs = tmSt.pool
						break
					}
				}
			}
		}
	} else {
		if sysPool, err := x509.SystemCertPool(); err == nil && sysPool != nil {
			cfg.RootCAs = sysPool
		}
	}

	st.tlsConfig = cfg
	st.initialized = true
	return nil
}

func newSSLSocketFactoryObject(cfg *tls.Config) *object.Object {
	className := sslSocketFactoryClassName
	obj := object.MakeEmptyObjectWithClassName(&className)
	var cfgCopy *tls.Config
	if cfg != nil {
		cfgCopy = cfg.Clone()
	} else {
		cfgCopy = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	obj.FieldTable[sslFactoryStateFieldName] = object.Field{
		Ftype:  types.Ref,
		Fvalue: &sslSocketFactoryState{tlsConfig: cfgCopy},
	}
	return obj
}

func getSSLSocketFactoryConfig(obj *object.Object) *tls.Config {
	if obj != nil && !object.IsNull(obj) && obj.FieldTable != nil {
		if fld, ok := obj.FieldTable[sslFactoryStateFieldName]; ok {
			if st, ok := fld.Fvalue.(*sslSocketFactoryState); ok && st != nil && st.tlsConfig != nil {
				return st.tlsConfig.Clone()
			}
		}
	}
	return &tls.Config{MinVersion: tls.VersionTLS12}
}

func sslContextGetSocketFactory(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLContext.getSocketFactory: null receiver")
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
	return newSSLSocketFactoryObject(cfg)
}

// ----------------------- SSLSocketFactory G-Functions -----------------------

func sslSocketFactoryGetDefault([]any) any {
	ctx := sslContextGetDefault(nil).(*object.Object)
	return sslContextGetSocketFactory([]any{ctx})
}

func sslSocketFactoryCreateSocketEmpty(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocketFactory.createSocket: null receiver")
	}
	cfg := getSSLSocketFactoryConfig(params[0].(*object.Object))
	return makeSSLSocketObject(cfg)
}

func sslSocketFactoryCreateSocketHostPort(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocketFactory.createSocket: null receiver")
	}
	cfg := getSSLSocketFactoryConfig(params[0].(*object.Object))
	sockObj := makeSSLSocketObject(cfg)
	host := ""
	if params[1] != nil && !object.IsNull(params[1]) {
		host = object.GoStringFromStringObject(params[1].(*object.Object))
	}
	port, _ := ghelpers.GetInt64Val(params[2])
	if gerr := dialSSLSocket(sockObj, host, int(port), "", 0); gerr != nil {
		return gerr
	}
	return sockObj
}

func sslSocketFactoryCreateSocketAddrPort(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocketFactory.createSocket: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocketFactory.createSocket: null InetAddress")
	}
	cfg := getSSLSocketFactoryConfig(params[0].(*object.Object))
	sockObj := makeSSLSocketObject(cfg)
	hostName, ip, ok := javaNet.ExtractInetAddressInfo(params[1].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "SSLSocketFactory.createSocket: invalid InetAddress")
	}
	host := hostName
	if host == "" && ip != nil {
		host = ip.String()
	}
	port, _ := ghelpers.GetInt64Val(params[2])
	if gerr := dialSSLSocket(sockObj, host, int(port), "", 0); gerr != nil {
		return gerr
	}
	return sockObj
}

func sslSocketFactoryCreateSocketHostPortLocal(params []any) any {
	if len(params) < 5 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocketFactory.createSocket: null receiver")
	}
	cfg := getSSLSocketFactoryConfig(params[0].(*object.Object))
	sockObj := makeSSLSocketObject(cfg)
	host := ""
	if params[1] != nil && !object.IsNull(params[1]) {
		host = object.GoStringFromStringObject(params[1].(*object.Object))
	}
	port, _ := ghelpers.GetInt64Val(params[2])
	localAddrStr := ""
	if params[3] != nil && !object.IsNull(params[3]) {
		if _, lip, ok := javaNet.ExtractInetAddressInfo(params[3].(*object.Object)); ok && lip != nil {
			localPort, _ := ghelpers.GetInt64Val(params[4])
			localAddrStr = net.JoinHostPort(lip.String(), strconv.Itoa(int(localPort)))
		}
	}
	if gerr := dialSSLSocket(sockObj, host, int(port), localAddrStr, 0); gerr != nil {
		return gerr
	}
	return sockObj
}

func sslSocketFactoryCreateSocketAddrPortLocal(params []any) any {
	if len(params) < 5 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocketFactory.createSocket: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocketFactory.createSocket: null InetAddress")
	}
	cfg := getSSLSocketFactoryConfig(params[0].(*object.Object))
	sockObj := makeSSLSocketObject(cfg)
	hostName, ip, ok := javaNet.ExtractInetAddressInfo(params[1].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "SSLSocketFactory.createSocket: invalid InetAddress")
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
	if gerr := dialSSLSocket(sockObj, host, int(port), localAddrStr, 0); gerr != nil {
		return gerr
	}
	return sockObj
}

func sslSocketFactoryCreateSocketWrap(params []any) any {
	if len(params) < 5 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocketFactory.createSocket: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "SSLSocketFactory.createSocket: null underlying socket")
	}
	rawSockObj := params[1].(*object.Object)
	conn := javaNet.GetSocketConn(rawSockObj)
	if conn == nil {
		return ghelpers.GetGErrBlk(excNames.IOException, "SSLSocketFactory.createSocket: underlying socket is not connected")
	}
	host := ""
	if params[2] != nil && !object.IsNull(params[2]) {
		host = object.GoStringFromStringObject(params[2].(*object.Object))
	}
	port, _ := ghelpers.GetInt64Val(params[3])
	autoCloseVal, _ := ghelpers.GetInt64Val(params[4])
	cfg := getSSLSocketFactoryConfig(params[0].(*object.Object))
	return wrapConnInSSLSocket(cfg, conn, host, int(port), autoCloseVal != 0)
}
