/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2021-25 by Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)
 */

package classloader

import (
	"errors"
	"fmt"
	"jacobin/src/globals"
	"jacobin/src/stringPool"
	"jacobin/src/trace"
	"jacobin/src/types"
	"os"
	"sort"
	"sync"
	"time"
)

// MethArea contains all the loaded classes. Key is the class name in java/lang/Object format.
var MethArea *sync.Map
var methAreaSize = 0
var MethAreaMutex sync.RWMutex // All additions or updates to MethArea map come through this mutex

// InitMethodArea initializes MethArea (the method area table of loaded classes),
// initializes the counter of classes, and preloads the synthetic array classes.
func InitMethodArea() {
	MethAreaMutex.Lock()
	ma := sync.Map{}
	MethArea = &ma
	methAreaSize = 0
	MethAreaMutex.Unlock()

	// preload the synthetic classes for arrays
	MethAreaPreload()
}

// MethAreaPreload preloads the synthetic entries for array types and the dummy classes
// for primitives into the method area
func MethAreaPreload() {
	emptyKlass := Klass{
		Status: 'N', // N = instantiated
		Loader: "bootstrap",
		Data: &ClData{
			// Superclass: types.ObjectClassName,
			SuperclassIndex: stringPool.GetStringIndex(types.PtrToJavaLangObject)}, // empty class info
	}

	classesToPreload := []string{
		types.BoolArray,
		types.JavaByteArray,
		types.DoubleArray,
		types.FloatArray,
		types.IntArray,
		types.LongArray,
		types.RefArray,
		types.RuneArray,
		types.ObjectClassName,
	}

	for _, x := range classesToPreload {
		k := emptyKlass
		k.Data.Name = x
		k.Data.NameIndex = stringPool.GetStringIndex(&x)
		MethAreaInsert(x, &emptyKlass)
	}

	MethAreaPreloadPrimitives()
}

// MethAreaPreloadPrimitives creates barebones Klass structures for the 9 Java primitive types
// (including void) and inserts them into the Method Area.
func MethAreaPreloadPrimitives() {
	primitives := []string{
		"byte", "short", "int", "long",
		"float", "double", "char", "boolean", "void",
	}

	for _, primName := range primitives {
		// 1. Create the barebones Klass metadata
		k := &Klass{
			Status: 'N', // N = instantiated/ready
			Loader: "bootstrap",
			Data: &ClData{
				Name:            primName,
				NameIndex:       stringPool.GetStringIndex(&primName),
				SuperclassIndex: types.InvalidStringIndex, // Primitives have no superclass
			},
		}

		// 2. Create the java/lang/Class mirror object
		// Note: object.MakeJlcObject sets the KlassName to "java/lang/Class"
		// and adds the $klass and $statics hidden fields.
		classObj := MakeJlcObject(primName)

		// 3. Link them together
		k.Data.ClassObject = classObj

		// Update the hidden $klass field in the object to point back to the metadata
		klassField := classObj.FieldTable["$klass"]
		klassField.Fvalue = k.Data
		classObj.FieldTable["$klass"] = klassField

		// 4. Insert into the Method Area
		MethAreaInsert(primName, k)
	}
}

// MethAreaFetch retrieves a pointer to a loaded class from the method area.
// In the event the class is not present there, the function returns nil.
func MethAreaFetch(key string) *Klass {
	if len(key) < 1 {
		trace.Error("MethAreaFetch: empty key argument at entry so returned nil")
		return nil
	}
	MethAreaMutex.RLock()
	v, ok := MethArea.Load(key)
	MethAreaMutex.RUnlock()
	if !ok || v == nil {
		return nil
	}
	return v.(*Klass)
}

// MethAreaInsert adds a class to the method area, using a pointer to the parsed class.
func MethAreaInsert(name string, klass *Klass) {
	if len(name) < 1 {
		trace.Error("MethAreaInsert: empty key argument at entry so nothing done")
		return
	}
	MethAreaMutex.Lock()
	MethArea.Store(name, klass)
	methAreaSize++
	MethAreaMutex.Unlock()

	if globals.TraceClass {
		if klass.Status == 'F' || klass.Status == 'V' || klass.Status == 'L' {
			trace.Trace("Method area insert: " + klass.Data.Name + ", loader: " + klass.Loader)
		}
	}
}

// MethAreaUpdate updates a class to the method area, using a pointer to the parsed class.
// This is the same as MethAreaInsert, but it does not increment the size counter.
func MethAreaUpdate(name string, klass *Klass) {
	if len(name) < 1 {
		trace.Error("MethAreaUpdate: empty key argument at entry so nothing done")
		return
	}
	MethAreaMutex.Lock()
	MethArea.Store(name, klass)
	MethAreaMutex.Unlock()

	if globals.TraceClass {
		trace.Trace("Method area update: " + klass.Data.Name + ", loader: " + klass.Loader)
	}
}

// MethAreaSize returns the number of entries in MethArea. Because the golang's sync.Map
// does not have a len() function, we need to track our additions with a counter, which is
// returned here.
func MethAreaSize() int {
	MethAreaMutex.RLock()
	size := methAreaSize
	MethAreaMutex.RUnlock()
	return size
}

// MethAreaDelete deletes an entry in the method area
// **at present, it is used only in testing **
func MethAreaDelete(key string) {
	if MethAreaFetch(key) != nil {
		MethAreaMutex.Lock()
		MethArea.Delete(key)
		methAreaSize--
		MethAreaMutex.Unlock()
	} else {
		trace.Error("MethAreaDelete: MethAreaFetch returned nil so nothing done")
	}
}

// Wait for klass.Status to no longer be 'I' (I = initializing)
// TODO: must be a better way to do this!
func WaitForClassStatus(className string) error {
	klass := MethAreaFetch(className)
	if klass == nil { // class not there yet
		time.Sleep(globals.SleepMsecs * time.Millisecond) // sleep awhile
		klass = MethAreaFetch(className)
		if klass == nil {
			errMsg := fmt.Sprintf("WaitClassStatus: Timeout waiting for class %s to load", className)
			return errors.New(errMsg)
		}
	}
	if klass.Status == 'I' { // class is being initialized by a loader, so wait
		time.Sleep(globals.SleepMsecs * time.Millisecond) // sleep awhile
		klass = MethAreaFetch(className)
		if klass.Status == 'I' {
			errMsg := fmt.Sprintf("WaitClassStatus: Timeout waiting for class %s to be initialized", className)
			return errors.New(errMsg)
		}
	}
	return nil
}

// MethAreaDump dumps the contents of the method area in a sorted list to stderr
// used only for testing/debugging
func MethAreaDump() {
	var entries []string

	MethArea.Range(func(key, value interface{}) bool {
		entries = append(entries, key.(string))
		return true
	})
	sort.Strings(entries)
	fmt.Fprintln(os.Stderr, "---- start of method area dump ----")
	for _, str := range entries {
		fmt.Fprintln(os.Stderr, str)
	}
	fmt.Fprintln(os.Stderr, "---- end of method area dump ----")
}
