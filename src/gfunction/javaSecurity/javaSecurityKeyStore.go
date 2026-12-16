/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaSecurity

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/sha1"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/binary"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
	"os"
	pkcs12 "software.sslmate.com/src/go-pkcs12"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
)

const (
	keyStoreClassName       = "java/security/KeyStore"
	keyStoreStateFieldName  = "keyStoreState"
	jksMagic                = uint32(0xFEEDFEED)
	jksVersion2             = uint32(2)
	jksTagPrivateKey        = uint32(1)
	jksTagTrustedCert       = uint32(2)
	jksWhitener             = "Mighty Aphrodite"
	keyStoreEnumClassName   = "java/util/Enumeration"
	keyStoreDefaultTypeName = "jks"
)

type keyStoreEntry struct {
	isKey        bool
	creationDate time.Time
	cert         *object.Object   // for trusted cert entry
	key          *object.Object   // for key entry
	keyBytes     []byte           // PKCS#8 or raw key bytes
	protectedKey []byte           // JKS EncryptedPrivateKeyInfo bytes (for key-password recovery)
	keyPassword  string           // key password (if set in memory)
	chain        []*object.Object // certificate chain for key entry
}

var jksKeyProtectorOID = asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 42, 2, 17, 1, 1}

type jksEncryptedPrivateKeyInfo struct {
	Algo pkix.AlgorithmIdentifier
	Data []byte
}

type keyStoreState struct {
	mu          sync.Mutex
	storeType   string
	provider    *object.Object
	initialized bool
	entries     map[string]*keyStoreEntry
}

func newKeyStoreState(storeType string, provider *object.Object) *keyStoreState {
	return &keyStoreState{
		storeType: storeType,
		provider:  provider,
		entries:   make(map[string]*keyStoreEntry),
	}
}

