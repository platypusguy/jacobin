/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaxNet

import (
	"crypto/x509"
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/javaSecurity"
	"jacobin/src/object"
	"jacobin/src/types"
	"strings"
	"sync"
)

const (
	trustManagerFactoryClassName  = "javax/net/ssl/TrustManagerFactory"
	x509TrustManagerClassName     = "javax/net/ssl/X509TrustManager"
	tmfStateFieldName             = "tmfState"
	trustManagerStateFieldName    = "trustManagerState"
	tmfDefaultAlgorithm           = "PKIX"
)

type trustManagerState struct {
	pool          *x509.CertPool
	certs         []*x509.Certificate
	useSystemPool bool
}

type tmfState struct {
	mu          sync.Mutex
	algorithm   string
	provider    *object.Object
	initialized bool
	tmState     *trustManagerState
}

// Load_Javax_Net_Ssl_TrustManagerFactory registers javax/net/ssl/TrustManagerFactory
// and javax/net/ssl/X509TrustManager methods.
func Load_Javax_Net_Ssl_TrustManagerFactory() {

	ghelpers.MethodSignatures["javax/net/ssl/TrustManagerFactory.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["javax/net/ssl/TrustManagerFactory.getDefaultAlgorithm()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: tmfGetDefaultAlgorithm}

	ghelpers.MethodSignatures["javax/net/ssl/TrustManagerFactory.getInstance(Ljava/lang/String;)Ljavax/net/ssl/TrustManagerFactory;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: tmfGetInstance}

	ghelpers.MethodSignatures["javax/net/ssl/TrustManagerFactory.getInstance(Ljava/lang/String;Ljava/lang/String;)Ljavax/net/ssl/TrustManagerFactory;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: tmfGetInstanceProviderName}

	ghelpers.MethodSignatures["javax/net/ssl/TrustManagerFactory.getInstance(Ljava/lang/String;Ljava/security/Provider;)Ljavax/net/ssl/TrustManagerFactory;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: tmfGetInstanceProvider}

	ghelpers.MethodSignatures["javax/net/ssl/TrustManagerFactory.getAlgorithm()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: tmfGetAlgorithm}

	ghelpers.MethodSignatures["javax/net/ssl/TrustManagerFactory.getProvider()Ljava/security/Provider;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: tmfGetProvider}

	ghelpers.MethodSignatures["javax/net/ssl/TrustManagerFactory.init(Ljava/security/KeyStore;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: tmfInitKeyStore}

	ghelpers.MethodSignatures["javax/net/ssl/TrustManagerFactory.init(Ljavax/net/ssl/ManagerFactoryParameters;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: tmfInitSpec}

	ghelpers.MethodSignatures["javax/net/ssl/TrustManagerFactory.getTrustManagers()[Ljavax/net/ssl/TrustManager;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: tmfGetTrustManagers}

	// javax/net/ssl/X509TrustManager methods
	ghelpers.MethodSignatures["javax/net/ssl/X509TrustManager.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["javax/net/ssl/X509TrustManager.getAcceptedIssuers()[Ljava/security/cert/X509Certificate;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: x509TrustManagerGetAcceptedIssuers}

	ghelpers.MethodSignatures["javax/net/ssl/X509TrustManager.checkClientTrusted([Ljava/security/cert/X509Certificate;Ljava/lang/String;)V"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: x509TrustManagerCheckTrusted}

	ghelpers.MethodSignatures["javax/net/ssl/X509TrustManager.checkServerTrusted([Ljava/security/cert/X509Certificate;Ljava/lang/String;)V"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: x509TrustManagerCheckTrusted}
}

func isSupportedTMFAlgorithm(alg string) bool {
	switch strings.ToUpper(strings.TrimSpace(alg)) {
	case "PKIX", "SUNX509", "X509", "X.509":
		return true
	default:
		return false
	}
}

func newTMFObject(alg string, provider *object.Object) *object.Object {
	className := trustManagerFactoryClassName
	obj := object.MakeEmptyObjectWithClassName(&className)
	if provider == nil || object.IsNull(provider) {
		provider = ghelpers.GetDefaultSecurityProvider()
	}
	st := &tmfState{
		algorithm: alg,
		provider:  provider,
	}
	obj.FieldTable[tmfStateFieldName] = object.Field{Ftype: types.Ref, Fvalue: st}
	return obj
}

func getTMFState(obj *object.Object) (*tmfState, bool) {
	if obj == nil || object.IsNull(obj) || obj.FieldTable == nil {
		return nil, false
	}
	if fld, ok := obj.FieldTable[tmfStateFieldName]; ok {
		if st, ok := fld.Fvalue.(*tmfState); ok && st != nil {
			return st, true
		}
	}
	return nil, false
}

func getTrustManagerState(obj *object.Object) (*trustManagerState, bool) {
	if obj == nil || object.IsNull(obj) || obj.FieldTable == nil {
		return nil, false
	}
	if fld, ok := obj.FieldTable[trustManagerStateFieldName]; ok {
		if st, ok := fld.Fvalue.(*trustManagerState); ok && st != nil {
			return st, true
		}
	}
	return nil, false
}

// ----------------------- TrustManagerFactory G-Functions -----------------------

func tmfGetDefaultAlgorithm([]any) any {
	return object.StringObjectFromGoString(tmfDefaultAlgorithm)
}

func tmfGetInstance(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "TrustManagerFactory.getInstance: null algorithm")
	}
	alg := object.GoStringFromStringObject(params[0].(*object.Object))
	if !isSupportedTMFAlgorithm(alg) {
		return ghelpers.GetGErrBlk(excNames.NoSuchAlgorithmException, fmt.Sprintf("%s TrustManagerFactory not available", alg))
	}
	return newTMFObject(alg, ghelpers.GetDefaultSecurityProvider())
}

func tmfGetInstanceProviderName(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "TrustManagerFactory.getInstance: null algorithm")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "TrustManagerFactory.getInstance: null provider name")
	}
	provName := object.GoStringFromStringObject(params[1].(*object.Object))
	if strings.TrimSpace(provName) == "" {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "TrustManagerFactory.getInstance: empty provider name")
	}
	return tmfGetInstance(params[:1])
}

func tmfGetInstanceProvider(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "TrustManagerFactory.getInstance: null algorithm")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "TrustManagerFactory.getInstance: null provider")
	}
	alg := object.GoStringFromStringObject(params[0].(*object.Object))
	if !isSupportedTMFAlgorithm(alg) {
		return ghelpers.GetGErrBlk(excNames.NoSuchAlgorithmException, fmt.Sprintf("%s TrustManagerFactory not available", alg))
	}
	provObj, _ := params[1].(*object.Object)
	return newTMFObject(alg, provObj)
}

