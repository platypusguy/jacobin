/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2023 by  the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaIo

import (
	"fmt"
	"io"
	"jacobin/src/classloader"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/misc"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/statics"
	"jacobin/src/types"
	"os"
	"sync"
	"syscall"

	"golang.org/x/term"
)

// Implementation of some of the functions in Java/lang/Class.

func Load_Io_Console() {

	// Class initialisation for Console.
	ghelpers.MethodSignatures["java/io/Console.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  consoleClinit,
		}

	// Returns the Charset object used for the Console.
	ghelpers.MethodSignatures["java/io/Console.charset()Ljava/nio/charset/Charset;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  consoleCharset,
		}
	ghelpers.MethodSignatures["java/io/Console.print(Ljava/lang/Object;)Ljava/io/Console;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  consolePrint,
		}
	ghelpers.MethodSignatures["java/io/Console.println(Ljava/lang/Object;)Ljava/io/Console;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  consolePrintln,
		}
	ghelpers.MethodSignatures["java/io/Console.readln(Ljava/lang/String;)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  consoleReadln,
		}

	// Flush java/lang/System.in/out/err.
	ghelpers.MethodSignatures["java/io/Console.flush()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  consoleFlush,
		}

	// Console format.
	ghelpers.MethodSignatures["java/io/Console.format(Ljava/lang/String;[Ljava/lang/Object;)Ljava/io/Console;"] =
		ghelpers.GMeth{
			ParamSlots: 2, // the format string, the parameters (if any)
			GFunction:  consolePrintf,
		}
	ghelpers.MethodSignatures["java/io/Console.format(Ljava/util/Locale;Ljava/lang/String;[Ljava/lang/Object;)Ljava/io/Console;"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  consolePrintfLocale,
		}

	// Console Printf.
	ghelpers.MethodSignatures["java/io/Console.printf(Ljava/lang/String;[Ljava/lang/Object;)Ljava/io/Console;"] =
		ghelpers.GMeth{
			ParamSlots: 2, // the format string, the parameters (if any)
			GFunction:  consolePrintf,
		}
	ghelpers.MethodSignatures["java/io/Console.printf(Ljava/util/Locale;Ljava/lang/String;[Ljava/lang/Object;)Ljava/io/Console;"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  consolePrintfLocale,
		}

	// Retrieves the unique Reader object associated with this console.
	ghelpers.MethodSignatures["java/io/Console.reader()Ljava/io/Reader;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  consoleReader,
		}

	// Reads a single line of text from the console.
	ghelpers.MethodSignatures["java/io/Console.readLine()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  consoleReadLine,
		}

	// Provides a formatted prompt, then reads a single line of text from the console.
	ghelpers.MethodSignatures["java/io/Console.readLine(Ljava/lang/String;[Ljava/lang/Object;)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  consolePrintfReadLine,
		}
	ghelpers.MethodSignatures["java/io/Console.readLine(Ljava/util/Locale;Ljava/lang/String;[Ljava/lang/Object;)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  consolePrintfReadLineLocale,
		}

	// Reads a password or passphrase from the console with echoing disabled.
	ghelpers.MethodSignatures["java/io/Console.readPassword()[C"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  consoleReadPassword,
		}

	// Provides a formatted prompt, then reads a password or passphrase from the console.
	ghelpers.MethodSignatures["java/io/Console.readPassword(Ljava/lang/String;[Ljava/lang/Object;)[C"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  consolePrintfReadPassword,
		}
	ghelpers.MethodSignatures["java/io/Console.readPassword(Ljava/util/Locale;Ljava/lang/String;[Ljava/lang/Object;)[C"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  consolePrintfReadPasswordLocale,
		}

	// Retrieves the unique PrintWriter object associated with this console.
	ghelpers.MethodSignatures["java/io/Console.writer()Ljava/io/PrintWriter;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  consoleWriter,
		}

	// Returns true if the Console instance is a terminal.
	ghelpers.MethodSignatures["java/io/Console.isTerminal()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  consoleIsTerminal,
		}

}

// "java/io/Console.<clinit>()V" - Initialise class Console.
func consoleClinit([]interface{}) interface{} {
	klass := classloader.MethAreaFetch("java/io/Console")
	if klass == nil || klass.Data == nil {
		errMsg := "consoleClinit: Could not find java/io/Console in the MethodArea"
		return ghelpers.GetGErrBlk(excNames.ClassNotLoadedException, errMsg)
	}
	klass.Data.ClInit = types.ClInitRun // just mark that String.<clinit>() has been run
	return nil
}

