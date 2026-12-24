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
)

const (
	charsetDecoderClassName = "java/nio/charset/CharsetDecoder"

	coderStateReset   int64 = 0
	coderStateCoding  int64 = 1
	coderStateEnd     int64 = 2
	coderStateFlushed int64 = 3

	decFieldCharset        = "charset"
	decFieldAvgChars       = "averageCharsPerByte"
	decFieldMaxChars       = "maxCharsPerByte"
	decFieldReplacement    = "replacement"
	decFieldMalformed      = "malformedInputAction"
	decFieldUnmappable     = "unmappableCharacterAction"
	decFieldState          = "$state"
	decFieldDetectedEndian = "$detectedEndian" // 0 = unknown, 1 = BE, 2 = LE
)

func Load_Nio_Charset_CharsetDecoder() {
	reg := func(sig string, slots int, fn func([]any) any) {
		ghelpers.MethodSignatures[charsetDecoderClassName+"."+sig] = ghelpers.GMeth{
			ParamSlots: slots,
			GFunction:  fn,
		}
	}

	reg("<clinit>()V", 0, ghelpers.ClinitGeneric)
	reg("<init>(Ljava/nio/charset/Charset;FF)V", 3, charsetDecoderInit)
	reg("charset()Ljava/nio/charset/Charset;", 0, charsetDecoderCharset)
	reg("replacement()Ljava/lang/String;", 0, charsetDecoderReplacement)
	reg("replaceWith(Ljava/lang/String;)Ljava/nio/charset/CharsetDecoder;", 1, charsetDecoderReplaceWith)
	reg("implReplaceWith(Ljava/lang/String;)V", 1, ghelpers.JustReturn)
	reg("malformedInputAction()Ljava/nio/charset/CodingErrorAction;", 0, charsetDecoderMalformedInputAction)
	reg("onMalformedInput(Ljava/nio/charset/CodingErrorAction;)Ljava/nio/charset/CharsetDecoder;", 1, charsetDecoderOnMalformedInput)
	reg("implOnMalformedInput(Ljava/nio/charset/CodingErrorAction;)V", 1, ghelpers.JustReturn)
	reg("unmappableCharacterAction()Ljava/nio/charset/CodingErrorAction;", 0, charsetDecoderUnmappableCharacterAction)
	reg("onUnmappableCharacter(Ljava/nio/charset/CodingErrorAction;)Ljava/nio/charset/CharsetDecoder;", 1, charsetDecoderOnUnmappableCharacter)
	reg("implOnUnmappableCharacter(Ljava/nio/charset/CodingErrorAction;)V", 1, ghelpers.JustReturn)
	reg("averageCharsPerByte()F", 0, charsetDecoderAverageCharsPerByte)
	reg("maxCharsPerByte()F", 0, charsetDecoderMaxCharsPerByte)
	reg("decode(Ljava/nio/ByteBuffer;Ljava/nio/CharBuffer;Z)Ljava/nio/charset/CoderResult;", 3, charsetDecoderDecodeIncremental)
	reg("decodeLoop(Ljava/nio/ByteBuffer;Ljava/nio/CharBuffer;)Ljava/nio/charset/CoderResult;", 2, charsetDecoderDecodeLoop)
	reg("flush(Ljava/nio/CharBuffer;)Ljava/nio/charset/CoderResult;", 1, charsetDecoderFlush)
	reg("implFlush(Ljava/nio/CharBuffer;)Ljava/nio/charset/CoderResult;", 1, charsetDecoderImplFlush)
	reg("reset()Ljava/nio/charset/CharsetDecoder;", 0, charsetDecoderReset)
	reg("implReset()V", 0, ghelpers.JustReturn)
	reg("decode(Ljava/nio/ByteBuffer;)Ljava/nio/CharBuffer;", 1, charsetDecoderDecodeOneShot)
	reg("isAutoDetecting()Z", 0, ghelpers.ReturnFalse)
	reg("isCharsetDetected()Z", 0, charsetDecoderUnsupportedAutoDetect)
	reg("detectedCharset()Ljava/nio/charset/Charset;", 0, charsetDecoderUnsupportedAutoDetect)
}

