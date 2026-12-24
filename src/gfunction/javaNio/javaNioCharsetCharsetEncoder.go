/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaNio

import (
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
	"math"
	"unicode/utf16"
	"unicode/utf8"
)

const (
	charsetEncoderClassName = "java/nio/charset/CharsetEncoder"

	encFieldCharset     = "charset"
	encFieldAvgBytes    = "averageBytesPerChar"
	encFieldMaxBytes    = "maxBytesPerChar"
	encFieldReplacement = "replacement"
	encFieldMalformed   = "malformedInputAction"
	encFieldUnmappable  = "unmappableCharacterAction"
	encFieldState       = "$state"
	encFieldWroteBOM    = "$wroteBOM"
)

func Load_Nio_Charset_CharsetEncoder() {
	reg := func(sig string, slots int, fn func([]any) any) {
		ghelpers.MethodSignatures[charsetEncoderClassName+"."+sig] = ghelpers.GMeth{
			ParamSlots: slots,
			GFunction:  fn,
		}
	}

	reg("<clinit>()V", 0, ghelpers.ClinitGeneric)
	reg("<init>(Ljava/nio/charset/Charset;FF)V", 3, charsetEncoderInit3)
	reg("<init>(Ljava/nio/charset/Charset;FF[B)V", 4, charsetEncoderInit4)
	reg("charset()Ljava/nio/charset/Charset;", 0, charsetEncoderCharset)
	reg("replacement()[B", 0, charsetEncoderReplacement)
	reg("replaceWith([B)Ljava/nio/charset/CharsetEncoder;", 1, charsetEncoderReplaceWith)
	reg("implReplaceWith([B)V", 1, ghelpers.JustReturn)
	reg("isLegalReplacement([B)Z", 1, charsetEncoderIsLegalReplacement)
	reg("malformedInputAction()Ljava/nio/charset/CodingErrorAction;", 0, charsetEncoderMalformedInputAction)
	reg("onMalformedInput(Ljava/nio/charset/CodingErrorAction;)Ljava/nio/charset/CharsetEncoder;", 1, charsetEncoderOnMalformedInput)
	reg("implOnMalformedInput(Ljava/nio/charset/CodingErrorAction;)V", 1, ghelpers.JustReturn)
	reg("unmappableCharacterAction()Ljava/nio/charset/CodingErrorAction;", 0, charsetEncoderUnmappableCharacterAction)
	reg("onUnmappableCharacter(Ljava/nio/charset/CodingErrorAction;)Ljava/nio/charset/CharsetEncoder;", 1, charsetEncoderOnUnmappableCharacter)
	reg("implOnUnmappableCharacter(Ljava/nio/charset/CodingErrorAction;)V", 1, ghelpers.JustReturn)
	reg("averageBytesPerChar()F", 0, charsetEncoderAverageBytesPerChar)
	reg("maxBytesPerChar()F", 0, charsetEncoderMaxBytesPerChar)
	reg("encode(Ljava/nio/CharBuffer;Ljava/nio/ByteBuffer;Z)Ljava/nio/charset/CoderResult;", 3, charsetEncoderEncodeIncremental)
	reg("encodeLoop(Ljava/nio/CharBuffer;Ljava/nio/ByteBuffer;)Ljava/nio/charset/CoderResult;", 2, charsetEncoderEncodeLoop)
	reg("flush(Ljava/nio/ByteBuffer;)Ljava/nio/charset/CoderResult;", 1, charsetEncoderFlush)
	reg("implFlush(Ljava/nio/ByteBuffer;)Ljava/nio/charset/CoderResult;", 1, charsetEncoderImplFlush)
	reg("reset()Ljava/nio/charset/CharsetEncoder;", 0, charsetEncoderReset)
	reg("implReset()V", 0, ghelpers.JustReturn)
	reg("encode(Ljava/nio/CharBuffer;)Ljava/nio/ByteBuffer;", 1, charsetEncoderEncodeOneShot)
	reg("canEncode(C)Z", 1, charsetEncoderCanEncodeChar)
	reg("canEncode(Ljava/lang/CharSequence;)Z", 1, charsetEncoderCanEncodeCharSeq)
}

