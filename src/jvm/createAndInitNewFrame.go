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

const maxWidthCount = 256 // TODO: 256 enough?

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

	// Check if the class is part of the JDK before allocating a frame or mutating the caller's stack.
	if util.IsClassPartOfJDK(className) {
		return nil, generrCreateAndInitNewFrame(currFrame.PC, className, methodName, methodType, "JDK library function was requested")
	}

	// Parse and validate parameter slot widths directly from methodType without heap allocations.
	var paramWidths [maxWidthCount]uint8
	paramCount, paramSlots, err := parseParamWidths(methodType, &paramWidths)
	if err != nil {
		return nil, generrCreateAndInitNewFrame(currFrame.PC, className, methodName, methodType, err.Error())
	}

	requiredStackItems := paramCount
	if includeObjectRef {
		requiredStackItems++
	}
	if currFrame.TOS < requiredStackItems-1 {
		return nil, generrCreateAndInitNewFrame(currFrame.PC, className, methodName, methodType, "caller TOS < count of required stack items")
	}

	// Validate the receiver object before allocating a frame or popping the caller's stack.
	var obj *object.Object
	if includeObjectRef {
		obj = frames.GetOpRef(currFrame.OpStack[currFrame.TOS-paramCount])
		if object.IsNull(obj) {
			return nil, generrCreateAndInitNewFrame(currFrame.PC, className, methodName, methodType, "null object reference")
		}
	}

	// Compute stack size.
	stackSize := jme.MaxStack
	if stackSize < 1 {
		stackSize = 2
	}

	// Allocate new frame.
	newFr := frames.CreateFrame(stackSize)
	newFr.Thread = currFrame.Thread
	newFr.FrameStack = currFrame.FrameStack
	newFr.ClName = className
	newFr.MethName = methodName
	newFr.MethType = methodType
	newFr.Ftype = 'J'
	newFr.CP = jme.Cp     // add its pointer to the class CP
	newFr.Meth = jme.Code // bytecodes are immutable; share slice without copying
	newFr.AccessFlags = jme.AccessFlags

	// If required, acquire the monitor lock.
	if includeObjectRef {
		if newFr.AccessFlags&classloader.ACC_SYNCHRONIZED != 0 {
			// Object reference and synchronized: get monitor lock.
			if err := obj.ObjLock(int32(newFr.Thread)); err != nil {
				return nil, generrCreateAndInitNewFrame(currFrame.PC, className, methodName, methodType, "ObjLock error in the object reference")
			}
			if globals.TraceInst {
				traceInfo := fmt.Sprintf("\tcreateAndInitNewFrame: Locked instance-object %s", newFr.ClName)
				trace.Trace(traceInfo)
			}
			// Save instance object pointer in the frame for future unlocking, normal and catch-frame processing.
			newFr.ObjSync = obj
		}
	} else {
		// Static case: check for synchronized method and lock the class object if so.
		if err := ckSyncStaticMeth(newFr, currFrame.PC); err != nil {
			return nil, err
		}
	}

	// Size locals to at least jme.MaxLocals and the slots required by receiver + parameters.
	requiredSlots := paramSlots
	if includeObjectRef {
		requiredSlots++
	}
	lenLocals := max(requiredSlots, jme.MaxLocals)
	if lenLocals > 0 {
		newFr.Locals = make([]frames.Operand, lenLocals)
	}

	// Pop arguments directly from caller's OpStack into newFr.Locals in reverse order
	// so the first pushed argument lands at the lowest parameter local slot.
	destSlot := requiredSlots
	for j := paramCount - 1; j >= 0; j-- {
		destSlot -= int(paramWidths[j])
		newFr.Locals[destSlot] = pop(currFrame)
	}
	if includeObjectRef {
		newFr.Locals[0] = pop(currFrame)
	}

	if globals.TraceVerbose {
		traceInfo := fmt.Sprintf("\tcreateAndInitNewFrame: paramCount=%d, lenLocals=%d, stackSize=%d",
			paramCount, lenLocals, stackSize)
		trace.Trace(traceInfo)
	}

	return newFr, nil
}