// Flush java/lang/System.in/out/err.
// "java/io/Console.flush()V"
func consoleFlush([]interface{}) interface{} {
	stdinout := statics.GetStaticValue("java/lang/System", "in").(*os.File)
	_ = stdinout.Sync()
	stdinout = statics.GetStaticValue("java/lang/System", "out").(*os.File)
	_ = stdinout.Sync()
	// Note: java/lang/System.err is not associated with the system console.
	return nil
}

// Printf -- handle the variable args and then call golang's own printf function
// "java/io/Console.format(Ljava/lang/String;[Ljava/lang/Object;)Ljava/io/Console;"
func consolePrintf(params []interface{}) interface{} {
	var intfSprintf = new([]interface{})
	*intfSprintf = append(*intfSprintf, params[1])
	*intfSprintf = append(*intfSprintf, params[2])
	retval := misc.StringFormatter(*intfSprintf)
	switch retval.(type) {
	case *object.Object:
	default:
		return retval
	}
	objPtr := retval.(*object.Object)
	str := object.GoStringFromStringObject(objPtr)
	stdout := statics.GetStaticValue("java/lang/System", "out").(*os.File)
	_, _ = fmt.Fprint(stdout, str)
	return stdout // Return the *os.File

}

// Reads a single line of text from the console.
// "java/io/Console.readLine()Ljava/lang/String;"
func consoleReadLine([]interface{}) interface{} {
	var bytes []byte
	var bb = []byte{0x00}
	var nbytes int
	var err error
	stdin := statics.GetStaticValue("java/lang/System", "in").(*os.File)
	for {
		nbytes, err = stdin.Read(bb)
		if nbytes == 0 {
			break
		}
		if err != nil {
			errMsg := fmt.Sprintf("consoleReadLine: stdin.Read error: %s", err.Error())
			return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
		}
		if bb[0] == '\n' {
			break
		}
		bytes = append(bytes, bb[0])
	}
	str := string(bytes)
	return object.StringObjectFromGoString(str)
}

// Provides a formatted prompt, then reads a single line of text from the console.
// "java/io/Console.readLine(Ljava/lang/String;[Ljava/lang/Object;)Ljava/lang/String;"
func consolePrintfReadLine(params []interface{}) interface{} {
	_ = consolePrintf(params)
	objPtr := consoleReadLine(params)
	return objPtr
}

// Read a password from console.
// "java/io/Console.readPassword()[C"
func consoleReadPassword([]interface{}) interface{} {
	password, err := term.ReadPassword(int(syscall.Stdin))
	if err != nil {
		errMsg := fmt.Sprintf("consoleReadPassword: stdin.ReadPassword failed, reason: %s", err.Error())
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}
	stdout := statics.GetStaticValue("java/lang/System", "out").(*os.File)
	_, _ = fmt.Fprint(stdout, "\n")

	// Convert password to int64 array, insert into an object, and return to caller
	var iArray []int64
	for _, bb := range password {
		iArray = append(iArray, int64(bb))
	}
	return object.MakePrimitiveObject("[C", types.IntArray, iArray)
}

// Provides a formatted prompt, then reads a password or passphrase from the console.
// "java/io/Console.readPassword(Ljava/lang/String;[Ljava/lang/Object;)[C"
func consolePrintfReadPassword(params []interface{}) interface{} {
	_ = consolePrintf(params)
	return consoleReadPassword(params)
}

var (
	consoleCacheMu     sync.Mutex
	cachedReaderHandle any
	cachedReaderObj    *object.Object
	cachedWriterHandle any
	cachedWriterObj    *object.Object
)

// getConsoleOutputWriter resolves System.out to an io.Writer and optional *os.File.
func getConsoleOutputWriter() (io.Writer, *os.File) {
	val := statics.GetStaticValue("java/lang/System", "out")
	if f, ok := val.(*os.File); ok && f != nil {
		return f, f
	}
	if w, ok := ghelpers.ResolveStreamWriter(val, 0, true); ok {
		if f, ok := w.(*os.File); ok {
			return w, f
		}
		return w, nil
	}
	return os.Stdout, os.Stdout
}

// getConsoleInputFile resolves System.in to an optional *os.File and io.Reader.
func getConsoleInputFile() (*os.File, io.Reader) {
	val := statics.GetStaticValue("java/lang/System", "in")
	if f, ok := val.(*os.File); ok && f != nil {
		return f, f
	}
	if obj, ok := val.(*object.Object); ok && !object.IsNull(obj) && obj.FieldTable != nil {
		for _, fieldName := range []string{"value", ghelpers.FileHandle} {
			if fld, exists := obj.FieldTable[fieldName]; exists && fld.Fvalue != nil {
				if f, ok := fld.Fvalue.(*os.File); ok && f != nil {
					return f, f
				}
				if r, ok := fld.Fvalue.(io.Reader); ok && r != nil {
					return nil, r
				}
			}
		}
	}
	if r, ok := val.(io.Reader); ok && r != nil {
		return nil, r
	}
	return os.Stdin, os.Stdin
}

