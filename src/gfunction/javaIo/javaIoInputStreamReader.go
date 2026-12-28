/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2023 by  the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaIo

import (
	"fmt"
	"io"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
	"os"
)

func Load_Io_InputStreamReader() {

	ghelpers.MethodSignatures["java/io/InputStreamReader.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/io/InputStreamReader.<init>(Ljava/io/InputStream;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  inputStreamReaderInit,
		}

	ghelpers.MethodSignatures["java/io/InputStreamReader.<init>(Ljava/io/InputStream;Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  inputStreamReaderInitCharsetName,
		}

	ghelpers.MethodSignatures["java/io/InputStreamReader.<init>(Ljava/io/InputStream;Ljava/nio/charset/Charset;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  inputStreamReaderInitCharset,
		}

	ghelpers.MethodSignatures["java/io/InputStreamReader.<init>(Ljava/io/InputStream;Ljava/nio/charset/CharsetDecoder;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  inputStreamReaderInitCharsetDecoder,
		}

	ghelpers.MethodSignatures["java/io/InputStreamReader.close()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  isrClose,
		}

	ghelpers.MethodSignatures["java/io/InputStreamReader.getEncoding()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ReturnCharsetName,
		}

	ghelpers.MethodSignatures["java/io/InputStreamReader.read()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  isrReadOneChar,
		}

	ghelpers.MethodSignatures["java/io/InputStreamReader.read([CII)I"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  isrReadCharBufferSubset,
		}

	ghelpers.MethodSignatures["java/io/InputStreamReader.ready()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  isrReady,
		}

}

// "java/io/InputStreamReader.<init>(Ljava/io/InputStream;)V"
func inputStreamReaderInit(params []interface{}) interface{} {

	// Get file path field.
	fldPath, ok := params[1].(*object.Object).FieldTable[ghelpers.FilePath]
	if !ok {
		errMsg := "inputStreamReaderInit: InputStream object lacks a ghelpers.FilePath field"
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}

	// Get file handle field.
	fldHandle, ok := params[1].(*object.Object).FieldTable[ghelpers.FileHandle]
	if !ok {
		errMsg := "inputStreamReaderInit: InputStream object lacks a ghelpers.FileHandle field"
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}
	osFile, ok := fldHandle.Fvalue.(*os.File)
	if !ok || osFile == nil {
		errMsg := "inputStreamReaderInit: ghelpers.FileHandle is not a valid *os.File"
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}

	// Get file statistics.
	_, err := osFile.Stat()
	if err != nil {
		pathStr := string(fldPath.Fvalue.([]byte))
		errMsg := fmt.Sprintf("inputStreamReaderInit: os.Stat(%s) failed, reason: %s", pathStr, err.Error())
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}

	// Copy file path into the InputStreamReader object.
	params[0].(*object.Object).FieldTable[ghelpers.FilePath] = fldPath

	// Copy file handle into the InputStreamReader object.
	params[0].(*object.Object).FieldTable[ghelpers.FileHandle] = fldHandle

	return nil
}

func attachInputStreamToISR(self, inObj *object.Object, funcName string) *ghelpers.GErrBlk {
	if inObj.FieldTable == nil {
		return ghelpers.GetGErrBlk(excNames.IOException, funcName+": InputStream object lacks a ghelpers.FileHandle field")
	}

	var osFile *os.File
	var fldHandle object.Field
	for _, fieldName := range []string{ghelpers.FileHandle, "value"} {
		if fld, exists := inObj.FieldTable[fieldName]; exists && fld.Fvalue != nil {
			if f, ok := fld.Fvalue.(*os.File); ok && f != nil {
				osFile = f
				fldHandle = object.Field{Ftype: ghelpers.FileHandle, Fvalue: f}
				break
			}
		}
	}
	if osFile == nil {
		return ghelpers.GetGErrBlk(excNames.IOException, funcName+": InputStream object lacks a valid ghelpers.FileHandle field")
	}

	if _, err := osFile.Stat(); err != nil {
		errMsg := fmt.Sprintf("%s: os.Stat failed, reason: %s", funcName, err.Error())
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}

	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	if fldPath, exists := inObj.FieldTable[ghelpers.FilePath]; exists {
		self.FieldTable[ghelpers.FilePath] = fldPath
	} else {
		self.FieldTable[ghelpers.FilePath] = object.Field{
			Ftype:  types.JavaByteArray,
			Fvalue: object.JavaByteArrayFromGoString(osFile.Name()),
		}
	}
	self.FieldTable[ghelpers.FileHandle] = fldHandle
	return nil
}

