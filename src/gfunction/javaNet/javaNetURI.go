/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaNet

import (
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
	"strconv"
	"strings"
	"unicode"
)

const uriClassName = "java/net/URI"

type uriData struct {
	raw      string
	scheme   *string
	opaque   bool
	rawSSP   string
	rawAuth  *string
	rawUser  *string
	host     *string
	port     int32
	rawPath  *string
	rawQuery *string
	rawFrag  *string
}

func Load_Net_URI() {

	ghelpers.MethodSignatures["java/net/URI.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/net/URI.<init>(Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  uriInitString,
		}

	ghelpers.MethodSignatures["java/net/URI.<init>(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;ILjava/lang/String;Ljava/lang/String;Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 7,
			GFunction:  uriInit7,
		}

	ghelpers.MethodSignatures["java/net/URI.<init>(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 5,
			GFunction:  uriInit5,
		}

	ghelpers.MethodSignatures["java/net/URI.<init>(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 4,
			GFunction:  uriInit4,
		}

	ghelpers.MethodSignatures["java/net/URI.<init>(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  uriInit3,
		}

	ghelpers.MethodSignatures["java/net/URI.<init>(Ljava/lang/String;Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  uriInit2,
		}

	ghelpers.MethodSignatures["java/net/URI.create(Ljava/lang/String;)Ljava/net/URI;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  uriCreate,
		}

	ghelpers.MethodSignatures["java/net/URI.parseServerAuthority()Ljava/net/URI;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriParseServerAuthority,
		}

	ghelpers.MethodSignatures["java/net/URI.normalize()Ljava/net/URI;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriNormalize,
		}

	ghelpers.MethodSignatures["java/net/URI.resolve(Ljava/net/URI;)Ljava/net/URI;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  uriResolveURI,
		}

	ghelpers.MethodSignatures["java/net/URI.resolve(Ljava/lang/String;)Ljava/net/URI;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  uriResolveString,
		}

	ghelpers.MethodSignatures["java/net/URI.relativize(Ljava/net/URI;)Ljava/net/URI;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  uriRelativize,
		}

	ghelpers.MethodSignatures["java/net/URI.toURL()Ljava/net/URL;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/net/URI.getScheme()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriGetScheme,
		}

	ghelpers.MethodSignatures["java/net/URI.isAbsolute()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriIsAbsolute,
		}

	ghelpers.MethodSignatures["java/net/URI.isOpaque()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriIsOpaque,
		}

	ghelpers.MethodSignatures["java/net/URI.getRawSchemeSpecificPart()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriGetRawSSP,
		}

	ghelpers.MethodSignatures["java/net/URI.getSchemeSpecificPart()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriGetSSP,
		}

	ghelpers.MethodSignatures["java/net/URI.getRawAuthority()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriGetRawAuthority,
		}

	ghelpers.MethodSignatures["java/net/URI.getAuthority()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriGetAuthority,
		}

	ghelpers.MethodSignatures["java/net/URI.getRawUserInfo()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriGetRawUserInfo,
		}

	ghelpers.MethodSignatures["java/net/URI.getUserInfo()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriGetUserInfo,
		}

	ghelpers.MethodSignatures["java/net/URI.getHost()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriGetHost,
		}

	ghelpers.MethodSignatures["java/net/URI.getPort()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriGetPort,
		}

	ghelpers.MethodSignatures["java/net/URI.getRawPath()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriGetRawPath,
		}

	ghelpers.MethodSignatures["java/net/URI.getPath()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriGetPath,
		}

	ghelpers.MethodSignatures["java/net/URI.getRawQuery()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriGetRawQuery,
		}

	ghelpers.MethodSignatures["java/net/URI.getQuery()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriGetQuery,
		}

	ghelpers.MethodSignatures["java/net/URI.getRawFragment()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriGetRawFragment,
		}

	ghelpers.MethodSignatures["java/net/URI.getFragment()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriGetFragment,
		}

	ghelpers.MethodSignatures["java/net/URI.equals(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  uriEquals,
		}

	ghelpers.MethodSignatures["java/net/URI.hashCode()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriHashCode,
		}

	ghelpers.MethodSignatures["java/net/URI.compareTo(Ljava/net/URI;)I"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  uriCompareTo,
		}

	ghelpers.MethodSignatures["java/net/URI.compareTo(Ljava/lang/Object;)I"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  uriCompareTo,
		}

	ghelpers.MethodSignatures["java/net/URI.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriToString,
		}

	ghelpers.MethodSignatures["java/net/URI.toASCIIString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  uriToASCIIString,
		}
}

// GetURIString extracts the raw URI string from a java.net.URI object.
func GetURIString(obj *object.Object) (string, bool) {
	u, ok := getURIData(obj)
	if !ok {
		return "", false
	}
	return u.raw, true
}

func makeURIObject(data *uriData) *object.Object {
	cls := uriClassName
	obj := object.MakeEmptyObjectWithClassName(&cls)
	setURIData(obj, data)
	return obj
}

func setURIData(obj *object.Object, data *uriData) {
	if obj.FieldTable == nil {
		obj.FieldTable = make(map[string]object.Field)
	}
	obj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: data}
}