// flushConsoleWriter flushes buffered writers. Do not call (*os.File).Sync():
// Go *os.File writes are already unbuffered, and Sync() calls FlushFileBuffers
// on Windows, which blocks indefinitely on pipes until the reader drains them.
func flushConsoleWriter(w io.Writer) {
	if flusher, ok := w.(interface{ Flush() error }); ok {
		_ = flusher.Flush()
	}
}

func readLineFromConsole() interface{} {
	_, reader := getConsoleInputFile()
	var buf []byte
	bb := make([]byte, 1)
	readAny := false
	for {
		n, err := reader.Read(bb)
		if n > 0 {
			readAny = true
			if bb[0] == '\n' {
				break
			}
			buf = append(buf, bb[0])
		}
		if err == io.EOF {
			if !readAny {
				return object.Null
			}
			break
		}
		if err != nil {
			errMsg := fmt.Sprintf("readLineFromConsole: stdin.Read error: %s", err.Error())
			return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
		}
		if n == 0 {
			if !readAny {
				return object.Null
			}
			break
		}
	}
	if len(buf) > 0 && buf[len(buf)-1] == '\r' {
		buf = buf[:len(buf)-1]
	}
	return object.StringObjectFromGoString(string(buf))
}

// Returns the Charset object used for the Console.
// "java/io/Console.charset()Ljava/nio/charset/Charset;"
func consoleCharset([]interface{}) interface{} {
	name := globals.GetCharsetName()
	if name == "" {
		name = "UTF-8"
	}
	canonical, ok := ghelpers.CanonicalCharsetName(name)
	if !ok {
		canonical = "UTF-8"
	}
	if gm, exists := ghelpers.MethodSignatures["java/nio/charset/Charset.forName(Ljava/lang/String;)Ljava/nio/charset/Charset;"]; exists && gm.GFunction != nil {
		res := gm.GFunction([]any{object.StringObjectFromGoString(canonical)})
		if csObj, ok := res.(*object.Object); ok && csObj != nil && !object.IsNull(csObj) {
			return csObj
		}
	}
	cls := "java/nio/charset/Charset"
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable["name"] = object.Field{
		Ftype:  types.StringClassRef,
		Fvalue: object.StringObjectFromGoString(canonical),
	}
	return obj
}

func consolePrintObject(params []interface{}, newLine bool) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "consolePrintObject: missing argument")
	}

	var str string
	if params[1] == nil || object.IsNull(params[1]) {
		str = types.NullString
	} else if obj, ok := params[1].(*object.Object); ok {
		str = object.StringifyAnythingGo(obj)
	} else {
		errMsg := fmt.Sprintf("consolePrintObject: expected *object.Object, observed %T", params[1])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	writer, _ := getConsoleOutputWriter()
	var err error
	if newLine {
		_, err = fmt.Fprintln(writer, str)
	} else {
		_, err = fmt.Fprint(writer, str)
	}
	if err != nil {
		errMsg := fmt.Sprintf("consolePrintObject: write failed: %s", err.Error())
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}
	flushConsoleWriter(writer)

	if params[0] == nil {
		return object.Null
	}
	return params[0]
}

// Prints an object to the console output stream and flushes it.
// "java/io/Console.print(Ljava/lang/Object;)Ljava/io/Console;"
func consolePrint(params []interface{}) interface{} {
	return consolePrintObject(params, false)
}

// Prints an object followed by a line separator to the console output stream and flushes it.
// "java/io/Console.println(Ljava/lang/Object;)Ljava/io/Console;"
func consolePrintln(params []interface{}) interface{} {
	return consolePrintObject(params, true)
}

// Writes a prompt string and reads a single line of text from the console.
// "java/io/Console.readln(Ljava/lang/String;)Ljava/lang/String;"
func consoleReadln(params []interface{}) interface{} {
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "consoleReadln: prompt is null")
	}
	promptObj, ok := params[1].(*object.Object)
	if !ok || !object.IsStringObject(promptObj) {
		errMsg := fmt.Sprintf("consoleReadln: expected String prompt, observed %T", params[1])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	prompt := object.GoStringFromStringObject(promptObj)
	writer, _ := getConsoleOutputWriter()
	if _, err := fmt.Fprint(writer, prompt); err != nil {
		errMsg := fmt.Sprintf("consoleReadln: prompt write failed: %s", err.Error())
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}
	flushConsoleWriter(writer)
	return readLineFromConsole()
}

