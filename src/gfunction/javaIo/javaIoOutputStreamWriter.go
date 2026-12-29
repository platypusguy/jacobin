/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2023 by  the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaIo

import (
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"os"
)

func Load_Io_OutputStreamWriter() {

	ghelpers.MethodSignatures["java/io/OutputStreamWriter.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/io/OutputStreamWriter.<init>(Ljava/io/OutputStream;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  initOutputStreamWriter,
		}

	ghelpers.MethodSignatures["java/io/OutputStreamWriter.close()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  oswClose,
		}

	ghelpers.MethodSignatures["java/io/OutputStreamWriter.flush()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  oswFlush,
		}

	ghelpers.MethodSignatures["java/io/OutputStreamWriter.write(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  oswWriteOneChar,
		}

	ghelpers.MethodSignatures["java/io/OutputStreamWriter.write([CII)V"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  oswWriteCharBuffer,
		}

	ghelpers.MethodSignatures["java/io/OutputStreamWriter.write(Ljava/lang/String;II)V"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  oswWriteString,
		}

	// -----------------------------------------
	// Additional constructors and member methods
	// -----------------------------------------

	ghelpers.MethodSignatures["java/io/OutputStreamWriter.<init>(Ljava/io/OutputStream;Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  initOutputStreamWriterCharsetName,
		}

	ghelpers.MethodSignatures["java/io/OutputStreamWriter.<init>(Ljava/io/OutputStream;Ljava/nio/charset/Charset;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  initOutputStreamWriterCharset,
		}

	ghelpers.MethodSignatures["java/io/OutputStreamWriter.<init>(Ljava/io/OutputStream;Ljava/nio/charset/CharsetEncoder;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  initOutputStreamWriterCharsetEncoder,
		}

	ghelpers.MethodSignatures["java/io/OutputStreamWriter.<init>(Ljava/io/OutputStream;Ljava/nio/charset/CharsetDecoder;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  initOutputStreamWriterCharsetEncoder,
		}

	ghelpers.MethodSignatures["java/io/OutputStreamWriter.getEncoding()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  oswGetEncoding,
		}

}

// "java/io/OutputStreamWriter.<init>(Ljava/io/OutputStream;)V"
func initOutputStreamWriter(params []interface{}) interface{} {

	// Get file path field.
	fldPath, ok := params[1].(*object.Object).FieldTable[ghelpers.FilePath]
	if !ok {
		errMsg := "initOutputStreamWriter: OutputStream object lacks a ghelpers.FilePath field"
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}

	// Get file handle field.
	fldHandle, ok := params[1].(*object.Object).FieldTable[ghelpers.FileHandle]
	if !ok {
		errMsg := "initOutputStreamWriter: OutputStream object lacks a ghelpers.FileHandle field"
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}
	osFile, ok := fldHandle.Fvalue.(*os.File)
	if !ok || osFile == nil {
		errMsg := "initOutputStreamWriter: ghelpers.FileHandle is not a valid *os.File"
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}

	// Get file statistics.
	_, err := osFile.Stat()
	if err != nil {
		pathStr := string(fldPath.Fvalue.([]byte))
		errMsg := fmt.Sprintf("initOutputStreamWriter: os.Stat(%s) failed, reason: %s", pathStr, err.Error())
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}

	// Copy file path into the OutputStreamWriter object.
	params[0].(*object.Object).FieldTable[ghelpers.FilePath] = fldPath

	// Copy file handle into the OutputStreamWriter object.
	params[0].(*object.Object).FieldTable[ghelpers.FileHandle] = fldHandle

	return nil
}