// Load_Security_KeyStore registers java/security/KeyStore and related exceptions/enumeration methods.
func Load_Security_KeyStore() {

	ghelpers.MethodSignatures["java/security/KeyStore.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/security/KeyStore.getDefaultType()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: keyStoreGetDefaultType}

	ghelpers.MethodSignatures["java/security/KeyStore.getInstance(Ljava/lang/String;)Ljava/security/KeyStore;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: keyStoreGetInstance}

	ghelpers.MethodSignatures["java/security/KeyStore.getInstance(Ljava/lang/String;Ljava/lang/String;)Ljava/security/KeyStore;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: keyStoreGetInstanceProviderName}

	ghelpers.MethodSignatures["java/security/KeyStore.getInstance(Ljava/lang/String;Ljava/security/Provider;)Ljava/security/KeyStore;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: keyStoreGetInstanceProvider}

	ghelpers.MethodSignatures["java/security/KeyStore.getInstance(Ljava/io/File;[C)Ljava/security/KeyStore;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: keyStoreGetInstanceFile}

	ghelpers.MethodSignatures["java/security/KeyStore.getType()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: keyStoreGetType}

	ghelpers.MethodSignatures["java/security/KeyStore.getProvider()Ljava/security/Provider;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: keyStoreGetProvider}

	ghelpers.MethodSignatures["java/security/KeyStore.load(Ljava/io/InputStream;[C)V"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: keyStoreLoad}

	ghelpers.MethodSignatures["java/security/KeyStore.store(Ljava/io/OutputStream;[C)V"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: keyStoreStore}

	ghelpers.MethodSignatures["java/security/KeyStore.aliases()Ljava/util/Enumeration;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: keyStoreAliases}

	ghelpers.MethodSignatures["java/security/KeyStore.containsAlias(Ljava/lang/String;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: keyStoreContainsAlias}

	ghelpers.MethodSignatures["java/security/KeyStore.size()I"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: keyStoreSize}

	ghelpers.MethodSignatures["java/security/KeyStore.isKeyEntry(Ljava/lang/String;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: keyStoreIsKeyEntry}

	ghelpers.MethodSignatures["java/security/KeyStore.isCertificateEntry(Ljava/lang/String;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: keyStoreIsCertificateEntry}

	ghelpers.MethodSignatures["java/security/KeyStore.getCertificate(Ljava/lang/String;)Ljava/security/cert/Certificate;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: keyStoreGetCertificate}

	ghelpers.MethodSignatures["java/security/KeyStore.getCertificateChain(Ljava/lang/String;)[Ljava/security/cert/Certificate;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: keyStoreGetCertificateChain}

	ghelpers.MethodSignatures["java/security/KeyStore.getCertificateAlias(Ljava/security/cert/Certificate;)Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: keyStoreGetCertificateAlias}

	ghelpers.MethodSignatures["java/security/KeyStore.getKey(Ljava/lang/String;[C)Ljava/security/Key;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: keyStoreGetKey}

	ghelpers.MethodSignatures["java/security/KeyStore.getCreationDate(Ljava/lang/String;)Ljava/util/Date;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: keyStoreGetCreationDate}

	ghelpers.MethodSignatures["java/security/KeyStore.setCertificateEntry(Ljava/lang/String;Ljava/security/cert/Certificate;)V"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: keyStoreSetCertificateEntry}

	ghelpers.MethodSignatures["java/security/KeyStore.setKeyEntry(Ljava/lang/String;Ljava/security/Key;[C[Ljava/security/cert/Certificate;)V"] =
		ghelpers.GMeth{ParamSlots: 4, GFunction: keyStoreSetKeyEntry}

	ghelpers.MethodSignatures["java/security/KeyStore.setKeyEntry(Ljava/lang/String;[B[Ljava/security/cert/Certificate;)V"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: keyStoreSetKeyEntryBytes}

	ghelpers.MethodSignatures["java/security/KeyStore.deleteEntry(Ljava/lang/String;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: keyStoreDeleteEntry}

	// java/util/Enumeration support for KeyStore.aliases()
	ghelpers.MethodSignatures["java/util/Enumeration.hasMoreElements()Z"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: enumerationHasMoreElements}

	ghelpers.MethodSignatures["java/util/Enumeration.nextElement()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: enumerationNextElement}

	// Related security exceptions
	registerSimpleSecurityException("java/security/KeyStoreException")
	registerSimpleSecurityException("java/security/UnrecoverableKeyException")
	registerSimpleSecurityException("java/security/KeyManagementException")
	registerSimpleSecurityException("java/security/NoSuchProviderException")
}

// GetKeyStoreCertificates extracts all X.509 certificates stored in a KeyStore (for TrustManagerFactory).
func GetKeyStoreCertificates(ksObj *object.Object) ([]*x509.Certificate, error) {
	if ksObj == nil || object.IsNull(ksObj) {
		return nil, fmt.Errorf("null KeyStore")
	}
	st, ok := getKeyStoreState(ksObj)
	if !ok {
		return nil, fmt.Errorf("invalid KeyStore object")
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.initialized {
		return nil, fmt.Errorf("Uninitialized keystore")
	}
	var certs []*x509.Certificate
	for _, entry := range st.entries {
		if !entry.isKey && entry.cert != nil {
			if c, ok := GetX509Certificate(entry.cert); ok {
				certs = append(certs, c)
			}
		}
	}
	return certs, nil
}

// KeyStoreKeyEntry represents a recovered private key and its X.509 certificate chain from a KeyStore.
type KeyStoreKeyEntry struct {
	Alias      string
	PrivateKey crypto.PrivateKey
	KeyObj     *object.Object
	Chain      []*x509.Certificate
	CertObjs   []*object.Object
}

// GetKeyStoreKeyEntries extracts all key entries (private key + X.509 certificate chain)
// from an initialized KeyStore using the given password (for KeyManagerFactory).
// Returns unrecoverable=true when a protected key cannot be recovered with the provided password.
func GetKeyStoreKeyEntries(ksObj *object.Object, password string) ([]KeyStoreKeyEntry, bool, error) {
	if ksObj == nil || object.IsNull(ksObj) {
		return nil, false, fmt.Errorf("null KeyStore")
	}
	st, ok := getKeyStoreState(ksObj)
	if !ok {
		return nil, false, fmt.Errorf("invalid KeyStore object")
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.initialized {
		return nil, false, fmt.Errorf("Uninitialized keystore")
	}

	aliases := make([]string, 0, len(st.entries))
	for alias, entry := range st.entries {
		if entry != nil && entry.isKey {
			aliases = append(aliases, alias)
		}
	}
	sort.Strings(aliases)

	var results []KeyStoreKeyEntry
	for _, alias := range aliases {
		entry := st.entries[alias]
		if len(entry.chain) == 0 {
			continue
		}

		var priv crypto.PrivateKey
		var keyObj *object.Object

		if entry.protectedKey != nil {
			plain, err := jksRecoverKey(entry.protectedKey, password)
			if err != nil {
				return nil, true, fmt.Errorf("Cannot recover key for alias %s: incorrect password", alias)
			}
			parsed, err := x509.ParsePKCS8PrivateKey(plain)
			if err != nil {
				return nil, true, fmt.Errorf("Cannot parse recovered key for alias %s: %v", alias, err)
			}
			ko, err := PrivateKeyObjectFromGoKey(parsed)
			if err != nil {
				return nil, true, fmt.Errorf("Cannot convert recovered key for alias %s: %v", alias, err)
			}
			priv = parsed
			keyObj = ko
		} else {
			if entry.keyPassword != "" && password != entry.keyPassword {
				return nil, true, fmt.Errorf("Cannot recover key for alias %s: incorrect password", alias)
			}
			if entry.key != nil {
				keyObj = entry.key
				if goKey, err := GoPrivateKeyFromObject(entry.key); err == nil {
					priv = goKey
				}
			}
			if priv == nil && len(entry.keyBytes) > 0 {
				parsed, err := x509.ParsePKCS8PrivateKey(entry.keyBytes)
				if err != nil {
					return nil, true, fmt.Errorf("Cannot parse key for alias %s: %v", alias, err)
				}
				priv = parsed
				if keyObj == nil {
					keyObj, _ = PrivateKeyObjectFromGoKey(parsed)
				}
			}
		}

		if priv == nil {
			continue
		}

		chain := make([]*x509.Certificate, 0, len(entry.chain))
		certObjs := make([]*object.Object, 0, len(entry.chain))
		for _, cObj := range entry.chain {
			if c, ok := GetX509Certificate(cObj); ok {
				chain = append(chain, c)
				certObjs = append(certObjs, cObj)
			}
		}
		if len(chain) == 0 {
			continue
		}

		results = append(results, KeyStoreKeyEntry{
			Alias:      alias,
			PrivateKey: priv,
			KeyObj:     keyObj,
			Chain:      chain,
			CertObjs:   certObjs,
		})
	}
	return results, false, nil
}

func getKeyStoreState(obj *object.Object) (*keyStoreState, bool) {
	if obj == nil || object.IsNull(obj) || obj.FieldTable == nil {
		return nil, false
	}
	if fld, ok := obj.FieldTable[keyStoreStateFieldName]; ok {
		if st, ok := fld.Fvalue.(*keyStoreState); ok && st != nil {
			return st, true
		}
	}
	return nil, false
}

func requireInitializedKeyStore(params []any, method string) (*keyStoreState, *ghelpers.GErrBlk) {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, method+": null receiver")
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, method+": invalid receiver")
	}
	st, ok := getKeyStoreState(self)
	if !ok {
		return nil, ghelpers.GetGErrBlk(excNames.KeyStoreException, method+": invalid keystore state")
	}
	if !st.initialized {
		return nil, ghelpers.GetGErrBlk(excNames.KeyStoreException, "Uninitialized keystore")
	}
	return st, nil
}

func extractPasswordFromParam(param any) (string, bool) {
	if param == nil || object.IsNull(param) {
		return "", false
	}
	arrObj, ok := param.(*object.Object)
	if !ok || arrObj.FieldTable == nil {
		return "", false
	}
	fld, ok := arrObj.FieldTable["value"]
	if !ok || fld.Fvalue == nil {
		return "", false
	}
	switch chars := fld.Fvalue.(type) {
	case []int64:
		runes := make([]rune, len(chars))
		for i, c := range chars {
			runes[i] = rune(c)
		}
		return string(runes), true
	case []types.JavaByte:
		return string(object.GoByteArrayFromJavaByteArray(chars)), true
	case []byte:
		return string(chars), true
	default:
		return "", false
	}
}

func normalizeAlias(alias string) string {
	return strings.ToLower(alias)
}

func isSupportedKeyStoreType(t string) bool {
	switch strings.ToUpper(strings.TrimSpace(t)) {
	case "JKS", "PKCS12", "JCEKS", "DKS", "BKS":
		return true
	default:
		return false
	}
}

func keyStoreTypeException(t string) *ghelpers.GErrBlk {
	return ghelpers.GetGErrBlk(excNames.KeyStoreException, fmt.Sprintf("%s not found", t))
}

func newKeyStoreObject(storeType string, provider *object.Object) *object.Object {
	className := keyStoreClassName
	obj := object.MakeEmptyObjectWithClassName(&className)
	if provider == nil || object.IsNull(provider) {
		provider = ghelpers.GetDefaultSecurityProvider()
	}
	st := newKeyStoreState(storeType, provider)
	obj.FieldTable[keyStoreStateFieldName] = object.Field{Ftype: types.Ref, Fvalue: st}
	return obj
}

// ----------------------- KeyStore Static Methods -----------------------

func keyStoreGetDefaultType([]any) any {
	return object.StringObjectFromGoString(keyStoreDefaultTypeName)
}

func keyStoreGetInstance(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "KeyStore.getInstance: null type")
	}
	typeObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "KeyStore.getInstance: invalid type")
	}
	storeType := object.GoStringFromStringObject(typeObj)
	if !isSupportedKeyStoreType(storeType) {
		return keyStoreTypeException(storeType)
	}
	return newKeyStoreObject(storeType, ghelpers.GetDefaultSecurityProvider())
}

func keyStoreGetInstanceProviderName(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "KeyStore.getInstance: null type")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "KeyStore.getInstance: null provider name")
	}
	provName := object.GoStringFromStringObject(params[1].(*object.Object))
	if strings.TrimSpace(provName) == "" {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "KeyStore.getInstance: empty provider name")
	}
	return keyStoreGetInstance(params[:1])
}

func keyStoreGetInstanceProvider(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "KeyStore.getInstance: null type")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "KeyStore.getInstance: null provider")
	}
	storeType := object.GoStringFromStringObject(params[0].(*object.Object))
	if !isSupportedKeyStoreType(storeType) {
		return keyStoreTypeException(storeType)
	}
	provObj, _ := params[1].(*object.Object)
	return newKeyStoreObject(storeType, provObj)
}

func keyStoreGetInstanceFile(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "KeyStore.getInstance: null file")
	}
	fileObj, ok := params[0].(*object.Object)
	if !ok || fileObj.FieldTable == nil {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "KeyStore.getInstance: invalid File object")
	}
	var path string
	if fld, ok := fileObj.FieldTable[ghelpers.FilePath]; ok {
		switch v := fld.Fvalue.(type) {
		case []types.JavaByte:
			path = object.GoStringFromJavaByteArray(v)
		case string:
			path = v
		case *object.Object:
			path = object.GoStringFromStringObject(v)
		}
	}
	if path == "" {
		return ghelpers.GetGErrBlk(excNames.IOException, "KeyStore.getInstance: file path not found")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, err.Error())
	}
	ksObj := newKeyStoreObject(keyStoreDefaultTypeName, ghelpers.GetDefaultSecurityProvider())
	st, _ := getKeyStoreState(ksObj)
	pw, hasPw := extractPasswordFromParam(params[1])
	detectedType, gerr := loadKeyStoreFromBytesDetect(st, data, pw, hasPw)
	if gerr != nil {
		return gerr
	}
	if detectedType != "" {
		st.storeType = detectedType
	}
	return ksObj
}

// ----------------------- KeyStore Instance Methods -----------------------

func keyStoreGetType(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "KeyStore.getType: null receiver")
	}
	st, ok := getKeyStoreState(params[0].(*object.Object))
	if !ok {
		return object.Null
	}
	return object.StringObjectFromGoString(st.storeType)
}