// formatAndWriteWithLocale validates (locale, format, args), formats the string, writes to stdout, and flushes.
// params layout: [this, locale, fmtString, argsArray].
func formatAndWriteWithLocale(params []interface{}) interface{} {
	if len(params) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "consolePrintfLocale: insufficient parameters")
	}

	// Null locale is allowed by Java (means no localization / Locale.ROOT).
	if params[1] != nil && !object.IsNull(params[1]) {
		if _, errBlk := ghelpers.LocFromObject(params[1]); errBlk != nil {
			return errBlk
		}
	}

	if params[2] == nil || object.IsNull(params[2]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "consolePrintfLocale: format string is null")
	}
	fmtObj, ok := params[2].(*object.Object)
	if !ok || !object.IsStringObject(fmtObj) {
		errMsg := fmt.Sprintf("consolePrintfLocale: expected String format, observed %T", params[2])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	var argsArg interface{}
	if params[3] == nil || object.IsNull(params[3]) {
		argsArg = object.MakeArrayFromRawArray([]*object.Object{})
	} else {
		if _, ok := params[3].(*object.Object); !ok {
			errMsg := fmt.Sprintf("consolePrintfLocale: expected Object[] args, observed %T", params[3])
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
		}
		argsArg = params[3]
	}

	retval := misc.StringFormatter([]interface{}{fmtObj, argsArg})
	objPtr, ok := retval.(*object.Object)
	if !ok {
		return retval
	}
	str := object.GoStringFromStringObject(objPtr)
	writer, _ := getConsoleOutputWriter()
	if _, err := fmt.Fprint(writer, str); err != nil {
		errMsg := fmt.Sprintf("consolePrintfLocale: write failed: %s", err.Error())
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
	}
	flushConsoleWriter(writer)
	return nil
}

// Formats and writes a string using the specified locale.
// "java/io/Console.format(Ljava/util/Locale;Ljava/lang/String;[Ljava/lang/Object;)Ljava/io/Console;"
// "java/io/Console.printf(Ljava/util/Locale;Ljava/lang/String;[Ljava/lang/Object;)Ljava/io/Console;"
func consolePrintfLocale(params []interface{}) interface{} {
	if err := formatAndWriteWithLocale(params); err != nil {
		return err
	}
	if params[0] == nil {
		return object.Null
	}
	return params[0]
}

// Provides a formatted prompt using the specified locale, then reads a single line of text.
// "java/io/Console.readLine(Ljava/util/Locale;Ljava/lang/String;[Ljava/lang/Object;)Ljava/lang/String;"
func consolePrintfReadLineLocale(params []interface{}) interface{} {
	if err := formatAndWriteWithLocale(params); err != nil {
		return err
	}
	return readLineFromConsole()
}

// Provides a formatted prompt using the specified locale, then reads a password from the console.
// "java/io/Console.readPassword(Ljava/util/Locale;Ljava/lang/String;[Ljava/lang/Object;)[C"
func consolePrintfReadPasswordLocale(params []interface{}) interface{} {
	if err := formatAndWriteWithLocale(params); err != nil {
		return err
	}
	return consoleReadPassword(params)
}

func makeConsoleReaderObject(handle any) *object.Object {
	cls := "java/io/InputStreamReader"
	readerObj := object.MakeEmptyObjectWithClassName(&cls)
	readerObj.FieldTable[ghelpers.FilePath] = object.Field{Ftype: types.JavaByteArray, Fvalue: object.JavaByteArrayFromGoString("stdin")}
	readerObj.FieldTable[ghelpers.FileHandle] = object.Field{Ftype: types.FileHandle, Fvalue: handle}
	readerObj.FieldTable["lock"] = object.Field{Ftype: types.Ref, Fvalue: readerObj}
	return readerObj
}