func encoderMetricsForCharset(canonical string) (avg, max float64, repl []byte) {
	switch canonical {
	case "UTF-8":
		return 1.1, 3.0, []byte{'?'}
	case "UTF-16BE":
		return 2.0, 2.0, []byte{0xFF, 0xFD}
	case "UTF-16LE":
		return 2.0, 2.0, []byte{0xFD, 0xFF}
	case "UTF-16":
		return 2.0, 4.0, []byte{0xFF, 0xFD}
	default: // US-ASCII, ISO-8859-1
		return 1.0, 1.0, []byte{'?'}
	}
}

func initCharsetEncoderFields(obj *object.Object, csObj *object.Object, avg, max float64, repl []byte) *ghelpers.GErrBlk {
	if csObj == nil || object.IsNull(csObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder: null charset")
	}
	if avg <= 0 || math.IsNaN(avg) || math.IsInf(avg, 0) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder: Non-positive averageBytesPerChar")
	}
	if max <= 0 || math.IsNaN(max) || math.IsInf(max, 0) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder: Non-positive maxBytesPerChar")
	}
	if avg > max {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder: averageBytesPerChar exceeds maxBytesPerChar")
	}
	if repl == nil {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder: Null replacement")
	}
	if len(repl) == 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder: Empty replacement")
	}
	if float64(len(repl)) > max {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder: Replacement too long")
	}
	replCopy := make([]byte, len(repl))
	copy(replCopy, repl)
	obj.FieldTable[encFieldCharset] = object.Field{Ftype: "L" + charsetClassName + ";", Fvalue: csObj}
	obj.FieldTable[encFieldAvgBytes] = object.Field{Ftype: types.Float, Fvalue: float64(float32(avg))}
	obj.FieldTable[encFieldMaxBytes] = object.Field{Ftype: types.Float, Fvalue: float64(float32(max))}
	obj.FieldTable[encFieldReplacement] = object.Field{Ftype: types.JavaByteArray, Fvalue: replCopy}
	obj.FieldTable[encFieldMalformed] = object.Field{Ftype: "L" + codingErrorActionClassName + ";", Fvalue: getCodingErrorActionReport()}
	obj.FieldTable[encFieldUnmappable] = object.Field{Ftype: "L" + codingErrorActionClassName + ";", Fvalue: getCodingErrorActionReport()}
	obj.FieldTable[encFieldState] = object.Field{Ftype: types.Int, Fvalue: coderStateReset}
	obj.FieldTable[encFieldWroteBOM] = object.Field{Ftype: types.Bool, Fvalue: types.JavaBoolFalse}
	return nil
}

func makeCharsetEncoderForCharset(csObj *object.Object) *object.Object {
	name, ok := getCharsetName(csObj)
	if !ok {
		name = "UTF-8"
	}
	avg, max, repl := encoderMetricsForCharset(name)
	cls := charsetEncoderClassName
	obj := object.MakeEmptyObjectWithClassName(&cls)
	_ = initCharsetEncoderFields(obj, csObj, avg, max, repl)
	return obj
}

func charsetEncoderInit3(params []any) any {
	obj, err := getBufObj(params, "CharsetEncoder.<init>")
	if err != nil {
		return err
	}
	if len(params) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder.<init>: missing arguments")
	}
	csObj, _ := params[1].(*object.Object)
	avg, ok1 := extractFloat64Arg(params[2])
	max, ok2 := extractFloat64Arg(params[3])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder.<init>: invalid float arguments")
	}
	if initErr := initCharsetEncoderFields(obj, csObj, avg, max, []byte{'?'}); initErr != nil {
		return initErr
	}
	return nil
}

func charsetEncoderInit4(params []any) any {
	obj, err := getBufObj(params, "CharsetEncoder.<init>")
	if err != nil {
		return err
	}
	if len(params) < 5 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder.<init>: missing arguments")
	}
	csObj, _ := params[1].(*object.Object)
	avg, ok1 := extractFloat64Arg(params[2])
	max, ok2 := extractFloat64Arg(params[3])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder.<init>: invalid float arguments")
	}
	if params[4] == nil || object.IsNull(params[4]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder.<init>: Null replacement")
	}
	jba, _, bErr := extractJavaByteSlice(params[4], "CharsetEncoder.<init>")
	if bErr != nil {
		return bErr
	}
	repl := object.GoByteArrayFromJavaByteArray(jba)
	if initErr := initCharsetEncoderFields(obj, csObj, avg, max, repl); initErr != nil {
		return initErr
	}
	return nil
}