func tmfGetAlgorithm(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "TrustManagerFactory.getAlgorithm: null receiver")
	}
	st, ok := getTMFState(params[0].(*object.Object))
	if !ok {
		return object.Null
	}
	return object.StringObjectFromGoString(st.algorithm)
}

func tmfGetProvider(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "TrustManagerFactory.getProvider: null receiver")
	}
	st, ok := getTMFState(params[0].(*object.Object))
	if !ok || st.provider == nil {
		return ghelpers.GetDefaultSecurityProvider()
	}
	return st.provider
}

func tmfInitKeyStore(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "TrustManagerFactory.init: null receiver")
	}
	st, ok := getTMFState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.KeyStoreException, "TrustManagerFactory.init: invalid receiver")
	}
	st.mu.Lock()
	defer st.mu.Unlock()

	if params[1] == nil || object.IsNull(params[1]) {
		sysPool, err := x509.SystemCertPool()
		if err != nil || sysPool == nil {
			sysPool = x509.NewCertPool()
		}
		st.tmState = &trustManagerState{
			pool:          sysPool,
			useSystemPool: true,
		}
		st.initialized = true
		return nil
	}

	ksObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.KeyStoreException, "TrustManagerFactory.init: invalid KeyStore")
	}
	certs, err := javaSecurity.GetKeyStoreCertificates(ksObj)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.KeyStoreException, err.Error())
	}
	pool := x509.NewCertPool()
	for _, c := range certs {
		pool.AddCert(c)
	}
	st.tmState = &trustManagerState{
		pool:          pool,
		certs:         certs,
		useSystemPool: false,
	}
	st.initialized = true
	return nil
}

