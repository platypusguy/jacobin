/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaUtil

import (
	"jacobin/src/excNames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"testing"
)

func TestExecutorMethodSignatures(t *testing.T) {
	globals.InitGlobals("test")
	Load_Util_Concurrent_Executor()

	expected := []struct {
		sig          string
		paramSlots   int
		needsContext bool
	}{
		{"java/util/concurrent/Executor.<clinit>()V", 0, false},
		{"java/util/concurrent/Executor.execute(Ljava/lang/Runnable;)V", 1, false},
	}

	for _, tc := range expected {
		gm, exists := ghelpers.MethodSignatures[tc.sig]
		if !exists {
			t.Errorf("missing method signature: %s", tc.sig)
			continue
		}
		if gm.ParamSlots != tc.paramSlots {
			t.Errorf("%s: expected ParamSlots=%d, got %d", tc.sig, tc.paramSlots, gm.ParamSlots)
		}
		if gm.NeedsContext != tc.needsContext {
			t.Errorf("%s: expected NeedsContext=%v, got %v", tc.sig, tc.needsContext, gm.NeedsContext)
		}
	}
}

func TestExecutorExecute(t *testing.T) {
	initESTestEnv()

	execFn := ghelpers.MethodSignatures["java/util/concurrent/Executor.execute(Ljava/lang/Runnable;)V"].GFunction
	es := executorsNewSingleThreadExecutor(nil).(*object.Object)
	defer executorServiceClose([]interface{}{es})

	runClass := "java/lang/Runnable"
	r := object.MakeEmptyObjectWithClassName(&runClass)

	if res := execFn([]interface{}{es, r}); res != nil {
		t.Fatalf("Executor.execute failed: %v", res)
	}

	if errBlk, ok := execFn([]interface{}{es, object.Null}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for execute(null), got %v", errBlk)
	}
	if errBlk, ok := execFn([]interface{}{object.Null, r}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null executor, got %v", errBlk)
	}

	executorServiceShutdown([]interface{}{es})
	if errBlk, ok := execFn([]interface{}{es, r}).(*ghelpers.GErrBlk); !ok || errBlk.ExceptionType != excNames.RejectedExecutionException {
		t.Fatalf("expected RejectedExecutionException after shutdown, got %v", errBlk)
	}
}