func decoderMetricsForCharset(canonical string) (avg, max float64) {
	switch canonical {
	case "UTF-16BE", "UTF-16LE", "UTF-16":
		return 0.5, 1.0
	default:
		return 1.0, 1.0
	}
}

func initCharsetDecoderFields(obj *object.Object, csObj *object.Object, avg, max float64) *ghelpers.GErrBlk {
	if csObj == nil || object.IsNull(csObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetDecoder: null charset")
	}
	if avg <= 0 || math.IsNaN(avg) || math.IsInf(avg, 0) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetDecoder: Non-positive averageCharsPerByte")
	}
	if max <= 0 || math.IsNaN(max) || math.IsInf(max, 0) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetDecoder: Non-positive maxCharsPerByte")
	}
	if avg > max {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetDecoder: averageCharsPerByte exceeds maxCharsPerByte")
	}
	obj.FieldTable[decFieldCharset] = object.Field{Ftype: "L" + charsetClassName + ";", Fvalue: csObj}
	obj.FieldTable[decFieldAvgChars] = object.Field{Ftype: types.Float, Fvalue: float64(float32(avg))}
	obj.FieldTable[decFieldMaxChars] = object.Field{Ftype: types.Float, Fvalue: float64(float32(max))}
	obj.FieldTable[decFieldReplacement] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString("\uFFFD")}
	obj.FieldTable[decFieldMalformed] = object.Field{Ftype: "L" + codingErrorActionClassName + ";", Fvalue: getCodingErrorActionReport()}
	obj.FieldTable[decFieldUnmappable] = object.Field{Ftype: "L" + codingErrorActionClassName + ";", Fvalue: getCodingErrorActionReport()}
	obj.FieldTable[decFieldState] = object.Field{Ftype: types.Int, Fvalue: coderStateReset}
	obj.FieldTable[decFieldDetectedEndian] = object.Field{Ftype: types.Int, Fvalue: int64(0)}
	return nil
}

func makeCharsetDecoderForCharset(csObj *object.Object) *object.Object {
	name, ok := getCharsetName(csObj)
	if !ok {
		name = "UTF-8"
	}
	avg, max := decoderMetricsForCharset(name)
	cls := charsetDecoderClassName
	obj := object.MakeEmptyObjectWithClassName(&cls)
	_ = initCharsetDecoderFields(obj, csObj, avg, max)
	return obj
}

func charsetDecoderInit(params []any) any {
	obj, err := getBufObj(params, "CharsetDecoder.<init>")
	if err != nil {
		return err
	}
	if len(params) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetDecoder.<init>: missing arguments")
	}
	csObj, _ := params[1].(*object.Object)
	avg, ok1 := extractFloat64Arg(params[2])
	max, ok2 := extractFloat64Arg(params[3])
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetDecoder.<init>: invalid float arguments")
	}
	if initErr := initCharsetDecoderFields(obj, csObj, avg, max); initErr != nil {
		return initErr
	}
	return nil
}

func charsetDecoderCharset(params []any) any {
	obj, err := getBufObj(params, "CharsetDecoder.charset")
	if err != nil {
		return err
	}
	if fld, ok := obj.FieldTable[decFieldCharset]; ok && fld.Fvalue != nil {
		return fld.Fvalue
	}
	return charsetDefaultCharset(nil)
}

func charsetDecoderReplacement(params []any) any {
	obj, err := getBufObj(params, "CharsetDecoder.replacement")
	if err != nil {
		return err
	}
	if fld, ok := obj.FieldTable[decFieldReplacement]; ok && fld.Fvalue != nil {
		return fld.Fvalue
	}
	return object.StringObjectFromGoString("\uFFFD")
}

func charsetDecoderReplaceWith(params []any) any {
	obj, err := getBufObj(params, "CharsetDecoder.replaceWith")
	if err != nil {
		return err
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetDecoder.replaceWith: Null replacement")
	}
	strObj, ok := params[1].(*object.Object)
	if !ok || !object.IsStringObject(strObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetDecoder.replaceWith: invalid String")
	}
	u16 := utf16.Encode([]rune(object.GoStringFromStringObject(strObj)))
	if len(u16) == 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetDecoder.replaceWith: Empty replacement")
	}
	maxVal := 1.0
	if fld, ok := obj.FieldTable[decFieldMaxChars]; ok {
		if f, ok := extractFloat64Arg(fld.Fvalue); ok {
			maxVal = f
		}
	}
	if float64(len(u16)) > maxVal {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetDecoder.replaceWith: Replacement too long")
	}
	obj.FieldTable[decFieldReplacement] = object.Field{Ftype: types.StringClassRef, Fvalue: strObj}
	return obj
}

