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
	"jacobin/src/object"
	"jacobin/src/types"
	"os"
)

func Load_Io_FileWriter() {

	ghelpers.MethodSignatures["java/io/FileWriter.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/io/FileWriter.<init>(Ljava/io/File;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  initFileOutputStreamFile,
		}

	ghelpers.MethodSignatures["java/io/FileWriter.<init>(Ljava/io/File;Z)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  initFileOutputStreamFileBoolean,
		}

	ghelpers.MethodSignatures["java/io/FileWriter.<init>(Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  initFileOutputStreamString,
		}

	ghelpers.MethodSignatures["java/io/FileWriter.<init>(Ljava/lang/String;Z)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  initFileOutputStreamStringBoolean,
		}

	ghelpers.MethodSignatures["java/io/FileWriter.close()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  oswClose,
		}

	ghelpers.MethodSignatures["java/io/FileWriter.flush()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  oswFlush,
		}

	ghelpers.MethodSignatures["java/io/FileWriter.write(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  oswWriteOneChar,
		}

	ghelpers.MethodSignatures["java/io/FileWriter.write([CII)V"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  oswWriteCharBuffer,
		}

	ghelpers.MethodSignatures["java/io/FileWriter.write(Ljava/lang/String;II)V"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  oswWriteString,
		}

	ghelpers.MethodSignatures["java/io/FileWriter.write(Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  oswWriteString,
		}

	// -----------------------------------------
	// Additional <init> functions
	// -----------------------------------------

	ghelpers.MethodSignatures["java/io/FileWriter.<init>(Ljava/io/File;Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  initFileWriterFileCharsetName,
		}

	ghelpers.MethodSignatures["java/io/FileWriter.<init>(Ljava/io/FileDescriptor;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  initFileWriterFD,
		}

	ghelpers.MethodSignatures["java/io/FileWriter.<init>(Ljava/io/File;Ljava/nio/charset/Charset;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  initFileWriterFileCharset,
		}

	ghelpers.MethodSignatures["java/io/FileWriter.<init>(Ljava/io/File;Ljava/nio/charset/Charset;Z)V"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  initFileWriterFileCharsetAppend,
		}

	ghelpers.MethodSignatures["java/io/FileWriter.<init>(Ljava/lang/String;Ljava/nio/charset/Charset;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  initFileWriterStringCharset,
		}

	ghelpers.MethodSignatures["java/io/FileWriter.<init>(Ljava/lang/String;Ljava/nio/charset/Charset;Z)V"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  initFileWriterStringCharsetAppend,
		}

}

func openFileForWriter(pathStr string, appendMode bool, funcName string) (*os.File, *ghelpers.GErrBlk) {
	var osFile *os.File
	var err error
	if appendMode {
		osFile, err = os.OpenFile(pathStr, os.O_APPEND|os.O_CREATE|os.O_WRONLY, ghelpers.CreateFilePermissions)
	} else {
		osFile, err = os.Create(pathStr)
	}
	if err != nil {
		errMsg := fmt.Sprintf("%s: opening %s failed, reason: %s", funcName, pathStr, err.Error())
		return nil, ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}
	return osFile, nil
}

func extractFilePathFromFileObj(fileObj *object.Object, funcName string) (object.Field, string, *ghelpers.GErrBlk) {
	if fileObj.FieldTable == nil {
		return object.Field{}, "", ghelpers.GetGErrBlk(excNames.IOException, funcName+": File object lacks a ghelpers.FilePath field")
	}
	fld, ok := fileObj.FieldTable[ghelpers.FilePath]
	if !ok {
		return object.Field{}, "", ghelpers.GetGErrBlk(excNames.IOException, funcName+": File object lacks a ghelpers.FilePath field")
	}
	switch v := fld.Fvalue.(type) {
	case []types.JavaByte:
		return fld, object.GoStringFromJavaByteArray(v), nil
	case []byte:
		return fld, string(v), nil
	default:
		return object.Field{}, "", ghelpers.GetGErrBlk(excNames.IOException, funcName+": File object has invalid ghelpers.FilePath field")
	}
}