func attachOutputStreamToOSW(self, outObj *object.Object, funcName string) *ghelpers.GErrBlk {
	if outObj.FieldTable == nil {
		return ghelpers.GetGErrBlk(excNames.IOException, funcName+": OutputStream object lacks a ghelpers.FileHandle field")
	}

	var osFile *os.File
	var fldHandle object.Field
	for _, fieldName := range []string{ghelpers.FileHandle, "value"} {
		if fld, exists := outObj.FieldTable[fieldName]; exists && fld.Fvalue != nil {
			if f, ok := fld.Fvalue.(*os.File); ok && f != nil {
				osFile = f
				fldHandle = object.Field{Ftype: ghelpers.FileHandle, Fvalue: f}
				break
			}
		}
	}
	if osFile == nil {
		return ghelpers.GetGErrBlk(excNames.IOException, funcName+": OutputStream object lacks a valid ghelpers.FileHandle field")
	}

	if _, err := osFile.Stat(); err != nil {
		errMsg := fmt.Sprintf("%s: os.Stat failed, reason: %s", funcName, err.Error())
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}

	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	if fldPath, exists := outObj.FieldTable[ghelpers.FilePath]; exists {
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

// "java/io/OutputStreamWriter.<init>(Ljava/io/OutputStream;Ljava/lang/String;)V"
func initOutputStreamWriterCharsetName(params []interface{}) interface{} {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initOutputStreamWriterCharsetName: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initOutputStreamWriterCharsetName: OutputStream is null")
	}
	if params[2] == nil || object.IsNull(params[2]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initOutputStreamWriterCharsetName: charsetName is null")
	}

	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initOutputStreamWriterCharsetName: receiver is not an object")
	}
	outObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initOutputStreamWriterCharsetName: OutputStream is not an object")
	}
	csNameObj, ok := params[2].(*object.Object)
	if !ok || !object.IsStringObject(csNameObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initOutputStreamWriterCharsetName: charsetName is not a String")
	}

	rawName := object.GoStringFromStringObject(csNameObj)
	canonical, ok := ghelpers.CanonicalCharsetName(rawName)
	if !ok {
		errMsg := fmt.Sprintf("initOutputStreamWriterCharsetName: unsupported charset %q", rawName)
		return ghelpers.GetGErrBlk(excNames.UnsupportedEncodingException, errMsg)
	}

	if errBlk := attachOutputStreamToOSW(self, outObj, "initOutputStreamWriterCharsetName"); errBlk != nil {
		return errBlk
	}
	self.FieldTable["$charsetName"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(canonical)}
	return nil
}

// "java/io/OutputStreamWriter.<init>(Ljava/io/OutputStream;Ljava/nio/charset/Charset;)V"
func initOutputStreamWriterCharset(params []interface{}) interface{} {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initOutputStreamWriterCharset: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initOutputStreamWriterCharset: OutputStream is null")
	}
	csObj, canonical, errBlk := validateFileReaderCharset(params[2], "initOutputStreamWriterCharset")
	if errBlk != nil {
		return errBlk
	}

	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initOutputStreamWriterCharset: receiver is not an object")
	}
	outObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initOutputStreamWriterCharset: OutputStream is not an object")
	}

	if errBlk := attachOutputStreamToOSW(self, outObj, "initOutputStreamWriterCharset"); errBlk != nil {
		return errBlk
	}
	self.FieldTable["charset"] = object.Field{Ftype: "Ljava/nio/charset/Charset;", Fvalue: csObj}
	self.FieldTable["$charsetName"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(canonical)}
	return nil
}

