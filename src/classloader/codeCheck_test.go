/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2025-6 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package classloader

import (
	"io"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/opcodes"
	"os"
	"strings"
	"sync"
	"testing"
)

// Helper function to create a basic constant pool
func createBasicCP() *CPool {
	CP := CPool{}
	CP.CpIndex = make([]CpEntry, 10)
	CP.CpIndex[0] = CpEntry{Type: 0, Slot: 0}
	return &CP
}

// Helper function to create a constant pool with a specific entry type
func createCPWithEntry(index int, entryType int) *CPool {
	CP := createBasicCP()
	if index < len(CP.CpIndex) {
		CP.CpIndex[index] = CpEntry{Type: uint16(entryType), Slot: 0}
	}
	return CP
}

// Helper function to capture stderr output during a test call
func captureStderr(fn func()) string {
	normalStderr := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		fn()
		return ""
	}
	os.Stderr = w
	defer func() {
		os.Stderr = normalStderr
	}()

	outCh := make(chan string, 1)
	go func() {
		msg, _ := io.ReadAll(r)
		_ = r.Close()
		outCh <- string(msg)
	}()

	fn()

	_ = w.Close()
	return <-outCh
}

// ==================== CheckCodeValidity Main Functions ====================

func TestCheckCodeValidity_NilCodePointer(t *testing.T) {
	globals.InitGlobals("test")

	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(nil, cp, 5, 6, af, nil)
	if err == nil {
		t.Fatalf("Expected error for nil codePtr, but got none")
	}
	if !strings.Contains(err.Error(), "ptr to code segment is nil") {
		t.Errorf("Expected specific error message, got: %s", err.Error())
	}
}

func TestCheckCodeValidity_EmptyCodeNonAbstract(t *testing.T) {
	globals.InitGlobals("test")

	var code []byte // nil code
	cp := createBasicCP()
	af := AccessFlags{ClassIsAbstract: false}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err == nil {
		t.Fatalf("Expected error for empty code in non-abstract class, but got none")
	}
	if !strings.Contains(err.Error(), "Empty code segment") {
		t.Errorf("Expected specific error message, got: %s", err.Error())
	}
}

func TestCheckCodeValidity_EmptyCodeAbstract(t *testing.T) {
	globals.InitGlobals("test")

	var code []byte // nil code
	cp := createBasicCP()
	af := AccessFlags{ClassIsAbstract: true}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("Expected no error for empty code in abstract class, but got: %s", err.Error())
	}
}

func TestCheckCodeValidity_NilConstantPool(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.NOP}

	err := CheckCodeValidity(&code, nil, 5, 6, AccessFlags{}, nil)
	if err == nil {
		t.Fatalf("Expected error for nil constant pool, but got none")
	}
	if !strings.Contains(err.Error(), "ptr to constant pool is nil") {
		t.Errorf("Expected specific error message, got: %s", err.Error())
	}
}

func TestCheckCodeValidity_EmptyConstantPool(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.NOP}
	cp := CPool{} // empty CP
	af := AccessFlags{}

	err := CheckCodeValidity(&code, &cp, 5, 6, af, nil)
	if err == nil {
		t.Fatalf("Expected error for empty constant pool, but got none")
	}
	if !strings.Contains(err.Error(), "empty constant pool") {
		t.Errorf("Expected specific error message, got: %s", err.Error())
	}
}

func TestCheckCodeValidity_ValidCode(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.NOP, opcodes.ACONST_NULL, opcodes.RETURN}
	cp := createBasicCP()
	af := AccessFlags{}
	methName := "testMethod()V"

	err := CheckCodeValidity(&code, cp, 5, 6, af, &methName)
	if err != nil {
		t.Errorf("Expected no error for valid code, but got: %s", err.Error())
	}
}

func TestCheckCodeValidity_InvalidBytecodeLength(t *testing.T) {
	globals.InitGlobals("test")

	// BIPUSH requires 1 additional byte but we don't provide it
	code := []byte{opcodes.BIPUSH}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Fatalf("Expected error for invalid bytecode length, but got none")
	}
	if !strings.Contains(err.Error(), "Invalid bytecode or argument") {
		t.Errorf("Expected specific error message, got: %s", err.Error())
	}
}

func TestArith_StackDecrement(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.IADD}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

// ==================== Instruction-Length & Helper Behavior via CheckCodeValidity ====================

func TestReturn1(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.NOP, opcodes.SWAP, opcodes.I2L, opcodes.RETURN}
	cp := createBasicCP()
	af := AccessFlags{}

	if err := CheckCodeValidity(&code, cp, 5, 6, af, nil); err != nil {
		t.Errorf("Expected valid 1-byte opcodes to pass, got: %v", err)
	}
}

func TestReturn2(t *testing.T) {
	globals.InitGlobals("test")

	cp := createBasicCP()
	af := AccessFlags{}

	valid := []byte{opcodes.RET, 0x01, opcodes.NOP}
	if err := CheckCodeValidity(&valid, cp, 5, 6, af, nil); err != nil {
		t.Errorf("Expected RET (2-byte opcode) to pass, got: %v", err)
	}

	truncated := []byte{opcodes.RET}
	if err := CheckCodeValidity(&truncated, cp, 5, 6, af, nil); err == nil {
		t.Errorf("Expected truncated RET to fail length check, but got none")
	}
}

func TestReturn3(t *testing.T) {
	globals.InitGlobals("test")

	cp := createBasicCP()
	af := AccessFlags{}

	valid := []byte{opcodes.IINC, 0x01, 0x01, opcodes.CHECKCAST, 0x00, 0x01, opcodes.NOP}
	if err := CheckCodeValidity(&valid, cp, 5, 6, af, nil); err != nil {
		t.Errorf("Expected 3-byte opcodes to pass, got: %v", err)
	}

	truncated := []byte{opcodes.IINC, 0x01}
	if err := CheckCodeValidity(&truncated, cp, 5, 6, af, nil); err == nil {
		t.Errorf("Expected truncated IINC to fail length check, but got none")
	}
}

func TestReturn5(t *testing.T) {
	globals.InitGlobals("test")

	cp := createBasicCP()
	af := AccessFlags{}

	valid := []byte{opcodes.JSR_W, 0x00, 0x00, 0x00, 0x01, opcodes.NOP}
	if err := CheckCodeValidity(&valid, cp, 5, 6, af, nil); err != nil {
		t.Errorf("Expected JSR_W (5-byte opcode) to pass, got: %v", err)
	}

	truncated := []byte{opcodes.JSR_W, 0x00, 0x00, 0x00}
	if err := CheckCodeValidity(&truncated, cp, 5, 6, af, nil); err == nil {
		t.Errorf("Expected truncated JSR_W to fail length check, but got none")
	}
}

func TestPushIntRet2(t *testing.T) {
	globals.InitGlobals("test")

	cp := createBasicCP()
	af := AccessFlags{}

	valid := []byte{opcodes.LDC, 0x01, opcodes.ALOAD, 0x02, opcodes.NOP}
	if err := CheckCodeValidity(&valid, cp, 5, 6, af, nil); err != nil {
		t.Errorf("Expected LDC/ALOAD (2-byte opcodes) to pass, got: %v", err)
	}

	truncated := []byte{opcodes.LDC}
	if err := CheckCodeValidity(&truncated, cp, 5, 6, af, nil); err == nil {
		t.Errorf("Expected truncated LDC to fail length check, but got none")
	}
}

func TestByteCodeIsForLongOrDouble_LongDoubleCodes(t *testing.T) {
	globals.InitGlobals("test")

	// Following DUP2 with a long/double opcode (after a non-32-bit-push predecessor)
	// should cause CheckCodeValidity to rewrite DUP2 to DUP.
	cases := []struct {
		name     string
		sequence []byte
	}{
		{"LCONST_0", []byte{opcodes.NOP, opcodes.DUP2, opcodes.LCONST_0}},
		{"LCONST_1", []byte{opcodes.NOP, opcodes.DUP2, opcodes.LCONST_1}},
		{"DCONST_0", []byte{opcodes.NOP, opcodes.DUP2, opcodes.DCONST_0}},
		{"DCONST_1", []byte{opcodes.NOP, opcodes.DUP2, opcodes.DCONST_1}},
		{"LDC2_W", []byte{opcodes.NOP, opcodes.DUP2, opcodes.LDC2_W, 0x00, 0x01}},
		{"LLOAD", []byte{opcodes.NOP, opcodes.DUP2, opcodes.LLOAD, 0x01}},
		{"DLOAD", []byte{opcodes.NOP, opcodes.DUP2, opcodes.DLOAD, 0x01}},
	}

	cp := createBasicCP()
	af := AccessFlags{}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code := append([]byte(nil), tc.sequence...)
			if err := CheckCodeValidity(&code, cp, 10, 6, af, nil); err != nil {
				t.Fatalf("CheckCodeValidity failed for %s: %v", tc.name, err)
			}
			if code[1] != opcodes.DUP {
				t.Errorf("Expected DUP2 to be converted to DUP before %s (0x%02X), got 0x%02X",
					tc.name, tc.sequence[2], code[1])
			}
		})
	}
}

func TestByteCodeIsForLongOrDouble_OtherCodes(t *testing.T) {
	globals.InitGlobals("test")

	// Following DUP2 with a non-long/double opcode should leave DUP2 unchanged.
	cases := []struct {
		name     string
		sequence []byte
	}{
		{"NOP", []byte{opcodes.NOP, opcodes.DUP2, opcodes.NOP}},
		{"ACONST_NULL", []byte{opcodes.NOP, opcodes.DUP2, opcodes.ACONST_NULL}},
		{"ICONST_M1", []byte{opcodes.NOP, opcodes.DUP2, opcodes.ICONST_M1}},
		{"ICONST_0", []byte{opcodes.NOP, opcodes.DUP2, opcodes.ICONST_0}},
		{"ICONST_1", []byte{opcodes.NOP, opcodes.DUP2, opcodes.ICONST_1}},
		{"ICONST_2", []byte{opcodes.NOP, opcodes.DUP2, opcodes.ICONST_2}},
		{"BIPUSH", []byte{opcodes.NOP, opcodes.DUP2, opcodes.BIPUSH, 0x01}},
		{"SIPUSH", []byte{opcodes.NOP, opcodes.DUP2, opcodes.SIPUSH, 0x00, 0x01}},
	}

	cp := createBasicCP()
	af := AccessFlags{}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code := append([]byte(nil), tc.sequence...)
			if err := CheckCodeValidity(&code, cp, 10, 6, af, nil); err != nil {
				t.Fatalf("CheckCodeValidity failed for %s: %v", tc.name, err)
			}
			if code[1] != opcodes.DUP2 {
				t.Errorf("Expected DUP2 to remain unchanged before %s (0x%02X), got 0x%02X",
					tc.name, tc.sequence[2], code[1])
			}
		})
	}
}

// ==================== Individual bytecode checks in alphabetical order of the instructions ========

// ACONST_NULL
func TestCheckAconstnull_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.ACONST_NULL}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

// ANEWARRAY
func TestAnewarrayInvalidReference(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.ANEWARRAY, 0x00, 0x01, 0x00}
	cp := CPool{}
	cp.CpIndex = make([]CpEntry, 10)
	cp.CpIndex[0] = CpEntry{Type: 0, Slot: 0}
	cp.CpIndex[1] = CpEntry{Type: FieldRef, Slot: 0} // should be class or interface
	cp.FieldRefs = make([]ResolvedFieldEntry, 1)
	cp.FieldRefs[0] = ResolvedFieldEntry{}
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, &cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Fatalf("Expected error for invalid reference in ANEWARRAY, but got none")
	}
	if !strings.Contains(err.Error(), "Invalid bytecode") {
		t.Errorf("Expected error message to contain 'Invalid bytecode', got: %s", err.Error())
	}
}

func TestAnewarray_Interface(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.ANEWARRAY, 0x00, 0x01}
	cp := createCPWithEntry(1, int(Interface))
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed for ANEWARRAY with Interface: %v", err)
	}
}

func TestCheckAnewarray_InvalidCPSlot(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.ANEWARRAY, 0x00, 0xFF}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for invalid ANEWARRAY CP slot, but got none")
	}
}

// BIPUSH
func TestCheckBipush_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.BIPUSH, 0x42}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

func TestCheckBipush_ValidLength(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.BIPUSH, 0x42, opcodes.NOP}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("Expected BIPUSH followed by NOP to succeed, got: %v", err)
	}
}

func TestCheckBipush_InsufficientLength(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.BIPUSH} // BIPUSH with missing byte
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for insufficient BIPUSH length, but got none")
	}
}

// DUP
func TestDup_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.DUP}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

func TestDup(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.ICONST_0, opcodes.DUP, opcodes.DUP_X1, opcodes.DUP_X2, opcodes.RETURN}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed for DUP/DUP_X1/DUP_X2: %v", err)
	}
}

// DUP2
func TestDup2_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.LCONST_0, opcodes.DUP2, opcodes.NOP}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

func TestDup2_HighLevel2(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.ICONST_0, opcodes.DUP2}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
	if code[1] != opcodes.DUP2 {
		t.Errorf("Expected DUP2 after 32-bit push to remain DUP2, got: 0x%x", code[1])
	}
}

func TestDup2_LongDoubleOperation(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.NOP, opcodes.DUP2, opcodes.LADD}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Fatalf("CheckCodeValidity failed: %v", err)
	}
	// Check that DUP2 was converted to DUP
	if code[1] != opcodes.DUP {
		t.Errorf("Expected DUP2 to be converted to DUP, got: 0x%x", code[1])
	}
}

func TestDup2_RegularOperation(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.DUP2, opcodes.IADD}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Fatalf("CheckCodeValidity failed: %v", err)
	}
	if code[0] != opcodes.DUP2 {
		t.Errorf("Expected DUP2 to remain unchanged before IADD, got: 0x%x", code[0])
	}
}

func TestDupInstructionsAtEndOfCode(t *testing.T) {
	globals.InitGlobals("test")

	tests := []struct {
		name   string
		opcode byte
	}{
		{name: "DUP2", opcode: opcodes.DUP2},
		{name: "DUP2_X1", opcode: opcodes.DUP2_X1},
		{name: "DUP2_X2", opcode: opcodes.DUP2_X2},
	}

	cp := createBasicCP()
	af := AccessFlags{}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			code := []byte{test.opcode}
			if err := CheckCodeValidity(&code, cp, 5, 6, af, nil); err != nil {
				t.Fatalf("CheckCodeValidity failed: %v", err)
			}
			if code[0] != test.opcode {
				t.Errorf("Expected opcode 0x%x to remain unchanged, got: 0x%x", test.opcode, code[0])
			}
		})
	}
}

// DUP2_X1
func TestDup2_X1_Preceding(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.LADD, opcodes.DUP2_X1, opcodes.NOP}
	cp := createBasicCP()
	af := AccessFlags{}

	if err := CheckCodeValidity(&code, cp, 5, 6, af, nil); err != nil {
		t.Fatalf("CheckCodeValidity failed: %v", err)
	}
	if code[1] != opcodes.DUP_X1 {
		t.Errorf("Expected DUP2_X1 to be converted to DUP_X1, got: 0x%x", code[1])
	}
}

func TestDup2_X1_Following(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.NOP, opcodes.DUP2_X1, opcodes.LADD}
	cp := createBasicCP()
	af := AccessFlags{}

	if err := CheckCodeValidity(&code, cp, 5, 6, af, nil); err != nil {
		t.Fatalf("CheckCodeValidity failed: %v", err)
	}
	if code[1] != opcodes.DUP_X1 {
		t.Errorf("Expected DUP2_X1 to be converted to DUP_X1, got: 0x%x", code[1])
	}
}

func TestCheckDup2x1_64Bit(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.LCONST_0, opcodes.DUP2_X1}
	cp := createBasicCP()
	af := AccessFlags{}

	if err := CheckCodeValidity(&code, cp, 5, 6, af, nil); err != nil {
		t.Fatalf("CheckCodeValidity failed: %v", err)
	}
	if code[1] != opcodes.DUP_X1 {
		t.Errorf("Expected opcode at index 1 to be converted to DUP_X1 (0x%02X), got 0x%02X", opcodes.DUP_X1, code[1])
	}
}

func TestCheckDup2x1_Next64Bit(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.NOP, opcodes.DUP2_X1, opcodes.LCONST_0}
	cp := createBasicCP()
	af := AccessFlags{}

	if err := CheckCodeValidity(&code, cp, 5, 6, af, nil); err != nil {
		t.Fatalf("CheckCodeValidity failed: %v", err)
	}
	if code[1] != opcodes.DUP_X1 {
		t.Errorf("Expected opcode at index 1 to be converted to DUP_X1 (0x%02X), got 0x%02X", opcodes.DUP_X1, code[1])
	}
}