func keyStoreGetProvider(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "KeyStore.getProvider: null receiver")
	}
	st, ok := getKeyStoreState(params[0].(*object.Object))
	if !ok || st.provider == nil {
		return ghelpers.GetDefaultSecurityProvider()
	}
	return st.provider
}

func readAllFromJavaInputStream(streamObj *object.Object) ([]byte, error) {
	if streamObj == nil || object.IsNull(streamObj) || streamObj.FieldTable == nil {
		return nil, fmt.Errorf("null input stream")
	}
	// FileInputStream / native io.Reader
	for _, key := range []string{ghelpers.FileHandle, "value"} {
		if fld, ok := streamObj.FieldTable[key]; ok && fld.Fvalue != nil {
			if r, ok := fld.Fvalue.(io.Reader); ok {
				return io.ReadAll(r)
			}
		}
	}
	// ByteArrayInputStream
	if bufFld, ok := streamObj.FieldTable["buf"]; ok {
		var raw []byte
		switch b := bufFld.Fvalue.(type) {
		case []types.JavaByte:
			raw = object.GoByteArrayFromJavaByteArray(b)
		case []byte:
			raw = b
		}
		pos := int64(0)
		count := int64(len(raw))
		if pFld, ok := streamObj.FieldTable["pos"]; ok {
			if p, ok := pFld.Fvalue.(int64); ok {
				pos = p
			}
		}
		if cFld, ok := streamObj.FieldTable["count"]; ok {
			if c, ok := cFld.Fvalue.(int64); ok {
				count = c
			}
		}
		if pos < 0 {
			pos = 0
		}
		if count > int64(len(raw)) {
			count = int64(len(raw))
		}
		if pos >= count {
			return []byte{}, nil
		}
		out := make([]byte, count-pos)
		copy(out, raw[pos:count])
		streamObj.FieldTable["pos"] = object.Field{Ftype: types.Int, Fvalue: count}
		return out, nil
	}
	// FilterInputStream wrapper ("in" field)
	if inFld, ok := streamObj.FieldTable["in"]; ok && inFld.Fvalue != nil {
		if inner, ok := inFld.Fvalue.(*object.Object); ok {
			return readAllFromJavaInputStream(inner)
		}
	}
	return nil, fmt.Errorf("unsupported InputStream implementation")
}

func keyStoreLoad(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "KeyStore.load: null receiver")
	}
	st, ok := getKeyStoreState(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.KeyStoreException, "KeyStore.load: invalid keystore")
	}
	st.mu.Lock()
	defer st.mu.Unlock()

	if params[1] == nil || object.IsNull(params[1]) {
		st.entries = make(map[string]*keyStoreEntry)
		st.initialized = true
		return nil
	}

	streamObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IOException, "KeyStore.load: invalid InputStream")
	}
	data, err := readAllFromJavaInputStream(streamObj)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, err.Error())
	}
	pw, hasPw := extractPasswordFromParam(params[2])
	if gerr := loadKeyStoreFromBytes(st, data, pw, hasPw); gerr != nil {
		return gerr
	}
	return nil
}

func loadKeyStoreFromBytes(st *keyStoreState, data []byte, password string, hasPassword bool) *ghelpers.GErrBlk {
	_, gerr := loadKeyStoreFromBytesDetect(st, data, password, hasPassword)
	return gerr
}