// "java/io/FileWriter.<init>(Ljava/io/File;Ljava/lang/String;)V"
func initFileWriterFileCharsetName(params []interface{}) interface{} {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initFileWriterFileCharsetName: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initFileWriterFileCharsetName: File is null")
	}
	if params[2] == nil || object.IsNull(params[2]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initFileWriterFileCharsetName: charsetName is null")
	}

	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initFileWriterFileCharsetName: receiver is not an object")
	}
	fileObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initFileWriterFileCharsetName: File is not an object")
	}
	csNameObj, ok := params[2].(*object.Object)
	if !ok || !object.IsStringObject(csNameObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initFileWriterFileCharsetName: charsetName is not a String")
	}

	rawName := object.GoStringFromStringObject(csNameObj)
	canonical, ok := ghelpers.CanonicalCharsetName(rawName)
	if !ok {
		errMsg := fmt.Sprintf("initFileWriterFileCharsetName: unsupported charset %q", rawName)
		return ghelpers.GetGErrBlk(excNames.UnsupportedEncodingException, errMsg)
	}

	fld, pathStr, errBlk := extractFilePathFromFileObj(fileObj, "initFileWriterFileCharsetName")
	if errBlk != nil {
		return errBlk
	}
	osFile, errBlk := openFileForWriter(pathStr, false, "initFileWriterFileCharsetName")
	if errBlk != nil {
		return errBlk
	}

	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	self.FieldTable[ghelpers.FilePath] = fld
	self.FieldTable[ghelpers.FileHandle] = object.Field{Ftype: ghelpers.FileHandle, Fvalue: osFile}
	self.FieldTable["$charsetName"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(canonical)}
	return nil
}

// "java/io/FileWriter.<init>(Ljava/io/FileDescriptor;)V"
func initFileWriterFD(params []interface{}) interface{} {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initFileWriterFD: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initFileWriterFD: FileDescriptor is null")
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initFileWriterFD: receiver is not an object")
	}
	fdObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initFileWriterFD: FileDescriptor is not an object")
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
		return ghelpers.GetGErrBlk(excNames.IOException, "initFileWriterFD: invalid FileDescriptor")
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
	self.FieldTable[ghelpers.FileHandle] = object.Field{Ftype: ghelpers.FileHandle, Fvalue: osFile}
	return nil
}

func initFileWriterFileCharsetInternal(params []interface{}, appendMode bool, funcName string) interface{} {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, funcName+": null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, funcName+": File is null")
	}
	csObj, canonical, errBlk := validateFileReaderCharset(params[2], funcName)
	if errBlk != nil {
		return errBlk
	}

	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, funcName+": receiver is not an object")
	}
	fileObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, funcName+": File is not an object")
	}

	fld, pathStr, errBlk := extractFilePathFromFileObj(fileObj, funcName)
	if errBlk != nil {
		return errBlk
	}
	osFile, errBlk := openFileForWriter(pathStr, appendMode, funcName)
	if errBlk != nil {
		return errBlk
	}

	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	self.FieldTable[ghelpers.FilePath] = fld
	self.FieldTable[ghelpers.FileHandle] = object.Field{Ftype: ghelpers.FileHandle, Fvalue: osFile}
	self.FieldTable["charset"] = object.Field{Ftype: "Ljava/nio/charset/Charset;", Fvalue: csObj}
	self.FieldTable["$charsetName"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(canonical)}
	return nil
}

// "java/io/FileWriter.<init>(Ljava/io/File;Ljava/nio/charset/Charset;)V"
func initFileWriterFileCharset(params []interface{}) interface{} {
	return initFileWriterFileCharsetInternal(params, false, "initFileWriterFileCharset")
}

// "java/io/FileWriter.<init>(Ljava/io/File;Ljava/nio/charset/Charset;Z)V"
func initFileWriterFileCharsetAppend(params []interface{}) interface{} {
	if len(params) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initFileWriterFileCharsetAppend: missing append argument")
	}
	appendVal, ok := ghelpers.GetInt64Val(params[3])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initFileWriterFileCharsetAppend: invalid append argument")
	}
	return initFileWriterFileCharsetInternal(params, appendVal != 0, "initFileWriterFileCharsetAppend")
}

func initFileWriterStringCharsetInternal(params []interface{}, appendMode bool, funcName string) interface{} {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, funcName+": null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, funcName+": fileName is null")
	}
	csObj, canonical, errBlk := validateFileReaderCharset(params[2], funcName)
	if errBlk != nil {
		return errBlk
	}

	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, funcName+": receiver is not an object")
	}
	strObj, ok := params[1].(*object.Object)
	if !ok || !object.IsStringObject(strObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, funcName+": fileName is not a String")
	}

	pathStr := object.GoStringFromStringObject(strObj)
	osFile, errBlk := openFileForWriter(pathStr, appendMode, funcName)
	if errBlk != nil {
		return errBlk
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

// "java/io/FileWriter.<init>(Ljava/lang/String;Ljava/nio/charset/Charset;)V"
func initFileWriterStringCharset(params []interface{}) interface{} {
	return initFileWriterStringCharsetInternal(params, false, "initFileWriterStringCharset")
}

// "java/io/FileWriter.<init>(Ljava/lang/String;Ljava/nio/charset/Charset;Z)V"
func initFileWriterStringCharsetAppend(params []interface{}) interface{} {
	if len(params) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initFileWriterStringCharsetAppend: missing append argument")
	}
	appendVal, ok := ghelpers.GetInt64Val(params[3])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initFileWriterStringCharsetAppend: invalid append argument")
	}
	return initFileWriterStringCharsetInternal(params, appendVal != 0, "initFileWriterStringCharsetAppend")
}