func getURIData(obj *object.Object) (*uriData, bool) {
	if obj == nil || object.IsNull(obj) || obj.FieldTable == nil {
		return nil, false
	}
	fld, ok := obj.FieldTable["value"]
	if !ok || fld.Fvalue == nil {
		return nil, false
	}
	u, ok := fld.Fvalue.(*uriData)
	return u, ok
}

func extractOptString(arg any) (*string, bool) {
	if arg == nil || object.IsNull(arg) {
		return nil, true
	}
	sObj, ok := arg.(*object.Object)
	if !ok {
		return nil, false
	}
	s := object.GoStringFromStringObject(sObj)
	return &s, true
}

func optStringToJava(s *string) any {
	if s == nil {
		return object.Null
	}
	return object.StringObjectFromGoString(*s)
}

func optDecodedStringToJava(s *string) any {
	if s == nil {
		return object.Null
	}
	return object.StringObjectFromGoString(decodePercent(*s))
}

func strPtr(s string) *string {
	return &s
}

// --- Parsing & Validation ---

func isHexDigit(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

func hexVal(b byte) byte {
	switch {
	case b >= '0' && b <= '9':
		return b - '0'
	case b >= 'a' && b <= 'f':
		return b - 'a' + 10
	case b >= 'A' && b <= 'F':
		return b - 'A' + 10
	default:
		return 0
	}
}

func decodePercent(s string) string {
	if !strings.ContainsRune(s, '%') {
		return s
	}
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) && isHexDigit(s[i+1]) && isHexDigit(s[i+2]) {
			out = append(out, (hexVal(s[i+1])<<4)|hexVal(s[i+2]))
			i += 2
		} else {
			out = append(out, s[i])
		}
	}
	return string(out)
}

func isIllegalURIChar(r rune) bool {
	if r <= 0x20 || r == 0x7f {
		return true
	}
	switch r {
	case '<', '>', '"', '{', '}', '|', '\\', '^', '`':
		return true
	}
	if r > 0x7f && (unicode.IsSpace(r) || unicode.IsControl(r)) {
		return true
	}
	return false
}

func validateURIChars(input string) (int, string) {
	for i := 0; i < len(input); i++ {
		b := input[i]
		if b == '%' {
			if i+2 >= len(input) || !isHexDigit(input[i+1]) || !isHexDigit(input[i+2]) {
				return i, "Malformed escape pair"
			}
			i += 2
			continue
		}
		if b < 0x80 {
			if isIllegalURIChar(rune(b)) {
				return i, "Illegal character in URI"
			}
		}
	}
	for idx, r := range input {
		if r >= 0x80 && isIllegalURIChar(r) {
			return idx, "Illegal character in URI"
		}
	}
	return -1, ""
}

func isValidScheme(s string) (int, string) {
	if len(s) == 0 {
		return 0, "Expected scheme name"
	}
	c0 := s[0]
	if !((c0 >= 'a' && c0 <= 'z') || (c0 >= 'A' && c0 <= 'Z')) {
		return 0, "Illegal character in scheme name"
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '+' || c == '-' || c == '.') {
			return i, "Illegal character in scheme name"
		}
	}
	return -1, ""
}

func isValidHostLabel(host string) bool {
	if host == "" {
		return false
	}
	if strings.HasPrefix(host, "[") {
		if !strings.HasSuffix(host, "]") || len(host) < 3 {
			return false
		}
		inner := host[1 : len(host)-1]
		for i := 0; i < len(inner); i++ {
			c := inner[i]
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F') || c == ':' || c == '.' || c == '%') {
				return false
			}
		}
		return true
	}
	// Domain name or IPv4 address: must not contain percent-encoding or whitespace or invalid chars
	for i := 0; i < len(host); i++ {
		c := host[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '.') {
			return false
		}
	}
	if strings.HasPrefix(host, "-") || strings.HasSuffix(host, "-") || strings.HasPrefix(host, ".") {
		return false
	}
	return true
}

// parseServerAuthorityStr attempts to parse authority as [userinfo@]host[:port].
// Returns (userInfo, host, port, ok, errReason).
func parseServerAuthorityStr(auth string) (*string, *string, int32, bool, string) {
	if auth == "" {
		return nil, nil, -1, false, "Empty authority"
	}
	var userInfo *string
	hostPort := auth
	if at := strings.IndexByte(auth, '@'); at >= 0 {
		u := auth[:at]
		userInfo = &u
		hostPort = auth[at+1:]
	}
	if hostPort == "" {
		return nil, nil, -1, false, "Expected host"
	}

	var host string
	var port int32 = -1

	if strings.HasPrefix(hostPort, "[") {
		closeIdx := strings.IndexByte(hostPort, ']')
		if closeIdx < 0 {
			return nil, nil, -1, false, "Closing bracket not found in IPv6 literal"
		}
		host = hostPort[:closeIdx+1]
		rest := hostPort[closeIdx+1:]
		if rest != "" {
			if rest[0] != ':' {
				return nil, nil, -1, false, "Unexpected character after IPv6 literal"
			}
			portStr := rest[1:]
			if portStr != "" {
				p, err := parsePortString(portStr)
				if err != nil {
					return nil, nil, -1, false, err.Error()
				}
				port = p
			}
		}
	} else {
		colon := strings.LastIndexByte(hostPort, ':')
		if colon >= 0 {
			host = hostPort[:colon]
			portStr := hostPort[colon+1:]
			if portStr != "" {
				p, err := parsePortString(portStr)
				if err != nil {
					return nil, nil, -1, false, err.Error()
				}
				port = p
			}
		} else {
			host = hostPort
		}
	}

	if !isValidHostLabel(host) {
		return nil, nil, -1, false, "Illegal character in hostname"
	}
	return userInfo, &host, port, true, ""
}