func TestCheckDup2x1_32Bit(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.ICONST_0, opcodes.DUP2_X1}
	cp := createBasicCP()
	af := AccessFlags{}

	if err := CheckCodeValidity(&code, cp, 5, 6, af, nil); err != nil {
		t.Fatalf("CheckCodeValidity failed: %v", err)
	}
	if code[1] != opcodes.DUP2_X1 {
		t.Errorf("Expected opcode at index 1 to remain DUP2_X1, got 0x%02X", code[1])
	}
}

// DUP2_X2
func TestDup2_X2_Preceding(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.LADD, opcodes.DUP2_X2, opcodes.NOP}
	cp := createBasicCP()
	af := AccessFlags{}

	if err := CheckCodeValidity(&code, cp, 5, 6, af, nil); err != nil {
		t.Fatalf("CheckCodeValidity failed: %v", err)
	}
	if code[1] != opcodes.DUP_X2 {
		t.Errorf("Expected DUP2_X2 to be converted to DUP_X2, got: 0x%x", code[1])
	}
}

func TestDup2_X2_Following(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.NOP, opcodes.DUP2_X2, opcodes.LADD}
	cp := createBasicCP()
	af := AccessFlags{}

	if err := CheckCodeValidity(&code, cp, 5, 6, af, nil); err != nil {
		t.Fatalf("CheckCodeValidity failed: %v", err)
	}
	if code[1] != opcodes.DUP_X2 {
		t.Errorf("Expected DUP2_X2 to be converted to DUP_X2, got: 0x%x", code[1])
	}
}

func TestCheckDup2x2_64Bit(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.LCONST_0, opcodes.DUP2_X2}
	cp := createBasicCP()
	af := AccessFlags{}

	if err := CheckCodeValidity(&code, cp, 5, 6, af, nil); err != nil {
		t.Fatalf("CheckCodeValidity failed: %v", err)
	}
	if code[1] != opcodes.DUP_X2 {
		t.Errorf("Expected opcode at index 1 to be converted to DUP_X2 (0x%02X), got 0x%02X", opcodes.DUP_X2, code[1])
	}
}

func TestCheckDup2x2_Next64Bit(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.NOP, opcodes.DUP2_X2, opcodes.LCONST_0}
	cp := createBasicCP()
	af := AccessFlags{}

	if err := CheckCodeValidity(&code, cp, 5, 6, af, nil); err != nil {
		t.Fatalf("CheckCodeValidity failed: %v", err)
	}
	if code[1] != opcodes.DUP_X2 {
		t.Errorf("Expected opcode at index 1 to be converted to DUP_X2 (0x%02X), got 0x%02X", opcodes.DUP_X2, code[1])
	}
}

func TestCheckDup2x2_32Bit(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.ICONST_0, opcodes.DUP2_X2}
	cp := createBasicCP()
	af := AccessFlags{}

	if err := CheckCodeValidity(&code, cp, 5, 6, af, nil); err != nil {
		t.Fatalf("CheckCodeValidity failed: %v", err)
	}
	if code[1] != opcodes.DUP2_X2 {
		t.Errorf("Expected opcode at index 1 to remain DUP2_X2, got 0x%02X", code[1])
	}
}

// FCONST_0
func TestPushFloat0_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.FCONST_0}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

// FLOAD
func TestPushFloatRet2_StackIncrement(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.FLOAD, 0x01}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 10, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

// FSTORE
func TestStore_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.FSTORE, 0x01}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 10, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

// FSTORE_0
func TestStore0_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.FSTORE_0}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 10, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

// GETFIELD
func TestCheckGetfield_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.GETFIELD, 0x00, 0x01}
	cp := createCPWithEntry(1, int(FieldRef))
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

func TestCheckGetfield_ValidFieldRef(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.GETFIELD, 0x00, 0x01, opcodes.NOP}
	cp := createCPWithEntry(1, FieldRef)
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("Expected GETFIELD with valid field ref to pass, got: %v", err)
	}
}

func TestCheckGetfield_InvalidCPSlot(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.GETFIELD, 0x00, 0xFF}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for invalid GETFIELD CP slot, but got none")
	}
}

func TestCodeCheckGetfield(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.GETFIELD, 0x00, 0x01}
	cp := createCPWithEntry(1, MethodRef) // should be a field ref
	af := AccessFlags{}

	var err error
	errMsg := captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("GETFIELD: Expected error but did not get one.")
	}
	if !strings.Contains(errMsg, "java.lang.VerifyError") || !strings.Contains(errMsg, "not a field reference") {
		t.Errorf("GETFIELD: Did not get expected error message, got: %s", errMsg)
	}
}

// GETSTATIC
func TestCheckGetstatic_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.GETSTATIC, 0x00, 0x01}
	cp := createCPWithEntry(1, int(FieldRef))
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("GETSTATIC CheckCodeValidity failed: %v", err)
	}
}

func TestCheckGetstatic_ValidFieldRef(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.GETSTATIC, 0x00, 0x01, opcodes.NOP}
	cp := createCPWithEntry(1, FieldRef)
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("GETSTATIC: Expected valid field ref to pass, got: %v", err)
	}
}

func TestCheckGetstatic_InvalidCPSlot(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.GETSTATIC, 0x00, 0xFF}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for invalid GETSTATIC CP slot, but got none")
	}
}

func TestCodeCheckGetStatic(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.GETSTATIC, 0x00, 0x01}
	cp := createCPWithEntry(1, MethodRef) // should be a field ref
	af := AccessFlags{}

	var err error
	errMsg := captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("GETSTATIC: Expected error but did not get one.")
	}
	if !strings.Contains(errMsg, "java.lang.VerifyError") || !strings.Contains(errMsg, "not a field reference") {
		t.Errorf("GETSTATIC: Did not get expected error message, got: %s", errMsg)
	}
}

// GOTO
func TestCheckGoto_ValidJump(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.GOTO, 0x00, 0x03, 0x00, 0x00, 0x00, 0x00} // GOTO +3
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

func TestCheckGoto_InvalidJumpNegative(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.GOTO, 0xFF, 0xFE} // GOTO -2 (invalid)
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for invalid GOTO jump, but got none")
	}
}

func TestCheckGoto_InvalidJumpOutOfBounds(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.GOTO, 0x00, 0x10} // GOTO +16 (out of bounds)
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for out-of-bounds GOTO jump, but got none")
	}
}

// GOTO_W
func TestCheckGotow_ValidJump(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.GOTO_W, 0x00, 0x00, 0x00, 0x05, 0x00} // GOTO_W +5
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 10, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

func TestCheckGotow_InvalidJumpFOrward(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.GOTO_W, 0x00, 0x00, 0x00, 0x05} // jump +5 is outside code
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 10, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected an error because forward jump is too large")
	}
}

func TestCheckGotow_InvalidJumpNegative(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.NOP, opcodes.GOTO_W, 0xFF, 0xFF, 0xFF, 0xFE} // jump beyond start
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 10, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected CheckCodeValidity to fail for invalid GOTO_W jump")
	}
}

func TestCheckGotow_IllegalJump(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.GOTO_W, 0x7F, 0xFF, 0xFF, 0xFF}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for out-of-bounds GOTO_W jump, but got none")
	}
}

// ICONST_0
func TestIconst0_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.ICONST_0}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

// IF_ACMPEQ
func TestCheckIfAcmpeq_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.IF_ACMPEQ, 0x00, 0x03, 0x00, 0x00, 0x00}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

func TestCheckIf_IllegalJump(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.IF_ACMPEQ, 0x7F, 0xFF}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for out-of-bounds IF_ACMPEQ jump, but got none")
	}
}

// IFEQ
func TestCheckIfeq_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.IFEQ, 0x00, 0x03, 0x00, 0x00, 0x00, 0x00}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

func TestCheckIfzero_IllegalJump(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.IFEQ, 0x7F, 0xFF}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for out-of-bounds IFEQ jump, but got none")
	}
}

// ILOAD
func TestCheckIload_Normal(t *testing.T) {
	globals.InitGlobals("test")

	cp := createBasicCP()
	af := AccessFlags{}

	valid := []byte{opcodes.ILOAD, 0x01, opcodes.NOP}
	if err := CheckCodeValidity(&valid, cp, 5, 6, af, nil); err != nil {
		t.Errorf("CheckCodeValidity failed for normal ILOAD: %v", err)
	}

	truncated := []byte{opcodes.ILOAD}
	if err := CheckCodeValidity(&truncated, cp, 5, 6, af, nil); err == nil {
		t.Errorf("Expected truncated ILOAD to fail, but got none")
	}
}

func TestCheckIload_Wide(t *testing.T) {
	globals.InitGlobals("test")

	cp := createBasicCP()
	af := AccessFlags{}

	// WIDE ILOAD consumes 3 bytes for ILOAD and resets wideInEffect so the second ILOAD consumes 2 bytes.
	valid := []byte{opcodes.WIDE, opcodes.ILOAD, 0x00, 0x01, opcodes.ILOAD, 0x02}
	if err := CheckCodeValidity(&valid, cp, 5, 6, af, nil); err != nil {
		t.Errorf("CheckCodeValidity failed for WIDE ILOAD followed by normal ILOAD: %v", err)
	}

	// WIDE ILOAD with only 1 operand byte should fail because wide ILOAD requires 2 operand bytes (total 3).
	truncated := []byte{opcodes.WIDE, opcodes.ILOAD, 0x01}
	if err := CheckCodeValidity(&truncated, cp, 5, 6, af, nil); err == nil {
		t.Errorf("Expected truncated WIDE ILOAD to fail, but got none")
	}
}

func TestCheckIload_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.ILOAD, 0x01}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed for ILOAD: %v", err)
	}
}

// ILOAD_0
func TestCheckIload0Valid(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.ILOAD_0}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 10, 6, af, nil)
	if err != nil {
		t.Errorf("CheckIload0Valid failed: %v", err)
	}
}

func TestCheckIload0Invalid(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.ILOAD_0}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 10, 0, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for ILOAD_0 with MaxLocals=0, but got none")
	}
}

// ILOAD_1
func TestCheckIload1Valid(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.ILOAD_1}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 10, 6, af, nil)
	if err != nil {
		t.Errorf("CheckIload1Valid failed: %v", err)
	}
}

func TestCheckIload1Invalid(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.ILOAD_1}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 10, 1, af, nil)
	})
	if err == nil {
		t.Errorf("CheckIload1Invalid failed to return error")
	}
}

// ILOAD_2
func TestCheckIload2Valid(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.ILOAD_2}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 10, 6, af, nil)
	if err != nil {
		t.Errorf("CheckIload2Valid failed: %v", err)
	}
}

func TestCheckIload2Invalid(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.ILOAD_2}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 10, 1, af, nil)
	})
	if err == nil {
		t.Errorf("CheckIload2Invalid failed to return error")
	}
}

// ILOAD_3
func TestCheckIload3Valid(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.ILOAD_3}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 10, 6, af, nil)
	if err != nil {
		t.Errorf("CheckIload3Valid failed: %v", err)
	}
}

func TestCheckIload3Invalid(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.ILOAD_3}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 10, 1, af, nil)
	})
	if err == nil {
		t.Errorf("CheckIload3Invalid failed to return error")
	}
}

// INVOKEDYNAMIC 0xBA
func TestCheckInvokedynamic_Success(t *testing.T) {
	globals.InitGlobals("test")

	cp := CPool{
		CpIndex: []CpEntry{
			{Type: 0, Slot: 0},             // 0 dummy
			{Type: InvokeDynamic, Slot: 0}, // 1: InvokeDynamic entry
			{Type: NameAndType, Slot: 0},   // 2: NameAndType entry
			{Type: UTF8, Slot: 0},
			{Type: UTF8, Slot: 1},
		},
		InvokeDynamics: []InvokeDynamicEntry{
			{BootstrapIndex: 0, NameAndType: 2},
		},
		Bootstraps: []BootstrapMethod{
			{MethodRef: 0, Args: []uint16{}},
		},
		NameAndTypes: []NameAndTypeEntry{
			{NameIndex: 3, DescIndex: 4},
		},
		Utf8Refs: []string{"name", "desc"},
	}
	code := []byte{opcodes.INVOKEDYNAMIC, 0x00, 0x01, 0x00, 0x00, opcodes.NOP}
	af := AccessFlags{}

	if err := CheckCodeValidity(&code, &cp, 5, 6, af, nil); err != nil {
		t.Errorf("Expected INVOKEDYNAMIC to succeed, got: %v", err)
	}
}

func TestCheckInvokedynamic_InvalidCPslot(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKEDYNAMIC, 0x00, 0xFF, 0x00, 0x00}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	errMsg := captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for invalid INVOKEDYNAMIC CP slot, but got none")
	}
	if !strings.Contains(errMsg, "invalid CP slot") {
		t.Errorf("Expected trace error about invalid CP slot, got: %s", errMsg)
	}
}

func TestCheckInvokedynamic_InvalidEntryType(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKEDYNAMIC, 0x00, 0x01, 0x00, 0x00}
	cp := createCPWithEntry(1, 99) // invalid type
	af := AccessFlags{}

	var err error
	errMsg := captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for invalid INVOKEDYNAMIC CP entry type, but got none")
	}
	if !strings.Contains(errMsg, "Invalid CP entry type") {
		t.Errorf("Expected trace error about invalid CP entry type, got: %s", errMsg)
	}
}

func TestCheckInvokedynamic_InvalidInvokeDynamicSlot(t *testing.T) {
	globals.InitGlobals("test")

	cp := &CPool{
		CpIndex:        []CpEntry{{0, 0}, {InvokeDynamic, 1}}, // Slot 1 is out of bounds
		InvokeDynamics: []InvokeDynamicEntry{},                // Empty
	}
	code := []byte{opcodes.INVOKEDYNAMIC, 0x00, 0x01, 0x00, 0x00}
	af := AccessFlags{}

	var err error
	errMsg := captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for invalid InvokeDynamic slot, but got none")
	}
	if !strings.Contains(errMsg, "invalid InvokeDynamic slot") {
		t.Errorf("Expected trace error about invalid InvokeDynamic slot, got: %s", errMsg)
	}
}

func TestCheckInvokedynamic_InvalidBootstrapIndex(t *testing.T) {
	globals.InitGlobals("test")

	cp := &CPool{
		CpIndex:        []CpEntry{{0, 0}, {InvokeDynamic, 0}},
		InvokeDynamics: []InvokeDynamicEntry{{BootstrapIndex: 5, NameAndType: 0}}, // BSM 5 out of bounds
		Bootstraps:     []BootstrapMethod{},
	}
	code := []byte{opcodes.INVOKEDYNAMIC, 0x00, 0x01, 0x00, 0x00}
	af := AccessFlags{}

	var err error
	errMsg := captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for invalid BootstrapIndex, but got none")
	}
	if !strings.Contains(errMsg, "invalid BootstrapIndex") {
		t.Errorf("Expected trace error about invalid BootstrapIndex, got: %s", errMsg)
	}
}

func TestCheckInvokedynamic_InvalidNameAndTypeIndex(t *testing.T) {
	globals.InitGlobals("test")

	cp := &CPool{
		CpIndex:        []CpEntry{{0, 0}, {InvokeDynamic, 0}},
		InvokeDynamics: []InvokeDynamicEntry{{BootstrapIndex: 0, NameAndType: 5}}, // NAT 5 out of bounds
		Bootstraps:     []BootstrapMethod{{MethodRef: 0, Args: []uint16{}}},
	}
	code := []byte{opcodes.INVOKEDYNAMIC, 0x00, 0x01, 0x00, 0x00}
	af := AccessFlags{}

	var err error
	errMsg := captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for invalid NAT index, but got none")
	}
	if !strings.Contains(errMsg, "invalid NameAndType index") {
		t.Errorf("Expected trace error about invalid NameAndType index, got: %s", errMsg)
	}
}

func TestCheckInvokedynamic_InvalidNameAndTypeType(t *testing.T) {
	globals.InitGlobals("test")

	cp := &CPool{
		CpIndex: []CpEntry{
			{0, 0},
			{InvokeDynamic, 0}, // Slot 1 points to InvokeDynamic
			{0, 0},             // Slot 2: NAT index 2 points here (not NAT type)
		},
		InvokeDynamics: []InvokeDynamicEntry{{BootstrapIndex: 0, NameAndType: 2}},
		Bootstraps:     []BootstrapMethod{{MethodRef: 0, Args: []uint16{}}},
	}
	code := []byte{opcodes.INVOKEDYNAMIC, 0x00, 0x01, 0x00, 0x00}
	af := AccessFlags{}

	var err error
	errMsg := captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for invalid NAT type, but got none")
	}
	if !strings.Contains(errMsg, "invalid NameAndType index") {
		t.Errorf("Expected trace error about invalid NameAndType index, got: %s", errMsg)
	}
}

