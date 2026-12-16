/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaxNet

import (
	"crypto"
	"crypto/dsa"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/tls"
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
	keyManagerFactoryClassName = "javax/net/ssl/KeyManagerFactory"
	x509KeyManagerClassName    = "javax/net/ssl/X509KeyManager"
	kmfStateFieldName          = "kmfState"
	keyManagerStateFieldName   = "keyManagerState"
	kmfDefaultAlgorithm        = "SunX509"
)

type keyManagerState struct {
	entries  []javaSecurity.KeyStoreKeyEntry
	byAlias  map[string]javaSecurity.KeyStoreKeyEntry
	tlsCerts []tls.Certificate
}

type kmfState struct {
	mu          sync.Mutex
	algorithm   string
	provider    *object.Object
	initialized bool
	kmState     *keyManagerState
}

// Load_Javax_Net_Ssl_KeyManagerFactory registers javax/net/ssl/KeyManagerFactory
// and javax/net/ssl/X509KeyManager methods.
func Load_Javax_Net_Ssl_KeyManagerFactory() {

	ghelpers.MethodSignatures["javax/net/ssl/KeyManagerFactory.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["javax/net/ssl/KeyManagerFactory.getDefaultAlgorithm()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: kmfGetDefaultAlgorithm}

	ghelpers.MethodSignatures["javax/net/ssl/KeyManagerFactory.getInstance(Ljava/lang/String;)Ljavax/net/ssl/KeyManagerFactory;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: kmfGetInstance}

	ghelpers.MethodSignatures["javax/net/ssl/KeyManagerFactory.getInstance(Ljava/lang/String;Ljava/lang/String;)Ljavax/net/ssl/KeyManagerFactory;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: kmfGetInstanceProviderName}

	ghelpers.MethodSignatures["javax/net/ssl/KeyManagerFactory.getInstance(Ljava/lang/String;Ljava/security/Provider;)Ljavax/net/ssl/KeyManagerFactory;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: kmfGetInstanceProvider}

	ghelpers.MethodSignatures["javax/net/ssl/KeyManagerFactory.getAlgorithm()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: kmfGetAlgorithm}

	ghelpers.MethodSignatures["javax/net/ssl/KeyManagerFactory.getProvider()Ljava/security/Provider;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: kmfGetProvider}

	ghelpers.MethodSignatures["javax/net/ssl/KeyManagerFactory.init(Ljava/security/KeyStore;[C)V"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: kmfInitKeyStore}

	ghelpers.MethodSignatures["javax/net/ssl/KeyManagerFactory.init(Ljavax/net/ssl/ManagerFactoryParameters;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: kmfInitSpec}

	ghelpers.MethodSignatures["javax/net/ssl/KeyManagerFactory.getKeyManagers()[Ljavax/net/ssl/KeyManager;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: kmfGetKeyManagers}

	// javax/net/ssl/X509KeyManager methods
	ghelpers.MethodSignatures["javax/net/ssl/X509KeyManager.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["javax/net/ssl/X509KeyManager.getClientAliases(Ljava/lang/String;[Ljava/security/Principal;)[Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: x509KeyManagerGetAliases}

	ghelpers.MethodSignatures["javax/net/ssl/X509KeyManager.chooseClientAlias([Ljava/lang/String;[Ljava/security/Principal;Ljava/net/Socket;)Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: x509KeyManagerChooseClientAlias}

	ghelpers.MethodSignatures["javax/net/ssl/X509KeyManager.getServerAliases(Ljava/lang/String;[Ljava/security/Principal;)[Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: x509KeyManagerGetAliases}

	ghelpers.MethodSignatures["javax/net/ssl/X509KeyManager.chooseServerAlias(Ljava/lang/String;[Ljava/security/Principal;Ljava/net/Socket;)Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: x509KeyManagerChooseServerAlias}

	ghelpers.MethodSignatures["javax/net/ssl/X509KeyManager.getCertificateChain(Ljava/lang/String;)[Ljava/security/cert/X509Certificate;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: x509KeyManagerGetCertificateChain}

	ghelpers.MethodSignatures["javax/net/ssl/X509KeyManager.getPrivateKey(Ljava/lang/String;)Ljava/security/PrivateKey;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: x509KeyManagerGetPrivateKey}
}

func isSupportedKMFAlgorithm(alg string) bool {
	switch strings.ToUpper(strings.TrimSpace(alg)) {
	case "SUNX509", "NEWSUNX509", "PKIX", "X509", "X.509":
		return true
	default:
		return false
	}
}

func newKMFObject(alg string, provider *object.Object) *object.Object {
	className := keyManagerFactoryClassName
	obj := object.MakeEmptyObjectWithClassName(&className)
	if provider == nil || object.IsNull(provider) {
		provider = ghelpers.GetDefaultSecurityProvider()
	}
	st := &kmfState{
		algorithm: alg,
		provider:  provider,
	}
	obj.FieldTable[kmfStateFieldName] = object.Field{Ftype: types.Ref, Fvalue: st}
	return obj
}

func getKMFState(obj *object.Object) (*kmfState, bool) {
	if obj == nil || object.IsNull(obj) || obj.FieldTable == nil {
		return nil, false
	}
	if fld, ok := obj.FieldTable[kmfStateFieldName]; ok {
		if st, ok := fld.Fvalue.(*kmfState); ok && st != nil {
			return st, true
		}
	}
	return nil, false
}

func getKeyManagerState(obj *object.Object) (*keyManagerState, bool) {
	if obj == nil || object.IsNull(obj) || obj.FieldTable == nil {
		return nil, false
	}
	if fld, ok := obj.FieldTable[keyManagerStateFieldName]; ok {
		if st, ok := fld.Fvalue.(*keyManagerState); ok && st != nil {
			return st, true
		}
	}
	return nil, false
}

func extractKMFPassword(param any) string {
	if param == nil || object.IsNull(param) {
		return ""
	}
	arrObj, ok := param.(*object.Object)
	if !ok || arrObj.FieldTable == nil {
		return ""
	}
	fld, ok := arrObj.FieldTable["value"]
	if !ok || fld.Fvalue == nil {
		return ""
	}
	switch chars := fld.Fvalue.(type) {
	case []int64:
		runes := make([]rune, len(chars))
		for i, c := range chars {
			runes[i] = rune(c)
		}
		return string(runes)
	case []types.JavaByte:
		return string(object.GoByteArrayFromJavaByteArray(chars))
	case []byte:
		return string(chars)
	default:
		return ""
	}
}

// ----------------------- KeyManagerFactory G-Functions -----------------------

func kmfGetDefaultAlgorithm([]any) any {
	return object.StringObjectFromGoString(kmfDefaultAlgorithm)
}

func kmfGetInstance(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "KeyManagerFactory.getInstance: null algorithm")
	}
	alg := object.GoStringFromStringObject(params[0].(*object.Object))
	if !isSupportedKMFAlgorithm(alg) {
		return ghelpers.GetGErrBlk(excNames.NoSuchAlgorithmException, fmt.Sprintf("%s KeyManagerFactory not available", alg))
	}
	return newKMFObject(alg, ghelpers.GetDefaultSecurityProvider())
}

func kmfGetInstanceProviderName(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "KeyManagerFactory.getInstance: null algorithm")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "KeyManagerFactory.getInstance: null provider name")
	}
	provName := object.GoStringFromStringObject(params[1].(*object.Object))
	if strings.TrimSpace(provName) == "" {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "KeyManagerFactory.getInstance: empty provider name")
	}
	return kmfGetInstance(params[:1])
}

func kmfGetInstanceProvider(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "KeyManagerFactory.getInstance: null algorithm")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "KeyManagerFactory.getInstance: null provider")
	}
	alg := object.GoStringFromStringObject(params[0].(*object.Object))
	if !isSupportedKMFAlgorithm(alg) {
		return ghelpers.GetGErrBlk(excNames.NoSuchAlgorithmException, fmt.Sprintf("%s KeyManagerFactory not available", alg))
	}
	provObj, _ := params[1].(*object.Object)
	return newKMFObject(alg, provObj)
}

func kmfGetAlgorithm(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "KeyManagerFactory.getAlgorithm: null receiver")
	}
	st, ok := getKMFState(params[0].(*object.Object))
	if !ok {
		return object.Null
	}
	return object.StringObjectFromGoString(st.algorithm)
}

func kmfGetProvider(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "KeyManagerFactory.getProvider: null receiver")
	}
	st, ok := getKMFState(params[0].(*object.Object))
	if !ok || st.provider == nil {
		return ghelpers.GetDefaultSecurityProvider()
	}
	return st.provider
}

func kmfInitKeyStore(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "KeyManagerFactory.init: null receiver")
	}
	st, ok := getKMFState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.KeyStoreException, "KeyManagerFactory.init: invalid receiver")
	}
	st.mu.Lock()
	defer st.mu.Unlock()

	if params[1] == nil || object.IsNull(params[1]) {
		st.kmState = &keyManagerState{
			byAlias: make(map[string]javaSecurity.KeyStoreKeyEntry),
		}
		st.initialized = true
		return nil
	}

	ksObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.KeyStoreException, "KeyManagerFactory.init: invalid KeyStore")
	}
	password := extractKMFPassword(params[2])
	entries, unrecoverable, err := javaSecurity.GetKeyStoreKeyEntries(ksObj, password)
	if err != nil {
		if unrecoverable {
			return ghelpers.GetGErrBlk(excNames.UnrecoverableKeyException, err.Error())
		}
		return ghelpers.GetGErrBlk(excNames.KeyStoreException, err.Error())
	}

	byAlias := make(map[string]javaSecurity.KeyStoreKeyEntry, len(entries))
	tlsCerts := make([]tls.Certificate, 0, len(entries))
	for _, entry := range entries {
		byAlias[strings.ToLower(entry.Alias)] = entry
		rawCerts := make([][]byte, len(entry.Chain))
		for i, c := range entry.Chain {
			rawCerts[i] = c.Raw
		}
		tlsCerts = append(tlsCerts, tls.Certificate{
			Certificate: rawCerts,
			PrivateKey:  entry.PrivateKey,
			Leaf:        entry.Chain[0],
		})
	}

	st.kmState = &keyManagerState{
		entries:  entries,
		byAlias:  byAlias,
		tlsCerts: tlsCerts,
	}
	st.initialized = true
	return nil
}

