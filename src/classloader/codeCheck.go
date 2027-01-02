/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2024-6 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package classloader

import (
	"encoding/binary"
	"errors"
	"fmt"

	"jacobin/src/excNames"
	"jacobin/src/frames"
	"jacobin/src/globals"
	"jacobin/src/opcodes"
	"jacobin/src/trace"
	"jacobin/src/types"
	"math"
	"os"
)

// Here we check the bytecodes of a method. The method is passed as a slice of bytes.
// The instructions are checked via a function lookup table that calls the verifier
// function. That function returns either an error code or the number of bytes to skip
// to reach the next bytecode. If an error occurs, a ClassFormatException is thrown.
//
// This is also the place where bytecodes are optimized. At present, we have some
// simple bytecode fusion, where a common sequence of instructions are reduced to a
// single bytecode instruction.
//

type prevInst struct {
	opcode byte
	pc     int // PC of the instruction, or -1 if none yet
}

type methData struct {
	PC           int
	CP           *CPool
	Code         []byte
	TOS          int
	StackOps     []byte // holds the frames.Operand's entry type
	StackEntries int
	MaxStack     int
	MaxLocals    int
	wideInEffect bool
	Prev1Inst    prevInst    // preceding instruction (opcode and PC)
	Prev2Inst    prevInst    // instruction two steps ago (opcode and PC)
	prevUpdated  bool        // true if the handler already updated Prev1Inst/Prev2Inst
	Jumps        []JumpEntry // all jumps in the method, populated by CollectJumps
	jumpTargets  []bool      // jumpTargets[pc] is true if pc is the target of any jump
}

// recordFusedInst updates Prev1Inst/Prev2Inst after a multi-instruction fusion
// replaces instructions starting at startPC with fusedOp.
func (m *methData) recordFusedInst(fusedOp byte, startPC int) {
	m.Prev2Inst = prevInst{pc: -1}
	m.Prev1Inst = prevInst{opcode: fusedOp, pc: startPC}
	m.prevUpdated = true
}

// clearPrevInsts resets Prev1Inst/Prev2Inst and prevents the main loop from
// overwriting the reset after the current instruction completes.
func (m *methData) clearPrevInsts() {
	m.Prev1Inst = prevInst{pc: -1}
	m.Prev2Inst = prevInst{pc: -1}
	m.prevUpdated = true
}

type BytecodeFunc func(*methData) int

const ERROR_OCCURRED = math.MaxInt32

var CheckTable = [256]BytecodeFunc{
	return1,               // NOP             0x00
	incrementStackEntries, // ACONST_NULL     0x01
	pushInt,               // ICONST_M1       0x02
	pushInt,               // ICONST_0        0x03
	pushInt,               // ICONST_1        0x04
	pushInt,               // ICONST_2        0x05
	pushInt,               // ICONST_3        0x06
	pushInt,               // ICONST_4        0x07
	pushInt,               // ICONST_5        0x08
	pushInt,               // LCONST_0        0x09
	pushInt,               // LCONST_1        0x0A
	pushFloat,             // FCONST_0        0x0B
	pushFloat,             // FCONST_1        0x0C
	pushFloat,             // FCONST_2        0x0D
	pushFloat,             // DCONST_0        0x0E
	pushFloat,             // DCONST_1        0x0F
	checkBipush,           // BIPUSH          0x10
	checkSipush,           // SIPUSH          0x11
	pushIntRet2,           // LDC             0x12
	pushIntRet3,           // LDC_W           0x13
	pushIntRet3,           // LDC2_W          0x14
	checkIload,            // ILOAD           0x15
	checkIload,            // LLOAD           0x16
	pushFloatRet2,         // FLOAD           0x17
	pushFloatRet2,         // DLOAD           0x18
	pushIntRet2,           // ALOAD           0x19
	checkIload0,           // ILOAD_0         0x1A
	checkIload1,           // ILOAD_1         0x1B
	checkIload2,           // ILOAD_2         0x1C
	checkIload3,           // ILOAD_3         0x1D
	checkLload0,           // LLOAD_0         0x1E
	checkLload1,           // LLOAD_1         0x1F
	checkLload2,           // LLOAD_2         0x20
	checkLload3,           // LLOAD_3         0x21
	checkIload0,           // FLOAD_0         0x22 **Fix
	checkIload1,           // FLOAD_1         0x23
	checkIload2,           // FLOAD_2         0x24
	checkIload3,           // FLOAD_3         0x25
	checkLload0,           // DLOAD_0         0x26
	checkLload1,           // DLOAD_1         0x27
	checkLload2,           // DLOAD_2         0x28
	checkLload3,           // DLOAD_3         0x29
	checkAload0,           // ALOAD_0         0x2A
	checkAload1,           // ALOAD_1         0x2B
	checkAload2,           // ALOAD_2         0x2C
	checkAload3,           // ALOAD_3         0x2D
	pushInt,               // IALOAD          0x2E
	pushInt,               // LALOAD          0x2F
	pushInt,               // FALOAD          0x30
	pushInt,               // DALOAD          0x31
	pushInt,               // AALOAD          0x32
	pushInt,               // BALOAD          0x33
	pushInt,               // CALOAD          0x34
	pushInt,               // SALOAD          0x35
	storeIntRet2,          // ISTORE          0x36
	storeIntRet2,          // LSTORE          0x37
	storeFloatRet2,        // FSTORE          0x38
	storeFloatRet2,        // DSTORE          0x39
	storeIntRet2,          // ASTORE          0x3A
	storeInt,              // ISTORE_0        0x3B
	storeInt,              // ISTORE_1        0x3C
	storeInt,              // ISTORE_2        0x3D
	storeInt,              // ISTORE_3        0x3E
	storeInt,              // LSTORE_0        0x3F
	storeInt,              // LSTORE_1        0x40
	storeInt,              // LSTORE_2        0x41
	storeInt,              // LSTORE_3        0x42
	storeFloat,            // FSTORE_0        0x43
	storeFloat,            // FSTORE_1        0x44
	storeFloat,            // FSTORE_2        0x45
	storeFloat,            // FSTORE_3        0x46
	storeFloat,            // DSTORE_0        0x47
	storeFloat,            // DSTORE_1        0x48
	storeFloat,            // DSTORE_2        0x49
	storeFloat,            // DSTORE_3        0x4A
	storeInt,              // ASTORE_0        0x4B
	storeInt,              // ASTORE_1        0x4C
	storeInt,              // ASTORE_2        0x4D
	storeInt,              // ASTORE_3        0x4E
	storeInt,              // IASTORE         0x4F
	storeInt,              // LASTORE         0x50
	storeInt,              // FASTORE         0x51
	storeInt,              // DASTORE         0x52
	storeInt,              // AASTORE         0x53
	storeInt,              // BASTORE         0x54
	storeInt,              // CASTORE         0x55
	storeInt,              // SASTORE         0x56
	checkPop,              // POP             0x57
	checkPop2,             // POP2            0x58
	checkDup1,             // DUP             0x59
	checkDup1,             // DUP_X1          0x5A
	checkDup1,             // DUP_X2          0x5B
	checkDup2,             // DUP2            0x5C
	checkDup2x1,           // DUP2_X1         0x5D
	checkDup2x2,           // DUP2_X2         0x5E
	return1,               // SWAP            0x5F
	checkIadd,             // IADD            0x60
	decrementStackEntries, // LADD            0x61
	decrementStackEntries, // FADD            0x62
	decrementStackEntries, // DADD            0x63
	checkIsub,             // ISUB            0x64
	decrementStackEntries, // LSUB            0x65
	decrementStackEntries, // FSUB            0x66
	decrementStackEntries, // DSUB            0x67
	checkImul,             // IMUL            0x68
	decrementStackEntries, // LMUL            0x69
	decrementStackEntries, // FMUL            0x6A
	decrementStackEntries, // DMUL            0x6B
	decrementStackEntries, // IDIV            0x6C
	decrementStackEntries, // LDIV            0x6D
	decrementStackEntries, // FDIV            0x6E
	decrementStackEntries, // DDIV            0x6F
	decrementStackEntries, // IREM            0x70
	decrementStackEntries, // LREM            0x71
	decrementStackEntries, // FREM            0x72
	decrementStackEntries, // DREM            0x73
	decrementStackEntries, // INEG            0x74
	decrementStackEntries, // LNEG            0x75
	decrementStackEntries, // FNEG            0x76
	decrementStackEntries, // DNEG            0x77
	decrementStackEntries, // ISHL            0x78
	decrementStackEntries, // LSHL            0x79
	decrementStackEntries, // ISHR            0x7A
	decrementStackEntries, // LSHR            0x7B
	decrementStackEntries, // IUSHR           0x7C
	decrementStackEntries, // LUSHR           0x7D
	decrementStackEntries, // IAND            0x7E
	decrementStackEntries, // LAND            0x7F
	decrementStackEntries, // IOR             0x80
	decrementStackEntries, // LOR             0x81
	decrementStackEntries, // IXOR            0x82
	decrementStackEntries, // LXOR            0x83
	return3,               // IINC            0x84
	return1,               // I2L             0x85
	return1,               // I2F             0x86
	return1,               // I2D             0x87
	return1,               // L2I             0x88
	return1,               // L2F             0x89
	return1,               // L2D             0x8A
	return1,               // F2I             0x8B
	return1,               // F2L             0x8C
	return1,               // F2D             0x8D
	return1,               // D2I             0x8E
	return1,               // D2L             0x8F
	return1,               // D2F             0x90
	return1,               // I2B             0x91
	return1,               // I2C             0x92
	return1,               // I2S             0x93
	decrementStackEntries, // LCMP            0x94
	decrementStackEntries, // FCMPL           0x95
	decrementStackEntries, // FCMPG           0x96
	decrementStackEntries, // DCMPL           0x97
	decrementStackEntries, // DCMPG           0x98
	checkIfzero,           // IFEQ            0x99
	checkIfzero,           // IFNE            0x9A
	checkIfzero,           // IFLT            0x9B
	checkIfzero,           // IFGE            0x9C
	checkIfzero,           // IFGT            0x9D
	checkIfzero,           // IFLE            0x9E
	checkIf,               // IF_ICMPEQ       0x9F
	checkIf,               // IF_ICMPNE       0xA0
	checkIf,               // IF_ICMPLT       0xA1
	checkIf,               // IF_ICMPGE       0xA2
	checkIf,               // IF_ICMPGT       0xA3
	checkIf,               // IF_ICMPLE       0xA4
	checkIf,               // IF_ACMPEQ       0xA5
	checkIf,               // IF_ACMPNE       0xA6
	checkGoto,             // GOTO            0xA7
	checkGoto,             // JSR             0xA8
	return2,               // RET             0xA9
	checkTableSwitch,      // TABLESWITCH     0xAA
	checkLookupswitch,     // LOOKUPSWITCH    0xAB
	return1,               // IRETURN         0xAC
	return1,               // LRETURN         0xAD
	return1,               // FRETURN         0xAE
	return1,               // DRETURN         0xAF
	return1,               // ARETURN         0xB0
	return1,               // RETURN          0xB1
	checkGetstatic,        // GETSTATIC       0xB2
	checkPutstatic,        // PUTSTATIC       0xB3
	checkGetfield,         // GETFIELD        0xB4
	checkPutfield,         // PUTFIELD        0xB5
	checkInvokevirtual,    // INVOKEVIRTUAL   0xB6
	checkInvokespecial,    // INVOKESPECIAL   0xB7
	checkInvokestatic,     // INVOKESTATIC    0xB8
	checkInvokeinterface,  // INVOKEINTERFACE 0xB9
	checkInvokedynamic,    // INVOKEDYNAMIC   0xBA
	checkNew,              // NEW             0xBB
	checkNewArray,         // NEWARRAY        0xBC
	checkAnewarray,        // ANEWARRAY       0xBD
	return1,               // ARRAYLENGTH     0xBE
	return1,               // ATHROW          0xBF
	return3,               // CHECKCAST       0xC0
	return3,               // INSTANCEOF      0xC1
	return1,               // MONITORENTER    0xC2
	return1,               // MONITOREXIT     0xC3
	checkWide,             // WIDE            0xC4
	checkMultianewarray,   // MULTIANEWARRAY  0xC5
	return3,               // IFNULL          0xC6
	return3,               // IFNONNULL       0xC7
	checkGotow,            // GOTO_W          0xC8
	return5,               // JSR_W           0xC9
	return1,               // BREAKPOINT      0xCA
	invalidBytecode,       // 0xCB All following bytecodes (thru 0xFF) are invalid in a class file
	invalidBytecode,       // 0xCC
	invalidBytecode,       // 0xCD
	invalidBytecode,       // 0xCE
	invalidBytecode,       // 0xCF
	invalidBytecode,       // 0xD0
	invalidBytecode,       // 0xD1
	invalidBytecode,       // 0xD2
	invalidBytecode,       // 0xD3
	invalidBytecode,       // 0xD4
	invalidBytecode,       // 0xD5
	invalidBytecode,       // 0xD6
	invalidBytecode,       // 0xD7
	invalidBytecode,       // 0xD8
	invalidBytecode,       // 0xD9
	invalidBytecode,       // 0xDA
	invalidBytecode,       // 0xDB
	invalidBytecode,       // 0xDC
	invalidBytecode,       // 0xDD
	invalidBytecode,       // 0xDE
	invalidBytecode,       // 0xDF
	invalidBytecode,       // 0xE0
	invalidBytecode,       // 0xE1
	invalidBytecode,       // 0xE2
	invalidBytecode,       // 0xE3
	invalidBytecode,       // 0xE4
	invalidBytecode,       // 0xE5
	invalidBytecode,       // 0xE6
	invalidBytecode,       // 0xE7
	invalidBytecode,       // 0xE8
	invalidBytecode,       // 0xE9
	invalidBytecode,       // 0xEA
	invalidBytecode,       // 0xEB
	invalidBytecode,       // 0xEC
	invalidBytecode,       // 0xED
	invalidBytecode,       // 0xEE
	invalidBytecode,       // 0xEF
	invalidBytecode,       // 0xF0
	invalidBytecode,       // 0xF1
	invalidBytecode,       // 0xF2
	invalidBytecode,       // 0xF3
	invalidBytecode,       // 0xF4
	invalidBytecode,       // 0xF5
	invalidBytecode,       // 0xF6
	invalidBytecode,       // 0xF7
	invalidBytecode,       // 0xF8
	invalidBytecode,       // 0xF9
	invalidBytecode,       // 0xFA
	invalidBytecode,       // 0xFB
	invalidBytecode,       // 0xFC
	invalidBytecode,       // 0xFD
	invalidBytecode,       // 0xFE
	invalidBytecode,       // 0xFF
}

