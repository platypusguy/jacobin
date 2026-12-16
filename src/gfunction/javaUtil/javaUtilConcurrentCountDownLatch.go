/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaUtil

import (
	"container/list"
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/frames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"strings"
	"sync"
	"time"
	"unsafe"
)

type countDownLatchState struct {
	mu    sync.Mutex
	count int64
	done  chan struct{}
}

// Load_Util_Concurrent_CountDownLatch registers all java.util.concurrent.CountDownLatch methods.
func Load_Util_Concurrent_CountDownLatch() {
	ghelpers.MethodSignatures["java/util/concurrent/CountDownLatch.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/util/concurrent/CountDownLatch.<init>(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  countDownLatchInit,
		}

	ghelpers.MethodSignatures["java/util/concurrent/CountDownLatch.await()V"] =
		ghelpers.GMeth{
			ParamSlots:   0,
			NeedsContext: true,
			GFunction:    countDownLatchAwait,
		}

	ghelpers.MethodSignatures["java/util/concurrent/CountDownLatch.await(JLjava/util/concurrent/TimeUnit;)Z"] =
		ghelpers.GMeth{
			ParamSlots:   2,
			NeedsContext: true,
			GFunction:    countDownLatchAwaitTimeout,
		}

	ghelpers.MethodSignatures["java/util/concurrent/CountDownLatch.countDown()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  countDownLatchCountDown,
		}

	ghelpers.MethodSignatures["java/util/concurrent/CountDownLatch.getCount()J"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  countDownLatchGetCount,
		}

	ghelpers.MethodSignatures["java/util/concurrent/CountDownLatch.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  countDownLatchToString,
		}
}

func getCountDownLatchState(self *object.Object) (*countDownLatchState, interface{}) {
	if self == nil || object.IsNull(self) {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "getCountDownLatchState: CountDownLatch is null")
	}
	self.ThMutex.RLock()
	defer self.ThMutex.RUnlock()
	field, exists := self.FieldTable["state"]
	if !exists {
		return nil, ghelpers.GetGErrBlk(excNames.NullPointerException, "getCountDownLatchState: CountDownLatch not initialized")
	}
	state, ok := field.Fvalue.(*countDownLatchState)
	if !ok || state == nil {
		return nil, ghelpers.GetGErrBlk(excNames.VirtualMachineError, "getCountDownLatchState: Invalid CountDownLatch storage")
	}
	return state, nil
}

func extractCurrentThread(fs *list.List) *object.Object {
	if fs == nil || fs.Front() == nil {
		return nil
	}
	fr, ok := fs.Front().Value.(*frames.Frame)
	if !ok || fr == nil {
		return nil
	}
	gr := globals.GetGlobalRef()
	gr.ThreadLock.RLock()
	defer gr.ThreadLock.RUnlock()
	if th, exists := gr.Threads[fr.Thread]; exists && th != nil {
		thObj, _ := th.(*object.Object)
		return thObj
	}
	return nil
}

func countDownLatchInit(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CountDownLatch.<init>: null parameters")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CountDownLatch.<init>: self is null")
	}
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CountDownLatch.<init>: missing count parameter")
	}
	rawCount, ok := ghelpers.GetInt64Val(params[1])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CountDownLatch.<init>: invalid count parameter")
	}
	count := int64(int32(rawCount))
	if count < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "count < 0")
	}

	done := make(chan struct{})
	if count == 0 {
		close(done)
	}
	state := &countDownLatchState{
		count: count,
		done:  done,
	}

	self.ThMutex.Lock()
	defer self.ThMutex.Unlock()
	self.FieldTable["state"] = object.Field{Ftype: types.Ref, Fvalue: state}
	return nil
}

func countDownLatchAwait(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CountDownLatch.await: null parameters")
	}

	var self *object.Object
	var currentThread *object.Object

	if fs, ok := params[0].(*list.List); ok {
		// NeedsContext=true: params = [fs, self]
		if len(params) < 2 {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "CountDownLatch.await: missing self object")
		}
		var isObj bool
		self, isObj = params[1].(*object.Object)
		if !isObj || object.IsNull(self) {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "CountDownLatch.await: null self object")
		}
		currentThread = extractCurrentThread(fs)
	} else if obj, ok := params[0].(*object.Object); ok {
		self = obj
		if len(params) > 1 {
			currentThread, _ = params[1].(*object.Object)
		}
	} else {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CountDownLatch.await: invalid parameters")
	}

	state, err := getCountDownLatchState(self)
	if err != nil {
		return err
	}

	if isThreadInterrupted(currentThread) {
		clearThreadInterrupted(currentThread)
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "CountDownLatch.await: thread interrupted")
	}

	// Fast path: latch already at zero.
	select {
	case <-state.done:
		return nil
	default:
	}

	if currentThread == nil || object.IsNull(currentThread) {
		<-state.done
		return nil
	}

	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-state.done:
			return nil
		case <-ticker.C:
			if isThreadInterrupted(currentThread) {
				clearThreadInterrupted(currentThread)
				return ghelpers.GetGErrBlk(excNames.InterruptedException, "CountDownLatch.await: thread interrupted while waiting")
			}
		}
	}
}

