/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2023-6 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaIo

import (
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/misc"
	"jacobin/src/object"
	"jacobin/src/types"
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
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.<init>(Ljava/io/OutputStream;ZLjava/nio/charset/Charset;)V"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.<init>(Ljava/io/File;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  initPrintStreamFile,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.<init>(Ljava/io/File;Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.<init>(Ljava/io/File;Ljava/nio/charset/Charset;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.<init>(Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  initPrintStreamString,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.<init>(Ljava/lang/String;Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.<init>(Ljava/lang/String;Ljava/nio/charset/Charset;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.append(C)Ljava/io/PrintStream;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.append(Ljava/lang/CharSequence;)Ljava/io/PrintStream;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.append(Ljava/lang/CharSequence;II)Ljava/io/PrintStream;"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.charset()Ljava/nio/charset/Charset;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.checkError()Z"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/io/PrintStream.close()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.TrapFunction,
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
			GFunction:  ghelpers.TrapFunction,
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
			GFunction:  ghelpers.TrapFunction,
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
			GFunction:  ghelpers.TrapFunction,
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
