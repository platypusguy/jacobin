/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2023 by  the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaUtil

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/stringPool"
	"jacobin/src/types"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

// Implementation of some of the functions in Java/util/Locale.
// Strategy: Locale = jacobin Object wrapping a Go string.

func Load_Util_Properties() {

	ghelpers.MethodSignatures["java/util/Properties.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  ghelpers.ClinitGeneric,
		}

	ghelpers.MethodSignatures["java/util/Properties.<init>()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  PropertiesInit,
		}

	ghelpers.MethodSignatures["java/util/Properties.<init>(I)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  PropertiesInit,
		}

	ghelpers.MethodSignatures["java/util/Properties.<init>(Ljava/util/Properties;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  propertiesInitWithDefaults,
		}

	ghelpers.MethodSignatures["java/util/Properties.clear()V"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  PropertiesInit,
		}

	ghelpers.MethodSignatures["java/util/Properties.getProperty(Ljava/lang/String;)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  propertiesGetProperty,
		}

	ghelpers.MethodSignatures["java/util/Properties.getProperty(Ljava/lang/String;Ljava/lang/String;)Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  propertiesGetProperty,
		}

	ghelpers.MethodSignatures["java/util/Properties.list(Ljava/io/PrintStream;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  propertiesList,
		}

	ghelpers.MethodSignatures["java/util/Properties.list(Ljava/io/PrintWriter;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  propertiesList,
		}

	ghelpers.MethodSignatures["java/util/Properties.load(Ljava/io/InputStream;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  propertiesLoadInputStream,
		}

	ghelpers.MethodSignatures["java/util/Properties.load(Ljava/io/Reader;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  propertiesLoadReader,
		}

	ghelpers.MethodSignatures["java/util/Properties.loadFromXML(Ljava/io/InputStream;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  propertiesLoadFromXML,
		}

	ghelpers.MethodSignatures["java/util/Properties.propertyNames()Ljava/util/Enumeration;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  propertiesPropertyNames,
		}

	ghelpers.MethodSignatures["java/util/Properties.remove(Ljava/lang/Object;)Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  propertiesRemove,
		}

	ghelpers.MethodSignatures["java/util/Properties.save(Ljava/io/OutputStream;Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  propertiesSave,
		}

	ghelpers.MethodSignatures["java/util/Properties.setProperty(Ljava/lang/String;Ljava/lang/String;)Ljava/lang/Object;"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  PropertiesSetProperty,
		}

	ghelpers.MethodSignatures["java/util/Properties.size()I"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  propertiesSize,
		}

	ghelpers.MethodSignatures["java/util/Properties.store(Ljava/io/OutputStream;Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  propertiesStoreOutputStream,
		}

	ghelpers.MethodSignatures["java/util/Properties.store(Ljava/io/Writer;Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  propertiesStoreWriter,
		}

	ghelpers.MethodSignatures["java/util/Properties.storeToXML(Ljava/io/OutputStream;Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  propertiesStoreToXML,
		}

	ghelpers.MethodSignatures["java/util/Properties.storeToXML(Ljava/io/OutputStream;Ljava/lang/String;Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  propertiesStoreToXMLCharsetName,
		}

	ghelpers.MethodSignatures["java/util/Properties.storeToXML(Ljava/io/OutputStream;Ljava/lang/String;Ljava/nio/charset/Charset;)V"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction:  propertiesStoreToXMLCharset,
		}

	ghelpers.MethodSignatures["java/util/Properties.stringPropertyNames()Ljava/util/Set;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  propertiesStringPropertyNames,
		}

	ghelpers.MethodSignatures["java/util/Properties.toString()Ljava/lang/String;"] =
		ghelpers.GMeth{
			ParamSlots: 0,
			GFunction:  propertiesToString,
		}

}

