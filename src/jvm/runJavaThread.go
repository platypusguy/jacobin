/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2022-5 by the Jacobin authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)
 */

package jvm

import (
	"fmt"
	"jacobin/src/classloader"
	"jacobin/src/excNames"
	"jacobin/src/exceptions"
	"jacobin/src/frames"
	"jacobin/src/gfunction/javaLang"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/shutdown"
	"jacobin/src/trace"
	"jacobin/src/types"
	"runtime"
	"runtime/debug"
)

// RunJavaThread - Run as an independent thread to completion (TERMINATED).
// Launched with: go globals.GetGlobalRef().FuncRunThread(t, clName, methName, methType)
func RunJavaThread(args []any) {

	if len(args) != 4 {
		errMsg := fmt.Sprintf("RunJavaThread: Expected 4 arguments, observed %d: %v", len(args), args)
		exceptions.ThrowEx(excNames.VirtualMachineError, errMsg, nil)
	}

	// Set up arguments.
	t := args[0].(*object.Object)
	clName := args[1].(string)
	methName := args[2].(string)
	methType := args[3].(string)

	defer func() int {
		// only an untrapped panic gets us here
		if r := recover(); r != nil {
			stack := string(debug.Stack())
			glob := globals.GetGlobalRef()
			glob.ErrorGoStack = stack
			exceptions.ShowPanicCause(r)
			exceptions.ShowFrameStack(t) // update for new thread model
			exceptions.ShowGoStackTrace(nil)
			return shutdown.Exit(shutdown.APP_EXCEPTION)
		}
		return shutdown.OK
	}()

	// Set up the method and CPool for the method's class.
	mte, err := classloader.FetchMethodAndCP(clName, methName, methType)
	if err != nil {
		errMsg := fmt.Sprintf("RunJavaThread: Could not find run method (%s.%s%s): %v", clName, methName, methType, err)
		exceptions.ThrowEx(excNames.NoSuchMethodError, errMsg, nil)
	}

	// trace.Trace(fmt.Sprintf("DEBUG RunJavaThread: Found run method: %s.%s%s", clName, methName, methType))

	// Get Mtable entry for the method.
	meth := mte.Meth.(classloader.JmEntry)

	// Create the frame stack for this thread.
	fs := frames.CreateFrameStack()

	// Create the initial frame for this thread.
	fr := frames.CreateFrame(meth.MaxStack)
	t.ThMutex.RLock()
	tID := t.FieldTable["ID"].Fvalue.(int64)
	t.ThMutex.RUnlock()
	fr.Thread = int(tID)
	fr.ClName = clName
	fr.MethName = methName
	fr.MethType = methType
	fr.AccessFlags = meth.AccessFlags

	fr.CP = meth.Cp                         // add its pointer to the class CP
	fr.Meth = append(fr.Meth, meth.Code...) // copy the bytecodes over

	// Allocate the method's local variables for this frame.
	for k := 0; k < meth.MaxLocals; k++ {
		fr.Locals = append(fr.Locals, frames.SetOpEmpty())
	}

	// If this is the program entry point `main(String[] args)`, initialize local 0
	// with a proper Java String[] built from the CLI application arguments.
	// Without this, bytecodes like ARRAYLENGTH on `args` would see an uninitialized
	// int (zero) and throw an IllegalArgumentException.
	if methName == "main" && methType == "([Ljava/lang/String;)V" && len(fr.Locals) > 0 {
		appArgs := globals.GetGlobalRef().AppArgs
		// Build a Java String object array from Go strings
		strObjs := object.StringObjectArrayFromGoStringArray(appArgs)
		// Wrap it into a Java reference array object of type java/lang/String
		strArrayObj := object.Make1DimRefArray("java/lang/String", int64(len(strObjs)))
		// Populate the array elements
		if val, ok := strArrayObj.FieldTable["value"]; ok {
			if arr, ok2 := val.Fvalue.([]*object.Object); ok2 && len(arr) == len(strObjs) {
				copy(arr, strObjs)
				// store back (not strictly necessary since slice is by reference)
				strArrayObj.FieldTable["value"] = object.Field{Ftype: val.Ftype, Fvalue: arr}
			}
		}
		// Assign to local variable 0
		fr.Locals[0] = frames.SetOpRef(strArrayObj)
	} else {
		// Not the main thread.
		// Try for a runnable object in the thread's field table.
		t.ThMutex.RLock()
		fld, ok := t.FieldTable["target"]
		t.ThMutex.RUnlock()
		if ok {
			// Got a target field (runnable object).
			// Initialize local 0 with the runnable object so that it can be accessed within the interpreter
			fr.Locals[0] = frames.SetOpRef(fld.Fvalue.(*object.Object))
		} else {
			// Not target field present.
			// Initialize local 0 with the thread object so that it can be accessed within the interpreter
			fr.Locals[0] = frames.SetOpRef(t)
		}
	}

	// Add the initial frame and the frame stack to the thread's field table.
	t.ThMutex.Lock()
	t.FieldTable["frame"] = object.Field{Ftype: types.Ref, Fvalue: fr}
	t.FieldTable["framestack"] = object.Field{Ftype: types.LinkedList, Fvalue: fs}
	t.ThMutex.Unlock()

	// Push the frame on the stack.
	if frames.PushFrame(fs, fr) != nil {
		errMsg := fmt.Sprintf("RunJavaThread: frames.PushFrame failed on thread: %d", tID)
		exceptions.ThrowEx(excNames.OutOfMemoryError, errMsg, nil)
	}

	// Mark the thread RUNNABLE and register it.
	_, ret := javaLang.SetThreadState(t, javaLang.RUNNABLE)
	if ret != nil {
		errMsg := "RunJavaThread: SetThreadState(RUNNABLE) failed"
		exceptions.ThrowEx(excNames.VirtualMachineError, errMsg, nil)
	}

	// Register this non-main thread.
	javaLang.RegisterThread(t)

	if globals.TraceInst {
		traceInfo := fmt.Sprintf("RunJavaThread: class=%s, meth=%s%s, maxStack=%d, maxLocals=%d, code size=%d",
			fr.ClName, fr.MethName, fr.MethType, meth.MaxStack, meth.MaxLocals, len(meth.Code))
		trace.Trace(traceInfo)
	}

	// If run() is synchronized, lock the Thread object.
	if fr.AccessFlags&classloader.ACC_SYNCHRONIZED > 0 {
		if err := t.ObjLock(int32(tID)); err != nil {
			errMsg := fmt.Sprintf("RunJavaThread: ObjLock failed on thread: %d", tID)
			exceptions.ThrowEx(excNames.VirtualMachineError, errMsg, nil)
		}
	}

	// Execute the thread's frame set.
	for fs.Len() > 0 {
		interpret(fs)
		runtime.Gosched()
	}

	// If run() is synchronized, unlock the Thread object.
	if fr.AccessFlags&classloader.ACC_SYNCHRONIZED > 0 {
		if err := t.ObjUnlock(int32(tID)); err != nil {
			errMsg := fmt.Sprintf("RunJavaThread: ObjLock failed on thread: %d", tID)
			exceptions.ThrowEx(excNames.VirtualMachineError, errMsg, nil)
		}
	}

	// The End.
	javaLang.SetThreadState(t, javaLang.TERMINATED)

	// Notify all threads waiting for this thread to terminate (e.g., in Thread.join()).
	// Per JVM spec, this is equivalent to t.notifyAll(), which requires holding the lock on t.
	if err := t.ObjLock(int32(tID)); err == nil {
		_ = t.ObjectNotifyAll(int32(tID))
		_ = t.ObjUnlock(int32(tID))
	}
}