func TestCheckInvokedynamic_InvalidNATDescriptorIndex(t *testing.T) {
	globals.InitGlobals("test")

	cp := &CPool{
		CpIndex: []CpEntry{
			{0, 0},
			{InvokeDynamic, 0},
			{NameAndType, 0},
			{UTF8, 0},
			{MethodRef, 1}, // should be UTF8
		},
		InvokeDynamics: []InvokeDynamicEntry{{BootstrapIndex: 0, NameAndType: 2}},
		Bootstraps:     []BootstrapMethod{{MethodRef: 0, Args: []uint16{}}},
		NameAndTypes:   []NameAndTypeEntry{{NameIndex: 3, DescIndex: 4}}, // DescIndex 4 doesn't point to a UTF8
		Utf8Refs:       []string{"name"},
	}
	code := []byte{opcodes.INVOKEDYNAMIC, 0x00, 0x01, 0x00, 0x00}
	af := AccessFlags{}

	var err error
	errMsg := captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for invalid NAT DescIndex, but got none")
	}
	if !strings.Contains(errMsg, "invalid NameAndType name or descriptor field") {
		t.Errorf("Expected trace error about invalid NameAndType descriptor field, got: %s", errMsg)
	}
}

// INVOKEINTERFACE
func createValidInvokeinterfaceCP() *CPool {
	return &CPool{
		CpIndex: []CpEntry{
			{Type: 0, Slot: 0},
			{Type: Interface, Slot: 0},
			{Type: ClassRef, Slot: 0},
			{Type: NameAndType, Slot: 0},
			{Type: UTF8, Slot: 0},
			{Type: UTF8, Slot: 1},
		},
		InterfaceRefs: []InterfaceRefEntry{
			{ClassIndex: 2, NameAndType: 3},
		},
		ClassRefs: []uint32{0},
		NameAndTypes: []NameAndTypeEntry{
			{NameIndex: 4, DescIndex: 5},
		},
		Utf8Refs: []string{"ifaceMethod", "()V"},
	}
}

func TestCheckInvokeinterface_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKEINTERFACE, 0x00, 0x01, 0x02, 0x00}
	cp := createValidInvokeinterfaceCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

func TestCheckInvokeinterface_ValidInterface(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKEINTERFACE, 0x00, 0x01, 0x02, 0x00, opcodes.NOP}
	cp := createValidInvokeinterfaceCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("Expected valid INVOKEINTERFACE followed by NOP to pass, got: %v", err)
	}
}

func TestCheckInvokeinterface_InvalidCPSlot(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKEINTERFACE, 0x00, 0xFF, 0x02, 0x00}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for invalid INVOKEINTERFACE CP slot, but got none")
	}
}

func TestCheckInvokeinterface_ZeroCountByte(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKEINTERFACE, 0x00, 0x01, 0x00, 0x00}
	cp := createCPWithEntry(1, int(Interface))
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for zero count byte in INVOKEINTERFACE, but got none")
	}
}

func TestCheckInvokeinterface_NonZeroZeroByte(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKEINTERFACE, 0x00, 0x01, 0x02, 0x01}
	cp := createCPWithEntry(1, int(Interface))
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for non-zero zero byte in INVOKEINTERFACE, but got none")
	}
}

func TestCheckInvokeinterface_InvalidEntryType(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKEINTERFACE, 0x00, 0x01, 0x02, 0x00}
	cp := createCPWithEntry(1, int(FieldRef)) // should be Interface
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for non-interface entry in INVOKEINTERFACE, but got none")
	}
}

func TestCheckInvokeinterface_InterfaceRefsSlotOutOfBounds(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKEINTERFACE, 0x00, 0x01, 0x02, 0x00}
	cp := createCPWithEntry(1, int(Interface)) // InterfaceRefs is empty
	af := AccessFlags{}

	var err error
	errMsg := captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for InterfaceRefs slot out of bounds, but got none")
	}
	if !strings.Contains(errMsg, "exceeds size of CP.InterfaceRefs slice") {
		t.Errorf("Expected trace error about CP.InterfaceRefs slice, got: %s", errMsg)
	}
}

func TestCheckInvokeinterface_InvalidInterfaceClassRef(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKEINTERFACE, 0x00, 0x01, 0x02, 0x00}
	cp := createValidInvokeinterfaceCP()
	cp.InterfaceRefs[0].ClassIndex = 99 // out of bounds
	af := AccessFlags{}

	var err error
	errMsg := captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for invalid interfaceRef, but got none")
	}
	if !strings.Contains(errMsg, "interfaceRef (99) exceeds size of meth.CP.CpIndex slice") {
		t.Errorf("Expected trace error about invalid interfaceRef, got: %s", errMsg)
	}
}

func TestCheckInvokeinterface_InvalidInterfaceClassRefType(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKEINTERFACE, 0x00, 0x01, 0x02, 0x00}
	cp := createValidInvokeinterfaceCP()
	cp.CpIndex[2].Type = UTF8 // should be ClassRef
	af := AccessFlags{}

	var err error
	errMsg := captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for non-ClassRef interfaceRef, but got none")
	}
	if !strings.Contains(errMsg, "is not a ClassRef CP entry") {
		t.Errorf("Expected trace error about ClassRef CP entry, got: %s", errMsg)
	}
}

func TestCheckInvokeinterface_ClassRefsSlotOutOfBounds(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKEINTERFACE, 0x00, 0x01, 0x02, 0x00}
	cp := createValidInvokeinterfaceCP()
	cp.CpIndex[2].Slot = 5 // out of bounds for ClassRefs
	af := AccessFlags{}

	var err error
	errMsg := captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for ClassRefs slot out of bounds, but got none")
	}
	if !strings.Contains(errMsg, "exceeds size of CP.ClassRefs slice") {
		t.Errorf("Expected trace error about CP.ClassRefs slice, got: %s", errMsg)
	}
}

func TestCheckInvokeinterface_InvalidNameAndTypeIndex(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKEINTERFACE, 0x00, 0x01, 0x02, 0x00}
	cp := createValidInvokeinterfaceCP()
	cp.InterfaceRefs[0].NameAndType = 0 // invalid CP index
	af := AccessFlags{}

	var err error
	errMsg := captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for invalid NameAndType index, but got none")
	}
	if !strings.Contains(errMsg, "NameAndType index (0) exceeds size of meth.CP.CpIndex slice") {
		t.Errorf("Expected trace error about invalid NameAndType index, got: %s", errMsg)
	}
}

func TestCheckInvokeinterface_InvalidNameAndTypeType(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKEINTERFACE, 0x00, 0x01, 0x02, 0x00}
	cp := createValidInvokeinterfaceCP()
	cp.CpIndex[3].Type = UTF8 // should be NameAndType
	af := AccessFlags{}

	var err error
	errMsg := captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for non-NameAndType CP entry, but got none")
	}
	if !strings.Contains(errMsg, "is not a NameAndType CP entry") {
		t.Errorf("Expected trace error about NameAndType CP entry, got: %s", errMsg)
	}
}

func TestCheckInvokeinterface_NameAndTypesSlotOutOfBounds(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKEINTERFACE, 0x00, 0x01, 0x02, 0x00}
	cp := createValidInvokeinterfaceCP()
	cp.CpIndex[3].Slot = 5 // out of bounds for NameAndTypes
	af := AccessFlags{}

	var err error
	errMsg := captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for NameAndTypes slot out of bounds, but got none")
	}
	if !strings.Contains(errMsg, "exceeds size of CP.NameAndTypes slice") {
		t.Errorf("Expected trace error about CP.NameAndTypes slice, got: %s", errMsg)
	}
}

// INVOKESPECIAL
func TestCheckInvokespecial_ValidMethodRef(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKESPECIAL, 0x00, 0x01}
	cp := createCPWithEntry(1, MethodRef)
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 10, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

func TestCheckInvokespecial_InterfaceMethodRef(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKESPECIAL, 0x00, 0x01}
	cp := createCPWithEntry(1, int(Interface))
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 10, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed for INVOKESPECIAL with Interface: %v", err)
	}
}

func TestCheckInvokespecial_InvalidType(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKESPECIAL, 0x00, 0x01}
	cp := createCPWithEntry(1, int(FieldRef)) // should be MethodRef or Interface
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 10, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for non-method ref in INVOKESPECIAL, but got none")
	}
}

func TestCheckInvokespecial_InvalidCPSlot(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKESPECIAL, 0x00, 0xFF}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 10, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected CheckCodeValidity to fail for invalid INVOKESPECIAL CP slot")
	}
}

// INVOKESTATIC
func TestCheckInvokestatic_ValidMethodRef(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKESTATIC, 0x00, 0x01}
	cp := createCPWithEntry(1, MethodRef)
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 10, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

func TestCheckInvokestatic_InterfaceMethodRef(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKESTATIC, 0x00, 0x01}
	cp := createCPWithEntry(1, int(Interface))
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 10, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed for INVOKESTATIC with Interface: %v", err)
	}
}

func TestCheckInvokestatic_InvalidType(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKESTATIC, 0x00, 0x01}
	cp := createCPWithEntry(1, int(FieldRef)) // should be MethodRef or Interface
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 10, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for non-method ref in INVOKESTATIC, but got none")
	}
}

func TestCheckInvokestatic_InvalidCPSlot(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKESTATIC, 0x00, 0xFF}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 10, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected CheckCodeValidity to fail for invalid INVOKESTATIC CP slot")
	}
}

// INVOKEVIRTUAL
func TestCheckInvokevirtual_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKEVIRTUAL, 0x00, 0x01}
	cp := createCPWithEntry(1, int(MethodRef))
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

func TestCheckInvokevirtual_InvalidCPSlot(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKEVIRTUAL, 0x00, 0xFF}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for invalid INVOKEVIRTUAL CP slot, but got none")
	}
}

func TestNewInvokevirtualInvalidMethRef(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.INVOKEVIRTUAL, 0x00, 0x01}
	cp := CPool{}
	cp.CpIndex = make([]CpEntry, 10)
	cp.CpIndex[0] = CpEntry{Type: 0, Slot: 0}
	cp.CpIndex[1] = CpEntry{Type: ClassRef, Slot: 0} // should be a method ref
	cp.FieldRefs = make([]ResolvedFieldEntry, 1)
	cp.FieldRefs[0] = ResolvedFieldEntry{
		ClName:  "testClass",
		FldName: "testField",
		FldType: "I",
	}
	af := AccessFlags{}

	var err error
	errMsg := captureStderr(func() {
		err = CheckCodeValidity(&code, &cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("INVOKEVIRTUAL: Expected error but did not get one.")
	}
	if errMsg == "" {
		t.Errorf("INVOKEVIRTUAL: Expected error trace but did not get one.")
	}
	if !strings.Contains(errMsg, "java.lang.VerifyError") || !strings.Contains(errMsg, "not a method reference") {
		t.Errorf("INVOKEVIRTUAL: Did not get expected error message, got:\n %s", errMsg)
	}
}

// ISTORE
func TestIstore_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.ISTORE, 0x01}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 10, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

// ISTORE_0
func TestIstore0_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.ISTORE_0}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 10, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

// LDC_W
func TestPushIntRet3_StackIncrement(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.LDC_W, 0x00, 0x01}
	cp := CPool{}
	cp.CpIndex = make([]CpEntry, 10)
	cp.CpIndex[0] = CpEntry{Type: 0, Slot: 0}
	cp.CpIndex[1] = CpEntry{Type: IntConst, Slot: 0}
	cp.IntConsts = []int32{42}
	af := AccessFlags{}

	err := CheckCodeValidity(&code, &cp, 10, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

// LLOAD_0
func TestCheckLload0Valid(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.LLOAD_0}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 10, 6, af, nil)
	if err != nil {
		t.Errorf("CheckLload0Valid failed: %v", err)
	}
}

func TestCheckLload0Invalid(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.LLOAD_0}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 10, 1, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for LLOAD_0 with MaxLocals=1, but got none")
	}
}

// LLOAD_1
func TestCheckLload1Valid(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.LLOAD_1}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 10, 6, af, nil)
	if err != nil {
		t.Errorf("CheckLload1Valid failed: %v", err)
	}
}

func TestCheckLload1Invalid(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.LLOAD_1}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 10, 1, af, nil)
	})
	if err == nil {
		t.Errorf("CheckLload1Invalid failed to return error")
	}
}

// LLOAD_2
func TestCheckLload2Valid(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.LLOAD_2}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 10, 6, af, nil)
	if err != nil {
		t.Errorf("CheckLload2Valid failed: %v", err)
	}
}

func TestCheckLload2Invalid(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.LLOAD_2}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 10, 1, af, nil)
	})
	if err == nil {
		t.Errorf("CheckLload2Invalid failed to return error")
	}
}

// LLOAD_3
func TestCheckLload3Valid(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.LLOAD_3}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 10, 6, af, nil)
	if err != nil {
		t.Errorf("CheckLload3Valid failed: %v", err)
	}
}

func TestCheckLload3Invalid(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.LLOAD_3}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 10, 1, af, nil)
	})
	if err == nil {
		t.Errorf("CheckLload3Invalid failed to return error")
	}
}

// LOOKUPSWITCH
func TestLookupswitch_ZeroPadding(t *testing.T) {
	globals.InitGlobals("test")

	// LOOKUPSWITCH at position 3 (PC+1=4, already 4-byte aligned, no padding)
	code := []byte{
		0x00, 0x00, 0x00,
		opcodes.LOOKUPSWITCH,
		0x00, 0x00, 0x00, 0x10, // default offset
		0x00, 0x00, 0x00, 0x02, // npairs = 2
		0x00, 0x00, 0x00, 0x01, // match1 = 1
		0x00, 0x00, 0x00, 0x20, // offset1 = 32
		0x00, 0x00, 0x00, 0x05, // match2 = 5
		0x00, 0x00, 0x00, 0x30, // offset2 = 48
	}

	err := CheckCodeValidity(&code, createBasicCP(), 10, 6, AccessFlags{}, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed for zero padding case: %v", err)
	}
}

func TestLookupswitch_OneBytePadding(t *testing.T) {
	globals.InitGlobals("test")

	// LOOKUPSWITCH at position 0 (PC+1=1, needs 3 padding bytes)
	code := []byte{
		opcodes.LOOKUPSWITCH,
		0x00, 0x00, 0x00, // 3 padding bytes
		0x00, 0x00, 0x00, 0x18, // default offset
		0x00, 0x00, 0x00, 0x01, // npairs = 1
		0x00, 0x00, 0x00, 0x42, // match1 = 66
		0x00, 0x00, 0x00, 0x28, // offset1 = 40
	}

	err := CheckCodeValidity(&code, createBasicCP(), 10, 6, AccessFlags{}, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed for one byte padding case: %v", err)
	}
}

func TestLookupswitch_TwoBytePadding(t *testing.T) {
	globals.InitGlobals("test")

	// LOOKUPSWITCH at position 1 (PC+1=2, needs 2 padding bytes)
	code := []byte{
		0x00,
		opcodes.LOOKUPSWITCH,
		0x00, 0x00, // 2 padding bytes
		0x00, 0x00, 0x00, 0x14, // default offset
		0x00, 0x00, 0x00, 0x01, // npairs = 1
		0x00, 0x00, 0x00, 0x7B, // match1 = 123
		0x00, 0x00, 0x00, 0x24, // offset1 = 36
	}

	err := CheckCodeValidity(&code, createBasicCP(), 10, 6, AccessFlags{}, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed for two byte padding case: %v", err)
	}
}

func TestLookupswitch_ThreeBytePadding(t *testing.T) {
	globals.InitGlobals("test")

	// LOOKUPSWITCH at position 2 (PC+1=3, needs 1 padding byte)
	code := []byte{
		0x00, 0x00,
		opcodes.LOOKUPSWITCH,
		0x00,                   // 1 padding byte
		0x00, 0x00, 0x00, 0x10, // default offset
		0x00, 0x00, 0x00, 0x01, // npairs = 1
		0x00, 0x00, 0x00, 0x99, // match1 = 153
		0x00, 0x00, 0x00, 0x20, // offset1 = 32
	}

	err := CheckCodeValidity(&code, createBasicCP(), 10, 6, AccessFlags{}, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed for three byte padding case: %v", err)
	}
}

func TestLookupswitch_ZeroPairs(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{
		0x00, 0x00, 0x00,
		opcodes.LOOKUPSWITCH,
		0x00, 0x00, 0x00, 0x0C, // default offset
		0x00, 0x00, 0x00, 0x00, // npairs = 0
	}

	err := CheckCodeValidity(&code, createBasicCP(), 10, 6, AccessFlags{}, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed for zero pairs case: %v", err)
	}
}