func charsetDecoderMalformedInputAction(params []any) any {
	obj, err := getBufObj(params, "CharsetDecoder.malformedInputAction")
	if err != nil {
		return err
	}
	if fld, ok := obj.FieldTable[decFieldMalformed]; ok && fld.Fvalue != nil {
		return fld.Fvalue
	}
	return getCodingErrorActionReport()
}

func charsetDecoderOnMalformedInput(params []any) any {
	obj, err := getBufObj(params, "CharsetDecoder.onMalformedInput")
	if err != nil {
		return err
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetDecoder.onMalformedInput: Null action")
	}
	actObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetDecoder.onMalformedInput: invalid action")
	}
	obj.FieldTable[decFieldMalformed] = object.Field{Ftype: "L" + codingErrorActionClassName + ";", Fvalue: actObj}
	return obj
}

func charsetDecoderUnmappableCharacterAction(params []any) any {
	obj, err := getBufObj(params, "CharsetDecoder.unmappableCharacterAction")
	if err != nil {
		return err
	}
	if fld, ok := obj.FieldTable[decFieldUnmappable]; ok && fld.Fvalue != nil {
		return fld.Fvalue
	}
	return getCodingErrorActionReport()
}

func charsetDecoderOnUnmappableCharacter(params []any) any {
	obj, err := getBufObj(params, "CharsetDecoder.onUnmappableCharacter")
	if err != nil {
		return err
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetDecoder.onUnmappableCharacter: Null action")
	}
	actObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetDecoder.onUnmappableCharacter: invalid action")
	}
	obj.FieldTable[decFieldUnmappable] = object.Field{Ftype: "L" + codingErrorActionClassName + ";", Fvalue: actObj}
	return obj
}

func charsetDecoderAverageCharsPerByte(params []any) any {
	obj, err := getBufObj(params, "CharsetDecoder.averageCharsPerByte")
	if err != nil {
		return err
	}
	if fld, ok := obj.FieldTable[decFieldAvgChars]; ok {
		if f, ok := extractFloat64Arg(fld.Fvalue); ok {
			return float64(float32(f))
		}
	}
	return float64(float32(1.0))
}

func charsetDecoderMaxCharsPerByte(params []any) any {
	obj, err := getBufObj(params, "CharsetDecoder.maxCharsPerByte")
	if err != nil {
		return err
	}
	if fld, ok := obj.FieldTable[decFieldMaxChars]; ok {
		if f, ok := extractFloat64Arg(fld.Fvalue); ok {
			return float64(float32(f))
		}
	}
	return float64(float32(1.0))
}

func charsetDecoderReset(params []any) any {
	obj, err := getBufObj(params, "CharsetDecoder.reset")
	if err != nil {
		return err
	}
	bufSetIntField(obj, decFieldState, coderStateReset)
	bufSetIntField(obj, decFieldDetectedEndian, 0)
	return obj
}

func charsetDecoderFlush(params []any) any {
	obj, err := getBufObj(params, "CharsetDecoder.flush")
	if err != nil {
		return err
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CharsetDecoder.flush: null output buffer")
	}
	outBuf, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetDecoder.flush: invalid output buffer")
	}
	if bufGetBoolField(outBuf, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "CharsetDecoder.flush: output buffer is read-only")
	}
	st := bufGetIntField(obj, decFieldState)
	if st == coderStateEnd {
		bufSetIntField(obj, decFieldState, coderStateFlushed)
		return getCoderResultUnderflow()
	}
	if st == coderStateFlushed {
		return getCoderResultUnderflow()
	}
	return ghelpers.GetGErrBlk(excNames.IllegalStateException, fmt.Sprintf("CharsetDecoder.flush: Current state = %d, new state = FLUSHED", st))
}

func charsetDecoderImplFlush([]any) any {
	return getCoderResultUnderflow()
}