func parsePortString(s string) (int32, error) {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return -1, fmt.Errorf("Illegal character in port number")
		}
	}
	v, err := strconv.ParseInt(s, 10, 32)
	if err != nil || v < 0 {
		return -1, fmt.Errorf("Illegal port number")
	}
	return int32(v), nil
}

func parseURI(input string) (*uriData, *ghelpers.GErrBlk) {
	if idx, reason := validateURIChars(input); idx >= 0 {
		return nil, uriSyntaxErr(input, reason, idx)
	}

	u := &uriData{
		raw:  input,
		port: -1,
	}

	beforeFrag := input
	if hash := strings.IndexByte(input, '#'); hash >= 0 {
		frag := input[hash+1:]
		u.rawFrag = &frag
		beforeFrag = input[:hash]
	}

	// Detect scheme: ':' appearing before any '/', '?', '#'
	rest := beforeFrag
	colonIdx := -1
	for i := 0; i < len(beforeFrag); i++ {
		c := beforeFrag[i]
		if c == ':' {
			colonIdx = i
			break
		}
		if c == '/' || c == '?' {
			break
		}
	}

	if colonIdx >= 0 {
		if colonIdx == 0 {
			return nil, uriSyntaxErr(input, "Expected scheme name", 0)
		}
		schemeStr := beforeFrag[:colonIdx]
		if idx, reason := isValidScheme(schemeStr); idx >= 0 {
			return nil, uriSyntaxErr(input, reason, idx)
		}
		u.scheme = &schemeStr
		rest = beforeFrag[colonIdx+1:]
		if rest == "" {
			return nil, uriSyntaxErr(input, "Expected scheme-specific part", colonIdx+1)
		}
	}

	u.rawSSP = rest

	// Opaque URI: has scheme and SSP does not begin with '/'
	if u.scheme != nil && !strings.HasPrefix(rest, "/") {
		u.opaque = true
		return u, nil
	}

	// Hierarchical URI
	hierPart := rest
	if q := strings.IndexByte(rest, '?'); q >= 0 {
		query := rest[q+1:]
		u.rawQuery = &query
		hierPart = rest[:q]
	}

	if strings.HasPrefix(hierPart, "//") {
		afterSlashes := hierPart[2:]
		slash := strings.IndexByte(afterSlashes, '/')
		var authStr, pathStr string
		if slash >= 0 {
			authStr = afterSlashes[:slash]
			pathStr = afterSlashes[slash:]
		} else {
			authStr = afterSlashes
			pathStr = ""
		}
		if authStr == "" {
			// e.g. "file:///tmp" has empty authority -> authority is null in java.net.URI,
			// whereas "http://" with empty authority and empty path is invalid.
			if pathStr == "" && u.rawQuery == nil {
				return nil, uriSyntaxErr(input, "Expected authority", len(input))
			}
		} else {
			u.rawAuth = &authStr
			if userInfo, host, port, ok, _ := parseServerAuthorityStr(authStr); ok {
				u.rawUser = userInfo
				u.host = host
				u.port = port
			}
		}
		u.rawPath = &pathStr
	} else {
		u.rawPath = &hierPart
	}

	return u, nil
}

func uriSyntaxErr(input, reason string, index int) *ghelpers.GErrBlk {
	if index > -1 {
		return ghelpers.GetGErrBlk(excNames.URISyntaxException, fmt.Sprintf("%s at index %d: %s", reason, index, input))
	}
	return ghelpers.GetGErrBlk(excNames.URISyntaxException, fmt.Sprintf("%s: %s", reason, input))
}

// --- Percent encoding for multi-arg constructors & toASCIIString ---

const (
	encUserInfo = 1
	encRegName  = 2
	encPath     = 3
	encQuery    = 4
	encFragment = 5
	encSSP      = 6
)

func isUnreserved(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') ||
		b == '-' || b == '_' || b == '.' || b == '!' || b == '~' || b == '*' || b == '\'' || b == '(' || b == ')'
}

