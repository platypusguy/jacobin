/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2027 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaLang

import (
	"jacobin/src/gfunction/ghelpers"
)

func Load_Java_Lang_ExceptionInInitializerError() {

	ghelpers.MethodSignatures["java/lang/ExceptionInInitializerError.<clinit>()V"] =
		ghelpers.GMeth{
			ParamSlots:   0,
			GFunction:    ghelpers.ClinitGeneric,
			NeedsContext: false,
		}

	ghelpers.MethodSignatures["java/lang/ExceptionInInitializerError.<init>()V"] =
		ghelpers.GMeth{
			ParamSlots:   0,
			GFunction:    ThrowableInitNull,
			NeedsContext: true,
		}

	ghelpers.MethodSignatures["java/lang/ExceptionInInitializerError.<init>(Ljava/lang/String;)V"] =
		ghelpers.GMeth{
			ParamSlots:   1,
			GFunction:    ThrowableInitString,
			NeedsContext: true,
		}

}
