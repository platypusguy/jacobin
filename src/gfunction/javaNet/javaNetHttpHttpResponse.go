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
	"os"
)

const (
	httpResponseClassName      = "java/net/http/HttpResponse"
	httpBodyHandlerClassName   = "java/net/http/HttpResponse$BodyHandler"
	httpResponseStateFieldName = "httpResponseState"
	httpBodyHandlerFieldName   = "httpBodyHandlerState"
)

type bodyHandlerKind int

const (
	bodyHandlerKindString bodyHandlerKind = iota
	bodyHandlerKindByteArray
	bodyHandlerKindDiscarding
	bodyHandlerKindReplacing
	bodyHandlerKindFile
	bodyHandlerKindInputStream
)

type httpBodyHandlerState struct {
	kind        bodyHandlerKind
	charsetObj  *object.Object
	replacement any
	filePath    string
	pathObj     *object.Object
}

type httpResponseState struct {
	statusCode       int32
	request          *object.Object
	previousResponse *object.Object
	headers          *object.Object
	body             any
	sslSession       *object.Object
	uri              *object.Object
	version          *object.Object
}

func Load_Net_Http_HttpResponse() {
	// java.net.http.HttpResponse
	ghelpers.MethodSignatures["java/net/http/HttpResponse.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse.statusCode()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpResponseStatusCode,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse.request()Ljava/net/http/HttpRequest;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpResponseRequest,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse.previousResponse()Ljava/util/Optional;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpResponsePreviousResponse,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse.headers()Ljava/net/http/HttpHeaders;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpResponseHeaders,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse.body()Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpResponseBody,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse.sslSession()Ljava/util/Optional;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpResponseSslSession,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse.uri()Ljava/net/URI;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpResponseURI,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse.version()Ljava/net/http/HttpClient$Version;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpResponseVersion,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpResponseToString,
		}

	// java.net.http.HttpResponse$BodyHandler
	ghelpers.MethodSignatures["java/net/http/HttpResponse$BodyHandler.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse$BodyHandler.apply(Ljava/net/http/HttpResponse$ResponseInfo;)Ljava/net/http/HttpResponse$BodySubscriber;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  ghelpers.TrapFunction,
		}

	// java.net.http.HttpResponse$BodyHandlers
	ghelpers.MethodSignatures["java/net/http/HttpResponse$BodyHandlers.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse$BodyHandlers.ofString()Ljava/net/http/HttpResponse$BodyHandler;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpBodyHandlersOfString,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse$BodyHandlers.ofString(Ljava/nio/charset/Charset;)Ljava/net/http/HttpResponse$BodyHandler;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpBodyHandlersOfStringCharset,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse$BodyHandlers.ofByteArray()Ljava/net/http/HttpResponse$BodyHandler;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpBodyHandlersOfByteArray,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse$BodyHandlers.discarding()Ljava/net/http/HttpResponse$BodyHandler;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpBodyHandlersDiscarding,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse$BodyHandlers.replacing(Ljava/lang/Object;)Ljava/net/http/HttpResponse$BodyHandler;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpBodyHandlersReplacing,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse$BodyHandlers.ofFile(Ljava/nio/file/Path;)Ljava/net/http/HttpResponse$BodyHandler;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  httpBodyHandlersOfFile,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse$BodyHandlers.ofFile(Ljava/nio/file/Path;[Ljava/nio/file/OpenOption;)Ljava/net/http/HttpResponse$BodyHandler;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  httpBodyHandlersOfFile,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse$BodyHandlers.ofInputStream()Ljava/net/http/HttpResponse$BodyHandler;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  httpBodyHandlersOfInputStream,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse$BodyHandlers.buffering(Ljava/net/http/HttpResponse$BodyHandler;I)Ljava/net/http/HttpResponse$BodyHandler;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  httpBodyHandlersBuffering,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse$BodyHandlers.ofLines()Ljava/net/http/HttpResponse$BodyHandler;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse$BodyHandlers.ofPublisher()Ljava/net/http/HttpResponse$BodyHandler;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse$BodyHandlers.ofByteArrayConsumer(Ljava/util/function/Consumer;)Ljava/net/http/HttpResponse$BodyHandler;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse$BodyHandlers.ofFileDownload(Ljava/nio/file/Path;[Ljava/nio/file/OpenOption;)Ljava/net/http/HttpResponse$BodyHandler;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse$BodyHandlers.fromSubscriber(Ljava/util/concurrent/Flow$Subscriber;)Ljava/net/http/HttpResponse$BodyHandler;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse$BodyHandlers.fromSubscriber(Ljava/util/concurrent/Flow$Subscriber;Ljava/util/function/Function;)Ljava/net/http/HttpResponse$BodyHandler;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse$BodyHandlers.fromLineSubscriber(Ljava/util/concurrent/Flow$Subscriber;)Ljava/net/http/HttpResponse$BodyHandler;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/net/http/HttpResponse$BodyHandlers.fromLineSubscriber(Ljava/util/concurrent/Flow$Subscriber;Ljava/util/function/Function;Ljava/lang/String;)Ljava/net/http/HttpResponse$BodyHandler;"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  ghelpers.TrapFunction,
		}
}

