/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package jvm

import (
	"errors"
	"fmt"
	"jacobin/src/classloader"
	"jacobin/src/excNames"
	"jacobin/src/exceptions"
	"jacobin/src/frames"
	"jacobin/src/gfunction"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/stringPool"
	"jacobin/src/trace"
	"jacobin/src/types"
	"jacobin/src/util"
	"runtime/debug"
)

func throwInvokeInterfaceException(fr *frames.Frame, excType int, errMsg string) int {
	globals.GetGlobalRef().ErrorGoStack = string(debug.Stack())
	status := exceptions.ThrowEx(excType, errMsg, fr)
	if status != exceptions.Caught {
		return ERROR_OCCURRED
	}
	return RESUME_HERE
}

// 0xB9 INVOKEINTERFACE
func doInvokeInterface(fr *frames.Frame, _ int64) int {
	CPslot := (int(fr.Meth[fr.PC+1]) * 256) + int(fr.Meth[fr.PC+2]) // next 2 bytes point to CP entry
	_ = fr.Meth[fr.PC+3]                                            // bytecode count assumes 2 slots for J/D; Jacobin uses 1 slot

	// Get CP and lock it.
	CP := fr.CP.(*classloader.CPool)
	CP.Mutex.RLock()

	// Extract InterfaceRefEntry for the method.
	CPentry := CP.CpIndex[CPslot]
	method := CP.InterfaceRefs[CPentry.Slot]

	// Get the interface name index from this method.
	interfaceRef := method.ClassIndex
	interfaceClassSlot := CP.CpIndex[interfaceRef].Slot
	interfaceNameIndex := CP.ClassRefs[interfaceClassSlot]

	// Get the CP entry for this method name and method type.
	nAndTindex := method.NameAndType
	nAndTentry := CP.CpIndex[nAndTindex]

	// Get the method name and type (name index and desc index).
	nAndTslot := nAndTentry.Slot
	nAndT := CP.NameAndTypes[nAndTslot]

	// Get interface method name and type as strings.
	interfaceMethodName := classloader.FetchUTF8stringFromCPEntryNumber(CP, nAndT.NameIndex)
	interfaceMethodType := classloader.FetchUTF8stringFromCPEntryNumber(CP, nAndT.DescIndex)

	// Release lock on CP.
	CP.Mutex.RUnlock()

	// Get interface name.
	interfaceName := object.GoStringFromStringPoolIndex(interfaceNameIndex)

	// now get the objRef pointing to the class containing the call to the method
	// described just previously. It is located on the f.OpStack below the args to
	// be passed to the method.
	// The objRef object has previously been instantiated and its constructor called.
	// Note: Jacobin allocates 1 operand stack slot per long/double, whereas the
	// bytecode `count` byte counts them as 2 slots, so derive the slot count from
	// the method descriptor (same as doInvokeVirtual).
	nslots := len(util.ParseIncomingParamsFromMethTypeString(interfaceMethodType))
	refObjSlot := fr.TOS - nslots
	if refObjSlot < 0 || refObjSlot >= len(fr.OpStack) {
		errMsg := fmt.Sprintf("INVOKEINTERFACE: operand stack underflow locating receiver for %s.%s%s",
			interfaceName, interfaceMethodName, interfaceMethodType)
		return throwInvokeInterfaceException(fr, excNames.NullPointerException, errMsg)
	}
	stkElem := fr.OpStack[refObjSlot]
	objRef := frames.GetOpRef(stkElem)
	if objRef == nil {
		errMsg := fmt.Sprintf("INVOKEINTERFACE: object whose method, %s, is invoked is null",
			interfaceName+interfaceMethodName+interfaceMethodType)
		return throwInvokeInterfaceException(fr, excNames.NullPointerException, errMsg)
	}

	// get the name of the objectRef's class, and make sure it's loaded
	objRefClassName := object.GoStringFromStringPoolIndex((objRef.KlassName))
	class := classloader.MethAreaFetch(objRefClassName)
	if class == nil {
		if err := classloader.LoadClassFromNameOnly(objRefClassName); err != nil {
			if globals.GetGlobalRef().JacobinName == "test" {
				return ERROR_OCCURRED // applies only if in test
			}
		}
		class = classloader.MethAreaFetch(objRefClassName)
	}
	if class == nil {
		errMsg := fmt.Sprintf("INVOKEINTERFACE: class %s not found", objRefClassName)
		return throwInvokeInterfaceException(fr, excNames.ClassNotLoadedException, errMsg)
	}

	var mtEntry classloader.MTentry
	var err error
	mtEntry, err = locateInterfaceMeth(class, fr, objRefClassName, interfaceName,
		interfaceMethodName, interfaceMethodType)
	if err != nil { // any error will already have been handled
		if errors.Is(err, errCaughtInterfaceException) {
			return RESUME_HERE
		}
		return ERROR_OCCURRED
	}

	if mtEntry.MType == 'J' {
		entry := mtEntry.Meth.(classloader.JmEntry)
		if entry.AccessFlags&classloader.ACC_NATIVE > 0 {
			errMsg := fmt.Sprintf("INVOKEINTERFACE: Native method requested: %s.%s%s",
				objRefClassName, interfaceMethodName, interfaceMethodType)
			return throwInvokeInterfaceException(fr, excNames.UnsatisfiedLinkError, errMsg)
		}
		if len(entry.Code) == 0 {
			errMsg := fmt.Sprintf("INVOKEINTERFACE: Empty code segment: %s.%s%s",
				objRefClassName, interfaceMethodName, interfaceMethodType)
			return throwInvokeInterfaceException(fr, excNames.AbstractMethodError, errMsg)
		}

		var className string
		if entry.AccessFlags&classloader.ACC_PRIVATE > 0 {
			className = interfaceName
		} else if mtEntry.MethClass != 0 {
			if clsPtr := stringPool.GetStringPointer(mtEntry.MethClass); clsPtr != nil && *clsPtr != "" {
				className = *clsPtr
			} else {
				className = (*class.Data).Name
			}
		} else {
			className = (*class.Data).Name
		}
		// the args and the objRef are popped off the stack by following call
		newFr, err := createAndInitNewFrame(
			className, interfaceMethodName, interfaceMethodType, &entry, true, fr)
		if err != nil {
			errMsg := "INVOKEINTERFACE: Error creating frame in: " + className + "." +
				interfaceMethodName + interfaceMethodType
			return throwInvokeInterfaceException(fr, excNames.InvalidStackFrameException, errMsg)
		}
		fr.PC += 5                     // 2 for CP slot, 1 for count, 1 for zero byte, 1 for next bytecode
		fr.FrameStack.PushFront(newFr) // push the new frame
		return 0                       // forcing execution of the new frame
	}

	// It's a G function.
	gmethData := mtEntry.Meth.(ghelpers.GMeth)
	paramCount := gmethData.ParamSlots
	params := make([]frames.Operand, 0, paramCount+1)
	for i := 0; i < paramCount; i++ {
		params = append(params, pop(fr))
	}

	// now push the objectRef (the object whose method we're invoking)
	params = append(params, pop(fr))

	if globals.TraceInst {
		infoMsg := fmt.Sprintf("G-function: interface=%s, meth=%s%s", interfaceName, interfaceMethodName, interfaceMethodType)
		trace.Trace(infoMsg)
	}
	ret := gfunction.RunGfunction(mtEntry, fr.FrameStack, &params, true, globals.TraceInst)
	if ret != nil {
		if gerr, isErr := ret.(error); isErr {
			if globals.GetGlobalRef().JacobinName == "test" {
				return ERROR_OCCURRED
			}
			if errors.Is(gerr, gfunction.CaughtGfunctionException) {
				return RESUME_HERE
			}
			return ERROR_OCCURRED
		}
		// If it's not an error, then it's a legitimate return value, which we simply push.
		retValue := ret.(frames.Operand)
		push(fr, retValue)
		return 5 // 2 for CP slot + 1 for count, 1 for zero byte, and 1 for next bytecode
	}
	// Normal nil return.
	return 5 // 2 for CP slot + 1 for count, 1 for zero byte, and 1 for next bytecode

}