func isAllowedInComponent(b byte, kind int) bool {
	if isUnreserved(b) {
		return true
	}
	switch kind {
	case encUserInfo:
		return b == ';' || b == ':' || b == '&' || b == '=' || b == '+' || b == '$' || b == ','
	case encRegName:
		return b == '$' || b == ',' || b == ';' || b == ':' || b == '@' || b == '&' || b == '=' || b == '+'
	case encPath:
		return b == '/' || b == ':' || b == '@' || b == '&' || b == '=' || b == '+' || b == '$' || b == ',' || b == ';'
	case encQuery, encFragment:
		return b == ';' || b == '/' || b == '?' || b == ':' || b == '@' || b == '&' || b == '=' || b == '+' || b == '$' || b == ',' || b == '[' || b == ']'
	case encSSP:
		return b == ';' || b == '/' || b == '?' || b == ':' || b == '@' || b == '&' || b == '=' || b == '+' || b == '$' || b == ',' || b == '[' || b == ']'
	}
	return false
}

const upperHex = "0123456789ABCDEF"

func quoteComponent(s string, kind int) string {
	var sb strings.Builder
	sb.Grow(len(s))
	for _, r := range s {
		if r < 0x80 {
			b := byte(r)
			if isAllowedInComponent(b, kind) {
				sb.WriteByte(b)
			} else {
				sb.WriteByte('%')
				sb.WriteByte(upperHex[b>>4])
				sb.WriteByte(upperHex[b&0x0f])
			}
		} else if unicode.IsSpace(r) || unicode.IsControl(r) {
			for _, b := range []byte(string(r)) {
				sb.WriteByte('%')
				sb.WriteByte(upperHex[b>>4])
				sb.WriteByte(upperHex[b&0x0f])
			}
		} else {
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

func toASCII(s string) string {
	needsEncode := false
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			needsEncode = true
			break
		}
	}
	if !needsEncode {
		return s
	}
	var sb strings.Builder
	sb.Grow(len(s) + 16)
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b < 0x80 {
			sb.WriteByte(b)
		} else {
			sb.WriteByte('%')
			sb.WriteByte(upperHex[b>>4])
			sb.WriteByte(upperHex[b&0x0f])
		}
	}
	return sb.String()
}

// --- Constructors & Factory ---

func uriInitString(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "URI.<init>: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "URI.<init>: null string")
	}
	strObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "URI.<init>: invalid String argument")
	}
	raw := object.GoStringFromStringObject(strObj)
	u, gerr := parseURI(raw)
	if gerr != nil {
		return gerr
	}
	setURIData(params[0].(*object.Object), u)
	return nil
}

func uriCreate(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "URI.create: null string")
	}
	strObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "URI.create: invalid String argument")
	}
	raw := object.GoStringFromStringObject(strObj)
	u, gerr := parseURI(raw)
	if gerr != nil {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, gerr.ErrMsg)
	}
	return makeURIObject(u)
}

func checkRelativePathInAbsolute(scheme, path *string) *ghelpers.GErrBlk {
	if scheme != nil && path != nil && *path != "" && !strings.HasPrefix(*path, "/") {
		return uriSyntaxErr(*path, "Relative path in absolute URI", 0)
	}
	return nil
}

func uriInit7(params []any) any {
	if len(params) < 8 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "URI.<init>: null receiver")
	}
	scheme, ok1 := extractOptString(params[1])
	userInfo, ok2 := extractOptString(params[2])
	host, ok3 := extractOptString(params[3])
	portVal, ok4 := ghelpers.GetInt64Val(params[4])
	path, ok5 := extractOptString(params[5])
	query, ok6 := extractOptString(params[6])
	fragment, ok7 := extractOptString(params[7])
	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 || !ok6 || !ok7 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "URI.<init>: invalid argument")
	}
	port := int32(portVal)
	if port < -1 {
		return uriSyntaxErr(fmt.Sprintf("%d", port), "Illegal port number", -1)
	}
	if gerr := checkRelativePathInAbsolute(scheme, path); gerr != nil {
		return gerr
	}

	var sb strings.Builder
	if scheme != nil {
		sb.WriteString(*scheme)
		sb.WriteByte(':')
	}
	if host != nil {
		sb.WriteString("//")
		if userInfo != nil {
			sb.WriteString(quoteComponent(*userInfo, encUserInfo))
			sb.WriteByte('@')
		}
		h := *host
		if strings.ContainsRune(h, ':') && !strings.HasPrefix(h, "[") && !strings.HasSuffix(h, "]") {
			sb.WriteByte('[')
			sb.WriteString(h)
			sb.WriteByte(']')
		} else {
			sb.WriteString(h)
		}
		if port != -1 {
			sb.WriteByte(':')
			sb.WriteString(strconv.Itoa(int(port)))
		}
	} else if userInfo != nil || port != -1 {
		return uriSyntaxErr("", "Userinfo or port specified without host", -1)
	}
	if path != nil {
		sb.WriteString(quoteComponent(*path, encPath))
	}
	if query != nil {
		sb.WriteByte('?')
		sb.WriteString(quoteComponent(*query, encQuery))
	}
	if fragment != nil {
		sb.WriteByte('#')
		sb.WriteString(quoteComponent(*fragment, encFragment))
	}

	u, gerr := parseURI(sb.String())
	if gerr != nil {
		return gerr
	}
	setURIData(params[0].(*object.Object), u)
	return nil
}

