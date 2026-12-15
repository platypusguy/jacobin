/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by  the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaNet

import (
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
	"net"
	"strings"
)

const inetSocketAddressClassName = "java/net/InetSocketAddress"

func Load_Net_InetSocketAddress() {

	ghelpers.MethodSignatures["java/net/InetSocketAddress.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/net/InetSocketAddress.<init>(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  inetSocketAddressInitPort,
		}

	ghelpers.MethodSignatures["java/net/InetSocketAddress.<init>(Ljava/lang/String;I)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  inetSocketAddressInitHostPort,
		}

	ghelpers.MethodSignatures["java/net/InetSocketAddress.<init>(Ljava/net/InetAddress;I)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  inetSocketAddressInitAddrPort,
		}

	ghelpers.MethodSignatures["java/net/InetSocketAddress.createUnresolved(Ljava/lang/String;I)Ljava/net/InetSocketAddress;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  inetSocketAddressCreateUnresolved,
		}

	ghelpers.MethodSignatures["java/net/InetSocketAddress.equals(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  inetSocketAddressEquals,
		}

	ghelpers.MethodSignatures["java/net/InetSocketAddress.getAddress()Ljava/net/InetAddress;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetSocketAddressGetAddress,
		}

	ghelpers.MethodSignatures["java/net/InetSocketAddress.getHostName()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetSocketAddressGetHostName,
		}

	ghelpers.MethodSignatures["java/net/InetSocketAddress.getHostString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetSocketAddressGetHostString,
		}

	ghelpers.MethodSignatures["java/net/InetSocketAddress.getPort()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetSocketAddressGetPort,
		}

	ghelpers.MethodSignatures["java/net/InetSocketAddress.hashCode()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetSocketAddressHashCode,
		}

	ghelpers.MethodSignatures["java/net/InetSocketAddress.isUnresolved()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetSocketAddressIsUnresolved,
		}

	ghelpers.MethodSignatures["java/net/InetSocketAddress.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  inetSocketAddressToString,
		}
}

func validatePort(port int64) *ghelpers.GErrBlk {
	if port < 0 || port > 0xFFFF {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("port out of range:%d", port))
	}
	return nil
}

func makeInetSocketAddressObject(addr *object.Object, hostname string, port int64) *object.Object {
	className := inetSocketAddressClassName
	obj := object.MakeEmptyObjectWithClassName(&className)
	setInetSocketAddressFields(obj, addr, hostname, port)
	return obj
}

func setInetSocketAddressFields(obj *object.Object, addr *object.Object, hostname string, port int64) {
	if obj.FieldTable == nil {
		obj.FieldTable = make(map[string]object.Field)
	}
	var addrVal any = object.Null
	if addr != nil && !object.IsNull(addr) {
		addrVal = addr
	}
	obj.FieldTable["addr"] = object.Field{Ftype: "Ljava/net/InetAddress;", Fvalue: addrVal}
	obj.FieldTable["hostname"] = object.Field{Ftype: types.StringClassName, Fvalue: hostname}
	obj.FieldTable["port"] = object.Field{Ftype: types.Int, Fvalue: port}
}

func extractInetSocketAddress(obj *object.Object) (*object.Object, string, int64, bool) {
	if obj == nil || object.IsNull(obj) || obj.FieldTable == nil {
		return nil, "", 0, false
	}
	portFld, ok := obj.FieldTable["port"]
	if !ok {
		return nil, "", 0, false
	}
	port, _ := ghelpers.GetInt64Val(portFld.Fvalue)
	var addr *object.Object
	if aFld, ok := obj.FieldTable["addr"]; ok && aFld.Fvalue != nil && !object.IsNull(aFld.Fvalue) {
		addr, _ = aFld.Fvalue.(*object.Object)
	}
	hostname := ""
	if hFld, ok := obj.FieldTable["hostname"]; ok {
		hostname, _ = hFld.Fvalue.(string)
	}
	return addr, hostname, port, true
}

func inetSocketAddressInitPort(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "InetSocketAddress.<init>: null receiver")
	}
	port, _ := ghelpers.GetInt64Val(params[1])
	if errBlk := validatePort(port); errBlk != nil {
		return errBlk
	}
	self := params[0].(*object.Object)
	setInetSocketAddressFields(self, makeWildcardInetAddress(), "", port)
	return nil
}

func inetSocketAddressInitAddrPort(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "InetSocketAddress.<init>: null receiver")
	}
	port, _ := ghelpers.GetInt64Val(params[2])
	if errBlk := validatePort(port); errBlk != nil {
		return errBlk
	}
	self := params[0].(*object.Object)
	var addr *object.Object
	if params[1] == nil || object.IsNull(params[1]) {
		addr = makeWildcardInetAddress()
	} else {
		var ok bool
		addr, ok = params[1].(*object.Object)
		if !ok {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "InetSocketAddress.<init>: invalid InetAddress")
		}
	}
	setInetSocketAddressFields(self, addr, "", port)
	return nil
}

func inetSocketAddressInitHostPort(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "InetSocketAddress.<init>: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hostname can't be null")
	}
	hostObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hostname can't be null")
	}
	hostname := object.GoStringFromStringObject(hostObj)
	port, _ := ghelpers.GetInt64Val(params[2])
	if errBlk := validatePort(port); errBlk != nil {
		return errBlk
	}
	self := params[0].(*object.Object)

	addrs, errBlk := resolveHostToInetAddresses(hostname)
	if errBlk != nil {
		// Per JDK spec: if resolution fails, create an unresolved InetSocketAddress.
		setInetSocketAddressFields(self, nil, hostname, port)
		return nil
	}
	setInetSocketAddressFields(self, addrs[0], "", port)
	return nil
}