func loadKeyStoreFromBytesDetect(st *keyStoreState, data []byte, password string, hasPassword bool) (string, *ghelpers.GErrBlk) {
	if len(data) == 0 {
		return "", ghelpers.GetGErrBlk(excNames.IOException, "Invalid keystore format: empty stream")
	}
	// Check for JKS magic header (0xFEEDFEED)
	if len(data) >= 4 && binary.BigEndian.Uint32(data[:4]) == jksMagic {
		entries, gerr := parseJKS(data, password, hasPassword)
		if gerr != nil {
			return "", gerr
		}
		st.entries = entries
		st.initialized = true
		return "JKS", nil
	}
	// Try PEM certificates
	if bytes.Contains(data, []byte("-----BEGIN ")) {
		entries := make(map[string]*keyStoreEntry)
		rest := data
		idx := 0
		for {
			var block *pem.Block
			block, rest = pem.Decode(rest)
			if block == nil {
				break
			}
			if block.Type == "CERTIFICATE" {
				cert, err := x509.ParseCertificate(block.Bytes)
				if err != nil {
					return "", ghelpers.GetGErrBlk(excNames.CertificateException, err.Error())
				}
				idx++
				alias := fmt.Sprintf("cert-%d", idx)
				entries[alias] = &keyStoreEntry{
					isKey:        false,
					creationDate: time.Now(),
					cert:         NewX509CertificateObject(cert),
				}
			}
		}
		if len(entries) > 0 {
			st.entries = entries
			st.initialized = true
			return keyStoreDefaultTypeName, nil
		}
	}
	// Try raw DER X.509 certificate
	if cert, err := x509.ParseCertificate(data); err == nil {
		st.entries = map[string]*keyStoreEntry{
			"cert-1": {
				isKey:        false,
				creationDate: time.Now(),
				cert:         NewX509CertificateObject(cert),
			},
		}
		st.initialized = true
		return keyStoreDefaultTypeName, nil
	}
	// Try PKCS12 (both private-key keystores and truststores such as JDK 18+ cacerts)
	if entries, gerr := decodePKCS12(data, password); gerr == nil {
		st.entries = entries
		st.initialized = true
		return "PKCS12", nil
	} else if gerr.ErrMsg == "keystore password was incorrect" {
		return "", gerr
	}
	return "", ghelpers.GetGErrBlk(excNames.IOException, "Invalid keystore format")
}

func buildPKCS12KeyEntry(privKey any, cert *x509.Certificate, caCerts []*x509.Certificate, password string) (map[string]*keyStoreEntry, *ghelpers.GErrBlk) {
	keyObj, err := PrivateKeyObjectFromGoKey(privKey)
	if err != nil {
		return nil, ghelpers.GetGErrBlk(excNames.IOException, "Unable to convert PKCS12 private key: "+err.Error())
	}
	keyBytes, _ := x509.MarshalPKCS8PrivateKey(privKey)
	var chain []*object.Object
	if cert != nil {
		chain = append(chain, NewX509CertificateObject(cert))
	}
	for _, ca := range caCerts {
		if ca != nil {
			chain = append(chain, NewX509CertificateObject(ca))
		}
	}
	entries := map[string]*keyStoreEntry{
		"key-1": {
			isKey:        true,
			creationDate: time.Now(),
			key:          keyObj,
			keyBytes:     keyBytes,
			keyPassword:  password,
			chain:        chain,
		},
	}
	return entries, nil
}

func buildPKCS12TrustEntries(certs []*x509.Certificate) map[string]*keyStoreEntry {
	entries := make(map[string]*keyStoreEntry, len(certs))
	for i, cert := range certs {
		entries[fmt.Sprintf("cert-%d", i+1)] = &keyStoreEntry{
			isKey:        false,
			creationDate: time.Now(),
			cert:         NewX509CertificateObject(cert),
		}
	}
	return entries
}

func decodePKCS12(data []byte, password string) (map[string]*keyStoreEntry, *ghelpers.GErrBlk) {
	// 1. Try PKCS12 keystore containing a private key + certificate chain
	privKey, cert, caCerts, err := pkcs12.DecodeChain(data, password)
	if errors.Is(err, pkcs12.ErrIncorrectPassword) {
		return nil, ghelpers.GetGErrBlk(excNames.IOException, "keystore password was incorrect")
	}
	if err == nil && privKey != nil {
		return buildPKCS12KeyEntry(privKey, cert, caCerts, password)
	}

	// 2. Try PKCS12 truststore (trusted certificates only, e.g., JDK 18+ cacerts)
	certs, err := pkcs12.DecodeTrustStore(data, password)
	if errors.Is(err, pkcs12.ErrIncorrectPassword) {
		return nil, ghelpers.GetGErrBlk(excNames.IOException, "keystore password was incorrect")
	}
	if err == nil {
		return buildPKCS12TrustEntries(certs), nil
	}

	// 3. A password-less PKCS12 store has no MAC and must be decoded with ""
	if password != "" {
		if certs, err = pkcs12.DecodeTrustStore(data, ""); err == nil {
			return buildPKCS12TrustEntries(certs), nil
		}
		if privKey, cert, caCerts, err = pkcs12.DecodeChain(data, ""); err == nil && privKey != nil {
			return buildPKCS12KeyEntry(privKey, cert, caCerts, "")
		}
	}

	return nil, ghelpers.GetGErrBlk(excNames.IOException, "Invalid keystore format")
}

func encodePKCS12(entries map[string]*keyStoreEntry, password string, hasPassword bool) ([]byte, error) {
	enc := pkcs12.Modern
	pw := password
	if !hasPassword {
		enc = pkcs12.Passwordless
		pw = ""
	}

	aliases := make([]string, 0, len(entries))
	for a := range entries {
		aliases = append(aliases, a)
	}
	sort.Strings(aliases)

	keyCount, certCount := 0, 0
	for _, a := range aliases {
		if entries[a].isKey {
			keyCount++
		} else if entries[a].cert != nil {
			certCount++
		}
	}
	if keyCount > 1 || (keyCount == 1 && certCount > 0) {
		return nil, fmt.Errorf("PKCS12 store supports either a single key entry or trusted certificates only (keys=%d, certs=%d)", keyCount, certCount)
	}

	for _, alias := range aliases {
		entry := entries[alias]
		if entry.isKey {
			var privKey any
			var err error
			if entry.key != nil {
				privKey, err = GoPrivateKeyFromObject(entry.key)
			}
			if privKey == nil && len(entry.keyBytes) > 0 {
				privKey, err = x509.ParsePKCS8PrivateKey(entry.keyBytes)
			}
			if privKey == nil && len(entry.protectedKey) > 0 {
				keyPw := entry.keyPassword
				if keyPw == "" {
					keyPw = password
				}
				if plain, recErr := jksRecoverKey(entry.protectedKey, keyPw); recErr == nil {
					privKey, err = x509.ParsePKCS8PrivateKey(plain)
				}
			}
			if privKey == nil {
				if err == nil {
					err = fmt.Errorf("missing private key for alias %s", alias)
				}
				return nil, err
			}
			var leaf *x509.Certificate
			var caCerts []*x509.Certificate
			for i, cObj := range entry.chain {
				c, ok := GetX509Certificate(cObj)
				if !ok {
					continue
				}
				if i == 0 {
					leaf = c
				} else {
					caCerts = append(caCerts, c)
				}
			}
			if leaf == nil {
				return nil, fmt.Errorf("PKCS12 key entry %s requires a certificate chain", alias)
			}
			return enc.Encode(privKey, leaf, caCerts, pw)
		}
	}

	trustEntries := make([]pkcs12.TrustStoreEntry, 0, len(aliases))
	for _, alias := range aliases {
		entry := entries[alias]
		if entry.cert != nil {
			if c, ok := GetX509Certificate(entry.cert); ok {
				trustEntries = append(trustEntries, pkcs12.TrustStoreEntry{
					Cert:         c,
					FriendlyName: alias,
				})
			}
		}
	}
	return enc.EncodeTrustStoreEntries(trustEntries, pw)
}

