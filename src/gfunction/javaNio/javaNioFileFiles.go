/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaNio

import (
	"container/list"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"jacobin/src/classloader"
	"jacobin/src/excNames"
	"jacobin/src/frames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/stringPool"
	"jacobin/src/types"
)

func Load_Nio_File_Files() {

	// <clinit>
	ghelpers.MethodSignatures["java/nio/file/Files.<clinit>()V"] =
		ghelpers.GMeth{ParamSlots: 0, GFunction: ghelpers.ClinitGeneric}

	// copy
	ghelpers.MethodSignatures["java/nio/file/Files.copy(Ljava/io/InputStream;Ljava/nio/file/Path;[Ljava/nio/file/CopyOption;)J"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/nio/file/Files.copy(Ljava/nio/file/Path;Ljava/io/OutputStream;)J"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/nio/file/Files.copy(Ljava/nio/file/Path;Ljava/nio/file/Path;[Ljava/nio/file/CopyOption;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: filesCopyPath}

	// createDirectory / createDirectories
	ghelpers.MethodSignatures["java/nio/file/Files.createDirectory(Ljava/nio/file/Path;[Ljava/nio/file/attribute/FileAttribute;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesCreateDirectory}
	ghelpers.MethodSignatures["java/nio/file/Files.createDirectories(Ljava/nio/file/Path;[Ljava/nio/file/attribute/FileAttribute;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesCreateDirectories}

	// createFile
	ghelpers.MethodSignatures["java/nio/file/Files.createFile(Ljava/nio/file/Path;[Ljava/nio/file/attribute/FileAttribute;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesCreateFile}

	// createLink / createSymbolicLink
	ghelpers.MethodSignatures["java/nio/file/Files.createLink(Ljava/nio/file/Path;Ljava/nio/file/Path;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesCreateLink}
	ghelpers.MethodSignatures["java/nio/file/Files.createSymbolicLink(Ljava/nio/file/Path;Ljava/nio/file/Path;[Ljava/nio/file/attribute/FileAttribute;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: filesCreateSymbolicLink}

	// createTempDirectory
	ghelpers.MethodSignatures["java/nio/file/Files.createTempDirectory(Ljava/lang/String;[Ljava/nio/file/attribute/FileAttribute;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesCreateTempDirectory}
	ghelpers.MethodSignatures["java/nio/file/Files.createTempDirectory(Ljava/nio/file/Path;Ljava/lang/String;[Ljava/nio/file/attribute/FileAttribute;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: filesCreateTempDirectoryInDir}

	// createTempFile
	ghelpers.MethodSignatures["java/nio/file/Files.createTempFile(Ljava/lang/String;Ljava/lang/String;[Ljava/nio/file/attribute/FileAttribute;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: filesCreateTempFile}
	ghelpers.MethodSignatures["java/nio/file/Files.createTempFile(Ljava/nio/file/Path;Ljava/lang/String;Ljava/lang/String;[Ljava/nio/file/attribute/FileAttribute;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 4, GFunction: filesCreateTempFileInDir}

	// delete
	ghelpers.MethodSignatures["java/nio/file/Files.delete(Ljava/nio/file/Path;)V"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: filesDelete}
	ghelpers.MethodSignatures["java/nio/file/Files.deleteIfExists(Ljava/nio/file/Path;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: filesDeleteIfExists}

	// exists / notExists
	ghelpers.MethodSignatures["java/nio/file/Files.exists(Ljava/nio/file/Path;[Ljava/nio/file/LinkOption;)Z"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesExists}
	ghelpers.MethodSignatures["java/nio/file/Files.notExists(Ljava/nio/file/Path;[Ljava/nio/file/LinkOption;)Z"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesNotExists}

	// find
	ghelpers.MethodSignatures["java/nio/file/Files.find(Ljava/nio/file/Path;ILjava/util/function/BiPredicate;[Ljava/nio/file/FileVisitOption;)Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 4, GFunction: ghelpers.TrapFunction}

	// getAttribute / getFileAttributeView
	ghelpers.MethodSignatures["java/nio/file/Files.getAttribute(Ljava/nio/file/Path;Ljava/lang/String;[Ljava/nio/file/LinkOption;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/nio/file/Files.getFileAttributeView(Ljava/nio/file/Path;Ljava/lang/Class;[Ljava/nio/file/LinkOption;)Ljava/nio/file/attribute/FileAttributeView;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: ghelpers.TrapFunction}

	// isDirectory / isRegularFile / isSameFile / isSymbolicLink
	ghelpers.MethodSignatures["java/nio/file/Files.isDirectory(Ljava/nio/file/Path;[Ljava/nio/file/LinkOption;)Z"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesIsDirectory}
	ghelpers.MethodSignatures["java/nio/file/Files.isRegularFile(Ljava/nio/file/Path;[Ljava/nio/file/LinkOption;)Z"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesIsRegularFile}
	ghelpers.MethodSignatures["java/nio/file/Files.isSameFile(Ljava/nio/file/Path;Ljava/nio/file/Path;)Z"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesIsSameFile}
	ghelpers.MethodSignatures["java/nio/file/Files.isSymbolicLink(Ljava/nio/file/Path;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: filesIsSymbolicLink}

	// lines
	ghelpers.MethodSignatures["java/nio/file/Files.lines(Ljava/nio/file/Path;)Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/nio/file/Files.lines(Ljava/nio/file/Path;Ljava/nio/charset/Charset;)Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: ghelpers.TrapFunction}

	// mismatch
	ghelpers.MethodSignatures["java/nio/file/Files.mismatch(Ljava/nio/file/Path;Ljava/nio/file/Path;)J"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: ghelpers.TrapFunction}

	// list
	ghelpers.MethodSignatures["java/nio/file/Files.list(Ljava/nio/file/Path;)Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: ghelpers.TrapFunction}

	// move
	ghelpers.MethodSignatures["java/nio/file/Files.move(Ljava/nio/file/Path;Ljava/nio/file/Path;[Ljava/nio/file/CopyOption;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: filesMove}

	// newDirectoryStream
	ghelpers.MethodSignatures["java/nio/file/Files.newDirectoryStream(Ljava/nio/file/Path;)Ljava/nio/file/DirectoryStream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/nio/file/Files.newDirectoryStream(Ljava/nio/file/Path;Ljava/lang/String;)Ljava/nio/file/DirectoryStream;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/nio/file/Files.newDirectoryStream(Ljava/nio/file/Path;Ljava/nio/file/DirectoryStream$Filter;)Ljava/nio/file/DirectoryStream;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: ghelpers.TrapFunction}

	// newInputStream / newOutputStream
	ghelpers.MethodSignatures["java/nio/file/Files.newInputStream(Ljava/nio/file/Path;[Ljava/nio/file/OpenOption;)Ljava/io/InputStream;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesNewInputStream}
	ghelpers.MethodSignatures["java/nio/file/Files.newOutputStream(Ljava/nio/file/Path;[Ljava/nio/file/OpenOption;)Ljava/io/OutputStream;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesNewOutputStream}

	// readAllBytes / readAllLines / readString
	ghelpers.MethodSignatures["java/nio/file/Files.readAllBytes(Ljava/nio/file/Path;)[B"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: filesReadAllBytes}
	ghelpers.MethodSignatures["java/nio/file/Files.readAllLines(Ljava/nio/file/Path;)Ljava/util/List;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: filesReadAllLines}
	ghelpers.MethodSignatures["java/nio/file/Files.readAllLines(Ljava/nio/file/Path;Ljava/nio/charset/Charset;)Ljava/util/List;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/nio/file/Files.readString(Ljava/nio/file/Path;)Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: filesReadString}
	ghelpers.MethodSignatures["java/nio/file/Files.readString(Ljava/nio/file/Path;Ljava/nio/charset/Charset;)Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: ghelpers.TrapFunction}

	// readSymbolicLink
	ghelpers.MethodSignatures["java/nio/file/Files.readSymbolicLink(Ljava/nio/file/Path;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: filesReadSymbolicLink}

	// size
	ghelpers.MethodSignatures["java/nio/file/Files.size(Ljava/nio/file/Path;)J"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: filesSize}

	// walk / walkFileTree
	ghelpers.MethodSignatures["java/nio/file/Files.walk(Ljava/nio/file/Path;[Ljava/nio/file/FileVisitOption;)Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesWalk}
	ghelpers.MethodSignatures["java/nio/file/Files.walk(Ljava/nio/file/Path;I[Ljava/nio/file/FileVisitOption;)Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: filesWalk}
	ghelpers.MethodSignatures["java/nio/file/Files.walkFileTree(Ljava/nio/file/Path;Ljava/util/Set;ILjava/nio/file/FileVisitor;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 4, GFunction: filesWalkFileTree, NeedsContext: true}
	ghelpers.MethodSignatures["java/nio/file/Files.walkFileTree(Ljava/nio/file/Path;Ljava/nio/file/FileVisitor;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesWalkFileTree, NeedsContext: true}

	// write / writeString
	ghelpers.MethodSignatures["java/nio/file/Files.write(Ljava/nio/file/Path;[B[Ljava/nio/file/OpenOption;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: filesWriteBytes}
	ghelpers.MethodSignatures["java/nio/file/Files.writeString(Ljava/nio/file/Path;Ljava/lang/CharSequence;[Ljava/nio/file/OpenOption;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: filesWriteString}
	ghelpers.MethodSignatures["java/nio/file/Files.writeString(Ljava/nio/file/Path;Ljava/lang/CharSequence;Ljava/nio/charset/Charset;[Ljava/nio/file/OpenOption;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 4, GFunction: ghelpers.TrapFunction}

	// getFileStore
	ghelpers.MethodSignatures["java/nio/file/Files.getFileStore(Ljava/nio/file/Path;)Ljava/nio/file/FileStore;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: ghelpers.TrapFunction}

	// getLastModifiedTime
	ghelpers.MethodSignatures["java/nio/file/Files.getLastModifiedTime(Ljava/nio/file/Path;[Ljava/nio/file/LinkOption;)Ljava/nio/file/attribute/FileTime;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: ghelpers.TrapFunction}

	// getOwner
	ghelpers.MethodSignatures["java/nio/file/Files.getOwner(Ljava/nio/file/Path;[Ljava/nio/file/LinkOption;)Ljava/nio/file/attribute/UserPrincipal;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: ghelpers.TrapFunction}

	// getPosixFilePermissions
	ghelpers.MethodSignatures["java/nio/file/Files.getPosixFilePermissions(Ljava/nio/file/Path;[Ljava/nio/file/LinkOption;)Ljava/util/Set;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: ghelpers.TrapFunction}

	// isExecutable / isHidden / isReadable / isWritable
	ghelpers.MethodSignatures["java/nio/file/Files.isExecutable(Ljava/nio/file/Path;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/nio/file/Files.isHidden(Ljava/nio/file/Path;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/nio/file/Files.isReadable(Ljava/nio/file/Path;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/nio/file/Files.isWritable(Ljava/nio/file/Path;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: ghelpers.TrapFunction}

	// newBufferedReader / newBufferedWriter
	ghelpers.MethodSignatures["java/nio/file/Files.newBufferedReader(Ljava/nio/file/Path;)Ljava/io/BufferedReader;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/nio/file/Files.newBufferedReader(Ljava/nio/file/Path;Ljava/nio/charset/Charset;)Ljava/io/BufferedReader;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/nio/file/Files.newBufferedWriter(Ljava/nio/file/Path;[Ljava/nio/file/OpenOption;)Ljava/io/BufferedWriter;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/nio/file/Files.newBufferedWriter(Ljava/nio/file/Path;Ljava/nio/charset/Charset;[Ljava/nio/file/OpenOption;)Ljava/io/BufferedWriter;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: ghelpers.TrapFunction}

	// newByteChannel
	ghelpers.MethodSignatures["java/nio/file/Files.newByteChannel(Ljava/nio/file/Path;[Ljava/nio/file/OpenOption;)Ljava/nio/channels/SeekableByteChannel;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/nio/file/Files.newByteChannel(Ljava/nio/file/Path;Ljava/util/Set;[Ljava/nio/file/attribute/FileAttribute;)Ljava/nio/channels/SeekableByteChannel;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: ghelpers.TrapFunction}

	// probeContentType
	ghelpers.MethodSignatures["java/nio/file/Files.probeContentType(Ljava/nio/file/Path;)Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: ghelpers.TrapFunction}

	// readAttributes
	ghelpers.MethodSignatures["java/nio/file/Files.readAttributes(Ljava/nio/file/Path;Ljava/lang/Class;[Ljava/nio/file/LinkOption;)Ljava/nio/file/attribute/BasicFileAttributes;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: ghelpers.TrapFunction}
	ghelpers.MethodSignatures["java/nio/file/Files.readAttributes(Ljava/nio/file/Path;Ljava/lang/String;[Ljava/nio/file/LinkOption;)Ljava/util/Map;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: ghelpers.TrapFunction}

	// setAttribute
	ghelpers.MethodSignatures["java/nio/file/Files.setAttribute(Ljava/nio/file/Path;Ljava/lang/String;Ljava/lang/Object;[Ljava/nio/file/LinkOption;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 4, GFunction: ghelpers.TrapFunction}

	// setLastModifiedTime
	ghelpers.MethodSignatures["java/nio/file/Files.setLastModifiedTime(Ljava/nio/file/Path;Ljava/nio/file/attribute/FileTime;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: ghelpers.TrapFunction}

	// setOwner
	ghelpers.MethodSignatures["java/nio/file/Files.setOwner(Ljava/nio/file/Path;Ljava/nio/file/attribute/UserPrincipal;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: ghelpers.TrapFunction}

	// setPosixFilePermissions
	ghelpers.MethodSignatures["java/nio/file/Files.setPosixFilePermissions(Ljava/nio/file/Path;Ljava/util/Set;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: ghelpers.TrapFunction}
}

// --- Helpers ---
func pathToGoString(p interface{}) (string, *ghelpers.GErrBlk) {
	if p == nil || p == object.Null {
		return "", ghelpers.GetGErrBlk(excNames.NullPointerException,
			"Path is null")
	}
	obj := p.(*object.Object)
	sval, ok := obj.FieldTable["value"].Fvalue.(*object.Object)
	if !ok || sval == nil {
		return "", ghelpers.GetGErrBlk(excNames.IOException,
			"Path.value missing")
	}
	return object.GoStringFromStringObject(sval), nil
}

func boolToJava(b bool) types.JavaBool {
	if b {
		return types.JavaBoolTrue
	}
	return types.JavaBoolFalse
}

// Build a java.io.FileInputStream object pre-initialized with FilePath/FileHandle
func newFileInputStreamObj(path string, fh *os.File) *object.Object {
	className := "java/io/FileInputStream"
	obj := object.MakeEmptyObjectWithClassName(&className)
	obj.FieldTable[ghelpers.FilePath] = object.Field{Ftype: types.JavaByteArray, Fvalue: object.JavaByteArrayFromGoString(path)}
	obj.FieldTable[ghelpers.FileHandle] = object.Field{Ftype: ghelpers.FileHandle, Fvalue: fh}
	return obj
}

// Build a java.io.FileOutputStream object pre-initialized with FilePath/FileHandle
func newFileOutputStreamObj(path string, fh *os.File) *object.Object {
	className := "java/io/FileOutputStream"
	obj := object.MakeEmptyObjectWithClassName(&className)
	obj.FieldTable[ghelpers.FilePath] = object.Field{Ftype: types.JavaByteArray, Fvalue: object.JavaByteArrayFromGoString(path)}
	obj.FieldTable[ghelpers.FileHandle] = object.Field{Ftype: ghelpers.FileHandle, Fvalue: fh}
	return obj
}

// --- Implementations ---

func filesExists(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	_, err := os.Stat(p)
	if err == nil {
		return types.JavaBoolTrue
	}
	if os.IsNotExist(err) {
		return types.JavaBoolFalse
	}
	// Any other error -> false per JDK spec guidance
	return types.JavaBoolFalse
}

func filesNotExists(params []interface{}) interface{} {
	res := filesExists([]interface{}{params[0]})
	if geb, ok := res.(*ghelpers.GErrBlk); ok {
		return geb
	}
	return boolToJava(res.(types.JavaBool) == types.JavaBoolFalse)
}

func filesIsDirectory(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	fi, err := os.Stat(p)
	if err != nil {
		return types.JavaBoolFalse
	}
	return boolToJava(fi.IsDir())
}

func filesIsRegularFile(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	fi, err := os.Stat(p)
	if err != nil {
		return types.JavaBoolFalse
	}
	return boolToJava(fi.Mode().IsRegular())
}

func filesIsSameFile(params []interface{}) interface{} {
	p1, g1 := pathToGoString(params[0])
	if g1 != nil {
		return g1
	}
	p2, g2 := pathToGoString(params[1])
	if g2 != nil {
		return g2
	}
	// Resolve to absolute real paths best-effort
	a1, _ := filepath.Abs(p1)
	a2, _ := filepath.Abs(p2)
	return boolToJava(a1 == a2)
}

func filesIsSymbolicLink(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	fi, err := os.Lstat(p)
	if err != nil {
		return types.JavaBoolFalse
	}
	return boolToJava((fi.Mode() & fs.ModeSymlink) != 0)
}

func filesSize(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	fi, err := os.Stat(p)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException,
			fmt.Sprintf("Files.size: %s", err.Error()))
	}
	return fi.Size()
}

func filesCreateFile(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o666)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException,
			fmt.Sprintf("Files.createFile: %s", err.Error()))
	}
	_ = f.Close()
	return newPath(p)
}

func filesCreateDirectory(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	if err := os.Mkdir(p, 0o777); err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException,
			fmt.Sprintf("Files.createDirectory: %s", err.Error()))
	}
	return newPath(p)
}

func filesCreateDirectories(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	if err := os.MkdirAll(p, 0o777); err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException,
			fmt.Sprintf("Files.createDirectories: %s", err.Error()))
	}
	return newPath(p)
}

func filesDelete(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	if err := os.Remove(p); err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException,
			fmt.Sprintf("Files.delete: %s", err.Error()))
	}
	return nil
}

func filesDeleteIfExists(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	err := os.Remove(p)
	if err == nil {
		return types.JavaBoolTrue
	}
	if os.IsNotExist(err) {
		return types.JavaBoolFalse
	}
	return ghelpers.GetGErrBlk(excNames.IOException,
		fmt.Sprintf("Files.deleteIfExists: %s", err.Error()))
}

func filesCopyPath(params []interface{}) interface{} {
	src, g1 := pathToGoString(params[0])
	if g1 != nil {
		return g1
	}
	dst, g2 := pathToGoString(params[1])
	if g2 != nil {
		return g2
	}
	// Only support file-to-file regular copy for now.
	sfi, err := os.Stat(src)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException,
			fmt.Sprintf("Files.copy: %s", err.Error()))
	}
	if sfi.IsDir() {
		return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException,
			"Files.copy: directory copy not supported")
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException,
			fmt.Sprintf("Files.copy: %s", err.Error()))
	}
	if err := os.WriteFile(dst, data, 0o666); err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException,
			fmt.Sprintf("Files.copy: %s", err.Error()))
	}
	return newPath(dst)
}

func filesMove(params []interface{}) interface{} {
	src, g1 := pathToGoString(params[0])
	if g1 != nil {
		return g1
	}
	dst, g2 := pathToGoString(params[1])
	if g2 != nil {
		return g2
	}
	if err := os.Rename(src, dst); err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException,
			fmt.Sprintf("Files.move: %s", err.Error()))
	}
	return newPath(dst)
}

func filesNewInputStream(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	fh, err := os.Open(p)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException,
			fmt.Sprintf("Files.newInputStream: %s", err.Error()))
	}
	return newFileInputStreamObj(p, fh)
}

func filesNewOutputStream(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	// Simplified: create/truncate
	fh, err := os.OpenFile(p, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o666)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException,
			fmt.Sprintf("Files.newOutputStream: %s", err.Error()))
	}
	return newFileOutputStreamObj(p, fh)
}

func filesReadAllBytes(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException,
			fmt.Sprintf("Files.readAllBytes: %s", err.Error()))
	}
	return object.MakeArrayFromRawArray(object.JavaByteArrayFromGoByteArray(data))
}

func filesWriteBytes(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	// params[1] is a Java byte[] wrapped in object.Object? In this codebase, a Java byte[] is passed directly as []types.JavaByte
	jb, ok := params[1].([]types.JavaByte)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IOException,
			"Files.write: expected byte[] argument")
	}
	data := object.GoByteArrayFromJavaByteArray(jb)
	if err := os.WriteFile(p, data, 0o666); err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException,
			fmt.Sprintf("Files.write: %s", err.Error()))
	}
	return newPath(p)
}

func filesReadString(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException,
			fmt.Sprintf("Files.readString: %s", err.Error()))
	}
	return object.StringObjectFromGoString(string(data))
}

func filesWriteString(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	// CharSequence is a java.lang.String object in our use
	sObj := params[1].(*object.Object)
	text := object.GoStringFromStringObject(sObj)
	if err := os.WriteFile(p, []byte(text), 0o666); err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException,
			fmt.Sprintf("Files.writeString: %s", err.Error()))
	}
	return newPath(p)
}

func filesReadAllLines(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.readAllLines: %s", err.Error()))
	}
	// Split on \n, drop trailing \r if present (CRLF)
	var lines []string
	start := 0
	for i, b := range data {
		if b == '\n' {
			line := string(data[start:i])
			if len(line) > 0 && line[len(line)-1] == '\r' {
				line = line[:len(line)-1]
			}
			lines = append(lines, line)
			start = i + 1
		}
	}
	if start <= len(data) {
		line := string(data[start:])
		if len(line) > 0 && len(data) > 0 && data[len(data)-1] != '\n' {
			if len(line) > 0 && line[len(line)-1] == '\r' {
				line = line[:len(line)-1]
			}
			lines = append(lines, line)
		} else if start < len(data) {
			if len(line) > 0 && line[len(line)-1] == '\r' {
				line = line[:len(line)-1]
			}
			lines = append(lines, line)
		}
	}
	// Represent as java.util.LinkedList of String[] as used elsewhere (see newStringIterator)
	arr := object.StringObjectArrayFromGoStringArray(lines)
	listObj := object.MakePrimitiveObject("java/util/LinkedList", types.Array+types.StringClassName, arr)
	return listObj
}

func filesReadSymbolicLink(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	target, err := os.Readlink(p)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException,
			fmt.Sprintf("Files.readSymbolicLink: %s", err.Error()))
	}
	return newPath(target)
}

func filesCreateSymbolicLink(params []interface{}) interface{} {
	link, g1 := pathToGoString(params[0])
	if g1 != nil {
		return g1
	}
	target, g2 := pathToGoString(params[1])
	if g2 != nil {
		return g2
	}
	if err := os.Symlink(target, link); err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException,
			fmt.Sprintf("Files.createSymbolicLink: %s", err.Error()))
	}
	return newPath(link)
}

func filesCreateLink(params []interface{}) interface{} {
	link, g1 := pathToGoString(params[0])
	if g1 != nil {
		return g1
	}
	existing, g2 := pathToGoString(params[1])
	if g2 != nil {
		return g2
	}
	if err := os.Link(existing, link); err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException,
			fmt.Sprintf("Files.createLink: %s", err.Error()))
	}
	return newPath(link)
}

func filesCreateTempFileInDir(params []interface{}) interface{} {
	dir, g1 := pathToGoString(params[0])
	if g1 != nil {
		return g1
	}
	prefix := object.GoStringFromStringObject(params[1].(*object.Object))
	suffix := object.GoStringFromStringObject(params[2].(*object.Object))
	pattern := prefix + "*" + suffix
	f, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException,
			fmt.Sprintf("Files.createTempFile: %s", err.Error()))
	}
	_ = f.Close()
	return newPath(f.Name())
}

func filesCreateTempFile(params []interface{}) interface{} {
	prefix := object.GoStringFromStringObject(params[0].(*object.Object))
	suffix := object.GoStringFromStringObject(params[1].(*object.Object))
	pattern := prefix + "*" + suffix
	f, err := os.CreateTemp("", pattern)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException,
			fmt.Sprintf("Files.createTempFile: %s", err.Error()))
	}
	_ = f.Close()
	return newPath(f.Name())
}

func filesCreateTempDirectoryInDir(params []interface{}) interface{} {
	dir, g1 := pathToGoString(params[0])
	if g1 != nil {
		return g1
	}
	prefix := object.GoStringFromStringObject(params[1].(*object.Object))
	path, err := os.MkdirTemp(dir, prefix+"*")
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException,
			fmt.Sprintf("Files.createTempDirectory: %s", err.Error()))
	}
	return newPath(path)
}

