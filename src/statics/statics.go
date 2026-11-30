/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2023 by Andrew Binstock. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)
 */

package statics

import (
	"errors"
	"fmt"
	"jacobin/src/excNames"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
	"os"
	"runtime/debug"
	"strings"
	"sync"
)

// Statics is a fast-lookup map of static variables and functions. The int64 value
// contains the index into the statics array where the entry is stored.
// Statics are placed into this map only when they are first referenced and resolved.
//
// Protocol:
// ---------
// Writers: Lock; defer Unlock immediately following Lock
// Readers: RLock; defer RUnlock immediately following RLock
var Statics = make(map[string]Static)
var staticsMutex = sync.RWMutex{}

// Static contains all the various items needed for a static variable or function.
type Static struct {
	Type string // see the possible returns in types/javatypes.go
	// the kind of entity we're dealing with. Can be:
	// B	byte signed byte (includes booleans)
	// C	char	Unicode character code point (UTF-16)
	// D	double
	// F	float
	// I	int	integer
	// J	long integer
	// LClassName;	reference to an instance of an object of class ClassName
	// S	signed short int
	// Z	boolean
	// [x   array of x, where x is any primitive or a reference
	//
	// plus (Jacobin implementation-specific):
	// G   native method (that is, one written in Go)
	// T   string (ptr to an object, but facilitates processing knowing it's a string)
	// GS  Go I/O stream (os.Stdin, os.Stdout, os.Stderr)

	Value any
}

// AddStatic adds or replaces a static field to the Statics table using a mutex
// name: className.fieldName
// Returns nil if successful, otherwise an error.
func AddStatic(name string, s Static) error {
	if name == "" {
		errMsg := fmt.Sprintf("AddStatic: Attempting to add static entry with a nil name, type=%s, value=%v", s.Type, s.Value)
		globals.GetGlobalRef().FuncThrowException(excNames.InvalidTypeException, errMsg)
		return errors.New(errMsg)
	}

	staticsMutex.Lock()
	Statics[name] = s
	staticsMutex.Unlock()

	return nil
}

// AddStaticIfAbsent adds a static field to the Statics table if and only if the field is a new entry.
// Existing entries are not replaced like in function AddStatic.
// This function prevents a late thread from overwriting a live static variable with an initial value.
// name: className.fieldName
// Returns true if the entry was added, false if it already existed.
func AddStaticIfAbsent(name string, s Static) bool {
	staticsMutex.Lock()
	defer staticsMutex.Unlock()
	if _, ok := Statics[name]; ok {
		return false
	}
	Statics[name] = s
	return true
}

// PreloadStatics preloads static fields from java.lang.String and other
// immediately necessary statics. It's called in jvmStart.go
func PreloadStatics() {
	LoadProgramStatics()
	// java.lang.*
	LoadStaticsByte()
	LoadStaticsCharacter()
	LoadStaticsDouble()
	LoadStaticsFloat()
	LoadStaticsInteger()
	LoadStaticsLong()
	LoadStaticsMath()
	LoadStaticsShort()
	LoadStaticsStrictMath()
	LoadStaticsString()

	// statics for java/lang/Thread are in javaLangThread.go as part of threadClinit()
}

// LoadProgramStatics loads static fields that the JVM expects to have
// loaded as execution begins.
func LoadProgramStatics() {
	var err error

	// Sort out assertions.
	if globals.GetGlobalRef().StrictJDK {
		// No idea why assertions are disabled in Hotspot!!
		err = AddStatic("main.$assertionsDisabled", Static{Type: types.Int, Value: types.JavaBoolTrue})
	} else {
		// Default: allow assertions
		err = AddStatic("main.$assertionsDisabled", Static{Type: types.Int, Value: types.JavaBoolFalse})
	}
	if err != nil {
		panic(err)
	}

	// Add System in, out, and err to statics.
	obj := object.MakeOneFieldObject(types.ClassNameFileInputStream, "value", types.FileHandle, os.Stdin)
	err = AddStatic("java/lang/System.in", Static{Type: types.Ref, Value: obj})
	if err != nil {
		panic(err)
	}
	obj = object.MakeOneFieldObject(types.ClassNamePrintStream, "value", types.FileHandle, os.Stdout)
	err = AddStatic("java/lang/System.out", Static{Type: types.Ref, Value: obj})
	if err != nil {
		panic(err)
	}
	obj = object.MakeOneFieldObject(types.ClassNamePrintStream, "value", types.FileHandle, os.Stderr)
	err = AddStatic("java/lang/System.err", Static{Type: types.Ref, Value: obj})
	if err != nil {
		panic(err)
	}

}

// LoadStaticsString - loads the statics from java/lang/String directly
// into the Statics table as part of the setup operations of Jacobin.
// This is done primarily for speed.
func LoadStaticsString() {
	_ = AddStatic("java/lang/String.COMPACT_STRINGS",
		Static{Type: types.Bool, Value: true})
	_ = AddStatic("java/lang/String.UTF16",
		Static{Type: types.Byte, Value: int64(1)})
	_ = AddStatic("java/lang/String.LATIN1",
		Static{Type: types.Byte, Value: int64(0)})
	_ = AddStatic("sun/nio/cs/UTF_8.INSTANCE",
		Static{Type: types.Ref, Value: nil})
	_ = AddStatic("sun/nio/cs/.ISO_8859_1.INSTANCE",
		Static{Type: types.Ref, Value: nil})
	_ = AddStatic("sun/nio/cs/.US_ASCII.INSTANCE",
		Static{Type: types.Ref, Value: nil})
	_ = AddStatic("java/nio/charset/CodingErrorAction.REPLACE",
		Static{Type: types.Ref, Value: nil})
	_ = AddStatic("java/lang/String.serialPersistentFields",
		Static{Type: types.Ref, Value: nil})
	// The next entry points to a comparator. It might be useful to fill in later.
	_ = AddStatic("java/lang/String.CASE_INSENSITIVE_ORDER",
		Static{Type: types.Ref, Value: nil})
}