func uriInit5(params []any) any {
	if len(params) < 6 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "URI.<init>: null receiver")
	}
	scheme, ok1 := extractOptString(params[1])
	authority, ok2 := extractOptString(params[2])
	path, ok3 := extractOptString(params[3])
	query, ok4 := extractOptString(params[4])
	fragment, ok5 := extractOptString(params[5])
	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "URI.<init>: invalid argument")
	}
	if gerr := checkRelativePathInAbsolute(scheme, path); gerr != nil {
		return gerr
	}

	var sb strings.Builder
	if scheme != nil {
		sb.WriteString(*scheme)
		sb.WriteByte(':')
	}
	if authority != nil {
		sb.WriteString("//")
		auth := *authority
		if strings.HasPrefix(auth, "[") {
			if closeIdx := strings.IndexByte(auth, ']'); closeIdx >= 0 {
				sb.WriteString(auth[:closeIdx+1])
				sb.WriteString(quoteComponent(auth[closeIdx+1:], encRegName))
			} else {
				sb.WriteString(quoteComponent(auth, encRegName))
			}
		} else {
			sb.WriteString(quoteComponent(auth, encRegName))
		}
	}
	if path != nil {
		sb.WriteString(quoteComponent(*path, encPath))
	}
	if query != nil {
		sb.WriteByte('?')
		sb.WriteString(quoteComponent(*query, encQuery))
	}
	if fragment != nil {
		sb.WriteByte('#')
		sb.WriteString(quoteComponent(*fragment, encFragment))
	}

	u, gerr := parseURI(sb.String())
	if gerr != nil {
		return gerr
	}
	setURIData(params[0].(*object.Object), u)
	return nil
}

func uriInit4(params []any) any {
	if len(params) < 5 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "URI.<init>: invalid arguments")
	}
	// URI(scheme, host, path, fragment) -> URI(scheme, null, host, -1, path, null, fragment)
	return uriInit7([]any{params[0], params[1], object.Null, params[2], int64(-1), params[3], object.Null, params[4]})
}

func uriInit3(params []any) any {
	if len(params) < 4 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "URI.<init>: null receiver")
	}
	scheme, ok1 := extractOptString(params[1])
	ssp, ok2 := extractOptString(params[2])
	fragment, ok3 := extractOptString(params[3])
	if !ok1 || !ok2 || !ok3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "URI.<init>: invalid argument")
	}

	var sb strings.Builder
	if scheme != nil {
		sb.WriteString(*scheme)
		sb.WriteByte(':')
	}
	if ssp != nil {
		sb.WriteString(quoteComponent(*ssp, encSSP))
	}
	if fragment != nil {
		sb.WriteByte('#')
		sb.WriteString(quoteComponent(*fragment, encFragment))
	}

	u, gerr := parseURI(sb.String())
	if gerr != nil {
		return gerr
	}
	setURIData(params[0].(*object.Object), u)
	return nil
}

func uriInit2(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "URI.<init>: null receiver")
	}
	scheme, ok1 := extractOptString(params[1])
	path, ok2 := extractOptString(params[2])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "URI.<init>: invalid argument")
	}
	var sb strings.Builder
	if scheme != nil {
		sb.WriteString(*scheme)
		sb.WriteByte(':')
	}
	if path != nil {
		sb.WriteString(*path)
	}
	u, gerr := parseURI(sb.String())
	if gerr != nil {
		return gerr
	}
	setURIData(params[0].(*object.Object), u)
	return nil
}

// --- Accessors ---

func requireURI(params []any, method string) (*uriData, *ghelpers.GErrBlk) {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, method+": null receiver")
	}
	u, ok := getURIData(params[0].(*object.Object))
	if !ok {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalStateException, method+": uninitialized URI")
	}
	return u, nil
}

func uriGetScheme(params []any) any {
	u, gerr := requireURI(params, "URI.getScheme")
	if gerr != nil {
		return gerr
	}
	return optStringToJava(u.scheme)
}