func keyStoreStore(params []any) any {
	st, gerr := requireInitializedKeyStore(params, "KeyStore.store")
	if gerr != nil {
		return gerr
	}
	if len(params) < 3 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "KeyStore.store: null OutputStream")
	}
	writer, ok := ghelpers.ResolveStreamWriter(params[1], 0, true)
	if !ok || writer == nil {
		return ghelpers.GetGErrBlk(excNames.IOException, "KeyStore.store: unable to resolve OutputStream writer")
	}
	pw, hasPw := extractPasswordFromParam(params[2])

	st.mu.Lock()
	var data []byte
	var err error
	if strings.EqualFold(strings.TrimSpace(st.storeType), "PKCS12") {
		data, err = encodePKCS12(st.entries, pw, hasPw)
	} else {
		data, err = encodeJKS(st.entries, pw)
	}
	st.mu.Unlock()
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, err.Error())
	}
	if _, err := writer.Write(data); err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, err.Error())
	}
	return nil
}

func keyStoreAliases(params []any) any {
	st, gerr := requireInitializedKeyStore(params, "KeyStore.aliases")
	if gerr != nil {
		return gerr
	}
	st.mu.Lock()
	keys := make([]string, 0, len(st.entries))
	for k := range st.entries {
		keys = append(keys, k)
	}
	st.mu.Unlock()
	sort.Strings(keys)

	items := make([]any, len(keys))
	for i, k := range keys {
		items[i] = object.StringObjectFromGoString(k)
	}
	className := keyStoreEnumClassName
	enumObj := object.MakeEmptyObjectWithClassName(&className)
	enumObj.FieldTable["items"] = object.Field{Ftype: types.Ref, Fvalue: items}
	enumObj.FieldTable["index"] = object.Field{Ftype: types.Int, Fvalue: int64(0)}
	return enumObj
}

func enumerationHasMoreElements(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	self := params[0].(*object.Object)
	if self.FieldTable == nil {
		return types.JavaBoolFalse
	}
	items, ok1 := self.FieldTable["items"].Fvalue.([]any)
	idx, ok2 := self.FieldTable["index"].Fvalue.(int64)
	if !ok1 || !ok2 {
		return types.JavaBoolFalse
	}
	if int(idx) < len(items) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func enumerationNextElement(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NoSuchElementException, "Enumeration.nextElement: null receiver")
	}
	self := params[0].(*object.Object)
	if self.FieldTable == nil {
		return ghelpers.GetGErrBlk(excNames.NoSuchElementException, "Enumeration.nextElement: empty")
	}
	items, ok1 := self.FieldTable["items"].Fvalue.([]any)
	idx, ok2 := self.FieldTable["index"].Fvalue.(int64)
	if !ok1 || !ok2 || int(idx) >= len(items) {
		return ghelpers.GetGErrBlk(excNames.NoSuchElementException, "Enumeration.nextElement: no more elements")
	}
	val := items[idx]
	self.FieldTable["index"] = object.Field{Ftype: types.Int, Fvalue: idx + 1}
	return val
}

