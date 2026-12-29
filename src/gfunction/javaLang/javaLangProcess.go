/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2023 by  the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaLang

import (
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"os"
	"runtime"
	"syscall"
	"time"
)

func Load_Lang_Process() {

	ghelpers.MethodSignatures["java/lang/Process.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/lang/Process.destroy()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  processDestroy,
		}

	ghelpers.MethodSignatures["java/lang/Process.destroyForcibly()Ljava/lang/Process;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  processDestroyForcibly,
		}

	ghelpers.MethodSignatures["java/lang/Process.exitValue()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  processExitValue,
		}

	ghelpers.MethodSignatures["java/lang/Process.getErrorStream()Ljava/io/InputStream;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  processGetErrorStream,
		}

	ghelpers.MethodSignatures["java/lang/Process.getInputStream()Ljava/io/InputStream;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  processGetInputStream,
		}

	ghelpers.MethodSignatures["java/lang/Process.getOutputStream()Ljava/io/OutputStream;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  processGetOutputStream,
		}

	ghelpers.MethodSignatures["java/lang/Process.isAlive()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  processIsAlive,
		}

	ghelpers.MethodSignatures["java/lang/Process.waitFor()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  processWaitFor,
		}

	ghelpers.MethodSignatures["java/lang/Process.waitFor(JLjava/util/concurrent/TimeUnit;)Z"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  processWaitForTimeout,
		}

	ghelpers.MethodSignatures["java/lang/Process.pid()J"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  processPid,
		}

	ghelpers.MethodSignatures["java/lang/Process.info()Ljava/lang/ProcessHandle$Info;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  processInfo,
		}

	ghelpers.MethodSignatures["java/lang/Process.toHandle()Ljava/lang/ProcessHandle;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  processToHandle,
		}

	ghelpers.MethodSignatures["java/lang/Process.onExit()Ljava/util/concurrent/CompletableFuture;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  processOnExit,
		}

	ghelpers.MethodSignatures["java/lang/Process.inputReader()Ljava/io/BufferedReader;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  processInputReader,
		}

	ghelpers.MethodSignatures["java/lang/Process.inputReader(Ljava/nio/charset/Charset;)Ljava/io/BufferedReader;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  processInputReaderCharset,
		}

	ghelpers.MethodSignatures["java/lang/Process.outputWriter()Ljava/io/BufferedWriter;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  processOutputWriter,
		}

	ghelpers.MethodSignatures["java/lang/Process.outputWriter(Ljava/nio/charset/Charset;)Ljava/io/BufferedWriter;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  processOutputWriterCharset,
		}

	ghelpers.MethodSignatures["java/lang/Process.errorReader()Ljava/io/BufferedReader;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  processErrorReader,
		}

	ghelpers.MethodSignatures["java/lang/Process.errorReader(Ljava/nio/charset/Charset;)Ljava/io/BufferedReader;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  processErrorReaderCharset,
		}
}

func getPidFromProcessObject(obj *object.Object) (int, *ghelpers.GErrBlk) {
	val, ok := obj.FieldTable["pid"]
	if !ok {
		return 0, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Process object missing 'pid' field")
	}
	pid, ok := val.Fvalue.(int64)
	if !ok {
		return 0, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Process object 'pid' field is not an int64")
	}
	return int(pid), nil
}

func processDestroy(params []interface{}) interface{} {
	obj := params[0].(*object.Object)
	pid, gerr := getPidFromProcessObject(obj)
	if gerr != nil {
		return gerr
	}
	proc, err := os.FindProcess(pid)
	if err != nil {
		return nil
	}
	_ = proc.Kill()
	return nil
}

func processDestroyForcibly(params []interface{}) interface{} {
	_ = processDestroy(params)
	return params[0]
}

func processExitValue(params []interface{}) interface{} {
	obj := params[0].(*object.Object)
	pid, gerr := getPidFromProcessObject(obj)
	if gerr != nil {
		return gerr
	}
	proc, err := os.FindProcess(pid)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IllegalThreadStateException, "Process not found")
	}
	// Note: non-blocking check is platform dependent.
	// For now we just attempt to Wait.
	state, err := proc.Wait()
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IllegalThreadStateException, "Process has not exited or is not a child")
	}
	return int64(state.ExitCode())
}

