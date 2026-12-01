/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by  the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package jvm

import (
	"jacobin/src/frames"
	"jacobin/src/opcodes"
	"testing"
)

// These tests check how many operand-stack entries a long or double occupies.
// Expected: exactly one. So after the first long/double lands on an empty stack, TOS must be 0.

// LCONST_1: push long constant 1 onto an empty stack
func TestLconst1StackDepth(t *testing.T) {
	f := adNewFrame(opcodes.LCONST_1)
	fs := frames.CreateFrameStack()
	fs.PushFront(f)
	interpret(fs)

	if f.TOS != 0 {
		t.Errorf("TestLconst1StackDepth: expected TOS == 0 (one entry), got: %d", f.TOS)
	}
	if f.TOS < 0 {
		return
	}

	value := pop(f).Int
	if value != 1 {
		t.Errorf("TestLconst1StackDepth: expected value 1, got: %d", value)
	}
}

// LLOAD_0: load a long from local variable 0 onto an empty stack
func TestLload0StackDepth(t *testing.T) {
	f := adNewFrame(opcodes.LLOAD_0)
	if len(f.Locals) < 2 { // a long occupies local indexes 0 and 1 in the bytecode's numbering
		f.Locals = make([]frames.Operand, 2)
	}
	f.Locals[0] = frames.SetOpLong(0x123456789A) // wider than 32 bits on purpose
	fs := frames.CreateFrameStack()
	fs.PushFront(f)
	interpret(fs)

	if f.TOS != 0 {
		t.Errorf("TestLload0StackDepth: expected TOS == 0 (one entry), got: %d", f.TOS)
	}
	if f.TOS < 0 {
		return
	}

	value := pop(f).Int
	if value != 0x123456789A {
		t.Errorf("TestLload0StackDepth: expected value 0x123456789A, got: %X", value)
	}
}

// DCONST_1: push double constant 1.0 onto an empty stack
func TestDconst1StackDepth(t *testing.T) {
	f := adNewFrame(opcodes.DCONST_1)
	fs := frames.CreateFrameStack()
	fs.PushFront(f)
	interpret(fs)

	if f.TOS != 0 {
		t.Errorf("TestDconst1StackDepth: expected TOS == 0 (one entry), got: %d", f.TOS)
	}
	if f.TOS < 0 {
		return
	}

	value := pop(f).Flt
	if value != 1.0 {
		t.Errorf("TestDconst1StackDepth: expected value 1.0, got: %f", value)
	}
}

// LADD: two longs in (one entry each), one long out
func TestLaddStackDepth(t *testing.T) {
	f := adNewFrame(opcodes.LADD)
	push(f, frames.SetOpLong(0x100000000)) // wider than 32 bits on purpose
	push(f, frames.SetOpLong(2))
	fs := frames.CreateFrameStack()
	fs.PushFront(f)
	interpret(fs)

	if f.TOS != 0 {
		t.Errorf("TestLaddStackDepth: expected TOS == 0 (one entry), got: %d", f.TOS)
	}
	if f.TOS < 0 {
		return
	}

	value := pop(f).Int
	if value != 0x100000002 {
		t.Errorf("TestLaddStackDepth: expected value 0x100000002, got: %X", value)
	}
}

// DUP2: two entries only
func TestDup2OnTwoEntries(t *testing.T) {
	fr := adNewFrame(opcodes.DUP2)
	push(fr, frames.SetOpLong(1)) // one entry only
	push(fr, frames.SetOpLong(2)) // one entry only
	fs := frames.CreateFrameStack()
	fs.PushFront(fr)
	interpret(fs)

	if fr.TOS != 3 {
		t.Errorf("TestDup2OnTwoEntries: expected TOS == 3 (one entry), got: %d", fr.TOS)
	}

	value := pop(fr).Int
	if value != 2 {
		t.Errorf("TestDup2OnTwoEntries: expected value 2, got: %X", value)
	}
}
