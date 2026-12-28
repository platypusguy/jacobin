/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaNio

import (
	"bytes"
	"container/list"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"os/user"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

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
		ghelpers.GMeth{ParamSlots: 3, GFunction: filesCopyInputStreamToPath}
	ghelpers.MethodSignatures["java/nio/file/Files.copy(Ljava/nio/file/Path;Ljava/io/OutputStream;)J"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesCopyPathToOutputStream}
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
		ghelpers.GMeth{ParamSlots: 4, GFunction: filesFind, NeedsContext: true}

	// getAttribute / getFileAttributeView
	ghelpers.MethodSignatures["java/nio/file/Files.getAttribute(Ljava/nio/file/Path;Ljava/lang/String;[Ljava/nio/file/LinkOption;)Ljava/lang/Object;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: filesGetAttribute}
	ghelpers.MethodSignatures["java/nio/file/Files.getFileAttributeView(Ljava/nio/file/Path;Ljava/lang/Class;[Ljava/nio/file/LinkOption;)Ljava/nio/file/attribute/FileAttributeView;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: filesGetFileAttributeView}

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
		ghelpers.GMeth{ParamSlots: 1, GFunction: filesLines}
	ghelpers.MethodSignatures["java/nio/file/Files.lines(Ljava/nio/file/Path;Ljava/nio/charset/Charset;)Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesLinesCharset}

	// mismatch
	ghelpers.MethodSignatures["java/nio/file/Files.mismatch(Ljava/nio/file/Path;Ljava/nio/file/Path;)J"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesMismatch}

	// list
	ghelpers.MethodSignatures["java/nio/file/Files.list(Ljava/nio/file/Path;)Ljava/util/stream/Stream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: filesList}

	// move
	ghelpers.MethodSignatures["java/nio/file/Files.move(Ljava/nio/file/Path;Ljava/nio/file/Path;[Ljava/nio/file/CopyOption;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: filesMove}

	// newDirectoryStream
	ghelpers.MethodSignatures["java/nio/file/Files.newDirectoryStream(Ljava/nio/file/Path;)Ljava/nio/file/DirectoryStream;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: filesNewDirectoryStream}
	ghelpers.MethodSignatures["java/nio/file/Files.newDirectoryStream(Ljava/nio/file/Path;Ljava/lang/String;)Ljava/nio/file/DirectoryStream;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesNewDirectoryStreamGlob}
	ghelpers.MethodSignatures["java/nio/file/Files.newDirectoryStream(Ljava/nio/file/Path;Ljava/nio/file/DirectoryStream$Filter;)Ljava/nio/file/DirectoryStream;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesNewDirectoryStreamFilter, NeedsContext: true}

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
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesReadAllLinesCharset}
	ghelpers.MethodSignatures["java/nio/file/Files.readString(Ljava/nio/file/Path;)Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: filesReadString}
	ghelpers.MethodSignatures["java/nio/file/Files.readString(Ljava/nio/file/Path;Ljava/nio/charset/Charset;)Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesReadStringCharset}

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
		ghelpers.GMeth{ParamSlots: 4, GFunction: filesWriteStringCharset}

	// getFileStore
	ghelpers.MethodSignatures["java/nio/file/Files.getFileStore(Ljava/nio/file/Path;)Ljava/nio/file/FileStore;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: filesGetFileStore}

	// getLastModifiedTime
	ghelpers.MethodSignatures["java/nio/file/Files.getLastModifiedTime(Ljava/nio/file/Path;[Ljava/nio/file/LinkOption;)Ljava/nio/file/attribute/FileTime;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesGetLastModifiedTime}

	// getOwner
	ghelpers.MethodSignatures["java/nio/file/Files.getOwner(Ljava/nio/file/Path;[Ljava/nio/file/LinkOption;)Ljava/nio/file/attribute/UserPrincipal;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesGetOwner}

	// getPosixFilePermissions
	ghelpers.MethodSignatures["java/nio/file/Files.getPosixFilePermissions(Ljava/nio/file/Path;[Ljava/nio/file/LinkOption;)Ljava/util/Set;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesGetPosixFilePermissions}

	// isExecutable / isHidden / isReadable / isWritable
	ghelpers.MethodSignatures["java/nio/file/Files.isExecutable(Ljava/nio/file/Path;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: filesIsExecutable}
	ghelpers.MethodSignatures["java/nio/file/Files.isHidden(Ljava/nio/file/Path;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: filesIsHidden}
	ghelpers.MethodSignatures["java/nio/file/Files.isReadable(Ljava/nio/file/Path;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: filesIsReadable}
	ghelpers.MethodSignatures["java/nio/file/Files.isWritable(Ljava/nio/file/Path;)Z"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: filesIsWritable}

	// newBufferedReader / newBufferedWriter
	ghelpers.MethodSignatures["java/nio/file/Files.newBufferedReader(Ljava/nio/file/Path;)Ljava/io/BufferedReader;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: filesNewBufferedReader}
	ghelpers.MethodSignatures["java/nio/file/Files.newBufferedReader(Ljava/nio/file/Path;Ljava/nio/charset/Charset;)Ljava/io/BufferedReader;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesNewBufferedReaderCharset}
	ghelpers.MethodSignatures["java/nio/file/Files.newBufferedWriter(Ljava/nio/file/Path;[Ljava/nio/file/OpenOption;)Ljava/io/BufferedWriter;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesNewBufferedWriter}
	ghelpers.MethodSignatures["java/nio/file/Files.newBufferedWriter(Ljava/nio/file/Path;Ljava/nio/charset/Charset;[Ljava/nio/file/OpenOption;)Ljava/io/BufferedWriter;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: filesNewBufferedWriterCharset}

	// newByteChannel
	ghelpers.MethodSignatures["java/nio/file/Files.newByteChannel(Ljava/nio/file/Path;[Ljava/nio/file/OpenOption;)Ljava/nio/channels/SeekableByteChannel;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesNewByteChannelOptions}
	ghelpers.MethodSignatures["java/nio/file/Files.newByteChannel(Ljava/nio/file/Path;Ljava/util/Set;[Ljava/nio/file/attribute/FileAttribute;)Ljava/nio/channels/SeekableByteChannel;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: filesNewByteChannelSet}

	// probeContentType
	ghelpers.MethodSignatures["java/nio/file/Files.probeContentType(Ljava/nio/file/Path;)Ljava/lang/String;"] =
		ghelpers.GMeth{ParamSlots: 1, GFunction: filesProbeContentType}

	// readAttributes
	ghelpers.MethodSignatures["java/nio/file/Files.readAttributes(Ljava/nio/file/Path;Ljava/lang/Class;[Ljava/nio/file/LinkOption;)Ljava/nio/file/attribute/BasicFileAttributes;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: filesReadAttributesClass}
	ghelpers.MethodSignatures["java/nio/file/Files.readAttributes(Ljava/nio/file/Path;Ljava/lang/String;[Ljava/nio/file/LinkOption;)Ljava/util/Map;"] =
		ghelpers.GMeth{ParamSlots: 3, GFunction: filesReadAttributesMap}

	// setAttribute
	ghelpers.MethodSignatures["java/nio/file/Files.setAttribute(Ljava/nio/file/Path;Ljava/lang/String;Ljava/lang/Object;[Ljava/nio/file/LinkOption;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 4, GFunction: filesSetAttribute}

	// setLastModifiedTime
	ghelpers.MethodSignatures["java/nio/file/Files.setLastModifiedTime(Ljava/nio/file/Path;Ljava/nio/file/attribute/FileTime;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesSetLastModifiedTime}

	// setOwner
	ghelpers.MethodSignatures["java/nio/file/Files.setOwner(Ljava/nio/file/Path;Ljava/nio/file/attribute/UserPrincipal;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesSetOwner}

	// setPosixFilePermissions
	ghelpers.MethodSignatures["java/nio/file/Files.setPosixFilePermissions(Ljava/nio/file/Path;Ljava/util/Set;)Ljava/nio/file/Path;"] =
		ghelpers.GMeth{ParamSlots: 2, GFunction: filesSetPosixFilePermissions}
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
	// Represent as java.util.List of String[] as used elsewhere (see newStringIterator)
	arr := object.StringObjectArrayFromGoStringArray(lines)
	listObj := object.MakePrimitiveObject("java/util/List", types.Array+types.StringClassName, arr)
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

// =========================================================================
// Shared Helpers for Additional java.nio.file.Files Methods
// =========================================================================

func extractEnumOrOptionNames(arg interface{}) []string {
	if arg == nil || object.IsNull(arg) {
		return nil
	}
	var names []string
	extractOne := func(item interface{}) {
		obj, ok := item.(*object.Object)
		if !ok || obj == nil || object.IsNull(obj) {
			return
		}
		if object.IsStringObject(obj) {
			names = append(names, object.GoStringFromStringObject(obj))
			return
		}
		if obj.FieldTable != nil {
			if fld, exists := obj.FieldTable["name"]; exists && fld.Fvalue != nil {
				if sObj, ok := fld.Fvalue.(*object.Object); ok && sObj != nil && object.IsStringObject(sObj) {
					names = append(names, object.GoStringFromStringObject(sObj))
					return
				}
				if s, ok := fld.Fvalue.(string); ok {
					names = append(names, s)
					return
				}
			}
		}
	}

	switch v := arg.(type) {
	case []*object.Object:
		for _, el := range v {
			extractOne(el)
		}
	case *object.Object:
		if v.FieldTable == nil {
			return nil
		}
		// Array object
		if fld, exists := v.FieldTable["value"]; exists && fld.Fvalue != nil {
			if arr, ok := fld.Fvalue.([]*object.Object); ok {
				for _, el := range arr {
					extractOne(el)
				}
				return names
			}
		}
		// HashSet / Map-backed Set
		if fld, exists := v.FieldTable["map"]; exists && fld.Fvalue != nil {
			if hm, ok := fld.Fvalue.(types.DefHashMap); ok {
				for k, val := range hm {
					before := len(names)
					extractOne(val)
					if s, ok := k.(string); ok && len(names) == before {
						names = append(names, s)
					}
				}
				return names
			}
		}
		// Direct entries slice
		if fld, exists := v.FieldTable["entries"]; exists && fld.Fvalue != nil {
			if arr, ok := fld.Fvalue.([]*object.Object); ok {
				for _, el := range arr {
					extractOne(el)
				}
				return names
			}
		}
	}
	return names
}

func hasNoFollowLinks(optionsArg interface{}) bool {
	for _, name := range extractEnumOrOptionNames(optionsArg) {
		if name == "NOFOLLOW_LINKS" {
			return true
		}
	}
	return false
}

func statWithLinkOptions(path string, optionsArg interface{}) (fs.FileInfo, error) {
	if hasNoFollowLinks(optionsArg) {
		return os.Lstat(path)
	}
	return os.Stat(path)
}

func openFlagsFromOptions(optionsArg interface{}, defaultWrite bool) int {
	opts := extractEnumOrOptionNames(optionsArg)
	if len(opts) == 0 {
		if defaultWrite {
			return os.O_CREATE | os.O_TRUNC | os.O_WRONLY
		}
		return os.O_RDONLY
	}
	hasRead := false
	hasWrite := false
	hasAppend := false
	hasCreate := false
	hasCreateNew := false
	hasTrunc := false
	for _, o := range opts {
		switch o {
		case "READ":
			hasRead = true
		case "WRITE":
			hasWrite = true
		case "APPEND":
			hasAppend = true
			hasWrite = true
		case "CREATE":
			hasCreate = true
		case "CREATE_NEW":
			hasCreateNew = true
			hasCreate = true
		case "TRUNCATE_EXISTING":
			hasTrunc = true
		}
	}
	flags := 0
	switch {
	case hasRead && hasWrite:
		flags = os.O_RDWR
	case hasWrite:
		flags = os.O_WRONLY
	case hasRead:
		flags = os.O_RDONLY
	default:
		if defaultWrite {
			flags = os.O_WRONLY
		} else {
			flags = os.O_RDONLY
		}
	}
	if hasAppend {
		flags |= os.O_APPEND
	}
	if hasCreate {
		flags |= os.O_CREATE
	}
	if hasCreateNew {
		flags |= os.O_EXCL
	}
	if hasTrunc {
		flags |= os.O_TRUNC
	}
	return flags
}

func validateFilesCharsetParam(csParam interface{}, funcName string) (*object.Object, string, *ghelpers.GErrBlk) {
	if csParam == nil || object.IsNull(csParam) {
		return nil, "", ghelpers.GetGErrBlk(excNames.NullPointerException, funcName+": Charset is null")
	}
	csObj, ok := csParam.(*object.Object)
	if !ok {
		return nil, "", ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("%s: expected Charset object, observed %T", funcName, csParam))
	}
	name, ok := ghelpers.ExtractCharsetName(csObj)
	if !ok {
		name = "UTF-8"
	}
	canon, ok := ghelpers.CanonicalCharsetName(name)
	if !ok {
		return nil, "", ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("%s: unsupported charset %q", funcName, name))
	}
	return csObj, canon, nil
}

func makeJavaStreamFromObjects(elems []*object.Object) *object.Object {
	if gm, exists := ghelpers.MethodSignatures["java/util/stream/Stream.of([Ljava/lang/Object;)Ljava/util/stream/Stream;"]; exists && gm.GFunction != nil {
		arrObj := object.MakeArrayFromRawArray(elems)
		res := gm.GFunction([]any{arrObj})
		if sObj, ok := res.(*object.Object); ok && sObj != nil && !object.IsNull(sObj) {
			return sObj
		}
	}
	cls := "java/util/stream/Stream"
	streamObj := object.MakeEmptyObjectWithClassName(&cls)
	ifaceElems := make([]interface{}, len(elems))
	for i, e := range elems {
		ifaceElems[i] = e
	}
	streamObj.FieldTable["elements"] = object.Field{Ftype: types.Ref, Fvalue: ifaceElems}
	streamObj.FieldTable["parallel"] = object.Field{Ftype: types.Int, Fvalue: types.JavaBoolFalse}
	streamObj.FieldTable["closed"] = object.Field{Ftype: types.Int, Fvalue: types.JavaBoolFalse}
	return streamObj
}

func splitDecodedLines(text string) []string {
	if len(text) == 0 {
		return nil
	}
	var lines []string
	start := 0
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			line := text[start:i]
			if len(line) > 0 && line[len(line)-1] == '\r' {
				line = line[:len(line)-1]
			}
			lines = append(lines, line)
			start = i + 1
		}
	}
	if start < len(text) {
		line := text[start:]
		if len(line) > 0 && line[len(line)-1] == '\r' {
			line = line[:len(line)-1]
		}
		lines = append(lines, line)
	}
	return lines
}

func charSequenceArgToGoString(arg interface{}, funcName string) (string, *ghelpers.GErrBlk) {
	if arg == nil || object.IsNull(arg) {
		return "", ghelpers.GetGErrBlk(excNames.NullPointerException, funcName+": CharSequence is null")
	}
	obj, ok := arg.(*object.Object)
	if !ok {
		return "", ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("%s: expected CharSequence object, observed %T", funcName, arg))
	}
	if object.IsStringObject(obj) {
		return object.GoStringFromStringObject(obj), nil
	}
	if obj.KlassName != 0 && obj.KlassName != types.InvalidStringIndex {
		if clsPtr := stringPool.GetStringPointer(obj.KlassName); clsPtr != nil {
			if gm, exists := ghelpers.MethodSignatures[*clsPtr+".toString()Ljava/lang/String;"]; exists && gm.GFunction != nil {
				res := gm.GFunction([]any{obj})
				if geb, isErr := res.(*ghelpers.GErrBlk); isErr {
					return "", geb
				}
				if sObj, ok := res.(*object.Object); ok && sObj != nil && !object.IsNull(sObj) && object.IsStringObject(sObj) {
					return object.GoStringFromStringObject(sObj), nil
				}
			}
		}
	}
	if obj.FieldTable != nil {
		if fld, exists := obj.FieldTable["value"]; exists && fld.Fvalue != nil {
			switch v := fld.Fvalue.(type) {
			case []byte:
				return string(v), nil
			case []types.JavaByte:
				return object.GoStringFromJavaByteArray(v), nil
			}
		}
		if hbFld, hasHB := obj.FieldTable["hb"]; hasHB {
			pos, okPos := ghelpers.GetInt64Val(obj.FieldTable["position"].Fvalue)
			lim, okLim := ghelpers.GetInt64Val(obj.FieldTable["limit"].Fvalue)
			off, _ := ghelpers.GetInt64Val(obj.FieldTable["offset"].Fvalue)
			if okPos && okLim && lim >= pos {
				var backing []int64
				switch v := hbFld.Fvalue.(type) {
				case *object.Object:
					backing, _ = v.FieldTable["value"].Fvalue.([]int64)
				case []int64:
					backing = v
				}
				if backing != nil && off+lim <= int64(len(backing)) {
					u16 := make([]uint16, lim-pos)
					for i := int64(0); i < lim-pos; i++ {
						u16[i] = uint16(backing[off+pos+i])
					}
					return string(utf16.Decode(u16)), nil
				}
			}
		}
	}
	return object.StringifyAnythingGo(obj), nil
}

func invokeJavaBoolCallback(fsStack *list.List, target *object.Object, methodName, methodType string, params []interface{}) (bool, *ghelpers.GErrBlk) {
	if target == nil || object.IsNull(target) {
		return false, ghelpers.GetGErrBlk(excNames.NullPointerException, methodName+": target is null")
	}
	if target.KlassName != 0 && target.KlassName != types.InvalidStringIndex {
		if clsPtr := stringPool.GetStringPointer(target.KlassName); clsPtr != nil {
			currClass := *clsPtr
			for currClass != "" {
				specificFQN := currClass + "." + methodName + methodType
				if gm, ok := ghelpers.MethodSignatures[specificFQN]; ok && gm.GFunction != nil {
					callParams := params
					if gm.NeedsContext {
						callParams = append([]interface{}{fsStack}, params...)
					}
					res := gm.GFunction(callParams)
					if geb, isErr := res.(*ghelpers.GErrBlk); isErr {
						return false, geb
					}
					v, ok := ghelpers.GetInt64Val(res)
					return ok && v != 0, nil
				}

				mtEntry := classloader.GetMtableEntry(specificFQN)
				if mtEntry.Meth == nil {
					mtEntry, _ = classloader.FetchMethodAndCP(currClass, methodName, methodType)
				}
				if mtEntry.Meth != nil {
					if mtEntry.MType == 'G' {
						gm := mtEntry.Meth.(ghelpers.GMeth)
						callParams := params
						if gm.NeedsContext {
							callParams = append([]interface{}{fsStack}, params...)
						}
						res := gm.GFunction(callParams)
						if geb, isErr := res.(*ghelpers.GErrBlk); isErr {
							return false, geb
						}
						v, ok := ghelpers.GetInt64Val(res)
						return ok && v != 0, nil
					}
					if mtEntry.MType == 'J' {
						global := globals.GetGlobalRef()
						if global == nil || global.FuncRunJavaFromG == nil || fsStack == nil || fsStack.Front() == nil {
							return false, nil
						}
						callerFrame, ok := fsStack.Front().Value.(*frames.Frame)
						if !ok || callerFrame == nil {
							return false, nil
						}
						callerTOS := callerFrame.TOS
						global.FuncRunJavaFromG(fsStack, currClass, methodName, methodType, params...)
						front := fsStack.Front()
						if front == nil {
							return false, nil
						}
						fr, ok := front.Value.(*frames.Frame)
						if !ok || fr == nil || fr != callerFrame || fr.TOS <= callerTOS || fr.TOS < 0 || fr.TOS >= len(fr.OpStack) {
							return false, nil
						}
						res := fr.OpStack[fr.TOS]
						fr.TOS--
						return res.Cat == frames.OpInt && res.Int != 0, nil
					}
				}

				klass := classloader.MethAreaFetch(currClass)
				if klass == nil || klass.Data == nil || klass.Data.SuperclassIndex == types.InvalidStringIndex {
					break
				}
				currClass = *stringPool.GetStringPointer(klass.Data.SuperclassIndex)
			}
		}
	}
	return false, ghelpers.GetGErrBlk(excNames.NoSuchMethodException, "invokeJavaBoolCallback: method not found: "+methodName+methodType)
}

func makeDirectoryStreamObj(entries []*object.Object) *object.Object {
	cls := "java/nio/file/DirectoryStream"
	dsObj := object.MakeEmptyObjectWithClassName(&cls)
	dsObj.FieldTable["entries"] = object.Field{Ftype: types.Ref, Fvalue: entries}
	dsObj.FieldTable["value"] = object.Field{Ftype: types.RefArray, Fvalue: entries}
	dsObj.FieldTable["closed"] = object.Field{Ftype: types.Bool, Fvalue: types.JavaBoolFalse}
	return dsObj
}

// expandBraceGlob expands simple Java glob brace groups like "*.{txt,go}" into patterns.
func expandBraceGlob(pattern string) ([]string, error) {
	openIdx := strings.IndexByte(pattern, '{')
	if openIdx == -1 {
		if strings.IndexByte(pattern, '}') != -1 {
			return nil, fmt.Errorf("unmatched '}'")
		}
		return []string{pattern}, nil
	}
	closeIdx := strings.IndexByte(pattern[openIdx+1:], '}')
	if closeIdx == -1 {
		return nil, fmt.Errorf("unclosed '{'")
	}
	closeIdx += openIdx + 1
	prefix := pattern[:openIdx]
	suffix := pattern[closeIdx+1:]
	alts := strings.Split(pattern[openIdx+1:closeIdx], ",")
	var result []string
	for _, alt := range alts {
		expanded, err := expandBraceGlob(prefix + alt + suffix)
		if err != nil {
			return nil, err
		}
		result = append(result, expanded...)
	}
	return result, nil
}

func matchJavaGlob(pattern, name string) (bool, error) {
	patterns, err := expandBraceGlob(pattern)
	if err != nil {
		return false, err
	}
	for _, pat := range patterns {
		matched, matchErr := filepath.Match(pat, name)
		if matchErr != nil {
			return false, matchErr
		}
		if matched {
			return true, nil
		}
	}
	return false, nil
}

// =========================================================================
// Copy (InputStream -> Path, Path -> OutputStream)
// =========================================================================

// "java/nio/file/Files.copy(Ljava/io/InputStream;Ljava/nio/file/Path;[Ljava/nio/file/CopyOption;)J"
func filesCopyInputStreamToPath(params []interface{}) interface{} {
	if len(params) < 2 || params[0] == nil || object.IsNull(params[0]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.copy: InputStream is null")
	}
	inObj, ok := params[0].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Files.copy: InputStream is not an object")
	}
	targetPath, gerr := pathToGoString(params[1])
	if gerr != nil {
		return gerr
	}

	replaceExisting := false
	if len(params) > 2 {
		for _, opt := range extractEnumOrOptionNames(params[2]) {
			if opt == "REPLACE_EXISTING" {
				replaceExisting = true
			}
		}
	}

	flags := os.O_CREATE | os.O_WRONLY
	if replaceExisting {
		flags |= os.O_TRUNC
	} else {
		flags |= os.O_EXCL
	}

	outFile, err := os.OpenFile(targetPath, flags, 0o666)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.copy: %s", err.Error()))
	}
	defer func() { _ = outFile.Close() }()

	// Direct io.Reader from FileHandle or value field
	if inObj.FieldTable != nil {
		for _, fieldName := range []string{ghelpers.FileHandle, "value"} {
			if fld, exists := inObj.FieldTable[fieldName]; exists && fld.Fvalue != nil {
				if r, ok := fld.Fvalue.(io.Reader); ok {
					n, copyErr := io.Copy(outFile, r)
					if copyErr != nil {
						return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.copy: %s", copyErr.Error()))
					}
					return n
				}
			}
		}
	}

	// Fallback: invoke registered read([BII)I or read()I on InputStream
	var readBufFn func([]any) any
	var readOneFn func([]any) any
	if inObj.KlassName != 0 && inObj.KlassName != types.InvalidStringIndex {
		if clsPtr := stringPool.GetStringPointer(inObj.KlassName); clsPtr != nil {
			if gm, exists := ghelpers.MethodSignatures[*clsPtr+".read([BII)I"]; exists {
				readBufFn = gm.GFunction
			}
			if gm, exists := ghelpers.MethodSignatures[*clsPtr+".read()I"]; exists {
				readOneFn = gm.GFunction
			}
		}
	}

	var total int64
	if readBufFn != nil {
		jba := make([]types.JavaByte, 8192)
		bufObj := object.MakePrimitiveObject("[B", types.JavaByteArray, jba)
		for {
			res := readBufFn([]any{inObj, bufObj, int64(0), int64(len(jba))})
			if geb, isErr := res.(*ghelpers.GErrBlk); isErr {
				return geb
			}
			n, ok := ghelpers.GetInt64Val(res)
			if !ok || n < 0 {
				break
			}
			if n == 0 {
				continue
			}
			raw := object.GoByteArrayFromJavaByteArray(bufObj.FieldTable["value"].Fvalue.([]types.JavaByte)[:n])
			wn, wErr := outFile.Write(raw)
			total += int64(wn)
			if wErr != nil {
				return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.copy: %s", wErr.Error()))
			}
		}
		return total
	}
	if readOneFn != nil {
		var b [1]byte
		for {
			res := readOneFn([]any{inObj})
			if geb, isErr := res.(*ghelpers.GErrBlk); isErr {
				return geb
			}
			v, ok := ghelpers.GetInt64Val(res)
			if !ok || v < 0 {
				break
			}
			b[0] = byte(v)
			wn, wErr := outFile.Write(b[:])
			total += int64(wn)
			if wErr != nil {
				return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.copy: %s", wErr.Error()))
			}
		}
		return total
	}

	return ghelpers.GetGErrBlk(excNames.IOException, "Files.copy: unsupported InputStream")
}

// "java/nio/file/Files.copy(Ljava/nio/file/Path;Ljava/io/OutputStream;)J"
func filesCopyPathToOutputStream(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.copy: missing arguments")
	}
	srcPath, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.copy: OutputStream is null")
	}
	outObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Files.copy: OutputStream is not an object")
	}

	inFile, err := os.Open(srcPath)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.copy: %s", err.Error()))
	}
	defer func() { _ = inFile.Close() }()

	if w, ok := ghelpers.ResolveStreamWriter(outObj, 0, false); ok {
		n, copyErr := io.Copy(w, inFile)
		if copyErr != nil {
			return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.copy: %s", copyErr.Error()))
		}
		return n
	}

	// Fallback: registered write([BII)V
	var writeFn func([]any) any
	if outObj.KlassName != 0 && outObj.KlassName != types.InvalidStringIndex {
		if clsPtr := stringPool.GetStringPointer(outObj.KlassName); clsPtr != nil {
			if gm, exists := ghelpers.MethodSignatures[*clsPtr+".write([BII)V"]; exists {
				writeFn = gm.GFunction
			}
		}
	}
	if writeFn == nil {
		return ghelpers.GetGErrBlk(excNames.IOException, "Files.copy: unsupported OutputStream")
	}

	buf := make([]byte, 8192)
	var total int64
	for {
		n, rErr := inFile.Read(buf)
		if n > 0 {
			jba := object.JavaByteArrayFromGoByteArray(buf[:n])
			res := writeFn([]any{outObj, object.MakeArrayFromRawArray(jba), int64(0), int64(n)})
			if geb, isErr := res.(*ghelpers.GErrBlk); isErr {
				return geb
			}
			total += int64(n)
		}
		if rErr == io.EOF {
			break
		}
		if rErr != nil {
			return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.copy: %s", rErr.Error()))
		}
	}
	return total
}

// =========================================================================
// Streams: lines, list, find, newDirectoryStream
// =========================================================================

// "java/nio/file/Files.lines(Ljava/nio/file/Path;)Ljava/util/stream/Stream;"
func filesLines(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.lines: %s", err.Error()))
	}
	lines := splitDecodedLines(string(data))
	objs := make([]*object.Object, len(lines))
	for i, l := range lines {
		objs[i] = object.StringObjectFromGoString(l)
	}
	return makeJavaStreamFromObjects(objs)
}

// "java/nio/file/Files.lines(Ljava/nio/file/Path;Ljava/nio/charset/Charset;)Ljava/util/stream/Stream;"
func filesLinesCharset(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.lines: missing arguments")
	}
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	_, canonical, errBlk := validateFilesCharsetParam(params[1], "Files.lines")
	if errBlk != nil {
		return errBlk
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.lines: %s", err.Error()))
	}
	decoded, ok := ghelpers.DecodeBytesWithCharset(data, canonical)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.lines: unsupported charset %q", canonical))
	}
	lines := splitDecodedLines(decoded)
	objs := make([]*object.Object, len(lines))
	for i, l := range lines {
		objs[i] = object.StringObjectFromGoString(l)
	}
	return makeJavaStreamFromObjects(objs)
}

// "java/nio/file/Files.list(Ljava/nio/file/Path;)Ljava/util/stream/Stream;"
func filesList(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	entries, err := os.ReadDir(p)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.list: %s", err.Error()))
	}
	objs := make([]*object.Object, len(entries))
	for i, e := range entries {
		objs[i] = newPath(filepath.Join(p, e.Name()))
	}
	return makeJavaStreamFromObjects(objs)
}

// "java/nio/file/Files.find(Ljava/nio/file/Path;ILjava/util/function/BiPredicate;[Ljava/nio/file/FileVisitOption;)Ljava/util/stream/Stream;"
func filesFind(params []interface{}) interface{} {
	var fsStack *list.List
	realParams := params
	if len(params) > 0 {
		if l, ok := params[0].(*list.List); ok {
			fsStack = l
			realParams = params[1:]
		}
	}
	if len(realParams) < 3 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Files.find: missing arguments")
	}
	startStr, gerr := pathToGoString(realParams[0])
	if gerr != nil {
		return gerr
	}
	maxDepth, ok := ghelpers.GetInt64Val(realParams[1])
	if !ok || maxDepth < 0 {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Files.find: maxDepth must be non-negative")
	}
	if realParams[2] == nil || object.IsNull(realParams[2]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.find: matcher is null")
	}
	matcher, ok := realParams[2].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Files.find: matcher is not an object")
	}

	absStart, _ := filepath.Abs(startStr)
	rootDepth := len(getPathParts(absStart))

	var matched []*object.Object
	var callbackErr *ghelpers.GErrBlk

	walkErr := filepath.WalkDir(startStr, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		absPath, _ := filepath.Abs(path)
		depth := int64(len(getPathParts(absPath)) - rootDepth)
		if depth > maxDepth {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		info, infoErr := d.Info()
		if infoErr != nil {
			return infoErr
		}
		javaPath := newPath(path)
		attrs := newBasicFileAttributes(info)
		okMatch, errBlk := invokeJavaBoolCallback(fsStack, matcher, "test", "(Ljava/lang/Object;Ljava/lang/Object;)Z", []interface{}{matcher, javaPath, attrs})
		if errBlk != nil {
			callbackErr = errBlk
			return filepath.SkipAll
		}
		if okMatch {
			matched = append(matched, javaPath)
		}
		if depth == maxDepth && d.IsDir() {
			return filepath.SkipDir
		}
		return nil
	})
	if callbackErr != nil {
		return callbackErr
	}
	if walkErr != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.find: %s", walkErr.Error()))
	}
	return makeJavaStreamFromObjects(matched)
}

// "java/nio/file/Files.newDirectoryStream(Ljava/nio/file/Path;)Ljava/nio/file/DirectoryStream;"
func filesNewDirectoryStream(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	entries, err := os.ReadDir(p)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.newDirectoryStream: %s", err.Error()))
	}
	objs := make([]*object.Object, len(entries))
	for i, e := range entries {
		objs[i] = newPath(filepath.Join(p, e.Name()))
	}
	return makeDirectoryStreamObj(objs)
}

// "java/nio/file/Files.newDirectoryStream(Ljava/nio/file/Path;Ljava/lang/String;)Ljava/nio/file/DirectoryStream;"
func filesNewDirectoryStreamGlob(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.newDirectoryStream: missing arguments")
	}
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.newDirectoryStream: glob is null")
	}
	globObj, ok := params[1].(*object.Object)
	if !ok || !object.IsStringObject(globObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Files.newDirectoryStream: glob is not a String")
	}
	glob := object.GoStringFromStringObject(globObj)

	// Validate glob syntax upfront
	if _, err := matchJavaGlob(glob, ""); err != nil {
		return ghelpers.GetGErrBlk(excNames.PatternSyntaxException, fmt.Sprintf("Files.newDirectoryStream: invalid glob %q: %s", glob, err.Error()))
	}

	entries, err := os.ReadDir(p)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.newDirectoryStream: %s", err.Error()))
	}
	var objs []*object.Object
	for _, e := range entries {
		matched, err := matchJavaGlob(glob, e.Name())
		if err != nil {
			return ghelpers.GetGErrBlk(excNames.PatternSyntaxException, fmt.Sprintf("Files.newDirectoryStream: invalid glob %q: %s", glob, err.Error()))
		}
		if matched {
			objs = append(objs, newPath(filepath.Join(p, e.Name())))
		}
	}
	return makeDirectoryStreamObj(objs)
}

// "java/nio/file/Files.newDirectoryStream(Ljava/nio/file/Path;Ljava/nio/file/DirectoryStream$Filter;)Ljava/nio/file/DirectoryStream;"
func filesNewDirectoryStreamFilter(params []interface{}) interface{} {
	var fsStack *list.List
	realParams := params
	if len(params) > 0 {
		if l, ok := params[0].(*list.List); ok {
			fsStack = l
			realParams = params[1:]
		}
	}
	if len(realParams) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.newDirectoryStream: missing arguments")
	}
	p, gerr := pathToGoString(realParams[0])
	if gerr != nil {
		return gerr
	}
	if realParams[1] == nil || object.IsNull(realParams[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.newDirectoryStream: filter is null")
	}
	filterObj, ok := realParams[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Files.newDirectoryStream: filter is not an object")
	}

	entries, err := os.ReadDir(p)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.newDirectoryStream: %s", err.Error()))
	}
	var objs []*object.Object
	for _, e := range entries {
		entryPath := newPath(filepath.Join(p, e.Name()))
		accepted, errBlk := invokeJavaBoolCallback(fsStack, filterObj, "accept", "(Ljava/lang/Object;)Z", []interface{}{filterObj, entryPath})
		if errBlk != nil {
			return errBlk
		}
		if accepted {
			objs = append(objs, entryPath)
		}
	}
	return makeDirectoryStreamObj(objs)
}

// =========================================================================
// Mismatch
// =========================================================================

// "java/nio/file/Files.mismatch(Ljava/nio/file/Path;Ljava/nio/file/Path;)J"
func filesMismatch(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.mismatch: missing arguments")
	}
	p1, g1 := pathToGoString(params[0])
	if g1 != nil {
		return g1
	}
	p2, g2 := pathToGoString(params[1])
	if g2 != nil {
		return g2
	}

	fi1, err1 := os.Stat(p1)
	if err1 != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.mismatch: %s", err1.Error()))
	}
	fi2, err2 := os.Stat(p2)
	if err2 != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.mismatch: %s", err2.Error()))
	}
	if os.SameFile(fi1, fi2) {
		return int64(-1)
	}

	f1, err := os.Open(p1)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.mismatch: %s", err.Error()))
	}
	defer func() { _ = f1.Close() }()

	f2, err := os.Open(p2)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.mismatch: %s", err.Error()))
	}
	defer func() { _ = f2.Close() }()

	buf1 := make([]byte, 8192)
	buf2 := make([]byte, 8192)
	var offset int64
	for {
		n1, err1 := io.ReadFull(f1, buf1)
		if err1 != nil && err1 != io.EOF && err1 != io.ErrUnexpectedEOF {
			return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.mismatch: %s", err1.Error()))
		}
		n2, err2 := io.ReadFull(f2, buf2)
		if err2 != nil && err2 != io.EOF && err2 != io.ErrUnexpectedEOF {
			return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.mismatch: %s", err2.Error()))
		}
		minN := n1
		if n2 < minN {
			minN = n2
		}
		if !bytes.Equal(buf1[:minN], buf2[:minN]) {
			for i := 0; i < minN; i++ {
				if buf1[i] != buf2[i] {
					return offset + int64(i)
				}
			}
		}
		if n1 != n2 {
			return offset + int64(minN)
		}
		offset += int64(minN)
		if n1 == 0 {
			return int64(-1)
		}
	}
}