func tmfInitSpec(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "TrustManagerFactory.init: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.InvalidAlgorithmParameterException, "TrustManagerFactory.init: null ManagerFactoryParameters")
	}
	st, ok := getTMFState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.InvalidAlgorithmParameterException, "TrustManagerFactory.init: invalid receiver")
	}
	sysPool, err := x509.SystemCertPool()
	if err != nil || sysPool == nil {
		sysPool = x509.NewCertPool()
	}
	st.mu.Lock()
	st.tmState = &trustManagerState{
		pool:          sysPool,
		useSystemPool: true,
	}
	st.initialized = true
	st.mu.Unlock()
	return nil
}

func tmfGetTrustManagers(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "TrustManagerFactory.getTrustManagers: null receiver")
	}
	st, ok := getTMFState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "TrustManagerFactory.getTrustManagers: invalid receiver")
	}
	st.mu.Lock()
	initialized := st.initialized
	tmState := st.tmState
	st.mu.Unlock()
	if !initialized || tmState == nil {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "TrustManagerFactory is not initialized")
	}

	tmClass := x509TrustManagerClassName
	tmObj := object.MakeEmptyObjectWithClassName(&tmClass)
	tmObj.FieldTable[trustManagerStateFieldName] = object.Field{Ftype: types.Ref, Fvalue: tmState}

	return object.MakePrimitiveObject("[Ljavax/net/ssl/TrustManager;", types.RefArray, []*object.Object{tmObj})
}

// ----------------------- X509TrustManager G-Functions -----------------------

func x509TrustManagerGetAcceptedIssuers(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "X509TrustManager.getAcceptedIssuers: null receiver")
	}
	tmSt, ok := getTrustManagerState(params[0].(*object.Object))
	if !ok {
		return object.MakePrimitiveObject("[Ljava/security/cert/X509Certificate;", types.RefArray, []*object.Object{})
	}
	arr := make([]*object.Object, len(tmSt.certs))
	for i, c := range tmSt.certs {
		arr[i] = javaSecurity.NewX509CertificateObject(c)
	}
	return object.MakePrimitiveObject("[Ljava/security/cert/X509Certificate;", types.RefArray, arr)
}

func x509TrustManagerCheckTrusted(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "X509TrustManager.checkTrusted: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "null or zero-length certificate chain")
	}
	if params[2] == nil || object.IsNull(params[2]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "null or zero-length authentication type")
	}
	authType := object.GoStringFromStringObject(params[2].(*object.Object))
	if authType == "" {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "null or zero-length authentication type")
	}

	chainObj, ok := params[1].(*object.Object)
	if !ok || chainObj.FieldTable == nil {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "invalid certificate chain")
	}
	certObjs, ok := chainObj.FieldTable["value"].Fvalue.([]*object.Object)
	if !ok || len(certObjs) == 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "null or zero-length certificate chain")
	}

	var certs []*x509.Certificate
	for _, co := range certObjs {
		c, ok := javaSecurity.GetX509Certificate(co)
		if !ok {
			return ghelpers.GetGErrBlk(excNames.CertificateException, "invalid X509Certificate in chain")
		}
		certs = append(certs, c)
	}

	tmSt, ok := getTrustManagerState(params[0].(*object.Object))
	if !ok || tmSt.pool == nil {
		return ghelpers.GetGErrBlk(excNames.CertificateException, "no trust anchors configured")
	}

	intermediates := x509.NewCertPool()
	for _, ic := range certs[1:] {
		intermediates.AddCert(ic)
	}
	opts := x509.VerifyOptions{
		Roots:         tmSt.pool,
		Intermediates: intermediates,
		KeyUsages:     []x509.ExtKeyUsage{x509.ExtKeyUsageAny},
	}
	if _, err := certs[0].Verify(opts); err != nil {
		return ghelpers.GetGErrBlk(excNames.CertificateException, "certificate chain verification failed: "+err.Error())
	}
	return nil
}