func charsetDecoderUnsupportedAutoDetect([]any) any {
	return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException, "CharsetDecoder: not an auto-detecting decoder")
}

func decoderGetCharsetName(decObj *object.Object) string {
	if fld, ok := decObj.FieldTable[decFieldCharset]; ok {
		if csObj, ok := fld.Fvalue.(*object.Object); ok {
			if name, ok := getCharsetName(csObj); ok {
				return name
			}
		}
	}
	return "UTF-8"
}

func decoderGetReplacementU16(decObj *object.Object) []uint16 {
	if fld, ok := decObj.FieldTable[decFieldReplacement]; ok {
		if sObj, ok := fld.Fvalue.(*object.Object); ok && object.IsStringObject(sObj) {
			return utf16.Encode([]rune(object.GoStringFromStringObject(sObj)))
		}
	}
	return []uint16{0xFFFD}
}

func decoderActionName(decObj *object.Object, field string) string {
	if fld, ok := decObj.FieldTable[field]; ok {
		if actObj, ok := fld.Fvalue.(*object.Object); ok {
			if name, ok := getCodingErrorActionName(actObj); ok {
				return name
			}
		}
	}
	return "REPORT"
}

func charsetDecoderDecodeLoop(params []any) any {
	obj, err := getBufObj(params, "CharsetDecoder.decodeLoop")
	if err != nil {
		return err
	}
	if len(params) < 3 || params[1] == nil || object.IsNull(params[1]) || params[2] == nil || object.IsNull(params[2]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CharsetDecoder.decodeLoop: null buffer")
	}
	inBuf, ok1 := params[1].(*object.Object)
	outBuf, ok2 := params[2].(*object.Object)
	if !ok1 || !ok2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetDecoder.decodeLoop: invalid buffer")
	}
	res, errBlk := runDecodeLoop(obj, inBuf, outBuf, false)
	if errBlk != nil {
		return errBlk
	}
	return res
}

func charsetDecoderDecodeIncremental(params []any) any {
	obj, err := getBufObj(params, "CharsetDecoder.decode")
	if err != nil {
		return err
	}
	if len(params) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetDecoder.decode: missing arguments")
	}
	if params[1] == nil || object.IsNull(params[1]) || params[2] == nil || object.IsNull(params[2]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CharsetDecoder.decode: null buffer")
	}
	inBuf, ok1 := params[1].(*object.Object)
	outBuf, ok2 := params[2].(*object.Object)
	endFlag, ok3 := ghelpers.GetInt64Val(params[3])
	if !ok1 || !ok2 || !ok3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetDecoder.decode: invalid arguments")
	}
	if bufGetBoolField(outBuf, bufFieldIsReadOnly) {
		return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "CharsetDecoder.decode: output buffer is read-only")
	}
	endOfInput := endFlag != types.JavaBoolFalse
	newState := coderStateCoding
	if endOfInput {
		newState = coderStateEnd
	}
	curState := bufGetIntField(obj, decFieldState)
	if curState != coderStateReset && curState != coderStateCoding && !(endOfInput && curState == coderStateEnd) {
		return ghelpers.GetGErrBlk(excNames.IllegalStateException, fmt.Sprintf("CharsetDecoder.decode: illegal state transition from %d to %d", curState, newState))
	}
	bufSetIntField(obj, decFieldState, newState)

	return decodeWithErrorHandling(obj, inBuf, outBuf, endOfInput)
}

