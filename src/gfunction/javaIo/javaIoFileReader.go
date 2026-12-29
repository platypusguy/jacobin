/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2023 by  the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaIo

import (
	"encoding/binary"
	"fmt"
	"io"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/stringPool"
	"jacobin/src/types"
	"os"
	"unicode/utf16"
	"unicode/utf8"
)

func Load_Io_FileReader() {

	ghelpers.MethodSignatures["java/io/FileReader.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/io/FileReader.<init>(Ljava/io/File;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  initFileReader,
		}

	ghelpers.MethodSignatures["java/io/FileReader.<init>(Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  initFileReaderString,
		}

	// -----------------------------------------
	// Additional <init> functions
	// -----------------------------------------

	ghelpers.MethodSignatures["java/io/FileReader.<init>(Ljava/io/FileDescriptor;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  initFileReaderFD,
		}

	ghelpers.MethodSignatures["java/io/FileReader.<init>(Ljava/io/File;Ljava/nio/charset/Charset;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  initFileReaderFileCharset,
		}

	ghelpers.MethodSignatures["java/io/FileReader.<init>(Ljava/lang/String;Ljava/nio/charset/Charset;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  initFileReaderStringCharset,
		}

	// -----------------------------------------
	// Member functions
	// -----------------------------------------

	ghelpers.MethodSignatures["java/io/FileReader.close()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  isrClose,
		}

	ghelpers.MethodSignatures["java/io/FileReader.getEncoding()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ReturnCharsetName,
		}

	ghelpers.MethodSignatures["java/io/FileReader.mark(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  fileReaderMark,
		}

	ghelpers.MethodSignatures["java/io/FileReader.markSupported()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ReturnFalse,
		}

	ghelpers.MethodSignatures["java/io/FileReader.read()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  isrReadOneChar,
		}

	ghelpers.MethodSignatures["java/io/FileReader.read([C)I"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  isrReadCharBufferSubset,
		}

	ghelpers.MethodSignatures["java/io/FileReader.read([CII)I"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  isrReadCharBufferSubset,
		}

	ghelpers.MethodSignatures["java/io/FileReader.read(Ljava/nio/CharBuffer;)I"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  fileReaderReadCharBuffer,
		}

	ghelpers.MethodSignatures["java/io/FileReader.ready()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  isrReady,
		}

	ghelpers.MethodSignatures["java/io/FileReader.reset()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  fileReaderReset,
		}

	ghelpers.MethodSignatures["java/io/FileReader.skip(J)J"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  fileReaderSkip,
		}

	ghelpers.MethodSignatures["java/io/FileReader.transferTo(Ljava/io/Writer;)J"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  fileReaderTransferTo,
		}

}

// "java/io/FileReader.<init>(Ljava/io/File;)V"
func initFileReader(params []interface{}) interface{} {
	fld1, ok := params[1].(*object.Object).FieldTable[ghelpers.FilePath]
	if !ok {
		errMsg := "initFileReader: File object lacks a ghelpers.FilePath field"
		return ghelpers.GetGErrBlk(excNames.InvalidTypeException, errMsg)
	}
	inPathStr := object.GoStringFromJavaByteArray(fld1.Fvalue.([]types.JavaByte))
	osFile, err := os.Open(inPathStr)
	if err != nil {
		errMsg := fmt.Sprintf("initFileReader: os.Open(%s) failed, reason: %s", inPathStr, err.Error())
		return ghelpers.GetGErrBlk(excNames.FileNotFoundException, errMsg)
	}

	// Copy java/io/File path
	fld := fld1
	params[0].(*object.Object).FieldTable[ghelpers.FilePath] = fld

	// Field ghelpers.FileHandle = Golang *os.File from os.Open
	fld = object.Field{Ftype: types.Ref, Fvalue: osFile}
	params[0].(*object.Object).FieldTable[ghelpers.FileHandle] = fld

	return nil
}