func encoderGetCharsetObj(encObj *object.Object) *object.Object {
	if fld, ok := encObj.FieldTable[encFieldCharset]; ok {
		if csObj, ok := fld.Fvalue.(*object.Object); ok && csObj != nil && !object.IsNull(csObj) {
			return csObj
		}
	}
	return charsetDefaultCharset(nil).(*object.Object)
}

func encoderGetCharsetName(encObj *object.Object) string {
	if name, ok := getCharsetName(encoderGetCharsetObj(encObj)); ok {
		return name
	}
	return "UTF-8"
}

func encoderGetReplacementBytes(encObj *object.Object) []byte {
	if fld, ok := encObj.FieldTable[encFieldReplacement]; ok {
		if b, ok := fld.Fvalue.([]byte); ok && len(b) > 0 {
			return b
		}
	}
	return []byte{'?'}
}

func encoderActionName(encObj *object.Object, field string) string {
	if fld, ok := encObj.FieldTable[field]; ok {
		if actObj, ok := fld.Fvalue.(*object.Object); ok {
			if name, ok := getCodingErrorActionName(actObj); ok {
				return name
			}
		}
	}
	return "REPORT"
}

func charsetEncoderCharset(params []any) any {
	obj, err := getBufObj(params, "CharsetEncoder.charset")
	if err != nil {
		return err
	}
	return encoderGetCharsetObj(obj)
}

func charsetEncoderReplacement(params []any) any {
	obj, err := getBufObj(params, "CharsetEncoder.replacement")
	if err != nil {
		return err
	}
	repl := encoderGetReplacementBytes(obj)
	arrObj := object.Make1DimArray(object.T_BYTE, int64(len(repl)))
	jba := arrObj.FieldTable["value"].Fvalue.([]types.JavaByte)
	for i, b := range repl {
		jba[i] = types.JavaByte(b)
	}
	return arrObj
}

func isLegalReplacementForCharset(csObj *object.Object, repl []byte) bool {
	if len(repl) == 0 {
		return true
	}
	dec := makeCharsetDecoderForCharset(csObj)
	inBuf := makeByteBufferFromGoBytes(repl)
	outBuf := charBufferAllocate([]any{int64(len(repl)*2 + 4)}).(*object.Object)
	res := charsetDecoderDecodeIncremental([]any{dec, inBuf, outBuf, types.JavaBoolTrue})
	crObj, ok := res.(*object.Object)
	if !ok {
		return false
	}
	t, _ := coderResultTypeAndLen(crObj)
	return t < crTypeMalformed
}

func charsetEncoderIsLegalReplacement(params []any) any {
	obj, err := getBufObj(params, "CharsetEncoder.isLegalReplacement")
	if err != nil {
		return err
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return types.JavaBoolFalse
	}
	jba, _, bErr := extractJavaByteSlice(params[1], "CharsetEncoder.isLegalReplacement")
	if bErr != nil {
		return bErr
	}
	repl := object.GoByteArrayFromJavaByteArray(jba)
	if isLegalReplacementForCharset(encoderGetCharsetObj(obj), repl) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func charsetEncoderReplaceWith(params []any) any {
	obj, err := getBufObj(params, "CharsetEncoder.replaceWith")
	if err != nil {
		return err
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder.replaceWith: Null replacement")
	}
	jba, _, bErr := extractJavaByteSlice(params[1], "CharsetEncoder.replaceWith")
	if bErr != nil {
		return bErr
	}
	if len(jba) == 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder.replaceWith: Empty replacement")
	}
	maxVal := 1.0
	if fld, ok := obj.FieldTable[encFieldMaxBytes]; ok {
		if f, ok := extractFloat64Arg(fld.Fvalue); ok {
			maxVal = f
		}
	}
	if float64(len(jba)) > maxVal {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder.replaceWith: Replacement too long")
	}
	repl := object.GoByteArrayFromJavaByteArray(jba)
	if !isLegalReplacementForCharset(encoderGetCharsetObj(obj), repl) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder.replaceWith: Illegal replacement")
	}
	replCopy := make([]byte, len(repl))
	copy(replCopy, repl)
	obj.FieldTable[encFieldReplacement] = object.Field{Ftype: types.JavaByteArray, Fvalue: replCopy}
	return obj
}

