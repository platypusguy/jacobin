/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2027 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaIo

import (
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/gfunction/javaLang"
)

func Load_Io_IOException() {

	ghelpers.MethodSignatures["java/io/IOException.<init>()V"] =
		ghelpers.GMeth{
			ParamSlots:   0,
			GFunction:    javaLang.ThrowableInitNull,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/io/IOException.<init>(Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    javaLang.ThrowableInitString,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/io/IOException.<init>(Ljava/lang/String;Ljava/lang/Throwable;)V"] =
		ghelpers.GMeth{
			ParamSlots: 2,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/io/IOException.<init>(Ljava/lang/Throwable;)V"] =
		ghelpers.GMeth{
			ParamSlots: 1,
			GFunction:  ghelpers.TrapFunction,
		}

	ghelpers.MethodSignatures["java/io/IOException.<init>(Ljava/lang/String;Ljava/lang/Throwable;ZZ)V"] =
		ghelpers.GMeth{
			ParamSlots: 4,
			GFunction:  ghelpers.TrapFunction,
		}

}