// "java/io/FileReader.<init>(Ljava/lang/String;)V"
func initFileReaderString(params []interface{}) interface{} {
	pathStr := object.GoStringFromStringObject(params[1].(*object.Object))
	osFile, err := os.Open(pathStr)
	if err != nil {
		errMsg := fmt.Sprintf("initFileReaderString: os.Open(%s) failed, reason: %s", pathStr, err.Error())
		return ghelpers.GetGErrBlk(excNames.FileNotFoundException, errMsg)
	}

	// Copy java/io/File path
	fld := object.Field{Ftype: types.JavaByteArray, Fvalue: object.JavaByteArrayFromGoString(pathStr)}
	params[0].(*object.Object).FieldTable[ghelpers.FilePath] = fld

	// Field ghelpers.FileHandle = Golang *os.File
	fld = object.Field{Ftype: ghelpers.FileHandle, Fvalue: osFile}
	params[0].(*object.Object).FieldTable[ghelpers.FileHandle] = fld

	return nil
}

// "java/io/FileReader.<init>(Ljava/io/FileDescriptor;)V"
func initFileReaderFD(params []interface{}) interface{} {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initFileReaderFD: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initFileReaderFD: FileDescriptor is null")
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initFileReaderFD: receiver is not an object")
	}
	fdObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initFileReaderFD: FileDescriptor is not an object")
	}

	var osFile *os.File
	var pathFld object.Field
	hasPath := false

	if fdObj.FieldTable != nil {
		if fp, exists := fdObj.FieldTable[ghelpers.FilePath]; exists {
			pathFld = fp
			hasPath = true
		}
		for _, fieldName := range []string{ghelpers.FileHandle, "value"} {
			if fld, exists := fdObj.FieldTable[fieldName]; exists && fld.Fvalue != nil {
				if f, ok := fld.Fvalue.(*os.File); ok && f != nil {
					osFile = f
					break
				}
			}
		}
		if osFile == nil {
			if fld, exists := fdObj.FieldTable["fd"]; exists {
				if fdVal, ok := ghelpers.GetInt64Val(fld.Fvalue); ok {
					switch fdVal {
					case 0:
						osFile = os.Stdin
					case 1:
						osFile = os.Stdout
					case 2:
						osFile = os.Stderr
					default:
						if fdVal > 2 {
							osFile = os.NewFile(uintptr(fdVal), fmt.Sprintf("fd:%d", fdVal))
						}
					}
				}
			}
		}
		if osFile == nil {
			if fld, exists := fdObj.FieldTable["handle"]; exists {
				if hVal, ok := ghelpers.GetInt64Val(fld.Fvalue); ok && hVal >= 0 {
					osFile = os.NewFile(uintptr(hVal), fmt.Sprintf("handle:%d", hVal))
				}
			}
		}
	}

	if osFile == nil {
		return ghelpers.GetGErrBlk(excNames.IOException, "initFileReaderFD: invalid FileDescriptor")
	}

	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	if hasPath {
		self.FieldTable[ghelpers.FilePath] = pathFld
	} else {
		self.FieldTable[ghelpers.FilePath] = object.Field{
			Ftype:  types.JavaByteArray,
			Fvalue: object.JavaByteArrayFromGoString(osFile.Name()),
		}
	}
	self.FieldTable[ghelpers.FileHandle] = object.Field{Ftype: types.Ref, Fvalue: osFile}
	return nil
}

func validateFileReaderCharset(csParam interface{}, funcName string) (*object.Object, string, *ghelpers.GErrBlk) {
	if csParam == nil || object.IsNull(csParam) {
		return nil, "", ghelpers.GetGErrBlk(excNames.NullPointerException, funcName+": Charset is null")
	}
	csObj, ok := csParam.(*object.Object)
	if !ok {
		return nil, "", ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("%s: expected Charset object, observed %T", funcName, csParam))
	}
	charsetName, ok := ghelpers.ExtractCharsetName(csObj)
	if !ok {
		charsetName = "UTF-8"
	}
	canonical, ok := ghelpers.CanonicalCharsetName(charsetName)
	if !ok {
		return nil, "", ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("%s: unsupported charset %q", funcName, charsetName))
	}
	return csObj, canonical, nil
}