// =========================================================================
// Charset-aware Read / Write
// =========================================================================

// "java/nio/file/Files.readAllLines(Ljava/nio/file/Path;Ljava/nio/charset/Charset;)Ljava/util/List;"
func filesReadAllLinesCharset(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.readAllLines: missing arguments")
	}
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	_, canonical, errBlk := validateFilesCharsetParam(params[1], "Files.readAllLines")
	if errBlk != nil {
		return errBlk
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.readAllLines: %s", err.Error()))
	}
	decoded, ok := ghelpers.DecodeBytesWithCharset(data, canonical)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.readAllLines: unsupported charset %q", canonical))
	}
	lines := splitDecodedLines(decoded)
	arr := object.StringObjectArrayFromGoStringArray(lines)
	return object.MakePrimitiveObject("java/util/List", types.Array+types.StringClassName, arr)
}

// "java/nio/file/Files.readString(Ljava/nio/file/Path;Ljava/nio/charset/Charset;)Ljava/lang/String;"
func filesReadStringCharset(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.readString: missing arguments")
	}
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	_, canonical, errBlk := validateFilesCharsetParam(params[1], "Files.readString")
	if errBlk != nil {
		return errBlk
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.readString: %s", err.Error()))
	}
	decoded, ok := ghelpers.DecodeBytesWithCharset(data, canonical)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.readString: unsupported charset %q", canonical))
	}
	return object.StringObjectFromGoString(decoded)
}

