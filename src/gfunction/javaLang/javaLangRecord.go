/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaLang

import (
	"container/list"
	"fmt"
	"jacobin/src/classloader"
	"jacobin/src/excNames"
	"jacobin/src/frames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/stringPool"
	"jacobin/src/types"
	"math"
	"sort"
	"strconv"
	"strings"
	"unsafe"
)

func Load_Lang_Record() {

	ghelpers.MethodSignatures["java/lang/Record.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/lang/Record.<init>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  recordInit,
		}

	ghelpers.MethodSignatures["java/lang/Record.equals(Ljava/lang/Object;)Z"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    recordEquals,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/lang/Record.hashCode()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  recordHashCode,
		}

	ghelpers.MethodSignatures["java/lang/Record.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  recordToString,
		}

}

// recordInit implements "java/lang/Record.<init>()V"
// Protected constructor for java.lang.Record.
func recordInit(params []any) any {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "recordInit: missing receiver")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		errMsg := fmt.Sprintf("recordInit: Invalid or null receiver: %T", params[0])
		return ghelpers.GetGErrBlk(excNames.NullPointerException, errMsg)
	}
	return nil
}

// recordEquals implements "java/lang/Record.equals(Ljava/lang/Object;)Z"
// Indicates whether some other object is "equal to" this one.
func recordEquals(params []any) any {
	var fs *list.List
	if len(params) > 0 {
		fs, _ = params[0].(*list.List)
		if fs != nil {
			params = params[1:]
		}
	}
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "recordEquals: missing receiver")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		errMsg := fmt.Sprintf("recordEquals: Invalid or null receiver: %T", params[0])
		return ghelpers.GetGErrBlk(excNames.NullPointerException, errMsg)
	}

	if len(params) < 2 {
		return types.JavaBoolFalse
	}

	other, ok := params[1].(*object.Object)
	if !ok || object.IsNull(other) {
		return types.JavaBoolFalse
	}

	if self == other {
		return types.JavaBoolTrue
	}

	if self.KlassName != other.KlassName {
		return types.JavaBoolFalse
	}

	if len(self.FieldTable) != len(other.FieldTable) {
		return types.JavaBoolFalse
	}

	for k, selfFld := range self.FieldTable {
		otherFld, exists := other.FieldTable[k]
		if !exists {
			return types.JavaBoolFalse
		}
		equal, err := fieldValuesEqual(fs, selfFld.Fvalue, otherFld.Fvalue)
		if err != nil {
			return err
		}
		if !equal {
			return types.JavaBoolFalse
		}
	}

	return types.JavaBoolTrue
}