// "java/io/InputStreamReader.<init>(Ljava/io/InputStream;Ljava/lang/String;)V"
func inputStreamReaderInitCharsetName(params []interface{}) interface{} {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "inputStreamReaderInitCharsetName: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "inputStreamReaderInitCharsetName: InputStream is null")
	}
	if params[2] == nil || object.IsNull(params[2]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "inputStreamReaderInitCharsetName: charsetName is null")
	}

	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "inputStreamReaderInitCharsetName: receiver is not an object")
	}
	inObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "inputStreamReaderInitCharsetName: InputStream is not an object")
	}
	csNameObj, ok := params[2].(*object.Object)
	if !ok || !object.IsStringObject(csNameObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "inputStreamReaderInitCharsetName: charsetName is not a String")
	}

	rawName := object.GoStringFromStringObject(csNameObj)
	canonical, ok := ghelpers.CanonicalCharsetName(rawName)
	if !ok {
		errMsg := fmt.Sprintf("inputStreamReaderInitCharsetName: unsupported charset %q", rawName)
		return ghelpers.GetGErrBlk(excNames.UnsupportedEncodingException, errMsg)
	}

	if errBlk := attachInputStreamToISR(self, inObj, "inputStreamReaderInitCharsetName"); errBlk != nil {
		return errBlk
	}
	self.FieldTable["$charsetName"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(canonical)}
	return nil
}

// "java/io/InputStreamReader.<init>(Ljava/io/InputStream;Ljava/nio/charset/Charset;)V"
func inputStreamReaderInitCharset(params []interface{}) interface{} {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "inputStreamReaderInitCharset: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "inputStreamReaderInitCharset: InputStream is null")
	}
	csObj, canonical, errBlk := validateFileReaderCharset(params[2], "inputStreamReaderInitCharset")
	if errBlk != nil {
		return errBlk
	}

	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "inputStreamReaderInitCharset: receiver is not an object")
	}
	inObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "inputStreamReaderInitCharset: InputStream is not an object")
	}

	if errBlk := attachInputStreamToISR(self, inObj, "inputStreamReaderInitCharset"); errBlk != nil {
		return errBlk
	}
	self.FieldTable["charset"] = object.Field{Ftype: "Ljava/nio/charset/Charset;", Fvalue: csObj}
	self.FieldTable["$charsetName"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(canonical)}
	return nil
}

// "java/io/InputStreamReader.<init>(Ljava/io/InputStream;Ljava/nio/charset/CharsetDecoder;)V"
func inputStreamReaderInitCharsetDecoder(params []interface{}) interface{} {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "inputStreamReaderInitCharsetDecoder: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "inputStreamReaderInitCharsetDecoder: InputStream is null")
	}
	if params[2] == nil || object.IsNull(params[2]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "inputStreamReaderInitCharsetDecoder: CharsetDecoder is null")
	}

	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "inputStreamReaderInitCharsetDecoder: receiver is not an object")
	}
	inObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "inputStreamReaderInitCharsetDecoder: InputStream is not an object")
	}
	decObj, ok := params[2].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "inputStreamReaderInitCharsetDecoder: CharsetDecoder is not an object")
	}

	var csObj *object.Object
	canonical := "UTF-8"
	if decObj.FieldTable != nil {
		if fld, exists := decObj.FieldTable["charset"]; exists && fld.Fvalue != nil && !object.IsNull(fld.Fvalue) {
			if cObj, ok := fld.Fvalue.(*object.Object); ok {
				csObj = cObj
				if name, ok := ghelpers.ExtractCharsetName(cObj); ok {
					canon, ok := ghelpers.CanonicalCharsetName(name)
					if !ok {
						errMsg := fmt.Sprintf("inputStreamReaderInitCharsetDecoder: unsupported charset %q", name)
						return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
					}
					canonical = canon
				}
			}
		}
	}

	if errBlk := attachInputStreamToISR(self, inObj, "inputStreamReaderInitCharsetDecoder"); errBlk != nil {
		return errBlk
	}
	self.FieldTable["decoder"] = object.Field{Ftype: "Ljava/nio/charset/CharsetDecoder;", Fvalue: decObj}
	if csObj != nil {
		self.FieldTable["charset"] = object.Field{Ftype: "Ljava/nio/charset/Charset;", Fvalue: csObj}
	}
	self.FieldTable["$charsetName"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(canonical)}
	return nil
}

