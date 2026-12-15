/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaxNet

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
)

const handshakeCompletedEventClassName = "javax/net/ssl/HandshakeCompletedEvent"

// Load_Javax_Net_Ssl_HandshakeCompletedEvent registers javax/net/ssl/HandshakeCompletedEvent methods.
func Load_Javax_Net_Ssl_HandshakeCompletedEvent() {

	ghelpers.MethodSignatures["javax/net/ssl/HandshakeCompletedEvent.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["javax/net/ssl/HandshakeCompletedEvent.<init>(Ljavax/net/ssl/SSLSocket;Ljavax/net/ssl/SSLSession;)V"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: handshakeCompletedEventInit}

	ghelpers.MethodSignatures["javax/net/ssl/HandshakeCompletedEvent.getSocket()Ljavax/net/ssl/SSLSocket;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: handshakeCompletedEventGetSocket}

	ghelpers.MethodSignatures["javax/net/ssl/HandshakeCompletedEvent.getSource()Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: handshakeCompletedEventGetSocket}

	ghelpers.MethodSignatures["javax/net/ssl/HandshakeCompletedEvent.getSession()Ljavax/net/ssl/SSLSession;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: handshakeCompletedEventGetSession}

	ghelpers.MethodSignatures["javax/net/ssl/HandshakeCompletedEvent.getCipherSuite()Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: handshakeCompletedEventGetCipherSuite}

	ghelpers.MethodSignatures["javax/net/ssl/HandshakeCompletedEvent.getLocalCertificates()[Ljava/security/cert/Certificate;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: handshakeCompletedEventGetLocalCertificates}

	ghelpers.MethodSignatures["javax/net/ssl/HandshakeCompletedEvent.getPeerCertificates()[Ljava/security/cert/Certificate;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: handshakeCompletedEventGetPeerCertificates}

	ghelpers.MethodSignatures["javax/net/ssl/HandshakeCompletedEvent.getPeerPrincipal()Ljava/security/Principal;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: handshakeCompletedEventGetPeerPrincipal}

	ghelpers.MethodSignatures["javax/net/ssl/HandshakeCompletedEvent.getLocalPrincipal()Ljava/security/Principal;"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: handshakeCompletedEventGetLocalPrincipal}
}

func newHandshakeCompletedEventObject(sockObj, sessionObj *object.Object) *object.Object {
	className := handshakeCompletedEventClassName
	obj := object.MakeEmptyObjectWithClassName(&className)
	obj.FieldTable["source"] = object.Field{Ftype: types.Ref, Fvalue: sockObj}
	obj.FieldTable["session"] = object.Field{Ftype: types.Ref, Fvalue: sessionObj}
	return obj
}

func handshakeCompletedEventInit(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HandshakeCompletedEvent.<init>: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "HandshakeCompletedEvent.<init>: null source socket")
	}
	self := params[0].(*object.Object)
	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	self.FieldTable["source"] = object.Field{Ftype: types.Ref, Fvalue: params[1]}
	sess := params[2]
	if sess == nil {
		sess = object.Null
	}
	self.FieldTable["session"] = object.Field{Ftype: types.Ref, Fvalue: sess}
	return nil
}

func handshakeCompletedEventGetSocket(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HandshakeCompletedEvent.getSocket: null receiver")
	}
	self := params[0].(*object.Object)
	if self.FieldTable != nil {
		if fld, ok := self.FieldTable["source"]; ok && fld.Fvalue != nil {
			return fld.Fvalue
		}
	}
	return object.Null
}

func handshakeCompletedEventGetSession(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "HandshakeCompletedEvent.getSession: null receiver")
	}
	self := params[0].(*object.Object)
	if self.FieldTable != nil {
		if fld, ok := self.FieldTable["session"]; ok && fld.Fvalue != nil {
			return fld.Fvalue
		}
	}
	return object.Null
}

func handshakeCompletedEventGetCipherSuite(params []any) any {
	sess := handshakeCompletedEventGetSession(params)
	if errBlk, ok := sess.(*ghelpers.GErrBlk); ok {
		return errBlk
	}
	if sess == nil || object.IsNull(sess) {
		return object.StringObjectFromGoString("SSL_NULL_WITH_NULL_NULL")
	}
	return sslSessionGetCipherSuite([]any{sess})
}

func handshakeCompletedEventGetLocalCertificates(params []any) any {
	sess := handshakeCompletedEventGetSession(params)
	if errBlk, ok := sess.(*ghelpers.GErrBlk); ok {
		return errBlk
	}
	if sess == nil || object.IsNull(sess) {
		return object.Null
	}
	return sslSessionGetLocalCertificates([]any{sess})
}

func handshakeCompletedEventGetPeerCertificates(params []any) any {
	sess := handshakeCompletedEventGetSession(params)
	if errBlk, ok := sess.(*ghelpers.GErrBlk); ok {
		return errBlk
	}
	if sess == nil || object.IsNull(sess) {
		return ghelpers.GetGErrBlk(excNames.SSLPeerUnverifiedException, "peer not authenticated")
	}
	return sslSessionGetPeerCertificates([]any{sess})
}

func handshakeCompletedEventGetPeerPrincipal(params []any) any {
	sess := handshakeCompletedEventGetSession(params)
	if errBlk, ok := sess.(*ghelpers.GErrBlk); ok {
		return errBlk
	}
	if sess == nil || object.IsNull(sess) {
		return ghelpers.GetGErrBlk(excNames.SSLPeerUnverifiedException, "peer not authenticated")
	}
	return sslSessionGetPeerPrincipal([]any{sess})
}

func handshakeCompletedEventGetLocalPrincipal(params []any) any {
	sess := handshakeCompletedEventGetSession(params)
	if errBlk, ok := sess.(*ghelpers.GErrBlk); ok {
		return errBlk
	}
	if sess == nil || object.IsNull(sess) {
		return object.Null
	}
	return sslSessionGetLocalPrincipal([]any{sess})
}
