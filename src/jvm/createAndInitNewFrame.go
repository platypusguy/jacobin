package jvm

import (
	"errors"
	"fmt"
	"jacobin/src/classloader"
	"jacobin/src/frames"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/trace"
	"jacobin/src/util"
)

// create a new frame and load up the local variables with the passed
// arguments, set up the stack, and all the remaining items to begin execution
// Note: the includeObjectRef parameter is a boolean. When true, it indicates
// that in addition to the method parameter, an object reference is also on
// the stack and needs to be popped off the caller's opStack and passed in.
// (This would be the case for doInvokeVirtual, among others.) When false, no
// object pointer is needed (for doInvokeStatic, among others).
func createAndInitNewFrame(
	className string,
	methodName string,
	methodType string,
	jme *classloader.JmEntry,
	includeObjectRef bool,
	currFrame *frames.Frame) (*frames.Frame, error) {

	if globals.TraceInst {
		traceInfo := fmt.Sprintf("createAndInitNewFrame: class=%s, meth=%s%s, includeObjectRef=%v, maxStack=%d, maxLocals=%d",
			className, methodName, methodType, includeObjectRef, jme.MaxStack, jme.MaxLocals)
		trace.Trace(traceInfo)
	}

	fr := currFrame

	stackSize := jme.MaxStack
	if stackSize < 1 {
		stackSize = 2
	}

	newFr := frames.CreateFrame(stackSize)
	newFr.Thread = currFrame.Thread
	newFr.FrameStack = currFrame.FrameStack
	newFr.ClName = className
	newFr.MethName = methodName
	newFr.MethType = methodType
	newFr.CP = jme.Cp                            // add its pointer to the class CP
	newFr.Meth = append(newFr.Meth, jme.Code...) // copy the method's bytecodes over
	newFr.AccessFlags = jme.AccessFlags

	// Check if the class is part of the JDK and if so, return an error.
	if util.IsClassPartOfJDK(newFr.ClName) {
		fqn := newFr.ClName + "." + newFr.MethName + newFr.MethType
		msg := fmt.Sprintf("createAndInitNewFrame: JDK library function was requested, PC: %d, FQN: %s", newFr.PC, fqn)
		// No longer needed: trace.Warning(msg)
		return nil, errors.New(msg)
	}

	// pop the parameters off the present stack and put them in
	// the new frame's locals. This is done in reverse order so
	// that the parameters are pushed in the right order to be
	// popped off by the receiving function
	var argList []frames.Operand
	paramsToPass :=
		util.ParseIncomingParamsFromMethTypeString(methodType)

	// primitives use a single byte/letter, but arrays can be many bytes:
	// a minimum of two (e.g., "[I" for an array of integers). If the array
	// is multidimensional, the bytes will be "[[I" with one instance
	// of "[" for every dimension. In the case of multidimensional
	// arrays, the arrays are always pushed as arrays of references,
	// and we simply mark off the number of "[". For single-dimensional
	// arrays, we pass the kind of pointer that applies and mark off
	// a single instance of [
	for j := len(paramsToPass) - 1; j > -1; j-- {
		param := paramsToPass[j]
		primitive := param[0]

		arrayDimensions := 0
		if primitive == '[' {
			i := 0
			for i = 0; i < len(param); i++ {
				if param[i] == '[' {
					arrayDimensions += 1
				} else {
					break
				}
			}
			// param[i] now holds the primitive of the array
			primitive = param[i]
		}

		if arrayDimensions > 1 { // a multidimensional array
			// if the array is multidimensional, then we are
			// passing in a pointer to an array of references
			// to objects (lower arrays) regardless of the
			// lowest level of primitive in the array
			argList = append(argList, pop(fr))
			continue
		}

		if arrayDimensions == 1 { // a single-dimension array
			// a bunch of Java functions return raw arrays (like String.toCharArray()), which
			// are not really viewed by the JVM as objects in the full sense of the term. These
			// almost invariably are single-dimension arrays. So we test for these here and
			// return the corresponding object entity.
			value := pop(fr)
			obj := object.MakeArrayFromRawArray(frames.GetOpRef(value))
			argList = append(argList, frames.SetOpRef(obj))
			continue
		}

		// It's not an array.
		arg := pop(fr)
		argList = append(argList, arg)
	}

	// Initialize lenLocals = max (m.MaxLocals, len(argList)) but at least 1
	lenArgList := len(argList)
	lenLocals := jme.MaxLocals
	if lenArgList > jme.MaxLocals {
		lenLocals = lenArgList
	}
	if lenLocals < 1 {
		lenLocals = 1
	}

	// allocate the local variables
	for k := 0; k < lenLocals; k++ {
		newFr.Locals = append(newFr.Locals, frames.SetOpEmpty())
	}

	destLocal := 0
	if includeObjectRef {
		// Since includeObjectRef is true, this is a non-static case: invokevirtual, invokespecial, and invokeinterface.
		locElem := pop(fr)
		obj := frames.GetOpRef(locElem)
		newFr.Locals[0] = locElem
		newFr.Locals = append(newFr.Locals, frames.SetOpEmpty()) // add the slot taken up by objectRef
		destLocal = 1                                            // The first parameter starts at index 1
		lenLocals++                                              // There is 1 more local needed

		// Lock the instance-object if the method is synchronized.
		if newFr.AccessFlags&classloader.ACC_SYNCHRONIZED > 0 {
			err := obj.ObjLock(int32(newFr.Thread))
			if err != nil {
				fqn := newFr.ClName + "." + newFr.MethName + newFr.MethType
				errMsg := fmt.Sprintf("createAndInitNewFrame: ObjLock error, PC: %d, FQN: %s", newFr.PC, fqn)
				return nil, errors.New(errMsg)
			}
			if globals.TraceInst {
				traceInfo := fmt.Sprintf("\tcreateAndInitNewFrame: Locked class-object %s", newFr.ClName)
				trace.Trace(traceInfo)
			}

			// Save class-name object pointer in the frame for return and catch-frame processing.
			newFr.ObjSync = obj
		}
	} else {
		// Since includeObjectRef is false, this is a static case: invokestatic.
		// Check for synchronized method and lock the class object if so.
		err := CkSyncStaticMeth(newFr)
		if err != nil {
			return nil, err
		}
	}

	// Both static and non-static cases meet here.

	if globals.TraceVerbose {
		traceInfo := fmt.Sprintf("\tcreateAndInitNewFrame: lenArgList=%d, lenLocals=%d, stackSize=%d",
			lenArgList, lenLocals, stackSize)
		trace.Trace(traceInfo)
	}

	ptpx := 0
	for j := lenArgList - 1; j >= 0; j-- {
		newFr.Locals[destLocal] = argList[j]
		switch paramsToPass[ptpx] {
		case "D", "J":
			destLocal += 2
		default:
			destLocal += 1
		}
		ptpx++
	}

	newFr.TOS = -1

	return newFr, nil
}

// CkSyncStaticMeth checks whether this frame is for a synchronized (implicitly static) method.
// If so, lock the corresponding instance of // java/lang/Class.
func CkSyncStaticMeth(frame *frames.Frame) error {

	// Synchronized method?
	if frame.AccessFlags&classloader.ACC_SYNCHRONIZED > 0 {
		cl := classloader.MethAreaFetch(frame.ClName) // this cannot fail b/c we know class is already loaded
		frame.ObjSync = cl.Data.ClassObject           // point the ObjSync field to the java/lang/Class instance
		// Lock the class-object.
		err := frame.ObjSync.ObjLock(int32(frame.Thread))
		if err != nil {
			fqn := frame.ClName + "." + frame.MethName + frame.MethType
			errMsg := fmt.Sprintf("CkSyncStaticMeth: ObjLock error, PC: %d, FQN: %s", frame.PC, fqn)
			return errors.New(errMsg)
		}
		if globals.TraceInst {
			traceInfo := fmt.Sprintf("\tCkSyncStaticMeth: Locked class-object %s", frame.ClName)
			trace.Trace(traceInfo)
		}
	}

	return nil
}