// Retrieves the unique Reader object associated with this console.
// "java/io/Console.reader()Ljava/io/Reader;"
func consoleReader(params []interface{}) interface{} {
	inFile, inReader := getConsoleInputFile()
	var handle any = inReader
	if inFile != nil {
		handle = inFile
	}

	if len(params) > 0 {
		if self, ok := params[0].(*object.Object); ok && self != nil && !object.IsNull(self) {
			self.ThMutex.Lock()
			defer self.ThMutex.Unlock()
			if self.FieldTable == nil {
				self.FieldTable = make(map[string]object.Field)
			}
			if fld, exists := self.FieldTable["$consoleReader"]; exists {
				if existing, ok := fld.Fvalue.(*object.Object); ok && existing != nil && !object.IsNull(existing) {
					if hFld, hasH := existing.FieldTable[ghelpers.FileHandle]; hasH && hFld.Fvalue == handle {
						return existing
					}
				}
			}
			readerObj := makeConsoleReaderObject(handle)
			self.FieldTable["$consoleReader"] = object.Field{Ftype: types.Ref, Fvalue: readerObj}
			return readerObj
		}
	}

	consoleCacheMu.Lock()
	defer consoleCacheMu.Unlock()
	if cachedReaderObj != nil && cachedReaderHandle == handle {
		return cachedReaderObj
	}
	cachedReaderHandle = handle
	cachedReaderObj = makeConsoleReaderObject(handle)
	return cachedReaderObj
}

func makeConsoleWriterObject(handle any) *object.Object {
	oswCls := "java/io/OutputStreamWriter"
	oswObj := object.MakeEmptyObjectWithClassName(&oswCls)
	oswObj.FieldTable[ghelpers.FilePath] = object.Field{Ftype: types.JavaByteArray, Fvalue: object.JavaByteArrayFromGoString("stdout")}
	oswObj.FieldTable[ghelpers.FileHandle] = object.Field{Ftype: types.FileHandle, Fvalue: handle}
	oswObj.FieldTable["lock"] = object.Field{Ftype: types.Ref, Fvalue: oswObj}

	pwCls := "java/io/PrintWriter"
	pwObj := object.MakeEmptyObjectWithClassName(&pwCls)
	pwObj.FieldTable["out"] = object.Field{Ftype: types.Ref, Fvalue: oswObj}
	pwObj.FieldTable["lock"] = object.Field{Ftype: types.Ref, Fvalue: oswObj}
	pwObj.FieldTable["autoFlush"] = object.Field{Ftype: types.Bool, Fvalue: types.JavaBoolFalse}
	pwObj.FieldTable["trouble"] = object.Field{Ftype: types.Bool, Fvalue: types.JavaBoolFalse}
	pwObj.FieldTable["formatter"] = object.Field{Ftype: types.Ref, Fvalue: object.Null}
	pwObj.FieldTable["psOut"] = object.Field{Ftype: types.Ref, Fvalue: object.Null}
	pwObj.FieldTable[ghelpers.FilePath] = object.Field{Ftype: types.JavaByteArray, Fvalue: object.JavaByteArrayFromGoString("stdout")}
	pwObj.FieldTable[ghelpers.FileHandle] = object.Field{Ftype: types.FileHandle, Fvalue: handle}
	return pwObj
}

// Retrieves the unique PrintWriter object associated with this console.
// "java/io/Console.writer()Ljava/io/PrintWriter;"
func consoleWriter(params []interface{}) interface{} {
	outWriter, outFile := getConsoleOutputWriter()
	var handle any = outWriter
	if outFile != nil {
		handle = outFile
	}

	if len(params) > 0 {
		if self, ok := params[0].(*object.Object); ok && self != nil && !object.IsNull(self) {
			self.ThMutex.Lock()
			defer self.ThMutex.Unlock()
			if self.FieldTable == nil {
				self.FieldTable = make(map[string]object.Field)
			}
			if fld, exists := self.FieldTable["$consoleWriter"]; exists {
				if existing, ok := fld.Fvalue.(*object.Object); ok && existing != nil && !object.IsNull(existing) {
					if hFld, hasH := existing.FieldTable[ghelpers.FileHandle]; hasH && hFld.Fvalue == handle {
						return existing
					}
				}
			}
			writerObj := makeConsoleWriterObject(handle)
			self.FieldTable["$consoleWriter"] = object.Field{Ftype: types.Ref, Fvalue: writerObj}
			return writerObj
		}
	}

	consoleCacheMu.Lock()
	defer consoleCacheMu.Unlock()
	if cachedWriterObj != nil && cachedWriterHandle == handle {
		return cachedWriterObj
	}
	cachedWriterHandle = handle
	cachedWriterObj = makeConsoleWriterObject(handle)
	return cachedWriterObj
}

// Returns true if the Console instance is a terminal.
// "java/io/Console.isTerminal()Z"
func consoleIsTerminal([]interface{}) interface{} {
	inFile, _ := getConsoleInputFile()
	_, outFile := getConsoleOutputWriter()
	if inFile != nil && outFile != nil &&
		term.IsTerminal(int(inFile.Fd())) && term.IsTerminal(int(outFile.Fd())) {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}
