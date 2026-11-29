/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaUtil

import (
	"container/list"
	"jacobin/src/classloader"
	"jacobin/src/frames"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"testing"
)

func TestLoggingInvokeUserJavaMethodTypedOperandResults(t *testing.T) {
	globals.InitGlobals("test")

	className := "example/LoggingCallback"
	methodName := "callback"
	methodType := "(Ljava/lang/Object;)Ljava/lang/Object;"
	signature := className + "." + methodName + methodType
	previousMethod := classloader.GetMtableEntry(signature)
	classloader.AddEntry(&classloader.MTable, signature, classloader.MTentry{
		Meth:  classloader.JmEntry{},
		MType: 'J',
	})
	t.Cleanup(func() {
		if previousMethod.Meth != nil {
			classloader.AddEntry(&classloader.MTable, signature, previousMethod)
			return
		}
		classloader.MTmutex.Lock()
		delete(classloader.MTable, signature)
		classloader.MTmutex.Unlock()
	})

	global := globals.GetGlobalRef()
	previousRunJavaFromG := global.FuncRunJavaFromG
	t.Cleanup(func() { global.FuncRunJavaFromG = previousRunJavaFromG })

	classNameValue := className
	callback := object.MakeEmptyObjectWithClassName(&classNameValue)
	argument := object.MakeEmptyObject()
	resultObject := object.MakeEmptyObject()
	replacement := frames.CreateFrame(2)
	replacement.OpStack[0] = frames.SetOpLong(456)
	replacement.TOS = 0

	tests := []struct {
		name              string
		result            frames.Operand
		pushResult        bool
		replaceFrame      bool
		removeFrame       bool
		disableDispatcher bool
		expected          interface{}
		expectedInvoked   bool
		expectedCallerTOS int
	}{
		{name: "boolean_operand", result: frames.SetOpBool(types.JavaBoolTrue), pushResult: true, expected: types.JavaBoolTrue, expectedInvoked: true, expectedCallerTOS: 0},
		{name: "integer_boolean_operand", result: frames.SetOpInt(1), pushResult: true, expected: int64(1), expectedInvoked: true, expectedCallerTOS: 0},
		{name: "integer_operand", result: frames.SetOpLong(-123), pushResult: true, expected: int64(-123), expectedInvoked: true, expectedCallerTOS: 0},
		{name: "float_operand", result: frames.SetOpFloat(1.25), pushResult: true, expected: float64(1.25), expectedInvoked: true, expectedCallerTOS: 0},
		{name: "double_operand", result: frames.SetOpDouble(-2.5), pushResult: true, expected: float64(-2.5), expectedInvoked: true, expectedCallerTOS: 0},
		{name: "reference_operand", result: frames.SetOpRef(resultObject), pushResult: true, expected: resultObject, expectedInvoked: true, expectedCallerTOS: 0},
		{name: "null_reference_operand", result: frames.SetOpRef(object.Null), pushResult: true, expected: object.Null, expectedInvoked: true, expectedCallerTOS: 0},
		{name: "no_new_result_preserves_stack", expectedInvoked: true, expectedCallerTOS: 0},
		{name: "replacement_frame_is_not_consumed", replaceFrame: true, expectedInvoked: true, expectedCallerTOS: 0},
		{name: "removed_frame_is_safe", removeFrame: true, expectedInvoked: true, expectedCallerTOS: -1},
		{name: "missing_dispatcher_does_not_invoke", disableDispatcher: true, expectedCallerTOS: 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			caller := frames.CreateFrame(4)
			caller.OpStack[0] = frames.SetOpLong(123)
			caller.TOS = 0
			stack := list.New()
			stack.PushFront(caller)

			global.FuncRunJavaFromG = func(fs *list.List, gotClass, gotMethod, gotType string, args ...interface{}) {
				if gotClass != className || gotMethod != methodName || gotType != methodType {
					t.Errorf("unexpected callback target %s.%s%s", gotClass, gotMethod, gotType)
				}
				if len(args) != 2 || args[0] != callback || args[1] != argument {
					t.Errorf("expected receiver then argument, got %#v", args)
				}
				if tc.removeFrame {
					fs.Remove(fs.Front())
					return
				}
				if tc.replaceFrame {
					fs.Remove(fs.Front())
					fs.PushFront(replacement)
					return
				}
				if tc.pushResult {
					frame := fs.Front().Value.(*frames.Frame)
					frame.TOS++
					frame.OpStack[frame.TOS] = tc.result
				}
			}
			if tc.disableDispatcher {
				global.FuncRunJavaFromG = nil
			}

			got, invoked := loggingInvokeUserJavaMethod(stack, callback, methodName, methodType, argument)
			if invoked != tc.expectedInvoked {
				t.Errorf("expected invoked=%t, got %t", tc.expectedInvoked, invoked)
			}
			if got != tc.expected {
				t.Errorf("expected callback result %#v (%T), got %#v (%T)", tc.expected, tc.expected, got, got)
			}

			if tc.removeFrame {
				if stack.Len() != 0 {
					t.Fatalf("expected callback to remove the caller frame, found %d frame(s)", stack.Len())
				}
				return
			}
			if tc.replaceFrame {
				if stack.Front().Value != replacement {
					t.Fatalf("expected replacement frame at top of stack, got %T", stack.Front().Value)
				}
				if replacement.TOS != 0 || replacement.OpStack[0] != frames.SetOpLong(456) {
					t.Errorf("replacement frame was modified: TOS=%d operand=%#v", replacement.TOS, replacement.OpStack[0])
				}
				return
			}
			if caller.TOS != tc.expectedCallerTOS {
				t.Errorf("expected caller TOS %d, got %d", tc.expectedCallerTOS, caller.TOS)
			}
			if caller.OpStack[0] != frames.SetOpLong(123) {
				t.Errorf("expected retained caller operand %#v, got %#v", frames.SetOpLong(123), caller.OpStack[0])
			}
		})
	}
}