func decodeWithErrorHandling(decObj, inBuf, outBuf *object.Object, endOfInput bool) any {
	for {
		cr, errBlk := runDecodeLoop(decObj, inBuf, outBuf, endOfInput)
		if errBlk != nil {
			return errBlk
		}
		t, errLen := coderResultTypeAndLen(cr)
		if t == crTypeOverflow {
			return cr
		}
		if t == crTypeUnderflow {
			if endOfInput && bufGetIntField(inBuf, bufFieldLimit)-bufGetIntField(inBuf, bufFieldPosition) > 0 {
				// Trailing incomplete sequence at EOF is malformed.
				errLen = bufGetIntField(inBuf, bufFieldLimit) - bufGetIntField(inBuf, bufFieldPosition)
				cr = getCoderResultMalformed(errLen)
				t = crTypeMalformed
			} else {
				return cr
			}
		}

		var action string
		if t == crTypeMalformed {
			action = decoderActionName(decObj, decFieldMalformed)
		} else {
			action = decoderActionName(decObj, decFieldUnmappable)
		}
		switch action {
		case "REPORT":
			return cr
		case "IGNORE":
			pos := bufGetIntField(inBuf, bufFieldPosition)
			bufSetIntField(inBuf, bufFieldPosition, pos+errLen)
		case "REPLACE":
			repl := decoderGetReplacementU16(decObj)
			outPos := bufGetIntField(outBuf, bufFieldPosition)
			outLim := bufGetIntField(outBuf, bufFieldLimit)
			if outLim-outPos < int64(len(repl)) {
				return getCoderResultOverflow()
			}
			for i, c := range repl {
				if err := charBufWriteAt(outBuf, outPos+int64(i), c); err != nil {
					return err
				}
			}
			bufSetIntField(outBuf, bufFieldPosition, outPos+int64(len(repl)))
			pos := bufGetIntField(inBuf, bufFieldPosition)
			bufSetIntField(inBuf, bufFieldPosition, pos+errLen)
		default:
			return cr
		}
	}
}