// ----------------------- Internal Helpers -----------------------

func makeBodyHandlerObject(st *httpBodyHandlerState) *object.Object {
	cls := httpBodyHandlerClassName
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable[httpBodyHandlerFieldName] = object.Field{
		Ftype:  types.Ref,
		Fvalue: st,
	}
	return obj
}

func getBodyHandlerState(obj *object.Object) (*httpBodyHandlerState, bool) {
	if obj == nil || object.IsNull(obj) || obj.FieldTable == nil {
		return nil, false
	}
	fld, ok := obj.FieldTable[httpBodyHandlerFieldName]
	if !ok {
		return nil, false
	}
	st, ok := fld.Fvalue.(*httpBodyHandlerState)
	return st, ok && st != nil
}

func makeHttpResponseObject(st *httpResponseState) *object.Object {
	cls := httpResponseClassName
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable[httpResponseStateFieldName] = object.Field{
		Ftype:  types.Ref,
		Fvalue: st,
	}
	return obj
}

func getHttpResponseState(obj *object.Object) (*httpResponseState, bool) {
	if obj == nil || object.IsNull(obj) || obj.FieldTable == nil {
		return nil, false
	}
	fld, ok := obj.FieldTable[httpResponseStateFieldName]
	if !ok {
		return nil, false
	}
	st, ok := fld.Fvalue.(*httpResponseState)
	return st, ok && st != nil
}

func applyHttpBodyHandler(handlerObj *object.Object, bodyBytes []byte) (any, *ghelpers.GErrBlk) {
	st, ok := getBodyHandlerState(handlerObj)
	if !ok {
		return object.StringObjectFromGoString(string(bodyBytes)), nil
	}
	switch st.kind {
	case bodyHandlerKindString:
		return object.StringObjectFromGoString(decodeBytesWithCharset(bodyBytes, st.charsetObj)), nil
	case bodyHandlerKindByteArray:
		jb := object.JavaByteArrayFromGoByteArray(bodyBytes)
		return object.MakePrimitiveObject("[B", "[B", jb), nil
	case bodyHandlerKindDiscarding:
		return object.Null, nil
	case bodyHandlerKindReplacing:
		if st.replacement == nil {
			return object.Null, nil
		}
		return st.replacement, nil
	case bodyHandlerKindFile:
		if err := os.WriteFile(st.filePath, bodyBytes, 0644); err != nil {
			return nil, ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("BodyHandlers.ofFile: %v", err))
		}
		return st.pathObj, nil
	case bodyHandlerKindInputStream:
		cls := "java/io/ByteArrayInputStream"
		bais := object.MakeEmptyObjectWithClassName(&cls)
		jb := object.JavaByteArrayFromGoByteArray(bodyBytes)
		bais.FieldTable["buf"] = object.Field{Ftype: "[B", Fvalue: jb}
		bais.FieldTable["pos"] = object.Field{Ftype: "I", Fvalue: int64(0)}
		bais.FieldTable["mark"] = object.Field{Ftype: "I", Fvalue: int64(0)}
		bais.FieldTable["count"] = object.Field{Ftype: "I", Fvalue: int64(len(jb))}
		return bais, nil
	default:
		return object.Null, nil
	}
}

// ----------------------- HttpResponse$BodyHandlers -----------------------

func httpBodyHandlersOfString([]any) any {
	return makeBodyHandlerObject(&httpBodyHandlerState{
		kind: bodyHandlerKindString,
	})
}

func httpBodyHandlersOfStringCharset(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BodyHandlers.ofString: charset is null")
	}
	csObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BodyHandlers.ofString: invalid Charset")
	}
	return makeBodyHandlerObject(&httpBodyHandlerState{
		kind:       bodyHandlerKindString,
		charsetObj: csObj,
	})
}

func httpBodyHandlersOfByteArray([]any) any {
	return makeBodyHandlerObject(&httpBodyHandlerState{
		kind: bodyHandlerKindByteArray,
	})
}

func httpBodyHandlersDiscarding([]any) any {
	return makeBodyHandlerObject(&httpBodyHandlerState{
		kind: bodyHandlerKindDiscarding,
	})
}