// "java/io/FileReader.<init>(Ljava/io/File;Ljava/nio/charset/Charset;)V"
func initFileReaderFileCharset(params []interface{}) interface{} {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initFileReaderFileCharset: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initFileReaderFileCharset: File is null")
	}
	csObj, canonical, errBlk := validateFileReaderCharset(params[2], "initFileReaderFileCharset")
	if errBlk != nil {
		return errBlk
	}

	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initFileReaderFileCharset: receiver is not an object")
	}
	fileObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.InvalidTypeException, "initFileReaderFileCharset: File is not an object")
	}

	fld1, ok := fileObj.FieldTable[ghelpers.FilePath]
	if !ok {
		return ghelpers.GetGErrBlk(excNames.InvalidTypeException, "initFileReaderFileCharset: File object lacks a ghelpers.FilePath field")
	}
	var inPathStr string
	switch v := fld1.Fvalue.(type) {
	case []types.JavaByte:
		inPathStr = object.GoStringFromJavaByteArray(v)
	case []byte:
		inPathStr = string(v)
	default:
		return ghelpers.GetGErrBlk(excNames.InvalidTypeException, "initFileReaderFileCharset: File object has invalid ghelpers.FilePath field")
	}

	osFile, err := os.Open(inPathStr)
	if err != nil {
		errMsg := fmt.Sprintf("initFileReaderFileCharset: os.Open(%s) failed, reason: %s", inPathStr, err.Error())
		return ghelpers.GetGErrBlk(excNames.FileNotFoundException, errMsg)
	}

	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	self.FieldTable[ghelpers.FilePath] = fld1
	self.FieldTable[ghelpers.FileHandle] = object.Field{Ftype: types.Ref, Fvalue: osFile}
	self.FieldTable["charset"] = object.Field{Ftype: "Ljava/nio/charset/Charset;", Fvalue: csObj}
	self.FieldTable["$charsetName"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(canonical)}
	return nil
}

// "java/io/FileReader.<init>(Ljava/lang/String;Ljava/nio/charset/Charset;)V"
func initFileReaderStringCharset(params []interface{}) interface{} {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initFileReaderStringCharset: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initFileReaderStringCharset: fileName is null")
	}
	csObj, canonical, errBlk := validateFileReaderCharset(params[2], "initFileReaderStringCharset")
	if errBlk != nil {
		return errBlk
	}

	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initFileReaderStringCharset: receiver is not an object")
	}
	strObj, ok := params[1].(*object.Object)
	if !ok || !object.IsStringObject(strObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initFileReaderStringCharset: fileName is not a String")
	}

	pathStr := object.GoStringFromStringObject(strObj)
	osFile, err := os.Open(pathStr)
	if err != nil {
		errMsg := fmt.Sprintf("initFileReaderStringCharset: os.Open(%s) failed, reason: %s", pathStr, err.Error())
		return ghelpers.GetGErrBlk(excNames.FileNotFoundException, errMsg)
	}

	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	self.FieldTable[ghelpers.FilePath] = object.Field{Ftype: types.JavaByteArray, Fvalue: object.JavaByteArrayFromGoString(pathStr)}
	self.FieldTable[ghelpers.FileHandle] = object.Field{Ftype: ghelpers.FileHandle, Fvalue: osFile}
	self.FieldTable["charset"] = object.Field{Ftype: "Ljava/nio/charset/Charset;", Fvalue: csObj}
	self.FieldTable["$charsetName"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(canonical)}
	return nil
}

// "java/io/FileReader.mark(I)V"
func fileReaderMark([]interface{}) interface{} {
	return ghelpers.GetGErrBlk(excNames.IOException, "mark() not supported")
}

// "java/io/FileReader.reset()V"
func fileReaderReset([]interface{}) interface{} {
	return ghelpers.GetGErrBlk(excNames.IOException, "reset() not supported")
}