func charsetEncoderMalformedInputAction(params []any) any {
	obj, err := getBufObj(params, "CharsetEncoder.malformedInputAction")
	if err != nil {
		return err
	}
	if fld, ok := obj.FieldTable[encFieldMalformed]; ok && fld.Fvalue != nil {
		return fld.Fvalue
	}
	return getCodingErrorActionReport()
}

func charsetEncoderOnMalformedInput(params []any) any {
	obj, err := getBufObj(params, "CharsetEncoder.onMalformedInput")
	if err != nil {
		return err
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder.onMalformedInput: Null action")
	}
	actObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder.onMalformedInput: invalid action")
	}
	obj.FieldTable[encFieldMalformed] = object.Field{Ftype: "L" + codingErrorActionClassName + ";", Fvalue: actObj}
	return obj
}

func charsetEncoderUnmappableCharacterAction(params []any) any {
	obj, err := getBufObj(params, "CharsetEncoder.unmappableCharacterAction")
	if err != nil {
		return err
	}
	if fld, ok := obj.FieldTable[encFieldUnmappable]; ok && fld.Fvalue != nil {
		return fld.Fvalue
	}
	return getCodingErrorActionReport()
}

func charsetEncoderOnUnmappableCharacter(params []any) any {
	obj, err := getBufObj(params, "CharsetEncoder.onUnmappableCharacter")
	if err != nil {
		return err
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder.onUnmappableCharacter: Null action")
	}
	actObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder.onUnmappableCharacter: invalid action")
	}
	obj.FieldTable[encFieldUnmappable] = object.Field{Ftype: "L" + codingErrorActionClassName + ";", Fvalue: actObj}
	return obj
}

func charsetEncoderAverageBytesPerChar(params []any) any {
	obj, err := getBufObj(params, "CharsetEncoder.averageBytesPerChar")
	if err != nil {
		return err
	}
	if fld, ok := obj.FieldTable[encFieldAvgBytes]; ok {
		if f, ok := extractFloat64Arg(fld.Fvalue); ok {
			return float64(float32(f))
		}
	}
	return float64(float32(1.0))
}

func charsetEncoderMaxBytesPerChar(params []any) any {
	obj, err := getBufObj(params, "CharsetEncoder.maxBytesPerChar")
	if err != nil {
		return err
	}
	if fld, ok := obj.FieldTable[encFieldMaxBytes]; ok {
		if f, ok := extractFloat64Arg(fld.Fvalue); ok {
			return float64(float32(f))
		}
	}
	return float64(float32(1.0))
}

func charsetEncoderReset(params []any) any {
	obj, err := getBufObj(params, "CharsetEncoder.reset")
	if err != nil {
		return err
	}
	bufSetIntField(obj, encFieldState, coderStateReset)
	bufSetBoolField(obj, encFieldWroteBOM, false)
	return obj
}

func charsetEncoderFlush(params []any) any {
	obj, err := getBufObj(params, "CharsetEncoder.flush")
	if err != nil {
		return err
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CharsetEncoder.flush: null output buffer")
	}
	outBuf, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder.flush: invalid output buffer")
	}
	if bufGetBoolField(outBuf, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "CharsetEncoder.flush: output buffer is read-only")
	}
	st := bufGetIntField(obj, encFieldState)
	if st == coderStateEnd {
		bufSetIntField(obj, encFieldState, coderStateFlushed)
		return getCoderResultUnderflow()
	}
	if st == coderStateFlushed {
		return getCoderResultUnderflow()
	}
	return ghelpers.GetGErrBlk(excNames.IllegalStateException, fmt.Sprintf("CharsetEncoder.flush: Current state = %d, new state = FLUSHED", st))
}

func charsetEncoderImplFlush([]any) any {
	return getCoderResultUnderflow()
}

func charsetEncoderEncodeLoop(params []any) any {
	obj, err := getBufObj(params, "CharsetEncoder.encodeLoop")
	if err != nil {
		return err
	}
	if len(params) < 3 || params[1] == nil || object.IsNull(params[1]) || params[2] == nil || object.IsNull(params[2]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CharsetEncoder.encodeLoop: null buffer")
	}
	inBuf, ok1 := params[1].(*object.Object)
	outBuf, ok2 := params[2].(*object.Object)
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder.encodeLoop: invalid buffer")
	}
	res, errBlk := runEncodeLoop(obj, inBuf, outBuf, false)
	if errBlk != nil {
		return errBlk
	}
	return res
}