func TestLookupswitch_MultiplePairs(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{
		0x00, 0x00, 0x00,
		opcodes.LOOKUPSWITCH,
		0x00, 0x00, 0x00, 0x24, // default offset
		0x00, 0x00, 0x00, 0x03, // npairs = 3
		0x00, 0x00, 0x00, 0x0A, // match1 = 10
		0x00, 0x00, 0x00, 0x30, // offset1 = 48
		0x00, 0x00, 0x00, 0x14, // match2 = 20
		0x00, 0x00, 0x00, 0x38, // offset2 = 56
		0x00, 0x00, 0x00, 0x1E, // match3 = 30
		0x00, 0x00, 0x00, 0x40, // offset3 = 64
	}

	err := CheckCodeValidity(&code, createBasicCP(), 10, 6, AccessFlags{}, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed for multiple pairs case: %v", err)
	}
}

func TestLookupswitch_LargePairs(t *testing.T) {
	globals.InitGlobals("test")

	npairs := 255
	code := []byte{
		0x00, 0x00, 0x00,
		opcodes.LOOKUPSWITCH,
		0x00, 0x00, 0x01, 0x08, // default offset
		0x00, 0x00, 0x00, 0xFF, // npairs = 255
	}

	for i := 0; i < npairs; i++ {
		matchValue := uint32(i + 1)
		offsetValue := uint32(0x100 + i*4)
		code = append(code, byte(matchValue>>24), byte(matchValue>>16), byte(matchValue>>8), byte(matchValue))
		code = append(code, byte(offsetValue>>24), byte(offsetValue>>16), byte(offsetValue>>8), byte(offsetValue))
	}

	err := CheckCodeValidity(&code, createBasicCP(), 10, 6, AccessFlags{}, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed for large pairs case: %v", err)
	}
}

func TestLookupswitch_CalculatedLengthExceedsCode(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{
		0x00, 0x00, 0x00,
		opcodes.LOOKUPSWITCH,
		0x00, 0x00, 0x00, 0x10, // default offset
		0x00, 0x00, 0x00, 0x10, // npairs = 16 (truncated)
		0x00, 0x00, 0x00, 0x01, // match1
		0x00, 0x00, 0x00, 0x20, // offset1
	}

	err := CheckCodeValidity(&code, createBasicCP(), 10, 6, AccessFlags{}, nil)
	if err == nil {
		t.Errorf("Expected CheckCodeValidity to fail when calculated length exceeds code, but got no error")
	}
}

// MULTIANEWARRAY
func TestCheckMultianewarray_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.MULTIANEWARRAY, 0x00, 0x01, 0x02}
	cp := createCPWithEntry(1, int(ClassRef))
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

func TestCheckMultianewarray_ValidClassRef(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.MULTIANEWARRAY, 0x00, 0x01, 0x02, opcodes.NOP}
	cp := createCPWithEntry(1, ClassRef)
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("Expected MULTIANEWARRAY followed by NOP to pass, got: %v", err)
	}
}

func TestCheckMultianewarray_ZeroDimensions(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.MULTIANEWARRAY, 0x00, 0x01, 0x00}
	cp := createCPWithEntry(1, int(ClassRef))
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for zero dimensions in MULTIANEWARRAY, but got none")
	}
}

func TestCheckMultianewarray_InvalidCPSlot(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.MULTIANEWARRAY, 0x00, 0xFF, 0x02}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for invalid MULTIANEWARRAY CP slot, but got none")
	}
}

func TestCheckMultianewarray_InvalidCPType(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.MULTIANEWARRAY, 0x00, 0x01, 0x02}
	cp := createCPWithEntry(1, int(FieldRef)) // should be ClassRef
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for non-class ref in MULTIANEWARRAY, but got none")
	}
}

// NEWARRAY
func TestCheckNewarray_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.NEWARRAY, object.T_INT}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed for NEWARRAY: %v", err)
	}
}

func TestCheckNewarray_Valid(t *testing.T) {
	globals.InitGlobals("test")

	cp := createBasicCP()
	af := AccessFlags{}

	for atype := byte(4); atype <= 11; atype++ {
		code := []byte{opcodes.NEWARRAY, atype, opcodes.NOP}
		if err := CheckCodeValidity(&code, cp, 5, 6, af, nil); err != nil {
			t.Errorf("Expected NEWARRAY with valid atype %d to pass, got: %v", atype, err)
		}
	}
}

func TestCheckNewarray_InvalidType(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.NEWARRAY, 0xFF}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for invalid NEWARRAY array type, but got none")
	}
}

// NEW
func TestNewInvalidReference(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.NEW, 0x00, 0x01, 0x00}
	cp := CPool{}
	cp.CpIndex = make([]CpEntry, 10)
	cp.CpIndex[0] = CpEntry{Type: 0, Slot: 0}
	cp.CpIndex[1] = CpEntry{Type: FieldRef, Slot: 0} // should be class or interface
	cp.FieldRefs = make([]ResolvedFieldEntry, 1)
	cp.FieldRefs[0] = ResolvedFieldEntry{}
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, &cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Fatalf("Expected error for invalid reference in NEW, but got none")
	}
	if !strings.Contains(err.Error(), "Invalid bytecode") {
		t.Errorf("Expected error message to contain 'Invalid bytecode', got: %s", err.Error())
	}
}

func TestCheckNew_Interface(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.NEW, 0x00, 0x01}
	cp := createCPWithEntry(1, int(Interface))
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed for NEW with Interface: %v", err)
	}
}

func TestCheckNew_InvalidCPSlot(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.NEW, 0x00, 0xFF}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for invalid NEW CP slot, but got none")
	}
}

// NOP
func TestNop(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.NOP}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

// POP
func TestCheckPop_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.POP}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

func TestCheckPop_StackDecrement(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.ICONST_0, opcodes.POP, opcodes.RETURN}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed for POP sequence: %v", err)
	}
}

// POP2
func TestCheckPop2_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.POP2}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

func TestCheckPop2_StackDecrement(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.ICONST_0, opcodes.ICONST_1, opcodes.POP2, opcodes.RETURN}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed for POP2 sequence: %v", err)
	}
}

// PUTFIELD
func TestCheckPutfield_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.PUTFIELD, 0x00, 0x01}
	cp := createCPWithEntry(1, int(FieldRef))
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed for PUTFIELD: %v", err)
	}
}

func TestCheckPutfield_ValidFieldRef(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.PUTFIELD, 0x00, 0x01, opcodes.NOP}
	cp := createCPWithEntry(1, FieldRef)
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("Expected PUTFIELD followed by NOP to pass, got: %v", err)
	}
}

func TestCheckPutfield_InvalidCPSlot(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.PUTFIELD, 0x00, 0xFF}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for invalid PUTFIELD CP slot, but got none")
	}
}

func TestCheckPutfield_InvalidFieldRef(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.PUTFIELD, 0x00, 0x01}
	cp := createCPWithEntry(1, MethodRef) // should be a field ref
	af := AccessFlags{}

	var err error
	errMsg := captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("PUTFIELD: Expected error but did not get one.")
	}
	if !strings.Contains(errMsg, "java.lang.VerifyError") || !strings.Contains(errMsg, "not a field reference") {
		t.Errorf("PUTFIELD: Did not get expected error message, got: %s", errMsg)
	}
}

// PUTSTATIC
func TestCheckPutstatic_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.PUTSTATIC, 0x00, 0x01}
	cp := createCPWithEntry(1, int(FieldRef))
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

func TestCheckPutstatic_ValidFieldRef(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.PUTSTATIC, 0x00, 0x01, opcodes.NOP}
	cp := createCPWithEntry(1, FieldRef)
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("Expected PUTSTATIC followed by NOP to pass, got: %v", err)
	}
}

func TestCheckPutstatic_InvalidCPSlot(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.PUTSTATIC, 0x00, 0xFF}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for invalid PUTSTATIC CP slot, but got none")
	}
}

func TestCodeCheckPutstatic(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.PUTSTATIC, 0x00, 0x01}
	cp := createCPWithEntry(1, MethodRef) // should be a field ref
	af := AccessFlags{}

	var err error
	errMsg := captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("PUTSTATIC: Expected error but did not get one.")
	}
	if !strings.Contains(errMsg, "java.lang.VerifyError") || !strings.Contains(errMsg, "not a field reference") {
		t.Errorf("PUTSTATIC: Did not get expected error message, got: %s", errMsg)
	}
}

// SIPUSH
func TestCheckSipush_ValidLength(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.SIPUSH, 0x12, 0x34, opcodes.NOP}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("Expected SIPUSH followed by NOP to pass, got: %v", err)
	}
}

func TestCheckSipush_ValidLength2(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.SIPUSH, 0x01, 0x00}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

func TestCheckSipush_InsufficientLength(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.SIPUSH, 0x01} // SIPUSH with missing byte
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for insufficient SIPUSH length, but got none")
	}
}

// TABLESWITCH
func TestCheckTableswitch_ValidRange(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{
		opcodes.TABLESWITCH,
		0x00, 0x00, 0x00, // padding to 4-byte boundary
		0x00, 0x00, 0x00, 0x0A, // default offset
		0x00, 0x00, 0x00, 0x01, // low = 1
		0x00, 0x00, 0x00, 0x03, // high = 3
		0x00, 0x00, 0x00, 0x14, // offset for 1
		0x00, 0x00, 0x00, 0x18, // offset for 2
		0x00, 0x00, 0x00, 0x1C, // offset for 3
	}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed: %v", err)
	}
}

func TestCheckTableswitch_InvalidRange(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{
		opcodes.TABLESWITCH,
		0x00, 0x00, 0x00, // padding to 4-byte boundary
		0x00, 0x00, 0x00, 0x0A, // default offset
		0x00, 0x00, 0x00, 0x05, // low = 5
		0x00, 0x00, 0x00, 0x03, // high = 3 (invalid: low > high)
	}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for invalid TABLESWITCH range, but got none")
	}
}

// WIDE
func TestCheckWide_Lload(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.WIDE, opcodes.LLOAD, 0x00, 0x01, opcodes.NOP}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed for WIDE LLOAD: %v", err)
	}
}

func TestCheckWide_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{opcodes.WIDE, opcodes.ILOAD, 0x00, 0x01}
	cp := createBasicCP()
	af := AccessFlags{}

	err := CheckCodeValidity(&code, cp, 5, 6, af, nil)
	if err != nil {
		t.Errorf("CheckCodeValidity failed for WIDE ILOAD: %v", err)
	}
}

// INVALID BYTECODE
func TestInvalidBytecode_0xCB(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{0xCB}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	errMsg := captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for invalid bytecode 0xCB, but got none")
	}
	if !strings.Contains(errMsg, "Invalid bytecode instruction") {
		t.Errorf("Expected error message to contain 'Invalid bytecode instruction', got: %s", errMsg)
	}
}

func TestInvalidBytecode_HighLevel(t *testing.T) {
	globals.InitGlobals("test")

	code := []byte{0xFE}
	cp := createBasicCP()
	af := AccessFlags{}

	var err error
	captureStderr(func() {
		err = CheckCodeValidity(&code, cp, 5, 6, af, nil)
	})
	if err == nil {
		t.Errorf("Expected error for invalid bytecode 0xFE, but got none")
	}
}

// ==================== Concurrency & Error Trace Tests ====================

func TestCheckCodeValidity_8Threads5Opcodes(t *testing.T) {
	globals.InitGlobals("test")

	const numThreads = 16
	const numIterations = 200
	const maxStack = 100
	const maxLocals = 100

	code := []byte{
		opcodes.DUP2,
		opcodes.ICONST_1,
		opcodes.ICONST_2,
		opcodes.FCONST_2,
		opcodes.DCONST_1,
		opcodes.DUP2_X2,
		opcodes.LXOR,
		opcodes.IADD,
		opcodes.ISTORE_0,
		opcodes.RETURN,
		opcodes.POP2,
	}

	var wg sync.WaitGroup
	wg.Add(numThreads)

	for i := range numThreads {
		go func(threadID int) {
			defer wg.Done()
			cp := createBasicCP()
			af := AccessFlags{}
			for j := range numIterations {
				codeCopy := make([]byte, len(code))
				copy(codeCopy, code)
				err := CheckCodeValidity(&codeCopy, cp, maxStack, maxLocals, af, nil)
				if err != nil {
					t.Errorf("Thread %d (iteration %d) failed CheckCodeValidity: %v", threadID, j, err)
					return
				}
			}
		}(i)
	}

	wg.Wait()
}

func TestCheckCodeValidity_OpcodeInErrorTrace(t *testing.T) {
	globals.InitGlobals("test")

	tests := []struct {
		name        string
		code        []byte
		maxLocals   int
		expectedStr string
	}{
		{
			name:        "GETFIELD invalid CPslot",
			code:        []byte{opcodes.GETFIELD, 0x00, 0xFF},
			maxLocals:   6,
			expectedStr: "GETFIELD at 0: invalid CPslot (255)",
		},
		{
			name:        "GETSTATIC invalid CPslot",
			code:        []byte{opcodes.GETSTATIC, 0x00, 0xFF},
			maxLocals:   6,
			expectedStr: "GETSTATIC at 0: invalid CPslot (255)",
		},
		{
			name:        "JSR illegal jump",
			code:        []byte{opcodes.JSR, 0x7F, 0xFF},
			maxLocals:   6,
			expectedStr: "JSR at 0: illegal jump",
		},
		{
			name:        "IF_ICMPEQ illegal jump",
			code:        []byte{opcodes.IF_ICMPEQ, 0x7F, 0xFF},
			maxLocals:   6,
			expectedStr: "IF_ICMPEQ at 0: illegal jump",
		},
		{
			name:        "IFEQ illegal jump",
			code:        []byte{opcodes.IFEQ, 0x7F, 0xFF},
			maxLocals:   6,
			expectedStr: "IFEQ at 0: illegal jump",
		},
		{
			name:        "FLOAD_0 invalid locals",
			code:        []byte{opcodes.FLOAD_0},
			maxLocals:   0,
			expectedStr: "FLOAD_0 at 0: index 0 into locals is invalid",
		},
		{
			name:        "DLOAD_0 invalid locals",
			code:        []byte{opcodes.DLOAD_0},
			maxLocals:   1,
			expectedStr: "DLOAD_0 at 0: index 0 into locals is invalid",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cp := createBasicCP()
			af := AccessFlags{}
			code := append([]byte(nil), tc.code...)

			var err error
			errMsg := captureStderr(func() {
				err = CheckCodeValidity(&code, cp, 5, tc.maxLocals, af, nil)
			})
			if err == nil {
				t.Errorf("%s: expected error from CheckCodeValidity, got nil", tc.name)
			}
			if !strings.Contains(errMsg, tc.expectedStr) {
				t.Errorf("%s: expected trace error containing '%s', got: %s", tc.name, tc.expectedStr, errMsg)
			}
		})
	}
}

// ==================== CollectJumps Tests ====================

func TestCollectJumps_EmptyAndNoJumps(t *testing.T) {
	jumps, err := CollectJumps(nil)
	if err != nil || len(jumps) != 0 {
		t.Fatalf("nil code: got (%v, %v), want (nil, nil)", jumps, err)
	}

	jumps, err = CollectJumps([]byte{})
	if err != nil || len(jumps) != 0 {
		t.Fatalf("empty code: got (%v, %v), want (nil, nil)", jumps, err)
	}

	// Mix of 1, 2, 3, 4, 5-byte instructions, WIDE ILOAD (4B), WIDE IINC (6B), and 0xE0 XIADD (3B).
	code := []byte{
		opcodes.ICONST_0,   // 0 (1B)
		opcodes.BIPUSH, 42, // 1 (2B)
		opcodes.SIPUSH, 0x01, 0x02, // 3 (3B)
		opcodes.MULTIANEWARRAY, 0x00, 0x01, 0x02, // 6 (4B)
		opcodes.INVOKEINTERFACE, 0, 1, 1, 0, // 10 (5B)
		opcodes.INVOKEDYNAMIC, 0, 2, 0, 0, // 15 (5B)
		opcodes.WIDE, opcodes.ILOAD, 0x01, 0x00, // 20 (4B)
		opcodes.WIDE, opcodes.IINC, 0, 1, 0, 5, // 24 (6B)
		0xE0, 1, 2, // 30 (3B XIADD)
		opcodes.RETURN, // 33 (1B)
	}
	jumps, err = CollectJumps(code)
	if err != nil || len(jumps) != 0 {
		t.Fatalf("no-jump code: got (%v, %v), want (empty, nil)", jumps, err)
	}
}

