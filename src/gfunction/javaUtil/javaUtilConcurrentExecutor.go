/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaUtil

import (
	"jacobin/src/gfunction/ghelpers"
)

// Load_Util_Concurrent_Executor registers java.util.concurrent.Executor G-functions.
func Load_Util_Concurrent_Executor() {
	ghelpers.MethodSignatures["java/util/concurrent/Executor.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["java/util/concurrent/Executor.execute(Ljava/lang/Runnable;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: executorServiceExecute}
}

var executorClassName = "java/util/concurrent/Executor"