func keyStoreContainsAlias(params []any) any {
	st, gerr := requireInitializedKeyStore(params, "KeyStore.containsAlias")
	if gerr != nil {
		return gerr
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return types.JavaBoolFalse
	}
	alias := normalizeAlias(object.GoStringFromStringObject(params[1].(*object.Object)))
	st.mu.Lock()
	_, exists := st.entries[alias]
	st.mu.Unlock()
	if exists {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func keyStoreSize(params []any) any {
	st, gerr := requireInitializedKeyStore(params, "KeyStore.size")
	if gerr != nil {
		return gerr
	}
	st.mu.Lock()
	n := len(st.entries)
	st.mu.Unlock()
	return int64(n)
}

func keyStoreIsKeyEntry(params []any) any {
	st, gerr := requireInitializedKeyStore(params, "KeyStore.isKeyEntry")
	if gerr != nil {
		return gerr
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return types.JavaBoolFalse
	}
	alias := normalizeAlias(object.GoStringFromStringObject(params[1].(*object.Object)))
	st.mu.Lock()
	entry, ok := st.entries[alias]
	st.mu.Unlock()
	if ok && entry.isKey {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func keyStoreIsCertificateEntry(params []any) any {
	st, gerr := requireInitializedKeyStore(params, "KeyStore.isCertificateEntry")
	if gerr != nil {
		return gerr
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return types.JavaBoolFalse
	}
	alias := normalizeAlias(object.GoStringFromStringObject(params[1].(*object.Object)))
	st.mu.Lock()
	entry, ok := st.entries[alias]
	st.mu.Unlock()
	if ok && !entry.isKey {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func keyStoreGetCertificate(params []any) any {
	st, gerr := requireInitializedKeyStore(params, "KeyStore.getCertificate")
	if gerr != nil {
		return gerr
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return object.Null
	}
	alias := normalizeAlias(object.GoStringFromStringObject(params[1].(*object.Object)))
	st.mu.Lock()
	entry, ok := st.entries[alias]
	st.mu.Unlock()
	if !ok {
		return object.Null
	}
	if !entry.isKey {
		if entry.cert == nil {
			return object.Null
		}
		return entry.cert
	}
	if len(entry.chain) > 0 {
		return entry.chain[0]
	}
	return object.Null
}

func keyStoreGetCertificateChain(params []any) any {
	st, gerr := requireInitializedKeyStore(params, "KeyStore.getCertificateChain")
	if gerr != nil {
		return gerr
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return object.Null
	}
	alias := normalizeAlias(object.GoStringFromStringObject(params[1].(*object.Object)))
	st.mu.Lock()
	entry, ok := st.entries[alias]
	st.mu.Unlock()
	if !ok || !entry.isKey || len(entry.chain) == 0 {
		return object.Null
	}
	chainCopy := make([]*object.Object, len(entry.chain))
	copy(chainCopy, entry.chain)
	return object.MakePrimitiveObject("[Ljava/security/cert/Certificate;", types.RefArray, chainCopy)
}

func keyStoreGetCertificateAlias(params []any) any {
	st, gerr := requireInitializedKeyStore(params, "KeyStore.getCertificateAlias")
	if gerr != nil {
		return gerr
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return object.Null
	}
	targetObj, ok := params[1].(*object.Object)
	if !ok {
		return object.Null
	}
	targetBytes, err := GetCertificateEncodedBytes(targetObj)
	if err != nil {
		return object.Null
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	for alias, entry := range st.entries {
		var candidate *object.Object
		if !entry.isKey {
			candidate = entry.cert
		} else if len(entry.chain) > 0 {
			candidate = entry.chain[0]
		}
		if candidate != nil {
			if b, err := GetCertificateEncodedBytes(candidate); err == nil && bytes.Equal(b, targetBytes) {
				return object.StringObjectFromGoString(alias)
			}
		}
	}
	return object.Null
}

func keyStoreGetKey(params []any) any {
	st, gerr := requireInitializedKeyStore(params, "KeyStore.getKey")
	if gerr != nil {
		return gerr
	}
	if len(params) < 3 || params[1] == nil || object.IsNull(params[1]) {
		return object.Null
	}
	alias := normalizeAlias(object.GoStringFromStringObject(params[1].(*object.Object)))
	pw, _ := extractPasswordFromParam(params[2])
	st.mu.Lock()
	entry, ok := st.entries[alias]
	st.mu.Unlock()
	if !ok || !entry.isKey {
		return object.Null
	}
	if entry.protectedKey != nil {
		plain, err := jksRecoverKey(entry.protectedKey, pw)
		if err != nil {
			return ghelpers.GetGErrBlk(excNames.UnrecoverableKeyException, "Cannot recover key: incorrect password")
		}
		priv, err := x509.ParsePKCS8PrivateKey(plain)
		if err != nil {
			return ghelpers.GetGErrBlk(excNames.UnrecoverableKeyException, "Cannot parse recovered key: "+err.Error())
		}
		keyObj, err := PrivateKeyObjectFromGoKey(priv)
		if err != nil {
			return ghelpers.GetGErrBlk(excNames.UnrecoverableKeyException, err.Error())
		}
		return keyObj
	}
	if entry.keyPassword != "" && pw != entry.keyPassword {
		return ghelpers.GetGErrBlk(excNames.UnrecoverableKeyException, "Cannot recover key: incorrect password")
	}
	if entry.key != nil {
		return entry.key
	}
	if len(entry.keyBytes) > 0 {
		if priv, err := x509.ParsePKCS8PrivateKey(entry.keyBytes); err == nil {
			if keyObj, err := PrivateKeyObjectFromGoKey(priv); err == nil {
				return keyObj
			}
		}
	}
	return object.Null
}

func keyStoreGetCreationDate(params []any) any {
	st, gerr := requireInitializedKeyStore(params, "KeyStore.getCreationDate")
	if gerr != nil {
		return gerr
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return object.Null
	}
	alias := normalizeAlias(object.GoStringFromStringObject(params[1].(*object.Object)))
	st.mu.Lock()
	entry, ok := st.entries[alias]
	st.mu.Unlock()
	if !ok {
		return object.Null
	}
	return newJavaDateObject(entry.creationDate)
}

func keyStoreSetCertificateEntry(params []any) any {
	st, gerr := requireInitializedKeyStore(params, "KeyStore.setCertificateEntry")
	if gerr != nil {
		return gerr
	}
	if len(params) < 3 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.KeyStoreException, "KeyStore.setCertificateEntry: null alias")
	}
	if params[2] == nil || object.IsNull(params[2]) {
		return ghelpers.GetGErrBlk(excNames.KeyStoreException, "KeyStore.setCertificateEntry: null certificate")
	}
	alias := normalizeAlias(object.GoStringFromStringObject(params[1].(*object.Object)))
	certObj, ok := params[2].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.KeyStoreException, "KeyStore.setCertificateEntry: invalid certificate")
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if existing, exists := st.entries[alias]; exists && existing.isKey {
		return ghelpers.GetGErrBlk(excNames.KeyStoreException, "Cannot overwrite own certificate")
	}
	st.entries[alias] = &keyStoreEntry{
		isKey:        false,
		creationDate: time.Now(),
		cert:         certObj,
	}
	return nil
}

func extractCertChainParam(param any) []*object.Object {
	if param == nil || object.IsNull(param) {
		return nil
	}
	arrObj, ok := param.(*object.Object)
	if !ok || arrObj.FieldTable == nil {
		return nil
	}
	if fld, ok := arrObj.FieldTable["value"]; ok {
		if slice, ok := fld.Fvalue.([]*object.Object); ok {
			out := make([]*object.Object, len(slice))
			copy(out, slice)
			return out
		}
	}
	return nil
}

func keyStoreSetKeyEntry(params []any) any {
	st, gerr := requireInitializedKeyStore(params, "KeyStore.setKeyEntry")
	if gerr != nil {
		return gerr
	}
	if len(params) < 5 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.KeyStoreException, "KeyStore.setKeyEntry: null alias")
	}
	if params[2] == nil || object.IsNull(params[2]) {
		return ghelpers.GetGErrBlk(excNames.KeyStoreException, "KeyStore.setKeyEntry: null key")
	}
	alias := normalizeAlias(object.GoStringFromStringObject(params[1].(*object.Object)))
	keyObj, ok := params[2].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.KeyStoreException, "KeyStore.setKeyEntry: invalid key")
	}
	pw, _ := extractPasswordFromParam(params[3])
	chain := extractCertChainParam(params[4])

	var keyBytes []byte
	if priv, err := GoPrivateKeyFromObject(keyObj); err == nil {
		if len(chain) == 0 {
			return ghelpers.GetGErrBlk(excNames.KeyStoreException, "Private key must be accompanied by certificate chain")
		}
		if der, err := x509.MarshalPKCS8PrivateKey(priv); err == nil {
			keyBytes = der
		}
	}

	st.mu.Lock()
	defer st.mu.Unlock()
	st.entries[alias] = &keyStoreEntry{
		isKey:        true,
		creationDate: time.Now(),
		key:          keyObj,
		keyBytes:     keyBytes,
		keyPassword:  pw,
		chain:        chain,
	}
	return nil
}