func TestCollectJumps_BranchesAndWideJumps(t *testing.T) {
	// Layout:
	//  0: ICONST_0
	//  1: IFEQ +11          -> target 12 (NOP)
	//  4: IF_ICMPGT +8      -> target 12 (NOP)
	//  7: GOTO_W +5         -> target 12 (NOP)
	// 12: NOP
	// 13: IFNULL -13        -> target 0 (ICONST_0)
	// 16: IFNONNULL +6      -> target 22 (RETURN)
	// 19: JSR +3            -> target 22 (RETURN)
	// 22: RETURN
	// 23: JSR_W -23         -> target 0 (ICONST_0)
	code := []byte{
		opcodes.ICONST_0,         // 0
		opcodes.IFEQ, 0x00, 0x0B, // 1..3  (+11 -> 12)
		opcodes.IF_ICMPGT, 0x00, 0x08, // 4..6  (+8  -> 12)
		opcodes.GOTO_W, 0, 0, 0, 5, // 7..11 (+5  -> 12)
		opcodes.NOP,                // 12
		opcodes.IFNULL, 0xFF, 0xF3, // 13..15 (-13 -> 0)
		opcodes.IFNONNULL, 0x00, 0x06, // 16..18 (+6  -> 22)
		opcodes.JSR, 0x00, 0x03, // 19..21 (+3  -> 22)
		opcodes.RETURN,                        // 22
		opcodes.JSR_W, 0xFF, 0xFF, 0xFF, 0xE9, // 23..27 (-23 -> 0)
	}

	jumps, err := CollectJumps(code)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []JumpEntry{
		{JumpPC: 1, TargetPC: 12},
		{JumpPC: 4, TargetPC: 12},
		{JumpPC: 7, TargetPC: 12},
		{JumpPC: 13, TargetPC: 0},
		{JumpPC: 16, TargetPC: 22},
		{JumpPC: 19, TargetPC: 22},
		{JumpPC: 23, TargetPC: 0},
	}
	if len(jumps) != len(want) {
		t.Fatalf("got %d jumps (%v), want %d (%v)", len(jumps), jumps, len(want), want)
	}
	for i := range want {
		if jumps[i] != want[i] {
			t.Errorf("jump[%d] = %+v, want %+v", i, jumps[i], want[i])
		}
	}
}

func TestCollectJumps_TableswitchAndLookupswitch(t *testing.T) {
	t.Run("TABLESWITCH", func(t *testing.T) {
		// PC 0: NOP
		// PC 1: TABLESWITCH (2 padding bytes -> aligned at PC 4)
		// PC 4..7:   default = +23 -> PC 24 (NOP)
		// PC 8..11:  low = 1
		// PC 12..15: high = 2
		// PC 16..19: case 1 = +24 -> PC 25 (ICONST_1)
		// PC 20..23: case 2 = -1  -> PC 0 (NOP)
		// PC 24:     NOP
		// PC 25:     ICONST_1
		// PC 26:     RETURN
		code := []byte{
			opcodes.NOP,         // 0
			opcodes.TABLESWITCH, // 1
			0, 0,                // 2..3 padding
			0, 0, 0, 23, // 4..7 default -> 24
			0, 0, 0, 1, // 8..11 low
			0, 0, 0, 2, // 12..15 high
			0, 0, 0, 24, // 16..19 case 1 -> 25
			0xFF, 0xFF, 0xFF, 0xFF, // 20..23 case 2 (-1 -> 0)
			opcodes.NOP,      // 24
			opcodes.ICONST_1, // 25
			opcodes.RETURN,   // 26
		}
		jumps, err := CollectJumps(code)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := []JumpEntry{
			{JumpPC: 1, TargetPC: 24},
			{JumpPC: 1, TargetPC: 25},
			{JumpPC: 1, TargetPC: 0},
		}
		if len(jumps) != len(want) {
			t.Fatalf("got %v, want %v", jumps, want)
		}
		for i := range want {
			if jumps[i] != want[i] {
				t.Errorf("jump[%d] = %+v, want %+v", i, jumps[i], want[i])
			}
		}
	})

	t.Run("LOOKUPSWITCH", func(t *testing.T) {
		// PC 0: LOOKUPSWITCH (3 padding bytes -> aligned at PC 4)
		// PC 4..7:   default = +28 -> PC 28 (RETURN)
		// PC 8..11:  npairs = 2
		// PC 12..19: match=10, offset=+28 -> PC 28 (RETURN)
		// PC 20..27: match=20, offset=+29 -> PC 29 (NOP)
		// PC 28:     RETURN
		// PC 29:     NOP
		code := []byte{
			opcodes.LOOKUPSWITCH, // 0
			0, 0, 0,              // 1..3 padding
			0, 0, 0, 28, // 4..7 default -> 28
			0, 0, 0, 2, // 8..11 npairs = 2
			0, 0, 0, 10, 0, 0, 0, 28, // 12..19 pair 0 -> 28
			0, 0, 0, 20, 0, 0, 0, 29, // 20..27 pair 1 -> 29
			opcodes.RETURN, // 28
			opcodes.NOP,    // 29
		}
		jumps, err := CollectJumps(code)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := []JumpEntry{
			{JumpPC: 0, TargetPC: 28},
			{JumpPC: 0, TargetPC: 28},
			{JumpPC: 0, TargetPC: 29},
		}
		if len(jumps) != len(want) {
			t.Fatalf("got %v, want %v", jumps, want)
		}
		for i := range want {
			if jumps[i] != want[i] {
				t.Errorf("jump[%d] = %+v, want %+v", i, jumps[i], want[i])
			}
		}
	})
}

func TestCollectJumps_InvalidTargetsAndMalformedCode(t *testing.T) {
	t.Run("TargetMiddleOfOperand", func(t *testing.T) {
		// 0: BIPUSH 42 (operand byte is at PC 1 — NOT an instruction boundary)
		// 2: GOTO -1 -> targets PC 1
		code := []byte{
			opcodes.BIPUSH, 42,
			opcodes.GOTO, 0xFF, 0xFF,
		}
		jumps, err := CollectJumps(code)
		if err == nil {
			t.Fatalf("expected error for jump into operand byte, got nil")
		}
		if len(jumps) != 1 || jumps[0] != (JumpEntry{JumpPC: 2, TargetPC: 1}) {
			t.Errorf("expected collected jump {2, 1}, got %v", jumps)
		}
	})

	t.Run("TargetInsideWide", func(t *testing.T) {
		// 0: WIDE ILOAD 256 (bytes 0..3; PC 1 is NOT a valid jump target)
		// 4: GOTO -3 -> targets PC 1
		code := []byte{
			opcodes.WIDE, opcodes.ILOAD, 0x01, 0x00,
			opcodes.GOTO, 0xFF, 0xFD,
		}
		if _, err := CollectJumps(code); err == nil {
			t.Fatalf("expected error for jump into WIDE operand")
		}
	})

	t.Run("TargetOutOfBounds", func(t *testing.T) {
		// Past end
		if _, err := CollectJumps([]byte{opcodes.GOTO, 0x00, 0x10}); err == nil {
			t.Fatalf("expected error for out-of-bounds forward target")
		}
		// Negative target
		if _, err := CollectJumps([]byte{opcodes.GOTO, 0xFF, 0xFF}); err == nil {
			t.Fatalf("expected error for negative target")
		}
	})

	t.Run("MalformedAndTruncated", func(t *testing.T) {
		badCases := []struct {
			name string
			code []byte
		}{
			{"truncated GOTO", []byte{opcodes.GOTO, 0x00}},
			{"truncated GOTO_W", []byte{opcodes.GOTO_W, 0, 0, 0}},
			{"truncated TABLESWITCH", []byte{opcodes.TABLESWITCH, 0, 0, 0, 0, 0}},
			{"TABLESWITCH low>high", []byte{opcodes.TABLESWITCH, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 5, 0, 0, 0, 2}},
			{"LOOKUPSWITCH negative npairs", []byte{opcodes.LOOKUPSWITCH, 0, 0, 0, 0, 0, 0, 0, 0xFF, 0xFF, 0xFF, 0xFF}},
			{"invalid WIDE target op", []byte{opcodes.WIDE, opcodes.NOP}},
			{"invalid opcode 0xFF", []byte{0xFF}},
		}
		for _, tc := range badCases {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := CollectJumps(tc.code); err == nil {
					t.Errorf("%s: expected error, got nil", tc.name)
				}
			})
		}
	})
}

func TestCheckIadd_JumpTargetGuard(t *testing.T) {
	globals.InitGlobals("test")
	savedXiadd := globals.Xiadd
	savedTrace := globals.TraceInst
	defer func() {
		globals.Xiadd = savedXiadd
		globals.TraceInst = savedTrace
	}()
	globals.Xiadd = true
	globals.TraceInst = false

	cp := createBasicCP()
	af := AccessFlags{}

	t.Run("NoJumps_FusesToXIADD", func(t *testing.T) {
		code := []byte{opcodes.ILOAD_0, opcodes.ILOAD_1, opcodes.IADD, opcodes.IRETURN}
		if err := CheckCodeValidity(&code, cp, 5, 4, af, nil); err != nil {
			t.Fatalf("CheckCodeValidity failed: %v", err)
		}
		if code[0] != opcodes.XIADD || code[1] != 0x00 || code[2] != 0x01 || code[3] != opcodes.IRETURN {
			t.Errorf("expected XIADD fusion [E0 00 01 AC], got % X", code)
		}
	})

	t.Run("IdenticalLocals_FuseToXIADD", func(t *testing.T) {
		loads := []byte{opcodes.ILOAD_0, opcodes.ILOAD_1, opcodes.ILOAD_2, opcodes.ILOAD_3}
		for i, ld := range loads {
			code := []byte{ld, ld, opcodes.IADD, opcodes.IRETURN}
			if err := CheckCodeValidity(&code, cp, 5, 4, af, nil); err != nil {
				t.Fatalf("identical local %d failed: %v", i, err)
			}
			if code[0] != opcodes.XIADD || code[1] != byte(i) || code[2] != byte(i) || code[3] != opcodes.IRETURN {
				t.Errorf("identical local %d: expected [%02X %02X %02X AC], got % X",
					i, opcodes.XIADD, i, i, code)
			}
		}
	})

	t.Run("JumpTargetsOutsideSequence_FusesToXIADD", func(t *testing.T) {
		// 0: ICONST_0
		// 1..3: IFEQ +7 -> PC 8 (IRETURN, outside the sequence at PC 5..7)
		// 4: NOP
		// 5: ILOAD_2
		// 6: ILOAD_3
		// 7: IADD
		// 8: IRETURN
		code := []byte{
			opcodes.ICONST_0,
			opcodes.IFEQ, 0x00, 0x07,
			opcodes.NOP,
			opcodes.ILOAD_2,
			opcodes.ILOAD_3,
			opcodes.IADD,
			opcodes.IRETURN,
		}
		if err := CheckCodeValidity(&code, cp, 5, 4, af, nil); err != nil {
			t.Fatalf("CheckCodeValidity failed: %v", err)
		}
		if code[5] != opcodes.XIADD || code[6] != 0x02 || code[7] != 0x03 {
			t.Errorf("expected XIADD fusion at PC 5..7, got % X", code[5:8])
		}
	})

	t.Run("ForwardJumpTargets", func(t *testing.T) {
		// Sequence ILOAD_0 (PC 4), ILOAD_1 (PC 5), IADD (PC 6)
		cases := []struct {
			name   string
			offset byte // relative to PC 1 (IFEQ)
		}{
			{"FirstLoad_PC4", 3},  // 1 + 3 = 4 (ILOAD_0)
			{"SecondLoad_PC5", 4}, // 1 + 4 = 5 (ILOAD_1)
			{"IADD_PC6", 5},       // 1 + 5 = 6 (IADD)
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				code := []byte{
					opcodes.ICONST_0,              // 0
					opcodes.IFEQ, 0x00, tc.offset, // 1..3
					opcodes.ILOAD_0, // 4
					opcodes.ILOAD_1, // 5
					opcodes.IADD,    // 6
					opcodes.IRETURN, // 7
				}
				if err := CheckCodeValidity(&code, cp, 5, 4, af, nil); err != nil {
					t.Fatalf("CheckCodeValidity failed: %v", err)
				}
				if code[4] != opcodes.ILOAD_0 || code[5] != opcodes.ILOAD_1 || code[6] != opcodes.IADD {
					t.Errorf("%s: expected no XIADD fusion, got % X", tc.name, code[4:7])
				}
			})
		}
	})

	t.Run("BackwardJumpTargets", func(t *testing.T) {
		// 0: ILOAD_0
		// 1: ILOAD_1
		// 2: IADD
		// 3..5: IFNE back to 0 (-3), 1 (-2), or 2 (-1)
		// 6: IRETURN
		cases := []struct {
			name   string
			offset int16
		}{
			{"FirstLoad_PC0", -3},
			{"SecondLoad_PC1", -2},
			{"IADD_PC2", -1},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				u := uint16(tc.offset)
				code := []byte{
					opcodes.ILOAD_0,                     // 0
					opcodes.ILOAD_1,                     // 1
					opcodes.IADD,                        // 2
					opcodes.IFNE, byte(u >> 8), byte(u), // 3..5
					opcodes.IRETURN, // 6
				}
				if err := CheckCodeValidity(&code, cp, 5, 4, af, nil); err != nil {
					t.Fatalf("CheckCodeValidity failed: %v", err)
				}
				if code[0] != opcodes.ILOAD_0 || code[1] != opcodes.ILOAD_1 || code[2] != opcodes.IADD {
					t.Errorf("%s: expected no XIADD fusion on backward jump target, got % X", tc.name, code[0:3])
				}
			})
		}
	})

	t.Run("TableswitchTargetBlocksFusion", func(t *testing.T) {
		// PC 0: ICONST_1
		// PC 1: TABLESWITCH (2 padding bytes -> aligned at PC 4)
		// PC 4..7:   default = +26 -> PC 27 (IRETURN)
		// PC 8..11:  low = 1
		// PC 12..15: high = 1
		// PC 16..19: case 1 = +20 -> PC 21 (ILOAD_1)
		// PC 20:     ILOAD_0
		// PC 21:     ILOAD_1
		// PC 22:     IADD
		// PC 23:     IRETURN
		code := []byte{
			opcodes.ICONST_1,    // 0
			opcodes.TABLESWITCH, // 1
			0, 0,                // 2..3 padding
			0, 0, 0, 22, // 4..7 default -> 23 (IRETURN)
			0, 0, 0, 1, // 8..11 low=1
			0, 0, 0, 1, // 12..15 high=1
			0, 0, 0, 20, // 16..19 case 1 -> 21 (ILOAD_1)
			opcodes.ILOAD_0, // 20
			opcodes.ILOAD_1, // 21
			opcodes.IADD,    // 22
			opcodes.IRETURN, // 23
		}
		if err := CheckCodeValidity(&code, cp, 5, 4, af, nil); err != nil {
			t.Fatalf("CheckCodeValidity failed: %v", err)
		}
		if code[20] != opcodes.ILOAD_0 || code[21] != opcodes.ILOAD_1 || code[22] != opcodes.IADD {
			t.Errorf("expected no XIADD fusion when TABLESWITCH targets ILOAD_1, got % X", code[20:23])
		}
	})

	t.Run("OperandByteNotConfusedForLoadAndEarlyPCNoPanic", func(t *testing.T) {
		// SIPUSH 26 has second operand byte 0x1A (same numeric value as ILOAD_0)
		code := []byte{opcodes.SIPUSH, 0x00, opcodes.ILOAD_0, opcodes.ILOAD_1, opcodes.IADD, opcodes.IRETURN}
		if err := CheckCodeValidity(&code, cp, 5, 4, af, nil); err != nil {
			t.Fatalf("CheckCodeValidity failed: %v", err)
		}
		if code[0] != opcodes.SIPUSH || code[1] != 0x00 || code[2] != opcodes.ILOAD_0 || code[3] != opcodes.ILOAD_1 || code[4] != opcodes.IADD {
			t.Errorf("SIPUSH operand byte should not trigger XIADD fusion, got % X", code)
		}

		// IADD at PC 0 and PC 1 must not panic
		for _, shortCode := range [][]byte{{opcodes.IADD}, {opcodes.ILOAD_0, opcodes.IADD}} {
			c := append([]byte(nil), shortCode...)
			if err := CheckCodeValidity(&c, cp, 5, 4, af, nil); err != nil {
				t.Fatalf("CheckCodeValidity failed on % X: %v", shortCode, err)
			}
		}
	})
}