func getFileReaderHandle(params []interface{}, funcName string) (*object.Object, *os.File, *ghelpers.GErrBlk) {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return nil, nil, ghelpers.GetGErrBlk(excNames.NullPointerException, funcName+": null receiver")
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return nil, nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, funcName+": receiver is not an object")
	}
	if self.FieldTable == nil {
		return nil, nil, ghelpers.GetGErrBlk(excNames.IOException, funcName+": FileReader object lacks a ghelpers.FileHandle field")
	}
	fld, exists := self.FieldTable[ghelpers.FileHandle]
	if !exists || fld.Fvalue == nil {
		return nil, nil, ghelpers.GetGErrBlk(excNames.IOException, funcName+": FileReader object lacks a ghelpers.FileHandle field")
	}
	osFile, ok := fld.Fvalue.(*os.File)
	if !ok || osFile == nil {
		return nil, nil, ghelpers.GetGErrBlk(excNames.IOException, funcName+": FileReader ghelpers.FileHandle is not a valid *os.File")
	}
	return self, osFile, nil
}

func getFileReaderCharset(self *object.Object) string {
	if self != nil && self.FieldTable != nil {
		if fld, exists := self.FieldTable["$charsetName"]; exists {
			if sObj, ok := fld.Fvalue.(*object.Object); ok && sObj != nil && object.IsStringObject(sObj) {
				if canonical, ok := ghelpers.CanonicalCharsetName(object.GoStringFromStringObject(sObj)); ok {
					return canonical
				}
			}
		}
		if fld, exists := self.FieldTable["charset"]; exists {
			if csObj, ok := fld.Fvalue.(*object.Object); ok && csObj != nil && !object.IsNull(csObj) {
				if name, ok := ghelpers.ExtractCharsetName(csObj); ok {
					if canonical, ok := ghelpers.CanonicalCharsetName(name); ok {
						return canonical
					}
				}
			}
		}
	}
	return "UTF-8"
}

