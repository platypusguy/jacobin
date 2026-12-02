package javaIo

import (
	"fmt"
	"io"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/types"
)

// GetPrintStreamWriter - Resolve any byte-sink object to an io.Writer.
// Accepts: an object with a Go writer in its FileHandle field (System.out/err,
// file-backed streams), a ByteArrayOutputStream, or a PrintStream wrapping
// another OutputStream (JDK's FilterOutputStream.out field).
// Input: arg - the receiver object (PrintStream, etc.) passed via the interpreter.
// Returns: io.Writer (nil on failure), bool (true on success).
func GetPrintStreamWriter(arg any) (io.Writer, bool) {
	return ResolveWriter(arg, 0)
}

const maxWrapDepth = 8 // guards against a wrapper cycle

func ResolveWriter(arg any, depth int) (io.Writer, bool) {
	if depth > maxWrapDepth || arg == nil {
		return nil, false
	}
	obj, ok := arg.(*object.Object)
	if !ok || object.IsNull(obj) {
		return nil, false
	}

	// 1. Go writer stored directly (System.out, System.err, file streams, test pipes).
	for _, name := range []string{"value", ghelpers.FileHandle} {
		if fld, ok := obj.FieldTable[name]; ok && fld.Fvalue != nil {
			if writer, ok := fld.Fvalue.(io.Writer); ok {
				return writer, true
			}
		}
	}

	// 2. ByteArrayOutputStream. Its <init> must create buf and count;
	//    nothing is created lazily here.
	if isByteArrayOutputStream(obj) {
		_, hasBuf := obj.FieldTable["buf"]
		_, hasCount := obj.FieldTable["count"]
		if hasBuf && hasCount {
			return &byteArrayOutputStreamWriter{obj: obj}, true
		}
		return nil, false // BAOS that was never initialized
	}

	// 3. PrintStream(OutputStream): follow the wrapped stream.
	if fld, ok := obj.FieldTable["value"]; ok && fld.Fvalue != nil {
		return ResolveWriter(fld.Fvalue, depth+1)
	}
	if fld, ok := obj.FieldTable["out"]; ok && fld.Fvalue != nil {
		return ResolveWriter(fld.Fvalue, depth+1)
	}

	return nil, false
}

// Class-name check; swap in your superclassChain helper if user subclasses
// of ByteArrayOutputStream must work.
func isByteArrayOutputStream(obj *object.Object) bool {
	if obj.KlassName == 0 || obj.KlassName == types.InvalidStringIndex {
		return false
	}
	return object.GoStringFromStringPoolIndex(obj.KlassName) == "java/io/ByteArrayOutputStream"
}

// "java/io/PrintStream.println(Ljava/lang/String;)V"
func _printString(params []any, newLine bool) any {
	writer, ok := GetPrintStreamWriter(params[0])
	if !ok {
		errMsg := fmt.Sprintf("_printString: Expected io.Writer, observed param count: %d, type: %T, value: %v",
			len(params), params[0], params[0])
		if len(params) > 0 {
			switch params[0].(type) {
			case *object.Object:
				obj := params[0].(*object.Object)
				obj.DumpObject("_printString: unexpected object in params[0]", 0)
			}
		}
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	var str string
	param1, ok := params[1].(*object.Object)
	if !ok {
		errMsg := fmt.Sprintf("_printString: Expected params[1] of type *object.Object, observed param count: %d, type: %T, value: %v",
			len(params), params[1], params[1])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	// Handle null strings.
	if param1 == nil || object.IsNull(param1) {
		str = types.NullString
	} else {
		fld, ok := param1.FieldTable["value"]
		if !ok {
			className := object.GoStringFromStringPoolIndex(param1.KlassName)
			errMsg := fmt.Sprintf("_printString: Class %s (String?), \"value\" field is missing", className)
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
		}
		if fld.Fvalue == nil {
			str = ""
		} else {
			switch fld.Fvalue.(type) {
			case []byte:
				str = string(fld.Fvalue.([]byte))
			case []types.JavaByte:
				str = object.GoStringFromJavaByteArray(fld.Fvalue.([]types.JavaByte))
			default:
				errMsg := fmt.Sprintf("_printString: Expected value field to be type Java byte but observed type %T\n", fld.Fvalue)
				return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
			}
		}
	}

	if newLine {
		_, _ = fmt.Fprintln(writer, str)
	} else {
		_, _ = fmt.Fprint(writer, str)
	}

	return nil
}

// Called by PrintObject and PrintlnObject
func _printObject(params []any, newLine bool) any {
	writer, ok := GetPrintStreamWriter(params[0])
	if !ok {
		errMsg := fmt.Sprintf("_printObject: Expected io.Writer, observed %T", params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	var strBuffer string

	// Watch out for a null object.
	if params[1] == nil || object.IsNull(params[1]) {
		strBuffer = types.NullString
	} else {

		switch params[1].(type) {

		case *object.Object:
			inObj := params[1].(*object.Object)
			strBuffer = object.StringifyAnythingGo(inObj)

		default:
			errMsg := fmt.Sprintf("_printObject: Unsupported parameter type: %T", params[1])
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
		}

	}

	if newLine {
		_, err := fmt.Fprintln(writer, strBuffer)
		if err != nil {
			return ghelpers.GetGErrBlk(excNames.VirtualMachineError, "_printObject: "+err.Error())
		}
	} else {
		_, err := fmt.Fprint(writer, strBuffer)
		if err != nil {
			return ghelpers.GetGErrBlk(excNames.VirtualMachineError, "_printObject: "+err.Error())
		}
	}

	return nil
}

// Print a linked list like this: [A, B, C]
func _printLinkedList(params []any, newLine bool) any {
	writer, ok := GetPrintStreamWriter(params[0])
	if !ok {
		errMsg := fmt.Sprintf("_printLinkedList: Expected io.Writer, observed %T", params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	var strBuffer string

	// Get linked list object.
	param1, ok := params[1].(*object.Object)
	if !ok {
		errMsg := fmt.Sprintf("_printLinkedList: Expected params[1] of type *object.Object but observed type %T\n", params[1])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	// Handle null LinkedList objects.
	if param1 == nil || object.IsNull(param1) {
		strBuffer = types.NullString
	} else {
		// Get value field, holding the linked list reference.
		fld, ok := param1.FieldTable["value"]
		if !ok || fld.Ftype != types.LinkedList {
			className := object.GoStringFromStringPoolIndex(param1.KlassName)
			errMsg := fmt.Sprintf("_printLinkedList: Class %s (LinkedList?), \"value\" field is missing or is not a LinkedList", className)
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
		}

		// Get the linked list.
		llst, gerr := ghelpers.GetLinkedListFromObject(param1)
		if gerr != nil {
			return gerr
		}

		// Start with the front element.
		// Continue to the end.
		element := llst.Front()
		if element == nil {
			if newLine {
				_, _ = fmt.Fprintln(writer, "[]")
			} else {
				_, _ = fmt.Fprint(writer, "[]")
			}
			return nil
		}
		strBuffer = "["
		for ix := 0; ix < llst.Len(); ix++ {
			strBuffer += object.StringifyAnythingGo(element.Value)
			strBuffer += ", "
			element = element.Next()
		}
	}

	// Remove the final ", " and add a closing right bracket.
	strBuffer = strBuffer[:len(strBuffer)-2] + "]"

	if newLine {
		_, _ = fmt.Fprintln(writer, strBuffer)
	} else {
		_, _ = fmt.Fprint(writer, strBuffer)
	}

	return nil
}
