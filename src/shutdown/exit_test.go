/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2022 by the Jacobin authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)
 */

package shutdown

import (
	"io"
	"jacobin/src/globals"
	"os"
	"strings"
	"testing"
)

func TestShutdownWithError(t *testing.T) {
	globals.InitGlobals("test")
	gl := globals.GetGlobalRef()
	gl.JacobinName = "test"
	globals.TraceVerbose = true

	// redirect stderr & stdout to capture results from stderr
	normalStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	normalStdout := os.Stdout
	_, wout, _ := os.Pipe()
	os.Stdout = wout

	Exit(UNKNOWN_ERROR)

	// restore stderr and stdout to what they were before
	_ = w.Close()
	out, _ := io.ReadAll(r)
	os.Stderr = normalStderr

	msg := string(out[:])

	_ = wout.Close()
	os.Stdout = normalStdout

	if !strings.Contains(msg, "shutdown") {
		t.Errorf("Expecting shutdown message, but got: %s", msg)
	}
}

func TestShutdownWithErrorAndStrictJDK(t *testing.T) {
	globals.InitGlobals("test")
	gl := globals.GetGlobalRef()
	gl.JacobinName = "test"
	gl.StrictJDK = true

	// redirect stderr & stdout to capture results from stderr
	normalStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	normalStdout := os.Stdout
	_, wout, _ := os.Pipe()
	os.Stdout = wout

	Exit(UNKNOWN_ERROR)

	// restore stderr and stdout to what they were before
	_ = w.Close()
	out, _ := io.ReadAll(r)
	os.Stderr = normalStderr

	msg := string(out[:])

	_ = wout.Close()
	os.Stdout = normalStdout

	if len(msg) != 0 {
		t.Errorf("Expecting empty error msg due to -strictJDK, but got: %s", msg)
	}
}

func TestShutdownReturnOK(t *testing.T) {
	globals.InitGlobals("test")
	gl := globals.GetGlobalRef()
	gl.JacobinName = "test"

	// redirect stderr & stdout to capture results from stderr
	normalStderr := os.Stderr
	_, w, _ := os.Pipe()
	os.Stderr = w

	normalStdout := os.Stdout
	_, wout, _ := os.Pipe()
	os.Stdout = wout

	ret := Exit(OK) // should return from Exit with a 0

	// restore stderr and stdout to what they were before
	_ = w.Close()
	os.Stderr = normalStderr

	_ = wout.Close()
	os.Stdout = normalStdout

	if ret != 0 {
		t.Errorf("Expecting exit() return value of 0, but got %d", ret)
	}
}

func TestShowStatsIncludesOptimizationCounters(t *testing.T) {
	globals.InitGlobals("test")
	gl := globals.GetGlobalRef()
	gl.JacobinName = "test"
	globals.TraceStats = true
	globals.XiaddFrequency.Store(3)
	globals.XisubFrequency.Store(5)
	globals.XimultFrequency.Store(7)
	globals.XiaddcFrequency.Store(11)
	globals.XimultcFrequency.Store(13)

	normalStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	Exit(OK)

	_ = w.Close()
	out, _ := io.ReadAll(r)
	os.Stderr = normalStderr

	msg := string(out)
	for _, expected := range []string{
		"XIADD-style optimizations:",
		"XISUB-style optimizations:",
		"XIMULT-style optimizations:",
		"XIADDC-style optimizations:",
		"XIMULTC-style optimizations:",
	} {
		if !strings.Contains(msg, expected) {
			t.Errorf("expected stats output to contain %q, got:\n%s", expected, msg)
		}
	}
}