func processIsAlive(params []interface{}) interface{} {
	obj := params[0].(*object.Object)
	pid, gerr := getPidFromProcessObject(obj)
	if gerr != nil {
		return gerr
	}
	if isProcessAlive(pid) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

func processWaitFor(params []interface{}) interface{} {
	obj := params[0].(*object.Object)
	pid, gerr := getPidFromProcessObject(obj)
	if gerr != nil {
		return gerr
	}
	proc, err := os.FindProcess(pid)
	if err != nil {
		return int64(-1)
	}
	state, err := proc.Wait()
	if err != nil {
		return int64(-1)
	}
	return int64(state.ExitCode())
}

func processWaitForTimeout(params []interface{}) interface{} {
	// Placeholder implementation for timeout
	return processWaitFor(params[:1])
}

func processPid(params []interface{}) interface{} {
	obj := params[0].(*object.Object)
	pid, gerr := getPidFromProcessObject(obj)
	if gerr != nil {
		return gerr
	}
	return int64(pid)
}

func processInfo(params []interface{}) interface{} {
	return processHandleImplInfo(params)
}

func processToHandle(params []interface{}) interface{} {
	obj := params[0].(*object.Object)
	pid, gerr := getPidFromProcessObject(obj)
	if gerr != nil {
		return gerr
	}
	return object.MakeOneFieldObject(classNameProcessHandle, pidFieldName, types.Int, int64(pid))
}

func isProcessAlive(pid int) bool {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return false
	}

	if runtime.GOOS == "windows" {
		// On Windows, FindProcess fails if the process does not exist.
		// If it succeeded, the process exists.
		return true
	}

	// On Unix, FindProcess always succeeds, so we use Signal(0) to check if the process exists.
	err = proc.Signal(syscall.Signal(0))
	return err == nil
}

// "java/lang/Process.getInputStream()Ljava/io/InputStream;"
func processGetInputStream(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "processGetInputStream: self is null")
	}

	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "processGetInputStream: self is not an object")
	}

	self.ThMutex.Lock()
	defer self.ThMutex.Unlock()

	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}

	if inFld, exists := self.FieldTable["inputStream"]; exists && inFld.Fvalue != nil && !object.IsNull(inFld.Fvalue) {
		return inFld.Fvalue
	}

	var handleVal any
	if stdoutFld, exists := self.FieldTable["stdout"]; exists && stdoutFld.Fvalue != nil && !object.IsNull(stdoutFld.Fvalue) {
		handleVal = stdoutFld.Fvalue
	} else if handleFld, exists := self.FieldTable[ghelpers.FileHandle]; exists && handleFld.Fvalue != nil && !object.IsNull(handleFld.Fvalue) {
		handleVal = handleFld.Fvalue
	}

	inClassName := "java/io/FileInputStream"
	inObj := object.MakeEmptyObjectWithClassName(&inClassName)
	if inObj.FieldTable == nil {
		inObj.FieldTable = make(map[string]object.Field)
	}

	if handleVal != nil {
		inObj.FieldTable[ghelpers.FileHandle] = object.Field{
			Ftype:  ghelpers.FileHandle,
			Fvalue: handleVal,
		}
		inObj.FieldTable[ghelpers.FilePath] = object.Field{
			Ftype:  types.JavaByteArray,
			Fvalue: object.JavaByteArrayFromGoString("ProcessStdout"),
		}
	}

	self.FieldTable["inputStream"] = object.Field{
		Ftype:  "java/io/InputStream",
		Fvalue: inObj,
	}

	return inObj
}