var deployOK = false

func CheckCodeValidity(codePtr *[]byte, cp *CPool, maxStack int, maxLocals int, access AccessFlags, methNamePtr *string) error {

	meth := methData{}

	if codePtr == nil {
		errMsg := "CheckCodeValidity: ptr to code segment is nil"
		return errors.New(errMsg)
	}
	code := *codePtr
	// check that the code is valid
	if code == nil || len(code) == 0 {
		if access.ClassIsAbstract {
			return nil
		}
		errMsg := "CheckCodeValidity: Empty code segment"
		return errors.New(errMsg)
	}

	if cp == nil {
		errMsg := "CheckCodeValidity: ptr to constant pool is nil"
		return errors.New(errMsg)
	}

	meth.CP = cp
	if len(meth.CP.CpIndex) == 0 {
		errMsg := "CheckCodeValidity: empty constant pool"
		return errors.New(errMsg)
	}

	var methName string
	if methNamePtr == nil {
		methName = "not specified"
	} else {
		methName = *methNamePtr
	}

	meth.Code = code
	meth.PC = 0
	meth.MaxStack = maxStack
	meth.MaxLocals = maxLocals
	meth.StackOps = make([]byte, 10_000) // eventually, size will == MaxStack
	meth.StackEntries = 0
	if deployOK {
		meth.TOS = 0
	} else {
		meth.TOS = 1000 // arbitrary value, will be eliminated when all bytecodes are checked
	}
	meth.wideInEffect = false
	meth.Prev1Inst = prevInst{pc: -1}
	meth.Prev2Inst = prevInst{pc: -1}

	// Scan all jumps once up front so integrity checks and bytecode fusion
	// passes (such as checkIadd -> XIADD, checkIsub -> XISUB) always have the
	// complete jump table and jump-target set—including backward jumps.
	// If CollectJumps fails on malformed bytecode, mark all PCs in jumpTargets
	// true (disabling fusion safely without leaving jumpTargets nil) and let
	// the main CheckTable loop emit the standard VerifyError diagnostic.
	meth.jumpTargets = make([]bool, len(code))
	if jumps, err := CollectJumps(code); err == nil {
		meth.Jumps = jumps
		for _, j := range jumps {
			meth.jumpTargets[j.TargetPC] = true
		}
	} else {
		for i := range meth.jumpTargets {
			meth.jumpTargets[i] = true
		}
	}

	if globals.TraceCodeCheck {
		_, _ = fmt.Fprintf(os.Stderr, "\nCode check for method: %s\n", methName)
	}

	for meth.PC < len(code) {
		opcode := code[meth.PC]
		bcName := "UNKNOWN"
		if int(opcode) < len(opcodes.BytecodeNames) {
			bcName = opcodes.BytecodeNames[opcode]
		}
		if globals.TraceCodeCheck {
			_, _ = fmt.Fprintf(os.Stderr, "PC: %03d %-14s (%02X)\n", meth.PC, bcName, opcode)
		}

		ret := CheckTable[opcode](&meth)
		if ret == ERROR_OCCURRED {
			errMsg := fmt.Sprintf("Check of %s instruction: Invalid bytecode or argument at location %d",
				bcName, meth.PC)
			return errors.New(errMsg)
		}

		if ret+meth.PC > len(code) {
			errMsg := fmt.Sprintf("Invalid bytecode or argument at location %d", meth.PC)
			return errors.New(errMsg)
		}

		if !meth.prevUpdated {
			meth.Prev2Inst = meth.Prev1Inst
			meth.Prev1Inst = prevInst{opcode: code[meth.PC], pc: meth.PC}
		} else {
			meth.prevUpdated = false
		}
		meth.PC += ret
	}
	return nil
}

// === check functions in alpha order by name of bytecode ===