func filesCreateTempDirectory(params []interface{}) interface{} {
	prefix := object.GoStringFromStringObject(params[0].(*object.Object))
	path, err := os.MkdirTemp("", prefix+"*")
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException,
			fmt.Sprintf("Files.createTempDirectory: %s", err.Error()))
	}
	return newPath(path)
}

func filesWalk([]interface{}) interface{} {
	return ghelpers.GetGErrBlk(excNames.UnsupportedOperationException,
		"Files.walk is not yet supported (requires java.util.stream.Stream)")
}

func invokeVisitor(fs *list.List, visitor *object.Object, methodName, methodType string, params []interface{}) interface{} {
	className := "java/nio/file/FileVisitor"
	fullSignature := className + "." + methodName + methodType

	// Try dynamic dispatch if visitor is a real object
	if visitor != nil && !object.IsNull(visitor) {
		objClassName := *(stringPool.GetStringPointer(visitor.KlassName))
		// Search up the class hierarchy for an implementation (G-function or Java)
		currClass := objClassName
		for currClass != "" {
			specificFQN := currClass + "." + methodName + methodType

			// 1. Check if it's a registered G-function
			if gm, ok := ghelpers.MethodSignatures[specificFQN]; ok {
				if gm.NeedsContext {
					params = append([]interface{}{fs}, params...)
				}
				return ghelpers.Invoke(specificFQN, params)
			}

			// 2. Check if it's a Java method in the current class
			mtEntry := classloader.GetMtableEntry(specificFQN)
			if mtEntry.Meth == nil {
				// Try fetching it (might need to load class or look closer)
				mtEntry, _ = classloader.FetchMethodAndCP(currClass, methodName, methodType)
			}

			if mtEntry.Meth != nil {
				if mtEntry.MType == 'G' {
					gm := mtEntry.Meth.(ghelpers.GMeth)
					if gm.NeedsContext {
						params = append([]interface{}{fs}, params...)
					}
					return gm.GFunction(params)
				}
				if mtEntry.MType == 'J' {
					// It's a Java method.
					// Call the Java method from G-function using RunJavaFromG
					global := globals.GetGlobalRef()
					if global == nil || global.FuncRunJavaFromG == nil || fs == nil || fs.Front() == nil {
						return nil
					}
					callerFrame, ok := fs.Front().Value.(*frames.Frame)
					if !ok || callerFrame == nil {
						return nil
					}
					callerTOS := callerFrame.TOS

					global.FuncRunJavaFromG(fs, currClass, methodName, methodType, params...)

					// Retrieve the return value from the top frame's operand stack.
					// After RunJavaFromG returns, the frame it created has been popped,
					// and the return value was pushed to the operand stack of the frame below it.
					front := fs.Front()
					if front == nil {
						return nil
					}
					fr, ok := front.Value.(*frames.Frame)
					if !ok || fr == nil || fr != callerFrame || fr.TOS <= callerTOS || fr.TOS < 0 || fr.TOS >= len(fr.OpStack) {
						return nil
					}
					res := fr.OpStack[fr.TOS]
					fr.TOS--
					if res.Cat != frames.OpRef {
						return nil
					}
					return res.Ref
				}
			}

			// Get superclass
			klass := classloader.MethAreaFetch(currClass)
			if klass == nil || klass.Data.SuperclassIndex == types.InvalidStringIndex {
				break
			}
			currClass = *stringPool.GetStringPointer(klass.Data.SuperclassIndex)
		}
	}

	// Fallback to default FileVisitor G-function if found
	if gm, ok := ghelpers.MethodSignatures[fullSignature]; ok {
		if gm.NeedsContext {
			params = append([]interface{}{fs}, params...)
		}
		return ghelpers.Invoke(fullSignature, params)
	}

	return ghelpers.GetGErrBlk(excNames.NoSuchMethodException, "invokeVisitor: method not found: "+fullSignature)
}