func runDecodeLoop(decObj, inBuf, outBuf *object.Object, endOfInput bool) (*object.Object, *ghelpers.GErrBlk) {
	inSlice, err := byteBufferBackingSlice(inBuf)
	if err != nil {
		return nil, err
	}
	inOff := bufGetIntField(inBuf, bufFieldOffset)
	inPos := bufGetIntField(inBuf, bufFieldPosition)
	inLim := bufGetIntField(inBuf, bufFieldLimit)
	outPos := bufGetIntField(outBuf, bufFieldPosition)
	outLim := bufGetIntField(outBuf, bufFieldLimit)

	defer func() {
		bufSetIntField(inBuf, bufFieldPosition, inPos)
		bufSetIntField(outBuf, bufFieldPosition, outPos)
	}()

	csName := decoderGetCharsetName(decObj)

	switch csName {
	case "ISO-8859-1":
		for inPos < inLim {
			if outPos >= outLim {
				return getCoderResultOverflow(), nil
			}
			b := byte(inSlice[inOff+inPos])
			if wErr := charBufWriteAt(outBuf, outPos, uint16(b)); wErr != nil {
				return nil, wErr
			}
			inPos++
			outPos++
		}
		return getCoderResultUnderflow(), nil

	case "US-ASCII":
		for inPos < inLim {
			b := byte(inSlice[inOff+inPos])
			if b >= 0x80 {
				return getCoderResultMalformed(1), nil
			}
			if outPos >= outLim {
				return getCoderResultOverflow(), nil
			}
			if wErr := charBufWriteAt(outBuf, outPos, uint16(b)); wErr != nil {
				return nil, wErr
			}
			inPos++
			outPos++
		}
		return getCoderResultUnderflow(), nil

	case "UTF-8":
		for inPos < inLim {
			rem := inLim - inPos
			b0 := byte(inSlice[inOff+inPos])
			if b0 < 0x80 {
				if outPos >= outLim {
					return getCoderResultOverflow(), nil
				}
				if wErr := charBufWriteAt(outBuf, outPos, uint16(b0)); wErr != nil {
					return nil, wErr
				}
				inPos++
				outPos++
				continue
			}
			if b0 >= 0xC2 && b0 <= 0xDF {
				if rem < 2 {
					if endOfInput {
						return getCoderResultMalformed(1), nil
					}
					return getCoderResultUnderflow(), nil
				}
				b1 := byte(inSlice[inOff+inPos+1])
				if (b1 & 0xC0) != 0x80 {
					return getCoderResultMalformed(1), nil
				}
				if outPos >= outLim {
					return getCoderResultOverflow(), nil
				}
				cp := (uint16(b0&0x1F) << 6) | uint16(b1&0x3F)
				if wErr := charBufWriteAt(outBuf, outPos, cp); wErr != nil {
					return nil, wErr
				}
				inPos += 2
				outPos++
				continue
			}
			if b0 >= 0xE0 && b0 <= 0xEF {
				if rem < 2 {
					if endOfInput {
						return getCoderResultMalformed(1), nil
					}
					return getCoderResultUnderflow(), nil
				}
				b1 := byte(inSlice[inOff+inPos+1])
				if !validUTF8Byte2For3(b0, b1) {
					return getCoderResultMalformed(1), nil
				}
				if rem < 3 {
					if endOfInput {
						return getCoderResultMalformed(2), nil
					}
					return getCoderResultUnderflow(), nil
				}
				b2 := byte(inSlice[inOff+inPos+2])
				if (b2 & 0xC0) != 0x80 {
					return getCoderResultMalformed(2), nil
				}
				if outPos >= outLim {
					return getCoderResultOverflow(), nil
				}
				cp := (uint16(b0&0x0F) << 12) | (uint16(b1&0x3F) << 6) | uint16(b2&0x3F)
				if wErr := charBufWriteAt(outBuf, outPos, cp); wErr != nil {
					return nil, wErr
				}
				inPos += 3
				outPos++
				continue
			}
			if b0 >= 0xF0 && b0 <= 0xF4 {
				if rem < 2 {
					if endOfInput {
						return getCoderResultMalformed(1), nil
					}
					return getCoderResultUnderflow(), nil
				}
				b1 := byte(inSlice[inOff+inPos+1])
				if !validUTF8Byte2For4(b0, b1) {
					return getCoderResultMalformed(1), nil
				}
				if rem < 3 {
					if endOfInput {
						return getCoderResultMalformed(2), nil
					}
					return getCoderResultUnderflow(), nil
				}
				b2 := byte(inSlice[inOff+inPos+2])
				if (b2 & 0xC0) != 0x80 {
					return getCoderResultMalformed(2), nil
				}
				if rem < 4 {
					if endOfInput {
						return getCoderResultMalformed(3), nil
					}
					return getCoderResultUnderflow(), nil
				}
				b3 := byte(inSlice[inOff+inPos+3])
				if (b3 & 0xC0) != 0x80 {
					return getCoderResultMalformed(3), nil
				}
				if outLim-outPos < 2 {
					return getCoderResultOverflow(), nil
				}
				r := (rune(b0&0x07) << 18) | (rune(b1&0x3F) << 12) | (rune(b2&0x3F) << 6) | rune(b3&0x3F)
				hi, lo := utf16.EncodeRune(r)
				if wErr := charBufWriteAt(outBuf, outPos, uint16(hi)); wErr != nil {
					return nil, wErr
				}
				if wErr := charBufWriteAt(outBuf, outPos+1, uint16(lo)); wErr != nil {
					return nil, wErr
				}
				inPos += 4
				outPos += 2
				continue
			}
			return getCoderResultMalformed(1), nil
		}
		return getCoderResultUnderflow(), nil

	case "UTF-16BE", "UTF-16LE", "UTF-16":
		bigEndian := csName != "UTF-16LE"
		if csName == "UTF-16" {
			det := bufGetIntField(decObj, decFieldDetectedEndian)
			if det == 0 {
				if inLim-inPos < 2 {
					if inLim-inPos == 0 {
						return getCoderResultUnderflow(), nil
					}
					if endOfInput {
						return getCoderResultMalformed(1), nil
					}
					return getCoderResultUnderflow(), nil
				}
				b0 := byte(inSlice[inOff+inPos])
				b1 := byte(inSlice[inOff+inPos+1])
				if b0 == 0xFE && b1 == 0xFF {
					bigEndian = true
					bufSetIntField(decObj, decFieldDetectedEndian, 1)
					inPos += 2
				} else if b0 == 0xFF && b1 == 0xFE {
					bigEndian = false
					bufSetIntField(decObj, decFieldDetectedEndian, 2)
					inPos += 2
				} else {
					bigEndian = true
					bufSetIntField(decObj, decFieldDetectedEndian, 1)
				}
			} else {
				bigEndian = det == 1
			}
		}

		readU16 := func(p int64) uint16 {
			b0 := byte(inSlice[inOff+p])
			b1 := byte(inSlice[inOff+p+1])
			if bigEndian {
				return (uint16(b0) << 8) | uint16(b1)
			}
			return (uint16(b1) << 8) | uint16(b0)
		}

		for inPos < inLim {
			rem := inLim - inPos
			if rem < 2 {
				if endOfInput {
					return getCoderResultMalformed(1), nil
				}
				return getCoderResultUnderflow(), nil
			}
			c := readU16(inPos)
			if c >= 0xD800 && c <= 0xDBFF {
				// High surrogate: need low surrogate
				if rem < 4 {
					if endOfInput {
						return getCoderResultMalformed(2), nil
					}
					return getCoderResultUnderflow(), nil
				}
				c2 := readU16(inPos + 2)
				if c2 < 0xDC00 || c2 > 0xDFFF {
					return getCoderResultMalformed(2), nil
				}
				if outLim-outPos < 2 {
					return getCoderResultOverflow(), nil
				}
				if wErr := charBufWriteAt(outBuf, outPos, c); wErr != nil {
					return nil, wErr
				}
				if wErr := charBufWriteAt(outBuf, outPos+1, c2); wErr != nil {
					return nil, wErr
				}
				inPos += 4
				outPos += 2
				continue
			}
			if c >= 0xDC00 && c <= 0xDFFF {
				return getCoderResultMalformed(2), nil
			}
			if outPos >= outLim {
				return getCoderResultOverflow(), nil
			}
			if wErr := charBufWriteAt(outBuf, outPos, c); wErr != nil {
				return nil, wErr
			}
			inPos += 2
			outPos++
		}
		return getCoderResultUnderflow(), nil
	}

	return nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetDecoder: unsupported charset "+csName)
}