func uriIsAbsolute(params []any) any {
	u, gerr := requireURI(params, "URI.isAbsolute")
	if gerr != nil {
		return gerr
	}
	if u.scheme != nil {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func uriIsOpaque(params []any) any {
	u, gerr := requireURI(params, "URI.isOpaque")
	if gerr != nil {
		return gerr
	}
	if u.opaque {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func uriGetRawSSP(params []any) any {
	u, gerr := requireURI(params, "URI.getRawSchemeSpecificPart")
	if gerr != nil {
		return gerr
	}
	return object.StringObjectFromGoString(u.rawSSP)
}

func uriGetSSP(params []any) any {
	u, gerr := requireURI(params, "URI.getSchemeSpecificPart")
	if gerr != nil {
		return gerr
	}
	return object.StringObjectFromGoString(decodePercent(u.rawSSP))
}

func uriGetRawAuthority(params []any) any {
	u, gerr := requireURI(params, "URI.getRawAuthority")
	if gerr != nil {
		return gerr
	}
	return optStringToJava(u.rawAuth)
}

func uriGetAuthority(params []any) any {
	u, gerr := requireURI(params, "URI.getAuthority")
	if gerr != nil {
		return gerr
	}
	return optDecodedStringToJava(u.rawAuth)
}

func uriGetRawUserInfo(params []any) any {
	u, gerr := requireURI(params, "URI.getRawUserInfo")
	if gerr != nil {
		return gerr
	}
	return optStringToJava(u.rawUser)
}

func uriGetUserInfo(params []any) any {
	u, gerr := requireURI(params, "URI.getUserInfo")
	if gerr != nil {
		return gerr
	}
	return optDecodedStringToJava(u.rawUser)
}

func uriGetHost(params []any) any {
	u, gerr := requireURI(params, "URI.getHost")
	if gerr != nil {
		return gerr
	}
	return optStringToJava(u.host)
}

func uriGetPort(params []any) any {
	u, gerr := requireURI(params, "URI.getPort")
	if gerr != nil {
		return gerr
	}
	return int64(u.port)
}

func uriGetRawPath(params []any) any {
	u, gerr := requireURI(params, "URI.getRawPath")
	if gerr != nil {
		return gerr
	}
	return optStringToJava(u.rawPath)
}

func uriGetPath(params []any) any {
	u, gerr := requireURI(params, "URI.getPath")
	if gerr != nil {
		return gerr
	}
	return optDecodedStringToJava(u.rawPath)
}

func uriGetRawQuery(params []any) any {
	u, gerr := requireURI(params, "URI.getRawQuery")
	if gerr != nil {
		return gerr
	}
	return optStringToJava(u.rawQuery)
}

func uriGetQuery(params []any) any {
	u, gerr := requireURI(params, "URI.getQuery")
	if gerr != nil {
		return gerr
	}
	return optDecodedStringToJava(u.rawQuery)
}

func uriGetRawFragment(params []any) any {
	u, gerr := requireURI(params, "URI.getRawFragment")
	if gerr != nil {
		return gerr
	}
	return optStringToJava(u.rawFrag)
}

func uriGetFragment(params []any) any {
	u, gerr := requireURI(params, "URI.getFragment")
	if gerr != nil {
		return gerr
	}
	return optDecodedStringToJava(u.rawFrag)
}

func uriToString(params []any) any {
	u, gerr := requireURI(params, "URI.toString")
	if gerr != nil {
		return gerr
	}
	return object.StringObjectFromGoString(u.raw)
}

func uriToASCIIString(params []any) any {
	u, gerr := requireURI(params, "URI.toASCIIString")
	if gerr != nil {
		return gerr
	}
	return object.StringObjectFromGoString(toASCII(u.raw))
}

// --- parseServerAuthority, normalize, resolve, relativize ---

func uriParseServerAuthority(params []any) any {
	u, gerr := requireURI(params, "URI.parseServerAuthority")
	if gerr != nil {
		return gerr
	}
	if u.host != nil || u.rawAuth == nil {
		return params[0]
	}
	_, _, _, ok, reason := parseServerAuthorityStr(*u.rawAuth)
	if !ok {
		return uriSyntaxErr(u.raw, reason, -1)
	}
	return params[0]
}

func buildHierarchicalRaw(scheme, rawAuth *string, rawPath string, rawQuery, rawFrag *string) string {
	var sb strings.Builder
	if scheme != nil {
		sb.WriteString(*scheme)
		sb.WriteByte(':')
	}
	if rawAuth != nil {
		sb.WriteString("//")
		sb.WriteString(*rawAuth)
	}
	sb.WriteString(rawPath)
	if rawQuery != nil {
		sb.WriteByte('?')
		sb.WriteString(*rawQuery)
	}
	if rawFrag != nil {
		sb.WriteByte('#')
		sb.WriteString(*rawFrag)
	}
	return sb.String()
}

func normalizePath(path string) string {
	if path == "" {
		return ""
	}
	isAbs := strings.HasPrefix(path, "/")
	trailingSlash := strings.HasSuffix(path, "/") || strings.HasSuffix(path, "/.") || strings.HasSuffix(path, "/..") || path == "." || path == ".."

	parts := strings.Split(path, "/")
	stack := make([]string, 0, len(parts))
	for _, seg := range parts {
		if seg == "" || seg == "." {
			continue
		}
		if seg == ".." {
			if len(stack) > 0 && stack[len(stack)-1] != ".." {
				stack = stack[:len(stack)-1]
			} else if !isAbs {
				stack = append(stack, "..")
			}
			continue
		}
		stack = append(stack, seg)
	}

	var sb strings.Builder
	if isAbs {
		sb.WriteByte('/')
	} else if len(stack) > 0 && strings.ContainsRune(stack[0], ':') {
		sb.WriteString("./")
	}
	sb.WriteString(strings.Join(stack, "/"))
	if trailingSlash && sb.Len() > 0 && !strings.HasSuffix(sb.String(), "/") {
		sb.WriteByte('/')
	}
	return sb.String()
}

func normalizeURIData(u *uriData) *uriData {
	if u.opaque || u.rawPath == nil {
		return u
	}
	np := normalizePath(*u.rawPath)
	if np == *u.rawPath {
		return u
	}
	raw := buildHierarchicalRaw(u.scheme, u.rawAuth, np, u.rawQuery, u.rawFrag)
	parsed, gerr := parseURI(raw)
	if gerr != nil {
		return u
	}
	return parsed
}

func uriNormalize(params []any) any {
	u, gerr := requireURI(params, "URI.normalize")
	if gerr != nil {
		return gerr
	}
	norm := normalizeURIData(u)
	if norm == u {
		return params[0]
	}
	return makeURIObject(norm)
}

func resolveURIData(base, child *uriData) *uriData {
	if child.opaque || base.opaque {
		return child
	}
	// Empty URI with only fragment
	if child.scheme == nil && child.rawAuth == nil && (child.rawPath == nil || *child.rawPath == "") && child.rawQuery == nil {
		if child.rawFrag != nil {
			raw := buildHierarchicalRaw(base.scheme, base.rawAuth, derefStr(base.rawPath), base.rawQuery, child.rawFrag)
			if parsed, gerr := parseURI(raw); gerr == nil {
				return parsed
			}
		}
		return base
	}
	if child.scheme != nil {
		return child
	}
	var auth *string
	var path string
	var query *string
	if child.rawAuth != nil {
		auth = child.rawAuth
		path = derefStr(child.rawPath)
		query = child.rawQuery
	} else {
		auth = base.rawAuth
		cp := derefStr(child.rawPath)
		if cp == "" {
			path = derefStr(base.rawPath)
			if child.rawQuery != nil {
				query = child.rawQuery
			} else {
				query = base.rawQuery
			}
		} else {
			if strings.HasPrefix(cp, "/") {
				path = normalizePath(cp)
			} else {
				bp := derefStr(base.rawPath)
				lastSlash := strings.LastIndexByte(bp, '/')
				if lastSlash >= 0 {
					path = normalizePath(bp[:lastSlash+1] + cp)
				} else {
					path = normalizePath(cp)
				}
			}
			query = child.rawQuery
		}
	}
	raw := buildHierarchicalRaw(base.scheme, auth, path, query, child.rawFrag)
	if parsed, gerr := parseURI(raw); gerr == nil {
		return parsed
	}
	return child
}

func uriResolveURI(params []any) any {
	base, gerr := requireURI(params, "URI.resolve")
	if gerr != nil {
		return gerr
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "URI.resolve: null uri")
	}
	childObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "URI.resolve: invalid URI argument")
	}
	child, ok := getURIData(childObj)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "URI.resolve: uninitialized URI argument")
	}
	res := resolveURIData(base, child)
	if res == base {
		return params[0]
	}
	if res == child {
		return params[1]
	}
	return makeURIObject(res)
}