func kmfInitSpec(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "KeyManagerFactory.init: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.InvalidAlgorithmParameterException, "KeyManagerFactory.init: null ManagerFactoryParameters")
	}
	st, ok := getKMFState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.InvalidAlgorithmParameterException, "KeyManagerFactory.init: invalid receiver")
	}
	st.mu.Lock()
	st.kmState = &keyManagerState{
		byAlias: make(map[string]javaSecurity.KeyStoreKeyEntry),
	}
	st.initialized = true
	st.mu.Unlock()
	return nil
}

func kmfGetKeyManagers(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "KeyManagerFactory.getKeyManagers: null receiver")
	}
	st, ok := getKMFState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "KeyManagerFactory.getKeyManagers: invalid receiver")
	}
	st.mu.Lock()
	initialized := st.initialized
	kmState := st.kmState
	st.mu.Unlock()
	if !initialized || kmState == nil {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "KeyManagerFactory is not initialized")
	}

	kmClass := x509KeyManagerClassName
	kmObj := object.MakeEmptyObjectWithClassName(&kmClass)
	kmObj.FieldTable[keyManagerStateFieldName] = object.Field{Ftype: types.Ref, Fvalue: kmState}

	return object.MakePrimitiveObject("[Ljavax/net/ssl/KeyManager;", types.RefArray, []*object.Object{kmObj})
}