// "java/io/OutputStreamWriter.<init>(Ljava/io/OutputStream;Ljava/nio/charset/CharsetEncoder;)V"
// "java/io/OutputStreamWriter.<init>(Ljava/io/OutputStream;Ljava/nio/charset/CharsetDecoder;)V"
func initOutputStreamWriterCharsetEncoder(params []interface{}) interface{} {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initOutputStreamWriterCharsetEncoder: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initOutputStreamWriterCharsetEncoder: OutputStream is null")
	}
	if params[2] == nil || object.IsNull(params[2]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initOutputStreamWriterCharsetEncoder: CharsetEncoder is null")
	}

	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initOutputStreamWriterCharsetEncoder: receiver is not an object")
	}
	outObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initOutputStreamWriterCharsetEncoder: OutputStream is not an object")
	}
	encObj, ok := params[2].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initOutputStreamWriterCharsetEncoder: CharsetEncoder is not an object")
	}

	var csObj *object.Object
	canonical := "UTF-8"
	if encObj.FieldTable != nil {
		if fld, exists := encObj.FieldTable["charset"]; exists && fld.Fvalue != nil && !object.IsNull(fld.Fvalue) {
			if cObj, ok := fld.Fvalue.(*object.Object); ok {
				csObj = cObj
				if name, ok := ghelpers.ExtractCharsetName(cObj); ok {
					canon, ok := ghelpers.CanonicalCharsetName(name)
					if !ok {
						errMsg := fmt.Sprintf("initOutputStreamWriterCharsetEncoder: unsupported charset %q", name)
						return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
					}
					canonical = canon
				}
			}
		}
	}

	if errBlk := attachOutputStreamToOSW(self, outObj, "initOutputStreamWriterCharsetEncoder"); errBlk != nil {
		return errBlk
	}
	self.FieldTable["encoder"] = object.Field{Ftype: "Ljava/nio/charset/CharsetEncoder;", Fvalue: encObj}
	if csObj != nil {
		self.FieldTable["charset"] = object.Field{Ftype: "Ljava/nio/charset/Charset;", Fvalue: csObj}
	}
	self.FieldTable["$charsetName"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(canonical)}
	return nil
}

// "java/io/OutputStreamWriter.getEncoding()Ljava/lang/String;"
func oswGetEncoding(params []interface{}) interface{} {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "oswGetEncoding: null receiver")
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "oswGetEncoding: receiver is not an object")
	}
	if self.FieldTable == nil {
		return object.Null
	}

	// If stream is closed (missing handle or Stat fails), JDK returns null.
	fldHandle, exists := self.FieldTable[ghelpers.FileHandle]
	if !exists || fldHandle.Fvalue == nil {
		return object.Null
	}
	if osFile, ok := fldHandle.Fvalue.(*os.File); ok {
		if osFile == nil {
			return object.Null
		}
		if _, err := osFile.Stat(); err != nil {
			return object.Null
		}
	}

	if fld, exists := self.FieldTable["$charsetName"]; exists {
		if sObj, ok := fld.Fvalue.(*object.Object); ok && sObj != nil && object.IsStringObject(sObj) {
			return sObj
		}
	}
	if fld, exists := self.FieldTable["charset"]; exists {
		if csObj, ok := fld.Fvalue.(*object.Object); ok && csObj != nil && !object.IsNull(csObj) {
			if name, ok := ghelpers.ExtractCharsetName(csObj); ok {
				return object.StringObjectFromGoString(name)
			}
		}
	}
	enc := globals.GetCharsetName()
	if enc == "" {
		enc = "UTF-8"
	}
	return object.StringObjectFromGoString(enc)
}

func oswClose(params []interface{}) interface{} {

	// Get file handle.
	osFile, ok := params[0].(*object.Object).FieldTable[ghelpers.FileHandle].Fvalue.(*os.File)
	if !ok {
		errMsg := "oswClose: OutputStreamWriter object lacks a ghelpers.FileHandle field"
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}

	// Close the file.
	err := osFile.Close()
	if err != nil {
		errMsg := fmt.Sprintf("oswClose: osFile.Close() failed, reason: %s", err.Error())
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}
	return nil
}

func oswFlush(params []interface{}) interface{} {

	// Get file handle.
	osFile, ok := params[0].(*object.Object).FieldTable[ghelpers.FileHandle].Fvalue.(*os.File)
	if !ok {
		errMsg := "oswFlush: OutputStreamWriter object lacks a ghelpers.FileHandle field"
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}

	// Flush the file's buffers.
	err := osFile.Sync()
	if err != nil {
		errMsg := fmt.Sprintf("oswFlush: osFile.Sync() failed, reason: %s", err.Error())
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}
	return nil
}