func uriResolveString(params []any) any {
	base, gerr := requireURI(params, "URI.resolve")
	if gerr != nil {
		return gerr
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "URI.resolve: null string")
	}
	strObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "URI.resolve: invalid String argument")
	}
	child, gerr := parseURI(object.GoStringFromStringObject(strObj))
	if gerr != nil {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, gerr.ErrMsg)
	}
	res := resolveURIData(base, child)
	if res == base {
		return params[0]
	}
	return makeURIObject(res)
}

func uriRelativize(params []any) any {
	base, gerr := requireURI(params, "URI.relativize")
	if gerr != nil {
		return gerr
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "URI.relativize: null uri")
	}
	childObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "URI.relativize: invalid URI argument")
	}
	child, ok := getURIData(childObj)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "URI.relativize: uninitialized URI argument")
	}
	if base.opaque || child.opaque {
		return params[1]
	}
	if !equalOptStringIgnoreCase(base.scheme, child.scheme) || !equalOptStringPercent(base.rawAuth, child.rawAuth) {
		return params[1]
	}
	bn := normalizeURIData(base)
	cn := normalizeURIData(child)
	bp := derefStr(bn.rawPath)
	cp := derefStr(cn.rawPath)
	if bp != "" && !strings.HasSuffix(bp, "/") {
		bp += "/"
	}
	if !strings.HasPrefix(cp, bp) {
		return params[1]
	}
	relPath := cp[len(bp):]
	raw := buildHierarchicalRaw(nil, nil, relPath, cn.rawQuery, cn.rawFrag)
	if parsed, gerr := parseURI(raw); gerr == nil {
		return makeURIObject(parsed)
	}
	return params[1]
}

// --- equals, hashCode, compareTo ---

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func equalOptStringIgnoreCase(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return strings.EqualFold(*a, *b)
}

// normalizePercentCase normalizes %xx hex digits to uppercase for comparison/hashing.
func normalizePercentCase(s string) string {
	if !strings.ContainsRune(s, '%') {
		return s
	}
	b := []byte(s)
	for i := 0; i < len(b); i++ {
		if b[i] == '%' && i+2 < len(b) {
			if b[i+1] >= 'a' && b[i+1] <= 'f' {
				b[i+1] -= 'a' - 'A'
			}
			if b[i+2] >= 'a' && b[i+2] <= 'f' {
				b[i+2] -= 'a' - 'A'
			}
			i += 2
		}
	}
	return string(b)
}