func readCharsFromFileReader(self *object.Object, osFile *os.File, maxChars int) ([]uint16, bool, error) {
	if maxChars <= 0 {
		return nil, false, nil
	}

	out := make([]uint16, 0, maxChars)

	// Drain any pending low surrogate from a previous read.
	if self.FieldTable != nil {
		if fld, exists := self.FieldTable["$pendingChar"]; exists {
			if v, ok := ghelpers.GetInt64Val(fld.Fvalue); ok && v >= 0 {
				out = append(out, uint16(v))
				self.FieldTable["$pendingChar"] = object.Field{Ftype: types.Int, Fvalue: int64(-1)}
				if len(out) >= maxChars {
					return out, false, nil
				}
			}
		}
	}

	charset := getFileReaderCharset(self)
	switch charset {
	case "ISO-8859-1":
		buf := make([]byte, maxChars-len(out))
		n, err := osFile.Read(buf)
		for i := 0; i < n; i++ {
			out = append(out, uint16(buf[i]))
		}
		if err == io.EOF {
			return out, true, nil
		}
		return out, false, err

	case "US-ASCII":
		buf := make([]byte, maxChars-len(out))
		n, err := osFile.Read(buf)
		for i := 0; i < n; i++ {
			if buf[i] < 0x80 {
				out = append(out, uint16(buf[i]))
			} else {
				out = append(out, 0xFFFD)
			}
		}
		if err == io.EOF {
			return out, true, nil
		}
		return out, false, err

	case "UTF-16BE", "UTF-16LE", "UTF-16":
		order := binary.ByteOrder(binary.BigEndian)
		if charset == "UTF-16LE" {
			order = binary.LittleEndian
		} else if charset == "UTF-16" {
			if self.FieldTable != nil {
				if fld, exists := self.FieldTable["$utf16Order"]; exists {
					if v, ok := ghelpers.GetInt64Val(fld.Fvalue); ok && v == 1 {
						order = binary.LittleEndian
					}
				} else {
					bom := make([]byte, 2)
					n, err := io.ReadFull(osFile, bom)
					if err == io.EOF {
						return out, true, nil
					}
					if err != nil && err != io.ErrUnexpectedEOF {
						return out, false, err
					}
					if n == 2 {
						if bom[0] == 0xFF && bom[1] == 0xFE {
							order = binary.LittleEndian
							self.FieldTable["$utf16Order"] = object.Field{Ftype: types.Int, Fvalue: int64(1)}
						} else if bom[0] == 0xFE && bom[1] == 0xFF {
							order = binary.BigEndian
							self.FieldTable["$utf16Order"] = object.Field{Ftype: types.Int, Fvalue: int64(0)}
						} else {
							self.FieldTable["$utf16Order"] = object.Field{Ftype: types.Int, Fvalue: int64(0)}
							out = append(out, order.Uint16(bom))
							if len(out) >= maxChars {
								return out, false, nil
							}
						}
					} else {
						out = append(out, 0xFFFD)
						return out, true, nil
					}
				}
			}
		}

		need := maxChars - len(out)
		raw := make([]byte, need*2)
		n, err := osFile.Read(raw)
		if n%2 == 1 && err == nil {
			var extra [1]byte
			n2, err2 := osFile.Read(extra[:])
			if n2 == 1 {
				raw[n] = extra[0]
				n++
			}
			if err2 != nil {
				err = err2
			}
		}
		pairs := n / 2
		for i := 0; i < pairs; i++ {
			out = append(out, order.Uint16(raw[2*i:2*i+2]))
		}
		if n%2 == 1 {
			out = append(out, 0xFFFD)
		}
		if err == io.EOF {
			return out, true, nil
		}
		return out, false, err

	default: // UTF-8
		var seq [4]byte
		for len(out) < maxChars {
			n, err := osFile.Read(seq[:1])
			if n == 0 {
				if err == io.EOF {
					return out, true, nil
				}
				return out, false, err
			}
			b0 := seq[0]
			if b0 < 0x80 {
				out = append(out, uint16(b0))
				continue
			}
			expected := 1
			switch {
			case b0&0xE0 == 0xC0:
				expected = 2
			case b0&0xF0 == 0xE0:
				expected = 3
			case b0&0xF8 == 0xF0:
				expected = 4
			default:
				out = append(out, 0xFFFD)
				continue
			}
			got := 1
			for got < expected {
				n2, err2 := osFile.Read(seq[got:expected])
				got += n2
				if err2 != nil {
					if err2 == io.EOF {
						out = append(out, 0xFFFD)
						return out, true, nil
					}
					return out, false, err2
				}
				if n2 == 0 {
					break
				}
			}
			r, size := utf8.DecodeRune(seq[:got])
			if r == utf8.RuneError && size == 1 {
				out = append(out, 0xFFFD)
				if got > 1 {
					_, _ = osFile.Seek(int64(-(got - 1)), io.SeekCurrent)
				}
				continue
			}
			if r <= 0xFFFF {
				out = append(out, uint16(r))
			} else {
				r1, r2 := utf16.EncodeRune(r)
				out = append(out, uint16(r1))
				if len(out) < maxChars {
					out = append(out, uint16(r2))
				} else {
					if self.FieldTable == nil {
						self.FieldTable = make(map[string]object.Field)
					}
					self.FieldTable["$pendingChar"] = object.Field{Ftype: types.Int, Fvalue: int64(r2)}
				}
			}
		}
		return out, false, nil
	}
}

