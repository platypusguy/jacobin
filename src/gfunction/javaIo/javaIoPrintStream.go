/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2023-6 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaIo

import (
	"fmt"
	"io"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/misc"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/stringPool"
	"jacobin/src/types"
	"os"
	"unicode/utf16"
)

/*
 Each object or library that has Go methods contains a reference to ghelpers.MethodSignatures,
 which contain data needed to insert the go method into the MTable of the currently
 executing JVM. ghelpers.MethodSignatures is a map whose key is the fully qualified name and
 type of the method (that is, the method's full signature) and a value consisting of
 a struct of an int (the number of slots to pop off the caller's operand stack when
 creating the new frame and a function. All methods have the same signature, regardless
 of the signature of their Java counterparts. That signature is that it accepts a slice
 of any and returns an any. The accepted slice can be empty and the
 return interface can be nil. This covers all Java functions. (Objects are returned
 as a 64-bit address in this scheme (as they are in the JVM).

 The slice contains one entry for every parameter passed to the method (which could
 mean an empty slice). There is no return value, because the method will place any
 return value on the operand stack of the calling function.
*/

func Load_Io_PrintStream() {

	ghelpers.MethodSignatures["java/io/PrintStream.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.<init>(Ljava/io/OutputStream;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  initPrintStreamOutputStream,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.<init>(Ljava/io/OutputStream;Z)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  initPrintStreamOutputStreamBoolean,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.<init>(Ljava/io/OutputStream;ZLjava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  initPrintStreamOutputStreamBooleanCharsetName,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.<init>(Ljava/io/OutputStream;ZLjava/nio/charset/Charset;)V"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  initPrintStreamOutputStreamBooleanCharset,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.<init>(Ljava/io/File;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  initPrintStreamFile,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.<init>(Ljava/io/File;Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  initPrintStreamFileCharsetName,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.<init>(Ljava/io/File;Ljava/nio/charset/Charset;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  initPrintStreamFileCharset,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.<init>(Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  initPrintStreamString,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.<init>(Ljava/lang/String;Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  initPrintStreamStringCharsetName,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.<init>(Ljava/lang/String;Ljava/nio/charset/Charset;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  initPrintStreamStringCharset,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.append(C)Ljava/io/PrintStream;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  printStreamAppendChar,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.append(Ljava/lang/CharSequence;)Ljava/io/PrintStream;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  printStreamAppendCharSeq,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.append(Ljava/lang/CharSequence;II)Ljava/io/PrintStream;"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  printStreamAppendCharSeqRange,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.charset()Ljava/nio/charset/Charset;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  printStreamCharset,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.checkError()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  printStreamCheckError,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.close()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  printStreamClose,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.flush()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  PrintFlush,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.format(Ljava/lang/String;[Ljava/lang/Object;)Ljava/io/PrintStream;"] =
		ghelpers.GMeth{ // PrintStream.format(String, Object[]) is an old-fashioned printf
			ParamSlots: 2,
			GFunction:  Printf,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.format(Ljava/util/Locale;Ljava/lang/String;[Ljava/lang/Object;)Ljava/io/PrintStream;"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  PrintfLocale,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.print(B)V"] = // print byte
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintBIS,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.print(C)V"] = // print char
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintChar,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.print(D)V"] = // print double
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintDouble,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.print(F)V"] = // print float
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintFloat,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.print(I)V"] = // print int
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintBIS,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.print(J)V"] = // print long
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintLong,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.print(Ljava/lang/Object;)V"] = // print object
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintObject,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.print(Ljava/lang/String;)V"] = // print string
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintString,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.print(S)V"] = // print short
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintBIS,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.print(Z)V"] = // print boolean
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintBoolean,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.print([B)V"] = // print byte array
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintObject,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.print([C)V"] = // print char array
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintObject,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.print([D)V"] = // print double array
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintObject,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.print([F)V"] = // print float array
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintObject,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.print([I)V"] = // print int array
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintObject,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.print([J)V"] = // print long array
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintObject,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.print([S)V"] = // print int array
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintObject,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.print([Z)V"] = // print boolean array
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintObject,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.printf(Ljava/lang/String;[Ljava/lang/Object;)Ljava/io/PrintStream;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  Printf,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.printf(Ljava/util/Locale;Ljava/lang/String;[Ljava/lang/Object;)Ljava/io/PrintStream;"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  PrintfLocale,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.println()V"] = // println void
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  PrintlnV,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.println(B)V"] = // println byte
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintlnBIS,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.println(C)V"] = // println char
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintlnChar,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.println(D)V"] = // println double
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintlnDouble,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.println(F)V"] = // println float
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintlnFloat,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.println(I)V"] = // println int
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintlnBIS,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.println(J)V"] = // println long
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintlnLong,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.println(Ljava/lang/Object;)V"] = // println object
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintlnObject,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.println(Ljava/lang/String;)V"] = // println string
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintlnString,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.println(S)V"] = // println short
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintlnBIS,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.println(Z)V"] = // println boolean
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintlnBoolean,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.println([B)V"] = // println byte array
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintlnObject,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.println([C)V"] = // println char array
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintlnObject,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.println([D)V"] = // println double array
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintlnObject,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.println([F)V"] = // println float array
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintlnObject,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.println([I)V"] = // println int array
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintlnObject,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.println([J)V"] = // println long array
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintlnObject,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.println([S)V"] = // println int array
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintlnObject,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.println([Z)V"] = // println boolean array
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PrintlnObject,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.write(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  printStreamWriteByte,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.write([B)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  printstreamWriteFromByteArray,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.write([BII)V"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  printstreamWriteFromByteArray,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.writeBytes([B)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  printstreamWriteFromByteArray,
		}

}

// "java/io/PrintStream.<init>(Ljava/io/OutputStream;)V"
func initPrintStreamOutputStream(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initPrintStreamOutputStream: missing OutputStream parameter")
	}
	underlying, _ := params[1].(*object.Object)
	if underlying == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initPrintStreamOutputStream: underlying OutputStream is null")
	}
	self, _ := params[0].(*object.Object)
	if self == nil {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initPrintStreamOutputStream: self is not an object")
	}

	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	self.FieldTable["out"] = object.Field{Ftype: "java/io/OutputStream", Fvalue: underlying}

	if fldHandle, ok := underlying.FieldTable[ghelpers.FileHandle]; ok {
		self.FieldTable[ghelpers.FileHandle] = fldHandle
	}
	if fldPath, ok := underlying.FieldTable[ghelpers.FilePath]; ok {
		self.FieldTable[ghelpers.FilePath] = fldPath
	}
	return nil
}

// "java/io/PrintStream.<init>(Ljava/io/OutputStream;Z)V"
func initPrintStreamOutputStreamBoolean(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initPrintStreamOutputStreamBoolean: missing OutputStream parameter")
	}
	underlying, _ := params[1].(*object.Object)
	if underlying == nil {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initPrintStreamOutputStreamBoolean: underlying OutputStream is null")
	}
	self, _ := params[0].(*object.Object)
	if self == nil {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initPrintStreamOutputStreamBoolean: self is not an object")
	}

	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	self.FieldTable["out"] = object.Field{Ftype: "java/io/OutputStream", Fvalue: underlying}

	if len(params) > 2 {
		autoFlushVal, _ := ghelpers.GetInt64Val(params[2])
		self.FieldTable["autoFlush"] = object.Field{Ftype: "Z", Fvalue: autoFlushVal != 0}
	}

	if fldHandle, ok := underlying.FieldTable[ghelpers.FileHandle]; ok {
		self.FieldTable[ghelpers.FileHandle] = fldHandle
	}
	if fldPath, ok := underlying.FieldTable[ghelpers.FilePath]; ok {
		self.FieldTable[ghelpers.FilePath] = fldPath
	}
	return nil
}

// "java/io/PrintStream.<init>(Ljava/io/File;)V"
func initPrintStreamFile(params []any) any {
	return initFileOutputStreamFile(params)
}

// "java/io/PrintStream.<init>(Ljava/lang/String;)V"
func initPrintStreamString(params []any) any {
	return initFileOutputStreamString(params)
}

// "java/io/PrintStream.flush()V"
func PrintFlush(params []any) any {
	writer, ok := GetPrintStreamWriter(params[0])
	if !ok {
		errMsg := fmt.Sprintf("PrintFlush: Expected io.Writer, observed %T", params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	if f, ok := writer.(interface{ Flush() error }); ok {
		_ = f.Flush()
	} else if f, ok := writer.(interface{ Sync() error }); ok {
		_ = f.Sync()
	}
	return nil
}

// java/io/PrintStream.write([B)V
// java/io/PrintStream.write([BII)V
func printstreamWriteFromByteArray(params []any) any {
	writer, ok := GetPrintStreamWriter(params[0])
	if !ok {
		errMsg := fmt.Sprintf("java/io/PrintStream.write: Expected io.Writer, observed %T", params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	byteArrayObj, ok := params[1].(*object.Object)
	if !ok {
		errMsg := fmt.Sprintf("java/io/PrintStream.write: Expected *object.Object, observed %T", params[1])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	jba := object.JavaByteArrayFromStringObject(byteArrayObj)
	if jba == nil {
		// If it's not a string object, it might be a raw byte array object.
		// Let's check the field "value" directly.
		byteArrayObj.ThMutex.RLock()
		fld, ok := byteArrayObj.FieldTable["value"]
		byteArrayObj.ThMutex.RUnlock()
		if ok {
			if val, ok := fld.Fvalue.([]types.JavaByte); ok {
				jba = val
			}
		}
	}

	if len(params) == 4 {
		off := int(params[2].(int64))
		length := int(params[3].(int64))
		if off < 0 || length < 0 || off+length > len(jba) {
			return ghelpers.GetGErrBlk(excNames.ArrayIndexOutOfBoundsException, "PrintStream.write: index out of bounds")
		}
		jba = jba[off : off+length]
	}

	str := object.GoStringFromJavaByteArray(jba)
	_, _ = fmt.Fprint(writer, str)
	return nil
}

// PrintlnV = java/io/Prinstream.println() -- println() prints a newline (V = void)
// "java/io/PrintStream.println()V"
func PrintlnV(params []any) any {
	writer, ok := GetPrintStreamWriter(params[0])
	if !ok {
		errMsg := fmt.Sprintf("PrintlnV: Expected io.Writer, observed %T", params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	_, _ = fmt.Fprintln(writer, "")
	return nil
}

// "java/io/PrintStream.println(C)V"
func PrintlnChar(params []any) any {
	writer, ok := GetPrintStreamWriter(params[0])
	if !ok {
		errMsg := fmt.Sprintf("PrintlnChar: Expected io.Writer, observed %T", params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	bb := byte(params[1].(int64))
	_, _ = fmt.Fprintln(writer, string(bb))
	return nil
}

// "java/io/PrintStream.println(B)V"
// "java/io/PrintStream.println(I)V"
// "java/io/PrintStream.println(S)V"
func PrintlnBIS(params []any) any {
	writer, ok := GetPrintStreamWriter(params[0])
	if !ok {
		errMsg := fmt.Sprintf("PrintlnBIS: Expected io.Writer, observed %T", params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	intToPrint, ok := params[1].(int64) // contains an int
	if !ok {
		intToPrint = int64(params[1].(int8))
	}
	_, _ = fmt.Fprintln(writer, intToPrint)
	return nil
}

// "java/io/PrintStream.println(Z)V"
func PrintlnBoolean(params []any) any {
	writer, ok := GetPrintStreamWriter(params[0])
	if !ok {
		errMsg := fmt.Sprintf("PrintlnBoolean: Expected io.Writer, observed %T", params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	var boolToPrint bool
	boolAsInt64 := params[1].(int64) // contains an int64
	if boolAsInt64 > 0 {
		boolToPrint = true
	} else {
		boolToPrint = false
	}
	_, _ = fmt.Fprintln(writer, boolToPrint)
	return nil
}

// "java/io/PrintStream.println(J)V"
func PrintlnLong(params []any) any {
	writer, ok := GetPrintStreamWriter(params[0])
	if !ok {
		errMsg := fmt.Sprintf("PrintlnLong: Expected io.Writer, observed %T", params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	longToPrint := params[1].(int64) // contains to an int64--the equivalent of a Java long
	_, _ = fmt.Fprintln(writer, longToPrint)
	return nil
}

// PrintlnDouble = java/io/Prinstream.print(double)
func PrintlnDouble(params []any) any {
	writer, ok := GetPrintStreamWriter(params[0])
	if !ok {
		errMsg := fmt.Sprintf("PrintlnDouble: Expected io.Writer, observed %T", params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	xx := params[1].(float64) // contains to a float64--the equivalent of a Java double
	_, _ = fmt.Fprintln(writer, object.JavaFloatingToString(xx, 64))
	return nil
}

// PrintlnFloat = java/io/Prinstream.print(float)
func PrintlnFloat(params []any) any {
	writer, ok := GetPrintStreamWriter(params[0])
	if !ok {
		errMsg := fmt.Sprintf("PrintlnFloat: Expected io.Writer, observed %T", params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	xx := params[1].(float64) // contains to a float64--the equivalent of a Java double
	_, _ = fmt.Fprintln(writer, object.JavaFloatingToString(float64(xx), 32))
	return nil
}

// "java/io/PrintStream.print(C)V"
func PrintChar(params []any) any {
	writer, ok := GetPrintStreamWriter(params[0])
	if !ok {
		errMsg := fmt.Sprintf("PrintChar: Expected io.Writer, observed %T", params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	bb := byte(params[1].(int64))
	_, _ = fmt.Fprint(writer, string(bb))
	return nil
}

// "java/io/PrintStream.print(B)V"
// "java/io/PrintStream.print(I)V"
// "java/io/PrintStream.print(S)V"
func PrintBIS(params []any) any {
	writer, ok := GetPrintStreamWriter(params[0])
	if !ok {
		errMsg := fmt.Sprintf("PrintBIS: Expected io.Writer, observed %T", params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	intToPrint, ok := params[1].(int64) // contains an int
	if !ok {
		intToPrint = int64(params[1].(int8))
	}
	_, _ = fmt.Fprint(writer, intToPrint)
	return nil
}

// PrintBoolean = java/io/Prinstream.print(boolean)
// "java/io/PrintStream.print(Z)V"
func PrintBoolean(params []any) any {
	writer, ok := GetPrintStreamWriter(params[0])
	if !ok {
		errMsg := fmt.Sprintf("PrintBoolean: Expected io.Writer, observed %T", params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	var boolToPrint bool
	boolAsInt64 := params[1].(int64) // contains an int64
	if boolAsInt64 > 0 {
		boolToPrint = true
	} else {
		boolToPrint = false
	}
	_, _ = fmt.Fprint(writer, boolToPrint)
	return nil
}

// PrintLong = java/io/Prinstream.print(long)
// Long in Java are 64-bit ints, so we just duplicated the logic for println(int)
// "java/io/PrintStream.print(J)V"
func PrintLong(params []any) any {
	writer, ok := GetPrintStreamWriter(params[0])
	if !ok {
		errMsg := fmt.Sprintf("PrintLong: Expected io.Writer, observed %T", params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	longToPrint := params[1].(int64) // contains to an int64--the equivalent of a Java long
	_, _ = fmt.Fprint(writer, longToPrint)
	return nil
}

// PrintDouble = java/io/Prinstream.print(double)
func PrintDouble(params []any) any {
	writer, ok := GetPrintStreamWriter(params[0])
	if !ok {
		errMsg := fmt.Sprintf("PrintDouble: Expected io.Writer, observed %T", params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	xx := params[1].(float64) // contains to a float64--the equivalent of a Java double
	_, _ = fmt.Fprint(writer, object.JavaFloatingToString(float64(xx), 64))
	return nil
}

// PrintFloat = java/io/Prinstream.print(float)
func PrintFloat(params []any) any {
	writer, ok := GetPrintStreamWriter(params[0])
	if !ok {
		errMsg := fmt.Sprintf("PrintFloat: Expected io.Writer, observed %T", params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	xx := params[1].(float64) // contains to a float64--the equivalent of a Java double
	_, _ = fmt.Fprint(writer, object.JavaFloatingToString(float64(xx), 32))
	return nil
}

// Printf -- handle the variable args and then call golang's own printf function
// "java/io/PrintStream.printf(Ljava/lang/String;[Ljava/lang/Object;)Ljava/io/PrintStream;"
func Printf(params []any) any {
	writer, ok := GetPrintStreamWriter(params[0])
	if !ok {
		errMsg := fmt.Sprintf("Printf: Expected io.Writer, observed %T", params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	var intfSprintf = new([]any)
	*intfSprintf = append(*intfSprintf, params[1]) // The format string
	*intfSprintf = append(*intfSprintf, params[2]) // The object array
	retval := misc.StringFormatter(*intfSprintf)
	switch retval.(type) {
	case *object.Object:
	default:
		return retval
	}
	objPtr := retval.(*object.Object)
	str := object.GoStringFromStringObject(objPtr)

	_, _ = fmt.Fprint(writer, str)

	return params[0] // Return the PrintStream object
}

// Print string
// "java/io/PrintStream.print(Ljava/lang/String;)V"
func PrintString(params []any) any {
	return _printString(params, false)
}

// "java/io/PrintStream.println(Ljava/lang/String;)V"
func PrintlnString(params []any) any {
	return _printString(params, true)
}

// Print an Object's contents
// "java/io/PrintStream.print(Ljava/lang/Object;)V"
func PrintObject(params []any) any {
	// Check for object.
	obj, ok := params[1].(*object.Object)
	if !ok && params[1] != nil {
		errMsg := fmt.Sprintf("PrintObject: Expected *object.Object, observed %T", params[1])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	// If object is null, emit "null".
	if object.IsNull(obj) {
		writer, ok := GetPrintStreamWriter(params[0])
		if !ok {
			errMsg := fmt.Sprintf("PrintObject: Expected io.Writer, observed %T", params[0])
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
		}
		_, _ = fmt.Fprint(writer, types.NullString)
		return nil
	}

	// Check for linked list object.
	if object.GoStringFromStringPoolIndex(params[1].(*object.Object).KlassName) == types.ClassNameLinkedList {
		return _printLinkedList(params, false)
	}

	// It's some other object.
	return _printObject(params, false)
}

// Println an Object's contents
// "java/io/PrintStream.println(Ljava/lang/Object;)V"
func PrintlnObject(params []any) any {
	// Check for object.
	obj, ok := params[1].(*object.Object)
	if !ok && params[1] != nil {
		errMsg := fmt.Sprintf("PrintlnObject: Expected *object.Object, observed %T", params[1])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	// If object is null, emit "null".
	if object.IsNull(obj) {
		writer, ok := GetPrintStreamWriter(params[0])
		if !ok {
			errMsg := fmt.Sprintf("PrintlnObject: Expected io.Writer, observed %T", params[0])
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
		}
		_, _ = fmt.Fprintln(writer, types.NullString)
		return nil
	}

	// Check for linked list object.
	if object.GoStringFromStringPoolIndex(params[1].(*object.Object).KlassName) == types.ClassNameLinkedList {
		return _printLinkedList(params, true)
	}

	// It's some other object.
	return _printObject(params, true)
}

func resolvePrintStreamCharsetObj(canonical string) *object.Object {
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

func printStreamIsClosed(self *object.Object) bool {
	if self == nil || self.FieldTable == nil {
		return false
	}
	fld, exists := self.FieldTable["$closed"]
	return exists && fld.Fvalue == types.JavaBoolTrue
}

func printStreamSetTrouble(self *object.Object) {
	if self == nil {
		return
	}
	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	self.FieldTable["trouble"] = object.Field{Ftype: types.Bool, Fvalue: types.JavaBoolTrue}
}

func printStreamAutoFlushEnabled(self *object.Object) bool {
	if self == nil || self.FieldTable == nil {
		return false
	}
	fld, exists := self.FieldTable["autoFlush"]
	return exists && (fld.Fvalue == true || fld.Fvalue == types.JavaBoolTrue)
}

func printStreamEncodingName(self *object.Object) string {
	if self != nil && self.FieldTable != nil {
		if fld, exists := self.FieldTable["$charsetName"]; exists {
			if sObj, ok := fld.Fvalue.(*object.Object); ok && sObj != nil && object.IsStringObject(sObj) {
				if canon, ok := ghelpers.CanonicalCharsetName(object.GoStringFromStringObject(sObj)); ok {
					return canon
				}
			}
		}
		if fld, exists := self.FieldTable["charset"]; exists {
			if csObj, ok := fld.Fvalue.(*object.Object); ok && csObj != nil && !object.IsNull(csObj) {
				if name, ok := ghelpers.ExtractCharsetName(csObj); ok {
					if canon, ok := ghelpers.CanonicalCharsetName(name); ok {
						return canon
					}
				}
			}
		}
	}
	enc := globals.GetCharsetName()
	if canon, ok := ghelpers.CanonicalCharsetName(enc); ok {
		return canon
	}
	return "UTF-8"
}

func printStreamWriteText(self *object.Object, writer io.Writer, text string) {
	if printStreamIsClosed(self) {
		printStreamSetTrouble(self)
		return
	}
	var data []byte
	if self != nil && self.FieldTable != nil {
		if _, hasCS := self.FieldTable["$charsetName"]; hasCS {
			enc := printStreamEncodingName(self)
			if encoded, ok := ghelpers.EncodeStringWithCharset(text, enc); ok {
				data = encoded
			}
		}
	}
	if data == nil {
		data = []byte(text)
	}
	if _, err := writer.Write(data); err != nil {
		printStreamSetTrouble(self)
	}
}

// "java/io/PrintStream.<init>(Ljava/io/OutputStream;ZLjava/lang/String;)V"
func initPrintStreamOutputStreamBooleanCharsetName(params []any) any {
	if len(params) < 4 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initPrintStreamOutputStreamBooleanCharsetName: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initPrintStreamOutputStreamBooleanCharsetName: OutputStream is null")
	}
	if params[3] == nil || object.IsNull(params[3]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initPrintStreamOutputStreamBooleanCharsetName: encoding is null")
	}
	encObj, ok := params[3].(*object.Object)
	if !ok || !object.IsStringObject(encObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initPrintStreamOutputStreamBooleanCharsetName: encoding is not a String")
	}
	rawName := object.GoStringFromStringObject(encObj)
	canonical, ok := ghelpers.CanonicalCharsetName(rawName)
	if !ok {
		errMsg := fmt.Sprintf("initPrintStreamOutputStreamBooleanCharsetName: unsupported charset %q", rawName)
		return ghelpers.GetGErrBlk(excNames.UnsupportedEncodingException, errMsg)
	}

	if res := initPrintStreamOutputStreamBoolean(params[:3]); res != nil {
		return res
	}
	self := params[0].(*object.Object)
	self.FieldTable["$charsetName"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(canonical)}
	self.FieldTable["charset"] = object.Field{Ftype: "Ljava/nio/charset/Charset;", Fvalue: resolvePrintStreamCharsetObj(canonical)}
	return nil
}

// "java/io/PrintStream.<init>(Ljava/io/OutputStream;ZLjava/nio/charset/Charset;)V"
func initPrintStreamOutputStreamBooleanCharset(params []any) any {
	if len(params) < 4 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initPrintStreamOutputStreamBooleanCharset: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initPrintStreamOutputStreamBooleanCharset: OutputStream is null")
	}
	csObj, canonical, errBlk := validateFileReaderCharset(params[3], "initPrintStreamOutputStreamBooleanCharset")
	if errBlk != nil {
		return errBlk
	}

	if res := initPrintStreamOutputStreamBoolean(params[:3]); res != nil {
		return res
	}
	self := params[0].(*object.Object)
	self.FieldTable["charset"] = object.Field{Ftype: "Ljava/nio/charset/Charset;", Fvalue: csObj}
	self.FieldTable["$charsetName"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(canonical)}
	return nil
}

// "java/io/PrintStream.<init>(Ljava/io/File;Ljava/lang/String;)V"
func initPrintStreamFileCharsetName(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initPrintStreamFileCharsetName: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initPrintStreamFileCharsetName: File is null")
	}
	if params[2] == nil || object.IsNull(params[2]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initPrintStreamFileCharsetName: charsetName is null")
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initPrintStreamFileCharsetName: receiver is not an object")
	}
	fileObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initPrintStreamFileCharsetName: File is not an object")
	}
	csNameObj, ok := params[2].(*object.Object)
	if !ok || !object.IsStringObject(csNameObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initPrintStreamFileCharsetName: charsetName is not a String")
	}
	rawName := object.GoStringFromStringObject(csNameObj)
	canonical, ok := ghelpers.CanonicalCharsetName(rawName)
	if !ok {
		errMsg := fmt.Sprintf("initPrintStreamFileCharsetName: unsupported charset %q", rawName)
		return ghelpers.GetGErrBlk(excNames.UnsupportedEncodingException, errMsg)
	}

	fld, pathStr, errBlk := extractFilePathFromFileObj(fileObj, "initPrintStreamFileCharsetName")
	if errBlk != nil {
		return errBlk
	}
	osFile, err := os.Create(pathStr)
	if err != nil {
		errMsg := fmt.Sprintf("initPrintStreamFileCharsetName: os.Create(%s) failed, reason: %s", pathStr, err.Error())
		return ghelpers.GetGErrBlk(excNames.FileNotFoundException, errMsg)
	}

	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	self.FieldTable[ghelpers.FilePath] = fld
	self.FieldTable[ghelpers.FileHandle] = object.Field{Ftype: ghelpers.FileHandle, Fvalue: osFile}
	self.FieldTable["$charsetName"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(canonical)}
	self.FieldTable["charset"] = object.Field{Ftype: "Ljava/nio/charset/Charset;", Fvalue: resolvePrintStreamCharsetObj(canonical)}
	return nil
}

// "java/io/PrintStream.<init>(Ljava/io/File;Ljava/nio/charset/Charset;)V"
func initPrintStreamFileCharset(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initPrintStreamFileCharset: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initPrintStreamFileCharset: File is null")
	}
	csObj, canonical, errBlk := validateFileReaderCharset(params[2], "initPrintStreamFileCharset")
	if errBlk != nil {
		return errBlk
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initPrintStreamFileCharset: receiver is not an object")
	}
	fileObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initPrintStreamFileCharset: File is not an object")
	}

	fld, pathStr, errBlk := extractFilePathFromFileObj(fileObj, "initPrintStreamFileCharset")
	if errBlk != nil {
		return errBlk
	}
	osFile, err := os.Create(pathStr)
	if err != nil {
		errMsg := fmt.Sprintf("initPrintStreamFileCharset: os.Create(%s) failed, reason: %s", pathStr, err.Error())
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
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

// "java/io/PrintStream.<init>(Ljava/lang/String;Ljava/lang/String;)V"
func initPrintStreamStringCharsetName(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initPrintStreamStringCharsetName: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initPrintStreamStringCharsetName: fileName is null")
	}
	if params[2] == nil || object.IsNull(params[2]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initPrintStreamStringCharsetName: charsetName is null")
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initPrintStreamStringCharsetName: receiver is not an object")
	}
	pathObj, ok := params[1].(*object.Object)
	if !ok || !object.IsStringObject(pathObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initPrintStreamStringCharsetName: fileName is not a String")
	}
	csNameObj, ok := params[2].(*object.Object)
	if !ok || !object.IsStringObject(csNameObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initPrintStreamStringCharsetName: charsetName is not a String")
	}
	rawName := object.GoStringFromStringObject(csNameObj)
	canonical, ok := ghelpers.CanonicalCharsetName(rawName)
	if !ok {
		errMsg := fmt.Sprintf("initPrintStreamStringCharsetName: unsupported charset %q", rawName)
		return ghelpers.GetGErrBlk(excNames.UnsupportedEncodingException, errMsg)
	}

	pathStr := object.GoStringFromStringObject(pathObj)
	osFile, err := os.Create(pathStr)
	if err != nil {
		errMsg := fmt.Sprintf("initPrintStreamStringCharsetName: os.Create(%s) failed, reason: %s", pathStr, err.Error())
		return ghelpers.GetGErrBlk(excNames.FileNotFoundException, errMsg)
	}

	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	self.FieldTable[ghelpers.FilePath] = object.Field{Ftype: types.JavaByteArray, Fvalue: object.JavaByteArrayFromGoString(pathStr)}
	self.FieldTable[ghelpers.FileHandle] = object.Field{Ftype: ghelpers.FileHandle, Fvalue: osFile}
	self.FieldTable["$charsetName"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(canonical)}
	self.FieldTable["charset"] = object.Field{Ftype: "Ljava/nio/charset/Charset;", Fvalue: resolvePrintStreamCharsetObj(canonical)}
	return nil
}

// "java/io/PrintStream.<init>(Ljava/lang/String;Ljava/nio/charset/Charset;)V"
func initPrintStreamStringCharset(params []any) any {
	if len(params) < 3 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initPrintStreamStringCharset: null receiver")
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "initPrintStreamStringCharset: fileName is null")
	}
	csObj, canonical, errBlk := validateFileReaderCharset(params[2], "initPrintStreamStringCharset")
	if errBlk != nil {
		return errBlk
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initPrintStreamStringCharset: receiver is not an object")
	}
	pathObj, ok := params[1].(*object.Object)
	if !ok || !object.IsStringObject(pathObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "initPrintStreamStringCharset: fileName is not a String")
	}

	pathStr := object.GoStringFromStringObject(pathObj)
	osFile, err := os.Create(pathStr)
	if err != nil {
		errMsg := fmt.Sprintf("initPrintStreamStringCharset: os.Create(%s) failed, reason: %s", pathStr, err.Error())
		return ghelpers.GetGErrBlk(excNames.IOException, errMsg)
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

func charSequenceToGoString(arg any) (string, *ghelpers.GErrBlk) {
	if arg == nil || object.IsNull(arg) {
		return types.NullString, nil
	}
	obj, ok := arg.(*object.Object)
	if !ok {
		return "", ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("charSequenceToGoString: expected *object.Object, observed %T", arg))
	}
	if object.IsStringObject(obj) {
		return object.GoStringFromStringObject(obj), nil
	}
	if obj.KlassName != 0 && obj.KlassName != types.InvalidStringIndex {
		if clsPtr := stringPool.GetStringPointer(obj.KlassName); clsPtr != nil {
			if gm, exists := ghelpers.MethodSignatures[*clsPtr+".toString()Ljava/lang/String;"]; exists && gm.GFunction != nil {
				res := gm.GFunction([]any{obj})
				if geb, isErr := res.(*ghelpers.GErrBlk); isErr {
					return "", geb
				}
				if sObj, ok := res.(*object.Object); ok && sObj != nil && !object.IsNull(sObj) && object.IsStringObject(sObj) {
					return object.GoStringFromStringObject(sObj), nil
				}
			}
		}
	}
	if obj.FieldTable != nil {
		// Handle StringBuilder / StringBuffer value field directly if not registered.
		if fld, exists := obj.FieldTable["value"]; exists && fld.Fvalue != nil {
			switch v := fld.Fvalue.(type) {
			case []byte:
				return string(v), nil
			case []types.JavaByte:
				return object.GoStringFromJavaByteArray(v), nil
			}
		}
		// Handle CharBuffer directly if not registered.
		if hbFld, hasHB := obj.FieldTable["hb"]; hasHB {
			pos, okPos := ghelpers.GetInt64Val(obj.FieldTable["position"].Fvalue)
			lim, okLim := ghelpers.GetInt64Val(obj.FieldTable["limit"].Fvalue)
			off, _ := ghelpers.GetInt64Val(obj.FieldTable["offset"].Fvalue)
			if okPos && okLim && lim >= pos {
				var backing []int64
				switch v := hbFld.Fvalue.(type) {
				case *object.Object:
					backing, _ = v.FieldTable["value"].Fvalue.([]int64)
				case []int64:
					backing = v
				}
				if backing != nil && off+lim <= int64(len(backing)) {
					u16 := make([]uint16, lim-pos)
					for i := int64(0); i < lim-pos; i++ {
						u16[i] = uint16(backing[off+pos+i])
					}
					return string(utf16.Decode(u16)), nil
				}
			}
		}
	}
	return object.StringifyAnythingGo(obj), nil
}

// "java/io/PrintStream.append(C)Ljava/io/PrintStream;"
func printStreamAppendChar(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "printStreamAppendChar: missing character argument")
	}
	self, _ := params[0].(*object.Object)
	writer, ok := GetPrintStreamWriter(params[0])
	if !ok {
		if printStreamIsClosed(self) {
			printStreamSetTrouble(self)
			return params[0]
		}
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("printStreamAppendChar: Expected io.Writer, observed %T", params[0]))
	}
	chVal, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("printStreamAppendChar: expected char, observed %T", params[1]))
	}
	printStreamWriteText(self, writer, string(rune(uint16(chVal))))
	return params[0]
}

// "java/io/PrintStream.append(Ljava/lang/CharSequence;)Ljava/io/PrintStream;"
func printStreamAppendCharSeq(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "printStreamAppendCharSeq: missing CharSequence argument")
	}
	self, _ := params[0].(*object.Object)
	writer, ok := GetPrintStreamWriter(params[0])
	if !ok {
		if printStreamIsClosed(self) {
			printStreamSetTrouble(self)
			return params[0]
		}
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("printStreamAppendCharSeq: Expected io.Writer, observed %T", params[0]))
	}
	str, errBlk := charSequenceToGoString(params[1])
	if errBlk != nil {
		return errBlk
	}
	printStreamWriteText(self, writer, str)
	return params[0]
}

// "java/io/PrintStream.append(Ljava/lang/CharSequence;II)Ljava/io/PrintStream;"
func printStreamAppendCharSeqRange(params []any) any {
	if len(params) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "printStreamAppendCharSeqRange: missing arguments")
	}
	self, _ := params[0].(*object.Object)
	writer, ok := GetPrintStreamWriter(params[0])
	if !ok {
		if printStreamIsClosed(self) {
			printStreamSetTrouble(self)
			return params[0]
		}
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("printStreamAppendCharSeqRange: Expected io.Writer, observed %T", params[0]))
	}
	str, errBlk := charSequenceToGoString(params[1])
	if errBlk != nil {
		return errBlk
	}
	start, okStart := ghelpers.GetInt64Val(params[2])
	end, okEnd := ghelpers.GetInt64Val(params[3])
	if !okStart || !okEnd {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "printStreamAppendCharSeqRange: invalid start/end indices")
	}
	u16 := utf16.Encode([]rune(str))
	if start < 0 || end < 0 || start > end || end > int64(len(u16)) {
		errMsg := fmt.Sprintf("printStreamAppendCharSeqRange: start=%d, end=%d, length=%d", start, end, len(u16))
		return ghelpers.GetGErrBlk(excNames.IndexOutOfBoundsException, errMsg)
	}
	sub := string(utf16.Decode(u16[start:end]))
	printStreamWriteText(self, writer, sub)
	return params[0]
}

// "java/io/PrintStream.charset()Ljava/nio/charset/Charset;"
func printStreamCharset(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "printStreamCharset: null receiver")
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "printStreamCharset: receiver is not an object")
	}
	if self.FieldTable != nil {
		if fld, exists := self.FieldTable["charset"]; exists && fld.Fvalue != nil && !object.IsNull(fld.Fvalue) {
			if csObj, ok := fld.Fvalue.(*object.Object); ok {
				return csObj
			}
		}
	}
	return resolvePrintStreamCharsetObj(printStreamEncodingName(self))
}

// "java/io/PrintStream.checkError()Z"
func printStreamCheckError(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "printStreamCheckError: null receiver")
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "printStreamCheckError: receiver is not an object")
	}
	if !printStreamIsClosed(self) {
		if writer, ok := GetPrintStreamWriter(self); ok {
			if f, ok := writer.(interface{ Flush() error }); ok {
				if err := f.Flush(); err != nil {
					printStreamSetTrouble(self)
				}
			}
		}
	}
	if self.FieldTable != nil {
		if fld, exists := self.FieldTable["trouble"]; exists && (fld.Fvalue == types.JavaBoolTrue || fld.Fvalue == true) {
			return types.JavaBoolTrue
		}
	}
	return types.JavaBoolFalse
}

// "java/io/PrintStream.close()V"
func printStreamClose(params []any) any {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "printStreamClose: null receiver")
	}
	self, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "printStreamClose: receiver is not an object")
	}
	if printStreamIsClosed(self) {
		return nil
	}
	if self.FieldTable == nil {
		self.FieldTable = make(map[string]object.Field)
	}
	self.FieldTable["$closed"] = object.Field{Ftype: types.Bool, Fvalue: types.JavaBoolTrue}

	// Flush before closing if supported.
	if writer, ok := GetPrintStreamWriter(self); ok {
		if f, ok := writer.(interface{ Flush() error }); ok {
			if err := f.Flush(); err != nil {
				printStreamSetTrouble(self)
			}
		}
	}

	// Close wrapped Java OutputStream if present and registered.
	if outFld, exists := self.FieldTable["out"]; exists && outFld.Fvalue != nil && !object.IsNull(outFld.Fvalue) {
		if outObj, ok := outFld.Fvalue.(*object.Object); ok {
			if outObj.KlassName != 0 && outObj.KlassName != types.InvalidStringIndex {
				if clsPtr := stringPool.GetStringPointer(outObj.KlassName); clsPtr != nil {
					if gm, hasClose := ghelpers.MethodSignatures[*clsPtr+".close()V"]; hasClose && gm.GFunction != nil {
						if res := gm.GFunction([]any{outObj}); res != nil {
							if _, isErr := res.(*ghelpers.GErrBlk); isErr {
								printStreamSetTrouble(self)
							}
						}
						return nil
					}
				}
			}
		}
	}

	// Otherwise close underlying Go closer (avoiding process stdout/stderr).
	if writer, ok := GetPrintStreamWriter(self); ok {
		if f, isFile := writer.(*os.File); isFile {
			if f != os.Stdout && f != os.Stderr {
				if err := f.Close(); err != nil {
					printStreamSetTrouble(self)
				}
			}
		} else if closer, isCloser := writer.(io.Closer); isCloser {
			if err := closer.Close(); err != nil {
				printStreamSetTrouble(self)
			}
		}
	}
	return nil
}

// "java/io/PrintStream.format(Ljava/util/Locale;Ljava/lang/String;[Ljava/lang/Object;)Ljava/io/PrintStream;"
// "java/io/PrintStream.printf(Ljava/util/Locale;Ljava/lang/String;[Ljava/lang/Object;)Ljava/io/PrintStream;"
func PrintfLocale(params []any) any {
	if len(params) < 4 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "PrintfLocale: insufficient parameters")
	}
	self, _ := params[0].(*object.Object)
	writer, ok := GetPrintStreamWriter(params[0])
	if !ok {
		if printStreamIsClosed(self) {
			printStreamSetTrouble(self)
			return params[0]
		}
		errMsg := fmt.Sprintf("PrintfLocale: Expected io.Writer, observed %T", params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	// Null locale is valid (means no localization / Locale.ROOT).
	if params[1] != nil && !object.IsNull(params[1]) {
		if _, errBlk := ghelpers.LocFromObject(params[1]); errBlk != nil {
			return errBlk
		}
	}

	if params[2] == nil || object.IsNull(params[2]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "PrintfLocale: format string is null")
	}
	fmtObj, ok := params[2].(*object.Object)
	if !ok || !object.IsStringObject(fmtObj) {
		errMsg := fmt.Sprintf("PrintfLocale: expected String format, observed %T", params[2])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	var argsArg any
	if params[3] == nil || object.IsNull(params[3]) {
		argsArg = object.MakeArrayFromRawArray([]*object.Object{})
	} else {
		if _, ok := params[3].(*object.Object); !ok {
			errMsg := fmt.Sprintf("PrintfLocale: expected Object[] args, observed %T", params[3])
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
		}
		argsArg = params[3]
	}

	retval := misc.StringFormatter([]any{fmtObj, argsArg})
	objPtr, ok := retval.(*object.Object)
	if !ok {
		return retval
	}
	str := object.GoStringFromStringObject(objPtr)
	printStreamWriteText(self, writer, str)
	return params[0]
}

// "java/io/PrintStream.write(I)V"
func printStreamWriteByte(params []any) any {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "printStreamWriteByte: missing byte argument")
	}
	self, _ := params[0].(*object.Object)
	if printStreamIsClosed(self) {
		printStreamSetTrouble(self)
		return nil
	}
	writer, ok := GetPrintStreamWriter(params[0])
	if !ok {
		errMsg := fmt.Sprintf("printStreamWriteByte: Expected io.Writer, observed %T", params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	bVal, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		errMsg := fmt.Sprintf("printStreamWriteByte: expected int, observed %T", params[1])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	b := byte(bVal & 0xFF)
	if _, err := writer.Write([]byte{b}); err != nil {
		printStreamSetTrouble(self)
		return nil
	}
	if b == '\n' && printStreamAutoFlushEnabled(self) {
		if f, ok := writer.(interface{ Flush() error }); ok {
			if err := f.Flush(); err != nil {
				printStreamSetTrouble(self)
			}
		}
		// Do not call (*os.File).Sync(): Go *os.File writes are unbuffered,
		// and Sync() calls FlushFileBuffers on Windows, which blocks on pipes.
	}
	return nil
}