// "java/io/InputStreamReader.close()V"
func isrClose(params []interface{}) interface{} {

	// Get file handle.
	osFile, ok := params[0].(*object.Object).FieldTable[ghelpers.FileHandle].Fvalue.(*os.File)
	if !ok {
		errMsg := "isrClose: InputStreamReader object lacks a ghelpers.FileHandle field"
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}

	// Close the file.
	err := osFile.Close()
	if err != nil {
		errMsg := fmt.Sprintf("isrClose: osFile.Close() failed, reason: %s", err.Error())
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}
	return nil
}

// Almost a duplicate of fisReadOne in fileInputStream.go
// "java/io/InputStreamReader.read()I"
func isrReadOneChar(params []interface{}) interface{} {

	// Get InputStream object.
	obj := params[0].(*object.Object)

	// Get file handle.
	osFile, ok := obj.FieldTable[ghelpers.FileHandle].Fvalue.(*os.File)
	if !ok {
		errMsg := "isrReadOneChar: InputStreamReader object lacks a ghelpers.FileHandle field"
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}

	// Need a one-byte buffer.
	buffer := make([]byte, 1)

	// Read one byte.
	_, err := osFile.Read(buffer)
	if err == io.EOF {
		ghelpers.EofSet(obj, true)
		return int64(-1) // return -1 on EOF
	}
	if err != nil {
		errMsg := fmt.Sprintf("isrReadOneChar: osFile.Read failed, reason: %s", err.Error())
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}

	// Return the byte as an integer.
	return int64(buffer[0])
}

// "java/io/InputStreamReader.read([CII)I"
func isrReadCharBufferSubset(params []interface{}) interface{} {

	// Get InputStream object.
	obj := params[0].(*object.Object)

	// Get file handle.
	osFile, ok := obj.FieldTable[ghelpers.FileHandle].Fvalue.(*os.File)
	if !ok {
		errMsg := "isrReadCharBufferSubset: InputStreamReader object lacks a ghelpers.FileHandle field"
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}

	// Get the parameter buffer, offset, and length.
	intArray, ok := params[1].(*object.Object).FieldTable["value"].Fvalue.([]int64)
	if !ok {
		errMsg := "isrReadCharBufferSubset: InputStreamReader trouble with character array buffer"
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}
	var offset, length int64
	if len(params) > 2 {
		offset = params[2].(int64)
		length = params[3].(int64)
	} else {
		offset = 0
		length = int64(len(intArray))
	}

	// Check parameters.
	if length == 0 {
		return int64(0)
	}
	if length < 0 || offset < 0 || length > (int64(len(intArray))-offset) {
		errMsg := fmt.Sprintf("isrReadCharBufferSubset: Error in parameters: offset=%d, length=%d, char.array.length=%d",
			offset, length, len(intArray))
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, errMsg)
	}

	// Fill the replacement byte buffer.
	inBytes := make([]byte, length)
	nbytes, err := osFile.Read(inBytes)
	if err == io.EOF {
		ghelpers.EofSet(obj, true)
		return int64(-1) // return -1 on EOF
	}
	if err != nil {
		errMsg := fmt.Sprintf("isrReadCharBufferSubset: osFile.Read failed, reason: %s", err.Error())
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}

	// Update the parameter buffer, beginning at the offset.
	for ii := int64(0); ii < int64(nbytes); ii++ {
		intArray[offset+ii] = int64(inBytes[ii])
	}

	// Update the parameter buffer.
	fld := object.Field{Ftype: types.IntArray, Fvalue: intArray}
	params[1].(*object.Object).FieldTable["value"] = fld

	// Return the number of bytes.
	return int64(nbytes)

}

// "java/io/InputStreamReader.ready()Z"
func isrReady(params []interface{}) interface{} {
	self := params[0].(*object.Object)
	osFile, ok := self.FieldTable[ghelpers.FileHandle].Fvalue.(*os.File)
	if !ok || osFile == nil {
		return ghelpers.GetGErrBlk(excNames.IOException, "isrReady: object lacks a valid ghelpers.FileHandle field")
	}
	if _, err := osFile.Stat(); err != nil {
		return types.JavaBoolFalse
	}
	return types.JavaBoolTrue
}