// searchForDefaultInterfaceFunction searches for a default method in all interfaces
// implemented by className, its superclasses, and their superinterfaces, following JVM rules.
//
// JVM rules for maximally-specific superinterface methods (§5.4.3.3, §5.4.6):
//  1. Gather all superinterfaces of className and its superclasses.
//  2. Collect all non-private, non-static matching methods declared in those interfaces.
//  3. Keep only maximally-specific candidates (those not overridden by a candidate in a subinterface).
//  4. Among maximally-specific candidates, consider those that are non-abstract:
//     - If more than one exists, throw IncompatibleClassChangeError (ambiguity).
//     - If exactly one exists, return its declaring interface name and MTentry.
//     - Otherwise, return nil and an empty MTentry.
//
// Reference: https://docs.oracle.com/javase/specs/jvms/se21/html/jvms-5.html#jvms-5.4.3.3
//
// Note: this function is similar in many aspects to locateInterfaceMeth() in runUtils.go.
// The two functions might eventually be integrated into one.
func searchForDefaultInterfaceFunction(
	fr *frames.Frame, className, methodName, methodType string) (any, classloader.MTentry) {

	// Walk className and its superclass chain to collect all directly implemented interfaces.
	var rootInterfaces []string
	var visitedClasses map[string]bool
	currName := className
	prevName := ""
	for steps := 0; currName != ""; steps++ {
		if steps > 1 {
			if visitedClasses == nil {
				visitedClasses = make(map[string]bool)
				visitedClasses[className] = true
				visitedClasses[prevName] = true
			}
			if visitedClasses[currName] {
				break
			}
			visitedClasses[currName] = true
		}
		currKlass := classloader.MethAreaFetch(currName)
		if currKlass == nil || currKlass.Data == nil {
			break
		}
		for _, idx := range currKlass.Data.Interfaces {
			if ptr := stringPool.GetStringPointer(uint32(idx)); ptr != nil && *ptr != "" {
				rootInterfaces = append(rootInterfaces, *ptr)
			}
		}
		if currName == types.ObjectClassName || currKlass.Data.SuperclassIndex == 0 {
			break
		}
		superPtr := stringPool.GetStringPointer(currKlass.Data.SuperclassIndex)
		if superPtr == nil || *superPtr == currName {
			break
		}
		prevName = currName
		currName = *superPtr
	}

	if len(rootInterfaces) == 0 {
		return nil, classloader.MTentry{}
	}

	type defaultCandidate struct {
		intf       string
		mt         classloader.MTentry
		isAbstract bool
	}

	var candidates []defaultCandidate
	visitedIntfs := make(map[string]bool)
	var superMap map[string][]string
	searchName := methodName + methodType

	var visitInterface func(intfName string)
	visitInterface = func(intfName string) {
		if visitedIntfs[intfName] {
			return
		}
		visitedIntfs[intfName] = true

		intfClass := classloader.MethAreaFetch(intfName)
		if intfClass == nil {
			_ = classloader.LoadClassFromNameOnly(intfName)
			intfClass = classloader.MethAreaFetch(intfName)
		}
		if intfClass == nil || intfClass.Data == nil {
			return
		}

		// Record direct superinterfaces for subinterface/maximally-specific checks.
		var supers []string
		if len(intfClass.Data.Interfaces) > 0 {
			supers = make([]string, 0, len(intfClass.Data.Interfaces))
			for _, idx := range intfClass.Data.Interfaces {
				if ptr := stringPool.GetStringPointer(uint32(idx)); ptr != nil && *ptr != "" {
					supers = append(supers, *ptr)
				}
			}
			if len(supers) > 0 {
				if superMap == nil {
					superMap = make(map[string][]string)
				}
				superMap[intfName] = supers
			}
		}

		// Check if this interface directly declares a matching non-private, non-static method.
		fqn := intfName + "." + searchName
		entry := classloader.GetMtableEntry(fqn)
		if entry.Meth == nil {
			if _, ok := intfClass.Data.MethodTable[searchName]; ok {
				fetched, err := classloader.FetchMethodAndCP(intfName, methodName, methodType)
				if err == nil && fetched.Meth != nil {
					entry = fetched
				}
			}
		}

		if entry.Meth != nil {
			switch entry.MType {
			case 'G':
				candidates = append(candidates, defaultCandidate{
					intf:       intfName,
					mt:         entry,
					isAbstract: false,
				})
			case 'J':
				if m, ok := entry.Meth.(classloader.JmEntry); ok {
					// Per JVMS §5.4.3.3, ignore private and static interface methods.
					if (m.AccessFlags&classloader.ACC_PRIVATE) == 0 &&
						(m.AccessFlags&classloader.ACC_STATIC) == 0 {
						isAbs := (m.AccessFlags&classloader.ACC_ABSTRACT) != 0 || len(m.Code) == 0
						candidates = append(candidates, defaultCandidate{
							intf:       intfName,
							mt:         entry,
							isAbstract: isAbs,
						})
					}
				}
			}
		}

		// Always recurse into all superinterfaces so ambiguities within a branch
		// and all subinterface relationships are discovered.
		for _, superIntfName := range supers {
			visitInterface(superIntfName)
		}
	}

	for _, intfName := range rootInterfaces {
		visitInterface(intfName)
	}

	if len(candidates) == 0 {
		return nil, classloader.MTentry{}
	}
	if len(candidates) == 1 {
		if candidates[0].isAbstract {
			return nil, classloader.MTentry{}
		}
		return candidates[0].intf, candidates[0].mt
	}

	// isSubinterface returns true if sub extends sup (directly or transitively).
	seen := make(map[string]bool)
	var queue []string
	isSubinterface := func(sub, sup string) bool {
		if sub == sup || len(superMap[sub]) == 0 {
			return false
		}
		clear(seen)
		queue = append(queue[:0], superMap[sub]...)
		for head := 0; head < len(queue); head++ {
			curr := queue[head]
			if curr == sup {
				return true
			}
			if seen[curr] {
				continue
			}
			seen[curr] = true
			queue = append(queue, superMap[curr]...)
		}
		return false
	}

	// Filter to maximally-specific candidates: eliminate any candidate B if
	// another candidate A is declared in a subinterface of B.
	var maxSpecificConcrete []defaultCandidate
	for i, candB := range candidates {
		overridden := false
		for j, candA := range candidates {
			if i != j && isSubinterface(candA.intf, candB.intf) {
				overridden = true
				break
			}
		}
		if !overridden && !candB.isAbstract {
			maxSpecificConcrete = append(maxSpecificConcrete, candB)
		}
	}

	// JVM rule: multiple non-abstract maximally-specific default methods are ambiguous.
	if len(maxSpecificConcrete) > 1 {
		errMsg := "Ambiguous default method for " + className + "." + methodName + methodType
		status := exceptions.ThrowEx(excNames.IncompatibleClassChangeError, errMsg, fr)
		// The exception has already been thrown here (and either caught, in which
		// case execution should resume in the catch block, or it was uncaught, in
		// which case the interpreter loop must stop). Either way, the caller must
		// not attempt any further resolution or throw a second exception for the
		// same bytecode, so we signal "already handled" via defaultMethodException.
		if status == exceptions.Caught {
			return defaultMethodException(RESUME_HERE), classloader.MTentry{}
		}
		return defaultMethodException(ERROR_OCCURRED), classloader.MTentry{}
	}

	// Return the unambiguous maximally-specific default method.
	if len(maxSpecificConcrete) == 1 {
		return maxSpecificConcrete[0].intf, maxSpecificConcrete[0].mt
	}

	// No default method found.
	return nil, classloader.MTentry{}
}

// defaultMethodException wraps an interpreter return code (RESUME_HERE or
// ERROR_OCCURRED) so that searchForDefaultInterfaceFunction's caller can
// distinguish "an exception was already thrown, just return this code" from
// "no default method was found, go ahead and throw NoSuchMethodError".
type defaultMethodException int