func charsetEncoderEncodeIncremental(params []any) any {
	obj, err := getBufObj(params, "CharsetEncoder.encode")
	if err != nil {
		return err
	}
	if len(params) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder.encode: missing arguments")
	}
	if params[1] == nil || object.IsNull(params[1]) || params[2] == nil || object.IsNull(params[2]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CharsetEncoder.encode: null buffer")
	}
	inBuf, ok1 := params[1].(*object.Object)
	outBuf, ok2 := params[2].(*object.Object)
	endFlag, ok3 := ghelpers.GetInt64Val(params[3])
	if !ok1 || !ok2 || !ok3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder.encode: invalid arguments")
	}
	if bufGetBoolField(outBuf, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "CharsetEncoder.encode: output buffer is read-only")
	}
	endOfInput := endFlag != types.JavaBoolFalse
	newState := coderStateCoding
	if endOfInput {
		newState = coderStateEnd
	}
	curState := bufGetIntField(obj, encFieldState)
	if curState != coderStateReset && curState != coderStateCoding && !(endOfInput && curState == coderStateEnd) {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, fmt.Sprintf("CharsetEncoder.encode: illegal state transition from %d to %d", curState, newState))
	}
	bufSetIntField(obj, encFieldState, newState)

	return encodeWithErrorHandling(obj, inBuf, outBuf, endOfInput)
}

func encodeWithErrorHandling(encObj, inBuf, outBuf *object.Object, endOfInput bool) any {
	for {
		cr, errBlk := runEncodeLoop(encObj, inBuf, outBuf, endOfInput)
		if errBlk != nil {
			return errBlk
		}
		t, errLen := coderResultTypeAndLen(cr)
		if t == crTypeOverflow {
			return cr
		}
		if t == crTypeUnderflow {
			if endOfInput && bufGetIntField(inBuf, bufFieldLimit)-bufGetIntField(inBuf, bufFieldPosition) > 0 {
				errLen = bufGetIntField(inBuf, bufFieldLimit) - bufGetIntField(inBuf, bufFieldPosition)
				cr = getCoderResultMalformed(errLen)
				t = crTypeMalformed
			} else {
				return cr
			}
		}

		var action string
		if t == crTypeMalformed {
			action = encoderActionName(encObj, encFieldMalformed)
		} else {
			action = encoderActionName(encObj, encFieldUnmappable)
		}
		switch action {
		case "REPORT":
			return cr
		case "IGNORE":
			pos := bufGetIntField(inBuf, bufFieldPosition)
			bufSetIntField(inBuf, bufFieldPosition, pos+errLen)
		case "REPLACE":
			repl := encoderGetReplacementBytes(encObj)
			outSlice, sErr := byteBufferBackingSlice(outBuf)
			if sErr != nil {
				return sErr
			}
			outOff := bufGetIntField(outBuf, bufFieldOffset)
			outPos := bufGetIntField(outBuf, bufFieldPosition)
			outLim := bufGetIntField(outBuf, bufFieldLimit)
			if outLim-outPos < int64(len(repl)) {
				return getCoderResultOverflow()
			}
			for i, b := range repl {
				outSlice[outOff+outPos+int64(i)] = types.JavaByte(b)
			}
			bufSetIntField(outBuf, bufFieldPosition, outPos+int64(len(repl)))
			pos := bufGetIntField(inBuf, bufFieldPosition)
			bufSetIntField(inBuf, bufFieldPosition, pos+errLen)
		default:
			return cr
		}
	}
}