// "java/lang/Process.getErrorStream()Ljava/io/InputStream;"
func processGetErrorStream(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "processGetErrorStream: self is null")
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "processGetErrorStream: self is not an object")
	}

	self.ThMutex.Lock()
	defer self.ThMutex.Unlock()

	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	if errFld, exists := self.FieldTable["errorStream"]; exists && errFld.Fvalue != nil && !object.IsNull(errFld.Fvalue) {
		return errFld.Fvalue
	}

	var handleVal any
	if stderrFld, exists := self.FieldTable["stderr"]; exists && stderrFld.Fvalue != nil && !object.IsNull(stderrFld.Fvalue) {
		handleVal = stderrFld.Fvalue
	}

	inClassName := "java/io/FileInputStream"
	inObj := object.MakeEmptyObjectWithClassName(&inClassName)
	if inObj.FieldTable == nil {
		inObj.FieldTable = make(map[string]object.Field)
	}
	if handleVal != nil {
		inObj.FieldTable[ghelpers.FileHandle] = object.Field{
			Ftype:  ghelpers.FileHandle,
			Fvalue: handleVal,
		}
		inObj.FieldTable[ghelpers.FilePath] = object.Field{
			Ftype:  types.JavaByteArray,
			Fvalue: object.JavaByteArrayFromGoString("ProcessStderr"),
		}
	}

	self.FieldTable["errorStream"] = object.Field{
		Ftype:  "java/io/InputStream",
		Fvalue: inObj,
	}
	return inObj
}

// "java/lang/Process.getOutputStream()Ljava/io/OutputStream;"
func processGetOutputStream(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "processGetOutputStream: self is null")
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "processGetOutputStream: self is not an object")
	}

	self.ThMutex.Lock()
	defer self.ThMutex.Unlock()

	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	if outFld, exists := self.FieldTable["outputStream"]; exists && outFld.Fvalue != nil && !object.IsNull(outFld.Fvalue) {
		return outFld.Fvalue
	}

	var handleVal any
	if stdinFld, exists := self.FieldTable["stdin"]; exists && stdinFld.Fvalue != nil && !object.IsNull(stdinFld.Fvalue) {
		handleVal = stdinFld.Fvalue
	}

	outClassName := "java/io/FileOutputStream"
	outObj := object.MakeEmptyObjectWithClassName(&outClassName)
	if outObj.FieldTable == nil {
		outObj.FieldTable = make(map[string]object.Field)
	}
	if handleVal != nil {
		outObj.FieldTable[ghelpers.FileHandle] = object.Field{
			Ftype:  ghelpers.FileHandle,
			Fvalue: handleVal,
		}
		outObj.FieldTable[ghelpers.FilePath] = object.Field{
			Ftype:  types.JavaByteArray,
			Fvalue: object.JavaByteArrayFromGoString("ProcessStdin"),
		}
	}

	self.FieldTable["outputStream"] = object.Field{
		Ftype:  "java/io/OutputStream",
		Fvalue: outObj,
	}
	return outObj
}

func completeProcessFuture(cfObj, procObj *object.Object) {
	if gm, exists := ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.complete(Ljava/lang/Object;)Z"]; exists && gm.GFunction != nil {
		_ = gm.GFunction([]any{cfObj, procObj})
		return
	}
	cfObj.ThMutex.Lock()
	if cfObj.FieldTable == nil {
		cfObj.FieldTable = make(map[string]object.Field)
	}
	cfObj.FieldTable["result"] = object.Field{Ftype: types.Ref, Fvalue: procObj}
	cfObj.ThMutex.Unlock()
}

// "java/lang/Process.onExit()Ljava/util/concurrent/CompletableFuture;"
func processOnExit(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "processOnExit: self is null")
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "processOnExit: self is not an object")
	}
	pid, gerr := getPidFromProcessObject(self)
	if gerr != nil {
		return gerr
	}

	self.ThMutex.Lock()
	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	if fld, exists := self.FieldTable["$onExitFuture"]; exists && fld.Fvalue != nil && !object.IsNull(fld.Fvalue) {
		existing := fld.Fvalue
		self.ThMutex.Unlock()
		return existing
	}

	cfCls := "java/util/concurrent/CompletableFuture"
	cfObj := object.MakeEmptyObjectWithClassName(&cfCls)
	if gm, exists := ghelpers.MethodSignatures["java/util/concurrent/CompletableFuture.<init>()V"]; exists && gm.GFunction != nil {
		_ = gm.GFunction([]any{cfObj})
	}
	self.FieldTable["$onExitFuture"] = object.Field{Ftype: types.Ref, Fvalue: cfObj}
	self.ThMutex.Unlock()

	if !isProcessAlive(pid) {
		completeProcessFuture(cfObj, self)
		return cfObj
	}

	go func() {
		if proc, err := os.FindProcess(pid); err == nil {
			if _, waitErr := proc.Wait(); waitErr == nil {
				completeProcessFuture(cfObj, self)
				return
			}
		}
		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			if !isProcessAlive(pid) {
				completeProcessFuture(cfObj, self)
				return
			}
		}
	}()

	return cfObj
}