// "java/nio/file/Files.writeString(Ljava/nio/file/Path;Ljava/lang/CharSequence;Ljava/nio/charset/Charset;[Ljava/nio/file/OpenOption;)Ljava/nio/file/Path;"
func filesWriteStringCharset(params []interface{}) interface{} {
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.writeString: missing arguments")
	}
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	text, errBlk := charSequenceArgToGoString(params[1], "Files.writeString")
	if errBlk != nil {
		return errBlk
	}
	_, canonical, errBlk := validateFilesCharsetParam(params[2], "Files.writeString")
	if errBlk != nil {
		return errBlk
	}
	encoded, ok := ghelpers.EncodeStringWithCharset(text, canonical)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.writeString: unsupported charset %q", canonical))
	}
	var optionsArg interface{}
	if len(params) > 3 {
		optionsArg = params[3]
	}
	flags := openFlagsFromOptions(optionsArg, true)
	f, err := os.OpenFile(p, flags, 0o666)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.writeString: %s", err.Error()))
	}
	_, wErr := f.Write(encoded)
	cErr := f.Close()
	if wErr != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.writeString: %s", wErr.Error()))
	}
	if cErr != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.writeString: %s", cErr.Error()))
	}
	return newPath(p)
}

// =========================================================================
// BufferedReader / BufferedWriter / SeekableByteChannel
// =========================================================================