func PropertiesInit(params []interface{}) interface{} {

	nilMap := make(types.DefProperties)
	obj, ok := params[0].(*object.Object)
	if !ok {
		errMsg := fmt.Sprintf("Properties.<init>: Properties object is invalid: %T", params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	object.ClearFieldTable(obj)
	fld := obj.FieldTable[types.FieldNameProperties]
	fld.Ftype = types.Ref
	fld.Fvalue = nilMap
	obj.FieldTable[types.FieldNameProperties] = fld
	return nil
}

// Given a properties table and a key, retrieve the associated value.
func propertiesGetProperty(params []interface{}) interface{} {
	// Get properties table.
	this, ok := params[0].(*object.Object)
	if !ok || this == nil {
		errMsg := fmt.Sprintf("propertiesGetProperty: Properties object is invalid: {type %T, value %v}", params[0], params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	properties, ok := this.FieldTable[types.FieldNameProperties].Fvalue.(types.DefProperties)
	if !ok {
		errMsg := "propertiesGetProperty: Properties table is missing or invalid"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	// Get key.
	keyObj, ok := params[1].(*object.Object)
	if !ok {
		errMsg := fmt.Sprintf("propertiesGetProperty: Key object is invalid: {type %T, value %v}", params[1], params[1])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	key := object.GoStringFromStringObject(keyObj)
	if len(key) == 0 {
		errMsg := "propertiesGetProperty: Key parameter is not String or is null"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	// Get default value.
	flagDefault := false
	var dfltValue string
	if len(params) > 2 {
		dfltObj, ok := params[2].(*object.Object)
		if ok {
			dfltValue = object.GoStringFromStringObject(dfltObj)
			if len(key) == 0 {
				errMsg := "propertiesGetProperty: Default value parameter is not String or is null"
				return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
			}
			flagDefault = true
		}
	}

	// Get value associated with key.
	// If present, return it as a JavaString.
	value, ok := properties[key]
	if ok {
		return object.StringObjectFromGoString(value)
	}

	// Value is not present.
	// If default value supplied, return it.
	// Otherwise, return null.
	if flagDefault {
		return object.StringObjectFromGoString(dfltValue)
	}
	return object.Null
}

// Given a properties table and a key, remove this entry.
func propertiesRemove(params []interface{}) interface{} {

	// Get properties table.
	this, ok := params[0].(*object.Object)
	if !ok {
		errMsg := fmt.Sprintf("propertiesRemove: Properties object is invalid: {type %T, value %v}", params[0], params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	fld, ok := this.FieldTable[types.FieldNameProperties]
	if !ok {
		errMsg := "propertiesRemove: Properties table is missing or invalid"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	properties := fld.Fvalue.(types.DefProperties)

	// Get key.
	keyObj, ok := params[1].(*object.Object)
	if !ok {
		errMsg := fmt.Sprintf("propertiesRemove: Key object is invalid: {type %T, value %v}", params[1], params[1])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	key := object.GoStringFromStringObject(keyObj)
	if len(key) == 0 {
		errMsg := "propertiesRemove: Key parameter is not String or is null"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	// Return value.
	flagReturnValue := false
	oldValue, ok := properties[key]
	if ok {
		flagReturnValue = true
	}

	// Remove entry associated with key.
	delete(properties, key)
	fld.Fvalue = properties
	this.FieldTable[types.FieldNameProperties] = fld

	// If there was an old value, return it as a Java String.
	// Otherwise, return null.
	if flagReturnValue {
		object.StringObjectFromGoString(oldValue)
	}
	return object.Null
}

// Given a properties table and a key, set its entry ith the specified value.
func PropertiesSetProperty(params []interface{}) interface{} {

	// Get properties table.
	this, ok := params[0].(*object.Object)
	if !ok {
		errMsg := fmt.Sprintf("PropertiesSetProperty: Properties object is invalid: {type %T, value %v}", params[0], params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	fld, ok := this.FieldTable[types.FieldNameProperties]
	if !ok {
		errMsg := "PropertiesSetProperty: properties table is missing or invalid"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	properties := fld.Fvalue.(types.DefProperties)

	// Get key.
	keyObj, ok := params[1].(*object.Object)
	if !ok {
		errMsg := fmt.Sprintf("PropertiesSetProperty: Key object is invalid: {type %T, value %v}", params[1], params[1])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	key := object.GoStringFromStringObject(keyObj)
	if len(key) == 0 {
		errMsg := "propertiesGetProperty: Key parameter is not String or is null"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	// Get new value.
	valueObj, ok := params[2].(*object.Object)
	if !ok {
		errMsg := "PropertiesSetProperty: Value parameter is not an object"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	value := object.GoStringFromStringObject(valueObj)
	if len(value) == 0 {
		errMsg := "PropertiesSetProperty: Value parameter is not String or is null"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	// Get old value if present.
	oldValue, oldPresent := properties[key]

	// Set entry key, value.
	properties[key] = value
	fld.Fvalue = properties
	this.FieldTable[types.FieldNameProperties] = fld

	// If there was an old value, return it. Otherwise, return Null.
	if oldPresent {
		return object.StringObjectFromGoString(oldValue)
	}
	return object.Null
}

// Given a properties table, compute the number of entries.
func propertiesSize(params []interface{}) interface{} {
	// Get properties table.
	this, ok := params[0].(*object.Object)
	if !ok {
		errMsg := fmt.Sprintf("propertiesSize: Properties object is invalid: {type %T, value %v}", params[0], params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	properties, ok := this.FieldTable[types.FieldNameProperties].Fvalue.(types.DefProperties)
	if !ok {
		errMsg := "propertiesGetProperty: properties table is missing or invalid"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	// Return the number of entries.
	return int64(len(properties))
}

// Given a properties table, return a string representation of this Properties object
// in the form of a set of entries, enclosed in braces and separated by the ASCII characters " , " (comma and space).
// Each entry is rendered as the key, an equals sign =, and the associated element.
func propertiesToString(params []interface{}) interface{} {
	// Get properties table.
	this, ok := params[0].(*object.Object)
	if !ok {
		errMsg := fmt.Sprintf("propertiesToString: Properties object is invalid: {type %T, value %v}", params[0], params[0])
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}
	properties, ok := this.FieldTable[types.FieldNameProperties].Fvalue.(types.DefProperties)
	if !ok {
		errMsg := "propertiesToString: properties table is missing or invalid"
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, errMsg)
	}

	// Create a slice of keys.
	keys := make([]string, 0, len(properties))
	for key := range properties {
		keys = append(keys, key)
	}

	// Sort the keys, case-insensitive.
	globals.SortCaseInsensitive(&keys)

	// Build longString, consisting of key-value pairs.
	var longString = "{"
	for _, key := range keys {
		value := properties[key]
		longString += key + "=" + value + ", "
	}
	longString = longString[:len(longString)-2] + "}"

	// Return longString as a Java String.
	return object.StringObjectFromGoString(longString)
}

// =========================================================================
// Additional Properties Implementations
// =========================================================================

func getPropertiesMap(params []interface{}, funcName string) (*object.Object, types.DefProperties, *ghelpers.GErrBlk) {
	if len(params) < 1 || params[0] == nil || object.IsNull(params[0]) {
		return nil, nil, ghelpers.GetGErrBlk(excNames.NullPointerException, funcName+": Properties receiver is null")
	}
	this, ok := params[0].(*object.Object)
	if !ok {
		return nil, nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("%s: Properties object is invalid: %T", funcName, params[0]))
	}
	if this.FieldTable == nil {
		return nil, nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, funcName+": Properties table is missing or invalid")
	}
	props, ok := this.FieldTable[types.FieldNameProperties].Fvalue.(types.DefProperties)
	if !ok {
		return nil, nil, ghelpers.GetGErrBlk(excNames.IllegalArgumentException, funcName+": Properties table is missing or invalid")
	}
	return this, props, nil
}

// collectMergedProperties merges defaults (deepest first) with this Properties table.
func collectMergedProperties(this *object.Object) types.DefProperties {
	merged := make(types.DefProperties)
	var chain []*object.Object
	seen := make(map[*object.Object]bool)
	curr := this
	for curr != nil && !object.IsNull(curr) && !seen[curr] {
		seen[curr] = true
		chain = append(chain, curr)
		if curr.FieldTable == nil {
			break
		}
		defFld, exists := curr.FieldTable["defaults"]
		if !exists || defFld.Fvalue == nil || object.IsNull(defFld.Fvalue) {
			break
		}
		next, ok := defFld.Fvalue.(*object.Object)
		if !ok {
			break
		}
		curr = next
	}
	for i := len(chain) - 1; i >= 0; i-- {
		if chain[i].FieldTable == nil {
			continue
		}
		if props, ok := chain[i].FieldTable[types.FieldNameProperties].Fvalue.(types.DefProperties); ok {
			for k, v := range props {
				merged[k] = v
			}
		}
	}
	return merged
}

// "java/util/Properties.<init>(Ljava/util/Properties;)V"
func propertiesInitWithDefaults(params []interface{}) interface{} {
	if res := PropertiesInit(params[:1]); res != nil {
		return res
	}
	self := params[0].(*object.Object)
	if len(params) >= 2 && params[1] != nil && !object.IsNull(params[1]) {
		defObj, ok := params[1].(*object.Object)
		if !ok {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Properties.<init>(Properties): defaults is not an object")
		}
		self.FieldTable["defaults"] = object.Field{Ftype: "Ljava/util/Properties;", Fvalue: defObj}
	} else {
		self.FieldTable["defaults"] = object.Field{Ftype: "Ljava/util/Properties;", Fvalue: object.Null}
	}
	return nil
}

func readAllBytesFromStreamObj(streamObj *object.Object, funcName string) ([]byte, *ghelpers.GErrBlk) {
	if streamObj.FieldTable != nil {
		// Direct io.Reader on FileHandle or value
		for _, fieldName := range []string{ghelpers.FileHandle, "value"} {
			if fld, exists := streamObj.FieldTable[fieldName]; exists && fld.Fvalue != nil {
				if r, ok := fld.Fvalue.(io.Reader); ok {
					data, err := io.ReadAll(r)
					if err != nil {
						return nil, ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("%s: %s", funcName, err.Error()))
					}
					return data, nil
				}
			}
		}
		// ByteArrayInputStream fields (buf, pos, count)
		if bufFld, hasBuf := streamObj.FieldTable["buf"]; hasBuf {
			var raw []byte
			switch b := bufFld.Fvalue.(type) {
			case []types.JavaByte:
				raw = object.GoByteArrayFromJavaByteArray(b)
			case []byte:
				raw = b
			}
			if raw != nil {
				pos := int64(0)
				if pFld, ok := streamObj.FieldTable["pos"]; ok {
					pos, _ = ghelpers.GetInt64Val(pFld.Fvalue)
				}
				count := int64(len(raw))
				if cFld, ok := streamObj.FieldTable["count"]; ok {
					if c, ok2 := ghelpers.GetInt64Val(cFld.Fvalue); ok2 {
						count = c
					}
				}
				if pos < 0 {
					pos = 0
				}
				if count > int64(len(raw)) {
					count = int64(len(raw))
				}
				if pos > count {
					pos = count
				}
				out := make([]byte, count-pos)
				copy(out, raw[pos:count])
				streamObj.FieldTable["pos"] = object.Field{Ftype: types.Int, Fvalue: count}
				return out, nil
			}
		}
	}

	// Fallback: registered read([BII)I or read()I
	if streamObj.KlassName != 0 && streamObj.KlassName != types.InvalidStringIndex {
		if clsPtr := stringPool.GetStringPointer(streamObj.KlassName); clsPtr != nil {
			if gm, exists := ghelpers.MethodSignatures[*clsPtr+".read([BII)I"]; exists && gm.GFunction != nil {
				var out bytes.Buffer
				jba := make([]types.JavaByte, 4096)
				bufObj := object.MakePrimitiveObject("[B", types.JavaByteArray, jba)
				for {
					res := gm.GFunction([]any{streamObj, bufObj, int64(0), int64(len(jba))})
					if geb, isErr := res.(*ghelpers.GErrBlk); isErr {
						return nil, geb
					}
					n, ok := ghelpers.GetInt64Val(res)
					if !ok || n < 0 {
						break
					}
					if n > 0 {
						raw := object.GoByteArrayFromJavaByteArray(bufObj.FieldTable["value"].Fvalue.([]types.JavaByte)[:n])
						out.Write(raw)
					}
				}
				return out.Bytes(), nil
			}
			if gm, exists := ghelpers.MethodSignatures[*clsPtr+".read()I"]; exists && gm.GFunction != nil {
				var out bytes.Buffer
				for {
					res := gm.GFunction([]any{streamObj})
					if geb, isErr := res.(*ghelpers.GErrBlk); isErr {
						return nil, geb
					}
					v, ok := ghelpers.GetInt64Val(res)
					if !ok || v < 0 {
						break
					}
					out.WriteByte(byte(v))
				}
				return out.Bytes(), nil
			}
		}
	}

	return nil, ghelpers.GetGErrBlk(excNames.IOException, funcName+": unsupported InputStream")
}

func readAllTextFromReaderObj(readerObj *object.Object, funcName string) (string, *ghelpers.GErrBlk) {
	if readerObj.FieldTable != nil {
		// Direct io.Reader on FileHandle or value
		for _, fieldName := range []string{ghelpers.FileHandle, "value"} {
			if fld, exists := readerObj.FieldTable[fieldName]; exists && fld.Fvalue != nil {
				if r, ok := fld.Fvalue.(io.Reader); ok {
					data, err := io.ReadAll(r)
					if err != nil {
						return "", ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("%s: %s", funcName, err.Error()))
					}
					return string(data), nil
				}
			}
		}
		// StringReader-like str field
		if strFld, exists := readerObj.FieldTable["str"]; exists && strFld.Fvalue != nil {
			if sObj, ok := strFld.Fvalue.(*object.Object); ok && object.IsStringObject(sObj) {
				s := object.GoStringFromStringObject(sObj)
				next := int64(0)
				if nFld, ok := readerObj.FieldTable["next"]; ok {
					next, _ = ghelpers.GetInt64Val(nFld.Fvalue)
				}
				if next < 0 {
					next = 0
				}
				if int(next) >= len(s) {
					return "", nil
				}
				readerObj.FieldTable["next"] = object.Field{Ftype: types.Int, Fvalue: int64(len(s))}
				return s[next:], nil
			}
		}
	}

	// Fallback: registered read([CII)I or read()I
	if readerObj.KlassName != 0 && readerObj.KlassName != types.InvalidStringIndex {
		if clsPtr := stringPool.GetStringPointer(readerObj.KlassName); clsPtr != nil {
			if gm, exists := ghelpers.MethodSignatures[*clsPtr+".read([CII)I"]; exists && gm.GFunction != nil {
				var b strings.Builder
				arr := make([]int64, 4096)
				bufObj := object.MakePrimitiveObject("[C", types.IntArray, arr)
				for {
					res := gm.GFunction([]any{readerObj, bufObj, int64(0), int64(len(arr))})
					if geb, isErr := res.(*ghelpers.GErrBlk); isErr {
						return "", geb
					}
					n, ok := ghelpers.GetInt64Val(res)
					if !ok || n < 0 {
						break
					}
					chars := bufObj.FieldTable["value"].Fvalue.([]int64)
					for i := int64(0); i < n; i++ {
						b.WriteRune(rune(uint16(chars[i])))
					}
				}
				return b.String(), nil
			}
			if gm, exists := ghelpers.MethodSignatures[*clsPtr+".read()I"]; exists && gm.GFunction != nil {
				var b strings.Builder
				for {
					res := gm.GFunction([]any{readerObj})
					if geb, isErr := res.(*ghelpers.GErrBlk); isErr {
						return "", geb
					}
					v, ok := ghelpers.GetInt64Val(res)
					if !ok || v < 0 {
						break
					}
					b.WriteRune(rune(uint16(v)))
				}
				return b.String(), nil
			}
		}
	}

	return "", ghelpers.GetGErrBlk(excNames.IOException, funcName+": unsupported Reader")
}

func writeBytesToOutObj(outObj *object.Object, data []byte, funcName string) *ghelpers.GErrBlk {
	if w, ok := ghelpers.ResolveStreamWriter(outObj, 0, false); ok {
		if _, err := w.Write(data); err != nil {
			return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("%s: %s", funcName, err.Error()))
		}
		if f, ok := w.(interface{ Flush() error }); ok {
			_ = f.Flush()
		}
		return nil
	}
	if outObj.KlassName != 0 && outObj.KlassName != types.InvalidStringIndex {
		if clsPtr := stringPool.GetStringPointer(outObj.KlassName); clsPtr != nil {
			if gm, exists := ghelpers.MethodSignatures[*clsPtr+".write([BII)V"]; exists && gm.GFunction != nil {
				jba := object.JavaByteArrayFromGoByteArray(data)
				res := gm.GFunction([]any{outObj, object.MakeArrayFromRawArray(jba), int64(0), int64(len(data))})
				if geb, isErr := res.(*ghelpers.GErrBlk); isErr {
					return geb
				}
				return nil
			}
		}
	}
	return ghelpers.GetGErrBlk(excNames.IOException, funcName+": unsupported OutputStream")
}

func writeStringToWriterObj(writerObj *object.Object, text string, funcName string) *ghelpers.GErrBlk {
	if w, ok := ghelpers.ResolveStreamWriter(writerObj, 0, false); ok {
		if _, err := w.Write([]byte(text)); err != nil {
			return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("%s: %s", funcName, err.Error()))
		}
		if f, ok := w.(interface{ Flush() error }); ok {
			_ = f.Flush()
		}
		return nil
	}
	if writerObj.KlassName != 0 && writerObj.KlassName != types.InvalidStringIndex {
		if clsPtr := stringPool.GetStringPointer(writerObj.KlassName); clsPtr != nil {
			if gm, exists := ghelpers.MethodSignatures[*clsPtr+".write(Ljava/lang/String;II)V"]; exists && gm.GFunction != nil {
				sObj := object.StringObjectFromGoString(text)
				res := gm.GFunction([]any{writerObj, sObj, int64(0), int64(len(text))})
				if geb, isErr := res.(*ghelpers.GErrBlk); isErr {
					return geb
				}
				return nil
			}
		}
	}
	return ghelpers.GetGErrBlk(excNames.IOException, funcName+": unsupported Writer")
}

// unescapePropertiesToken decodes Java .properties backslash escape sequences.
func unescapePropertiesToken(s string) (string, error) {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' {
			b.WriteByte(s[i])
			continue
		}
		i++
		if i >= len(s) {
			break
		}
		switch s[i] {
		case 't':
			b.WriteByte('\t')
		case 'r':
			b.WriteByte('\r')
		case 'n':
			b.WriteByte('\n')
		case 'f':
			b.WriteByte('\f')
		case 'u':
			if i+4 >= len(s) {
				return "", fmt.Errorf("malformed \\uXXXX escape")
			}
			code, err := strconv.ParseUint(s[i+1:i+5], 16, 16)
			if err != nil {
				return "", fmt.Errorf("malformed \\uXXXX escape: %v", err)
			}
			b.WriteRune(rune(code))
			i += 4
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String(), nil
}

// parseJavaProperties parses Java .properties text into target DefProperties.
func parseJavaProperties(text string, target types.DefProperties) error {
	// Normalize CRLF and standalone CR to LF
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	rawLines := strings.Split(text, "\n")

	var logicalLines []string
	var cur strings.Builder
	continuing := false

	for _, raw := range rawLines {
		line := raw
		if continuing {
			line = strings.TrimLeft(line, " \t\f")
		} else {
			trimmed := strings.TrimLeft(line, " \t\f")
			if trimmed == "" || trimmed[0] == '#' || trimmed[0] == '!' {
				continue
			}
			line = trimmed
		}
		// Count trailing backslashes to detect line continuation
		bsCount := 0
		for i := len(line) - 1; i >= 0 && line[i] == '\\'; i-- {
			bsCount++
		}
		if bsCount%2 == 1 {
			cur.WriteString(line[:len(line)-1])
			continuing = true
		} else {
			cur.WriteString(line)
			logicalLines = append(logicalLines, cur.String())
			cur.Reset()
			continuing = false
		}
	}
	if continuing {
		logicalLines = append(logicalLines, cur.String())
	}

	for _, line := range logicalLines {
		// Find key/value separator: first unescaped '=', ':', or whitespace
		keyEnd := len(line)
		hasSep := false
		for i := 0; i < len(line); i++ {
			if line[i] == '\\' {
				i++
				continue
			}
			if line[i] == '=' || line[i] == ':' || line[i] == ' ' || line[i] == '\t' || line[i] == '\f' {
				keyEnd = i
				hasSep = true
				break
			}
		}
		rawKey := line[:keyEnd]
		rawVal := ""
		if hasSep {
			valStart := keyEnd
			// Skip leading whitespace before optional '=' or ':'
			for valStart < len(line) && (line[valStart] == ' ' || line[valStart] == '\t' || line[valStart] == '\f') {
				valStart++
			}
			if valStart < len(line) && (line[valStart] == '=' || line[valStart] == ':') {
				valStart++
				for valStart < len(line) && (line[valStart] == ' ' || line[valStart] == '\t' || line[valStart] == '\f') {
					valStart++
				}
			}
			rawVal = line[valStart:]
		}
		key, err := unescapePropertiesToken(rawKey)
		if err != nil {
			return err
		}
		val, err := unescapePropertiesToken(rawVal)
		if err != nil {
			return err
		}
		target[key] = val
	}
	return nil
}

func escapePropertiesString(s string, escapeSpace bool, escapeUnicode bool) string {
	var b strings.Builder
	b.Grow(len(s))
	for i, r := range s {
		switch r {
		case ' ':
			if i == 0 || escapeSpace {
				b.WriteString("\\ ")
			} else {
				b.WriteByte(' ')
			}
		case '\t':
			b.WriteString("\\t")
		case '\n':
			b.WriteString("\\n")
		case '\r':
			b.WriteString("\\r")
		case '\f':
			b.WriteString("\\f")
		case '\\':
			b.WriteString("\\\\")
		case '=', ':', '#', '!':
			b.WriteByte('\\')
			b.WriteRune(r)
		default:
			if escapeUnicode && r > 0xFFFF {
				r1, r2 := utf16.EncodeRune(r)
				b.WriteString(fmt.Sprintf("\\u%04X\\u%04X", r1, r2))
			} else if escapeUnicode && (r < 0x20 || r > 0x7e) {
				b.WriteString(fmt.Sprintf("\\u%04X", r))
			} else {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}

func formatPropertiesForStore(props types.DefProperties, comment string, hasComment bool, escapeUnicode bool) string {
	var b strings.Builder
	if hasComment {
		for _, line := range strings.Split(strings.ReplaceAll(strings.ReplaceAll(comment, "\r\n", "\n"), "\r", "\n"), "\n") {
			b.WriteByte('#')
			b.WriteString(line)
			b.WriteByte('\n')
		}
	}
	b.WriteByte('#')
	b.WriteString(time.Now().Format(time.UnixDate))
	b.WriteByte('\n')

	keys := make([]string, 0, len(props))
	for k := range props {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		b.WriteString(escapePropertiesString(k, true, escapeUnicode))
		b.WriteByte('=')
		b.WriteString(escapePropertiesString(props[k], false, escapeUnicode))
		b.WriteByte('\n')
	}
	return b.String()
}

// "java/util/Properties.list(Ljava/io/PrintStream;)V"
// "java/util/Properties.list(Ljava/io/PrintWriter;)V"
func propertiesList(params []interface{}) interface{} {
	this, _, errBlk := getPropertiesMap(params, "Properties.list")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Properties.list: output stream/writer is null")
	}
	outObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Properties.list: invalid output argument")
	}

	merged := collectMergedProperties(this)
	keys := make([]string, 0, len(merged))
	for k := range merged {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b strings.Builder
	b.WriteString("-- listing properties --\n")
	for _, k := range keys {
		val := merged[k]
		if len(val) > 40 {
			val = val[:37] + "..."
		}
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(val)
		b.WriteByte('\n')
	}
	if errBlk := writeStringToWriterObj(outObj, b.String(), "Properties.list"); errBlk != nil {
		return errBlk
	}
	return nil
}

// "java/util/Properties.load(Ljava/io/InputStream;)V"
func propertiesLoadInputStream(params []interface{}) interface{} {
	this, props, errBlk := getPropertiesMap(params, "Properties.load")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Properties.load: InputStream is null")
	}
	inObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Properties.load: InputStream is not an object")
	}
	raw, errBlk := readAllBytesFromStreamObj(inObj, "Properties.load")
	if errBlk != nil {
		return errBlk
	}
	text, _ := ghelpers.DecodeBytesWithCharset(raw, "ISO-8859-1")
	if err := parseJavaProperties(text, props); err != nil {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("Properties.load: %s", err.Error()))
	}
	this.FieldTable[types.FieldNameProperties] = object.Field{Ftype: types.Ref, Fvalue: props}
	return nil
}

// "java/util/Properties.load(Ljava/io/Reader;)V"
func propertiesLoadReader(params []interface{}) interface{} {
	this, props, errBlk := getPropertiesMap(params, "Properties.load")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Properties.load: Reader is null")
	}
	readerObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Properties.load: Reader is not an object")
	}
	text, errBlk := readAllTextFromReaderObj(readerObj, "Properties.load")
	if errBlk != nil {
		return errBlk
	}
	if err := parseJavaProperties(text, props); err != nil {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("Properties.load: %s", err.Error()))
	}
	this.FieldTable[types.FieldNameProperties] = object.Field{Ftype: types.Ref, Fvalue: props}
	return nil
}

type xmlPropertiesDoc struct {
	XMLName xml.Name           `xml:"properties"`
	Comment string             `xml:"comment"`
	Entries []xmlPropertyEntry `xml:"entry"`
}

type xmlPropertyEntry struct {
	Key   string `xml:"key,attr"`
	Value string `xml:",chardata"`
}

// "java/util/Properties.loadFromXML(Ljava/io/InputStream;)V"
func propertiesLoadFromXML(params []interface{}) interface{} {
	this, props, errBlk := getPropertiesMap(params, "Properties.loadFromXML")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Properties.loadFromXML: InputStream is null")
	}
	inObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Properties.loadFromXML: InputStream is not an object")
	}
	raw, errBlk := readAllBytesFromStreamObj(inObj, "Properties.loadFromXML")
	if errBlk != nil {
		return errBlk
	}

	// Close the input stream per JDK spec (avoid closing os.Stdin)
	if inObj.FieldTable != nil {
		for _, fieldName := range []string{ghelpers.FileHandle, "value"} {
			if fld, exists := inObj.FieldTable[fieldName]; exists && fld.Fvalue != nil {
				if f, isFile := fld.Fvalue.(*os.File); isFile && f != os.Stdin {
					_ = f.Close()
				}
			}
		}
	}

	var doc xmlPropertiesDoc
	dec := xml.NewDecoder(bytes.NewReader(raw))
	dec.CharsetReader = func(charset string, input io.Reader) (io.Reader, error) {
		b, err := io.ReadAll(input)
		if err != nil {
			return nil, err
		}
		decoded, ok := ghelpers.DecodeBytesWithCharset(b, charset)
		if !ok {
			return nil, fmt.Errorf("unsupported XML charset %q", charset)
		}
		return strings.NewReader(decoded), nil
	}
	if err := dec.Decode(&doc); err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Properties.loadFromXML: invalid XML: %s", err.Error()))
	}
	if doc.XMLName.Local != "properties" {
		return ghelpers.GetGErrBlk(excNames.IOException, "Properties.loadFromXML: root element must be <properties>")
	}
	for _, entry := range doc.Entries {
		props[entry.Key] = entry.Value
	}
	this.FieldTable[types.FieldNameProperties] = object.Field{Ftype: types.Ref, Fvalue: props}
	return nil
}

// "java/util/Properties.propertyNames()Ljava/util/Enumeration;"
func propertiesPropertyNames(params []interface{}) interface{} {
	this, _, errBlk := getPropertiesMap(params, "Properties.propertyNames")
	if errBlk != nil {
		return errBlk
	}
	merged := collectMergedProperties(this)
	keys := make([]string, 0, len(merged))
	for k := range merged {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	items := make([]any, len(keys))
	for i, k := range keys {
		items[i] = object.StringObjectFromGoString(k)
	}
	enumCls := "java/util/Enumeration"
	enumObj := object.MakeEmptyObjectWithClassName(&enumCls)
	enumObj.FieldTable["items"] = object.Field{Ftype: types.Ref, Fvalue: items}
	enumObj.FieldTable["index"] = object.Field{Ftype: types.Int, Fvalue: int64(0)}
	return enumObj
}

// "java/util/Properties.stringPropertyNames()Ljava/util/Set;"
func propertiesStringPropertyNames(params []interface{}) interface{} {
	this, _, errBlk := getPropertiesMap(params, "Properties.stringPropertyNames")
	if errBlk != nil {
		return errBlk
	}
	merged := collectMergedProperties(this)
	keys := make([]string, 0, len(merged))
	for k := range merged {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	setObj := object.MakeEmptyObjectWithClassName(&classNameHashSet)
	_ = hashmapInit([]interface{}{setObj})
	for _, k := range keys {
		_ = hashsetAdd([]interface{}{setObj, object.StringObjectFromGoString(k)})
	}
	return setObj
}

// "java/util/Properties.store(Ljava/io/OutputStream;Ljava/lang/String;)V"
func propertiesStoreOutputStream(params []interface{}) interface{} {
	_, props, errBlk := getPropertiesMap(params, "Properties.store")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Properties.store: OutputStream is null")
	}
	outObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Properties.store: OutputStream is not an object")
	}
	comment := ""
	hasComment := false
	if len(params) >= 3 && params[2] != nil && !object.IsNull(params[2]) {
		if cObj, ok := params[2].(*object.Object); ok && object.IsStringObject(cObj) {
			comment = object.GoStringFromStringObject(cObj)
			hasComment = true
		}
	}
	formatted := formatPropertiesForStore(props, comment, hasComment, true)
	encoded, _ := ghelpers.EncodeStringWithCharset(formatted, "ISO-8859-1")
	if errBlk := writeBytesToOutObj(outObj, encoded, "Properties.store"); errBlk != nil {
		return errBlk
	}
	return nil
}

// "java/util/Properties.save(Ljava/io/OutputStream;Ljava/lang/String;)V"
func propertiesSave(params []interface{}) interface{} {
	res := propertiesStoreOutputStream(params)
	if geb, isErr := res.(*ghelpers.GErrBlk); isErr && geb.ExceptionType == excNames.IOException {
		return nil
	}
	return res
}

// "java/util/Properties.store(Ljava/io/Writer;Ljava/lang/String;)V"
func propertiesStoreWriter(params []interface{}) interface{} {
	_, props, errBlk := getPropertiesMap(params, "Properties.store")
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Properties.store: Writer is null")
	}
	writerObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Properties.store: Writer is not an object")
	}
	comment := ""
	hasComment := false
	if len(params) >= 3 && params[2] != nil && !object.IsNull(params[2]) {
		if cObj, ok := params[2].(*object.Object); ok && object.IsStringObject(cObj) {
			comment = object.GoStringFromStringObject(cObj)
			hasComment = true
		}
	}
	formatted := formatPropertiesForStore(props, comment, hasComment, false)
	if errBlk := writeStringToWriterObj(writerObj, formatted, "Properties.store"); errBlk != nil {
		return errBlk
	}
	return nil
}

func xmlEscapeText(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func storeToXMLWithCharset(params []interface{}, canonical string, funcName string) interface{} {
	_, props, errBlk := getPropertiesMap(params, funcName)
	if errBlk != nil {
		return errBlk
	}
	if len(params) < 2 || params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, funcName+": OutputStream is null")
	}
	outObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, funcName+": OutputStream is not an object")
	}
	comment := ""
	hasComment := false
	if len(params) >= 3 && params[2] != nil && !object.IsNull(params[2]) {
		if cObj, ok := params[2].(*object.Object); ok && object.IsStringObject(cObj) {
			comment = object.GoStringFromStringObject(cObj)
			hasComment = true
		}
	}

	keys := make([]string, 0, len(props))
	for k := range props {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b strings.Builder
	b.WriteString(fmt.Sprintf("<?xml version=\"1.0\" encoding=\"%s\"?>\n", canonical))
	b.WriteString("<!DOCTYPE properties SYSTEM \"http://java.sun.com/dtd/properties.dtd\">\n")
	b.WriteString("<properties>\n")
	if hasComment {
		b.WriteString("<comment>")
		b.WriteString(xmlEscapeText(comment))
		b.WriteString("</comment>\n")
	}
	for _, k := range keys {
		b.WriteString("<entry key=\"")
		b.WriteString(xmlEscapeText(k))
		b.WriteString("\">")
		b.WriteString(xmlEscapeText(props[k]))
		b.WriteString("</entry>\n")
	}
	b.WriteString("</properties>\n")

	encoded, ok := ghelpers.EncodeStringWithCharset(b.String(), canonical)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.UnsupportedEncodingException, fmt.Sprintf("%s: unsupported charset %q", funcName, canonical))
	}
	if errBlk := writeBytesToOutObj(outObj, encoded, funcName); errBlk != nil {
		return errBlk
	}
	return nil
}

// "java/util/Properties.storeToXML(Ljava/io/OutputStream;Ljava/lang/String;)V"
func propertiesStoreToXML(params []interface{}) interface{} {
	return storeToXMLWithCharset(params, "UTF-8", "Properties.storeToXML")
}

// "java/util/Properties.storeToXML(Ljava/io/OutputStream;Ljava/lang/String;Ljava/lang/String;)V"
func propertiesStoreToXMLCharsetName(params []interface{}) interface{} {
	if len(params) < 4 || params[3] == nil || object.IsNull(params[3]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Properties.storeToXML: encoding is null")
	}
	encObj, ok := params[3].(*object.Object)
	if !ok || !object.IsStringObject(encObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Properties.storeToXML: encoding is not a String")
	}
	rawName := object.GoStringFromStringObject(encObj)
	canonical, ok := ghelpers.CanonicalCharsetName(rawName)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.UnsupportedEncodingException, fmt.Sprintf("Properties.storeToXML: unsupported charset %q", rawName))
	}
	return storeToXMLWithCharset(params, canonical, "Properties.storeToXML")
}

// "java/util/Properties.storeToXML(Ljava/io/OutputStream;Ljava/lang/String;Ljava/nio/charset/Charset;)V"
func propertiesStoreToXMLCharset(params []interface{}) interface{} {
	if len(params) < 4 || params[3] == nil || object.IsNull(params[3]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Properties.storeToXML: Charset is null")
	}
	csObj, ok := params[3].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Properties.storeToXML: Charset is not an object")
	}
	name, ok := ghelpers.ExtractCharsetName(csObj)
	if !ok {
		name = "UTF-8"
	}
	canonical, ok := ghelpers.CanonicalCharsetName(name)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("Properties.storeToXML: unsupported charset %q", name))
	}
	return storeToXMLWithCharset(params, canonical, "Properties.storeToXML")
}