// ----------------------- X509KeyManager G-Functions -----------------------

func keyMatchesType(priv crypto.PrivateKey, keyType string) bool {
	if priv == nil {
		return false
	}
	switch strings.ToUpper(strings.TrimSpace(keyType)) {
	case "RSA":
		_, ok := priv.(*rsa.PrivateKey)
		return ok
	case "EC", "EC_EC", "EC_RSA", "ECDSA":
		_, ok := priv.(*ecdsa.PrivateKey)
		return ok
	case "DSA":
		_, ok := priv.(*dsa.PrivateKey)
		return ok
	case "ED25519", "EDDSA":
		_, ok := priv.(ed25519.PrivateKey)
		return ok
	default:
		return false
	}
}

func x509KeyManagerGetAliases(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "X509KeyManager.getAliases: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return object.Null
	}
	kmSt, ok := getKeyManagerState(params[0].(*object.Object))
	if !ok {
		return object.Null
	}
	keyType := object.GoStringFromStringObject(params[1].(*object.Object))
	var matches []*object.Object
	for _, entry := range kmSt.entries {
		if keyMatchesType(entry.PrivateKey, keyType) {
			matches = append(matches, object.StringObjectFromGoString(entry.Alias))
		}
	}
	if len(matches) == 0 {
		return object.Null
	}
	return object.MakePrimitiveObject("[Ljava/lang/String;", types.RefArray, matches)
}