// "java/io/FileReader.read(Ljava/nio/CharBuffer;)I"
func fileReaderReadCharBuffer(params []interface{}) interface{} {
	self, osFile, errBlk := getFileReaderHandle(params, "fileReaderReadCharBuffer")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "fileReaderReadCharBuffer: target CharBuffer is null")
	}
	target, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "fileReaderReadCharBuffer: target is not an object")
	}

	// Check read-only flag.
	if gm, exists := ghelpers.MethodSignatures["java/nio/CharBuffer.isReadOnly()Z"]; exists && gm.GFunction != nil {
		roRes := gm.GFunction([]any{target})
		if geb, isErr := roRes.(*ghelpers.GErrBlk); isErr {
			return geb
		}
		if roRes == types.JavaBoolTrue {
			return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "fileReaderReadCharBuffer: target CharBuffer is read-only")
		}
	} else if target.FieldTable != nil {
		if fld, exists := target.FieldTable["isReadOnly"]; exists && fld.Fvalue == types.JavaBoolTrue {
			return ghelpers.GetGErrBlk(excNames.ReadOnlyBufferException, "fileReaderReadCharBuffer: target CharBuffer is read-only")
		}
	}

	// Determine remaining capacity in target CharBuffer.
	var remaining int64
	if gm, exists := ghelpers.MethodSignatures["java/nio/CharBuffer.remaining()I"]; exists && gm.GFunction != nil {
		remRes := gm.GFunction([]any{target})
		if geb, isErr := remRes.(*ghelpers.GErrBlk); isErr {
			return geb
		}
		rem, ok := ghelpers.GetInt64Val(remRes)
		if !ok {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "fileReaderReadCharBuffer: invalid remaining() result")
		}
		remaining = rem
	} else {
		if target.FieldTable == nil {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "fileReaderReadCharBuffer: invalid CharBuffer")
		}
		pos, okPos := ghelpers.GetInt64Val(target.FieldTable["position"].Fvalue)
		lim, okLim := ghelpers.GetInt64Val(target.FieldTable["limit"].Fvalue)
		if !okPos || !okLim {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "fileReaderReadCharBuffer: invalid CharBuffer position/limit")
		}
		remaining = lim - pos
	}

	if remaining <= 0 {
		return int64(0)
	}

	chars, eof, err := readCharsFromFileReader(self, osFile, int(remaining))
	if err != nil {
		errMsg := fmt.Sprintf("fileReaderReadCharBuffer: read failed: %s", err.Error())
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}
	if len(chars) == 0 && eof {
		ghelpers.EofSet(self, true)
		return int64(-1)
	}

	intChars := make([]int64, len(chars))
	for i, c := range chars {
		intChars[i] = int64(c)
	}

	if gm, exists := ghelpers.MethodSignatures["java/nio/CharBuffer.put([CII)Ljava/nio/CharBuffer;"]; exists && gm.GFunction != nil {
		arrObj := object.MakePrimitiveObject("[C", types.IntArray, intChars)
		putRes := gm.GFunction([]any{target, arrObj, int64(0), int64(len(intChars))})
		if geb, isErr := putRes.(*ghelpers.GErrBlk); isErr {
			return geb
		}
	} else {
		pos, _ := ghelpers.GetInt64Val(target.FieldTable["position"].Fvalue)
		off, _ := ghelpers.GetInt64Val(target.FieldTable["offset"].Fvalue)
		hbFld, exists := target.FieldTable["hb"]
		if !exists || hbFld.Fvalue == nil {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "fileReaderReadCharBuffer: CharBuffer lacks backing array")
		}
		var backing []int64
		switch v := hbFld.Fvalue.(type) {
		case *object.Object:
			arr, ok := v.FieldTable["value"].Fvalue.([]int64)
			if !ok {
				return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "fileReaderReadCharBuffer: invalid CharBuffer backing array")
			}
			backing = arr
		case []int64:
			backing = v
		default:
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "fileReaderReadCharBuffer: invalid CharBuffer backing array")
		}
		for i, c := range intChars {
			backing[off+pos+int64(i)] = c
		}
		target.FieldTable["position"] = object.Field{Ftype: types.Int, Fvalue: pos + int64(len(intChars))}
	}

	return int64(len(chars))
}

// "java/io/FileReader.skip(J)J"
func fileReaderSkip(params []interface{}) interface{} {
	self, osFile, errBlk := getFileReaderHandle(params, "fileReaderSkip")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "fileReaderSkip: missing skip count")
	}
	n, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "fileReaderSkip: invalid skip count")
	}
	if n < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "fileReaderSkip: skip value is negative")
	}
	if n == 0 {
		if _, err := osFile.Stat(); err != nil {
			return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("fileReaderSkip: stream closed or invalid: %s", err.Error()))
		}
		return int64(0)
	}

	const maxChunk = 8192
	var skipped int64
	for skipped < n {
		toRead := n - skipped
		if toRead > maxChunk {
			toRead = maxChunk
		}
		chars, eof, err := readCharsFromFileReader(self, osFile, int(toRead))
		if err != nil {
			return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("fileReaderSkip: read failed: %s", err.Error()))
		}
		skipped += int64(len(chars))
		if eof || len(chars) == 0 {
			ghelpers.EofSet(self, true)
			break
		}
	}
	return skipped
}

