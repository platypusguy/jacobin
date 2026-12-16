/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2024 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package excNames

import (
	"testing"
)

// Make sure that the enum for the exception correctly matches the string. Exceptions tested here
// are spaced more or less evenly through the list of exceptions
func TestExceptionTableAlignment(t *testing.T) {
	details(t, CancellationException, "java.util.concurrent.CancellationException")
	details(t, IllegalArgumentException, "java.lang.IllegalArgumentException")
	details(t, NoSuchDynamicMethodException, "jdk.dynalink.NoSuchDynamicMethodException")
	details(t, WrongMethodTypeException, "java.lang.invoke.WrongMethodTypeException")
	details(t, ClassNotLoadedException, "com.sun.jdi.ClassNotLoadedException")
	details(t, InvalidTypeException, "com.sun.jdi.InvalidTypeException")
	details(t, PrintException, "javax.print.PrintException")
	details(t, UnmodifiableClassException, "java.lang.instrument.UnmodifiableClassException")
	details(t, XMLParseException, "javax.management.modelmbean.XMLParseException")
	details(t, VirtualMachineError, "java.lang.VirtualMachineError")
	details(t, UTFDataFormatException, "java.io.UTFDataFormatException")
	details(t, NoSuchAlgorithmException, "java.security.NoSuchAlgorithmException")
	details(t, ZipException, "java.util.zip.ZipException")
	details(t, EOFException, "java.io.EOFException")
	details(t, InterruptedIOException, "java.io.InterruptedIOException")
	details(t, SocketException, "java.net.SocketException")
	details(t, BindException, "java.net.BindException")
	details(t, ConnectException, "java.net.ConnectException")
	details(t, NoRouteToHostException, "java.net.NoRouteToHostException")
	details(t, SocketTimeoutException, "java.net.SocketTimeoutException")
	details(t, UnknownHostException, "java.net.UnknownHostException")
	details(t, KeyStoreException, "java.security.KeyStoreException")
	details(t, KeyManagementException, "java.security.KeyManagementException")
	details(t, UnrecoverableKeyException, "java.security.UnrecoverableKeyException")
	details(t, NoSuchProviderException, "java.security.NoSuchProviderException")
	details(t, CertificateEncodingException, "java.security.cert.CertificateEncodingException")
	details(t, CertificateExpiredException, "java.security.cert.CertificateExpiredException")
	details(t, CertificateNotYetValidException, "java.security.cert.CertificateNotYetValidException")
	details(t, CertificateParsingException, "java.security.cert.CertificateParsingException")
	details(t, SSLException, "javax.net.ssl.SSLException")
	details(t, SSLHandshakeException, "javax.net.ssl.SSLHandshakeException")
	details(t, SSLPeerUnverifiedException, "javax.net.ssl.SSLPeerUnverifiedException")
}

// Make sure that the enum for the exception correctly matches the string. Exceptions tested here
// are spaced more or less evenly through the list of exceptions. This tests the Jacobin-specific
// exceptions. The test is similar to the one above, but it uses the Jacobin-default exception names
func TestJacobinExceptionTableAlignment(t *testing.T) {
	detailsJacobin(t, CancellationException, "java.util.concurrent.CancellationException")
	detailsJacobin(t, IllegalArgumentException, "java.lang.IllegalArgumentException")
	detailsJacobin(t, NoSuchDynamicMethodException, "jdk.dynalink.NoSuchDynamicMethodException")
	detailsJacobin(t, WrongMethodTypeException, "java.lang.invoke.WrongMethodTypeException")
	detailsJacobin(t, ClassNotLoadedException, "org.jacobin.ClassNotLoadedException")
	detailsJacobin(t, InvalidTypeException, "org.jacobin.InvalidTypeException")
	detailsJacobin(t, PrintException, "javax.print.PrintException")
	detailsJacobin(t, UnmodifiableClassException, "java.lang.instrument.UnmodifiableClassException")
	detailsJacobin(t, XMLParseException, "javax.management.modelmbean.XMLParseException")
	detailsJacobin(t, VirtualMachineError, "java.lang.VirtualMachineError")
	detailsJacobin(t, VMStartException, "org.jacobin.connect.VMStartException")
	detailsJacobin(t, ZipException, "java.util.zip.ZipException")
	detailsJacobin(t, EOFException, "java.io.EOFException")
	detailsJacobin(t, InterruptedIOException, "java.io.InterruptedIOException")
	detailsJacobin(t, SocketException, "java.net.SocketException")
	detailsJacobin(t, BindException, "java.net.BindException")
	detailsJacobin(t, ConnectException, "java.net.ConnectException")
	detailsJacobin(t, NoRouteToHostException, "java.net.NoRouteToHostException")
	detailsJacobin(t, SocketTimeoutException, "java.net.SocketTimeoutException")
	detailsJacobin(t, UnknownHostException, "java.net.UnknownHostException")
	detailsJacobin(t, KeyStoreException, "java.security.KeyStoreException")
	detailsJacobin(t, KeyManagementException, "java.security.KeyManagementException")
	detailsJacobin(t, UnrecoverableKeyException, "java.security.UnrecoverableKeyException")
	detailsJacobin(t, NoSuchProviderException, "java.security.NoSuchProviderException")
	detailsJacobin(t, CertificateEncodingException, "java.security.cert.CertificateEncodingException")
	detailsJacobin(t, CertificateExpiredException, "java.security.cert.CertificateExpiredException")
	detailsJacobin(t, CertificateNotYetValidException, "java.security.cert.CertificateNotYetValidException")
	detailsJacobin(t, CertificateParsingException, "java.security.cert.CertificateParsingException")
	detailsJacobin(t, SSLException, "javax.net.ssl.SSLException")
	detailsJacobin(t, SSLHandshakeException, "javax.net.ssl.SSLHandshakeException")
	detailsJacobin(t, SSLPeerUnverifiedException, "javax.net.ssl.SSLPeerUnverifiedException")
}

// utility function for previous unit test
func details(t *testing.T, index int, expected string) {
	observed := JVMexceptionNames[index]
	if observed != expected {
		t.Errorf("JVMexceptionNames[%d]: expected %s, but observed %s\n", index, expected, observed)
	}
}

func detailsJacobin(t *testing.T, index int, expected string) {
	observed := JVMexceptionNamesJacobin[index]
	if observed != expected {
		t.Errorf("JVMexceptionNamesJacobin[%d]: expected %s, but observed %s\n", index, expected, observed)
	}
}