func newBufferedReaderForFile(path string, fh *os.File, csObj *object.Object, canonical string) *object.Object {
	cls := "java/io/BufferedReader"
	brObj := object.MakeEmptyObjectWithClassName(&cls)
	brObj.FieldTable[ghelpers.FilePath] = object.Field{Ftype: types.JavaByteArray, Fvalue: object.JavaByteArrayFromGoString(path)}
	brObj.FieldTable[ghelpers.FileHandle] = object.Field{Ftype: ghelpers.FileHandle, Fvalue: fh}
	if csObj != nil {
		brObj.FieldTable["charset"] = object.Field{Ftype: "Ljava/nio/charset/Charset;", Fvalue: csObj}
	}
	brObj.FieldTable["$charsetName"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(canonical)}
	return brObj
}

// "java/nio/file/Files.newBufferedReader(Ljava/nio/file/Path;)Ljava/io/BufferedReader;"
func filesNewBufferedReader(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	fh, err := os.Open(p)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.newBufferedReader: %s", err.Error()))
	}
	return newBufferedReaderForFile(p, fh, nil, "UTF-8")
}

// "java/nio/file/Files.newBufferedReader(Ljava/nio/file/Path;Ljava/nio/charset/Charset;)Ljava/io/BufferedReader;"
func filesNewBufferedReaderCharset(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.newBufferedReader: missing arguments")
	}
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	csObj, canonical, errBlk := validateFilesCharsetParam(params[1], "Files.newBufferedReader")
	if errBlk != nil {
		return errBlk
	}
	fh, err := os.Open(p)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.newBufferedReader: %s", err.Error()))
	}
	return newBufferedReaderForFile(p, fh, csObj, canonical)
}