func fieldValuesEqual(fs *list.List, v1, v2 any) (bool, *ghelpers.GErrBlk) {
	if v1 == nil && v2 == nil {
		return true, nil
	}
	if v1 == nil || v2 == nil {
		return false, nil
	}

	switch val1 := v1.(type) {
	case *object.Object:
		val2, ok := v2.(*object.Object)
		if !ok {
			return false, nil
		}
		if object.IsNull(val1) && object.IsNull(val2) {
			return true, nil
		}
		if object.IsNull(val1) || object.IsNull(val2) {
			return false, nil
		}
		if val1 == val2 {
			return true, nil
		}
		if object.IsStringObject(val1) && object.IsStringObject(val2) {
			return object.GoStringFromStringObject(val1) == object.GoStringFromStringObject(val2), nil
		}
		if equal, err, invoked := recordObjectEquals(fs, val1, val2); invoked {
			if err != nil {
				return false, err
			}
			return equal, nil
		}
		return val1 == val2, nil
	case int64:
		val2, ok := v2.(int64)
		return ok && val1 == val2, nil
	case float64:
		val2, ok := v2.(float64)
		if !ok {
			return false, nil
		}
		return math.Float64bits(val1) == math.Float64bits(val2), nil
	case float32:
		val2, ok := v2.(float32)
		if !ok {
			return false, nil
		}
		return math.Float32bits(val1) == math.Float32bits(val2), nil
	case types.JavaByte:
		val2, ok := v2.(types.JavaByte)
		return ok && val1 == val2, nil
	case string:
		val2, ok := v2.(string)
		return ok && val1 == val2, nil
	case bool:
		val2, ok := v2.(bool)
		return ok && val1 == val2, nil
	case []int64:
		val2, ok := v2.([]int64)
		if !ok || len(val1) != len(val2) {
			return false, nil
		}
		for i := range val1 {
			if val1[i] != val2[i] {
				return false, nil
			}
		}
		return true, nil
	case []types.JavaByte:
		val2, ok := v2.([]types.JavaByte)
		if !ok || len(val1) != len(val2) {
			return false, nil
		}
		for i := range val1 {
			if val1[i] != val2[i] {
				return false, nil
			}
		}
		return true, nil
	case []byte:
		val2, ok := v2.([]byte)
		if !ok || len(val1) != len(val2) {
			return false, nil
		}
		for i := range val1 {
			if val1[i] != val2[i] {
				return false, nil
			}
		}
		return true, nil
	case []*object.Object:
		val2, ok := v2.([]*object.Object)
		if !ok || len(val1) != len(val2) {
			return false, nil
		}
		for i := range val1 {
			equal, err := fieldValuesEqual(fs, val1[i], val2[i])
			if err != nil {
				return false, err
			}
			if !equal {
				return false, nil
			}
		}
		return true, nil
	default:
		return v1 == v2, nil
	}
}

func recordObjectEquals(fs *list.List, left, right *object.Object) (bool, *ghelpers.GErrBlk, bool) {
	const methodName = "equals"
	const methodType = "(Ljava/lang/Object;)Z"
	className := object.GoStringFromStringPoolIndex(left.KlassName)

	for currentClass := className; currentClass != ""; {
		signature := currentClass + "." + methodName + methodType
		if gmeth, ok := ghelpers.MethodSignatures[signature]; ok {
			if gmeth.GFunction == nil || (gmeth.NeedsContext && fs == nil) {
				return false, nil, false
			}
			params := []any{left, right}
			if gmeth.NeedsContext {
				params = append([]any{fs}, params...)
			}
			result := gmeth.GFunction(params)
			if err, ok := result.(*ghelpers.GErrBlk); ok {
				return false, err, true
			}
			return result == types.JavaBoolTrue, nil, true
		}

		mtEntry := classloader.GetMtableEntry(signature)
		if mtEntry.Meth == nil && classloader.MethArea != nil && classloader.MethAreaFetch(currentClass) != nil {
			mtEntry, _ = classloader.FetchMethodAndCP(currentClass, methodName, methodType)
		}
		if mtEntry.Meth != nil {
			if mtEntry.MType == 'G' {
				gmeth, ok := mtEntry.Meth.(ghelpers.GMeth)
				if !ok || gmeth.GFunction == nil || (gmeth.NeedsContext && fs == nil) {
					return false, nil, false
				}
				params := []any{left, right}
				if gmeth.NeedsContext {
					params = append([]any{fs}, params...)
				}
				result := gmeth.GFunction(params)
				if err, ok := result.(*ghelpers.GErrBlk); ok {
					return false, err, true
				}
				return result == types.JavaBoolTrue, nil, true
			}
			if mtEntry.MType == 'J' && fs != nil {
				global := globals.GetGlobalRef()
				front := fs.Front()
				if global == nil || global.FuncRunJavaFromG == nil || front == nil {
					return false, nil, false
				}
				callerFrame, ok := front.Value.(*frames.Frame)
				if !ok || callerFrame == nil {
					return false, nil, false
				}
				callerTOS := callerFrame.TOS
				global.FuncRunJavaFromG(fs, currentClass, methodName, methodType, left, right)
				front = fs.Front()
				if front == nil {
					return false, nil, true
				}
				fr, ok := front.Value.(*frames.Frame)
				if !ok || fr == nil || fr != callerFrame || fr.TOS <= callerTOS || fr.TOS < 0 || fr.TOS >= len(fr.OpStack) {
					return false, nil, true
				}
				result := fr.OpStack[fr.TOS]
				fr.TOS--
				return result.Int == types.JavaBoolTrue, nil, true
			}
			return false, nil, false
		}

		if classloader.MethArea == nil {
			break
		}
		klass := classloader.MethAreaFetch(currentClass)
		if klass == nil || klass.Data == nil || klass.Data.SuperclassIndex == types.InvalidStringIndex {
			break
		}
		currentClass = *stringPool.GetStringPointer(uint32(klass.Data.SuperclassIndex))
	}
	return false, nil, false
}