// *ADD (pop 2 values, add/sub/multiply/divide/modulo them, push result)
func decrementStackEntries(meth *methData) int {
	if meth.TOS < 1 {
		errMsg := fmt.Sprintf("%s:\n %s at %d: stack underflow",
			excNames.JVMexceptionNames[excNames.VerifyError], opcodes.BytecodeNames[meth.Code[meth.PC]], meth.PC)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	meth.TOS -= 1
	return 1
}

// ACONST_NULL 0x01 Push null onto op stack
func incrementStackEntries(meth *methData) int {
	meth.TOS += 1
	meth.StackOps[meth.TOS] = frames.OpRef
	return 1
}

// ALOAD_0 0x2A Push the reference in locals[0] onto the op stack
func checkAload0(meth *methData) int {
	if meth.MaxLocals < 1 {
		errMsg := fmt.Sprintf("%s:\n %s at %d: index 2 into locals is invalid",
			excNames.JVMexceptionNames[excNames.VerifyError], opcodes.BytecodeNames[meth.Code[meth.PC]], meth.PC)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	meth.StackOps[meth.TOS] = frames.OpRef
	meth.TOS += 1

	return 1
}

// ALOAD_1 0x2B Push the reference in locals[1] onto the op stack
func checkAload1(meth *methData) int {
	if meth.MaxLocals < 2 {
		errMsg := fmt.Sprintf("%s:\n %s at %d: index 2 into locals is invalid",
			excNames.JVMexceptionNames[excNames.VerifyError], opcodes.BytecodeNames[meth.Code[meth.PC]], meth.PC)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	meth.StackOps[meth.TOS] = frames.OpRef
	meth.TOS += 1

	return 1
}

// ALOAD_2 0x2C Push the reference in locals[2] onto the op stack
func checkAload2(meth *methData) int {
	if meth.MaxLocals < 2 {
		errMsg := fmt.Sprintf("%s:\n %s at %d: index 2 into locals is invalid",
			excNames.JVMexceptionNames[excNames.VerifyError], opcodes.BytecodeNames[meth.Code[meth.PC]], meth.PC)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	meth.StackOps[meth.TOS] = frames.OpRef
	meth.TOS += 1

	return 1
}

// ALOAD_3 0x2D Push the reference in locals[3] onto the op stack
func checkAload3(meth *methData) int {
	if meth.MaxLocals < 1 {
		errMsg := fmt.Sprintf("%s:\n %s at %d: index 2 into locals is invalid",
			excNames.JVMexceptionNames[excNames.VerifyError], opcodes.BytecodeNames[meth.Code[meth.PC]], meth.PC)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	meth.StackOps[meth.TOS] = frames.OpRef
	meth.TOS += 1

	return 1
}

// ANEWARRAY 0xBD Create a new array of reference type elements
func checkAnewarray(meth *methData) int {
	// check that the index points to an array of reference in the CP
	CPslot := (int(meth.Code[meth.PC+1]) * 256) + int(meth.Code[meth.PC+2]) // next 2 bytes point to CP entry
	if CPslot < 1 || CPslot >= len(meth.CP.CpIndex) {
		errMsg := fmt.Sprintf("%s:\n ANEWARRAY at %d: CPslot (%d) is invalid",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPslot)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	CPentry := meth.CP.CpIndex[CPslot]
	if CPentry.Type != ClassRef && CPentry.Type != Interface {
		errMsg := fmt.Sprintf("%s:\n ANEWARRAY at %d: CP entry (%d) is not a field or interface reference",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPentry.Type)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	meth.TOS -= 1 // for the dimension of the array

	return 3
}

// BIPUSH 0x10 Push following byte onto op stack
func checkBipush(meth *methData) int {
	if len(meth.Code) > meth.PC+1 {
		meth.TOS += 1
		return 2
	}
	errMsg := fmt.Sprintf("%s:\n BIPUSH at %d: len(meth.Code) (%d) is exceeds meth.PC+1 (%d)",
		excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, len(meth.Code), meth.PC+1)
	trace.Error(errMsg)
	return ERROR_OCCURRED
}

// DUP  Push a duplicate of the top stack value onto the stack.
func checkDup1(meth *methData) int {
	meth.StackOps[meth.TOS+1] = meth.StackOps[meth.TOS]
	meth.TOS += 1
	return 1
}

// DUP2 is like DUP, but duplicates the top 2 stack values-- frequenly generated for longs and doubles,
// which take up 2 stack entries on HotSpot and other OpenJDK JVMs. On Jacobin, doubles and longs
// take up 1 stack entry, so we need to check whether the operation is on a double or long. If
// it is, then we convert DUP2 to DUP, which duplicates only the top stack entry.
func checkDup2(meth *methData) int {
	if meth.Prev1Inst.pc >= 0 && bytecodePushes32BitValue(meth.Prev1Inst.opcode) { // check if the previous bytecode is a 32-bit load bytecode
		goto dup2 // if so, we can safely use DUP2
	}

	// TODO: should we be testing the previous bytecode instead? That's what we do in Dup2x1
	if meth.PC+1 < len(meth.Code) && bytecodeIsForLongOrDouble(meth.Code[meth.PC+1]) { // check if the next bytecode is for a long or double
		meth.Code[meth.PC] = 0x59 // change DUP2 to DUP
		meth.TOS += 1
		return 1
	}
dup2:
	meth.TOS += 2
	return 1
}

// checkDup2x1 converts DUP2_X1 to DUP_X1 when it detects that the bytecode is handling a 64-bit value.
func checkDup2x1(meth *methData) int {
	if meth.Prev1Inst.pc >= 0 && bytecodePushes32BitValue(meth.Prev1Inst.opcode) { // check if the previous bytecode is a 32-bit load bytecode
		goto dup2x1 // if so, we can safely use DUP2
	}

	if meth.Prev1Inst.pc >= 0 && bytecodeIsForLongOrDouble(meth.Prev1Inst.opcode) { // check if the preceding bytecode is for a long or double
		meth.Code[meth.PC] = 0x5A // change DUP2_X1 to DUP_X1
		meth.TOS += 1
		return 1
	}

	if meth.PC+1 < len(meth.Code) && bytecodeIsForLongOrDouble(meth.Code[meth.PC+1]) { // check if the next bytecode is for a long or double
		meth.Code[meth.PC] = 0x5A // change DUP2_X1 to DUP_X1
		meth.TOS += 1
		return 1
	}
dup2x1:
	meth.TOS += 2
	return 1
}

// DUP2_X2: *NOTE* checkDup2x2 converts DUP2_X2 to DUP_X2 when it detects that the bytecode is handling a 64-bit value.
func checkDup2x2(meth *methData) int {
	if meth.Prev1Inst.pc >= 0 && bytecodePushes32BitValue(meth.Prev1Inst.opcode) { // check if the previous bytecode is a 32-bit load bytecode
		goto dup2x2 // if so, we can safely use DUP2
	}

	if meth.Prev1Inst.pc >= 0 && bytecodeIsForLongOrDouble(meth.Prev1Inst.opcode) { // check if the preceding bytecode is for a long or double
		meth.Code[meth.PC] = 0x5B // change DUP2_X2 to DUP_X2
		meth.TOS += 1
		return 1
	}

	if meth.PC+1 < len(meth.Code) && bytecodeIsForLongOrDouble(meth.Code[meth.PC+1]) { // check if the following bytecode is for a long or double
		meth.Code[meth.PC] = 0x5B // change DUP2_X2 to DUP_X2
		meth.TOS += 1
		return 1
	}
dup2x2:
	meth.TOS += 2
	return 1
}

// FCONST and DCONST Push a float onto the op stack
func pushFloat(meth *methData) int {
	meth.TOS += 1
	meth.StackOps[meth.TOS] = frames.OpFloat
	return 1
}

// FLOAD* and DLOAD* Push a float or double from local onto op stack
func pushFloatRet2(meth *methData) int {
	meth.TOS += 1
	meth.StackOps[meth.TOS] = frames.OpFloat
	return 2
}

// FSTORE* and DSTORE*
func storeFloat(meth *methData) int {
	meth.TOS -= 1
	return 1
}

func storeFloatRet2(meth *methData) int {
	meth.TOS -= 1
	return 2
}

// GETFIELD 0xB4 Get non-static field from object and push it onto the stack
func checkGetfield(meth *methData) int {
	// check that the index points to a field reference in the CP
	CPslot := (int(meth.Code[meth.PC+1]) * 256) + int(meth.Code[meth.PC+2]) // next 2 bytes point to CP entry
	if CPslot < 1 || CPslot >= len(meth.CP.CpIndex) {
		errMsg := fmt.Sprintf("%s:\n GETFIELD at %d: invalid CPslot (%d)",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPslot)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	CPentry := meth.CP.CpIndex[CPslot]
	if CPentry.Type != FieldRef {
		errMsg := fmt.Sprintf("%s:\n GETFIELD at %d: CP entry (%d) is not a field reference",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPentry.Type)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	return 3
}

// GETSTATIC 0xB2 Get static field from object and push it onto the stack
func checkGetstatic(meth *methData) int {
	// check that the index points to a field reference in the CP
	CPslot := (int(meth.Code[meth.PC+1]) * 256) + int(meth.Code[meth.PC+2]) // next 2 bytes point to CP entry
	if CPslot < 1 || CPslot >= len(meth.CP.CpIndex) {
		errMsg := fmt.Sprintf("%s:\n GETSTATIC at %d: invalid CPslot (%d)",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPslot)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	CPentry := meth.CP.CpIndex[CPslot]
	if CPentry.Type != FieldRef {
		errMsg := fmt.Sprintf(
			"%s:\n GETSTATIC at %d: CP entry (%d) is not a field reference",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPentry.Type)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}
	return 3
}

// GOTO 0xA7
func checkGoto(meth *methData) int {
	jumpTo := int(int16(meth.Code[meth.PC+1])*256 + int16(meth.Code[meth.PC+2]))
	if meth.PC+jumpTo < 0 || meth.PC+jumpTo >= len(meth.Code) {
		errMsg := fmt.Sprintf("%s:\n %s at %d: illegal jump to %d",
			excNames.JVMexceptionNames[excNames.VerifyError], opcodes.BytecodeNames[meth.Code[meth.PC]], meth.PC, meth.PC+jumpTo)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}
	return 3
}

// GOTO_W 0xC8
func checkGotow(meth *methData) int {
	jumpTo := int(types.FourBytesToInt64(meth.Code[meth.PC+1], meth.Code[meth.PC+2], meth.Code[meth.PC+3], meth.Code[meth.PC+4]))
	if meth.PC+jumpTo < 0 || meth.PC+jumpTo >= len(meth.Code) {
		errMsg := fmt.Sprintf("%s:\n GOTO_W at %d: illegal jump to %d",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, meth.PC+jumpTo)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}
	return 5
}

// extractIloadIndex returns the local variable index and true if inst is a
// fusible integer local load (ILOAD_0..ILOAD_3 or non-wide ILOAD with an
// in-bounds local index). WIDE ILOAD is excluded because checkIload clears
// Prev1Inst/Prev2Inst when wideInEffect is set.
func extractIloadIndex(meth *methData, inst prevInst) (byte, bool) {
	if inst.pc < 0 {
		return 0, false
	}
	if inst.opcode >= opcodes.ILOAD_0 && inst.opcode <= opcodes.ILOAD_3 {
		return inst.opcode - opcodes.ILOAD_0, true
	}
	if inst.opcode == opcodes.ILOAD {
		if inst.pc+1 >= len(meth.Code) {
			return 0, false
		}
		idx := meth.Code[inst.pc+1]
		if int(idx) >= meth.MaxLocals {
			return 0, false
		}
		return idx, true
	}
	return 0, false
}

// extractInt8Const returns the signed 8-bit constant and true if inst is a
// fusible small int constant push (ICONST_M1..ICONST_5 or BIPUSH).
func extractInt8Const(meth *methData, inst prevInst) (int8, bool) {
	if inst.pc < 0 {
		return 0, false
	}
	if inst.opcode >= opcodes.ICONST_M1 && inst.opcode <= opcodes.ICONST_5 {
		return int8(int(inst.opcode) - int(opcodes.ICONST_0)), true
	}
	if inst.opcode == opcodes.BIPUSH {
		if inst.pc+1 >= len(meth.Code) {
			return 0, false
		}
		return int8(meth.Code[inst.pc+1]), true
	}
	return 0, false
}

// tryFuseIntBinOp rewrites two preceding ILOAD_0..3 / ILOAD instructions and
// the binary int op at meth.PC (IADD, ISUB, or IMUL) into a 3-byte fused
// instruction [fusedOp, idx1, idx2] starting at Prev2Inst.pc. When either or
// both loads are 2-byte ILOAD instructions, the original span is 4 or 5 bytes
// and the trailing 1 or 2 bytes are padded with NOP (0x00) to preserve all
// subsequent PCs, jump offsets, switch padding, and exception table ranges.
func tryFuseIntBinOp(meth *methData, fusedOp byte) bool {
	prev1 := meth.Prev1Inst
	prev2 := meth.Prev2Inst
	if prev1.pc < 0 || prev2.pc < 0 {
		return false
	}

	base := prev2.pc
	span := (meth.PC + 1) - base
	if span < 3 || span > 5 {
		return false
	}

	for pc := base; pc <= meth.PC; pc++ {
		if meth.jumpTargets[pc] {
			return false
		}
	}

	// Read both local indices before mutating any bytes in meth.Code.
	idx1, ok1 := extractIloadIndex(meth, prev2)
	if !ok1 {
		return false
	}
	idx2, ok2 := extractIloadIndex(meth, prev1)
	if !ok2 {
		return false
	}

	// Write relative to base (prev2.pc) rather than prev1.pc / meth.PC,
	// because prev1.pc is base+2 when prev2 is a 2-byte ILOAD.
	meth.Code[base] = fusedOp
	meth.Code[base+1] = idx1
	meth.Code[base+2] = idx2
	for i := 3; i < span; i++ {
		meth.Code[base+i] = opcodes.NOP
	}
	meth.recordFusedInst(fusedOp, base)
	return true
}

// tryFuseIntConstOp rewrites a preceding (ILOAD* + int8-const) pair—or
// (int8-const + ILOAD*) when commutative is true—plus the binary int op at
// meth.PC into a 3-byte fused instruction [fusedOp, localIdx, byte(constVal)]
// starting at Prev2Inst.pc, padding any leftover 1–2 bytes with NOP.
// When negateConst is true (used to fold ISUB into XIADDC), constVal is
// negated; c == -128 is skipped because +128 does not fit in int8.
func tryFuseIntConstOp(meth *methData, fusedOp byte, commutative bool, negateConst bool) bool {
	prev1 := meth.Prev1Inst
	prev2 := meth.Prev2Inst
	if prev1.pc < 0 || prev2.pc < 0 {
		return false
	}

	base := prev2.pc
	span := (meth.PC + 1) - base
	if span < 3 || span > 5 {
		return false
	}

	for pc := base; pc <= meth.PC; pc++ {
		if meth.jumpTargets[pc] {
			return false
		}
	}

	// Read local index and signed 8-bit constant before mutating meth.Code.
	var localIdx byte
	var c int8

	if idx, ok := extractIloadIndex(meth, prev2); ok {
		if val, okC := extractInt8Const(meth, prev1); okC {
			localIdx = idx
			c = val
		} else {
			return false
		}
	} else if commutative {
		if val, okC := extractInt8Const(meth, prev2); okC {
			if idx, okL := extractIloadIndex(meth, prev1); okL {
				localIdx = idx
				c = val
			} else {
				return false
			}
		} else {
			return false
		}
	} else {
		return false
	}

	if negateConst {
		if c == math.MinInt8 { // -(-128) = +128 overflows signed int8
			return false
		}
		c = -c
	}

	meth.Code[base] = fusedOp
	meth.Code[base+1] = localIdx
	meth.Code[base+2] = byte(c)
	for i := 3; i < span; i++ {
		meth.Code[base+i] = opcodes.NOP
	}
	meth.recordFusedInst(fusedOp, base)
	return true
}

// IADD 0x60 add the two popped TOS values and push their sum. Note: we do
// Jacobin-specific bytecode optimizations with instruction rewriting.
func checkIadd(meth *methData) int {
	if !globals.TraceInst { // if we're tracing, then no optimization
		fused := false
		if globals.Xiadd {
			fused = tryFuseIntBinOp(meth, opcodes.XIADD)
		}
		if !fused && globals.Xiaddc {
			tryFuseIntConstOp(meth, opcodes.XIADDC, true, false)
		}
	}

	meth.TOS -= 1 // we popped 2 values and pushed 1 sum, hence net of -1
	return 1
}

// ICONST* and LCONST Push an int or long onto op stack
func pushInt(meth *methData) int {
	meth.TOS += 1
	meth.StackOps[meth.TOS] = frames.OpInt
	return 1
}

// IF_ACMPEQ 0xA5 (and the many other IF* bytecodes)
func checkIf(meth *methData) int { // most IF* bytecodes come here. Jump if condition is met
	jumpSize := int(int16(meth.Code[meth.PC+1])*256 + int16(meth.Code[meth.PC+2]))
	if meth.PC+jumpSize < 0 || meth.PC+jumpSize >= len(meth.Code) {
		errMsg := fmt.Sprintf("%s:\n %s at %d: illegal jump to %d",
			excNames.JVMexceptionNames[excNames.VerifyError], opcodes.BytecodeNames[meth.Code[meth.PC]], meth.PC, meth.PC+jumpSize)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}
	meth.TOS -= 2
	return 3
}

// IF_ZERO
func checkIfzero(meth *methData) int { // Jump if condition w.r.t 0 is met
	jumpSize := int(int16(meth.Code[meth.PC+1])*256 + int16(meth.Code[meth.PC+2]))
	if meth.PC+jumpSize < 0 || meth.PC+jumpSize >= len(meth.Code) {
		errMsg := fmt.Sprintf("%s:\n %s at %d: illegal jump to %d",
			excNames.JVMexceptionNames[excNames.VerifyError], opcodes.BytecodeNames[meth.Code[meth.PC]], meth.PC, meth.PC+jumpSize)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}
	meth.TOS -= 1
	return 3
}

// ILOAD and LLOAD Load an int/long on to the op stack from locals other than 0-3
func checkIload(meth *methData) int {
	meth.TOS += 1
	meth.StackOps[meth.TOS] = frames.OpInt

	if meth.wideInEffect {
		meth.wideInEffect = false
		meth.clearPrevInsts()
		return 3
	}
	return 2
}

// ILOAD_0 0x1A Load int at locals[0] on to the op stack
func checkIload0(meth *methData) int {
	if meth.MaxLocals < 1 {
		errMsg := fmt.Sprintf("%s:\n %s at %d: index 0 into locals is invalid",
			excNames.JVMexceptionNames[excNames.VerifyError], opcodes.BytecodeNames[meth.Code[meth.PC]], meth.PC)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	meth.TOS += 1
	meth.StackOps[meth.TOS] = frames.OpInt

	return 1
}

// ILOAD_1  0x1B Load int at locals[1] on to the op stack
func checkIload1(meth *methData) int {
	if meth.MaxLocals < 2 {
		errMsg := fmt.Sprintf("%s:\n %s at %d: index 1 into locals is invalid",
			excNames.JVMexceptionNames[excNames.VerifyError], opcodes.BytecodeNames[meth.Code[meth.PC]], meth.PC)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	meth.TOS += 1
	meth.StackOps[meth.TOS] = frames.OpInt

	return 1
}

// ILOAD_2 0x1C Load int at locals[2] on to the op stack
func checkIload2(meth *methData) int {
	if meth.MaxLocals < 3 {
		errMsg := fmt.Sprintf("%s:\n %s at %d: index 2 into locals is invalid",
			excNames.JVMexceptionNames[excNames.VerifyError], opcodes.BytecodeNames[meth.Code[meth.PC]], meth.PC)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	meth.TOS += 1
	meth.StackOps[meth.TOS] = frames.OpInt

	return 1
}

// ILOAD_3 0x1D Load int at locals[3] on to the op stack
func checkIload3(meth *methData) int {
	if meth.MaxLocals < 4 {
		errMsg := fmt.Sprintf("%s:\n %s at %d: index 3 into locals is invalid",
			excNames.JVMexceptionNames[excNames.VerifyError], opcodes.BytecodeNames[meth.Code[meth.PC]], meth.PC)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	meth.TOS += 1
	meth.StackOps[meth.TOS] = frames.OpInt

	return 1
}

// IMUL 0x68 multiply two popped int values and push their product. Note: we do
// Jacobin-specific bytecode optimizations with instruction rewriting.
func checkImul(meth *methData) int {
	if meth.TOS < 1 {
		errMsg := fmt.Sprintf("%s:\n %s at %d: stack underflow",
			excNames.JVMexceptionNames[excNames.VerifyError], opcodes.BytecodeNames[meth.Code[meth.PC]], meth.PC)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	if !globals.TraceInst {
		fused := false
		if globals.Ximult {
			fused = tryFuseIntBinOp(meth, opcodes.XIMULT)
		}
		if !fused && globals.Ximultc {
			tryFuseIntConstOp(meth, opcodes.XIMULTC, true, false)
		}
	}

	meth.TOS -= 1 // we popped 2 values and pushed 1 product, hence net of -1
	return 1
}

// INVOKEDYNAMIC 0xBA
func checkInvokedynamic(meth *methData) int {
	CPslot := (int(meth.Code[meth.PC+1]) * 256) + int(meth.Code[meth.PC+2]) // next 2 bytes point to CP entry

	// is CP slot pointing to a valid CP entry?
	if CPslot < 1 || CPslot >= len(meth.CP.CpIndex) {
		errMsg := fmt.Sprintf("%s:\n INVOKEDYNAMIC at %d: invalid CP slot %d",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPslot)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	// is the CP entry of type InvokeDynamic?
	CPentry := meth.CP.CpIndex[CPslot]
	if CPentry.Type != InvokeDynamic {
		errMsg := fmt.Sprintf("%s:\n INVOKEDYNAMIC at %d: Invalid CP entry type %d, should be 18",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPentry.Type)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	// is the CP entry slot pointing to a valid InvokeDynamic entry?
	if CPentry.Slot >= uint16(len(meth.CP.InvokeDynamics)) {
		errMsg := fmt.Sprintf("%s:\n INVOKEDYNAMIC at %d: invalid InvokeDynamic slot %d",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPentry.Slot)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	// is the bootstrap method index pointed to by the InvokeDynamic entry valid?
	CPdyn := meth.CP.InvokeDynamics[CPentry.Slot]
	bootstrapIndex := CPdyn.BootstrapIndex
	if bootstrapIndex >= uint16(len(meth.CP.Bootstraps)) {
		errMsg := fmt.Sprintf("%s:\n INVOKEDYNAMIC at %d: invalid BootstrapIndex %d",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, bootstrapIndex)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	// is the bootstrap name and type index pointed to by the InvokeDynamic entry valid?
	bootstrapNatIndex := CPdyn.NameAndType
	if int(bootstrapNatIndex) >= len(meth.CP.CpIndex) {
		errMsg := fmt.Sprintf("%s:\n INVOKEDYNAMIC at %d: invalid NameAndType index %d",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, bootstrapNatIndex)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	bootstrapNat := meth.CP.CpIndex[bootstrapNatIndex]
	if bootstrapNat.Type != NameAndType {
		errMsg := fmt.Sprintf("%s:\n INVOKEDYNAMIC at %d: invalid NameAndType index %d",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, bootstrapNatIndex)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	// finally, we have the NAT entry that points to two UTF-8 string entries, DescIndex
	// and NameIndex, which are entries in CpIndex that point to UTF8 entries.
	// make sure that the indices into CP.Utf8Refs are valid
	NAT := meth.CP.NameAndTypes[bootstrapNat.Slot]
	name := meth.CP.CpIndex[NAT.NameIndex]
	desc := meth.CP.CpIndex[NAT.DescIndex]
	if name.Type != UTF8 || desc.Type != UTF8 {
		errMsg := fmt.Sprintf("%s:\n INVOKEDYNAMIC at %d: invalid NameAndType name or descriptor field at %d",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, bootstrapNatIndex)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}
	return 5
}

// INVOKEINTERFACE 0xB9
func checkInvokeinterface(meth *methData) int {
	CPslot := (int(meth.Code[meth.PC+1]) * 256) + int(meth.Code[meth.PC+2]) // next 2 bytes point to CP entry

	if CPslot < 1 || CPslot >= len(meth.CP.CpIndex) {
		errMsg := fmt.Sprintf("%s:\n INVOKEINTERFACE at %d: CPslot (%d) is invalid",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPslot)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	countByte := meth.Code[meth.PC+3]
	if countByte == 0 {
		errMsg := fmt.Sprintf("%s:\n INVOKEINTERFACE at %d: countByte (%d) is invalid",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, countByte)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	zeroByte := meth.Code[meth.PC+4]
	if zeroByte != 0 {
		errMsg := fmt.Sprintf("%s:\n INVOKEINTERFACE at %d: zeroByte (%d) is invalid",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, zeroByte)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	CPentry := meth.CP.CpIndex[CPslot]
	if CPentry.Type != Interface {
		// because this is not a ClassFormatError, we output a trace error message here
		errMsg := fmt.Sprintf("%s:\n INVOKEINTERFACE at %d: CP entry (%d) is not an interface reference",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPentry.Type)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	if int(CPentry.Slot) >= len(meth.CP.InterfaceRefs) {
		errMsg := fmt.Sprintf("%s:\n INVOKEINTERFACE at %d: CPentry.Slot (%d) exceeds size of CP.InterfaceRefs slice",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPentry.Slot)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	method := meth.CP.InterfaceRefs[CPentry.Slot]
	interfaceRef := int(method.ClassIndex)

	if interfaceRef < 1 || interfaceRef >= len(meth.CP.CpIndex) {
		errMsg := fmt.Sprintf("%s:\n INVOKEINTERFACE at %d: interfaceRef (%d) exceeds size of meth.CP.CpIndex slice",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, interfaceRef)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	interfaceClassEntry := meth.CP.CpIndex[interfaceRef]
	if interfaceClassEntry.Type != ClassRef {
		errMsg := fmt.Sprintf("%s:\n INVOKEINTERFACE at %d: interfaceClassEntry.Type (%d) is not a ClassRef CP entry",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, interfaceClassEntry.Type)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	interfaceClassSlot := int(interfaceClassEntry.Slot)
	if interfaceClassSlot >= len(meth.CP.ClassRefs) {
		errMsg := fmt.Sprintf("%s:\n INVOKEINTERFACE at %d: interfaceClassSlot (%d) exceeds size of CP.ClassRefs slice",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, interfaceClassSlot)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	nAndTindex := int(method.NameAndType)
	if nAndTindex < 1 || nAndTindex >= len(meth.CP.CpIndex) {
		errMsg := fmt.Sprintf("%s:\n INVOKEINTERFACE at %d: NameAndType index (%d) exceeds size of meth.CP.CpIndex slice",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, nAndTindex)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	nAndTentry := meth.CP.CpIndex[nAndTindex]
	if nAndTentry.Type != NameAndType {
		errMsg := fmt.Sprintf("%s:\n INVOKEINTERFACE at %d: NameAndType index (%d) is not a NameAndType CP entry",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, nAndTindex)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	nAndTslot := int(nAndTentry.Slot)
	if nAndTslot >= len(meth.CP.NameAndTypes) {
		errMsg := fmt.Sprintf("%s:\n INVOKEINTERFACE at %d: NameAndType slot (%d) exceeds size of CP.NameAndTypes slice",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, nAndTslot)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	return 5
}

// INVOKESPECIAL 0xB7
func checkInvokespecial(meth *methData) int {
	// check that the index points to a method or interface reference in the CP
	CPslot := (int(meth.Code[meth.PC+1]) * 256) + int(meth.Code[meth.PC+2]) // next 2 bytes point to CP entry
	if CPslot < 1 || CPslot >= len(meth.CP.CpIndex) {
		errMsg := fmt.Sprintf("%s:\n INVOKESPECIAL at %d: invalid CPslot (%d)",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPslot)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	CPentry := meth.CP.CpIndex[CPslot]
	if CPentry.Type != MethodRef && CPentry.Type != Interface && CPentry.Type != CachedMeth {
		// because this is not a ClassFormatError, we output a trace error message here
		errMsg := fmt.Sprintf("%s:\n INVOKESPECIAL at %d: CP entry (%d) is not a method or interface reference",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPentry.Type)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}
	return 3
}

// INVOKESTATIC 0xB8
func checkInvokestatic(meth *methData) int {
	// check that the index points to a method or interface reference in the CP
	CPslot := (int(meth.Code[meth.PC+1]) * 256) + int(meth.Code[meth.PC+2]) // next 2 bytes point to CP entry
	if CPslot < 1 || CPslot >= len(meth.CP.CpIndex) {
		errMsg := fmt.Sprintf("%s:\n INVOKESTATIC at %d: invalid CPslot (%d)",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPslot)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	CPentry := meth.CP.CpIndex[CPslot]
	if CPentry.Type != MethodRef && CPentry.Type != Interface && CPentry.Type != CachedMeth {
		// because this is not a ClassFormatError, we output a trace message here
		errMsg := fmt.Sprintf("%s:\n INVOKESTATIC at %d: CP entry (%d) is not a method or interface reference",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPentry.Type)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}
	return 3
}

// INVOKEVIRTUAL 0xB6
func checkInvokevirtual(meth *methData) int {
	// check that the index points to a method reference in the CP
	CPslot := (int(meth.Code[meth.PC+1]) * 256) + int(meth.Code[meth.PC+2]) // next 2 bytes point to CP entry
	if CPslot < 1 || CPslot >= len(meth.CP.CpIndex) {
		errMsg := fmt.Sprintf("%s:\n INVOKEVIRTUAL at %d: invalid CPslot (%d)",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPslot)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	CPentry := meth.CP.CpIndex[CPslot]
	if CPentry.Type != MethodRef && CPentry.Type != CachedMeth {
		// because this is not a ClassFormatError, we emit a trace message here
		errMsg := fmt.Sprintf("%s:\n INVOKEVIRTUAL at %d: CP entry (%d) is not a method reference",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPentry.Type)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	// TODO: figure out how many parameters (+ the this reference) are on
	// the op stack for this function and make sure that the stack is at least that big.
	return 3
}

// ISTORE
func storeInt(meth *methData) int {
	meth.TOS -= 1
	return 1
}

func storeIntRet2(meth *methData) int {
	meth.TOS -= 1
	return 2
}

// ISUB 0x64 subtract TOS from TOS-1 and push their difference. Note: we do
// Jacobin-specific bytecode optimizations with instruction rewriting.
func checkIsub(meth *methData) int {
	if meth.TOS < 1 {
		errMsg := fmt.Sprintf("%s:\n %s at %d: stack underflow",
			excNames.JVMexceptionNames[excNames.VerifyError], opcodes.BytecodeNames[meth.Code[meth.PC]], meth.PC)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	if !globals.TraceInst {
		fused := false
		if globals.Xisub {
			fused = tryFuseIntBinOp(meth, opcodes.XISUB)
		}
		if !fused && globals.Xiaddc {
			tryFuseIntConstOp(meth, opcodes.XIADDC, false, true)
		}
	}

	meth.TOS -= 1 // we popped 2 values and pushed 1 difference, hence net of -1
	return 1
}

// LLOAD_0
func checkLload0(meth *methData) int {
	if meth.MaxLocals < 2 { // LLOAD requires two locals entries
		errMsg := fmt.Sprintf("%s:\n %s at %d: index 0 into locals is invalid",
			excNames.JVMexceptionNames[excNames.VerifyError], opcodes.BytecodeNames[meth.Code[meth.PC]], meth.PC)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	meth.TOS += 1
	meth.StackOps[meth.TOS] = frames.OpInt
	return 1
}

// LLOAD_1
func checkLload1(meth *methData) int {
	if meth.MaxLocals < 3 { // locals[0] + two locals for long
		errMsg := fmt.Sprintf("%s:\n %s at %d: index 1 into locals is invalid",
			excNames.JVMexceptionNames[excNames.VerifyError], opcodes.BytecodeNames[meth.Code[meth.PC]], meth.PC)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	meth.TOS += 1
	meth.StackOps[meth.TOS] = frames.OpInt
	return 1
}

// LLOAD_2
func checkLload2(meth *methData) int {
	if meth.MaxLocals < 4 { // locals 0, 1 + two locals for long
		errMsg := fmt.Sprintf("%s:\n %s at %d: index 2 into locals is invalid",
			excNames.JVMexceptionNames[excNames.VerifyError], opcodes.BytecodeNames[meth.Code[meth.PC]], meth.PC)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	meth.TOS += 1
	meth.StackOps[meth.TOS] = frames.OpInt
	return 1
}

// LLOAD_3
func checkLload3(meth *methData) int {
	if meth.MaxLocals < 5 { // locals 0, 1, 2 + two locals for long
		errMsg := fmt.Sprintf("%s:\n %s at %d: index 3 into locals is invalid",
			excNames.JVMexceptionNames[excNames.VerifyError], opcodes.BytecodeNames[meth.Code[meth.PC]], meth.PC)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	meth.TOS += 1
	meth.StackOps[meth.TOS] = frames.OpInt
	return 1
}

// LOOKUPSWITCH 0xAB
func checkLookupswitch(meth *methData) int { // need to check this
	basePC := meth.PC

	paddingBytes := 4 - ((meth.PC + 1) % 4)
	if paddingBytes == 4 {
		paddingBytes = 0
	}
	basePC += paddingBytes
	basePC += 4 // jump-size for default

	npairs := binary.BigEndian.Uint32(
		[]byte{meth.Code[basePC+1], meth.Code[basePC+2], meth.Code[basePC+3], meth.Code[basePC+4]})

	basePC += 4
	basePC += int(npairs) * 8

	return (basePC - meth.PC) + 1
}

// NEW 0xBB
func checkNew(meth *methData) int {
	CPslot := (int(meth.Code[meth.PC+1]) * 256) + int(meth.Code[meth.PC+2]) // next 2 bytes point to CP entry
	if CPslot < 1 || CPslot >= len(meth.CP.CpIndex) {
		errMsg := fmt.Sprintf("%s:\n NEW at %d: invalid CPslot (%d)",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPslot)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	CPentry := meth.CP.CpIndex[CPslot]
	if CPentry.Type != ClassRef && CPentry.Type != Interface {
		errMsg := fmt.Sprintf("%s:\n NEW at %d: Invalid reference to object type (%d)",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPentry.Type)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	meth.TOS += 1
	meth.StackOps[meth.TOS] = frames.OpRef
	return 3
}

// NEWARRAY 0xBC Create a 1-dimensional array of a primitive type
func checkNewArray(meth *methData) int {
	atype := meth.Code[meth.PC+1]
	if atype < 4 || atype > 11 {
		errMsg := fmt.Sprintf("%s:\n NEWARRAY at %d: invalid array type code %d",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, atype)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}
	// pops the count and pushes the array reference: net 0
	return 2
}

// POP
func checkPop(meth *methData) int {
	meth.TOS -= 1
	return 1
}

// POP2
func checkPop2(meth *methData) int {
	meth.TOS -= 2
	return 1
}

// PUTFIELD 0xB5 Put non-static field
func checkPutfield(meth *methData) int {
	// check that the index points to a field reference in the CP
	CPslot := (int(meth.Code[meth.PC+1]) * 256) + int(meth.Code[meth.PC+2]) // next 2 bytes point to CP entry
	if CPslot < 1 || CPslot >= len(meth.CP.CpIndex) {
		errMsg := fmt.Sprintf("%s:\n PUTFIELD at %d: CPslot (%d) invalid",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPslot)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	CPentry := meth.CP.CpIndex[CPslot]
	if CPentry.Type != FieldRef {
		errMsg := fmt.Sprintf("%s:\n PUTFIELD at %d: CP entry (%d) is not a field reference",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPentry.Type)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}
	return 3
}

// PUTSTATIC 0xB3 Put static field
func checkPutstatic(meth *methData) int {
	// check that the index points to a field reference in the CP
	CPslot := (int(meth.Code[meth.PC+1]) * 256) + int(meth.Code[meth.PC+2]) // next 2 bytes point to CP entry
	if CPslot < 1 || CPslot >= len(meth.CP.CpIndex) {
		errMsg := fmt.Sprintf("%s:\n PUTSTATIC at %d: CPslot (%d) invalid",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPslot)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	CPentry := meth.CP.CpIndex[CPslot]
	if CPentry.Type != FieldRef {
		errMsg := fmt.Sprintf("%s:\n PUTSTATIC at %d: CP entry (%d) is not a field reference",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPentry.Type)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}
	return 3
}

// TABLESWITCH 0xAA
func checkTableSwitch(meth *methData) int {
	basePC := meth.PC

	paddingBytes := 4 - ((meth.PC + 1) % 4)
	if paddingBytes == 4 {
		paddingBytes = 0
	}
	basePC += paddingBytes
	basePC += 4 // jump-size for default
	low := types.FourBytesToInt64(meth.Code[basePC+1], meth.Code[basePC+2], meth.Code[basePC+3], meth.Code[basePC+4])
	high := types.FourBytesToInt64(meth.Code[basePC+5], meth.Code[basePC+6], meth.Code[basePC+7], meth.Code[basePC+8])
	basePC += 8 // 4 bytes for low, 4 bytes for high

	if !(low <= high) {
		errMsg := fmt.Sprintf("%s:\n TABLESWITCH at %d: low (%d) exceeds high (%d)",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, low, high)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	offsetsCount := high - low + 1
	basePC += int(offsetsCount) * 4
	return (basePC - meth.PC) + 1
}

// MULTIANEWARRAY 0xC5 (create a multidimensional array)
func checkMultianewarray(meth *methData) int {
	CPslot := (int(meth.Code[meth.PC+1]) * 256) + int(meth.Code[meth.PC+2]) // next 2 bytes point to CP entry
	if CPslot < 1 || CPslot >= len(meth.CP.CpIndex) {
		errMsg := fmt.Sprintf("%s:\n MULTIANEWARRAY at %d: CPslot (%d) is invalid",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPslot)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	CPentry := meth.CP.CpIndex[CPslot]
	if CPentry.Type != ClassRef {
		// because this is not a ClassFormatError, we emit a trace message here
		errMsg := fmt.Sprintf("%s:\n MULTIANEWARRAY at %d: CP entry (%d) is not a class reference",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, CPentry.Type)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	dimensions := meth.Code[meth.PC+3]
	if dimensions == 0 {
		errMsg := fmt.Sprintf("%s:\n MULTIANEWARRAY at %d: dimensions (%d) is invalid",
			excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, dimensions)
		trace.Error(errMsg)
		return ERROR_OCCURRED
	}

	// we pop off as many ints from the stack as there are dimensions
	meth.TOS -= int(dimensions)

	return 4
}

// SIPUSH 0x11 create int from next 2 bytes and push it
func checkSipush(meth *methData) int {
	if len(meth.Code) > meth.PC+2 {
		meth.TOS += 1
		meth.StackOps[meth.TOS] = frames.OpInt
		return 3
	}
	errMsg := fmt.Sprintf("%s:\n SIPUSH at %d: len(meth.Code) (%d) is invalid",
		excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, len(meth.Code))
	trace.Error(errMsg)
	return ERROR_OCCURRED
}

// WIDE
func checkWide(meth *methData) int {
	meth.wideInEffect = true
	return 1
}

// === utility functions ===

// a one-byte opcode that has nothing that can be checked
func return1(*methData) int {
	return 1
}

func return2(*methData) int {
	return 2
}

func return3(*methData) int {
	return 3
}

func return5(*methData) int {
	return 5
}

func pushIntRet2(meth *methData) int {
	meth.TOS += 1
	return 2
}

func pushIntRet3(meth *methData) int {
	meth.TOS += 1
	return 3
}

func bytecodeIsForLongOrDouble(bytecode byte) bool {
	switch bytecode {
	case 0x09, 0x0A, 0x0E, 0x0F, 0x14, 0x16, 0x18, 0x1E,
		0x1F, 0x20, 0x21, 0x26, 0x27, 0x28, 0x29, 0x2F,
		0x31, 0x37, 0x39, 0x3F, 0x40, 0x41, 0x42, 0x47,
		0x48, 0x49, 0x4A, 0x50, 0x52, 0x61, 0x63, 0x65,
		0x67, 0x69, 0x6B, 0x6D, 0x6F, 0x71, 0x73, 0x75,
		0x77, 0x79, 0x7B, 0x7D, 0x7F, 0x81, 0x83, 0x85,
		0x87, 0x88, 0x89, 0x8A, 0x8C, 0x8D, 0x8E, 0x8F,
		0x90, 0x94, 0x97, 0x98, 0xAD, 0xAF:
		// handle long/double bytecodes
		return true
	default:
		return false
	}
}

func bytecodePushes32BitValue(bytecode byte) bool {
	switch bytecode {
	case 0x02, 0x03, 0x04, 0x05, // ICONST_M1, ICONST_0, ICONST_1, ICONST_2
		0x06, 0x07, 0x08, 0x0B, // ICONST_3, ICONST_4, ICONST_5, FCONST_0
		0x0C, 0x0D, 0x10, 0x11, // FCONST_1, FCONST_2, BIPUSH, SIPUSH
		0x12, 0x13, 0x15, 0x17, // LDC, LDC_W, ILOAD, FLOAD
		0x1A, 0x1B, 0x1C, 0x1D, // ILOAD_0, ILOAD_1, ILOAD_2, ILOAD_3
		0x22, 0x23, 0x24, 0x25, // FLOAD_0, FLOAD_1, FLOAD_2, FLOAD_3
		0x2E, 0x30, 0x33, 0x34, // IALOAD, FALOAD, BALOAD, CALOAD
		0x35, 0x60, 0x62, 0x64, // SALOAD, IADD, FADD, ISUB
		0x66, 0x68, 0x6A, 0x6C, // FSUB, IMUL, FMUL, IDIV
		0x6E, 0x70, 0x72, 0x74, // FDIV, IREM, FREM, INEG
		0x76, 0x78, 0x7A, 0x7C, // FNEG, ISHL, ISHR, IUSHR
		0x7E, 0x80, 0x82, 0x86, // IAND, IOR, IXOR, I2F
		0x88, 0x89, 0x8B, 0x8E, // L2I, L2F, F2I, D2I
		0x90, 0x91, 0x92, 0x93, // D2F, I2B, I2C, I2S
		0x95, 0x96: // FCMPL, FCMPG
		return true
	default:
		return false
	}
}

// bytecode instructions 204-255 (0xCB-0xFF) are disallowed in class files
func invalidBytecode(meth *methData) int {
	errMsg := fmt.Sprintf("%s:\n Invalid bytecode instruction at %d: %X",
		excNames.JVMexceptionNames[excNames.VerifyError], meth.PC, meth.Code[meth.PC])
	trace.Error(errMsg)
	return ERROR_OCCURRED
}

// JumpEntry records a single jump in a method's bytecode: the PC where the jump
// instruction starts and the resolved PC of its target instruction. Multi-target
// instructions (TABLESWITCH, LOOKUPSWITCH) produce one entry per target sharing
// the same JumpPC.
type JumpEntry struct {
	JumpPC   int
	TargetPC int
}

// CollectJumps scans a method's bytecode slice, collects every jump instruction
// (conditional/unconditional branches, GOTO_W, JSR/JSR_W, TABLESWITCH, and
// LOOKUPSWITCH) as a list of JumpEntry{JumpPC, TargetPC}, and verifies that
// every jump target lands on a valid bytecode instruction boundary within code.
//
// If a jump target is out of bounds or points into the middle of an instruction,
// CollectJumps returns the collected jump list along with a descriptive error.
func CollectJumps(code []byte) ([]JumpEntry, error) {
	n := len(code)
	if n == 0 {
		return nil, nil
	}

	validPCs := make([]bool, n)
	var jumps []JumpEntry

	for pc := 0; pc < n; {
		validPCs[pc] = true
		op := code[pc]

		switch op {
		// 2-byte signed relative jump offsets (3-byte instructions)
		case opcodes.IFEQ, opcodes.IFNE, opcodes.IFLT, opcodes.IFGE, opcodes.IFGT, opcodes.IFLE,
			opcodes.IF_ICMPEQ, opcodes.IF_ICMPNE, opcodes.IF_ICMPLT, opcodes.IF_ICMPGE, opcodes.IF_ICMPGT, opcodes.IF_ICMPLE,
			opcodes.IF_ACMPEQ, opcodes.IF_ACMPNE,
			opcodes.GOTO, opcodes.JSR,
			opcodes.IFNULL, opcodes.IFNONNULL:
			if pc+3 > n {
				return nil, fmt.Errorf("CollectJumps: truncated 3-byte jump opcode 0x%02X at PC %d", op, pc)
			}
			offset := int(int16(binary.BigEndian.Uint16(code[pc+1 : pc+3])))
			jumps = append(jumps, JumpEntry{JumpPC: pc, TargetPC: pc + offset})
			pc += 3

		// 4-byte signed relative jump offsets (5-byte instructions)
		case opcodes.GOTO_W, opcodes.JSR_W:
			if pc+5 > n {
				return nil, fmt.Errorf("CollectJumps: truncated 5-byte jump opcode 0x%02X at PC %d", op, pc)
			}
			offset := int(int32(binary.BigEndian.Uint32(code[pc+1 : pc+5])))
			jumps = append(jumps, JumpEntry{JumpPC: pc, TargetPC: pc + offset})
			pc += 5

		// TABLESWITCH: 0-3 padding bytes, default (4B), low (4B), high (4B), (high-low+1) x 4B offsets
		case opcodes.TABLESWITCH:
			pad := (4 - ((pc + 1) % 4)) % 4
			pos := pc + 1 + pad
			if pos+12 > n {
				return nil, fmt.Errorf("CollectJumps: truncated TABLESWITCH header at PC %d", pc)
			}
			defaultOff := int(int32(binary.BigEndian.Uint32(code[pos : pos+4])))
			low := int64(int32(binary.BigEndian.Uint32(code[pos+4 : pos+8])))
			high := int64(int32(binary.BigEndian.Uint32(code[pos+8 : pos+12])))
			if low > high {
				return nil, fmt.Errorf("CollectJumps: TABLESWITCH at PC %d has low (%d) > high (%d)", pc, low, high)
			}
			count := high - low + 1
			tableStart := pos + 12
			if count > int64(n-tableStart)/4 {
				return nil, fmt.Errorf("CollectJumps: truncated TABLESWITCH table at PC %d", pc)
			}
			jumps = append(jumps, JumpEntry{JumpPC: pc, TargetPC: pc + defaultOff})
			for i := int64(0); i < count; i++ {
				offPos := tableStart + int(i)*4
				off := int(int32(binary.BigEndian.Uint32(code[offPos : offPos+4])))
				jumps = append(jumps, JumpEntry{JumpPC: pc, TargetPC: pc + off})
			}
			pc = tableStart + int(count)*4

		// LOOKUPSWITCH: 0-3 padding bytes, default (4B), npairs (4B), npairs x (match 4B, offset 4B)
		case opcodes.LOOKUPSWITCH:
			pad := (4 - ((pc + 1) % 4)) % 4
			pos := pc + 1 + pad
			if pos+8 > n {
				return nil, fmt.Errorf("CollectJumps: truncated LOOKUPSWITCH header at PC %d", pc)
			}
			defaultOff := int(int32(binary.BigEndian.Uint32(code[pos : pos+4])))
			npairs := int64(int32(binary.BigEndian.Uint32(code[pos+4 : pos+8])))
			if npairs < 0 {
				return nil, fmt.Errorf("CollectJumps: LOOKUPSWITCH at PC %d has negative npairs (%d)", pc, npairs)
			}
			tableStart := pos + 8
			if npairs > int64(n-tableStart)/8 {
				return nil, fmt.Errorf("CollectJumps: truncated LOOKUPSWITCH table at PC %d", pc)
			}
			jumps = append(jumps, JumpEntry{JumpPC: pc, TargetPC: pc + defaultOff})
			for i := int64(0); i < npairs; i++ {
				offPos := tableStart + int(i)*8 + 4
				off := int(int32(binary.BigEndian.Uint32(code[offPos : offPos+4])))
				jumps = append(jumps, JumpEntry{JumpPC: pc, TargetPC: pc + off})
			}
			pc = tableStart + int(npairs)*8

		// WIDE prefix modifies the following opcode's operand width (4 or 6 bytes total)
		case opcodes.WIDE:
			if pc+2 > n {
				return nil, fmt.Errorf("CollectJumps: truncated WIDE at PC %d", pc)
			}
			nextOp := code[pc+1]
			switch nextOp {
			case opcodes.IINC:
				if pc+6 > n {
					return nil, fmt.Errorf("CollectJumps: truncated WIDE IINC at PC %d", pc)
				}
				pc += 6
			case opcodes.ILOAD, opcodes.LLOAD, opcodes.FLOAD, opcodes.DLOAD, opcodes.ALOAD,
				opcodes.ISTORE, opcodes.LSTORE, opcodes.FSTORE, opcodes.DSTORE, opcodes.ASTORE,
				opcodes.RET:
				if pc+4 > n {
					return nil, fmt.Errorf("CollectJumps: truncated WIDE opcode 0x%02X at PC %d", nextOp, pc)
				}
				pc += 4
			default:
				return nil, fmt.Errorf("CollectJumps: invalid opcode 0x%02X after WIDE at PC %d", nextOp, pc)
			}

		// 2-byte non-jump instructions
		case opcodes.BIPUSH, opcodes.LDC,
			opcodes.ILOAD, opcodes.LLOAD, opcodes.FLOAD, opcodes.DLOAD, opcodes.ALOAD,
			opcodes.ISTORE, opcodes.LSTORE, opcodes.FSTORE, opcodes.DSTORE, opcodes.ASTORE,
			opcodes.RET, opcodes.NEWARRAY:
			if pc+2 > n {
				return nil, fmt.Errorf("CollectJumps: truncated 2-byte opcode 0x%02X at PC %d", op, pc)
			}
			pc += 2

		// 3-byte non-jump instructions (including Jacobin's 0xE0-0xE4 fused instructions)
		case opcodes.SIPUSH, opcodes.LDC_W, opcodes.LDC2_W, opcodes.IINC,
			opcodes.GETSTATIC, opcodes.PUTSTATIC, opcodes.GETFIELD, opcodes.PUTFIELD,
			opcodes.INVOKEVIRTUAL, opcodes.INVOKESPECIAL, opcodes.INVOKESTATIC,
			opcodes.NEW, opcodes.ANEWARRAY, opcodes.CHECKCAST, opcodes.INSTANCEOF,
			opcodes.XIADD, opcodes.XISUB, opcodes.XIMULT, opcodes.XIADDC, opcodes.XIMULTC:
			if pc+3 > n {
				return nil, fmt.Errorf("CollectJumps: truncated 3-byte opcode 0x%02X at PC %d", op, pc)
			}
			pc += 3

		// 4-byte non-jump instructions
		case opcodes.MULTIANEWARRAY:
			if pc+4 > n {
				return nil, fmt.Errorf("CollectJumps: truncated MULTIANEWARRAY at PC %d", pc)
			}
			pc += 4

		// 5-byte non-jump instructions
		case opcodes.INVOKEINTERFACE, opcodes.INVOKEDYNAMIC:
			if pc+5 > n {
				return nil, fmt.Errorf("CollectJumps: truncated 5-byte opcode 0x%02X at PC %d", op, pc)
			}
			pc += 5

		// 1-byte instructions (standard 0x00..0xCA)
		case opcodes.NOP, opcodes.ACONST_NULL,
			opcodes.ICONST_M1, opcodes.ICONST_0, opcodes.ICONST_1, opcodes.ICONST_2, opcodes.ICONST_3, opcodes.ICONST_4, opcodes.ICONST_5,
			opcodes.LCONST_0, opcodes.LCONST_1,
			opcodes.FCONST_0, opcodes.FCONST_1, opcodes.FCONST_2,
			opcodes.DCONST_0, opcodes.DCONST_1,
			opcodes.ILOAD_0, opcodes.ILOAD_1, opcodes.ILOAD_2, opcodes.ILOAD_3,
			opcodes.LLOAD_0, opcodes.LLOAD_1, opcodes.LLOAD_2, opcodes.LLOAD_3,
			opcodes.FLOAD_0, opcodes.FLOAD_1, opcodes.FLOAD_2, opcodes.FLOAD_3,
			opcodes.DLOAD_0, opcodes.DLOAD_1, opcodes.DLOAD_2, opcodes.DLOAD_3,
			opcodes.ALOAD_0, opcodes.ALOAD_1, opcodes.ALOAD_2, opcodes.ALOAD_3,
			opcodes.IALOAD, opcodes.LALOAD, opcodes.FALOAD, opcodes.DALOAD, opcodes.AALOAD, opcodes.BALOAD, opcodes.CALOAD, opcodes.SALOAD,
			opcodes.ISTORE_0, opcodes.ISTORE_1, opcodes.ISTORE_2, opcodes.ISTORE_3,
			opcodes.LSTORE_0, opcodes.LSTORE_1, opcodes.LSTORE_2, opcodes.LSTORE_3,
			opcodes.FSTORE_0, opcodes.FSTORE_1, opcodes.FSTORE_2, opcodes.FSTORE_3,
			opcodes.DSTORE_0, opcodes.DSTORE_1, opcodes.DSTORE_2, opcodes.DSTORE_3,
			opcodes.ASTORE_0, opcodes.ASTORE_1, opcodes.ASTORE_2, opcodes.ASTORE_3,
			opcodes.IASTORE, opcodes.LASTORE, opcodes.FASTORE, opcodes.DASTORE, opcodes.AASTORE, opcodes.BASTORE, opcodes.CASTORE, opcodes.SASTORE,
			opcodes.POP, opcodes.POP2, opcodes.DUP, opcodes.DUP_X1, opcodes.DUP_X2, opcodes.DUP2, opcodes.DUP2_X1, opcodes.DUP2_X2, opcodes.SWAP,
			opcodes.IADD, opcodes.LADD, opcodes.FADD, opcodes.DADD,
			opcodes.ISUB, opcodes.LSUB, opcodes.FSUB, opcodes.DSUB,
			opcodes.IMUL, opcodes.LMUL, opcodes.FMUL, opcodes.DMUL,
			opcodes.IDIV, opcodes.LDIV, opcodes.FDIV, opcodes.DDIV,
			opcodes.IREM, opcodes.LREM, opcodes.FREM, opcodes.DREM,
			opcodes.INEG, opcodes.LNEG, opcodes.FNEG, opcodes.DNEG,
			opcodes.ISHL, opcodes.LSHL, opcodes.ISHR, opcodes.LSHR, opcodes.IUSHR, opcodes.LUSHR,
			opcodes.IAND, opcodes.LAND, opcodes.IOR, opcodes.LOR, opcodes.IXOR, opcodes.LXOR,
			opcodes.I2L, opcodes.I2F, opcodes.I2D,
			opcodes.L2I, opcodes.L2F, opcodes.L2D,
			opcodes.F2I, opcodes.F2L, opcodes.F2D,
			opcodes.D2I, opcodes.D2L, opcodes.D2F,
			opcodes.I2B, opcodes.I2C, opcodes.I2S,
			opcodes.LCMP, opcodes.FCMPL, opcodes.FCMPG, opcodes.DCMPL, opcodes.DCMPG,
			opcodes.IRETURN, opcodes.LRETURN, opcodes.FRETURN, opcodes.DRETURN, opcodes.ARETURN, opcodes.RETURN,
			opcodes.ARRAYLENGTH, opcodes.ATHROW,
			opcodes.MONITORENTER, opcodes.MONITOREXIT,
			opcodes.BREAKPOINT:
			pc++

		default:
			return nil, fmt.Errorf("CollectJumps: invalid bytecode 0x%02X at PC %d", op, pc)
		}
	}

	// Verify every jump target lands on an actual bytecode instruction boundary.
	for _, j := range jumps {
		if j.TargetPC < 0 || j.TargetPC >= n || !validPCs[j.TargetPC] {
			return jumps, fmt.Errorf("CollectJumps: jump at PC %d targets invalid PC %d", j.JumpPC, j.TargetPC)
		}
	}

	return jumps, nil
}
