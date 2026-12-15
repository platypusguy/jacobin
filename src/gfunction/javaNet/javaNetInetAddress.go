/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by  the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaNet

import (
	"bytes"
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
	"net"
	"os"
	"strings"
	"time"
)

const inetAddressClassName = "java/net/InetAddress"

func Load_Net_InetAddress() {

	ghelpers.MethodSignatures["java/net/InetAddress.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.equals(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  inetAddressEquals,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.getAddress()[B"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetAddressGetAddress,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.getAllByName(Ljava/lang/String;)[Ljava/net/InetAddress;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  inetAddressGetAllByName,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.getByAddress([B)Ljava/net/InetAddress;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  inetAddressGetByAddress,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.getByAddress(Ljava/lang/String;[B)Ljava/net/InetAddress;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  inetAddressGetByHostAndAddress,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.getByName(Ljava/lang/String;)Ljava/net/InetAddress;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  inetAddressGetByName,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.getCanonicalHostName()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetAddressGetCanonicalHostName,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.getHostAddress()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetAddressGetHostAddress,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.getHostName()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetAddressGetHostName,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.getLocalHost()Ljava/net/InetAddress;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetAddressGetLocalHost,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.getLoopbackAddress()Ljava/net/InetAddress;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetAddressGetLoopbackAddress,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.hashCode()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetAddressHashCode,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.isAnyLocalAddress()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetAddressIsAnyLocalAddress,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.isLinkLocalAddress()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetAddressIsLinkLocalAddress,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.isLoopbackAddress()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetAddressIsLoopbackAddress,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.isMCGlobal()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetAddressIsMCGlobal,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.isMCLinkLocal()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetAddressIsMCLinkLocal,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.isMCNodeLocal()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetAddressIsMCNodeLocal,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.isMCOrgLocal()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetAddressIsMCOrgLocal,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.isMCSiteLocal()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetAddressIsMCSiteLocal,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.isMulticastAddress()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetAddressIsMulticastAddress,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.isReachable(I)Z"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  inetAddressIsReachable,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.isReachable(Ljava/net/NetworkInterface;II)Z"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  inetAddressIsReachableWithNetIf,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.ofLiteral(Ljava/lang/String;)Ljava/net/InetAddress;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  inetAddressOfLiteral,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.isSiteLocalAddress()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetAddressIsSiteLocalAddress,
		}

	ghelpers.MethodSignatures["java/net/InetAddress.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetAddressToString,
		}
}

func makeInetAddressObject(hostName string, ip net.IP) *object.Object {
	className := inetAddressClassName
	obj := object.MakeEmptyObjectWithClassName(&className)
	raw := normalizeIPBytes(ip)
	obj.FieldTable["hostName"] = object.Field{Ftype: types.StringClassName, Fvalue: hostName}
	obj.FieldTable["address"] = object.Field{Ftype: types.JavaByteArray, Fvalue: raw}
	return obj
}

func normalizeIPBytes(ip net.IP) []byte {
	if ip == nil {
		return []byte{0, 0, 0, 0}
	}
	if ip4 := ip.To4(); ip4 != nil {
		out := make([]byte, 4)
		copy(out, ip4)
		return out
	}
	ip16 := ip.To16()
	if ip16 == nil {
		return []byte{0, 0, 0, 0}
	}
	out := make([]byte, 16)
	copy(out, ip16)
	return out
}

func extractInetAddress(obj *object.Object) (string, net.IP, bool) {
	if obj == nil || object.IsNull(obj) || obj.FieldTable == nil {
		return "", nil, false
	}
	addrFld, ok := obj.FieldTable["address"]
	if !ok {
		return "", nil, false
	}
	raw, ok := addrFld.Fvalue.([]byte)
	if !ok || (len(raw) != 4 && len(raw) != 16) {
		return "", nil, false
	}
	hostName := ""
	if hFld, ok := obj.FieldTable["hostName"]; ok {
		if s, ok := hFld.Fvalue.(string); ok {
			hostName = s
		}
	}
	ipCopy := make([]byte, len(raw))
	copy(ipCopy, raw)
	return hostName, net.IP(ipCopy), true
}

func makeLoopbackInetAddress() *object.Object {
	return makeInetAddressObject("localhost", net.IPv4(127, 0, 0, 1))
}

func makeWildcardInetAddress() *object.Object {
	return makeInetAddressObject("0.0.0.0", net.IPv4zero)
}

func stripIPv6Brackets(s string) string {
	if len(s) >= 2 && s[0] == '[' && s[len(s)-1] == ']' {
		return s[1 : len(s)-1]
	}
	return s
}

func resolveHostToInetAddresses(host string) ([]*object.Object, *ghelpers.GErrBlk) {
	if host == "" {
		return []*object.Object{makeLoopbackInetAddress()}, nil
	}
	trimmed := stripIPv6Brackets(host)
	if ip := net.ParseIP(trimmed); ip != nil {
		return []*object.Object{makeInetAddressObject("", ip)}, nil
	}
	ips, err := net.LookupIP(host)
	if err != nil || len(ips) == 0 {
		msg := host
		if err != nil {
			msg = fmt.Sprintf("%s: %s", host, err.Error())
		}
		return nil, ghelpers.GetGErrBlk(excNames.UnknownHostException, msg)
	}
	// Prefer IPv4 addresses first while preserving order within each family.
	var v4 []*object.Object
	var v6 []*object.Object
	for _, ip := range ips {
		if ip4 := ip.To4(); ip4 != nil {
			v4 = append(v4, makeInetAddressObject(host, ip4))
		} else if ip16 := ip.To16(); ip16 != nil {
			v6 = append(v6, makeInetAddressObject(host, ip16))
		}
	}
	result := append(v4, v6...)
	if len(result) == 0 {
		return nil, ghelpers.GetGErrBlk(excNames.UnknownHostException, host)
	}
	return result, nil
}

func inetAddressGetByName(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return makeLoopbackInetAddress()
	}
	hostObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "InetAddress.getByName: expected String")
	}
	host := object.GoStringFromStringObject(hostObj)
	addrs, errBlk := resolveHostToInetAddresses(host)
	if errBlk != nil {
		return errBlk
	}
	return addrs[0]
}