func inetSocketAddressCreateUnresolved(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hostname can't be null")
	}
	hostObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "hostname can't be null")
	}
	hostname := object.GoStringFromStringObject(hostObj)
	port, _ := ghelpers.GetInt64Val(params[1])
	if errBlk := validatePort(port); errBlk != nil {
		return errBlk
	}
	return makeInetSocketAddressObject(nil, hostname, port)
}

func inetSocketAddressGetAddress(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "InetSocketAddress.getAddress: null receiver")
	}
	addr, _, _, ok := extractInetSocketAddress(params[0].(*object.Object))
	if !ok || addr == nil || object.IsNull(addr) {
		return object.Null
	}
	return addr
}

func inetSocketAddressGetPort(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "InetSocketAddress.getPort: null receiver")
	}
	_, _, port, _ := extractInetSocketAddress(params[0].(*object.Object))
	return port
}

func inetSocketAddressIsUnresolved(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return types.JavaBoolTrue
	}
	addr, _, _, ok := extractInetSocketAddress(params[0].(*object.Object))
	if !ok || addr == nil || object.IsNull(addr) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func inetSocketAddressGetHostName(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "InetSocketAddress.getHostName: null receiver")
	}
	addr, hostname, _, ok := extractInetSocketAddress(params[0].(*object.Object))
	if !ok {
		return object.Null
	}
	if hostname != "" {
		return object.StringObjectFromGoString(hostname)
	}
	if addr != nil && !object.IsNull(addr) {
		return inetAddressGetHostName([]any{addr})
	}
	return object.Null
}

func inetSocketAddressGetHostString(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "InetSocketAddress.getHostString: null receiver")
	}
	addr, hostname, _, ok := extractInetSocketAddress(params[0].(*object.Object))
	if !ok {
		return object.Null
	}
	if hostname != "" {
		return object.StringObjectFromGoString(hostname)
	}
	if addr != nil && !object.IsNull(addr) {
		h, ip, ok := extractInetAddress(addr)
		if ok {
			if h != "" {
				return object.StringObjectFromGoString(h)
			}
			return object.StringObjectFromGoString(ip.String())
		}
	}
	return object.Null
}

func inetSocketAddressToString(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "InetSocketAddress.toString: null receiver")
	}
	addr, hostname, port, ok := extractInetSocketAddress(params[0].(*object.Object))
	if !ok {
		return object.StringObjectFromGoString("")
	}
	if addr == nil || object.IsNull(addr) {
		return object.StringObjectFromGoString(fmt.Sprintf("%s/<unresolved>:%d", hostname, port))
	}
	h, ip, ok := extractInetAddress(addr)
	if !ok {
		return object.StringObjectFromGoString(fmt.Sprintf("/<unresolved>:%d", port))
	}
	ipStr := ip.String()
	if len(ip) == 16 && strings.Contains(ipStr, ":") {
		ipStr = "[" + ipStr + "]"
	}
	return object.StringObjectFromGoString(fmt.Sprintf("%s/%s:%d", h, ipStr, port))
}

func inetSocketAddressEquals(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) || params[1] == nil || object.IsNull(params[1]) {
		return types.JavaBoolFalse
	}
	self, ok1 := params[0].(*object.Object)
	other, ok2 := params[1].(*object.Object)
	if !ok1 || !ok2 {
		return types.JavaBoolFalse
	}
	addr1, host1, port1, ok1 := extractInetSocketAddress(self)
	addr2, host2, port2, ok2 := extractInetSocketAddress(other)
	if !ok1 || !ok2 || port1 != port2 {
		return types.JavaBoolFalse
	}
	if addr1 != nil && !object.IsNull(addr1) {
		if addr2 == nil || object.IsNull(addr2) {
			return types.JavaBoolFalse
		}
		return inetAddressEquals([]any{addr1, addr2})
	}
	if addr2 != nil && !object.IsNull(addr2) {
		return types.JavaBoolFalse
	}
	return boolToJava(strings.EqualFold(host1, host2))
}

func inetSocketAddressHashCode(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return int64(0)
	}
	addr, hostname, port, ok := extractInetSocketAddress(params[0].(*object.Object))
	if !ok {
		return int64(0)
	}
	var h int32
	if addr != nil && !object.IsNull(addr) {
		ah, _ := ghelpers.GetInt64Val(inetAddressHashCode([]any{addr}))
		h = int32(ah)
	} else if hostname != "" {
		lower := strings.ToLower(hostname)
		for i := 0; i < len(lower); i++ {
			h = 31*h + int32(lower[i])
		}
	}
	return int64(h + int32(port))
}

func netAddrToInetAndPort(a net.Addr) (*object.Object, int) {
	if a == nil {
		return makeWildcardInetAddress(), 0
	}
	if tcpAddr, ok := a.(*net.TCPAddr); ok && tcpAddr != nil {
		return makeInetAddressObject("", tcpAddr.IP), tcpAddr.Port
	}
	host, portStr, err := net.SplitHostPort(a.String())
	if err != nil {
		return makeWildcardInetAddress(), 0
	}
	var port int
	_, _ = fmt.Sscanf(portStr, "%d", &port)
	if ip := net.ParseIP(host); ip != nil {
		return makeInetAddressObject("", ip), port
	}
	return makeWildcardInetAddress(), port
}