// GetStaticValue - Given the class name and field name,
// return the field contents.
// If successful, return the field value and a nil error;
// Else (error), return errors.New(errMsg).
func GetStaticValue(className string, fieldName string) any {
	staticName := className + "." + fieldName

	staticsMutex.RLock()
	prevLoaded, ok := Statics[staticName]
	staticsMutex.RUnlock()

	if !ok {
		glob := globals.GetGlobalRef()
		glob.ErrorGoStack = string(debug.Stack())
		errMsg := fmt.Sprintf("GetStaticValue: could not find static: %s", staticName)
		glob.FuncThrowException(excNames.InvalidTypeException, errMsg)
		return errors.New(errMsg)
	}

	return NormalizeForStack(prevLoaded.Value)
}

// QueryStatic - retrieve a static value.
// Returns the value (if present) and a boolean indicating whether the value was found.
func QueryStatic(className string, fieldName string) (Static, bool) {

	staticsMutex.RLock()
	defer staticsMutex.RUnlock()

	stentry, ok := Statics[className+"."+fieldName]
	if !ok {
		return stentry, false // not present
	}
	return stentry, true
}

const SelectAll = int64(1)
const SelectClass = int64(2)
const SelectUser = int64(3)

// DumpStatics dumps the contents of the statics table in sorted order to stderr
func DumpStatics(from string, selection int64, className string) {
	staticsMutex.RLock()
	defer staticsMutex.RUnlock()
	_, _ = fmt.Fprintf(os.Stderr, "\n===== DumpStatics BEGIN, from=\"%s\", selection=%d, className=\"%s\"\n",
		from, selection, className)

	if selection == SelectClass && len(className) < 1 {
		_, _ = fmt.Fprintln(os.Stderr, "ERROR, no class name specified!\n===== DumpStatics END")
		return
	}

	// Create a slice of keys.
	keys := make([]string, 0, len(Statics))
	for key := range Statics {
		keys = append(keys, key)
	}

	// Sort the keys, case-insensitive.
	globals.SortCaseInsensitive(&keys)

	// Process the key slice, depending on selection value.
	var value string
	for _, key := range keys {
		st := Statics[key]

		// Filter switch.
		switch selection {
		case SelectClass:
			left := strings.Split(key, ".")
			if left[0] != className {
				continue
			}
		case SelectUser:
			if strings.HasPrefix(key, "java/") || strings.HasPrefix(key, "jdk/") ||
				strings.HasPrefix(key, "javax/") || strings.HasPrefix(key, "sun") {
				continue
			}
		case SelectAll: // passthrough: nothing here to filter
		default:
			_, _ = fmt.Fprintf(os.Stderr, "ERROR, illegal selection specified: %d!\n===== DumpStatics END", selection)
			return
		}

		// due to circular dependence on object, we can't test directly for object.Null, so we do this.
		if (strings.HasPrefix(st.Type, "L") || strings.HasPrefix(st.Type, "[")) && st.Value == nil {
			value = "<null>"
		} else {
			switch st.Type {
			case types.Bool:
				switch st.Value.(type) {
				case bool:
					if st.Value.(bool) {
						value = "true"
					} else {
						value = "false"
					}
				default:
					if st.Value.(int64) == 1 {
						value = "true"
					} else {
						value = "false"
					}
				}
			case types.Byte:
				value = fmt.Sprintf("0x%02x", st.Value)
			case types.Char, types.Rune:
				value = fmt.Sprintf("'%c'", st.Value)
			case "Ljava/lang/String;":
				// TODO: Avoiding a circularity issue between packages statics and object. What a pity!
				value = fmt.Sprintf("%v", st.Value)
			default:
				value = fmt.Sprintf("%v", st.Value)
			}

		}

		// Prefix name with statics designation (X).
		if strings.HasPrefix(st.Type, "X") {
			st.Type = st.Type[1:] // remove X type prefix, which says field is static
		}

		// Print it.
		_, _ = fmt.Fprintf(os.Stderr, "%-40s   %s %s\n", key, st.Type, value)
	}
	_, _ = fmt.Fprintln(os.Stderr, "===== DumpStatics END")
}

// NormalizeForStack converts a static field's stored value into the widened
// form expected on the operand stack / by callers like GetStaticValue.
// bool, byte, JavaByte, int32, and int are all normalized to int64; every
// other type (float64, *object.Object, etc.) is returned unchanged.
func NormalizeForStack(v any) any {
	switch t := v.(type) {
	case bool:
		return types.ConvertGoBoolToJavaBool(t)
	case byte:
		return int64(t)
	case types.JavaByte:
		return int64(t)
	case int32:
		return int64(t)
	case int:
		return int64(t)
	default:
		return v
	}
}