func newBufferedWriterForFile(path string, fh *os.File, csObj *object.Object, canonical string) *object.Object {
	cls := "java/io/BufferedWriter"
	bwObj := object.MakeEmptyObjectWithClassName(&cls)
	bwObj.FieldTable[ghelpers.FilePath] = object.Field{Ftype: types.JavaByteArray, Fvalue: object.JavaByteArrayFromGoString(path)}
	bwObj.FieldTable[ghelpers.FileHandle] = object.Field{Ftype: ghelpers.FileHandle, Fvalue: fh}
	if csObj != nil {
		bwObj.FieldTable["charset"] = object.Field{Ftype: "Ljava/nio/charset/Charset;", Fvalue: csObj}
	}
	bwObj.FieldTable["$charsetName"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(canonical)}
	return bwObj
}

// "java/nio/file/Files.newBufferedWriter(Ljava/nio/file/Path;[Ljava/nio/file/OpenOption;)Ljava/io/BufferedWriter;"
func filesNewBufferedWriter(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	var optionsArg interface{}
	if len(params) > 1 {
		optionsArg = params[1]
	}
	flags := openFlagsFromOptions(optionsArg, true)
	fh, err := os.OpenFile(p, flags, 0o666)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.newBufferedWriter: %s", err.Error()))
	}
	return newBufferedWriterForFile(p, fh, nil, "UTF-8")
}