func countDownLatchAwaitTimeout(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CountDownLatch.await: null parameters")
	}

	var self *object.Object
	var currentThread *object.Object
	var args []interface{}

	if fs, ok := params[0].(*list.List); ok {
		// NeedsContext=true: params = [fs, self, timeout, unit]
		if len(params) < 4 {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CountDownLatch.await: insufficient parameters")
		}
		var isObj bool
		self, isObj = params[1].(*object.Object)
		if !isObj || object.IsNull(self) {
			return ghelpers.GetGErrBlk(excNames.NullPointerException, "CountDownLatch.await: null self object")
		}
		currentThread = extractCurrentThread(fs)
		args = params[2:]
	} else if obj, ok := params[0].(*object.Object); ok {
		// Direct call: params = [self, timeout, unit, (optional) currentThread]
		if len(params) < 3 {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CountDownLatch.await: insufficient parameters")
		}
		self = obj
		args = params[1:]
		if len(args) > 2 {
			currentThread, _ = args[2].(*object.Object)
		}
	} else {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CountDownLatch.await: invalid parameters")
	}

	state, err := getCountDownLatchState(self)
	if err != nil {
		return err
	}

	timeout, ok := ghelpers.GetInt64Val(args[0])
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "CountDownLatch.await: invalid timeout")
	}

	unitName, _, gerr := parseTimeUnit(args[1])
	if gerr != nil {
		return gerr
	}

	if isThreadInterrupted(currentThread) {
		clearThreadInterrupted(currentThread)
		return ghelpers.GetGErrBlk(excNames.InterruptedException, "CountDownLatch.await: thread interrupted")
	}

	// Fast path: latch already at zero.
	select {
	case <-state.done:
		return types.JavaBoolTrue
	default:
	}

	if timeout <= 0 {
		return types.JavaBoolFalse
	}

	nanos := ConvertTimeUnit(timeout, unitName, NANOSECONDS)
	if nanos <= 0 {
		return types.JavaBoolFalse
	}

	timer := time.NewTimer(time.Duration(nanos))
	defer timer.Stop()

	if currentThread == nil || object.IsNull(currentThread) {
		select {
		case <-state.done:
			return types.JavaBoolTrue
		case <-timer.C:
			select {
			case <-state.done:
				return types.JavaBoolTrue
			default:
				return types.JavaBoolFalse
			}
		}
	}

	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-state.done:
			return types.JavaBoolTrue
		case <-timer.C:
			select {
			case <-state.done:
				return types.JavaBoolTrue
			default:
				return types.JavaBoolFalse
			}
		case <-ticker.C:
			if isThreadInterrupted(currentThread) {
				clearThreadInterrupted(currentThread)
				return ghelpers.GetGErrBlk(excNames.InterruptedException, "CountDownLatch.await: thread interrupted while waiting")
			}
		}
	}
}

func countDownLatchCountDown(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CountDownLatch.countDown: null parameters")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CountDownLatch.countDown: null self object")
	}
	state, err := getCountDownLatchState(self)
	if err != nil {
		return err
	}

	state.mu.Lock()
	if state.count > 0 {
		state.count--
		if state.count == 0 {
			close(state.done)
		}
	}
	state.mu.Unlock()
	return nil
}

func countDownLatchGetCount(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CountDownLatch.getCount: null parameters")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CountDownLatch.getCount: null self object")
	}
	state, err := getCountDownLatchState(self)
	if err != nil {
		return err
	}

	state.mu.Lock()
	c := state.count
	state.mu.Unlock()
	return c
}

func countDownLatchToString(params []interface{}) interface{} {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CountDownLatch.toString: null parameters")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "CountDownLatch.toString: null self object")
	}
	state, err := getCountDownLatchState(self)
	if err != nil {
		return err
	}

	state.mu.Lock()
	c := state.count
	state.mu.Unlock()

	className := "java.util.concurrent.CountDownLatch"
	if self.KlassName != types.InvalidStringIndex {
		if kn := object.GoStringFromStringPoolIndex(self.KlassName); kn != "" {
			className = strings.ReplaceAll(kn, "/", ".")
		}
	}
	ptr := uintptr(unsafe.Pointer(self))
	hash := uint32(ptr ^ (ptr >> 32))
	str := fmt.Sprintf("%s@%x[Count = %d]", className, hash, c)
	return object.StringObjectFromGoString(str)
}