func keyStoreSetKeyEntryBytes(params []any) any {
	st, gerr := requireInitializedKeyStore(params, "KeyStore.setKeyEntry")
	if gerr != nil {
		return gerr
	}
	if len(params) < 4 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.KeyStoreException, "KeyStore.setKeyEntry: null alias")
	}
	if params[2] == nil || object.IsNull(params[2]) {
		return ghelpers.GetGErrBlk(excNames.KeyStoreException, "KeyStore.setKeyEntry: null key bytes")
	}
	alias := normalizeAlias(object.GoStringFromStringObject(params[1].(*object.Object)))
	arrObj, ok := params[2].(*object.Object)
	if !ok || arrObj.FieldTable == nil {
		return ghelpers.GetGErrBlk(excNames.KeyStoreException, "KeyStore.setKeyEntry: invalid key bytes")
	}
	var raw []byte
	switch v := arrObj.FieldTable["value"].Fvalue.(type) {
	case []types.JavaByte:
		raw = object.GoByteArrayFromJavaByteArray(v)
	case []byte:
		raw = make([]byte, len(v))
		copy(raw, v)
	default:
		return ghelpers.GetGErrBlk(excNames.KeyStoreException, "KeyStore.setKeyEntry: invalid key byte array")
	}
	chain := extractCertChainParam(params[3])

	var keyObj *object.Object
	if priv, err := x509.ParsePKCS8PrivateKey(raw); err == nil {
		keyObj, _ = PrivateKeyObjectFromGoKey(priv)
	}

	st.mu.Lock()
	defer st.mu.Unlock()
	st.entries[alias] = &keyStoreEntry{
		isKey:        true,
		creationDate: time.Now(),
		key:          keyObj,
		keyBytes:     raw,
		chain:        chain,
	}
	return nil
}

func keyStoreDeleteEntry(params []any) any {
	st, gerr := requireInitializedKeyStore(params, "KeyStore.deleteEntry")
	if gerr != nil {
		return gerr
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return nil
	}
	alias := normalizeAlias(object.GoStringFromStringObject(params[1].(*object.Object)))
	st.mu.Lock()
	delete(st.entries, alias)
	st.mu.Unlock()
	return nil
}

// ----------------------- JKS Binary Format Encoder/Decoder -----------------------

func jksPasswordBytes(password string) []byte {
	units := utf16.Encode([]rune(password))
	b := make([]byte, len(units)*2)
	for i, u := range units {
		b[i*2] = byte(u >> 8)
		b[i*2+1] = byte(u)
	}
	return b
}

func jksIntegrityDigest(password string, body []byte) []byte {
	h := sha1.New()
	h.Write(jksPasswordBytes(password))
	h.Write([]byte(jksWhitener))
	h.Write(body)
	return h.Sum(nil)
}

func jksWriteUTF(w *bytes.Buffer, s string) {
	_ = binary.Write(w, binary.BigEndian, uint16(len(s)))
	w.WriteString(s)
}

func jksReadUTF(r *bytes.Reader) (string, error) {
	var l uint16
	if err := binary.Read(r, binary.BigEndian, &l); err != nil {
		return "", err
	}
	buf := make([]byte, l)
	if _, err := io.ReadFull(r, buf); err != nil {
		return "", err
	}
	return string(buf), nil
}

func jksProtectKey(plain []byte, password string) []byte {
	salt := make([]byte, 20)
	_, _ = rand.Read(salt)
	pwBytes := jksPasswordBytes(password)

	// JKS XOR stream encryption
	numRounds := (len(plain) + 19) / 20
	xorKey := make([]byte, 0, numRounds*20)
	digest := salt
	for i := 0; i < numRounds; i++ {
		h := sha1.New()
		h.Write(pwBytes)
		h.Write(digest)
		digest = h.Sum(nil)
		xorKey = append(xorKey, digest...)
	}
	enc := make([]byte, len(plain))
	for i := range plain {
		enc[i] = plain[i] ^ xorKey[i]
	}

	h := sha1.New()
	h.Write(pwBytes)
	h.Write(plain)
	check := h.Sum(nil)

	out := make([]byte, 0, len(salt)+len(enc)+len(check))
	out = append(out, salt...)
	out = append(out, enc...)
	out = append(out, check...)

	epki := jksEncryptedPrivateKeyInfo{
		Algo: pkix.AlgorithmIdentifier{
			Algorithm:  jksKeyProtectorOID,
			Parameters: asn1.NullRawValue,
		},
		Data: out,
	}
	der, err := asn1.Marshal(epki)
	if err != nil {
		return out
	}
	return der
}

func jksRecoverKey(protected []byte, password string) ([]byte, error) {
	raw := protected
	var epki jksEncryptedPrivateKeyInfo
	if _, err := asn1.Unmarshal(protected, &epki); err == nil && len(epki.Data) >= 40 {
		raw = epki.Data
	}
	if len(raw) < 40 {
		return nil, fmt.Errorf("protected key too short")
	}
	salt := raw[:20]
	enc := raw[20 : len(raw)-20]
	expectedCheck := raw[len(raw)-20:]
	pwBytes := jksPasswordBytes(password)

	numRounds := (len(enc) + 19) / 20
	xorKey := make([]byte, 0, numRounds*20)
	digest := salt
	for i := 0; i < numRounds; i++ {
		h := sha1.New()
		h.Write(pwBytes)
		h.Write(digest)
		digest = h.Sum(nil)
		xorKey = append(xorKey, digest...)
	}
	plain := make([]byte, len(enc))
	for i := range enc {
		plain[i] = enc[i] ^ xorKey[i]
	}

	h := sha1.New()
	h.Write(pwBytes)
	h.Write(plain)
	actualCheck := h.Sum(nil)
	if !bytes.Equal(actualCheck, expectedCheck) {
		return nil, fmt.Errorf("cannot recover key: wrong password")
	}
	return plain, nil
}