func TestCheckIsub_AllPaths(t *testing.T) {
	globals.InitGlobals("test")
	savedXiadd := globals.Xiadd
	savedXisub := globals.Xisub
	savedTrace := globals.TraceInst
	defer func() {
		globals.Xiadd = savedXiadd
		globals.Xisub = savedXisub
		globals.TraceInst = savedTrace
	}()
	globals.Xiadd = true
	globals.Xisub = true
	globals.TraceInst = false

	cp := createBasicCP()
	af := AccessFlags{}

	t.Run("All16LocalPairsFuseWithCorrectOperandOrder", func(t *testing.T) {
		loads := []byte{opcodes.ILOAD_0, opcodes.ILOAD_1, opcodes.ILOAD_2, opcodes.ILOAD_3}
		for i, first := range loads {
			for j, second := range loads {
				code := []byte{first, second, opcodes.ISUB, opcodes.IRETURN}
				if err := CheckCodeValidity(&code, cp, 5, 4, af, nil); err != nil {
					t.Fatalf("pair (%d,%d) failed: %v", i, j, err)
				}
				if code[0] != opcodes.XISUB || code[1] != byte(i) || code[2] != byte(j) || code[3] != opcodes.IRETURN {
					t.Errorf("pair (%d,%d): expected [%02X %02X %02X AC], got % X",
						i, j, opcodes.XISUB, i, j, code)
				}
			}
		}
	})

	t.Run("DisabledByFlags", func(t *testing.T) {
		// Xisub == false
		globals.Xiadd = true
		globals.Xisub = false
		globals.TraceInst = false
		code := []byte{opcodes.ILOAD_2, opcodes.ILOAD_0, opcodes.ISUB, opcodes.IRETURN}
		if err := CheckCodeValidity(&code, cp, 5, 4, af, nil); err != nil {
			t.Fatalf("CheckCodeValidity failed: %v", err)
		}
		if code[0] != opcodes.ILOAD_2 || code[1] != opcodes.ILOAD_0 || code[2] != opcodes.ISUB {
			t.Errorf("expected no fusion when Xisub=false, got % X", code)
		}

		// Xiadd == false, Xisub == true -> XISUB must still run CollectJumps and fuse
		globals.Xiadd = false
		globals.Xisub = true
		code = []byte{opcodes.ILOAD_2, opcodes.ILOAD_0, opcodes.ISUB, opcodes.IRETURN}
		if err := CheckCodeValidity(&code, cp, 5, 4, af, nil); err != nil {
			t.Fatalf("CheckCodeValidity failed: %v", err)
		}
		if code[0] != opcodes.XISUB || code[1] != 2 || code[2] != 0 {
			t.Errorf("expected XISUB fusion when Xiadd=false and Xisub=true, got % X", code)
		}

		// TraceInst == true
		globals.Xiadd = true
		globals.Xisub = true
		globals.TraceInst = true
		code = []byte{opcodes.ILOAD_2, opcodes.ILOAD_0, opcodes.ISUB, opcodes.IRETURN}
		if err := CheckCodeValidity(&code, cp, 5, 4, af, nil); err != nil {
			t.Fatalf("CheckCodeValidity failed: %v", err)
		}
		if code[0] != opcodes.ILOAD_2 || code[1] != opcodes.ILOAD_0 || code[2] != opcodes.ISUB {
			t.Errorf("expected no fusion when TraceInst=true, got % X", code)
		}

		globals.TraceInst = false
	})

	t.Run("StackUnderflowReturnsError", func(t *testing.T) {
		meth := methData{
			PC:   0,
			Code: []byte{opcodes.ISUB},
			TOS:  0, // < 1 triggers underflow
		}
		var ret int
		errMsg := captureStderr(func() {
			ret = checkIsub(&meth)
		})
		if ret != ERROR_OCCURRED {
			t.Errorf("expected ERROR_OCCURRED on TOS < 1, got %d", ret)
		}
		if !strings.Contains(errMsg, "ISUB at 0: stack underflow") {
			t.Errorf("expected stack underflow trace, got: %s", errMsg)
		}
	})

	t.Run("MalformedBytecodeBlocksFusion", func(t *testing.T) {
		// Invalid opcode 0xFF causes CollectJumps to fail; CheckCodeValidity must
		// mark all PCs unsafe for fusion and report the VerifyError without rewriting ISUB.
		code := []byte{opcodes.ILOAD_1, opcodes.ILOAD_0, opcodes.ISUB, 0xFF}
		var err error
		_ = captureStderr(func() {
			err = CheckCodeValidity(&code, cp, 5, 4, af, nil)
		})
		if err == nil {
			t.Fatalf("expected error on invalid opcode 0xFF, got nil")
		}
		if code[0] != opcodes.ILOAD_1 || code[1] != opcodes.ILOAD_0 || code[2] != opcodes.ISUB {
			t.Errorf("expected no fusion on malformed bytecode, got % X", code)
		}
	})

	t.Run("JumpTargetsOutsideSequence_FusesToXISUB", func(t *testing.T) {
		code := []byte{
			opcodes.ICONST_0,       // 0
			opcodes.IFEQ, 0x00, 7,  // 1..3 -> PC 8 (IRETURN)
			opcodes.NOP,            // 4
			opcodes.ILOAD_3,        // 5
			opcodes.ILOAD_1,        // 6
			opcodes.ISUB,           // 7
			opcodes.IRETURN,        // 8
		}
		if err := CheckCodeValidity(&code, cp, 5, 4, af, nil); err != nil {
			t.Fatalf("CheckCodeValidity failed: %v", err)
		}
		if code[5] != opcodes.XISUB || code[6] != 0x03 || code[7] != 0x01 {
			t.Errorf("expected XISUB fusion at PC 5..7, got % X", code[5:8])
		}
	})

	t.Run("ForwardJumpTargetsBlockFusion", func(t *testing.T) {
		cases := []struct {
			name   string
			offset byte
		}{
			{"FirstLoad_PC4", 3},
			{"SecondLoad_PC5", 4},
			{"ISUB_PC6", 5},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				code := []byte{
					opcodes.ICONST_0,              // 0
					opcodes.IFEQ, 0x00, tc.offset, // 1..3
					opcodes.ILOAD_0,               // 4
					opcodes.ILOAD_1,               // 5
					opcodes.ISUB,                  // 6
					opcodes.IRETURN,               // 7
				}
				if err := CheckCodeValidity(&code, cp, 5, 4, af, nil); err != nil {
					t.Fatalf("CheckCodeValidity failed: %v", err)
				}
				if code[4] != opcodes.ILOAD_0 || code[5] != opcodes.ILOAD_1 || code[6] != opcodes.ISUB {
					t.Errorf("%s: expected no XISUB fusion, got % X", tc.name, code[4:7])
				}
			})
		}
	})

	t.Run("BackwardJumpTargetsBlockFusion", func(t *testing.T) {
		cases := []struct {
			name   string
			offset int16
		}{
			{"FirstLoad_PC0", -3},
			{"SecondLoad_PC1", -2},
			{"ISUB_PC2", -1},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				u := uint16(tc.offset)
				code := []byte{
					opcodes.ILOAD_0,                     // 0
					opcodes.ILOAD_1,                     // 1
					opcodes.ISUB,                        // 2
					opcodes.IFNE, byte(u >> 8), byte(u), // 3..5
					opcodes.IRETURN,                     // 6
				}
				if err := CheckCodeValidity(&code, cp, 5, 4, af, nil); err != nil {
					t.Fatalf("CheckCodeValidity failed: %v", err)
				}
				if code[0] != opcodes.ILOAD_0 || code[1] != opcodes.ILOAD_1 || code[2] != opcodes.ISUB {
					t.Errorf("%s: expected no XISUB fusion on backward jump target, got % X", tc.name, code[0:3])
				}
			})
		}
	})

	t.Run("TableswitchTargetBlocksFusion", func(t *testing.T) {
		code := []byte{
			opcodes.ICONST_1,    // 0
			opcodes.TABLESWITCH, // 1
			0, 0,                // 2..3 padding
			0, 0, 0, 22, // 4..7 default -> 23 (IRETURN)
			0, 0, 0, 1, // 8..11 low=1
			0, 0, 0, 1, // 12..15 high=1
			0, 0, 0, 20, // 16..19 case 1 -> 21 (ILOAD_1)
			opcodes.ILOAD_0, // 20
			opcodes.ILOAD_1, // 21
			opcodes.ISUB,    // 22
			opcodes.IRETURN, // 23
		}
		if err := CheckCodeValidity(&code, cp, 5, 4, af, nil); err != nil {
			t.Fatalf("CheckCodeValidity failed: %v", err)
		}
		if code[20] != opcodes.ILOAD_0 || code[21] != opcodes.ILOAD_1 || code[22] != opcodes.ISUB {
			t.Errorf("expected no XISUB fusion when TABLESWITCH targets ILOAD_1, got % X", code[20:23])
		}
	})

	t.Run("NonMatchingPredecessorsAndEarlyPC", func(t *testing.T) {
		nonFusing := [][]byte{
			{opcodes.ISUB},
			{opcodes.ILOAD_0, opcodes.ISUB},
			{opcodes.ICONST_1, opcodes.ILOAD_0, opcodes.ISUB, opcodes.IRETURN},
			{opcodes.ILOAD_0, opcodes.SIPUSH, 0x01, 0x00, opcodes.ISUB, opcodes.IRETURN},
			{opcodes.SIPUSH, 0x00, opcodes.ILOAD_0, opcodes.ILOAD_1, opcodes.ISUB, opcodes.IRETURN},
		}
		for _, orig := range nonFusing {
			c := append([]byte(nil), orig...)
			if err := CheckCodeValidity(&c, cp, 5, 4, af, nil); err != nil {
				t.Fatalf("CheckCodeValidity failed on % X: %v", orig, err)
			}
			for i := range orig {
				if c[i] != orig[i] {
					t.Errorf("expected % X unchanged, got % X", orig, c)
					break
				}
			}
		}
	})

	t.Run("CollectJumpsHandlesXISUB3ByteLength", func(t *testing.T) {
		// 0..2: XISUB 2 1 (3 bytes)
		// 3..5: GOTO -3 -> targets PC 0
		code := []byte{
			opcodes.XISUB, 2, 1,
			opcodes.GOTO, 0xFF, 0xFD,
		}
		jumps, err := CollectJumps(code)
		if err != nil {
			t.Fatalf("CollectJumps failed on XISUB: %v", err)
		}
		if len(jumps) != 1 || jumps[0] != (JumpEntry{JumpPC: 3, TargetPC: 0}) {
			t.Errorf("unexpected jumps: %+v", jumps)
		}
	})
}

func TestPrevInstTracking_AfterFusionWideAndRewrites(t *testing.T) {
	globals.InitGlobals("test")
	savedXiadd := globals.Xiadd
	savedXisub := globals.Xisub
	savedTrace := globals.TraceInst
	defer func() {
		globals.Xiadd = savedXiadd
		globals.Xisub = savedXisub
		globals.TraceInst = savedTrace
	}()
	globals.Xiadd = true
	globals.Xisub = true
	globals.TraceInst = false

	t.Run("RecordFusedInstSetsPrev1ToFusedOpcodeAndClearsPrev2", func(t *testing.T) {
		meth := methData{
			PC:          2,
			Code:        []byte{opcodes.ILOAD_0, opcodes.ILOAD_1, opcodes.IADD, opcodes.ISTORE_2},
			TOS:         2,
			Prev2Inst:   prevInst{opcode: opcodes.ILOAD_0, pc: 0},
			Prev1Inst:   prevInst{opcode: opcodes.ILOAD_1, pc: 1},
			jumpTargets: make([]bool, 4),
		}
		if ret := checkIadd(&meth); ret != 1 {
			t.Fatalf("checkIadd returned %d, want 1", ret)
		}
		if !meth.prevUpdated {
			t.Errorf("expected prevUpdated=true after XIADD fusion")
		}
		if meth.Prev1Inst != (prevInst{opcode: opcodes.XIADD, pc: 0}) {
			t.Errorf("expected Prev1Inst={XIADD, 0}, got %+v", meth.Prev1Inst)
		}
		if meth.Prev2Inst.pc != -1 {
			t.Errorf("expected Prev2Inst cleared (pc=-1), got %+v", meth.Prev2Inst)
		}

		// Same check for checkIsub -> XISUB
		methSub := methData{
			PC:          2,
			Code:        []byte{opcodes.ILOAD_3, opcodes.ILOAD_2, opcodes.ISUB, opcodes.ISTORE_1},
			TOS:         2,
			Prev2Inst:   prevInst{opcode: opcodes.ILOAD_3, pc: 0},
			Prev1Inst:   prevInst{opcode: opcodes.ILOAD_2, pc: 1},
			jumpTargets: make([]bool, 4),
		}
		if ret := checkIsub(&methSub); ret != 1 {
			t.Fatalf("checkIsub returned %d, want 1", ret)
		}
		if !methSub.prevUpdated {
			t.Errorf("expected prevUpdated=true after XISUB fusion")
		}
		if methSub.Prev1Inst != (prevInst{opcode: opcodes.XISUB, pc: 0}) {
			t.Errorf("expected Prev1Inst={XISUB, 0}, got %+v", methSub.Prev1Inst)
		}
		if methSub.Prev2Inst.pc != -1 {
			t.Errorf("expected Prev2Inst cleared (pc=-1), got %+v", methSub.Prev2Inst)
		}
	})

	t.Run("WideIloadClearsPrevInstsAndPersists", func(t *testing.T) {
		meth := methData{
			PC:           1,
			Code:         []byte{opcodes.WIDE, opcodes.ILOAD, 0x00, 0x01},
			TOS:          1,
			StackOps:     make([]byte, 10),
			wideInEffect: true,
			Prev1Inst:    prevInst{opcode: opcodes.WIDE, pc: 0},
			Prev2Inst:    prevInst{opcode: opcodes.NOP, pc: 0},
		}
		if ret := checkIload(&meth); ret != 3 {
			t.Fatalf("checkIload wide returned %d, want 3", ret)
		}
		if !meth.prevUpdated || meth.Prev1Inst.pc != -1 || meth.Prev2Inst.pc != -1 {
			t.Errorf("expected clearPrevInsts after WIDE ILOAD, got prevUpdated=%v Prev1=%+v Prev2=%+v",
				meth.prevUpdated, meth.Prev1Inst, meth.Prev2Inst)
		}
	})

	t.Run("BackToBackFusionsInCheckCodeValidity", func(t *testing.T) {
		cp := createBasicCP()
		// (locals[0] + locals[1]) - (locals[2] - locals[3]) -> two adjacent fusions + final ISUB
		code := []byte{
			opcodes.ILOAD_0, // 0
			opcodes.ILOAD_1, // 1
			opcodes.IADD,    // 2 -> fuses 0..2 into XIADD 0 1
			opcodes.ILOAD_2, // 3
			opcodes.ILOAD_3, // 4
			opcodes.ISUB,    // 5 -> fuses 3..5 into XISUB 2 3
			opcodes.ISUB,    // 6 -> must NOT fuse with XISUB
			opcodes.IRETURN, // 7
		}
		if err := CheckCodeValidity(&code, cp, 6, 4, AccessFlags{}, nil); err != nil {
			t.Fatalf("CheckCodeValidity failed: %v", err)
		}
		want := []byte{
			opcodes.XIADD, 0, 1,
			opcodes.XISUB, 2, 3,
			opcodes.ISUB,
			opcodes.IRETURN,
		}
		for i := range want {
			if code[i] != want[i] {
				t.Fatalf("code mismatch: got % X, want % X", code, want)
			}
		}
	})
}