func inetAddressGetAllByName(params []any) any {
	var host string
	if len(params) >= 1 && params[0] != nil && !object.IsNull(params[0]) {
		hostObj, ok := params[0].(*object.Object)
		if !ok {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "InetAddress.getAllByName: expected String")
		}
		host = object.GoStringFromStringObject(hostObj)
	}
	addrs, errBlk := resolveHostToInetAddresses(host)
	if errBlk != nil {
		return errBlk
	}
	arrObj := object.Make1DimRefArray("java/net/InetAddress;", int64(len(addrs)))
	slice := arrObj.FieldTable["value"].Fvalue.([]*object.Object)
	copy(slice, addrs)
	return arrObj
}

func inetAddressGetByAddress(params []any) any {
	if len(params) < 1 {
		return ghelpers.GetGErrBlk(excNames.UnknownHostException, "addr is of illegal length")
	}
	return inetAddressGetByHostAndAddress([]any{object.Null, params[0]})
}

func inetAddressGetByHostAndAddress(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.UnknownHostException, "addr is of illegal length")
	}
	host := ""
	if params[0] != nil && !object.IsNull(params[0]) {
		if hostObj, ok := params[0].(*object.Object); ok {
			host = stripIPv6Brackets(object.GoStringFromStringObject(hostObj))
		}
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.UnknownHostException, "addr is of illegal length")
	}
	arrObj, ok := params[1].(*object.Object)
	if !ok || arrObj.FieldTable == nil {
		return ghelpers.GetGErrBlk(excNames.UnknownHostException, "addr is of illegal length")
	}
	valFld, ok := arrObj.FieldTable["value"]
	if !ok {
		return ghelpers.GetGErrBlk(excNames.UnknownHostException, "addr is of illegal length")
	}
	var raw []byte
	switch v := valFld.Fvalue.(type) {
	case []types.JavaByte:
		raw = object.GoByteArrayFromJavaByteArray(v)
	case []byte:
		raw = make([]byte, len(v))
		copy(raw, v)
	default:
		return ghelpers.GetGErrBlk(excNames.UnknownHostException, "addr is of illegal length")
	}
	if len(raw) != 4 && len(raw) != 16 {
		return ghelpers.GetGErrBlk(excNames.UnknownHostException, "addr is of illegal length")
	}
	return makeInetAddressObject(host, net.IP(raw))
}

func inetAddressOfLiteral(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "InetAddress.ofLiteral: null literal")
	}
	litObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "InetAddress.ofLiteral: expected String")
	}
	lit := stripIPv6Brackets(object.GoStringFromStringObject(litObj))
	ip := net.ParseIP(lit)
	if ip == nil {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("Invalid IP address literal: %s", lit))
	}
	return makeInetAddressObject("", ip)
}