// "java/nio/file/Files.newBufferedWriter(Ljava/nio/file/Path;Ljava/nio/charset/Charset;[Ljava/nio/file/OpenOption;)Ljava/io/BufferedWriter;"
func filesNewBufferedWriterCharset(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.newBufferedWriter: missing arguments")
	}
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	csObj, canonical, errBlk := validateFilesCharsetParam(params[1], "Files.newBufferedWriter")
	if errBlk != nil {
		return errBlk
	}
	var optionsArg interface{}
	if len(params) > 2 {
		optionsArg = params[2]
	}
	flags := openFlagsFromOptions(optionsArg, true)
	fh, err := os.OpenFile(p, flags, 0o666)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.newBufferedWriter: %s", err.Error()))
	}
	return newBufferedWriterForFile(p, fh, csObj, canonical)
}

func makeByteChannelObj(path string, fh *os.File) *object.Object {
	cls := "java/nio/channels/SeekableByteChannel"
	chObj := object.MakeEmptyObjectWithClassName(&cls)
	chObj.FieldTable[ghelpers.FilePath] = object.Field{Ftype: types.JavaByteArray, Fvalue: object.JavaByteArrayFromGoString(path)}
	chObj.FieldTable[ghelpers.FileHandle] = object.Field{Ftype: ghelpers.FileHandle, Fvalue: fh}
	chObj.FieldTable["open"] = object.Field{Ftype: types.Bool, Fvalue: types.JavaBoolTrue}
	return chObj
}

// "java/nio/file/Files.newByteChannel(Ljava/nio/file/Path;[Ljava/nio/file/OpenOption;)Ljava/nio/channels/SeekableByteChannel;"
func filesNewByteChannelOptions(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	var optionsArg interface{}
	if len(params) > 1 {
		optionsArg = params[1]
	}
	flags := openFlagsFromOptions(optionsArg, false)
	fh, err := os.OpenFile(p, flags, 0o666)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.newByteChannel: %s", err.Error()))
	}
	return makeByteChannelObj(p, fh)
}

// "java/nio/file/Files.newByteChannel(Ljava/nio/file/Path;Ljava/util/Set;[Ljava/nio/file/attribute/FileAttribute;)Ljava/nio/channels/SeekableByteChannel;"
func filesNewByteChannelSet(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.newByteChannel: missing arguments")
	}
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.newByteChannel: options Set is null")
	}
	flags := openFlagsFromOptions(params[1], false)
	fh, err := os.OpenFile(p, flags, 0o666)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.newByteChannel: %s", err.Error()))
	}
	return makeByteChannelObj(p, fh)
}

// =========================================================================
// Predicates & Content Type: isReadable, isWritable, isExecutable, isHidden, probeContentType
// =========================================================================

// "java/nio/file/Files.isReadable(Ljava/nio/file/Path;)Z"
func filesIsReadable(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	fi, err := os.Stat(p)
	if err != nil {
		return types.JavaBoolFalse
	}
	if fi.IsDir() {
		f, openErr := os.Open(p)
		if openErr != nil {
			return types.JavaBoolFalse
		}
		_ = f.Close()
		return types.JavaBoolTrue
	}
	f, openErr := os.Open(p)
	if openErr != nil {
		return types.JavaBoolFalse
	}
	_ = f.Close()
	return types.JavaBoolTrue
}

// "java/nio/file/Files.isWritable(Ljava/nio/file/Path;)Z"
func filesIsWritable(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	fi, err := os.Stat(p)
	if err != nil {
		return types.JavaBoolFalse
	}
	if fi.IsDir() {
		return boolToJava(fi.Mode().Perm()&0o222 != 0)
	}
	f, openErr := os.OpenFile(p, os.O_WRONLY, 0)
	if openErr != nil {
		return types.JavaBoolFalse
	}
	_ = f.Close()
	return types.JavaBoolTrue
}

// "java/nio/file/Files.isExecutable(Ljava/nio/file/Path;)Z"
func filesIsExecutable(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	fi, err := os.Stat(p)
	if err != nil {
		return types.JavaBoolFalse
	}
	if runtime.GOOS == "windows" {
		if fi.IsDir() {
			return types.JavaBoolTrue
		}
		ext := strings.ToLower(filepath.Ext(p))
		return boolToJava(ext == ".exe" || ext == ".bat" || ext == ".cmd" || ext == ".com")
	}
	return boolToJava(fi.Mode().Perm()&0o111 != 0)
}

// "java/nio/file/Files.isHidden(Ljava/nio/file/Path;)Z"
func filesIsHidden(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	base := filepath.Base(p)
	if base == "." || base == ".." || base == string(filepath.Separator) {
		return types.JavaBoolFalse
	}
	return boolToJava(strings.HasPrefix(base, "."))
}

// "java/nio/file/Files.probeContentType(Ljava/nio/file/Path;)Ljava/lang/String;"
func filesProbeContentType(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	ext := strings.ToLower(filepath.Ext(p))
	if ext != "" {
		if ct := mime.TypeByExtension(ext); ct != "" {
			if idx := strings.IndexByte(ct, ';'); idx >= 0 {
				ct = strings.TrimSpace(ct[:idx])
			}
			return object.StringObjectFromGoString(ct)
		}
		switch ext {
		case ".txt", ".log", ".md":
			return object.StringObjectFromGoString("text/plain")
		case ".json":
			return object.StringObjectFromGoString("application/json")
		case ".xml":
			return object.StringObjectFromGoString("application/xml")
		case ".html", ".htm":
			return object.StringObjectFromGoString("text/html")
		case ".css":
			return object.StringObjectFromGoString("text/css")
		case ".js":
			return object.StringObjectFromGoString("text/javascript")
		case ".png":
			return object.StringObjectFromGoString("image/png")
		case ".jpg", ".jpeg":
			return object.StringObjectFromGoString("image/jpeg")
		case ".pdf":
			return object.StringObjectFromGoString("application/pdf")
		case ".zip":
			return object.StringObjectFromGoString("application/zip")
		}
	}
	// Try sniffing content if file exists and is non-empty
	if f, err := os.Open(p); err == nil {
		buf := make([]byte, 512)
		n, _ := f.Read(buf)
		_ = f.Close()
		if n > 0 {
			ct := http.DetectContentType(buf[:n])
			if idx := strings.IndexByte(ct, ';'); idx >= 0 {
				ct = strings.TrimSpace(ct[:idx])
			}
			return object.StringObjectFromGoString(ct)
		}
	}
	return object.Null
}

// =========================================================================
// Attributes, FileStore, Timestamps, Owner, POSIX Permissions
// =========================================================================

// "java/nio/file/Files.getFileStore(Ljava/nio/file/Path;)Ljava/nio/file/FileStore;"
func filesGetFileStore(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	if _, err := os.Stat(p); err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.getFileStore: %s", err.Error()))
	}
	abs, _ := filepath.Abs(p)
	name := filepath.VolumeName(abs)
	if name == "" {
		name = "/"
	}
	cls := "java/nio/file/FileStore"
	fsObj := object.MakeEmptyObjectWithClassName(&cls)
	fsObj.FieldTable["path"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(abs)}
	fsObj.FieldTable["name"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(name)}
	fsObj.FieldTable["type"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(runtime.GOOS)}
	fsObj.FieldTable["readOnly"] = object.Field{Ftype: types.Bool, Fvalue: types.JavaBoolFalse}
	return fsObj
}

// "java/nio/file/Files.getLastModifiedTime(Ljava/nio/file/Path;[Ljava/nio/file/LinkOption;)Ljava/nio/file/attribute/FileTime;"
func filesGetLastModifiedTime(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	var opts interface{}
	if len(params) > 1 {
		opts = params[1]
	}
	fi, err := statWithLinkOptions(p, opts)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.getLastModifiedTime: %s", err.Error()))
	}
	return newFileTime(fi.ModTime())
}

