/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2023-6 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaLang

import (
	"bytes"
	"container/list"
	"errors"
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/shutdown"
	"jacobin/src/statics"
	"jacobin/src/stringPool"
	"jacobin/src/trace"
	"jacobin/src/types"
	"strings"
)

func Load_Lang_Throwable() {

	ghelpers.MethodSignatures["java/lang/Throwable.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  throwableClinit,
		}

	ghelpers.MethodSignatures["java/lang/Throwable.<init>()V"] =
		ghelpers.GMeth{
			ParamSlots:   0,
			GFunction:    ThrowableInitNull,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/lang/Throwable.<init>(Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    ThrowableInitString,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/lang/Throwable.<init>(Ljava/lang/String;Ljava/lang/Throwable;)V"] =
		ghelpers.GMeth{
			ParamSlots:   2,
			GFunction:    ThrowableInitString,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/lang/Throwable.<init>(Ljava/lang/Throwable;)V"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    ThrowableInitThrowable,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/lang/Throwable.addSuppressed(Ljava/lang/Throwable;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/lang/Throwable.fillInStackTrace()Ljava/lang/Throwable;"] =
		ghelpers.GMeth{
			ParamSlots:   0,
			GFunction:    FillInStackTrace,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/lang/Throwable.getCause()Ljava/lang/Throwable;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/lang/Throwable.getLocalizedMessage()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/lang/Throwable.getMessage()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  throwableGetMessage,
		}

	ghelpers.MethodSignatures["java/lang/Throwable.getOurStackTrace:()[Ljava/lang/StackTraceElement;"] =
		ghelpers.GMeth{
			ParamSlots:   0,
			GFunction:    getOurStackTrace,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/lang/Throwable.getStackTrace()[Ljava/lang/StackTraceElement;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/lang/Throwable.getSuppressed()[Ljava/lang/Throwable;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/lang/Throwable.initCause(Ljava/lang/Throwable;)Ljava/lang/Throwable;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/lang/Throwable.printStackTrace()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  printStackTrace,
		}

	ghelpers.MethodSignatures["java/lang/Throwable.printStackTrace(Ljava/io/PrintStream;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  printStackTraceToPrintStream,
		}

	ghelpers.MethodSignatures["java/lang/Throwable.printStackTrace(Ljava/io/PrintWriter;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  printStackTraceToPrintWriter,
		}

	ghelpers.MethodSignatures["java/lang/Throwable.setStackTrace([Ljava/lang/StackTraceElement;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/lang/Throwable.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  throwableToString,
		}
}

// This method duplicates the following bytecode, with these exceptions:
//  1. we don't check for assertion status, which is determined already at start-up
//  2. for the nonce, Throwable.SUPPRESSED_SENTINEL is set to nil. It's unlikely we'll
//     ever need it, but if we do, we'll implement it then.
//
// So, essentially, we're just initializing several static fields (as expected in SystemClinit())
//
// 0:  ldc           #8                  // class java/lang/Throwable
// 2:  invokevirtual #302                // Method java/lang/Class.desiredAssertionStatus:()Z
// 5:  ifne          12
// 8:  iconst_1
// 9:  goto          13
// 12: iconst_0
// 13: putstatic     #153                // Field $assertionsDisabled:Z
// 16: iconst_0
// 17: anewarray     #173                // class java/lang/StackTraceElement
// 20: putstatic     #13                 // Field UNASSIGNED_STACK:[Ljava/lang/StackTraceElement;
// 23: invokestatic  #305                // Method java/util/Collections.emptyList:()Ljava/util/List;
// 26: putstatic     #20                 // Field SUPPRESSED_SENTINEL:Ljava/util/List;
// 29: iconst_0
// 30: anewarray     #8                  // class java/lang/Throwable
// 33: putstatic     #293                // Field EMPTY_THROWABLE_ARRAY:[Ljava/lang/Throwable;
// java of previous: private static final Throwable[] EMPTY_THROWABLE_ARRAY = new Throwable[0];
// 36: return
func throwableClinit([]interface{}) interface{} {
	emptyStackTraceElementArray := object.Make1DimRefArray("java/lang/StackTraceElement", 0)
	_ = statics.AddStatic("Throwable.UNASSIGNED_STACK", statics.Static{
		Type:  "[Ljava/lang/StackTraceElement;",
		Value: emptyStackTraceElementArray,
	})

	// for the time being, SUPPRESSED SENTINEL is set to nil.
	// We might later need to set it to an empty List.
	_ = statics.AddStatic("Throwable.SUPPRESSED_SENTINEL", statics.Static{
		Type: "Ljava/util/List;", Value: nil})

	emptyThrowableArray := object.Make1DimRefArray("java/lang/Throwable", 0)
	_ = statics.AddStatic("Throwable.EMPTY_THROWABLE_ARRAY", statics.Static{
		Type:  "[Ljava/lang/Throwable;",
		Value: emptyThrowableArray,
	})
	return nil
}

// java/lang/Throwable.<init>()V
func ThrowableInitNull(params []interface{}) interface{} {
	// params when NeedsContext=true: [frameStack, this]
	// when not provided (tests), allow [this]
	var frameStack *list.List
	var thisObj *object.Object
	if len(params) == 2 {
		frameStack = params[0].(*list.List)
		thisObj = params[1].(*object.Object)
	} else if len(params) == 1 {
		thisObj = params[0].(*object.Object)
	} else {
		errMsg := fmt.Sprintf("ThrowableInitNull: expected 1 or 2 params, got %d", len(params))
		trace.Error(errMsg)
		shutdown.Exit(shutdown.JVM_EXCEPTION)
		return errors.New(errMsg)
	}

	// detailMessage = null
	thisObj.FieldTable["detailMessage"] = object.Field{Ftype: types.StringClassName, Fvalue: object.Null}
	// cause = null (not strictly required elsewhere yet)
	thisObj.FieldTable["cause"] = object.Field{Ftype: types.ClassNameThrowable, Fvalue: object.Null}
	// suppressedExceptions left unset for now; can be initialized lazily if needed

	// Populate stack trace similar to fillInStackTrace()
	if frameStack != nil {
		_ = FillInStackTrace([]interface{}{frameStack, thisObj})
	}
	return nil
}

// java/lang/Throwable.<init>(Ljava/lang/String;)V
func ThrowableInitString(params []interface{}) interface{} {
	// params when NeedsContext=true: [frameStack, this, message]
	// allow [this, message] as a fallback
	var frameStack *list.List
	var thisObj *object.Object
	var msgObj *object.Object
	switch len(params) {
	case 3:
		frameStack = params[0].(*list.List)
		thisObj = params[1].(*object.Object)
		msgObj = params[2].(*object.Object)
	case 2:
		thisObj = params[0].(*object.Object)
		msgObj = params[1].(*object.Object)
	default:
		errMsg := fmt.Sprintf("ThrowableInitString: expected 2 or 3 params, got %d", len(params))
		trace.Error(errMsg)
		shutdown.Exit(shutdown.JVM_EXCEPTION)
		return errors.New(errMsg)
	}
	thisObj.FieldTable["detailMessage"] = object.Field{Ftype: types.StringClassName, Fvalue: msgObj}

	// cause = null by default
	thisObj.FieldTable["cause"] = object.Field{Ftype: types.ClassNameThrowable, Fvalue: object.Null}

	// Populate stack trace
	if frameStack != nil {
		_ = FillInStackTrace([]interface{}{frameStack, thisObj})
	}
	return nil
}

// java/lang/Throwable.<init>(Ljava/lang/Throwable;)V
func ThrowableInitThrowable(params []interface{}) interface{} {
	// params when NeedsContext=true: [frameStack, this, throwable]
	// allow [this, throwable] as a fallback
	var frameStack *list.List
	var thisObj *object.Object
	var causeObj *object.Object
	switch len(params) {
	case 3:
		frameStack = params[0].(*list.List)
		thisObj = params[1].(*object.Object)
		causeObj = params[2].(*object.Object)
	case 2:
		thisObj = params[0].(*object.Object)
		causeObj = params[1].(*object.Object)
	default:
		errMsg := fmt.Sprintf("ThrowableInitThrowable: expected 2 or 3 params, got %d", len(params))
		trace.Error(errMsg)
		shutdown.Exit(shutdown.JVM_EXCEPTION)
		return errors.New(errMsg)
	}
	thisObj.FieldTable["detailMessage"] = object.Field{Ftype: types.StringClassName, Fvalue: object.Null}

	// cause = null by default
	thisObj.FieldTable["cause"] = object.Field{Ftype: types.ClassNameThrowable, Fvalue: causeObj}

	// Populate stack trace
	if frameStack != nil {
		_ = FillInStackTrace([]interface{}{frameStack, thisObj})
	}
	return nil
}

// printStackTrace prints the stack trace to System.err
func printStackTrace(params []interface{}) interface{} {
	if len(params) != 1 {
		errMsg := fmt.Sprintf("printStackTrace: expected 1 parameter, got: %d", len(params))
		trace.Error(errMsg)
		shutdown.Exit(shutdown.JVM_EXCEPTION)
		return errors.New(errMsg)
	}

	throwable := params[0].(*object.Object)
	return printStackTraceToWriter(throwable, statics.GetStaticValue("java/lang/System", "err"))
}

// printStackTraceToPrintStream prints the stack trace to the specified PrintStream
func printStackTraceToPrintStream(params []interface{}) interface{} {
	if len(params) != 2 {
		errMsg := fmt.Sprintf("printStackTraceToPrintStream: expected 2 parameters, got: %d", len(params))
		trace.Error(errMsg)
		shutdown.Exit(shutdown.JVM_EXCEPTION)
		return errors.New(errMsg)
	}

	throwable := params[0].(*object.Object)
	printStream := params[1]
	return printStackTraceToWriter(throwable, printStream)
}

// printStackTraceToPrintWriter prints the stack trace to the specified PrintWriter
func printStackTraceToPrintWriter(params []interface{}) interface{} {
	if len(params) != 2 {
		errMsg := fmt.Sprintf("printStackTraceToPrintWriter: expected 2 parameters, got: %d", len(params))
		trace.Error(errMsg)
		shutdown.Exit(shutdown.JVM_EXCEPTION)
		return errors.New(errMsg)
	}

	throwable := params[0].(*object.Object)
	printWriter := params[1]
	return printStackTraceToWriter(throwable, printWriter)
}

// printStackTraceToWriter is the common implementation for printing stack traces
func printStackTraceToWriter(throwable *object.Object, destination interface{}) interface{} {
	if destination == nil || object.IsNull(destination) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "printStackTrace: null destination")
	}
	var output bytes.Buffer
	writer := &output
	// Get the stack trace from the throwable's stackTrace field
	var stackTraceObj *object.Object
	if stackTraceField, ok := throwable.FieldTable["stackTrace"]; ok {
		if stackTraceField.Fvalue != object.Null {
			stackTraceObj = stackTraceField.Fvalue.(*object.Object)
		}
	}

	// Get the exception class name
	classNamePtr := stringPool.GetStringPointer(throwable.KlassName)
	className := ""
	if classNamePtr != nil {
		className = *classNamePtr
	}

	// Get the detail message if present
	var message string
	if detailMsgField, ok := throwable.FieldTable["detailMessage"]; ok {
		if detailMsgField.Fvalue != object.Null {
			if msgObj, ok := detailMsgField.Fvalue.(*object.Object); ok {
				if msgObj.FieldTable != nil {
					if valueField, ok := msgObj.FieldTable["value"]; ok {
						switch v := valueField.Fvalue.(type) {
						case []byte:
							message = string(v)
						case []types.JavaByte:
							message = object.GoStringFromJavaByteArray(v)
						}
					}
				}
			}
		}
	}

	// Print the exception header
	if message != "" {
		fmt.Fprintf(writer, "%s: %s\n", className, message)
	} else {
		fmt.Fprintf(writer, "%s\n", className)
	}

	// Print each stack trace element
	if stackTraceObj != nil && stackTraceObj.FieldTable != nil {
		if arrayField, ok := stackTraceObj.FieldTable["value"]; ok {
			if elements, ok := arrayField.Fvalue.([]*object.Object); ok {
				for _, element := range elements {
					if element != nil && element.FieldTable != nil {
						// Extract className, methodName, fileName, sourceLine from StackTraceElement
						var elemClassName, methodName, fileName, sourceLine string

						if field, ok := element.FieldTable["declaringClass"]; ok && field.Fvalue != object.Null {
							if str, ok := field.Fvalue.(string); ok {
								elemClassName = str
							}
						}

						// Filter out internal exception classes
						if elemClassName == "java/lang/Throwable" || // don't show Throwable methods
							elemClassName == "java/lang/Error" || // don't show Error methods
							elemClassName == "java/lang/AssertionError" { // don't show AssertionError methods
							continue
						}

						if field, ok := element.FieldTable["methodName"]; ok && field.Fvalue != object.Null {
							if str, ok := field.Fvalue.(string); ok {
								methodName = str
							}
						}

						// Filter out constructors
						if methodName == "<init>" { // don't show constructors
							continue
						}

						if field, ok := element.FieldTable["fileName"]; ok && field.Fvalue != object.Null {
							if str, ok := field.Fvalue.(string); ok {
								fileName = str
							}
						}

						if field, ok := element.FieldTable["sourceLine"]; ok && field.Fvalue != object.Null {
							if str, ok := field.Fvalue.(string); ok {
								sourceLine = str
							}
						}

						// Format and print the stack trace element
						if fileName != "" && sourceLine != "" {
							fmt.Fprintf(writer, "\tat %s.%s(%s:%s)\n",
								elemClassName, methodName, fileName, sourceLine)
						} else if fileName != "" {
							fmt.Fprintf(writer, "\tat %s.%s(%s)\n",
								elemClassName, methodName, fileName)
						} else {
							fmt.Fprintf(writer, "\tat %s.%s(Unknown Source)\n",
								elemClassName, methodName)
						}
					}
				}
			}
		}
	}
	if w, ok := destination.(interface{ Write([]byte) (int, error) }); ok {
		_, _ = w.Write(output.Bytes())
		return nil
	}
	method, ok := ghelpers.MethodSignatures["java/io/PrintStream.print(Ljava/lang/String;)V"]
	if !ok || method.GFunction == nil {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "printStackTrace: output stream is unavailable")
	}
	return method.GFunction([]interface{}{destination, object.StringObjectFromGoString(output.String())})
}

// This function is called by Throwable.<init>().
// In Throwable.java, it consists of one line:
//      return getOurStackTrace().clone(); // public, returns a StackTraceElement[]
// In turn, getOurStackTrace() calls
//      StackTraceElement.of(this, depth); // private, returns StackTraceElement[]
// In turn, this method calls
//      StackTraceElement.initStackTraceElements:([Ljava/lang/StackTraceElement;Ljava/lang/Throwable;)V
// which actually fills in the fields of the StackTraceElement (done as a native function)
//
// Despite this simple function chaining, there is value in reading the
// Javadoc for this function from Throwable.java (Copyright Oracle Corp.):
/*
 * Provides programmatic access to the stack trace information printed by
 * printStackTrace(). Returns an array of stack trace elements,
 * each representing one stack frame. The zeroth element of the array
 * (assuming the array's length is non-zero) represents the top of the
 * stack, which is the last method invocation in the sequence.  Typically,
 * this is the point at which this throwable was created and thrown.
 * The last element of the array (assuming the array's length is non-zero)
 * represents the bottom of the stack, which is the first method invocation
 * in the sequence.
 *
 * [...] Generally speaking, the array returned by this method will
 * contain one element for every frame that would be printed by
 * {@code printStackTrace}.  Writes to the returned array do not
 * affect future calls to this method.
 *
 * @return an array of stack trace elements representing the stack trace
 *         pertaining to this throwable.
 */
func FillInStackTrace(params []interface{}) interface{} {
	// get our parameters vetted and ready for use, then call getOurStackTrace()
	if len(params) != 2 {
		errMsg := fmt.Sprintf("FillInStackTrace: expected two parameters, got: %d", len(params))
		trace.Error(errMsg)
		shutdown.Exit(shutdown.JVM_EXCEPTION)
		return errors.New(errMsg) // needed only for testing b/c shutdown.Exit() doesn't exit in tests
	}
	frameStack := params[0].(*list.List)
	objRef := params[1].(*object.Object)

	// we're adding the frame stack reference as a field to Throwable. This is
	// unique to Jacobin. (HotSpot accesses the frame stack through a completely
	// different mechanism that has no direct counterpart in Jacobin). This
	// step allows any Throwable to access the JVM frame stack, which is
	// necessary in stackTraceElement methods.
	jacobinSpecificField := object.Field{
		Ftype:  types.Ref,
		Fvalue: frameStack,
	}
	objRef.FieldTable["frameStackRef"] = jacobinSpecificField
	// fmt.Printf("Throwable object contains: %v\n", objRef.FieldTable)

	args := []interface{}{objRef}
	stackData := getOurStackTrace(args)
	var throwable = objRef

	stackTraceField := object.Field{
		Ftype:  types.Ref,
		Fvalue: stackData,
	}
	throwable.FieldTable["stackTrace"] = stackTraceField
	return &stackTraceField
}

// as described above, this function simply chains to GetStackTraces
func getOurStackTrace(params []interface{}) interface{} {
	args := []interface{}{params[0].(*object.Object)}
	return GetStackTraces(args)
}

// Calls stackTraceElement.of() which populates the entries in a
// slice of entries representing each frame in the JVM stack
func GetStackTraces(params []interface{}) *object.Object {
	throwable := params[0].(*object.Object)
	stack := throwable.FieldTable["frameStackRef"].Fvalue.(*list.List)
	depth := stack.Len()
	args := []interface{}{throwable, int64(depth)}
	retVal := of(args) // this is javaLangStackTraceElement.of()
	return retVal.(*object.Object)
}

func throwableGetMessage(params []interface{}) interface{} {
	thisObj, ok := params[0].(*object.Object)
	if !ok {
		errMsg := fmt.Sprintf("throwableGetMessage: Expected params[0] to be a Throwable object, saw: %v (type %T)", params[0], params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	field, ok := thisObj.FieldTable["detailMessage"]
	if !ok {
		return object.Null
	}

	return field.Fvalue.(*object.Object)
}

func throwableToString(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "throwableToString: missing this object")
	}

	thisObj, ok := params[0].(*object.Object)
	if !ok || thisObj == nil || object.IsNull(thisObj) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "throwableToString: null this object")
	}

	classNamePtr := stringPool.GetStringPointer(thisObj.KlassName)
	className := ""
	if classNamePtr != nil {
		className = *classNamePtr
	}
	className = strings.ReplaceAll(className, "/", ".")

	if field, ok := thisObj.FieldTable["detailMessage"]; ok && field.Fvalue != nil && !object.IsNull(field.Fvalue) {
		if msgObj, ok := field.Fvalue.(*object.Object); ok && msgObj != nil && !object.IsNull(msgObj) {
			msg := object.GoStringFromStringObject(msgObj)
			return object.StringObjectFromGoString(className + ": " + msg)
		}
	}

	return object.StringObjectFromGoString(className)
}