func TestCheckImul_AllPaths(t *testing.T) {
	globals.InitGlobals("test")
	savedXiadd := globals.Xiadd
	savedXisub := globals.Xisub
	savedXimult := globals.Ximult
	savedTrace := globals.TraceInst
	defer func() {
		globals.Xiadd = savedXiadd
		globals.Xisub = savedXisub
		globals.Ximult = savedXimult
		globals.TraceInst = savedTrace
	}()
	globals.Xiadd = true
	globals.Xisub = true
	globals.Ximult = true
	globals.TraceInst = false

	cp := createBasicCP()
	af := AccessFlags{}

	t.Run("All16LocalPairsFuseToXIMULT", func(t *testing.T) {
		loads := []byte{opcodes.ILOAD_0, opcodes.ILOAD_1, opcodes.ILOAD_2, opcodes.ILOAD_3}
		for i, first := range loads {
			for j, second := range loads {
				code := []byte{first, second, opcodes.IMUL, opcodes.IRETURN}
				if err := CheckCodeValidity(&code, cp, 5, 4, af, nil); err != nil {
					t.Fatalf("pair (%d,%d) failed: %v", i, j, err)
				}
				if code[0] != opcodes.XIMULT || code[1] != byte(i) || code[2] != byte(j) || code[3] != opcodes.IRETURN {
					t.Errorf("pair (%d,%d): expected [%02X %02X %02X AC], got % X",
						i, j, opcodes.XIMULT, i, j, code)
				}
			}
		}
	})

	t.Run("DisabledByFlags", func(t *testing.T) {
		// Ximult == false
		globals.Ximult = false
		globals.TraceInst = false
		code := []byte{opcodes.ILOAD_2, opcodes.ILOAD_0, opcodes.IMUL, opcodes.IRETURN}
		if err := CheckCodeValidity(&code, cp, 5, 4, af, nil); err != nil {
			t.Fatalf("CheckCodeValidity failed: %v", err)
		}
		if code[0] != opcodes.ILOAD_2 || code[1] != opcodes.ILOAD_0 || code[2] != opcodes.IMUL {
			t.Errorf("expected no fusion when Ximult=false, got % X", code)
		}

		// TraceInst == true
		globals.Ximult = true
		globals.TraceInst = true
		code = []byte{opcodes.ILOAD_2, opcodes.ILOAD_0, opcodes.IMUL, opcodes.IRETURN}
		if err := CheckCodeValidity(&code, cp, 5, 4, af, nil); err != nil {
			t.Fatalf("CheckCodeValidity failed: %v", err)
		}
		if code[0] != opcodes.ILOAD_2 || code[1] != opcodes.ILOAD_0 || code[2] != opcodes.IMUL {
			t.Errorf("expected no fusion when TraceInst=true, got % X", code)
		}

		globals.TraceInst = false
	})

	t.Run("StackUnderflowReturnsError", func(t *testing.T) {
		meth := methData{
			PC:   0,
			Code: []byte{opcodes.IMUL},
			TOS:  0,
		}
		var ret int
		errMsg := captureStderr(func() {
			ret = checkImul(&meth)
		})
		if ret != ERROR_OCCURRED {
			t.Errorf("expected ERROR_OCCURRED on TOS < 1, got %d", ret)
		}
		if !strings.Contains(errMsg, "IMUL at 0: stack underflow") {
			t.Errorf("expected stack underflow trace, got: %s", errMsg)
		}
	})

	t.Run("MalformedBytecodeBlocksFusion", func(t *testing.T) {
		code := []byte{opcodes.ILOAD_1, opcodes.ILOAD_0, opcodes.IMUL, 0xFF}
		var err error
		_ = captureStderr(func() {
			err = CheckCodeValidity(&code, cp, 5, 4, af, nil)
		})
		if err == nil {
			t.Fatalf("expected error on invalid opcode 0xFF, got nil")
		}
		if code[0] != opcodes.ILOAD_1 || code[1] != opcodes.ILOAD_0 || code[2] != opcodes.IMUL {
			t.Errorf("expected no fusion on malformed bytecode, got % X", code)
		}
	})

	t.Run("JumpTargetsOutsideSequence_FusesToXIMULT", func(t *testing.T) {
		code := []byte{
			opcodes.ICONST_0,      // 0
			opcodes.IFEQ, 0x00, 7, // 1..3 -> PC 8 (IRETURN)
			opcodes.NOP,           // 4
			opcodes.ILOAD_3,       // 5
			opcodes.ILOAD_1,       // 6
			opcodes.IMUL,          // 7
			opcodes.IRETURN,       // 8
		}
		if err := CheckCodeValidity(&code, cp, 5, 4, af, nil); err != nil {
			t.Fatalf("CheckCodeValidity failed: %v", err)
		}
		if code[5] != opcodes.XIMULT || code[6] != 0x03 || code[7] != 0x01 {
			t.Errorf("expected XIMULT fusion at PC 5..7, got % X", code[5:8])
		}
	})

	t.Run("ForwardJumpTargetsBlockFusion", func(t *testing.T) {
		cases := []struct {
			name   string
			offset byte
		}{
			{"FirstLoad_PC4", 3},
			{"SecondLoad_PC5", 4},
			{"IMUL_PC6", 5},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				code := []byte{
					opcodes.ICONST_0,              // 0
					opcodes.IFEQ, 0x00, tc.offset, // 1..3
					opcodes.ILOAD_0,               // 4
					opcodes.ILOAD_1,               // 5
					opcodes.IMUL,                  // 6
					opcodes.IRETURN,               // 7
				}
				if err := CheckCodeValidity(&code, cp, 5, 4, af, nil); err != nil {
					t.Fatalf("CheckCodeValidity failed: %v", err)
				}
				if code[4] != opcodes.ILOAD_0 || code[5] != opcodes.ILOAD_1 || code[6] != opcodes.IMUL {
					t.Errorf("%s: expected no XIMULT fusion, got % X", tc.name, code[4:7])
				}
			})
		}
	})

	t.Run("BackwardJumpTargetsBlockFusion", func(t *testing.T) {
		cases := []struct {
			name   string
			offset int16
		}{
			{"FirstLoad_PC0", -3},
			{"SecondLoad_PC1", -2},
			{"IMUL_PC2", -1},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				u := uint16(tc.offset)
				code := []byte{
					opcodes.ILOAD_0,                     // 0
					opcodes.ILOAD_1,                     // 1
					opcodes.IMUL,                        // 2
					opcodes.IFNE, byte(u >> 8), byte(u), // 3..5
					opcodes.IRETURN,                     // 6
				}
				if err := CheckCodeValidity(&code, cp, 5, 4, af, nil); err != nil {
					t.Fatalf("CheckCodeValidity failed: %v", err)
				}
				if code[0] != opcodes.ILOAD_0 || code[1] != opcodes.ILOAD_1 || code[2] != opcodes.IMUL {
					t.Errorf("%s: expected no XIMULT fusion on backward jump target, got % X", tc.name, code[0:3])
				}
			})
		}
	})

	t.Run("TableswitchTargetBlocksFusion", func(t *testing.T) {
		code := []byte{
			opcodes.ICONST_1,    // 0
			opcodes.TABLESWITCH, // 1
			0, 0,                // 2..3 padding
			0, 0, 0, 22, // 4..7 default -> 23 (IRETURN)
			0, 0, 0, 1, // 8..11 low=1
			0, 0, 0, 1, // 12..15 high=1
			0, 0, 0, 20, // 16..19 case 1 -> 21 (ILOAD_1)
			opcodes.ILOAD_0, // 20
			opcodes.ILOAD_1, // 21
			opcodes.IMUL,    // 22
			opcodes.IRETURN, // 23
		}
		if err := CheckCodeValidity(&code, cp, 5, 4, af, nil); err != nil {
			t.Fatalf("CheckCodeValidity failed: %v", err)
		}
		if code[20] != opcodes.ILOAD_0 || code[21] != opcodes.ILOAD_1 || code[22] != opcodes.IMUL {
			t.Errorf("expected no XIMULT fusion when TABLESWITCH targets ILOAD_1, got % X", code[20:23])
		}
	})

	t.Run("NonMatchingPredecessorsAndEarlyPC", func(t *testing.T) {
		nonFusing := [][]byte{
			{opcodes.IMUL},
			{opcodes.ILOAD_0, opcodes.IMUL},
			{opcodes.ICONST_1, opcodes.ICONST_2, opcodes.IMUL, opcodes.IRETURN},
			{opcodes.ILOAD_0, opcodes.SIPUSH, 0x01, 0x00, opcodes.IMUL, opcodes.IRETURN},
			{opcodes.SIPUSH, 0x00, opcodes.ILOAD_0, opcodes.ILOAD_1, opcodes.IMUL, opcodes.IRETURN},
		}
		for _, orig := range nonFusing {
			c := append([]byte(nil), orig...)
			if err := CheckCodeValidity(&c, cp, 5, 4, af, nil); err != nil {
				t.Fatalf("CheckCodeValidity failed on % X: %v", orig, err)
			}
			for i := range orig {
				if c[i] != orig[i] {
					t.Errorf("expected % X unchanged, got % X", orig, c)
					break
				}
			}
		}
	})

	t.Run("RecordsFusedPrevInstAndCollectJumps3Byte", func(t *testing.T) {
		meth := methData{
			PC:          2,
			Code:        []byte{opcodes.ILOAD_1, opcodes.ILOAD_2, opcodes.IMUL, opcodes.ISTORE_0},
			TOS:         2,
			Prev2Inst:   prevInst{opcode: opcodes.ILOAD_1, pc: 0},
			Prev1Inst:   prevInst{opcode: opcodes.ILOAD_2, pc: 1},
			jumpTargets: make([]bool, 4),
		}
		if ret := checkImul(&meth); ret != 1 {
			t.Fatalf("checkImul returned %d, want 1", ret)
		}
		if !meth.prevUpdated || meth.Prev1Inst != (prevInst{opcode: opcodes.XIMULT, pc: 0}) || meth.Prev2Inst.pc != -1 {
			t.Errorf("unexpected prev state after XIMULT: prevUpdated=%v Prev1=%+v Prev2=%+v",
				meth.prevUpdated, meth.Prev1Inst, meth.Prev2Inst)
		}

		// CollectJumps handles 3-byte XIMULT followed by GOTO back to PC 0
		code := []byte{
			opcodes.XIMULT, 1, 2,
			opcodes.GOTO, 0xFF, 0xFD,
		}
		jumps, err := CollectJumps(code)
		if err != nil {
			t.Fatalf("CollectJumps failed on XIMULT: %v", err)
		}
		if len(jumps) != 1 || jumps[0] != (JumpEntry{JumpPC: 3, TargetPC: 0}) {
			t.Errorf("unexpected jumps: %+v", jumps)
		}
	})
}

func TestFuseIntBinOp_WithILOAD(t *testing.T) {
	globals.InitGlobals("test")
	savedXiadd := globals.Xiadd
	savedXisub := globals.Xisub
	savedXimult := globals.Ximult
	savedTrace := globals.TraceInst
	defer func() {
		globals.Xiadd = savedXiadd
		globals.Xisub = savedXisub
		globals.Ximult = savedXimult
		globals.TraceInst = savedTrace
	}()
	globals.Xiadd = true
	globals.Xisub = true
	globals.Ximult = true
	globals.TraceInst = false

	cp := createBasicCP()
	af := AccessFlags{}

	ops := []struct {
		name  string
		op    byte
		fused byte
	}{
		{"XIADD", opcodes.IADD, opcodes.XIADD},
		{"XISUB", opcodes.ISUB, opcodes.XISUB},
		{"XIMULT", opcodes.IMUL, opcodes.XIMULT},
	}

	for _, op := range ops {
		t.Run(op.name+"_AllILOADCombinations", func(t *testing.T) {
			cases := []struct {
				name      string
				in        []byte
				want      []byte
				maxLocals int
			}{
				{
					name:      "ILOAD_n_plus_ILOAD_4B",
					in:        []byte{opcodes.ILOAD_2, opcodes.ILOAD, 7, op.op, opcodes.IRETURN},
					want:      []byte{op.fused, 2, 7, opcodes.NOP, opcodes.IRETURN},
					maxLocals: 10,
				},
				{
					name:      "ILOAD_plus_ILOAD_m_4B",
					in:        []byte{opcodes.ILOAD, 9, opcodes.ILOAD_1, op.op, opcodes.IRETURN},
					want:      []byte{op.fused, 9, 1, opcodes.NOP, opcodes.IRETURN},
					maxLocals: 10,
				},
				{
					name:      "ILOAD_plus_ILOAD_5B",
					in:        []byte{opcodes.ILOAD, 4, opcodes.ILOAD, 255, op.op, opcodes.IRETURN},
					want:      []byte{op.fused, 4, 255, opcodes.NOP, opcodes.NOP, opcodes.IRETURN},
					maxLocals: 256,
				},
				{
					name:      "ILOAD_same_high_local_5B",
					in:        []byte{opcodes.ILOAD, 12, opcodes.ILOAD, 12, op.op, opcodes.IRETURN},
					want:      []byte{op.fused, 12, 12, opcodes.NOP, opcodes.NOP, opcodes.IRETURN},
					maxLocals: 16,
				},
				{
					name:      "ILOAD_low_index_encoded_as_2B",
					in:        []byte{opcodes.ILOAD, 0, opcodes.ILOAD, 3, op.op, opcodes.IRETURN},
					want:      []byte{op.fused, 0, 3, opcodes.NOP, opcodes.NOP, opcodes.IRETURN},
					maxLocals: 4,
				},
			}

			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					code := append([]byte(nil), tc.in...)
					if err := CheckCodeValidity(&code, cp, 6, tc.maxLocals, af, nil); err != nil {
						t.Fatalf("CheckCodeValidity failed: %v", err)
					}
					if len(code) != len(tc.want) {
						t.Fatalf("len mismatch: got %d, want %d", len(code), len(tc.want))
					}
					for i := range tc.want {
						if code[i] != tc.want[i] {
							t.Fatalf("got % X, want % X", code, tc.want)
						}
					}
				})
			}
		})
	}

	t.Run("JumpTargetsBlockILOADFusion", func(t *testing.T) {
		// 0: ICONST_0
		// 1..3: IFEQ +off
		// 4..5: ILOAD 5
		// 6..7: ILOAD 6
		// 8:    IADD
		// 9:    IRETURN
		targets := []struct {
			name   string
			offset byte
		}{
			{"TargetFirstILOAD_PC4", 3},
			{"TargetSecondILOAD_PC6", 5},
			{"TargetIADD_PC8", 7},
		}
		for _, tc := range targets {
			t.Run(tc.name, func(t *testing.T) {
				code := []byte{
					opcodes.ICONST_0,
					opcodes.IFEQ, 0x00, tc.offset,
					opcodes.ILOAD, 5,
					opcodes.ILOAD, 6,
					opcodes.IADD,
					opcodes.IRETURN,
				}
				orig := append([]byte(nil), code...)
				if err := CheckCodeValidity(&code, cp, 6, 10, af, nil); err != nil {
					t.Fatalf("CheckCodeValidity failed: %v", err)
				}
				for i := range orig {
					if code[i] != orig[i] {
						t.Fatalf("%s: expected no fusion (% X), got % X", tc.name, orig, code)
					}
				}
			})
		}

		// Jump targeting IRETURN at PC 9 (outside sequence) MUST allow fusion and keep PC 9 intact
		code := []byte{
			opcodes.ICONST_0,
			opcodes.IFEQ, 0x00, 8, // 1 + 8 = 9 (IRETURN)
			opcodes.ILOAD, 5,
			opcodes.ILOAD, 6,
			opcodes.IADD,
			opcodes.IRETURN,
		}
		if err := CheckCodeValidity(&code, cp, 6, 10, af, nil); err != nil {
			t.Fatalf("CheckCodeValidity failed: %v", err)
		}
		want := []byte{
			opcodes.ICONST_0,
			opcodes.IFEQ, 0x00, 8,
			opcodes.XIADD, 5, 6, opcodes.NOP, opcodes.NOP,
			opcodes.IRETURN,
		}
		for i := range want {
			if code[i] != want[i] {
				t.Fatalf("outside jump target: got % X, want % X", code, want)
			}
		}
		// Verify CollectJumps still validates the rewritten bytecode cleanly
		jumps, err := CollectJumps(code)
		if err != nil {
			t.Fatalf("CollectJumps failed after ILOAD fusion: %v", err)
		}
		if len(jumps) != 1 || jumps[0] != (JumpEntry{JumpPC: 1, TargetPC: 9}) {
			t.Fatalf("unexpected jumps after ILOAD fusion: %+v", jumps)
		}
	})

	t.Run("WideILOAD_LLOAD_AndOutOfBoundsMaxLocals_DoNotFuse", func(t *testing.T) {
		nonFusing := []struct {
			name      string
			code      []byte
			maxLocals int
		}{
			{
				name:      "WIDE_ILOAD_then_ILOAD",
				code:      []byte{opcodes.WIDE, opcodes.ILOAD, 0x00, 0x05, opcodes.ILOAD, 6, opcodes.IADD, opcodes.IRETURN},
				maxLocals: 10,
			},
			{
				name:      "ILOAD_then_WIDE_ILOAD",
				code:      []byte{opcodes.ILOAD, 5, opcodes.WIDE, opcodes.ILOAD, 0x00, 0x06, opcodes.ISUB, opcodes.IRETURN},
				maxLocals: 10,
			},
			{
				name:      "WIDE_ILOAD_then_ILOAD_0",
				code:      []byte{opcodes.WIDE, opcodes.ILOAD, 0x01, 0x00, opcodes.ILOAD_0, opcodes.IMUL, opcodes.IRETURN},
				maxLocals: 300,
			},
			{
				name:      "LLOAD_then_ILOAD",
				code:      []byte{opcodes.LLOAD, 4, opcodes.ILOAD, 6, opcodes.IADD, opcodes.IRETURN},
				maxLocals: 10,
			},
			{
				name:      "ILOAD_then_LLOAD",
				code:      []byte{opcodes.ILOAD, 4, opcodes.LLOAD, 6, opcodes.ISUB, opcodes.IRETURN},
				maxLocals: 10,
			},
			{
				name:      "ILOAD_index_equals_MaxLocals",
				code:      []byte{opcodes.ILOAD, 5, opcodes.ILOAD_1, opcodes.IADD, opcodes.IRETURN},
				maxLocals: 5,
			},
			{
				name:      "ILOAD_second_index_exceeds_MaxLocals",
				code:      []byte{opcodes.ILOAD_1, opcodes.ILOAD, 8, opcodes.IMUL, opcodes.IRETURN},
				maxLocals: 6,
			},
		}

		for _, tc := range nonFusing {
			t.Run(tc.name, func(t *testing.T) {
				code := append([]byte(nil), tc.code...)
				if err := CheckCodeValidity(&code, cp, 6, tc.maxLocals, af, nil); err != nil {
					t.Fatalf("CheckCodeValidity failed: %v", err)
				}
				for i := range tc.code {
					if code[i] != tc.code[i] {
						t.Fatalf("%s: expected unchanged % X, got % X", tc.name, tc.code, code)
					}
				}
			})
		}
	})

	t.Run("BackToBackMixedLengthFusions", func(t *testing.T) {
		code := []byte{
			opcodes.ILOAD, 4, opcodes.ILOAD, 5, opcodes.IADD, // 0..4 (5B) -> XIADD 4 5 NOP NOP
			opcodes.ILOAD_1, opcodes.ILOAD, 6, opcodes.ISUB, // 5..8 (4B) -> XISUB 1 6 NOP
			opcodes.ILOAD, 7, opcodes.ILOAD_2, opcodes.IMUL, // 9..12 (4B) -> XIMULT 7 2 NOP
			opcodes.IADD,    // 13 -> must NOT fuse
			opcodes.ISUB,    // 14 -> must NOT fuse
			opcodes.IRETURN, // 15
		}
		if err := CheckCodeValidity(&code, cp, 8, 10, af, nil); err != nil {
			t.Fatalf("CheckCodeValidity failed: %v", err)
		}
		want := []byte{
			opcodes.XIADD, 4, 5, opcodes.NOP, opcodes.NOP,
			opcodes.XISUB, 1, 6, opcodes.NOP,
			opcodes.XIMULT, 7, 2, opcodes.NOP,
			opcodes.IADD,
			opcodes.ISUB,
			opcodes.IRETURN,
		}
		for i := range want {
			if code[i] != want[i] {
				t.Fatalf("back-to-back mixed fusions: got % X, want % X", code, want)
			}
		}
	})
}