func resolveWriterWriteFunc(out *object.Object) (*object.Object, func([]interface{}) interface{}) {
	visited := 0
	curr := out
	for curr != nil && !object.IsNull(curr) && visited < ghelpers.MaxStreamWrapDepth {
		visited++
		if curr.KlassName != 0 && curr.KlassName != types.InvalidStringIndex {
			if clsPtr := stringPool.GetStringPointer(curr.KlassName); clsPtr != nil {
				fqn := *clsPtr + ".write([CII)V"
				if gm, exists := ghelpers.MethodSignatures[fqn]; exists && gm.GFunction != nil {
					return curr, gm.GFunction
				}
			}
		}
		if curr.FieldTable != nil {
			if fld, exists := curr.FieldTable["out"]; exists {
				if inner, ok := fld.Fvalue.(*object.Object); ok && inner != nil && !object.IsNull(inner) {
					curr = inner
					continue
				}
			}
		}
		break
	}
	return nil, nil
}

// "java/io/FileReader.transferTo(Ljava/io/Writer;)J"
func fileReaderTransferTo(params []interface{}) interface{} {
	self, osFile, errBlk := getFileReaderHandle(params, "fileReaderTransferTo")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "fileReaderTransferTo: out is null")
	}
	outObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "fileReaderTransferTo: out is not an object")
	}

	writeTarget, writeFunc := resolveWriterWriteFunc(outObj)
	var directWriter io.Writer
	if writeFunc == nil {
		w, ok := ghelpers.ResolveStreamWriter(outObj, 0, false)
		if !ok {
			return ghelpers.GetGErrBlk(excNames.IOException, "fileReaderTransferTo: No suitable write method found for Writer")
		}
		directWriter = w
	}

	const chunkSize = 8192
	var transferred int64
	var pendingHighSurrogate uint16
	hasPendingHighSurrogate := false
	for {
		chars, eof, err := readCharsFromFileReader(self, osFile, chunkSize)
		if err != nil {
			return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("fileReaderTransferTo: read failed: %s", err.Error()))
		}
		if len(chars) > 0 {
			if writeFunc != nil {
				intChars := make([]int64, len(chars))
				for i, c := range chars {
					intChars[i] = int64(c)
				}
				arrObj := object.MakePrimitiveObject("[C", types.IntArray, intChars)
				res := writeFunc([]interface{}{writeTarget, arrObj, int64(0), int64(len(intChars))})
				if geb, isErr := res.(*ghelpers.GErrBlk); isErr {
					return geb
				}
			} else {
				charsToWrite := chars
				if hasPendingHighSurrogate {
					charsToWrite = append([]uint16{pendingHighSurrogate}, charsToWrite...)
					hasPendingHighSurrogate = false
				}
				if !eof && len(charsToWrite) > 0 {
					last := charsToWrite[len(charsToWrite)-1]
					if last >= 0xD800 && last <= 0xDBFF {
						pendingHighSurrogate = last
						hasPendingHighSurrogate = true
						charsToWrite = charsToWrite[:len(charsToWrite)-1]
					}
				}
				if len(charsToWrite) > 0 {
					encoded := []byte(string(utf16.Decode(charsToWrite)))
					if _, wErr := directWriter.Write(encoded); wErr != nil {
						return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("fileReaderTransferTo: write failed: %s", wErr.Error()))
					}
				}
			}
			transferred += int64(len(chars))
		}
		if eof || len(chars) == 0 {
			ghelpers.EofSet(self, true)
			break
		}
	}

	if hasPendingHighSurrogate {
		encoded := []byte(string(utf16.Decode([]uint16{pendingHighSurrogate})))
		if _, wErr := directWriter.Write(encoded); wErr != nil {
			return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("fileReaderTransferTo: write failed: %s", wErr.Error()))
		}
	}

	return transferred
}
