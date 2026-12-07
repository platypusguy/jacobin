/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package frames

import (
	"jacobin/src/object"
	"jacobin/src/types"
)

type Operand struct {
	Int int64          // booleans, integers (8-, 16-, 32-, and 64-bits)
	Flt float64        // Java float and double
	Ref *object.Object // object pointers
	Cat byte           // JVM primitive category: JVM internal letter codes for types, L = ref; 0 = empty/nil
}

const ( // possible values for Operand.Cat
	OpBool   byte = 'Z'
	OpByte   byte = 'B'
	OpChar   byte = 'C'
	OpDouble byte = 'D'
	OpFloat  byte = 'F'
	OpInt    byte = 'I'
	OpLong   byte = 'J'
	OpRef    byte = 'L'
	OpShort  byte = 'S'
	OpVoid   byte = 'V'
	OpNil    byte = 0 // nil or uninitialized
)

// pre-existing constants (mostly used in ICONST, FCONST-style, etc. bytecode instructions)
var OpConstIntNeg1 = Operand{Int: int64(-1), Flt: 0, Ref: nil, Cat: OpInt}
var OpConstInt0 = Operand{Int: int64(0), Flt: 0, Ref: nil, Cat: OpInt}
var OpConstInt1 = Operand{Int: int64(1), Flt: 0, Ref: nil, Cat: OpInt}
var OpConstInt2 = Operand{Int: int64(2), Flt: 0, Ref: nil, Cat: OpInt}
var OpConstInt3 = Operand{Int: int64(3), Flt: 0, Ref: nil, Cat: OpInt}
var OpConstInt4 = Operand{Int: int64(4), Flt: 0, Ref: nil, Cat: OpInt}
var OpConstInt5 = Operand{Int: int64(5), Flt: 0, Ref: nil, Cat: OpInt}

var OpConstLong0 = Operand{Int: int64(0), Flt: 0, Ref: nil, Cat: OpLong}
var OpConstLong1 = Operand{Int: int64(1), Flt: 0, Ref: nil, Cat: OpLong}

var OpConstFloat0 = Operand{Int: 0, Flt: 0.0, Ref: nil, Cat: OpFloat}
var OpConstFloat1 = Operand{Int: 0, Flt: 1.0, Ref: nil, Cat: OpFloat}
var OpConstFloat2 = Operand{Int: 0, Flt: 2.0, Ref: nil, Cat: OpFloat}

var OpConstDouble0 = Operand{Int: 0, Flt: 0.0, Ref: nil, Cat: OpDouble}
var OpConstDouble1 = Operand{Int: 0, Flt: 1.0, Ref: nil, Cat: OpDouble}

// ====== Create Operand from primitive or reference =======

func SetOpLong(arg int64) Operand     { return Operand{Int: arg, Flt: 0, Ref: nil, Cat: OpLong} }
func SetOpInt(arg int32) Operand      { return Operand{Int: int64(arg), Flt: 0, Ref: nil, Cat: OpInt} }
func SetOpShort(arg int16) Operand    { return Operand{Int: int64(arg), Flt: 0, Ref: nil, Cat: OpShort} }
func SetOpChar(arg uint16) Operand    { return Operand{Int: int64(arg), Flt: 0, Ref: nil, Cat: OpChar} }
func SetOpByte(arg int8) Operand      { return Operand{Int: int64(arg), Flt: 0, Ref: nil, Cat: OpByte} }
func SetOpBool(arg int64) Operand     { return Operand{Int: arg, Flt: 0, Ref: nil, Cat: OpBool} }
func SetOpDouble(arg float64) Operand { return Operand{Int: 0, Flt: arg, Ref: nil, Cat: OpDouble} }
func SetOpFloat(arg float32) Operand {
	return Operand{Int: 0, Flt: float64(arg), Ref: nil, Cat: OpFloat}
}
func SetOpRef(obj *object.Object) Operand { return Operand{Int: 0, Flt: 0, Ref: obj, Cat: OpRef} }
func SetOpEmpty() Operand                 { return Operand{} }

// Aliases for above methods, using argument width

func SetOpInt64(arg int64) Operand     { return Operand{Int: arg, Flt: 0, Ref: nil, Cat: OpLong} }
func SetOpInt32(arg int32) Operand     { return Operand{Int: int64(arg), Flt: 0, Ref: nil, Cat: OpInt} }
func SetOpInt16(arg int16) Operand     { return Operand{Int: int64(arg), Flt: 0, Ref: nil, Cat: OpShort} }
func SetOpInt8(arg int8) Operand       { return Operand{Int: int64(arg), Flt: 0, Ref: nil, Cat: OpByte} }
func SetOpFloat64(arg float64) Operand { return Operand{Int: 0, Flt: arg, Ref: nil, Cat: OpDouble} }
func SetOpFloat32(arg float32) Operand {
	return Operand{Int: 0, Flt: float64(arg), Ref: nil, Cat: OpFloat}
}

// ======= Extract field from operand ========

func GetOpLong(slot Operand) int64  { return slot.Int }
func GetOpInt(slot Operand) int32   { return int32(slot.Int) }
func GetOpShort(slot Operand) int16 { return int16(slot.Int) }
func GetOpChar(slot Operand) uint16 { return uint16(slot.Int) }
func GetOpByte(slot Operand) int8   { return int8(slot.Int) }
func GetOpBool(slot Operand) int64  { return slot.Int }

func GetOpDouble(slot Operand) float64     { return slot.Flt }
func GetOpFloat(slot Operand) float32      { return float32(slot.Flt) }
func GetOpRef(slot Operand) *object.Object { return slot.Ref }
func GetOpEmpty() Operand                  { return Operand{} }

// Aliases for above methods, using argument width

func GetOpInt64(slot Operand) int64     { return slot.Int }
func GetOpInt32(slot Operand) int32     { return int32(slot.Int) }
func GetOpInt16(slot Operand) int16     { return int16(slot.Int) }
func GetOpInt8(slot Operand) int8       { return int8(slot.Int) }
func GetOpFloat64(slot Operand) float64 { return slot.Flt }
func GetOpFloat32(slot Operand) float32 { return float32(slot.Flt) }

// Convert interface{} to Operand
func GetOpFromAny(it any) Operand {
	switch it.(type) {
	case bool:
		return SetOpInt64(types.ConvertGoBoolToJavaBool(it.(bool)))
	case byte:
		return SetOpInt64(int64(it.(byte)))
	case types.JavaByte:
		return SetOpInt64(int64(it.(types.JavaByte)))
	case int16:
		return SetOpInt64(int64(it.(int16)))
	case int32:
		return SetOpInt64(int64(it.(int32)))
	case int:
		return SetOpInt64(int64(it.(int)))
	case int64:
		return SetOpInt64(it.(int64))
	case float32:
		return SetOpFloat32(it.(float32))
	case float64:
		return SetOpFloat64(it.(float64))
	default:
		return SetOpRef(it.(*object.Object))
	}
}