// "java/nio/file/Files.setLastModifiedTime(Ljava/nio/file/Path;Ljava/nio/file/attribute/FileTime;)Ljava/nio/file/Path;"
func filesSetLastModifiedTime(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.setLastModifiedTime: missing arguments")
	}
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.setLastModifiedTime: FileTime is null")
	}
	ftObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Files.setLastModifiedTime: argument is not a FileTime")
	}
	sec, nano, _ := fileTimeToSecondsAndNanos(ftObj)
	modTime := time.Unix(sec, nano)
	if err := os.Chtimes(p, modTime, modTime); err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.setLastModifiedTime: %s", err.Error()))
	}
	return newPath(p)
}

func makeUserPrincipalObj(name string) *object.Object {
	cls := "java/nio/file/attribute/UserPrincipal"
	upObj := object.MakeEmptyObjectWithClassName(&cls)
	upObj.FieldTable["name"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(name)}
	return upObj
}

func fileOwnerName(info fs.FileInfo) string {
	if info == nil || info.Sys() == nil {
		return "unknown"
	}

	sysInfo := reflect.ValueOf(info.Sys())
	if sysInfo.Kind() == reflect.Ptr {
		if sysInfo.IsNil() {
			return "unknown"
		}
		sysInfo = sysInfo.Elem()
	}
	if sysInfo.Kind() != reflect.Struct {
		return "unknown"
	}
	uidField := sysInfo.FieldByName("Uid")
	if !uidField.IsValid() {
		return "unknown"
	}

	var uid string
	switch uidField.Kind() {
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		uid = strconv.FormatUint(uidField.Uint(), 10)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		uid = strconv.FormatInt(uidField.Int(), 10)
	default:
		return "unknown"
	}
	if owner, err := user.LookupId(uid); err == nil && owner != nil && owner.Username != "" {
		return owner.Username
	}
	return uid
}

// "java/nio/file/Files.getOwner(Ljava/nio/file/Path;[Ljava/nio/file/LinkOption;)Ljava/nio/file/attribute/UserPrincipal;"
func filesGetOwner(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	var opts interface{}
	if len(params) > 1 {
		opts = params[1]
	}
	info, err := statWithLinkOptions(p, opts)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.getOwner: %s", err.Error()))
	}
	return makeUserPrincipalObj(fileOwnerName(info))
}

// "java/nio/file/Files.setOwner(Ljava/nio/file/Path;Ljava/nio/file/attribute/UserPrincipal;)Ljava/nio/file/Path;"
func filesSetOwner(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.setOwner: missing arguments")
	}
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.setOwner: UserPrincipal is null")
	}
	ownerObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Files.setOwner: owner is not an object")
	}
	if _, err := os.Stat(p); err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.setOwner: %s", err.Error()))
	}
	var ownerName string
	if ownerObj.FieldTable != nil {
		if fld, exists := ownerObj.FieldTable["name"]; exists && fld.Fvalue != nil {
			if sObj, ok := fld.Fvalue.(*object.Object); ok && object.IsStringObject(sObj) {
				ownerName = object.GoStringFromStringObject(sObj)
			} else if s, ok := fld.Fvalue.(string); ok {
				ownerName = s
			}
		}
	}
	if runtime.GOOS != "windows" && ownerName != "" {
		if u, err := user.Lookup(ownerName); err == nil && u != nil {
			if uid, pErr := strconv.Atoi(u.Uid); pErr == nil {
				if cur, cErr := user.Current(); cErr != nil || cur == nil || cur.Uid != u.Uid {
					if chErr := os.Chown(p, uid, -1); chErr != nil {
						return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.setOwner: %s", chErr.Error()))
					}
				}
			}
		}
	}
	return newPath(p)
}

type posixPermDef struct {
	name    string
	ordinal int64
	bit     fs.FileMode
}

var posixPermDefs = []posixPermDef{
	{"OWNER_READ", 0, 0o400},
	{"OWNER_WRITE", 1, 0o200},
	{"OWNER_EXECUTE", 2, 0o100},
	{"GROUP_READ", 3, 0o040},
	{"GROUP_WRITE", 4, 0o020},
	{"GROUP_EXECUTE", 5, 0o010},
	{"OTHERS_READ", 6, 0o004},
	{"OTHERS_WRITE", 7, 0o002},
	{"OTHERS_EXECUTE", 8, 0o001},
}

func makePosixPermissionEnum(def posixPermDef) *object.Object {
	cls := "java/nio/file/attribute/PosixFilePermission"
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable["name"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(def.name)}
	obj.FieldTable["ordinal"] = object.Field{Ftype: types.Int, Fvalue: def.ordinal}
	return obj
}

func makePosixPermissionSet(perm fs.FileMode) *object.Object {
	hsCls := "java/util/HashSet"
	setObj := object.MakeEmptyObjectWithClassName(&hsCls)
	if gm, exists := ghelpers.MethodSignatures["java/util/HashSet.<init>()V"]; exists && gm.GFunction != nil {
		_ = gm.GFunction([]any{setObj})
	} else {
		setObj.FieldTable["map"] = object.Field{Ftype: types.Ref, Fvalue: make(types.DefHashMap)}
	}
	addGm, hasAdd := ghelpers.MethodSignatures["java/util/HashSet.add(Ljava/lang/Object;)Z"]
	var entries []*object.Object
	for _, def := range posixPermDefs {
		if perm&def.bit != 0 {
			pObj := makePosixPermissionEnum(def)
			entries = append(entries, pObj)
			if hasAdd && addGm.GFunction != nil {
				_ = addGm.GFunction([]any{setObj, pObj})
			} else if hm, ok := setObj.FieldTable["map"].Fvalue.(types.DefHashMap); ok {
				hm[def.name] = pObj
			}
		}
	}
	setObj.FieldTable["entries"] = object.Field{Ftype: types.Ref, Fvalue: entries}
	return setObj
}

// "java/nio/file/Files.getPosixFilePermissions(Ljava/nio/file/Path;[Ljava/nio/file/LinkOption;)Ljava/util/Set;"
func filesGetPosixFilePermissions(params []interface{}) interface{} {
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	var opts interface{}
	if len(params) > 1 {
		opts = params[1]
	}
	fi, err := statWithLinkOptions(p, opts)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.getPosixFilePermissions: %s", err.Error()))
	}
	return makePosixPermissionSet(fi.Mode().Perm())
}

// "java/nio/file/Files.setPosixFilePermissions(Ljava/nio/file/Path;Ljava/util/Set;)Ljava/nio/file/Path;"
func filesSetPosixFilePermissions(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.setPosixFilePermissions: missing arguments")
	}
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.setPosixFilePermissions: permissions Set is null")
	}
	names := extractEnumOrOptionNames(params[1])
	var mode fs.FileMode
	for _, name := range names {
		matched := false
		for _, def := range posixPermDefs {
			if def.name == name {
				mode |= def.bit
				matched = true
				break
			}
		}
		if !matched {
			return ghelpers.GetGErrBlk(excNames.ClassCastException, fmt.Sprintf("Files.setPosixFilePermissions: unrecognized permission %q", name))
		}
	}
	if err := os.Chmod(p, mode); err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.setPosixFilePermissions: %s", err.Error()))
	}
	return newPath(p)
}

func makeBoxedLong(v int64) *object.Object {
	return object.MakePrimitiveObject("java/lang/Long", types.Long, v)
}

func makeBoxedBoolean(b bool) *object.Object {
	return object.MakePrimitiveObject("java/lang/Boolean", types.Bool, boolToJava(b))
}

func singleFileAttributeValue(p string, fi fs.FileInfo, attrName string, opts interface{}) (interface{}, bool) {
	switch attrName {
	case "size":
		return makeBoxedLong(fi.Size()), true
	case "isDirectory":
		return makeBoxedBoolean(fi.IsDir()), true
	case "isRegularFile":
		return makeBoxedBoolean(fi.Mode().IsRegular()), true
	case "isSymbolicLink":
		return makeBoxedBoolean(fi.Mode()&fs.ModeSymlink != 0), true
	case "isOther":
		m := fi.Mode()
		return makeBoxedBoolean(!m.IsRegular() && !fi.IsDir() && m&fs.ModeSymlink == 0), true
	case "lastModifiedTime", "lastAccessTime", "creationTime":
		return newFileTime(fi.ModTime()), true
	case "fileKey":
		return object.Null, true
	case "permissions":
		return makePosixPermissionSet(fi.Mode().Perm()), true
	case "owner":
		res := filesGetOwner([]interface{}{newPath(p), opts})
		if _, isErr := res.(*ghelpers.GErrBlk); isErr {
			return object.Null, true
		}
		return res, true
	default:
		return nil, false
	}
}