func inetAddressGetLocalHost([]any) any {
	hostname, err := os.Hostname()
	if err != nil || hostname == "" {
		return makeLoopbackInetAddress()
	}
	ips, err := net.LookupIP(hostname)
	if err == nil && len(ips) > 0 {
		for _, ip := range ips {
			if ip4 := ip.To4(); ip4 != nil {
				return makeInetAddressObject(hostname, ip4)
			}
		}
		return makeInetAddressObject(hostname, ips[0])
	}
	return makeInetAddressObject(hostname, net.IPv4(127, 0, 0, 1))
}

func inetAddressGetLoopbackAddress([]any) any {
	return makeLoopbackInetAddress()
}

func inetAddressGetAddress(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "InetAddress.getAddress: null receiver")
	}
	_, ip, ok := extractInetAddress(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "InetAddress.getAddress: invalid InetAddress")
	}
	jba := object.JavaByteArrayFromGoByteArray(ip)
	return object.MakePrimitiveObject(types.JavaByteArray, types.JavaByteArray, jba)
}

func inetAddressGetHostAddress(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "InetAddress.getHostAddress: null receiver")
	}
	_, ip, ok := extractInetAddress(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "InetAddress.getHostAddress: invalid InetAddress")
	}
	return object.StringObjectFromGoString(ip.String())
}

func inetAddressGetHostName(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "InetAddress.getHostName: null receiver")
	}
	self := params[0].(*object.Object)
	hostName, ip, ok := extractInetAddress(self)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "InetAddress.getHostName: invalid InetAddress")
	}
	if hostName != "" {
		return object.StringObjectFromGoString(hostName)
	}
	names, err := net.LookupAddr(ip.String())
	if err == nil && len(names) > 0 {
		resolved := strings.TrimSuffix(names[0], ".")
		self.FieldTable["hostName"] = object.Field{Ftype: types.StringClassName, Fvalue: resolved}
		return object.StringObjectFromGoString(resolved)
	}
	ipStr := ip.String()
	self.FieldTable["hostName"] = object.Field{Ftype: types.StringClassName, Fvalue: ipStr}
	return object.StringObjectFromGoString(ipStr)
}

func inetAddressGetCanonicalHostName(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "InetAddress.getCanonicalHostName: null receiver")
	}
	_, ip, ok := extractInetAddress(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "InetAddress.getCanonicalHostName: invalid InetAddress")
	}
	names, err := net.LookupAddr(ip.String())
	if err == nil && len(names) > 0 {
		return object.StringObjectFromGoString(strings.TrimSuffix(names[0], "."))
	}
	return object.StringObjectFromGoString(ip.String())
}

func inetAddressToString(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "InetAddress.toString: null receiver")
	}
	hostName, ip, ok := extractInetAddress(params[0].(*object.Object))
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, "InetAddress.toString: invalid InetAddress")
	}
	return object.StringObjectFromGoString(hostName + "/" + ip.String())
}

func inetAddressEquals(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) || params[1] == nil || object.IsNull(params[1]) {
		return types.JavaBoolFalse
	}
	self, ok1 := params[0].(*object.Object)
	other, ok2 := params[1].(*object.Object)
	if !ok1 || !ok2 {
		return types.JavaBoolFalse
	}
	_, ip1, ok1 := extractInetAddress(self)
	_, ip2, ok2 := extractInetAddress(other)
	if !ok1 || !ok2 {
		return types.JavaBoolFalse
	}
	if bytes.Equal(ip1, ip2) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func inetAddressHashCode(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return int64(0)
	}
	_, ip, ok := extractInetAddress(params[0].(*object.Object))
	if !ok {
		return int64(0)
	}
	if len(ip) == 4 {
		h := int32(ip[0])<<24 | int32(ip[1])<<16 | int32(ip[2])<<8 | int32(ip[3])
		return int64(h)
	}
	var hash int32
	for i := 0; i < 16; i += 4 {
		chunk := int32(ip[i])<<24 | int32(ip[i+1])<<16 | int32(ip[i+2])<<8 | int32(ip[i+3])
		hash ^= chunk
	}
	return int64(hash)
}

