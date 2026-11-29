/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package frames

import "jacobin/src/object"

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

// ====== Create Operand from primitive or reference =======

func SetOpLong(arg int64) Operand  { return Operand{Int: arg, Flt: 0, Ref: nil, Cat: 'J'} }
func SetOpInt(arg int32) Operand   { return Operand{Int: int64(arg), Flt: 0, Ref: nil, Cat: 'I'} }
func SetOpShort(arg int16) Operand { return Operand{Int: int64(arg), Flt: 0, Ref: nil, Cat: 'S'} }
func SetOpChar(arg uint16) Operand { return Operand{Int: int64(arg), Flt: 0, Ref: nil, Cat: 'C'} }
func SetOpByte(arg int8) Operand   { return Operand{Int: int64(arg), Flt: 0, Ref: nil, Cat: 'B'} }
func SetOpBool(arg int64) Operand  { return Operand{Int: arg, Flt: 0, Ref: nil, Cat: 'Z'} }

func SetOpDouble(arg float64) Operand     { return Operand{Int: 0, Flt: arg, Ref: nil, Cat: 'D'} }
func SetOpFloat(arg float32) Operand      { return Operand{Int: 0, Flt: float64(arg), Ref: nil, Cat: 'F'} }
func SetOpRef(obj *object.Object) Operand { return Operand{Int: 0, Flt: 0, Ref: obj, Cat: 'L'} }
func SetOpEmpty() Operand                 { return Operand{} }

// Aliases for above methods, using argument width

func SetOpInt64(arg int64) Operand     { return Operand{Int: arg, Flt: 0, Ref: nil, Cat: 'J'} }
func SetOpInt32(arg int32) Operand     { return Operand{Int: int64(arg), Flt: 0, Ref: nil, Cat: 'I'} }
func SetOpInt16(arg int16) Operand     { return Operand{Int: int64(arg), Flt: 0, Ref: nil, Cat: 'S'} }
func SetOpInt8(arg int8) Operand       { return Operand{Int: int64(arg), Flt: 0, Ref: nil, Cat: 'B'} }
func SetOpFloat64(arg float64) Operand { return Operand{Int: 0, Flt: arg, Ref: nil, Cat: 'D'} }
func SetOpFloat32(arg float32) Operand { return Operand{Int: 0, Flt: float64(arg), Ref: nil, Cat: 'F'} }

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