func runEncodeLoop(encObj, inBuf, outBuf *object.Object, endOfInput bool) (*object.Object, *ghelpers.GErrBlk) {
	outSlice, err := byteBufferBackingSlice(outBuf)
	if err != nil {
		return nil, err
	}
	inPos := bufGetIntField(inBuf, bufFieldPosition)
	inLim := bufGetIntField(inBuf, bufFieldLimit)
	outOff := bufGetIntField(outBuf, bufFieldOffset)
	outPos := bufGetIntField(outBuf, bufFieldPosition)
	outLim := bufGetIntField(outBuf, bufFieldLimit)

	defer func() {
		bufSetIntField(inBuf, bufFieldPosition, inPos)
		bufSetIntField(outBuf, bufFieldPosition, outPos)
	}()

	csName := encoderGetCharsetName(encObj)

	if csName == "UTF-16" && inPos < inLim && !bufGetBoolField(encObj, encFieldWroteBOM) {
		if outLim-outPos < 2 {
			return getCoderResultOverflow(), nil
		}
		outSlice[outOff+outPos] = types.JavaByte(-2)   // 0xFE
		outSlice[outOff+outPos+1] = types.JavaByte(-1) // 0xFF
		outPos += 2
		bufSetBoolField(encObj, encFieldWroteBOM, true)
	}

	for inPos < inLim {
		c, rErr := charBufReadAt(inBuf, inPos)
		if rErr != nil {
			return nil, rErr
		}

		// Handle surrogates uniformly across charsets
		var r rune
		consumed := int64(1)
		if c >= 0xD800 && c <= 0xDBFF {
			if inLim-inPos < 2 {
				if endOfInput {
					return getCoderResultMalformed(1), nil
				}
				return getCoderResultUnderflow(), nil
			}
			c2, rErr2 := charBufReadAt(inBuf, inPos+1)
			if rErr2 != nil {
				return nil, rErr2
			}
			if c2 < 0xDC00 || c2 > 0xDFFF {
				return getCoderResultMalformed(1), nil
			}
			r = utf16.DecodeRune(rune(c), rune(c2))
			consumed = 2
		} else if c >= 0xDC00 && c <= 0xDFFF {
			return getCoderResultMalformed(1), nil
		} else {
			r = rune(c)
		}

		switch csName {
		case "US-ASCII":
			if r >= 0x80 {
				return getCoderResultUnmappable(consumed), nil
			}
			if outPos >= outLim {
				return getCoderResultOverflow(), nil
			}
			outSlice[outOff+outPos] = types.JavaByte(byte(r))
			outPos++
			inPos += consumed

		case "ISO-8859-1":
			if r > 0xFF {
				return getCoderResultUnmappable(consumed), nil
			}
			if outPos >= outLim {
				return getCoderResultOverflow(), nil
			}
			outSlice[outOff+outPos] = types.JavaByte(byte(r))
			outPos++
			inPos += consumed

		case "UTF-8":
			var tmp [4]byte
			n := int64(utf8.EncodeRune(tmp[:], r))
			if outLim-outPos < n {
				return getCoderResultOverflow(), nil
			}
			for i := int64(0); i < n; i++ {
				outSlice[outOff+outPos+i] = types.JavaByte(tmp[i])
			}
			outPos += n
			inPos += consumed

		case "UTF-16BE", "UTF-16":
			need := consumed * 2
			if outLim-outPos < need {
				return getCoderResultOverflow(), nil
			}
			outSlice[outOff+outPos] = types.JavaByte(byte(c >> 8))
			outSlice[outOff+outPos+1] = types.JavaByte(byte(c & 0xFF))
			if consumed == 2 {
				c2, _ := charBufReadAt(inBuf, inPos+1)
				outSlice[outOff+outPos+2] = types.JavaByte(byte(c2 >> 8))
				outSlice[outOff+outPos+3] = types.JavaByte(byte(c2 & 0xFF))
			}
			outPos += need
			inPos += consumed

		case "UTF-16LE":
			need := consumed * 2
			if outLim-outPos < need {
				return getCoderResultOverflow(), nil
			}
			outSlice[outOff+outPos] = types.JavaByte(byte(c & 0xFF))
			outSlice[outOff+outPos+1] = types.JavaByte(byte(c >> 8))
			if consumed == 2 {
				c2, _ := charBufReadAt(inBuf, inPos+1)
				outSlice[outOff+outPos+2] = types.JavaByte(byte(c2 & 0xFF))
				outSlice[outOff+outPos+3] = types.JavaByte(byte(c2 >> 8))
			}
			outPos += need
			inPos += consumed

		default:
			return nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder: unsupported charset "+csName)
		}
	}

	return getCoderResultUnderflow(), nil
}