// "java/io/OutputStreamWriter.write(I)"
func oswWriteOneChar(params []interface{}) interface{} {

	// Get OutputStream object.
	obj := params[0].(*object.Object)

	// Get file handle.
	osFile, ok := obj.FieldTable[ghelpers.FileHandle].Fvalue.(*os.File)
	if !ok {
		errMsg := "oswWriteOneChar: OutputStreamWriter object lacks a ghelpers.FileHandle field"
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}

	// Get the integer argument.
	wint, ok := params[1].(int64)
	if !ok {
		errMsg := "oswWriteOneChar: Error in integer argument"
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}

	// Create a one-byte buffer.
	buffer := make([]byte, 1)
	buffer[0] = byte(wint % 256)

	// Write one byte.
	_, err := osFile.Write(buffer)
	if err != nil {
		errMsg := fmt.Sprintf("oswWriteOneChar: osFile.Write failed, reason: %s", err.Error())
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}

	return nil
}

// "java/io/OutputStreamWriter.write([CII)I"
func oswWriteCharBuffer(params []interface{}) interface{} {

	// Get file handle.
	osFile, ok := params[0].(*object.Object).FieldTable[ghelpers.FileHandle].Fvalue.(*os.File)
	if !ok {
		errMsg := "oswWriteCharBuffer: OutputStreamWriter object lacks a ghelpers.FileHandle field"
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}

	// Get the parameter buffer, offset, and length.
	intArray, ok := params[1].(*object.Object).FieldTable["value"].Fvalue.([]int64)
	if !ok {
		errMsg := "oswWriteCharBuffer: Trouble with value field ([]int64)"
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}
	offset := params[2].(int64)
	length := params[3].(int64)

	// Check parameters.
	if length == 0 {
		return int64(0)
	}
	if length < 0 || offset < 0 || length > (int64(len(intArray))-offset) {
		errMsg := fmt.Sprintf("oswWriteCharBuffer: Error in parameters: offset=%d, length=%d, char.array.length=%d",
			offset, length, len(intArray))
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, errMsg)
	}

	// Create and fill a byte buffer.
	outBytes := make([]byte, length)
	for ii := int64(0); ii < length; ii++ {
		outBytes[ii] = byte(intArray[offset+ii])
	}

	// Write the byte buffer.
	_, err := osFile.Write(outBytes)
	if err != nil {
		errMsg := fmt.Sprintf("oswWriteCharBuffer: osFile.Write failed, reason: %s", err.Error())
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}

	return nil
}

// "java/io/OutputStreamWriter.write(Ljava/lang/String;II)I"
// "java/io/OutputStreamWriter.write(Ljava/lang/String)I"
func oswWriteString(params []interface{}) interface{} {

	// Get file handle.
	osFile, ok := params[0].(*object.Object).FieldTable[ghelpers.FileHandle].Fvalue.(*os.File)
	if !ok {
		errMsg := "oswWriteString: OutputStreamWriter object lacks a ghelpers.FileHandle field"
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}

	// Get the parameter string byte array, offset, and length.
	javaBytes, ok := params[1].(*object.Object).FieldTable["value"].Fvalue.([]types.JavaByte)
	if !ok {
		errMsg := "oswWriteString: Trouble with value field"
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}
	paramBytes := object.GoByteArrayFromJavaByteArray(javaBytes)
	var offset, length int64
	if len(params) == 4 {
		offset = params[2].(int64)
		length = params[3].(int64)
	} else {
		offset = 0
		length = int64(len(paramBytes))
	}

	// Check parameters.
	if length == 0 {
		return nil
	}
	if length < 0 || offset < 0 || length > (int64(len(paramBytes))-offset) {
		errMsg := fmt.Sprintf("oswWriteString: Error in parameters: offset=%d, length=%d, char.array.length=%d",
			offset, length, len(paramBytes))
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, errMsg)
	}

	// Create and fill a byte buffer.
	outBytes := make([]byte, length)
	for ii := int64(0); ii < length; ii++ {
		outBytes[ii] = paramBytes[offset+ii]
	}

	// Write the byte buffer.
	_, err := osFile.Write(outBytes)
	if err != nil {
		errMsg := fmt.Sprintf("oswWriteString: osFile.Write failed, reason: %s", err.Error())
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}

	return nil
}