func boolToJava(b bool) int64 {
	if b {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func inetAddressIsAnyLocalAddress(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	_, ip, ok := extractInetAddress(params[0].(*object.Object))
	if !ok {
		return types.JavaBoolFalse
	}
	return boolToJava(ip.IsUnspecified())
}

func inetAddressIsLoopbackAddress(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	_, ip, ok := extractInetAddress(params[0].(*object.Object))
	if !ok {
		return types.JavaBoolFalse
	}
	return boolToJava(ip.IsLoopback())
}

func inetAddressIsLinkLocalAddress(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	_, ip, ok := extractInetAddress(params[0].(*object.Object))
	if !ok {
		return types.JavaBoolFalse
	}
	return boolToJava(ip.IsLinkLocalUnicast())
}

func inetAddressIsSiteLocalAddress(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	_, ip, ok := extractInetAddress(params[0].(*object.Object))
	if !ok {
		return types.JavaBoolFalse
	}
	if len(ip) == 4 {
		// 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16
		return boolToJava(ip[0] == 10 ||
			(ip[0] == 172 && (ip[1]&0xF0) == 16) ||
			(ip[0] == 192 && ip[1] == 168))
	}
	// IPv6 fec0::/10
	return boolToJava(ip[0] == 0xFE && (ip[1]&0xC0) == 0xC0)
}

func inetAddressIsMulticastAddress(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	_, ip, ok := extractInetAddress(params[0].(*object.Object))
	if !ok {
		return types.JavaBoolFalse
	}
	return boolToJava(ip.IsMulticast())
}

func inetAddressIsMCGlobal(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	_, ip, ok := extractInetAddress(params[0].(*object.Object))
	if !ok {
		return types.JavaBoolFalse
	}
	if len(ip) == 4 {
		// 224.0.1.0 to 238.255.255.255
		return boolToJava((ip[0] >= 224 && ip[0] <= 238) &&
			!(ip[0] == 224 && ip[1] == 0 && ip[2] == 0))
	}
	return boolToJava(ip[0] == 0xFF && (ip[1]&0x0F) == 0x0E)
}

func inetAddressIsMCNodeLocal(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	_, ip, ok := extractInetAddress(params[0].(*object.Object))
	if !ok {
		return types.JavaBoolFalse
	}
	if len(ip) == 4 {
		return types.JavaBoolFalse
	}
	return boolToJava(ip[0] == 0xFF && (ip[1]&0x0F) == 0x01)
}

func inetAddressIsMCLinkLocal(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	_, ip, ok := extractInetAddress(params[0].(*object.Object))
	if !ok {
		return types.JavaBoolFalse
	}
	if len(ip) == 4 {
		// 224.0.0/24
		return boolToJava(ip[0] == 224 && ip[1] == 0 && ip[2] == 0)
	}
	return boolToJava(ip[0] == 0xFF && (ip[1]&0x0F) == 0x02)
}

func inetAddressIsMCSiteLocal(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	_, ip, ok := extractInetAddress(params[0].(*object.Object))
	if !ok {
		return types.JavaBoolFalse
	}
	if len(ip) == 4 {
		// 239.255/16
		return boolToJava(ip[0] == 239 && ip[1] == 255)
	}
	return boolToJava(ip[0] == 0xFF && (ip[1]&0x0F) == 0x05)
}

func inetAddressIsMCOrgLocal(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolFalse
	}
	_, ip, ok := extractInetAddress(params[0].(*object.Object))
	if !ok {
		return types.JavaBoolFalse
	}
	if len(ip) == 4 {
		// 239.192 - 239.195
		return boolToJava(ip[0] == 239 && ip[1] >= 192 && ip[1] <= 195)
	}
	return boolToJava(ip[0] == 0xFF && (ip[1]&0x0F) == 0x08)
}

func inetAddressIsReachable(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "InetAddress.isReachable: null receiver")
	}
	timeout, _ := ghelpers.GetInt64Val(params[1])
	return checkReachable(params[0].(*object.Object), 0, timeout)
}

func inetAddressIsReachableWithNetIf(params []any) any {
	if len(params) < 4 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "InetAddress.isReachable: null receiver")
	}
	ttl, _ := ghelpers.GetInt64Val(params[2])
	timeout, _ := ghelpers.GetInt64Val(params[3])
	return checkReachable(params[0].(*object.Object), ttl, timeout)
}

func checkReachable(self *object.Object, ttl int64, timeoutMs int64) any {
	if ttl < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "ttl can't be negative")
	}
	if timeoutMs < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "timeout can't be negative")
	}
	_, ip, ok := extractInetAddress(self)
	if !ok {
		return types.JavaBoolFalse
	}
	if ip.IsLoopback() {
		return types.JavaBoolTrue
	}
	dur := time.Duration(timeoutMs) * time.Millisecond
	if dur == 0 {
		dur = 5 * time.Second
	}
	addr := net.JoinHostPort(ip.String(), "7")
	conn, err := net.DialTimeout("tcp", addr, dur)
	if err == nil {
		_ = conn.Close()
		return types.JavaBoolTrue
	}
	// Connection refused means the remote host actively responded and is reachable.
	if isConnectionRefused(err) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}