func recordFieldNames(self *object.Object) []string {
	className := object.GoStringFromStringPoolIndex(self.KlassName)
	var klass *classloader.Klass
	if classloader.MethArea != nil {
		klass = classloader.MethAreaFetch(className)
	}
	if klass != nil && klass.Data != nil {
		for _, attr := range klass.Data.Attributes {
			if classloader.FetchUTF8stringFromCPEntryNumber(&klass.Data.CP, attr.AttrName) != "Record" {
				continue
			}
			if names, ok := parseRecordComponentNames(&klass.Data.CP, attr.AttrContent); ok {
				return names
			}
		}

		fields := make([]string, 0, len(klass.Data.Fields))
		for _, field := range klass.Data.Fields {
			if field.IsStatic {
				continue
			}
			name := field.NameStr
			if name == "" {
				name = classloader.FetchUTF8stringFromCPEntryNumber(&klass.Data.CP, field.Name)
			}
			if name == "" {
				fields = nil
				break
			}
			if _, exists := self.FieldTable[name]; exists {
				fields = append(fields, name)
			}
		}
		if len(fields) > 0 {
			return fields
		}
	}

	keys := make([]string, 0, len(self.FieldTable))
	for key := range self.FieldTable {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func parseRecordComponentNames(cp *classloader.CPool, content []byte) ([]string, bool) {
	if len(content) < 2 {
		return nil, false
	}
	readU2 := func(pos int) uint16 {
		return uint16(content[pos])<<8 | uint16(content[pos+1])
	}
	pos := 0
	componentCount := int(readU2(pos))
	pos += 2
	componentNames := make([]string, 0, componentCount)
	for i := 0; i < componentCount; i++ {
		if pos+6 > len(content) {
			return nil, false
		}
		nameIndex := readU2(pos)
		pos += 2
		descriptorIndex := readU2(pos)
		pos += 2
		attributeCount := int(readU2(pos))
		pos += 2

		name := classloader.FetchUTF8stringFromCPEntryNumber(cp, nameIndex)
		if name == "" || classloader.FetchUTF8stringFromCPEntryNumber(cp, descriptorIndex) == "" {
			return nil, false
		}
		componentNames = append(componentNames, name)

		for j := 0; j < attributeCount; j++ {
			if pos+6 > len(content) {
				return nil, false
			}
			pos += 2 // attribute_name_index
			attributeLength := uint32(content[pos])<<24 | uint32(content[pos+1])<<16 |
				uint32(content[pos+2])<<8 | uint32(content[pos+3])
			pos += 4
			if uint64(attributeLength) > uint64(len(content)-pos) {
				return nil, false
			}
			pos += int(attributeLength)
		}
	}
	return componentNames, pos == len(content)
}

// recordHashCode implements "java/lang/Record.hashCode()I"
// Returns a hash code value for the record based on its components.
func recordHashCode(params []any) any {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "recordHashCode: missing receiver")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		errMsg := fmt.Sprintf("recordHashCode: Invalid or null receiver: %T", params[0])
		return ghelpers.GetGErrBlk(excNames.NullPointerException, errMsg)
	}

	keys := recordFieldNames(self)

	var result int32 = 1
	for _, k := range keys {
		fld := self.FieldTable[k]
		fHash := computeFieldHashCode(fld)
		result = 31*result + fHash
	}

	return int64(result)
}