func validUTF8Byte2For3(b0, b1 byte) bool {
	if b0 == 0xE0 {
		return b1 >= 0xA0 && b1 <= 0xBF
	}
	if b0 == 0xED {
		return b1 >= 0x80 && b1 <= 0x9F
	}
	return (b1 & 0xC0) == 0x80
}

func validUTF8Byte2For4(b0, b1 byte) bool {
	if b0 == 0xF0 {
		return b1 >= 0x90 && b1 <= 0xBF
	}
	if b0 == 0xF4 {
		return b1 >= 0x80 && b1 <= 0x8F
	}
	return (b1 & 0xC0) == 0x80
}

func charsetDecoderDecodeOneShot(params []any) any {
	decObj, err := getBufObj(params, "CharsetDecoder.decode(ByteBuffer)")
	if err != nil {
		return err
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CharsetDecoder.decode(ByteBuffer): null input buffer")
	}
	inBuf, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CharsetDecoder.decode(ByteBuffer): invalid input buffer")
	}

	rem := bufGetIntField(inBuf, bufFieldLimit) - bufGetIntField(inBuf, bufFieldPosition)
	if rem < 0 {
		rem = 0
	}
	avg := 1.0
	if fld, ok := decObj.FieldTable[decFieldAvgChars]; ok {
		if f, ok := extractFloat64Arg(fld.Fvalue); ok && f > 0 {
			avg = f
		}
	}
	n := int64(float64(rem) * avg)
	if n == 0 && rem > 0 {
		n = 1
	}
	outBuf := charBufferAllocate([]any{n}).(*object.Object)
	charsetDecoderReset([]any{decObj})

	for {
		var crObj *object.Object
		if bufGetIntField(inBuf, bufFieldPosition) < bufGetIntField(inBuf, bufFieldLimit) {
			res := charsetDecoderDecodeIncremental([]any{decObj, inBuf, outBuf, types.JavaBoolTrue})
			if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
				return errBlk
			}
			crObj = res.(*object.Object)
		} else {
			// Ensure we transition into END state even for empty input before flush
			res := charsetDecoderDecodeIncremental([]any{decObj, inBuf, outBuf, types.JavaBoolTrue})
			if errBlk, isErr := res.(*ghelpers.GErrBlk); isErr {
				return errBlk
			}
			crObj = res.(*object.Object)
		}

		t, _ := coderResultTypeAndLen(crObj)
		if t == crTypeUnderflow {
			flRes := charsetDecoderFlush([]any{decObj, outBuf})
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
			newOut := charBufferAllocate([]any{newCap}).(*object.Object)
			bufferFlip([]any{outBuf})
			charBufferPutBuffer([]any{newOut, outBuf})
			outBuf = newOut
			continue
		}
		return coderResultThrowException([]any{crObj})
	}

	bufferFlip([]any{outBuf})
	return outBuf
}