func filesWalkFileTree(params []interface{}) interface{} {
	var fsStack *list.List
	var realParams []interface{}

	// If NeedsContext is true, the frame stack (*list.List) is prepended to the parameter list
	// because RunGfunction reverses the parameters after appending the frame stack.
	if len(params) > 0 {
		if l, ok := params[0].(*list.List); ok {
			fsStack = l
			realParams = params[1:]
		} else {
			realParams = params
		}
	} else {
		realParams = params
	}

	if len(realParams) < 2 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Files.walkFileTree: missing arguments")
	}

	startPathObj := realParams[0].(*object.Object)
	startStr, gerr := pathToGoString(startPathObj)
	if gerr != nil {
		return gerr
	}

	var visitor *object.Object
	maxDepth := int64(2147483647) // Integer.MAX_VALUE

	if len(realParams) == 2 {
		// walkFileTree(Path start, FileVisitor visitor)
		visitor = realParams[1].(*object.Object)
	} else if len(realParams) == 4 {
		// walkFileTree(Path start, Set options, int maxDepth, FileVisitor visitor)
		maxDepth = realParams[2].(int64)
		visitor = realParams[3].(*object.Object)
	} else {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Files.walkFileTree: unexpected number of arguments")
	}

	if visitor == nil || object.IsNull(visitor) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.walkFileTree: visitor is null")
	}

	// We need to keep track of the root depth to respect maxDepth
	rootDepth := len(getPathParts(startStr))
	if !filepath.IsAbs(startStr) {
		// Best effort for relative paths
		absStart, _ := filepath.Abs(startStr)
		rootDepth = len(getPathParts(absStart))
	}

	err := filepath.WalkDir(startStr, func(path string, d fs.DirEntry, err error) error {
		currentDepth := len(getPathParts(path))
		if !filepath.IsAbs(path) {
			absPath, _ := filepath.Abs(path)
			currentDepth = len(getPathParts(absPath))
		}

		if int64(currentDepth-rootDepth) > maxDepth {
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		javaPath := newPath(path)
		var result interface{}

		// Get file attributes
		var attrs *object.Object
		if d != nil {
			info, _ := d.Info()
			if info != nil {
				attrs = newBasicFileAttributes(info)
			}
		}
		if attrs == nil {
			attrs = object.Null
		}

		if err != nil {
			// visitFileFailed(Path, IOException)
			result = invokeVisitor(fsStack,
				visitor, "visitFileFailed",
				"(Ljava/lang/Object;Ljava/io/IOException;)Ljava/nio/file/FileVisitResult;",
				[]interface{}{visitor, javaPath, ghelpers.GetGErrBlk(excNames.IOException, err.Error())})
		} else if d.IsDir() {
			// preVisitDirectory(Path, BasicFileAttributes)
			result = invokeVisitor(fsStack,
				visitor, "preVisitDirectory",
				"(Ljava/lang/Object;Ljava/nio/file/attribute/BasicFileAttributes;)Ljava/nio/file/FileVisitResult;",
				[]interface{}{visitor, javaPath, attrs})
		} else {
			// visitFile(Path, BasicFileAttributes)
			result = invokeVisitor(fsStack, visitor, "visitFile", "(Ljava/lang/Object;Ljava/nio/file/attribute/BasicFileAttributes;)Ljava/nio/file/FileVisitResult;",
				[]interface{}{visitor, javaPath, attrs})
		}

		if gerr, ok := result.(*ghelpers.GErrBlk); ok {
			return fmt.Errorf("java exception: %s", gerr.ErrMsg)
		}

		// Handle FileVisitResult
		var name string
		if resObj, ok := result.(*object.Object); ok && !object.IsNull(resObj) {
			// Check enum constant name
			if nameField, ok := resObj.FieldTable["name"]; ok {
				if nameStrObj, ok := nameField.Fvalue.(*object.Object); ok {
					name = object.GoStringFromStringObject(nameStrObj)
					switch name {
					case "TERMINATE":
						return filepath.SkipAll
					case "SKIP_SUBTREE":
						return filepath.SkipDir
					case "SKIP_SIBLINGS":
						// Go's WalkDir doesn't have a direct SKIP_SIBLINGS, but we can approximate
						return nil
					case "CONTINUE":
						// continue
					}
				}
			}
		}

		// postVisitDirectory
		if d != nil && d.IsDir() && name != "SKIP_SUBTREE" {
			// Note: filepath.WalkDir doesn't naturally support post-visit in the same callback,
			// but for a single directory entry that is a directory, we've already done preVisit.
			// True walkFileTree calls postVisit after ALL entries in the directory are visited.
			// This implementation is still simplified.
			_ = invokeVisitor(fsStack,
				visitor,
				"postVisitDirectory",
				"(Ljava/lang/Object;Ljava/io/IOException;)Ljava/nio/file/FileVisitResult;",
				[]interface{}{visitor, javaPath, object.Null})
		}

		return nil
	})

	// postVisitDirectory(Path, IOException) - simplified: called only if no walk error so far or if we want to be thorough.
	// filepath.WalkDir doesn't have a post-visit hook in the same way, but we can implement it by wrapping the traversal.
	// However, for a first implementation, this might be sufficient.

	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, err.Error())
	}

	return startPathObj
}