func httpBodyHandlersReplacing(params []any) any {
	var val any = object.Null
	if len(params) >= 1 && params[0] != nil {
		val = params[0]
	}
	return makeBodyHandlerObject(&httpBodyHandlerState{
		kind:        bodyHandlerKindReplacing,
		replacement: val,
	})
}

func httpBodyHandlersOfFile(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BodyHandlers.ofFile: file is null")
	}
	pathObj, ok := params[0].(*object.Object)
	if !ok || pathObj.FieldTable == nil {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BodyHandlers.ofFile: invalid Path")
	}
	fld, ok := pathObj.FieldTable["value"]
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BodyHandlers.ofFile: Path has no value")
	}
	strObj, ok := fld.Fvalue.(*object.Object)
	if !ok || !object.IsStringObject(strObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BodyHandlers.ofFile: invalid Path string")
	}
	return makeBodyHandlerObject(&httpBodyHandlerState{
		kind:     bodyHandlerKindFile,
		filePath: object.GoStringFromStringObject(strObj),
		pathObj:  pathObj,
	})
}

func httpBodyHandlersOfInputStream([]any) any {
	return makeBodyHandlerObject(&httpBodyHandlerState{
		kind: bodyHandlerKindInputStream,
	})
}

func httpBodyHandlersBuffering(params []any) any {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "BodyHandlers.buffering: downstreamHandler is null")
	}
	bufSize, ok := params[1].(int64)
	if !ok || bufSize <= 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "BodyHandlers.buffering: bufferSize must be positive")
	}
	return params[0]
}

// ----------------------- HttpResponse Accessors -----------------------

func requireHttpResponse(params []any, caller string) (*httpResponseState, *ghelpers.GErrBlk) {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, caller+": null response")
	}
	obj, ok := params[0].(*object.Object)
	if !ok {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, caller+": invalid response")
	}
	st, ok := getHttpResponseState(obj)
	if !ok {
		return nil, ghelpers.GetGErrBlk(excNames.IllegalStateException, caller+": response not initialized")
	}
	return st, nil
}

func httpResponseStatusCode(params []any) any {
	st, errBlk := requireHttpResponse(params, "HttpResponse.statusCode")
	if errBlk != nil {
		return errBlk
	}
	return int64(st.statusCode)
}

func httpResponseRequest(params []any) any {
	st, errBlk := requireHttpResponse(params, "HttpResponse.request")
	if errBlk != nil {
		return errBlk
	}
	if st.request == nil {
		return object.Null
	}
	return st.request
}

func httpResponsePreviousResponse(params []any) any {
	st, errBlk := requireHttpResponse(params, "HttpResponse.previousResponse")
	if errBlk != nil {
		return errBlk
	}
	return makeOptionalObject(st.previousResponse)
}

func httpResponseHeaders(params []any) any {
	st, errBlk := requireHttpResponse(params, "HttpResponse.headers")
	if errBlk != nil {
		return errBlk
	}
	if st.headers == nil {
		st.headers = makeHttpHeadersObject(nil)
	}
	return st.headers
}

func httpResponseBody(params []any) any {
	st, errBlk := requireHttpResponse(params, "HttpResponse.body")
	if errBlk != nil {
		return errBlk
	}
	if st.body == nil {
		return object.Null
	}
	return st.body
}

func httpResponseSslSession(params []any) any {
	st, errBlk := requireHttpResponse(params, "HttpResponse.sslSession")
	if errBlk != nil {
		return errBlk
	}
	return makeOptionalObject(st.sslSession)
}

func httpResponseURI(params []any) any {
	st, errBlk := requireHttpResponse(params, "HttpResponse.uri")
	if errBlk != nil {
		return errBlk
	}
	if st.uri == nil {
		return object.Null
	}
	return st.uri
}

func httpResponseVersion(params []any) any {
	st, errBlk := requireHttpResponse(params, "HttpResponse.version")
	if errBlk != nil {
		return errBlk
	}
	ensureHttpClientVersionInited()
	if st.version == nil {
		return httpClientVersionInstances[0]
	}
	return st.version
}

func httpResponseToString(params []any) any {
	st, errBlk := requireHttpResponse(params, "HttpResponse.toString")
	if errBlk != nil {
		return errBlk
	}
	method := "GET"
	uriStr := ""
	if st.request != nil {
		if reqSt, ok := getHttpRequestState(st.request); ok {
			method = reqSt.method
			uriStr = reqSt.uriString
		}
	}
	return object.StringObjectFromGoString(fmt.Sprintf("(%s %s) %d", method, uriStr, st.statusCode))
}