// parseParamWidths parses a JVM method descriptor's parameter list into widths (1 or 2 local slots per param)
// without heap allocations, returning the number of parameters and total local slots required.
func parseParamWidths(methodType string, widths *[maxWidthCount]uint8) (int, int, error) {
	if len(methodType) < 2 || methodType[0] != '(' {
		return 0, 0, fmt.Errorf("invalid method descriptor: %q", methodType)
	}

	paramCount := 0
	paramSlots := 0
	n := len(methodType)

	for i := 1; i < n; i++ {
		switch methodType[i] {
		case ')':
			return paramCount, paramSlots, nil
		case 'B', 'C', 'F', 'I', 'S', 'Z':
			if paramCount >= len(widths) {
				return 0, 0, fmt.Errorf("too many parameters in method descriptor: %q", methodType)
			}
			widths[paramCount] = 1
			paramCount++
			paramSlots++
		case 'D', 'J':
			if paramCount >= len(widths) {
				return 0, 0, fmt.Errorf("too many parameters in method descriptor: %q", methodType)
			}
			widths[paramCount] = 2
			paramCount++
			paramSlots += 2
		case 'L':
			j := i + 1
			for j < n && methodType[j] != ';' {
				j++
			}
			if j >= n || j == i+1 {
				return 0, 0, fmt.Errorf("invalid reference parameter in method descriptor: %q", methodType)
			}
			if paramCount >= len(widths) {
				return 0, 0, fmt.Errorf("too many parameters in method descriptor: %q", methodType)
			}
			widths[paramCount] = 1
			paramCount++
			paramSlots++
			i = j
		case '[':
			for i < n && methodType[i] == '[' {
				i++
			}
			if i >= n {
				return 0, 0, fmt.Errorf("invalid array parameter in method descriptor: %q", methodType)
			}
			switch methodType[i] {
			case 'B', 'C', 'D', 'F', 'I', 'J', 'S', 'Z':
				// valid primitive array element type
			case 'L':
				j := i + 1
				for j < n && methodType[j] != ';' {
					j++
				}
				if j >= n || j == i+1 {
					return 0, 0, fmt.Errorf("invalid reference array parameter in method descriptor: %q", methodType)
				}
				i = j
			default:
				return 0, 0, fmt.Errorf("invalid array element type in method descriptor: %q", methodType)
			}
			if paramCount >= len(widths) {
				return 0, 0, fmt.Errorf("too many parameters in method descriptor: %q", methodType)
			}
			widths[paramCount] = 1
			paramCount++
			paramSlots++
		default:
			return 0, 0, fmt.Errorf("invalid character in method descriptor: %q", methodType)
		}
	}

	return 0, 0, fmt.Errorf("missing ')' in method descriptor: %q", methodType)
}

// CkSyncStaticMeth checks whether this frame is for a synchronized (implicitly static) method.
// If so, lock the corresponding instance of java/lang/Class.
func CkSyncStaticMeth(frame *frames.Frame) error {
	return ckSyncStaticMeth(frame, frame.PC)
}

func ckSyncStaticMeth(frame *frames.Frame, callerPC int) error {
	// Synchronized method?
	if frame.AccessFlags&classloader.ACC_SYNCHRONIZED != 0 {
		cl := classloader.MethAreaFetch(frame.ClName) // this cannot fail b/c we know class is already loaded
		if cl == nil {
			return generrCreateAndInitNewFrame(callerPC, frame.ClName, frame.MethName, frame.MethType,
				fmt.Sprintf("CkSyncStaticMeth: MethAreaFetch(%s) returned nil", frame.ClName))
		}
		if cl.Data == nil {
			return generrCreateAndInitNewFrame(callerPC, frame.ClName, frame.MethName, frame.MethType,
				fmt.Sprintf("CkSyncStaticMeth: cl.Data(%s) is nil", frame.ClName))
		}
		classObj := cl.Data.ClassObject
		if object.IsNull(classObj) {
			return generrCreateAndInitNewFrame(callerPC, frame.ClName, frame.MethName, frame.MethType,
				fmt.Sprintf("CkSyncStaticMeth: cl.Data.ClassObject(%s) returned null", frame.ClName))
		}
		// Lock the class-object.
		if err := classObj.ObjLock(int32(frame.Thread)); err != nil {
			return generrCreateAndInitNewFrame(callerPC, frame.ClName, frame.MethName, frame.MethType,
				fmt.Sprintf("CkSyncStaticMeth: classObj.ObjLock error %s for %s", err.Error(), frame.ClName))
		}
		frame.ObjSync = classObj // point the ObjSync field to the java/lang/Class instance only after lock succeeds
		if globals.TraceInst {
			traceInfo := fmt.Sprintf("\tCkSyncStaticMeth: Locked class-object %s", frame.ClName)
			trace.Trace(traceInfo)
		}
	}

	return nil
}

func generrCreateAndInitNewFrame(pc int, className, methodName, methodType, subtext string) error {
	fqn := className + "." + methodName + methodType
	msg := fmt.Sprintf("createAndInitNewFrame: %s, PC: %d, FQN: %s", subtext, pc, fqn)
	return errors.New(msg)
}
