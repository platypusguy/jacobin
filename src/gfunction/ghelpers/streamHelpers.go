/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by  the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package ghelpers

import (
	"io"
	"jacobin/src/object"
	"jacobin/src/types"
	"reflect"
)

const MaxStreamWrapDepth = 8

// ResolveStreamWriter resolves Java stream wrappers and native writer values.
func ResolveStreamWriter(arg any, depth int, allowNativeWriters bool) (io.Writer, bool) {
	if depth > MaxStreamWrapDepth || arg == nil {
		return nil, false
	}
	if writer, ok := arg.(io.Writer); ok {
		if !allowNativeWriters || isNilStreamWriter(writer) {
			return nil, false
		}
		return writer, true
	}

	obj, ok := arg.(*object.Object)
	if !ok || object.IsNull(obj) {
		return nil, false
	}

	// Go writers may be stored directly on System.out/err or file-backed streams.
	for _, name := range []string{"value", FileHandle} {
		if fld, ok := obj.FieldTable[name]; ok && fld.Fvalue != nil {
			if writer, ok := fld.Fvalue.(io.Writer); ok && !isNilStreamWriter(writer) {
				return writer, true
			}
		}
	}

	if isByteArrayOutputStream(obj) {
		_, hasBuf := obj.FieldTable["buf"]
		_, hasCount := obj.FieldTable["count"]
		if hasBuf && hasCount {
			return NewByteArrayOutputStreamWriter(obj), true
		}
		return nil, false
	}

	// PrintStream and FilterOutputStream wrappers store their inner stream here.
	if fld, ok := obj.FieldTable["value"]; ok && fld.Fvalue != nil {
		return ResolveStreamWriter(fld.Fvalue, depth+1, allowNativeWriters)
	}
	if fld, ok := obj.FieldTable["out"]; ok && fld.Fvalue != nil {
		return ResolveStreamWriter(fld.Fvalue, depth+1, allowNativeWriters)
	}

	return nil, false
}

func isNilStreamWriter(writer io.Writer) bool {
	value := reflect.ValueOf(writer)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

func isByteArrayOutputStream(obj *object.Object) bool {
	if obj.KlassName == 0 || obj.KlassName == types.InvalidStringIndex {
		return false
	}
	return object.GoStringFromStringPoolIndex(obj.KlassName) == "java/io/ByteArrayOutputStream"
}

type ByteArrayOutputStreamWriter struct {
	obj *object.Object
}

func NewByteArrayOutputStreamWriter(obj *object.Object) *ByteArrayOutputStreamWriter {
	return &ByteArrayOutputStreamWriter{obj: obj}
}

func (w *ByteArrayOutputStreamWriter) Write(p []byte) (n int, err error) {
	if len(p) == 0 {
		return 0, nil
	}
	w.obj.ThMutex.Lock()
	defer w.obj.ThMutex.Unlock()

	if w.obj.FieldTable == nil {
		w.obj.FieldTable = make(map[string]object.Field)
	}
	if _, ok := w.obj.FieldTable["buf"]; !ok {
		w.obj.FieldTable["buf"] = object.Field{Ftype: "[B", Fvalue: make([]types.JavaByte, 32)}
	}

	count := int64(0)
	if countFld, ok := w.obj.FieldTable["count"]; ok && countFld.Fvalue != nil {
		if c, ok := countFld.Fvalue.(int64); ok {
			count = c
		}
	}
	EnsureByteArrayOutputStreamCapacity(w.obj, count+int64(len(p)))
	buf := w.obj.FieldTable["buf"].Fvalue.([]types.JavaByte)
	for i, b := range p {
		buf[count+int64(i)] = types.JavaByte(b)
	}
	w.obj.FieldTable["count"] = object.Field{Ftype: "I", Fvalue: count + int64(len(p))}
	return len(p), nil
}

func (w *ByteArrayOutputStreamWriter) Flush() error {
	return nil
}

func (w *ByteArrayOutputStreamWriter) Close() error {
	return nil
}

func EnsureByteArrayOutputStreamCapacity(self *object.Object, minCapacity int64) {
	bufField := self.FieldTable["buf"]
	buf := bufField.Fvalue.([]types.JavaByte)
	if minCapacity > int64(len(buf)) {
		newCapacity := int64(len(buf)) * 2
		if newCapacity < minCapacity {
			newCapacity = minCapacity
		}
		newBuf := make([]types.JavaByte, newCapacity)
		copy(newBuf, buf)
		self.FieldTable["buf"] = object.Field{Ftype: "[B", Fvalue: newBuf}
	}
}