func equalOptStringPercent(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return normalizePercentCase(*a) == normalizePercentCase(*b)
}

func uriEquals(params []any) any {
	a, gerr := requireURI(params, "URI.equals")
	if gerr != nil {
		return gerr
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return types.JavaBoolFalse
	}
	otherObj, ok := params[1].(*object.Object)
	if !ok {
		return types.JavaBoolFalse
	}
	b, ok := getURIData(otherObj)
	if !ok {
		return types.JavaBoolFalse
	}
	if a == b {
		return types.JavaBoolTrue
	}
	if a.opaque != b.opaque {
		return types.JavaBoolFalse
	}
	if !equalOptStringIgnoreCase(a.scheme, b.scheme) {
		return types.JavaBoolFalse
	}
	if !equalOptStringPercent(a.rawFrag, b.rawFrag) {
		return types.JavaBoolFalse
	}
	if a.opaque {
		if normalizePercentCase(a.rawSSP) == normalizePercentCase(b.rawSSP) {
			return types.JavaBoolTrue
		}
		return types.JavaBoolFalse
	}
	if !equalOptStringPercent(a.rawPath, b.rawPath) || !equalOptStringPercent(a.rawQuery, b.rawQuery) {
		return types.JavaBoolFalse
	}
	if a.host != nil && b.host != nil {
		if a.port != b.port || !equalOptStringIgnoreCase(a.host, b.host) || !equalOptStringPercent(a.rawUser, b.rawUser) {
			return types.JavaBoolFalse
		}
		return types.JavaBoolTrue
	}
	if a.host != nil || b.host != nil {
		return types.JavaBoolFalse
	}
	if equalOptStringPercent(a.rawAuth, b.rawAuth) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func hashStr32(h int32, s string) int32 {
	for i := 0; i < len(s); i++ {
		h = 31*h + int32(s[i])
	}
	return h
}

func uriHashCode(params []any) any {
	u, gerr := requireURI(params, "URI.hashCode")
	if gerr != nil {
		return gerr
	}
	var h int32
	if u.scheme != nil {
		h = hashStr32(h, strings.ToLower(*u.scheme))
	}
	if u.opaque {
		h = hashStr32(h, normalizePercentCase(u.rawSSP))
	} else {
		if u.host != nil {
			if u.rawUser != nil {
				h = hashStr32(h, normalizePercentCase(*u.rawUser))
			}
			h = hashStr32(h, strings.ToLower(*u.host))
			h = 31*h + u.port
		} else if u.rawAuth != nil {
			h = hashStr32(h, normalizePercentCase(*u.rawAuth))
		}
		if u.rawPath != nil {
			h = hashStr32(h, normalizePercentCase(*u.rawPath))
		}
		if u.rawQuery != nil {
			h = hashStr32(h, normalizePercentCase(*u.rawQuery))
		}
	}
	if u.rawFrag != nil {
		h = hashStr32(h, normalizePercentCase(*u.rawFrag))
	}
	return int64(h)
}

func cmpOptString(a, b *string, ignoreCase bool) int {
	if a == nil && b == nil {
		return 0
	}
	if a == nil {
		return -1
	}
	if b == nil {
		return 1
	}
	sa, sb := *a, *b
	if ignoreCase {
		sa = strings.ToLower(sa)
		sb = strings.ToLower(sb)
	}
	return strings.Compare(sa, sb)
}

func uriCompareTo(params []any) any {
	a, gerr := requireURI(params, "URI.compareTo")
	if gerr != nil {
		return gerr
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "URI.compareTo: null argument")
	}
	otherObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.ClassCastException, "URI.compareTo: not a URI")
	}
	b, ok := getURIData(otherObj)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.ClassCastException, "URI.compareTo: not a URI")
	}

	if c := cmpOptString(a.scheme, b.scheme, true); c != 0 {
		return int64(c)
	}
	if a.opaque != b.opaque {
		if a.opaque {
			return int64(1)
		}
		return int64(-1)
	}
	if a.opaque {
		if c := strings.Compare(a.rawSSP, b.rawSSP); c != 0 {
			return int64(c)
		}
		return int64(cmpOptString(a.rawFrag, b.rawFrag, false))
	}
	if a.host != nil && b.host != nil {
		if c := cmpOptString(a.rawUser, b.rawUser, false); c != 0 {
			return int64(c)
		}
		if c := cmpOptString(a.host, b.host, true); c != 0 {
			return int64(c)
		}
		if a.port != b.port {
			if a.port < b.port {
				return int64(-1)
			}
			return int64(1)
		}
	} else if c := cmpOptString(a.rawAuth, b.rawAuth, false); c != 0 {
		return int64(c)
	}
	if c := cmpOptString(a.rawPath, b.rawPath, false); c != 0 {
		return int64(c)
	}
	if c := cmpOptString(a.rawQuery, b.rawQuery, false); c != 0 {
		return int64(c)
	}
	return int64(cmpOptString(a.rawFrag, b.rawFrag, false))
}