func computeFieldHashCode(fld object.Field) int32 {
	if fld.Fvalue == nil {
		return 0
	}
	if fld.Ftype == types.Bool || fld.Ftype == "Z" {
		if v, ok := fld.Fvalue.(int64); ok {
			if v == types.JavaBoolTrue {
				return 1231
			}
			return 1237
		}
	}
	switch v := fld.Fvalue.(type) {
	case *object.Object:
		if object.IsNull(v) {
			return 0
		}
		if object.IsStringObject(v) {
			return computeStringHashCode(object.GoStringFromStringObject(v))
		}
		ptr := uintptr(unsafe.Pointer(v))
		return int32(ptr ^ (ptr >> 32))
	case int64:
		return int32(v ^ (v >> 32))
	case float64:
		bits := math.Float64bits(v)
		return int32(bits ^ (bits >> 32))
	case float32:
		return int32(math.Float32bits(v))
	case types.JavaByte:
		return int32(v)
	case string:
		return computeStringHashCode(v)
	case bool:
		if v {
			return 1231
		}
		return 1237
	case []int64:
		var h int32 = 1
		for _, elem := range v {
			h = 31*h + int32(elem^(elem>>32))
		}
		return h
	case []types.JavaByte:
		var h int32 = 1
		for _, elem := range v {
			h = 31*h + int32(elem)
		}
		return h
	case []byte:
		var h int32 = 1
		for _, elem := range v {
			h = 31*h + int32(elem)
		}
		return h
	default:
		return 0
	}
}

func computeStringHashCode(s string) int32 {
	var h int32
	for i := 0; i < len(s); i++ {
		h = 31*h + int32(s[i])
	}
	return h
}

// recordToString implements "java/lang/Record.toString()Ljava/lang/String;"
// Returns a string representation of the record and its components.
func recordToString(params []any) any {
	if len(params) == 0 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "recordToString: missing receiver")
	}
	self, ok := params[0].(*object.Object)
	if !ok || object.IsNull(self) {
		errMsg := fmt.Sprintf("recordToString: Invalid or null receiver: %T", params[0])
		return ghelpers.GetGErrBlk(excNames.NullPointerException, errMsg)
	}

	className := object.GoStringFromStringPoolIndex(self.KlassName)
	simpleName := getSimpleClassName(className)

	keys := recordFieldNames(self)

	var parts []string
	for _, k := range keys {
		fld := self.FieldTable[k]
		parts = append(parts, fmt.Sprintf("%s=%s", k, formatFieldValue(fld)))
	}

	str := fmt.Sprintf("%s[%s]", simpleName, strings.Join(parts, ", "))
	return object.StringObjectFromGoString(str)
}

func getSimpleClassName(className string) string {
	if idx := strings.LastIndex(className, "/"); idx >= 0 {
		className = className[idx+1:]
	}
	if idx := strings.LastIndex(className, "."); idx >= 0 {
		className = className[idx+1:]
	}
	return className
}

func formatFieldValue(fld object.Field) string {
	if fld.Fvalue == nil {
		return "null"
	}
	if fld.Ftype == types.Bool || fld.Ftype == "Z" {
		if v, ok := fld.Fvalue.(int64); ok {
			if v == types.JavaBoolTrue {
				return "true"
			}
			return "false"
		}
	}
	if fld.Ftype == types.Char || fld.Ftype == "C" {
		if v, ok := fld.Fvalue.(int64); ok {
			return string(rune(v))
		}
	}
	switch v := fld.Fvalue.(type) {
	case *object.Object:
		if object.IsNull(v) {
			return "null"
		}
		if object.IsStringObject(v) {
			return object.GoStringFromStringObject(v)
		}
		return object.StringifyAnythingGo(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case float64:
		return ghelpers.JavaFloatingPointToString(v, 64)
	case float32:
		return ghelpers.JavaFloatingPointToString(float64(v), 32)
	case types.JavaByte:
		return strconv.Itoa(int(v))
	case string:
		return v
	case bool:
		if v {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprintf("%v", v)
	}
}