func encodeJKS(entries map[string]*keyStoreEntry, password string) ([]byte, error) {
	var body bytes.Buffer
	_ = binary.Write(&body, binary.BigEndian, jksMagic)
	_ = binary.Write(&body, binary.BigEndian, jksVersion2)
	_ = binary.Write(&body, binary.BigEndian, uint32(len(entries)))

	aliases := make([]string, 0, len(entries))
	for a := range entries {
		aliases = append(aliases, a)
	}
	sort.Strings(aliases)

	for _, alias := range aliases {
		entry := entries[alias]
		if !entry.isKey {
			raw, err := GetCertificateEncodedBytes(entry.cert)
			if err != nil {
				return nil, err
			}
			_ = binary.Write(&body, binary.BigEndian, jksTagTrustedCert)
			jksWriteUTF(&body, alias)
			_ = binary.Write(&body, binary.BigEndian, entry.creationDate.UnixMilli())
			jksWriteUTF(&body, "X.509")
			_ = binary.Write(&body, binary.BigEndian, uint32(len(raw)))
			body.Write(raw)
		} else {
			_ = binary.Write(&body, binary.BigEndian, jksTagPrivateKey)
			jksWriteUTF(&body, alias)
			_ = binary.Write(&body, binary.BigEndian, entry.creationDate.UnixMilli())
			var protected []byte
			if len(entry.protectedKey) > 0 {
				protected = entry.protectedKey
			} else {
				keyPw := entry.keyPassword
				if keyPw == "" {
					keyPw = password
				}
				protected = jksProtectKey(entry.keyBytes, keyPw)
			}
			_ = binary.Write(&body, binary.BigEndian, uint32(len(protected)))
			body.Write(protected)
			_ = binary.Write(&body, binary.BigEndian, uint32(len(entry.chain)))
			for _, cObj := range entry.chain {
				raw, err := GetCertificateEncodedBytes(cObj)
				if err != nil {
					return nil, err
				}
				jksWriteUTF(&body, "X.509")
				_ = binary.Write(&body, binary.BigEndian, uint32(len(raw)))
				body.Write(raw)
			}
		}
	}

	digest := jksIntegrityDigest(password, body.Bytes())
	var full bytes.Buffer
	full.Write(body.Bytes())
	full.Write(digest)
	return full.Bytes(), nil
}

func parseJKS(data []byte, password string, hasPassword bool) (map[string]*keyStoreEntry, *ghelpers.GErrBlk) {
	if len(data) < 28 {
		return nil, ghelpers.GetGErrBlk(excNames.IOException, "Invalid JKS keystore: truncated")
	}
	body := data[:len(data)-20]
	expectedDigest := data[len(data)-20:]
	if hasPassword {
		actualDigest := jksIntegrityDigest(password, body)
		if !bytes.Equal(actualDigest, expectedDigest) {
			return nil, ghelpers.GetGErrBlk(excNames.IOException, "Keystore was tampered with, or password was incorrect")
		}
	}

	r := bytes.NewReader(body)
	var magic, version, count uint32
	if err := binary.Read(r, binary.BigEndian, &magic); err != nil || magic != jksMagic {
		return nil, ghelpers.GetGErrBlk(excNames.IOException, "Invalid JKS magic")
	}
	if err := binary.Read(r, binary.BigEndian, &version); err != nil || (version != 1 && version != 2) {
		return nil, ghelpers.GetGErrBlk(excNames.IOException, "Unsupported JKS version")
	}
	if err := binary.Read(r, binary.BigEndian, &count); err != nil {
		return nil, ghelpers.GetGErrBlk(excNames.IOException, "Invalid JKS entry count")
	}

	entries := make(map[string]*keyStoreEntry, count)
	for i := uint32(0); i < count; i++ {
		var tag uint32
		if err := binary.Read(r, binary.BigEndian, &tag); err != nil {
			return nil, ghelpers.GetGErrBlk(excNames.IOException, "Unexpected EOF reading JKS tag")
		}
		alias, err := jksReadUTF(r)
		if err != nil {
			return nil, ghelpers.GetGErrBlk(excNames.IOException, "Unexpected EOF reading JKS alias")
		}
		var ts int64
		if err := binary.Read(r, binary.BigEndian, &ts); err != nil {
			return nil, ghelpers.GetGErrBlk(excNames.IOException, "Unexpected EOF reading JKS timestamp")
		}

		switch tag {
		case jksTagTrustedCert:
			if version == 2 {
				if _, err := jksReadUTF(r); err != nil {
					return nil, ghelpers.GetGErrBlk(excNames.IOException, "Unexpected EOF reading cert type")
				}
			}
			var certLen uint32
			if err := binary.Read(r, binary.BigEndian, &certLen); err != nil {
				return nil, ghelpers.GetGErrBlk(excNames.IOException, "Unexpected EOF reading cert length")
			}
			certBytes := make([]byte, certLen)
			if _, err := io.ReadFull(r, certBytes); err != nil {
				return nil, ghelpers.GetGErrBlk(excNames.IOException, "Unexpected EOF reading cert bytes")
			}
			cert, err := x509.ParseCertificate(certBytes)
			if err != nil {
				return nil, ghelpers.GetGErrBlk(excNames.CertificateException, err.Error())
			}
			entries[normalizeAlias(alias)] = &keyStoreEntry{
				isKey:        false,
				creationDate: time.UnixMilli(ts),
				cert:         NewX509CertificateObject(cert),
			}

		case jksTagPrivateKey:
			var keyLen uint32
			if err := binary.Read(r, binary.BigEndian, &keyLen); err != nil {
				return nil, ghelpers.GetGErrBlk(excNames.IOException, "Unexpected EOF reading key length")
			}
			protectedKey := make([]byte, keyLen)
			if _, err := io.ReadFull(r, protectedKey); err != nil {
				return nil, ghelpers.GetGErrBlk(excNames.IOException, "Unexpected EOF reading key bytes")
			}
			var chainLen uint32
			if err := binary.Read(r, binary.BigEndian, &chainLen); err != nil {
				return nil, ghelpers.GetGErrBlk(excNames.IOException, "Unexpected EOF reading chain length")
			}
			chain := make([]*object.Object, 0, chainLen)
			for j := uint32(0); j < chainLen; j++ {
				if version == 2 {
					if _, err := jksReadUTF(r); err != nil {
						return nil, ghelpers.GetGErrBlk(excNames.IOException, "Unexpected EOF reading chain cert type")
					}
				}
				var cLen uint32
				if err := binary.Read(r, binary.BigEndian, &cLen); err != nil {
					return nil, ghelpers.GetGErrBlk(excNames.IOException, "Unexpected EOF reading chain cert length")
				}
				cBytes := make([]byte, cLen)
				if _, err := io.ReadFull(r, cBytes); err != nil {
					return nil, ghelpers.GetGErrBlk(excNames.IOException, "Unexpected EOF reading chain cert bytes")
				}
				cert, err := x509.ParseCertificate(cBytes)
				if err != nil {
					return nil, ghelpers.GetGErrBlk(excNames.CertificateException, err.Error())
				}
				chain = append(chain, NewX509CertificateObject(cert))
			}

			entries[normalizeAlias(alias)] = &keyStoreEntry{
				isKey:        true,
				creationDate: time.UnixMilli(ts),
				protectedKey: protectedKey,
				chain:        chain,
			}

		default:
			return nil, ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Unrecognized JKS entry tag: %d", tag))
		}
	}

	return entries, nil
}