func TestFuseIntConstOp_XIADDC_XIMULTC(t *testing.T) {
	globals.InitGlobals("test")
	savedXiadd := globals.Xiadd
	savedXisub := globals.Xisub
	savedXimult := globals.Ximult
	savedXiaddc := globals.Xiaddc
	savedXimultc := globals.Ximultc
	savedTrace := globals.TraceInst
	defer func() {
		globals.Xiadd = savedXiadd
		globals.Xisub = savedXisub
		globals.Ximult = savedXimult
		globals.Xiaddc = savedXiaddc
		globals.Ximultc = savedXimultc
		globals.TraceInst = savedTrace
	}()
	globals.Xiadd = true
	globals.Xisub = true
	globals.Ximult = true
	globals.Xiaddc = true
	globals.Ximultc = true
	globals.TraceInst = false

	cp := createBasicCP()
	af := AccessFlags{}

	t.Run("IADD_AllConstantShapesAndOrders", func(t *testing.T) {
		cases := []struct {
			name      string
			in        []byte
			want      []byte
			maxLocals int
		}{
			{"ILOAD_n_ICONST_M1_3B", []byte{opcodes.ILOAD_2, opcodes.ICONST_M1, opcodes.IADD, opcodes.IRETURN}, []byte{opcodes.XIADDC, 2, 0xFF, opcodes.IRETURN}, 4},
			{"ILOAD_n_ICONST_5_3B", []byte{opcodes.ILOAD_0, opcodes.ICONST_5, opcodes.IADD, opcodes.IRETURN}, []byte{opcodes.XIADDC, 0, 5, opcodes.IRETURN}, 4},
			{"ICONST_3_ILOAD_n_3B", []byte{opcodes.ICONST_3, opcodes.ILOAD_1, opcodes.IADD, opcodes.IRETURN}, []byte{opcodes.XIADDC, 1, 3, opcodes.IRETURN}, 4},
			{"ILOAD_n_BIPUSH_pos_4B", []byte{opcodes.ILOAD_3, opcodes.BIPUSH, 127, opcodes.IADD, opcodes.IRETURN}, []byte{opcodes.XIADDC, 3, 127, opcodes.NOP, opcodes.IRETURN}, 4},
			{"ILOAD_n_BIPUSH_min_4B", []byte{opcodes.ILOAD_1, opcodes.BIPUSH, 0x80, opcodes.IADD, opcodes.IRETURN}, []byte{opcodes.XIADDC, 1, 0x80, opcodes.NOP, opcodes.IRETURN}, 4},
			{"BIPUSH_ILOAD_n_4B", []byte{opcodes.BIPUSH, 42, opcodes.ILOAD_2, opcodes.IADD, opcodes.IRETURN}, []byte{opcodes.XIADDC, 2, 42, opcodes.NOP, opcodes.IRETURN}, 4},
			{"ILOAD_ICONST_0_4B", []byte{opcodes.ILOAD, 10, opcodes.ICONST_0, opcodes.IADD, opcodes.IRETURN}, []byte{opcodes.XIADDC, 10, 0, opcodes.NOP, opcodes.IRETURN}, 12},
			{"ICONST_M1_ILOAD_4B", []byte{opcodes.ICONST_M1, opcodes.ILOAD, 255, opcodes.IADD, opcodes.IRETURN}, []byte{opcodes.XIADDC, 255, 0xFF, opcodes.NOP, opcodes.IRETURN}, 256},
			{"ILOAD_BIPUSH_5B", []byte{opcodes.ILOAD, 7, opcodes.BIPUSH, 0xF3, opcodes.IADD, opcodes.IRETURN}, []byte{opcodes.XIADDC, 7, 0xF3, opcodes.NOP, opcodes.NOP, opcodes.IRETURN}, 10},
			{"BIPUSH_ILOAD_5B", []byte{opcodes.BIPUSH, 101, opcodes.ILOAD, 14, opcodes.IADD, opcodes.IRETURN}, []byte{opcodes.XIADDC, 14, 101, opcodes.NOP, opcodes.NOP, opcodes.IRETURN}, 16},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				code := append([]byte(nil), tc.in...)
				if err := CheckCodeValidity(&code, cp, 6, tc.maxLocals, af, nil); err != nil {
					t.Fatalf("CheckCodeValidity failed: %v", err)
				}
				if len(code) != len(tc.want) {
					t.Fatalf("len mismatch: got %d want %d", len(code), len(tc.want))
				}
				for i := range tc.want {
					if code[i] != tc.want[i] {
						t.Fatalf("got % X, want % X", code, tc.want)
					}
				}
			})
		}
	})

	t.Run("ISUB_SignReversalIntoXIADDC", func(t *testing.T) {
		cases := []struct {
			name      string
			in        []byte
			want      []byte
			maxLocals int
		}{
			{"ILOAD_n_ICONST_1_3B", []byte{opcodes.ILOAD_2, opcodes.ICONST_1, opcodes.ISUB, opcodes.IRETURN}, []byte{opcodes.XIADDC, 2, 0xFF, opcodes.IRETURN}, 4},
			{"ILOAD_n_ICONST_M1_3B", []byte{opcodes.ILOAD_2, opcodes.ICONST_M1, opcodes.ISUB, opcodes.IRETURN}, []byte{opcodes.XIADDC, 2, 1, opcodes.IRETURN}, 4},
			{"ILOAD_n_ICONST_0_3B", []byte{opcodes.ILOAD_1, opcodes.ICONST_0, opcodes.ISUB, opcodes.IRETURN}, []byte{opcodes.XIADDC, 1, 0, opcodes.IRETURN}, 4},
			{"ILOAD_n_BIPUSH_13_4B", []byte{opcodes.ILOAD_3, opcodes.BIPUSH, 13, opcodes.ISUB, opcodes.IRETURN}, []byte{opcodes.XIADDC, 3, 0xF3, opcodes.NOP, opcodes.IRETURN}, 4},
			{"ILOAD_ICONST_5_4B", []byte{opcodes.ILOAD, 6, opcodes.ICONST_5, opcodes.ISUB, opcodes.IRETURN}, []byte{opcodes.XIADDC, 6, 0xFB, opcodes.NOP, opcodes.IRETURN}, 8},
			{"ILOAD_BIPUSH_127_5B", []byte{opcodes.ILOAD, 8, opcodes.BIPUSH, 127, opcodes.ISUB, opcodes.IRETURN}, []byte{opcodes.XIADDC, 8, 0x81, opcodes.NOP, opcodes.NOP, opcodes.IRETURN}, 10},
			{"ILOAD_BIPUSH_neg127_5B", []byte{opcodes.ILOAD, 8, opcodes.BIPUSH, 0x81, opcodes.ISUB, opcodes.IRETURN}, []byte{opcodes.XIADDC, 8, 127, opcodes.NOP, opcodes.NOP, opcodes.IRETURN}, 10},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				code := append([]byte(nil), tc.in...)
				if err := CheckCodeValidity(&code, cp, 6, tc.maxLocals, af, nil); err != nil {
					t.Fatalf("CheckCodeValidity failed: %v", err)
				}
				for i := range tc.want {
					if code[i] != tc.want[i] {
						t.Fatalf("got % X, want % X", code, tc.want)
					}
				}
			})
		}

		// ISUB with BIPUSH -128 (0x80) and reversed const - local must NOT fuse
		nonFusing := [][]byte{
			{opcodes.ILOAD_1, opcodes.BIPUSH, 0x80, opcodes.ISUB, opcodes.IRETURN},
			{opcodes.ILOAD, 5, opcodes.BIPUSH, 0x80, opcodes.ISUB, opcodes.IRETURN},
			{opcodes.ICONST_1, opcodes.ILOAD_0, opcodes.ISUB, opcodes.IRETURN},
			{opcodes.BIPUSH, 10, opcodes.ILOAD, 5, opcodes.ISUB, opcodes.IRETURN},
		}
		for _, orig := range nonFusing {
			code := append([]byte(nil), orig...)
			if err := CheckCodeValidity(&code, cp, 6, 10, af, nil); err != nil {
				t.Fatalf("CheckCodeValidity failed on % X: %v", orig, err)
			}
			for i := range orig {
				if code[i] != orig[i] {
					t.Fatalf("expected % X unchanged, got % X", orig, code)
				}
			}
		}
	})

	t.Run("IMUL_AllConstantShapesAndOrders", func(t *testing.T) {
		cases := []struct {
			name      string
			in        []byte
			want      []byte
			maxLocals int
		}{
			{"ILOAD_n_ICONST_2_3B", []byte{opcodes.ILOAD_2, opcodes.ICONST_2, opcodes.IMUL, opcodes.IRETURN}, []byte{opcodes.XIMULTC, 2, 2, opcodes.IRETURN}, 4},
			{"ICONST_M1_ILOAD_n_3B", []byte{opcodes.ICONST_M1, opcodes.ILOAD_3, opcodes.IMUL, opcodes.IRETURN}, []byte{opcodes.XIMULTC, 3, 0xFF, opcodes.IRETURN}, 4},
			{"ILOAD_n_BIPUSH_17_4B", []byte{opcodes.ILOAD_2, opcodes.BIPUSH, 17, opcodes.IMUL, opcodes.IRETURN}, []byte{opcodes.XIMULTC, 2, 17, opcodes.NOP, opcodes.IRETURN}, 4},
			{"BIPUSH_31_ILOAD_n_4B", []byte{opcodes.BIPUSH, 31, opcodes.ILOAD_1, opcodes.IMUL, opcodes.IRETURN}, []byte{opcodes.XIMULTC, 1, 31, opcodes.NOP, opcodes.IRETURN}, 4},
			{"ILOAD_ICONST_3_4B", []byte{opcodes.ILOAD, 4, opcodes.ICONST_3, opcodes.IMUL, opcodes.IRETURN}, []byte{opcodes.XIMULTC, 4, 3, opcodes.NOP, opcodes.IRETURN}, 6},
			{"ICONST_5_ILOAD_4B", []byte{opcodes.ICONST_5, opcodes.ILOAD, 9, opcodes.IMUL, opcodes.IRETURN}, []byte{opcodes.XIMULTC, 9, 5, opcodes.NOP, opcodes.IRETURN}, 10},
			{"ILOAD_BIPUSH_min_5B", []byte{opcodes.ILOAD, 5, opcodes.BIPUSH, 0x80, opcodes.IMUL, opcodes.IRETURN}, []byte{opcodes.XIMULTC, 5, 0x80, opcodes.NOP, opcodes.NOP, opcodes.IRETURN}, 8},
			{"BIPUSH_31_ILOAD_5B", []byte{opcodes.BIPUSH, 31, opcodes.ILOAD, 12, opcodes.IMUL, opcodes.IRETURN}, []byte{opcodes.XIMULTC, 12, 31, opcodes.NOP, opcodes.NOP, opcodes.IRETURN}, 16},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				code := append([]byte(nil), tc.in...)
				if err := CheckCodeValidity(&code, cp, 6, tc.maxLocals, af, nil); err != nil {
					t.Fatalf("CheckCodeValidity failed: %v", err)
				}
				for i := range tc.want {
					if code[i] != tc.want[i] {
						t.Fatalf("got % X, want % X", code, tc.want)
					}
				}
			})
		}
	})

	t.Run("FlagsAndJumpTargetsAndCollectJumps", func(t *testing.T) {
		// Independent flags: Xiadd=false does not block Xiaddc, and Xiaddc=false blocks XIADDC
		globals.Xiadd = false
		globals.Xisub = false
		globals.Xiaddc = true
		c1 := []byte{opcodes.ILOAD_1, opcodes.BIPUSH, 7, opcodes.IADD, opcodes.IRETURN}
		if err := CheckCodeValidity(&c1, cp, 6, 4, af, nil); err != nil {
			t.Fatalf("CheckCodeValidity failed: %v", err)
		}
		if c1[0] != opcodes.XIADDC || c1[1] != 1 || c1[2] != 7 || c1[3] != opcodes.NOP {
			t.Fatalf("expected XIADDC when Xiadd=false and Xiaddc=true, got % X", c1)
		}

		globals.Xiaddc = false
		globals.Ximultc = false
		c2 := []byte{opcodes.ILOAD_1, opcodes.BIPUSH, 7, opcodes.ISUB, opcodes.IRETURN}
		c3 := []byte{opcodes.ILOAD_1, opcodes.ICONST_3, opcodes.IMUL, opcodes.IRETURN}
		if err := CheckCodeValidity(&c2, cp, 6, 4, af, nil); err != nil {
			t.Fatalf("CheckCodeValidity failed: %v", err)
		}
		if err := CheckCodeValidity(&c3, cp, 6, 4, af, nil); err != nil {
			t.Fatalf("CheckCodeValidity failed: %v", err)
		}
		if c2[0] != opcodes.ILOAD_1 || c3[0] != opcodes.ILOAD_1 {
			t.Fatalf("expected no const fusion when flags false, got % X / % X", c2, c3)
		}
		globals.Xiadd = true
		globals.Xisub = true
		globals.Xiaddc = true
		globals.Ximultc = true

		// Jump targeting middle BIPUSH blocks fusion
		guarded := []byte{
			opcodes.ICONST_0,
			opcodes.IFEQ, 0x00, 5, // 1 + 5 = 6 (BIPUSH)
			opcodes.ILOAD, 5, // 4..5
			opcodes.BIPUSH, 13, // 6..7
			opcodes.ISUB,    // 8
			opcodes.IRETURN, // 9
		}
		orig := append([]byte(nil), guarded...)
		if err := CheckCodeValidity(&guarded, cp, 6, 8, af, nil); err != nil {
			t.Fatalf("CheckCodeValidity failed: %v", err)
		}
		for i := range orig {
			if guarded[i] != orig[i] {
				t.Fatalf("jump target should block const fusion, got % X", guarded)
			}
		}

		// CollectJumps parses 3-byte XIADDC and XIMULTC + trailing NOPs + GOTO
		fused := []byte{
			opcodes.XIADDC, 4, 0xF3, opcodes.NOP, opcodes.NOP, // 0..4
			opcodes.XIMULTC, 5, 3, opcodes.NOP, // 5..8
			opcodes.GOTO, 0xFF, 0xF7, // 9..11 -> 9 - 9 = 0
		}
		jumps, err := CollectJumps(fused)
		if err != nil {
			t.Fatalf("CollectJumps failed on XIADDC/XIMULTC: %v", err)
		}
		if len(jumps) != 1 || jumps[0] != (JumpEntry{JumpPC: 9, TargetPC: 0}) {
			t.Fatalf("unexpected jumps: %+v", jumps)
		}
	})
}