func x509KeyManagerChooseClientAlias(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "X509KeyManager.chooseClientAlias: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return object.Null
	}
	kmSt, ok := getKeyManagerState(params[0].(*object.Object))
	if !ok {
		return object.Null
	}
	arrObj, ok := params[1].(*object.Object)
	if !ok || arrObj.FieldTable == nil {
		return object.Null
	}
	keyTypes, ok := arrObj.FieldTable["value"].Fvalue.([]*object.Object)
	if !ok {
		return object.Null
	}
	for _, ktObj := range keyTypes {
		if ktObj == nil || object.IsNull(ktObj) {
			continue
		}
		kt := object.GoStringFromStringObject(ktObj)
		for _, entry := range kmSt.entries {
			if keyMatchesType(entry.PrivateKey, kt) {
				return object.StringObjectFromGoString(entry.Alias)
			}
		}
	}
	return object.Null
}

func x509KeyManagerChooseServerAlias(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "X509KeyManager.chooseServerAlias: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return object.Null
	}
	kmSt, ok := getKeyManagerState(params[0].(*object.Object))
	if !ok {
		return object.Null
	}
	keyType := object.GoStringFromStringObject(params[1].(*object.Object))
	for _, entry := range kmSt.entries {
		if keyMatchesType(entry.PrivateKey, keyType) {
			return object.StringObjectFromGoString(entry.Alias)
		}
	}
	return object.Null
}

func x509KeyManagerGetCertificateChain(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "X509KeyManager.getCertificateChain: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return object.Null
	}
	kmSt, ok := getKeyManagerState(params[0].(*object.Object))
	if !ok {
		return object.Null
	}
	alias := strings.ToLower(object.GoStringFromStringObject(params[1].(*object.Object)))
	entry, found := kmSt.byAlias[alias]
	if !found || len(entry.CertObjs) == 0 {
		return object.Null
	}
	out := make([]*object.Object, len(entry.CertObjs))
	copy(out, entry.CertObjs)
	return object.MakePrimitiveObject("[Ljava/security/cert/X509Certificate;", types.RefArray, out)
}

func x509KeyManagerGetPrivateKey(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "X509KeyManager.getPrivateKey: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return object.Null
	}
	kmSt, ok := getKeyManagerState(params[0].(*object.Object))
	if !ok {
		return object.Null
	}
	alias := strings.ToLower(object.GoStringFromStringObject(params[1].(*object.Object)))
	entry, found := kmSt.byAlias[alias]
	if !found || entry.KeyObj == nil {
		return object.Null
	}
	return entry.KeyObj
}