func charsetEncoderEncodeOneShot(params []any) any {
	encObj, err := getBufObj(params, "CharsetEncoder.encode(CharBuffer)")
	if err != nil {
		return err
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CharsetEncoder.encode(CharBuffer): null input buffer")
	}
	inBuf, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder.encode(CharBuffer): invalid input buffer")
	}

	rem := bufGetIntField(inBuf, bufFieldLimit) - bufGetIntField(inBuf, bufFieldPosition)
	if rem < 0 {
		rem = 0
	}
	avg := 1.0
	if fld, ok := encObj.FieldTable[encFieldAvgBytes]; ok {
		if f, ok := extractFloat64Arg(fld.Fvalue); ok && f > 0 {
			avg = f
		}
	}
	n := int64(float64(rem) * avg)
	if encoderGetCharsetName(encObj) == "UTF-16" && rem > 0 {
		n += 2
	}
	if n == 0 && rem > 0 {
		n = 1
	}
	outBuf := byteBufferAllocate([]any{n}).(*object.Object)
	charsetEncoderReset([]any{encObj})

	for {
		res := charsetEncoderEncodeIncremental([]any{encObj, inBuf, outBuf, types.JavaBoolTrue})
		if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
			return errBlk
		}
		crObj := res.(*object.Object)
		t, _ := coderResultTypeAndLen(crObj)
		if t == crTypeUnderflow {
			flRes := charsetEncoderFlush([]any{encObj, outBuf})
			if errBlk, isErr := flRes.(*ghelpers.GErrBlk); isErr {
				return errBlk
			}
			crObj = flRes.(*object.Object)
			t, _ = coderResultTypeAndLen(crObj)
			if t == crTypeUnderflow {
				break
			}
		}
		if t == crTypeOverflow {
			newCap := bufGetIntField(outBuf, bufFieldCapacity)*2 + 1
			newOut := byteBufferAllocate([]any{newCap}).(*object.Object)
			bufferFlip([]any{outBuf})
			byteBufferPutBuffer([]any{newOut, outBuf})
			outBuf = newOut
			continue
		}
		return coderResultThrowException([]any{crObj})
	}

	bufferFlip([]any{outBuf})
	return outBuf
}

func canEncodeCodePoint(csName string, r rune) bool {
	if r >= 0xD800 && r <= 0xDFFF {
		return false
	}
	switch csName {
	case "US-ASCII":
		return r >= 0 && r < 0x80
	case "ISO-8859-1":
		return r >= 0 && r <= 0xFF
	case "UTF-8", "UTF-16BE", "UTF-16LE", "UTF-16":
		return true
	default:
		return false
	}
}

func charsetEncoderCanEncodeChar(params []any) any {
	obj, err := getBufObj(params, "CharsetEncoder.canEncode(char)")
	if err != nil {
		return err
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder.canEncode(char): missing char")
	}
	v, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder.canEncode(char): invalid char")
	}
	c := uint16(v)
	if canEncodeCodePoint(encoderGetCharsetName(obj), rune(c)) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func charsetEncoderCanEncodeCharSeq(params []any) any {
	obj, err := getBufObj(params, "CharsetEncoder.canEncode(CharSequence)")
	if err != nil {
		return err
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CharsetEncoder.canEncode(CharSequence): null CharSequence")
	}
	csObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetEncoder.canEncode(CharSequence): invalid CharSequence")
	}
	chars, err := extractCharSequenceU16(csObj)
	if err != nil {
		return err
	}
	csName := encoderGetCharsetName(obj)
	for i := 0; i < len(chars); i++ {
		c := chars[i]
		if c >= 0xD800 && c <= 0xDBFF {
			if i+1 >= len(chars) {
				return types.JavaBoolFalse
			}
			c2 := chars[i+1]
			if c2 < 0xDC00 || c2 > 0xDFFF {
				return types.JavaBoolFalse
			}
			r := utf16.DecodeRune(rune(c), rune(c2))
			if !canEncodeCodePoint(csName, r) {
				return types.JavaBoolFalse
			}
			i++
			continue
		}
		if c >= 0xDC00 && c <= 0xDFFF {
			return types.JavaBoolFalse
		}
		if !canEncodeCodePoint(csName, rune(c)) {
			return types.JavaBoolFalse
		}
	}
	return types.JavaBoolTrue
}
