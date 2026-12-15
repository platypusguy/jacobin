/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin authors. Consult jacobin.org.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0) All rights reserved.
 */

package javaxNet

import (
	"jacobin/src/gfunction/ghelpers"
)

// Load_Javax_Net_Ssl_HandshakeCompletedListener registers the
// javax/net/ssl/HandshakeCompletedListener interface signatures.
func Load_Javax_Net_Ssl_HandshakeCompletedListener() {
	ghelpers.MethodSignatures["javax/net/ssl/HandshakeCompletedListener.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	ghelpers.MethodSignatures["javax/net/ssl/HandshakeCompletedListener.handshakeCompleted(Ljavax/net/ssl/HandshakeCompletedEvent;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: ghelpers.JustReturn}
}