func resolveProcessCharset(params []any, hasCharset bool, funcName string) (*object.Object, string, *ghelpers.GErrBlk) {
	if !hasCharset {
		enc := globals.GetCharsetName()
		if canon, ok := ghelpers.CanonicalCharsetName(enc); ok {
			return nil, canon, nil
		}
		return nil, "UTF-8", nil
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return nil, "", ghelpers.GetGErrBlk(excNames.NullPointerException, funcName+": charset is null")
	}
	csObj, ok := params[1].(*object.Object)
	if !ok {
		return nil, "", ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("%s: expected Charset object, observed %T", funcName, params[1]))
	}
	name, ok := ghelpers.ExtractCharsetName(csObj)
	if !ok {
		name = "UTF-8"
	}
	canon, ok := ghelpers.CanonicalCharsetName(name)
	if !ok {
		return nil, "", ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("%s: unsupported charset %q", funcName, name))
	}
	return csObj, canon, nil
}

func getOrCreateProcessBufferedReader(params []any, hasCharset bool, cacheKey, charsetKey, funcName string, streamGetter func([]any) any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, funcName+": self is null")
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, funcName+": self is not an object")
	}

	csObj, canonical, errBlk := resolveProcessCharset(params, hasCharset, funcName)
	if errBlk != nil {
		return errBlk
	}

	self.ThMutex.Lock()
	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	if existingFld, exists := self.FieldTable[cacheKey]; exists && existingFld.Fvalue != nil && !object.IsNull(existingFld.Fvalue) {
		if prevCSFld, hasPrevCS := self.FieldTable[charsetKey]; hasPrevCS {
			if prevCS, ok := prevCSFld.Fvalue.(string); ok && prevCS != canonical {
				self.ThMutex.Unlock()
				errMsg := fmt.Sprintf("%s: reader already created with charset %s (requested %s)", funcName, prevCS, canonical)
				return ghelpers.GetGErrBlk(excNames.IllegalStateException, errMsg)
			}
		}
		existing := existingFld.Fvalue
		self.ThMutex.Unlock()
		return existing
	}
	self.ThMutex.Unlock()

	streamRes := streamGetter([]any{self})
	if geb, isErr := streamRes.(*ghelpers.GErrBlk); isErr {
		return geb
	}
	streamObj, ok := streamRes.(*object.Object)
	if !ok || streamObj == nil {
		return ghelpers.GetGErrBlk(excNames.IOException, funcName+": failed to obtain underlying stream")
	}

	brCls := "java/io/BufferedReader"
	brObj := object.MakeEmptyObjectWithClassName(&brCls)
	if brObj.FieldTable == nil {
		brObj.FieldTable = make(map[string]object.Field)
	}
	if streamObj.FieldTable != nil {
		if fldHandle, exists := streamObj.FieldTable[ghelpers.FileHandle]; exists {
			brObj.FieldTable[ghelpers.FileHandle] = fldHandle
		}
		if fldPath, exists := streamObj.FieldTable[ghelpers.FilePath]; exists {
			brObj.FieldTable[ghelpers.FilePath] = fldPath
		}
	}
	if csObj != nil {
		brObj.FieldTable["charset"] = object.Field{Ftype: "Ljava/nio/charset/Charset;", Fvalue: csObj}
	}
	brObj.FieldTable["$charsetName"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(canonical)}

	self.ThMutex.Lock()
	if existingFld, exists := self.FieldTable[cacheKey]; exists && existingFld.Fvalue != nil && !object.IsNull(existingFld.Fvalue) {
		existing := existingFld.Fvalue
		self.ThMutex.Unlock()
		return existing
	}
	self.FieldTable[cacheKey] = object.Field{Ftype: "Ljava/io/BufferedReader;", Fvalue: brObj}
	self.FieldTable[charsetKey] = object.Field{Ftype: types.Ref, Fvalue: canonical}
	self.ThMutex.Unlock()
	return brObj
}

