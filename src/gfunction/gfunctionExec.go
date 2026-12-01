/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2024 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package gfunction

import (
	"container/list"
	"errors"
	"fmt"
	"jacobin/src/classloader"
	"jacobin/src/exceptions"
	"jacobin/src/frames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/object"
	"jacobin/src/stringPool"
	"jacobin/src/trace"
	"jacobin/src/types"
	"slices"
	"strings"
)

var CaughtGfunctionException = errors.New("caught gfunction exception")

// RunGfunction - Execution of G functions (that is, Java library functions ported to Golang).
//
// Parameters:
// * mt holds the MTentry (specifies the target G function) we're about to invoke.
// * fs is the frame stack.
// * operands is a pointer to []frames.Operand
//      that will be converted to []any
//      to be passed to the target G function.
// * objRef is a boolean indicating whether a pointer to the object whose method
//      is being called was included in []frames.Operand.
// * tracing is a boolean governing RunGfunction tracing.
//
// Returns normally (type any):
// * frames.Operand, holding a value returned by the target G function.
// * nil (Java void)
//
// Returns a Golang error struct, indicating an exception condition has occurred:
// * CaughtGfunctionException (a special error instance) if the exception should be caught
// * a Golang error struct with some other value if the exception cannot be caught

func RunGfunction(mt classloader.MTentry, fs *list.List,
	operands *[]frames.Operand, objRef bool, tracing bool) any {

	// Parameters for the called G function.
	var params []any

	// GMeth struct.
	gmeth := mt.Meth.(ghelpers.GMeth)

	// Get the frame pointer.
	fr := fs.Front().Value.(*frames.Frame)

	// Convert the []frames.Operand to []any.
	if operands != nil {
		for _, op := range *operands {
			switch op.Cat {
			case frames.OpFloat, frames.OpDouble:
				params = append(params, op.Flt)
			case frames.OpRef:
				params = append(params, op.Ref)
			default:
				params = append(params, op.Int)
			}
		}
	}
	if gmeth.NeedsContext {
		params = append(params, fs)
	}

	// Compute the parameter count.
	paramCount := len(params)

	// Form the full method name.
	if tracing {
		infoMsg := fmt.Sprintf("RunGfunction: %s.%s%s, objectRef? %v, operand-count: %d",
			*(stringPool.GetStringPointer(mt.MethClass)),
			*(stringPool.GetStringPointer(mt.MethName)),
			*(stringPool.GetStringPointer(mt.MethType)),
			objRef, paramCount)
		trace.Trace(infoMsg)
		// TODO jvm.LogTraceStack(f)
	}

	// Reverse the parameter order. The last appended will be fetched first.
	if paramCount > 1 {
		slices.Reverse(params)
	}

	// No matter what, ret = the result from the G function.
	var retAny any

	// Call the G function, passing it a pointer to the slice of arguments.
	if paramCount == 0 {
		retAny = gmeth.GFunction(nil)
	} else {
		retAny = gmeth.GFunction(params)
	}

	// What was returned from the G function?
	var threadName string
	switch retAny.(type) {
	case *ghelpers.GErrBlk: // G function error block (bad news)
		errBlk := *retAny.(*ghelpers.GErrBlk)

		if fr.Thread == 1 {
			threadName = "main"
		} else {
			threadName = fmt.Sprintf("%d", fr.Thread)
		}
		var errMsg string
		errMsg = mkGErrMsg(fr, mt, threadName, errBlk.ErrMsg)
		status := exceptions.ThrowEx(errBlk.ExceptionType, errMsg, fr)
		if status != exceptions.Caught {
			return errors.New(errMsg + " " + errBlk.ErrMsg) // applies only if in test
		}

		// if the exception was caught, tell calling function to execute the catching logic
		return CaughtGfunctionException
	case error:
		return retAny

	}

	// No errors.
	// Return int64, float64, *object.Object, or nil.

	// Get method type.
	var expectedCat uint8
	methodType := object.GoStringFromStringPoolIndex(mt.MethType)

	// Must have a right parentheses.
	ix := strings.Index(methodType, ")")
	if ix < 0 {
		errMsg := mkGErrMsg(fr, mt, threadName, "FQN missing \")\"")
		return errors.New(errMsg)
	}

	// Must have a return value after the right parentheses.
	fqnRetType := methodType[ix+1:]
	if len(fqnRetType) < 1 {
		errMsg := mkGErrMsg(fr, mt, threadName, "FQN specifies no return value after \")\"")
		return errors.New(errMsg)
	}

	// Check for a reference (object) or an array encapsulated by an object.
	// If neither is the case, just grab the first character.
	if strings.HasPrefix(fqnRetType, types.Ref) || strings.HasPrefix(fqnRetType, types.Array) {
		expectedCat = frames.OpRef
	} else {
		expectedCat = uint8(rune(fqnRetType[0]))
	}

	// Validate nil value or lack thereof.
	if retAny == nil {
		if expectedCat != frames.OpVoid {
			errMsg := mkGErrMsg(fr, mt, threadName, "nil return value from G function contradicts FQN")
			return errors.New(errMsg)
		}
		return nil
	}

	// Got a non-nil value returned.
	// Make sure that it agrees.
	if expectedCat == frames.OpVoid {
		errMsg := mkGErrMsg(fr, mt, threadName, "non-nil return value from G function contradicts FQN")
		return errors.New(errMsg)
	}

	// Not nil.
	switch expectedCat {
	case frames.OpBool:
		return frames.SetOpBool(retAny.(int64))
	case frames.OpByte:
		switch v := retAny.(type) {
		case int64:
			return frames.SetOpByte(int8(v))
		case int8:
			return frames.SetOpByte(v)
		default:
			errMsg := mkGErrMsg(fr, mt, threadName, fmt.Sprintf("byte return has unexpected Go type %T", retAny))
			return errors.New(errMsg)
		}
	case frames.OpChar: // char
		ch := uint16(retAny.(int64))
		return frames.SetOpChar(ch)
	case frames.OpShort:
		sh := int16(retAny.(int64))
		return frames.SetOpShort(sh)
	case frames.OpInt:
		ii := int32(retAny.(int64))
		return frames.SetOpInt(ii)
	case frames.OpLong:
		return frames.SetOpLong(retAny.(int64))
	case frames.OpFloat:
		flt := float32(retAny.(float64))
		return frames.SetOpFloat(flt)
	case frames.OpDouble:
		return frames.SetOpDouble(retAny.(float64))
	case frames.OpRef:
		return frames.SetOpRef(retAny.(*object.Object))
	default:
		errMsg := mkGErrMsg(fr, mt, threadName, "illegal expected return value spec in FQN")
		return errors.New(errMsg)
	}

}

func mkGErrMsg(fr *frames.Frame, mt classloader.MTentry, threadName string, errMsg string) string {

	if fr.Thread == 0 {
		errMsg = fmt.Sprintf("in main thread, %s reported by G-function: %s.%s%s",
			errMsg,
			*(stringPool.GetStringPointer(mt.MethClass)),
			*(stringPool.GetStringPointer(mt.MethName)),
			*(stringPool.GetStringPointer(mt.MethType)))
	} else {
		errMsg = fmt.Sprintf("in thread %s, %s reported by G-function: %s.%s%s",
			threadName,
			errMsg,
			*(stringPool.GetStringPointer(mt.MethClass)),
			*(stringPool.GetStringPointer(mt.MethName)),
			*(stringPool.GetStringPointer(mt.MethType)))
	}

	return errMsg
}