// "java/nio/file/Files.readAttributes(Ljava/nio/file/Path;Ljava/lang/Class;[Ljava/nio/file/LinkOption;)Ljava/nio/file/attribute/BasicFileAttributes;"
func filesReadAttributesClass(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.readAttributes: missing arguments")
	}
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.readAttributes: type Class is null")
	}
	var opts interface{}
	if len(params) > 2 {
		opts = params[2]
	}
	fi, err := statWithLinkOptions(p, opts)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.readAttributes: %s", err.Error()))
	}
	return newBasicFileAttributes(fi)
}

// "java/nio/file/Files.readAttributes(Ljava/nio/file/Path;Ljava/lang/String;[Ljava/nio/file/LinkOption;)Ljava/util/Map;"
func filesReadAttributesMap(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.readAttributes: missing arguments")
	}
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.readAttributes: attributes string is null")
	}
	attrSpecObj, ok := params[1].(*object.Object)
	if !ok || !object.IsStringObject(attrSpecObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Files.readAttributes: attributes is not a String")
	}
	spec := object.GoStringFromStringObject(attrSpecObj)
	var opts interface{}
	if len(params) > 2 {
		opts = params[2]
	}
	fi, err := statWithLinkOptions(p, opts)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.readAttributes: %s", err.Error()))
	}

	view := "basic"
	attrList := spec
	if idx := strings.IndexByte(spec, ':'); idx >= 0 {
		view = spec[:idx]
		attrList = spec[idx+1:]
	}

	var requested []string
	if attrList == "*" {
		requested = []string{"size", "isDirectory", "isRegularFile", "isSymbolicLink", "isOther", "lastModifiedTime", "lastAccessTime", "creationTime", "fileKey"}
		if view == "posix" {
			requested = append(requested, "permissions", "owner")
		} else if view == "owner" {
			requested = []string{"owner"}
		}
	} else {
		for _, part := range strings.Split(attrList, ",") {
			part = strings.TrimSpace(part)
			if part != "" {
				requested = append(requested, part)
			}
		}
	}

	hmCls := "java/util/HashMap"
	mapObj := object.MakeEmptyObjectWithClassName(&hmCls)
	if gm, exists := ghelpers.MethodSignatures["java/util/HashMap.<init>()V"]; exists && gm.GFunction != nil {
		_ = gm.GFunction([]any{mapObj})
	} else {
		mapObj.FieldTable["map"] = object.Field{Ftype: types.Ref, Fvalue: make(types.DefHashMap)}
	}
	putGm, hasPut := ghelpers.MethodSignatures["java/util/HashMap.put(Ljava/lang/Object;Ljava/lang/Object;)Ljava/lang/Object;"]

	for _, name := range requested {
		val, ok := singleFileAttributeValue(p, fi, name, opts)
		if !ok {
			return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("Files.readAttributes: unrecognized attribute %q", name))
		}
		keyObj := object.StringObjectFromGoString(name)
		if hasPut && putGm.GFunction != nil {
			_ = putGm.GFunction([]any{mapObj, keyObj, val})
		} else if hm, ok := mapObj.FieldTable["map"].Fvalue.(types.DefHashMap); ok {
			hm[name] = val
		}
	}
	return mapObj
}

// "java/nio/file/Files.getAttribute(Ljava/nio/file/Path;Ljava/lang/String;[Ljava/nio/file/LinkOption;)Ljava/lang/Object;"
func filesGetAttribute(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.getAttribute: missing arguments")
	}
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.getAttribute: attribute name is null")
	}
	attrObj, ok := params[1].(*object.Object)
	if !ok || !object.IsStringObject(attrObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Files.getAttribute: attribute is not a String")
	}
	spec := object.GoStringFromStringObject(attrObj)
	attrName := spec
	if idx := strings.IndexByte(spec, ':'); idx >= 0 {
		attrName = spec[idx+1:]
	}
	if strings.Contains(attrName, ",") || attrName == "*" {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("Files.getAttribute: invalid attribute %q", spec))
	}

	var opts interface{}
	if len(params) > 2 {
		opts = params[2]
	}
	fi, err := statWithLinkOptions(p, opts)
	if err != nil {
		return ghelpers.GetGErrBlk(excNames.IOException, fmt.Sprintf("Files.getAttribute: %s", err.Error()))
	}
	val, ok := singleFileAttributeValue(p, fi, attrName, opts)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("Files.getAttribute: unrecognized attribute %q", spec))
	}
	return val
}

// "java/nio/file/Files.setAttribute(Ljava/nio/file/Path;Ljava/lang/String;Ljava/lang/Object;[Ljava/nio/file/LinkOption;)Ljava/nio/file/Path;"
func filesSetAttribute(params []interface{}) interface{} {
	if len(params) < 3 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.setAttribute: missing arguments")
	}
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.setAttribute: attribute name is null")
	}
	attrObj, ok := params[1].(*object.Object)
	if !ok || !object.IsStringObject(attrObj) {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Files.setAttribute: attribute is not a String")
	}
	spec := object.GoStringFromStringObject(attrObj)
	attrName := spec
	if idx := strings.IndexByte(spec, ':'); idx >= 0 {
		attrName = spec[idx+1:]
	}
	switch attrName {
	case "lastModifiedTime", "lastAccessTime", "creationTime":
		return filesSetLastModifiedTime([]interface{}{params[0], params[2]})
	case "permissions":
		return filesSetPosixFilePermissions([]interface{}{params[0], params[2]})
	case "owner":
		return filesSetOwner([]interface{}{params[0], params[2]})
	default:
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, fmt.Sprintf("Files.setAttribute: unrecognized attribute %q for %s", spec, p))
	}
}

// "java/nio/file/Files.getFileAttributeView(Ljava/nio/file/Path;Ljava/lang/Class;[Ljava/nio/file/LinkOption;)Ljava/nio/file/attribute/FileAttributeView;"
func filesGetFileAttributeView(params []interface{}) interface{} {
	if len(params) < 2 {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.getFileAttributeView: missing arguments")
	}
	p, gerr := pathToGoString(params[0])
	if gerr != nil {
		return gerr
	}
	if params[1] == nil || object.IsNull(params[1]) {
		return ghelpers.GetGErrBlk(excNames.NullPointerException, "Files.getFileAttributeView: type Class is null")
	}
	typeObj, ok := params[1].(*object.Object)
	if !ok {
		return ghelpers.GetGErrBlk(excNames.IllegalArgumentException, "Files.getFileAttributeView: type is not a Class")
	}

	viewClass := "java/nio/file/attribute/BasicFileAttributeView"
	if typeObj.FieldTable != nil {
		if fld, exists := typeObj.FieldTable["name"]; exists && fld.Fvalue != nil {
			var typeName string
			if sObj, ok := fld.Fvalue.(*object.Object); ok && object.IsStringObject(sObj) {
				typeName = object.GoStringFromStringObject(sObj)
			} else if s, ok := fld.Fvalue.(string); ok {
				typeName = s
			}
			switch typeName {
			case "java.nio.file.attribute.BasicFileAttributeView", "java/nio/file/attribute/BasicFileAttributeView":
				viewClass = "java/nio/file/attribute/BasicFileAttributeView"
			case "java.nio.file.attribute.PosixFileAttributeView", "java/nio/file/attribute/PosixFileAttributeView":
				viewClass = "java/nio/file/attribute/PosixFileAttributeView"
			case "java.nio.file.attribute.FileOwnerAttributeView", "java/nio/file/attribute/FileOwnerAttributeView":
				viewClass = "java/nio/file/attribute/FileOwnerAttributeView"
			default:
				if typeName != "" {
					return object.Null
				}
			}
		}
	}

	var opts interface{}
	if len(params) > 2 {
		opts = params[2]
	}
	viewObj := object.MakeEmptyObjectWithClassName(&viewClass)
	viewObj.FieldTable["path"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(p)}
	viewObj.FieldTable["nofollow"] = object.Field{Ftype: types.Bool, Fvalue: boolToJava(hasNoFollowLinks(opts))}
	return viewObj
}