// "java/lang/Process.inputReader()Ljava/io/BufferedReader;"
func processInputReader(params []any) any {
	return getOrCreateProcessBufferedReader(params, false, "$inputReader", "$inputReaderCharset", "Process.inputReader", processGetInputStream)
}

// "java/lang/Process.inputReader(Ljava/nio/charset/Charset;)Ljava/io/BufferedReader;"
func processInputReaderCharset(params []any) any {
	return getOrCreateProcessBufferedReader(params, true, "$inputReader", "$inputReaderCharset", "Process.inputReader", processGetInputStream)
}

// "java/lang/Process.errorReader()Ljava/io/BufferedReader;"
func processErrorReader(params []any) any {
	return getOrCreateProcessBufferedReader(params, false, "$errorReader", "$errorReaderCharset", "Process.errorReader", processGetErrorStream)
}

// "java/lang/Process.errorReader(Ljava/nio/charset/Charset;)Ljava/io/BufferedReader;"
func processErrorReaderCharset(params []any) any {
	return getOrCreateProcessBufferedReader(params, true, "$errorReader", "$errorReaderCharset", "Process.errorReader", processGetErrorStream)
}

func getOrCreateProcessBufferedWriter(params []any, hasCharset bool) any {
	const funcName = "Process.outputWriter"
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, funcName+": self is null")
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, funcName+": self is not an object")
	}

	csObj, canonical, errBlk := resolveProcessCharset(params, hasCharset, funcName)
	if errBlk != nil {
		return errBlk
	}

	self.ThMutex.Lock()
	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	if existingFld, exists := self.FieldTable["$outputWriter"]; exists && existingFld.Fvalue != nil && !object.IsNull(existingFld.Fvalue) {
		if prevCSFld, hasPrevCS := self.FieldTable["$outputWriterCharset"]; hasPrevCS {
			if prevCS, ok := prevCSFld.Fvalue.(string); ok && prevCS != canonical {
				self.ThMutex.Unlock()
				errMsg := fmt.Sprintf("%s: writer already created with charset %s (requested %s)", funcName, prevCS, canonical)
				return ghelpers.GetGErrBlk(excNames.IllegalStateException, errMsg)
			}
		}
		existing := existingFld.Fvalue
		self.ThMutex.Unlock()
		return existing
	}
	self.ThMutex.Unlock()

	streamRes := processGetOutputStream([]any{self})
	if geb, isErr := streamRes.(*ghelpers.GErrBlk); isErr {
		return geb
	}
	streamObj, ok := streamRes.(*object.Object)
	if !ok || streamObj == nil {
		return ghelpers.GetGErrBlk(excNames.IOException, funcName+": failed to obtain underlying output stream")
	}

	bwCls := "java/io/BufferedWriter"
	bwObj := object.MakeEmptyObjectWithClassName(&bwCls)
	if bwObj.FieldTable == nil {
		bwObj.FieldTable = make(map[string]object.Field)
	}
	if streamObj.FieldTable != nil {
		if fldHandle, exists := streamObj.FieldTable[ghelpers.FileHandle]; exists {
			bwObj.FieldTable[ghelpers.FileHandle] = fldHandle
		}
		if fldPath, exists := streamObj.FieldTable[ghelpers.FilePath]; exists {
			bwObj.FieldTable[ghelpers.FilePath] = fldPath
		}
	}
	if csObj != nil {
		bwObj.FieldTable["charset"] = object.Field{Ftype: "Ljava/nio/charset/Charset;", Fvalue: csObj}
	}
	bwObj.FieldTable["$charsetName"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(canonical)}

	self.ThMutex.Lock()
	self.FieldTable["$outputWriter"] = object.Field{Ftype: "Ljava/io/BufferedWriter;", Fvalue: bwObj}
	self.FieldTable["$outputWriterCharset"] = object.Field{Ftype: types.Ref, Fvalue: canonical}
	self.ThMutex.Unlock()
	return bwObj
}

// "java/lang/Process.outputWriter()Ljava/io/BufferedWriter;"
func processOutputWriter(params []any) any {
	return getOrCreateProcessBufferedWriter(params, false)
}

// "java/lang/Process.outputWriter(Ljava/nio/charset/Charset;)Ljava/io/BufferedWriter;"
func processOutputWriterCharset(params []any) any {
	return getOrCreateProcessBufferedWriter(params, true)
}
