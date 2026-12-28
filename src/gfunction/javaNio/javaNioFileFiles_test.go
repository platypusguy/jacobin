/*
 * Jacobin VM - A Java virtual machine
 * Copyright (c) 2026 by the Jacobin Authors. All rights reserved.
 * Licensed under Mozilla Public License 2.0 (MPL 2.0)  Consult jacobin.org.
 */

package javaNio

import (
	"bytes"
	"container/list"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"

	"jacobin/src/classloader"
	"jacobin/src/excNames"
	"jacobin/src/frames"
	"jacobin/src/gfunction/ghelpers"
	"jacobin/src/globals"
	"jacobin/src/object"
	"jacobin/src/types"
)

func Test_Files_Exists_And_NotExists(t *testing.T) {
	// Ensure string pool and related globals are initialized for object/string creation
	globals.InitGlobals("test")
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
		t.Fatalf("prep: %v", err)
	}
	p := newPath(f)

	if v := filesExists([]interface{}{p, object.Null}); v != types.JavaBoolTrue {
		t.Fatalf("exists should be true, got %v", v)
	}
	if v := filesNotExists([]interface{}{p, object.Null}); v != types.JavaBoolFalse {
		t.Fatalf("notExists should be false, got %v", v)
	}

	pn := newPath(filepath.Join(dir, "nope.txt"))
	if v := filesExists([]interface{}{pn, object.Null}); v != types.JavaBoolFalse {
		t.Fatalf("exists (no file) should be false, got %v", v)
	}
	if v := filesNotExists([]interface{}{pn, object.Null}); v != types.JavaBoolTrue {
		t.Fatalf("notExists (no file) should be true, got %v", v)
	}
}

func Test_Files_GetOwner_UsesFileOwner(t *testing.T) {
  globals.InitGlobals("test")
  f := filepath.Join(t.TempDir(), "owned.txt")
  if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
    t.Fatalf("prep: %v", err)
  }
  info, err := os.Stat(f)
  if err != nil {
    t.Fatalf("stat: %v", err)
  }

  result := filesGetOwner([]interface{}{newPath(f), object.Null})
  ownerObj, ok := result.(*object.Object)
  if !ok {
    t.Fatalf("getOwner should return UserPrincipal, got %T", result)
  }
  nameObj, ok := ownerObj.FieldTable["name"].Fvalue.(*object.Object)
  if !ok || object.GoStringFromStringObject(nameObj) != fileOwnerName(info) {
    t.Fatalf("getOwner returned wrong file owner: %v", ownerObj.FieldTable["name"].Fvalue)
  }
}

func Test_Files_IsDirectory_IsRegularFile(t *testing.T) {
	globals.InitGlobals("test")
	dir := t.TempDir()
	dpath := newPath(dir)
	f := filepath.Join(dir, "b.bin")
	if err := os.WriteFile(f, []byte{1, 2, 3}, 0o644); err != nil {
		t.Fatalf("prep: %v", err)
	}
	fpath := newPath(f)

	if filesIsDirectory([]interface{}{dpath, object.Null}) != types.JavaBoolTrue {
		t.Fatalf("dir should be directory")
	}
	if filesIsRegularFile([]interface{}{dpath, object.Null}) != types.JavaBoolFalse {
		t.Fatalf("dir should not be regular file")
	}
	if filesIsRegularFile([]interface{}{fpath, object.Null}) != types.JavaBoolTrue {
		t.Fatalf("file should be regular file")
	}
	if filesIsDirectory([]interface{}{fpath, object.Null}) != types.JavaBoolFalse {
		t.Fatalf("file should not be directory")
	}
}

func Test_Files_Size(t *testing.T) {
	globals.InitGlobals("test")
	dir := t.TempDir()
	f := filepath.Join(dir, "c.txt")
	data := []byte("hello")
	if err := os.WriteFile(f, data, 0o644); err != nil {
		t.Fatalf("prep: %v", err)
	}
	v := filesSize([]interface{}{newPath(f)})
	if n, ok := v.(int64); !ok || n != int64(len(data)) {
		t.Fatalf("size got %T %v, want %d", v, v, len(data))
	}
	// error path
	v2 := filesSize([]interface{}{newPath(filepath.Join(dir, "none"))})
	if _, ok := v2.(*ghelpers.GErrBlk); !ok {
		t.Fatalf("expected error for non-existent size, got %T", v2)
	}
}

func Test_Files_CreateFile_Directory_Delete_DeleteIfExists(t *testing.T) {
	globals.InitGlobals("test")
	dir := t.TempDir()
	f := newPath(filepath.Join(dir, "d.txt"))
	res := filesCreateFile([]interface{}{f, object.Null})
	if _, ok := res.(*object.Object); !ok {
		t.Fatalf("createFile did not return Path, got %T", res)
	}
	// second create -> error
	res2 := filesCreateFile([]interface{}{f, object.Null})
	if _, ok := res2.(*ghelpers.GErrBlk); !ok {
		t.Fatalf("expected error on duplicate createFile, got %T", res2)
	}

	// createDirectory
	d := newPath(filepath.Join(dir, "adir"))
	dr := filesCreateDirectory([]interface{}{d, object.Null})
	if _, ok := dr.(*object.Object); !ok {
		t.Fatalf("createDirectory did not return Path")
	}
	// duplicate -> error
	dr2 := filesCreateDirectory([]interface{}{d, object.Null})
	if _, ok := dr2.(*ghelpers.GErrBlk); !ok {
		t.Fatalf("expected error on duplicate createDirectory")
	}

	// deleteIfExists existing
	if v := filesDeleteIfExists([]interface{}{f}); v != types.JavaBoolTrue {
		t.Fatalf("deleteIfExists should return true on existing file")
	}
	// deleteIfExists non-existing
	if v := filesDeleteIfExists([]interface{}{f}); v != types.JavaBoolFalse {
		t.Fatalf("deleteIfExists should return false on non-existing file")
	}
	// delete non-existing -> error
	del := filesDelete([]interface{}{f})
	if _, ok := del.(*ghelpers.GErrBlk); !ok {
		t.Fatalf("expected error for delete non-existing, got %T", del)
	}
}

func Test_Files_CreateDirectories(t *testing.T) {
	globals.InitGlobals("test")
	dir := t.TempDir()
	nested := filepath.Join(dir, "a", "b", "c")
	r := filesCreateDirectories([]interface{}{newPath(nested), object.Null})
	if _, ok := r.(*object.Object); !ok {
		t.Fatalf("createDirectories should return Path, got %T", r)
	}
	if fi, err := os.Stat(nested); err != nil || !fi.IsDir() {
		t.Fatalf("nested directory was not created: %v", err)
	}
	// calling again on an existing hierarchy should succeed (MkdirAll is idempotent)
	r2 := filesCreateDirectories([]interface{}{newPath(nested), object.Null})
	if _, ok := r2.(*object.Object); !ok {
		t.Fatalf("createDirectories should be idempotent, got %T", r2)
	}
}

func Test_Files_CreateLink(t *testing.T) {
	globals.InitGlobals("test")
	dir := t.TempDir()
	target := filepath.Join(dir, "orig.txt")
	if err := os.WriteFile(target, []byte("hard"), 0o644); err != nil {
		t.Fatalf("prep: %v", err)
	}
	link := filepath.Join(dir, "hardlink.txt")
	r := filesCreateLink([]interface{}{newPath(link), newPath(target), object.Null})
	if _, ok := r.(*object.Object); !ok {
		t.Fatalf("createLink should return Path, got %T", r)
	}
	b, err := os.ReadFile(link)
	if err != nil || string(b) != "hard" {
		t.Fatalf("hard link content mismatch: %v %q", err, string(b))
	}

	// error path: target doesn't exist
	r2 := filesCreateLink([]interface{}{newPath(filepath.Join(dir, "another")), newPath(filepath.Join(dir, "nope")), object.Null})
	if _, ok := r2.(*ghelpers.GErrBlk); !ok {
		t.Fatalf("expected error for createLink with missing target, got %T", r2)
	}
}

func Test_Files_CreateTempFileInDir_And_CreateTempDirectoryInDir(t *testing.T) {
	globals.InitGlobals("test")
	dir := t.TempDir()

	tf := filesCreateTempFileInDir([]interface{}{newPath(dir), object.StringObjectFromGoString("pre"), object.StringObjectFromGoString(".suf"), object.Null})
	tfObj, ok := tf.(*object.Object)
	if !ok {
		t.Fatalf("createTempFileInDir should return Path, got %T", tf)
	}
	tfPath, gerr := pathToGoString(tfObj)
	if gerr != nil {
		t.Fatalf("pathToGoString failed: %+v", gerr)
	}
	if filepath.Dir(tfPath) != dir {
		t.Fatalf("temp file should be created in %q, got %q", dir, tfPath)
	}

	td := filesCreateTempDirectoryInDir([]interface{}{newPath(dir), object.StringObjectFromGoString("pfx"), object.Null})
	tdObj, ok := td.(*object.Object)
	if !ok {
		t.Fatalf("createTempDirectoryInDir should return Path, got %T", td)
	}
	tdPath, gerr2 := pathToGoString(tdObj)
	if gerr2 != nil {
		t.Fatalf("pathToGoString failed: %+v", gerr2)
	}
	if filepath.Dir(tdPath) != dir {
		t.Fatalf("temp directory should be created in %q, got %q", dir, tdPath)
	}
	if fi, err := os.Stat(tdPath); err != nil || !fi.IsDir() {
		t.Fatalf("expected temp directory to exist: %v", err)
	}

	// error path: parent directory doesn't exist
	bad := filepath.Join(dir, "nope", "deeper")
	rerr := filesCreateTempFileInDir([]interface{}{newPath(bad), object.StringObjectFromGoString("pre"), object.StringObjectFromGoString(".suf"), object.Null})
	if _, ok := rerr.(*ghelpers.GErrBlk); !ok {
		t.Fatalf("expected error for createTempFileInDir with missing parent dir, got %T", rerr)
	}
}

func Test_Files_Copy_And_Move(t *testing.T) {
	globals.InitGlobals("test")
	dir := t.TempDir()
	s := filepath.Join(dir, "src.txt")
	if err := os.WriteFile(s, []byte("abc"), 0o644); err != nil {
		t.Fatalf("prep: %v", err)
	}
	d := filepath.Join(dir, "dst.txt")
	r := filesCopyPath([]interface{}{newPath(s), newPath(d), object.Null})
	if _, ok := r.(*object.Object); !ok {
		t.Fatalf("copy should return Path, got %T", r)
	}
	b, _ := os.ReadFile(d)
	if string(b) != "abc" {
		t.Fatalf("copy content mismatch: %q", string(b))
	}

	// copy directory -> unsupported
	adir := filepath.Join(dir, "dd")
	if err := os.Mkdir(adir, 0o755); err != nil {
		t.Fatalf("prep: %v", err)
	}
	r2 := filesCopyPath([]interface{}{newPath(adir), newPath(filepath.Join(dir, "dd2")), object.Null})
	if geb, ok := r2.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.UnsupportedOperationException {
		t.Fatalf("expected UnsupportedOperationException for dir copy, got %T %+v", r2, r2)
	}

	// move
	m := filepath.Join(dir, "moved.txt")
	r3 := filesMove([]interface{}{newPath(d), newPath(m), object.Null})
	if _, ok := r3.(*object.Object); !ok {
		t.Fatalf("move should return Path")
	}
	if _, err := os.Stat(d); !os.IsNotExist(err) {
		t.Fatalf("old file should not exist after move")
	}
}

func Test_Files_NewInputStream_NewOutputStream(t *testing.T) {
	globals.InitGlobals("test")
	dir := t.TempDir()
	// InputStream error path (no file)
	bad := filesNewInputStream([]interface{}{newPath(filepath.Join(dir, "nope")), object.Null})
	if _, ok := bad.(*ghelpers.GErrBlk); !ok {
		t.Fatalf("expected error for missing file input stream")
	}

	// OutputStream success; we will write using the handle field
	op := filesNewOutputStream([]interface{}{newPath(filepath.Join(dir, "out.txt")), object.Null})
	outObj, ok := op.(*object.Object)
	if !ok {
		t.Fatalf("expected FileOutputStream object, got %T", op)
	}
	fld := outObj.FieldTable[ghelpers.FileHandle]
	fh, ok := fld.Fvalue.(*os.File)
	if !ok {
		t.Fatalf("missing FileHandle in output stream object")
	}
	if _, err := fh.Write([]byte("Q")); err != nil {
		t.Fatalf("write via handle: %v", err)
	}
	_ = fh.Close()

	b, err := os.ReadFile(filepath.Join(dir, "out.txt"))
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if string(b) != "Q" {
		t.Fatalf("content mismatch: %q", string(b))
	}
}

func Test_Files_ReadAllBytes_WriteBytes(t *testing.T) {
	globals.InitGlobals("test")
	dir := t.TempDir()
	f := filepath.Join(dir, "rw.bin")
	jb := object.JavaByteArrayFromGoByteArray([]byte{9, 8, 7})
	wr := filesWriteBytes([]interface{}{newPath(f), jb, object.Null})
	if _, ok := wr.(*object.Object); !ok {
		t.Fatalf("write should return Path")
	}
	rd := filesReadAllBytes([]interface{}{newPath(f)}).(*object.Object)
	arr := rd.FieldTable["value"].Fvalue.([]types.JavaByte)
	gb := object.GoByteArrayFromJavaByteArray(arr)
	if len(gb) != 3 || gb[0] != 9 || gb[1] != 8 || gb[2] != 7 {
		t.Fatalf("bytes mismatch: %v", gb)
	}

	// error path
	rd2 := filesReadAllBytes([]interface{}{newPath(filepath.Join(dir, "nope"))})
	if _, ok := rd2.(*ghelpers.GErrBlk); !ok {
		t.Fatalf("expected error reading missing file")
	}
}

func Test_Files_ReadString_WriteString_ReadAllLines(t *testing.T) {
	globals.InitGlobals("test")
	dir := t.TempDir()
	f := filepath.Join(dir, "rw.txt")
	s := object.StringObjectFromGoString("line1\nline2")
	r := filesWriteString([]interface{}{newPath(f), s, object.Null})
	if _, ok := r.(*object.Object); !ok {
		t.Fatalf("writeString should return Path")
	}

	rds := filesReadString([]interface{}{newPath(f)})
	so, ok := rds.(*object.Object)
	if !ok {
		t.Fatalf("readString did not return String object: %T", rds)
	}
	if txt := object.GoStringFromStringObject(so); txt != "line1\nline2" {
		t.Fatalf("readString mismatch: %q", txt)
	}

	lst := filesReadAllLines([]interface{}{newPath(f)})
	if _, ok := lst.(*object.Object); !ok {
		t.Fatalf("readAllLines should return a List object")
	}
}

func Test_Files_IsSameFile_And_Temps(t *testing.T) {
	globals.InitGlobals("test")
	dir := t.TempDir()
	f := filepath.Join(dir, "x.txt")
	if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
		t.Fatalf("prep: %v", err)
	}
	p1 := newPath(f)
	p2 := newPath(f)
	same := filesIsSameFile([]interface{}{p1, p2})
	if same != types.JavaBoolTrue {
		t.Fatalf("same file should be true")
	}
	other := filesIsSameFile([]interface{}{p1, newPath(filepath.Join(dir, "y.txt"))})
	if other != types.JavaBoolFalse {
		t.Fatalf("different file should be false")
	}

	// temp file/dir
	tf := filesCreateTempFile([]interface{}{object.StringObjectFromGoString("pre"), object.StringObjectFromGoString(".suf"), object.Null})
	if _, ok := tf.(*object.Object); !ok {
		t.Fatalf("createTempFile should return Path")
	}
	td := filesCreateTempDirectory([]interface{}{object.StringObjectFromGoString("pfx"), object.Null})
	if _, ok := td.(*object.Object); !ok {
		t.Fatalf("createTempDirectory should return Path")
	}
}

func Test_Files_Symlink_Paths(t *testing.T) {
	globals.InitGlobals("test")
	dir := t.TempDir()
	tgt := filepath.Join(dir, "t.txt")
	if err := os.WriteFile(tgt, []byte("z"), 0o644); err != nil {
		t.Fatalf("prep: %v", err)
	}
	link := filepath.Join(dir, "lnk")

	// createSymbolicLink: may fail on platform without privileges; both paths are valid executable branches
	r := filesCreateSymbolicLink([]interface{}{newPath(link), newPath(tgt), object.Null})
	if _, ok := r.(*ghelpers.GErrBlk); ok {
		// error path covered; now readSymbolicLink should also error for non-link
		rl := filesReadSymbolicLink([]interface{}{newPath(tgt)})
		if _, ok := rl.(*ghelpers.GErrBlk); !ok {
			t.Fatalf("expected error reading non-link")
		}
		// isSymbolicLink on regular file false
		if filesIsSymbolicLink([]interface{}{newPath(tgt)}) != types.JavaBoolFalse {
			t.Fatalf("regular file is not symlink")
		}
		return
	}
	// success path: link exists
	if filesIsSymbolicLink([]interface{}{newPath(link)}) != types.JavaBoolTrue {
		t.Fatalf("link should be symlink")
	}
	rl := filesReadSymbolicLink([]interface{}{newPath(link)})
	if _, ok := rl.(*object.Object); !ok {
		t.Fatalf("readSymbolicLink should return Path")
	}
}

func Test_Files_Walk_And_WalkFileTree(t *testing.T) {
	globals.InitGlobals("test")
	classloader.InitMethodArea()
	dir := t.TempDir()
	p := newPath(dir)

	// Walk should return UnsupportedOperationException
	res := filesWalk([]interface{}{p, object.Null})
	if geb, ok := res.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.UnsupportedOperationException {
		t.Fatalf("expected UnsupportedOperationException for walk, got %T %+v", res, res)
	}

	// WalkFileTree with null visitor should return NullPointerException
	res2 := filesWalkFileTree([]interface{}{p, object.Null})
	if geb, ok := res2.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NullPointerException for walkFileTree with null visitor, got %T %+v", res2, res2)
	}

	// WalkFileTree with too few arguments should return IllegalArgumentException
	res3 := filesWalkFileTree([]interface{}{p})
	if geb, ok := res3.(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for walkFileTree with 1 arg, got %T %+v", res3, res3)
	}

	Load_Nio_File_FileVisitResult()
	fs := frames.CreateFrameStack()
	res4 := fvResultValues(nil)
	arr, ok := res4.(*object.Object)
	if !ok || arr == nil {
		t.Fatalf("fvResultValues should return array object")
	}
	vals := arr.FieldTable["value"].Fvalue.([]*object.Object)
	if len(vals) != 4 {
		t.Fatalf("expected 4 FileVisitResult values, got %d", len(vals))
	}
	if object.GoStringFromStringObject(vals[0].FieldTable["name"].Fvalue.(*object.Object)) != "CONTINUE" {
		t.Fatalf("expected CONTINUE at index 0")
	}

	// Test FileVisitor default G-functions
	Load_Nio_File_FileVisitor()
	res5 := ghelpers.Invoke("java/nio/file/FileVisitor.preVisitDirectory(Ljava/lang/Object;Ljava/nio/file/attribute/BasicFileAttributes;)Ljava/nio/file/FileVisitResult;", []interface{}{fs, object.Null, object.Null, object.Null})
	if res5 != vals[0] {
		t.Fatalf("FileVisitor.preVisitDirectory should return CONTINUE by default")
	}

	// Test SimpleFileVisitor
	Load_Nio_File_SimpleFileVisitor()
	res6 := ghelpers.Invoke("java/nio/file/SimpleFileVisitor.visitFile(Ljava/lang/Object;Ljava/nio/file/attribute/BasicFileAttributes;)Ljava/nio/file/FileVisitResult;", []interface{}{fs, object.Null, object.Null, object.Null})
	if res6 != vals[0] {
		t.Fatalf("SimpleFileVisitor.visitFile should return CONTINUE")
	}

	// Test BasicFileAttributes
	Load_Nio_File_Attribute_BasicFileAttributes()
	info, _ := os.Stat(dir)
	attrs := newBasicFileAttributes(info)
	res7 := bfaIsDirectory([]interface{}{attrs})
	if res7.(int64) != 1 {
		t.Fatalf("expected isDirectory to be true for temp dir")
	}

	// Test Dynamic Dispatch in WalkFileTree
	// Create a dummy visitor subclass
	visitorClassName := "org/jacobin/test/MyVisitor"
	visitorObj := object.MakeEmptyObjectWithClassName(&visitorClassName)

	// Create some files to visit
	f1 := filepath.Join(dir, "f1.txt")
	os.WriteFile(f1, []byte("f1"), 0o644)

	visited := false
	// Register a specific G-function for MyVisitor
	ghelpers.MethodSignatures[visitorClassName+".visitFile(Ljava/lang/Object;Ljava/nio/file/attribute/BasicFileAttributes;)Ljava/nio/file/FileVisitResult;"] =
		ghelpers.GMeth{
			ParamSlots: 3,
			GFunction: func(params []interface{}) interface{} {
				visited = true
				return vals[0] // CONTINUE
			},
			NeedsContext: true,
		}

	filesWalkFileTree([]interface{}{fs, p, visitorObj})
	if !visited {
		t.Fatalf("dynamic dispatch failed: MyVisitor.visitFile was not called")
	}
}

func TestInvokeVisitor_JavaCallbackTypedReferenceResults(t *testing.T) {
	globals.InitGlobals("test")
	classloader.InitMethodArea()

	visitorClassName := "org/jacobin/test/JavaVisitor"
	methodName := "visitFile"
	methodType := "(Ljava/lang/Object;Ljava/nio/file/attribute/BasicFileAttributes;)Ljava/nio/file/FileVisitResult;"
	registerJavaMethodInMTableForTest(t, visitorClassName+"."+methodName+methodType)

	global := globals.GetGlobalRef()
	previousRunJavaFromG := global.FuncRunJavaFromG
	t.Cleanup(func() { global.FuncRunJavaFromG = previousRunJavaFromG })

	visitor := object.MakeEmptyObjectWithClassName(&visitorClassName)
	path := newPath("/tmp/visitor-path")
	attrs := object.MakeEmptyObject()
	result := object.MakeEmptyObject()
	replacement := frames.CreateFrame(2)
	replacement.OpStack[0] = frames.SetOpLong(456)
	replacement.TOS = 0

	tests := []struct {
		name              string
		result            *object.Object
		pushResult        bool
		replaceFrame      bool
		removeFrame       bool
		expected          any
		expectedCallerTOS int
	}{
		{name: "reference_operand_result", result: result, pushResult: true, expected: result, expectedCallerTOS: 0},
		{name: "null_reference_operand_result", result: object.Null, pushResult: true, expected: object.Null, expectedCallerTOS: 0},
		{name: "no_new_result_preserves_existing_operand", expectedCallerTOS: 0},
		{name: "replacement_frame_is_not_consumed", replaceFrame: true, expectedCallerTOS: 0},
		{name: "removed_caller_frame_is_safe", removeFrame: true, expectedCallerTOS: -1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			caller := frames.CreateFrame(4)
			caller.OpStack[0] = frames.SetOpLong(123)
			caller.TOS = 0
			stack := list.New()
			stack.PushFront(caller)

			global.FuncRunJavaFromG = func(fs *list.List, _, _, _ string, args ...any) {
				if len(args) != 3 || args[0] != visitor || args[1] != path || args[2] != attrs {
					t.Errorf("expected visitor/path/attributes callback arguments, got %#v", args)
				}
				if tc.removeFrame {
					fs.Remove(fs.Front())
					return
				}
				if tc.replaceFrame {
					fs.Remove(fs.Front())
					fs.PushFront(replacement)
					return
				}
				if tc.pushResult {
					frame := fs.Front().Value.(*frames.Frame)
					frame.TOS++
					frame.OpStack[frame.TOS] = frames.SetOpRef(tc.result)
				}
			}

			got := invokeVisitor(stack, visitor, methodName, methodType, []any{visitor, path, attrs})
			if got != tc.expected {
				t.Errorf("expected callback result %#v, got %T %v", tc.expected, got, got)
			}

			if tc.removeFrame {
				if stack.Len() != 0 {
					t.Fatalf("expected callback to remove the caller frame, found %d frame(s)", stack.Len())
				}
				return
			}
			if tc.replaceFrame {
				if stack.Front().Value != replacement {
					t.Fatalf("expected replacement frame at top of stack, got %T", stack.Front().Value)
				}
				if replacement.TOS != tc.expectedCallerTOS || replacement.OpStack[0] != frames.SetOpLong(456) {
					t.Errorf("replacement frame was modified: TOS=%d operand=%#v", replacement.TOS, replacement.OpStack[0])
				}
				return
			}
			if caller.TOS != tc.expectedCallerTOS {
				t.Errorf("expected caller TOS %d, got %d", tc.expectedCallerTOS, caller.TOS)
			}
			if caller.OpStack[0] != frames.SetOpLong(123) {
				t.Errorf("expected retained caller operand %#v, got %#v", frames.SetOpLong(123), caller.OpStack[0])
			}
		})
	}
}

func Test_Files_WalkFileTree_JavaVisitorTerminateStopsTraversal(t *testing.T) {
	globals.InitGlobals("test")
	classloader.InitMethodArea()
	Load_Nio_File_FileVisitResult()
	Load_Nio_File_FileVisitor()

	visitorClassName := "org/jacobin/test/TerminatingJavaVisitor"
	methodType := "(Ljava/lang/Object;Ljava/nio/file/attribute/BasicFileAttributes;)Ljava/nio/file/FileVisitResult;"
	registerJavaMethodInMTableForTest(t, visitorClassName+".visitFile"+methodType)

	resultArray, ok := fvResultValues(nil).(*object.Object)
	if !ok || resultArray == nil {
		t.Fatal("expected FileVisitResult enum array")
	}
	results := resultArray.FieldTable["value"].Fvalue.([]*object.Object)
	terminate := results[1]

	global := globals.GetGlobalRef()
	previousRunJavaFromG := global.FuncRunJavaFromG
	defer func() { global.FuncRunJavaFromG = previousRunJavaFromG }()

	dir := t.TempDir()
	for _, name := range []string{"first.txt", "second.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o644); err != nil {
			t.Fatalf("create test file %s: %v", name, err)
		}
	}

	visitor := object.MakeEmptyObjectWithClassName(&visitorClassName)
	caller := frames.CreateFrame(4)
	caller.TOS = -1
	stack := list.New()
	stack.PushFront(caller)
	visitCount := 0
	global.FuncRunJavaFromG = func(fs *list.List, _, method, _ string, args ...any) {
		if method != "visitFile" {
			t.Errorf("expected visitFile callback, got %q", method)
		}
		if len(args) != 3 || args[0] != visitor {
			t.Errorf("expected visitor/path/attributes callback arguments, got %#v", args)
		}
		visitCount++
		frame := fs.Front().Value.(*frames.Frame)
		frame.TOS++
		frame.OpStack[frame.TOS] = frames.SetOpRef(terminate)
	}

	startPath := newPath(dir)
	if got := filesWalkFileTree([]any{stack, startPath, visitor}); got != startPath {
		t.Fatalf("expected walkFileTree to return its start path, got %T %v", got, got)
	}
	if visitCount != 1 {
		t.Fatalf("expected TERMINATE to stop after one file, visitor called %d times", visitCount)
	}
}

func registerJavaMethodInMTableForTest(t *testing.T, signature string) {
	t.Helper()
	previousMethod := classloader.GetMtableEntry(signature)
	classloader.AddEntry(&classloader.MTable, signature, classloader.MTentry{
		Meth:  classloader.JmEntry{},
		MType: 'J',
	})
	t.Cleanup(func() {
		if previousMethod.Meth != nil {
			classloader.AddEntry(&classloader.MTable, signature, previousMethod)
			return
		}
		classloader.MTmutex.Lock()
		delete(classloader.MTable, signature)
		classloader.MTmutex.Unlock()
	})
}

func makeFilesTestCharset(name string) *object.Object {
	cls := "java/nio/charset/Charset"
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable["name"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(name)}
	return obj
}

func makeFilesOptionObj(name string) *object.Object {
	cls := "java/nio/file/StandardOpenOption"
	obj := object.MakeEmptyObjectWithClassName(&cls)
	obj.FieldTable["name"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString(name)}
	return obj
}

func TestLoad_Nio_File_Files_NoTraps(t *testing.T) {
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)

	Load_Nio_File_Files()

	trapPtr := reflect.ValueOf(ghelpers.TrapFunction).Pointer()
	for sig, gm := range ghelpers.MethodSignatures {
		if reflect.ValueOf(gm.GFunction).Pointer() == trapPtr {
			t.Fatalf("Files signature %s still uses TrapFunction", sig)
		}
	}
}

func TestFiles_CopyStreams(t *testing.T) {
	globals.InitGlobals("test")
	dir := t.TempDir()

	// InputStream -> Path
	dst := filepath.Join(dir, "copied.txt")
	inCls := "java/io/ByteArrayInputStream"
	inObj := object.MakeEmptyObjectWithClassName(&inCls)
	inObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: bytes.NewReader([]byte("stream data"))}

	n := filesCopyInputStreamToPath([]interface{}{inObj, newPath(dst), object.Null})
	if n != int64(len("stream data")) {
		t.Fatalf("copy(InputStream, Path) expected %d, got %v", len("stream data"), n)
	}
	got, err := os.ReadFile(dst)
	if err != nil || string(got) != "stream data" {
		t.Fatalf("expected %q, got %q (err=%v)", "stream data", string(got), err)
	}

	// Copying again without REPLACE_EXISTING fails with IOException
	inObj2 := object.MakeEmptyObjectWithClassName(&inCls)
	inObj2.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: bytes.NewReader([]byte("new"))}
	if geb, ok := filesCopyInputStreamToPath([]interface{}{inObj2, newPath(dst), object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IOException {
		t.Fatalf("expected IOException without REPLACE_EXISTING, got %v", geb)
	}

	// With REPLACE_EXISTING succeeds
	opts := object.MakeArrayFromRawArray([]*object.Object{makeFilesOptionObj("REPLACE_EXISTING")})
	if n2 := filesCopyInputStreamToPath([]interface{}{inObj2, newPath(dst), opts}); n2 != int64(3) {
		t.Fatalf("expected 3 bytes copied with REPLACE_EXISTING, got %v", n2)
	}

	// Path -> OutputStream
	outBuf := new(bytes.Buffer)
	outCls := "java/io/OutputStream"
	outObj := object.MakeEmptyObjectWithClassName(&outCls)
	outObj.FieldTable["value"] = object.Field{Ftype: types.Ref, Fvalue: outBuf}
	if n3 := filesCopyPathToOutputStream([]interface{}{newPath(dst), outObj}); n3 != int64(3) {
		t.Fatalf("copy(Path, OutputStream) expected 3, got %v", n3)
	}
	if outBuf.String() != "new" {
		t.Fatalf("expected %q, got %q", "new", outBuf.String())
	}

	// Null errors
	if geb, ok := filesCopyInputStreamToPath([]interface{}{object.Null, newPath(dst), object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null InputStream, got %v", geb)
	}
	if geb, ok := filesCopyPathToOutputStream([]interface{}{newPath(dst), object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.NullPointerException {
		t.Fatalf("expected NPE for null OutputStream, got %v", geb)
	}
}

func TestFiles_Lines_List_Find_DirectoryStream(t *testing.T) {
	globals.InitGlobals("test")
	saved := ghelpers.MethodSignatures
	defer func() { ghelpers.MethodSignatures = saved }()
	ghelpers.MethodSignatures = make(map[string]ghelpers.GMeth)

	dir := t.TempDir()
	f1 := filepath.Join(dir, "a.txt")
	f2 := filepath.Join(dir, "b.log")
	sub := filepath.Join(dir, "sub")
	_ = os.Mkdir(sub, 0o755)
	f3 := filepath.Join(sub, "c.txt")

	_ = os.WriteFile(f1, []byte("line1\r\nline2\n"), 0o644)
	isoBytes, _ := ghelpers.EncodeStringWithCharset("café\nline2", "ISO-8859-1")
	_ = os.WriteFile(f2, isoBytes, 0o644)
	_ = os.WriteFile(f3, []byte("deep"), 0o644)

	// lines(Path)
	s1 := filesLines([]interface{}{newPath(f1)}).(*object.Object)
	elems1 := s1.FieldTable["elements"].Fvalue.([]interface{})
	if len(elems1) != 2 || object.GoStringFromStringObject(elems1[0].(*object.Object)) != "line1" {
		t.Fatalf("unexpected lines(Path): %v", elems1)
	}

	// lines(Path, Charset)
	s2 := filesLinesCharset([]interface{}{newPath(f2), makeFilesTestCharset("ISO-8859-1")}).(*object.Object)
	elems2 := s2.FieldTable["elements"].Fvalue.([]interface{})
	if len(elems2) != 2 || object.GoStringFromStringObject(elems2[0].(*object.Object)) != "café" {
		t.Fatalf("unexpected lines(Path, Charset): %v", elems2)
	}

	// list(Path)
	sList := filesList([]interface{}{newPath(dir)}).(*object.Object)
	listElems := sList.FieldTable["elements"].Fvalue.([]interface{})
	if len(listElems) != 3 {
		t.Fatalf("expected 3 entries from Files.list, got %d", len(listElems))
	}

	// newDirectoryStream(Path) & newDirectoryStream(Path, glob)
	dsAll := filesNewDirectoryStream([]interface{}{newPath(dir)}).(*object.Object)
	if len(dsAll.FieldTable["entries"].Fvalue.([]*object.Object)) != 3 {
		t.Fatalf("expected 3 entries in DirectoryStream")
	}
	dsGlob := filesNewDirectoryStreamGlob([]interface{}{newPath(dir), object.StringObjectFromGoString("*.{txt,log}")}).(*object.Object)
	if len(dsGlob.FieldTable["entries"].Fvalue.([]*object.Object)) != 2 {
		t.Fatalf("expected 2 entries matching *.{txt,log}")
	}
	if geb, ok := filesNewDirectoryStreamGlob([]interface{}{newPath(dir), object.StringObjectFromGoString("[invalid")}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.PatternSyntaxException {
		t.Fatalf("expected PatternSyntaxException for bad glob, got %v", geb)
	}

	// newDirectoryStream(Path, Filter) using registered G-function filter
	filterCls := "org/jacobin/test/TxtFilter"
	ghelpers.MethodSignatures[filterCls+".accept(Ljava/lang/Object;)Z"] = ghelpers.GMeth{
		ParamSlots: 1,
		GFunction: func(params []any) any {
			p, _ := pathToGoString(params[1])
			return boolToJava(filepath.Ext(p) == ".txt")
		},
	}
	filterObj := object.MakeEmptyObjectWithClassName(&filterCls)
	dsFilt := filesNewDirectoryStreamFilter([]interface{}{newPath(dir), filterObj}).(*object.Object)
	if len(dsFilt.FieldTable["entries"].Fvalue.([]*object.Object)) != 1 {
		t.Fatalf("expected 1 .txt entry from DirectoryStream.Filter")
	}

	// find(Path, maxDepth, BiPredicate, options)
	predCls := "org/jacobin/test/TxtBiPredicate"
	ghelpers.MethodSignatures[predCls+".test(Ljava/lang/Object;Ljava/lang/Object;)Z"] = ghelpers.GMeth{
		ParamSlots: 2,
		GFunction: func(params []any) any {
			p, _ := pathToGoString(params[1])
			return boolToJava(filepath.Ext(p) == ".txt")
		},
	}
	predObj := object.MakeEmptyObjectWithClassName(&predCls)
	sFind := filesFind([]interface{}{newPath(dir), int64(5), predObj, object.Null}).(*object.Object)
	findElems := sFind.FieldTable["elements"].Fvalue.([]interface{})
	if len(findElems) != 2 {
		t.Fatalf("expected 2 .txt files from Files.find, got %d", len(findElems))
	}
	// maxDepth = 1 should only see a.txt, not sub/c.txt
	sFindShallow := filesFind([]interface{}{newPath(dir), int64(1), predObj, object.Null}).(*object.Object)
	if len(sFindShallow.FieldTable["elements"].Fvalue.([]interface{})) != 1 {
		t.Fatalf("expected 1 .txt file at maxDepth=1")
	}
}

func TestFiles_Mismatch_And_CharsetReadWrite(t *testing.T) {
	globals.InitGlobals("test")
	dir := t.TempDir()

	f1 := filepath.Join(dir, "m1.txt")
	f2 := filepath.Join(dir, "m2.txt")
	f3 := filepath.Join(dir, "m3.txt")
	f4 := filepath.Join(dir, "m4.txt")

	_ = os.WriteFile(f1, []byte("abcdef"), 0o644)
	_ = os.WriteFile(f2, []byte("abcdef"), 0o644)
	_ = os.WriteFile(f3, []byte("abcXef"), 0o644)
	_ = os.WriteFile(f4, []byte("abc"), 0o644)

	if v := filesMismatch([]interface{}{newPath(f1), newPath(f1)}); v != int64(-1) {
		t.Fatalf("same file mismatch expected -1, got %v", v)
	}
	if v := filesMismatch([]interface{}{newPath(f1), newPath(f2)}); v != int64(-1) {
		t.Fatalf("identical files mismatch expected -1, got %v", v)
	}
	if v := filesMismatch([]interface{}{newPath(f1), newPath(f3)}); v != int64(3) {
		t.Fatalf("differing byte mismatch expected 3, got %v", v)
	}
	if v := filesMismatch([]interface{}{newPath(f1), newPath(f4)}); v != int64(3) {
		t.Fatalf("prefix file mismatch expected 3, got %v", v)
	}

	// writeString(Path, CharSequence, Charset, OpenOption...) + readString(Path, Charset) + readAllLines(Path, Charset)
	csUTF16 := makeFilesTestCharset("UTF-16BE")
	csFile := filepath.Join(dir, "utf16.txt")
	resPath := filesWriteStringCharset([]interface{}{newPath(csFile), object.StringObjectFromGoString("hi\nthere"), csUTF16, object.Null})
	if _, ok := resPath.(*object.Object); !ok {
		t.Fatalf("writeString(Charset) failed: %v", resPath)
	}
	readStr := filesReadStringCharset([]interface{}{newPath(csFile), csUTF16}).(*object.Object)
	if got := object.GoStringFromStringObject(readStr); got != "hi\nthere" {
		t.Fatalf("readString(Charset) expected %q, got %q", "hi\nthere", got)
	}
	linesObj := filesReadAllLinesCharset([]interface{}{newPath(csFile), csUTF16}).(*object.Object)
	lineArr := linesObj.FieldTable["value"].Fvalue.([]*object.Object)
	if len(lineArr) != 2 || object.GoStringFromStringObject(lineArr[1]) != "there" {
		t.Fatalf("readAllLines(Charset) unexpected: len=%d", len(lineArr))
	}
}

func TestFiles_BufferedReaderWriter_ByteChannel_Predicates_Probe(t *testing.T) {
	globals.InitGlobals("test")
	dir := t.TempDir()
	f := filepath.Join(dir, "sample.json")
	hidden := filepath.Join(dir, ".secret")
	_ = os.WriteFile(f, []byte(`{"a":1}`), 0o644)
	_ = os.WriteFile(hidden, []byte("h"), 0o644)

	// newBufferedReader / newBufferedReader(Charset)
	br := filesNewBufferedReader([]interface{}{newPath(f)}).(*object.Object)
	if cls := object.GoStringFromStringPoolIndex(br.KlassName); cls != "java/io/BufferedReader" {
		t.Fatalf("expected BufferedReader, got %s", cls)
	}
	_ = br.FieldTable[ghelpers.FileHandle].Fvalue.(*os.File).Close()

	brCS := filesNewBufferedReaderCharset([]interface{}{newPath(f), makeFilesTestCharset("UTF-8")}).(*object.Object)
	_ = brCS.FieldTable[ghelpers.FileHandle].Fvalue.(*os.File).Close()

	// newBufferedWriter / newBufferedWriter(Charset)
	wf := filepath.Join(dir, "out.txt")
	bw := filesNewBufferedWriter([]interface{}{newPath(wf), object.Null}).(*object.Object)
	if cls := object.GoStringFromStringPoolIndex(bw.KlassName); cls != "java/io/BufferedWriter" {
		t.Fatalf("expected BufferedWriter, got %s", cls)
	}
	_ = bw.FieldTable[ghelpers.FileHandle].Fvalue.(*os.File).Close()

	bwCS := filesNewBufferedWriterCharset([]interface{}{newPath(wf), makeFilesTestCharset("UTF-8"), object.Null}).(*object.Object)
	_ = bwCS.FieldTable[ghelpers.FileHandle].Fvalue.(*os.File).Close()

	// newByteChannel (options and Set)
	ch1 := filesNewByteChannelOptions([]interface{}{newPath(f), object.Null}).(*object.Object)
	if cls := object.GoStringFromStringPoolIndex(ch1.KlassName); cls != "java/nio/channels/SeekableByteChannel" {
		t.Fatalf("expected SeekableByteChannel, got %s", cls)
	}
	_ = ch1.FieldTable[ghelpers.FileHandle].Fvalue.(*os.File).Close()

	optSetCls := "java/util/HashSet"
	optSet := object.MakeEmptyObjectWithClassName(&optSetCls)
	optSet.FieldTable["entries"] = object.Field{Ftype: types.Ref, Fvalue: []*object.Object{makeFilesOptionObj("READ")}}
	ch2 := filesNewByteChannelSet([]interface{}{newPath(f), optSet, object.Null}).(*object.Object)
	_ = ch2.FieldTable[ghelpers.FileHandle].Fvalue.(*os.File).Close()

	// Predicates
	if filesIsReadable([]interface{}{newPath(f)}) != types.JavaBoolTrue {
		t.Fatalf("expected isReadable == true")
	}
	if filesIsWritable([]interface{}{newPath(f)}) != types.JavaBoolTrue {
		t.Fatalf("expected isWritable == true")
	}
	if filesIsHidden([]interface{}{newPath(hidden)}) != types.JavaBoolTrue {
		t.Fatalf("expected isHidden == true for .secret")
	}
	if filesIsHidden([]interface{}{newPath(f)}) != types.JavaBoolFalse {
		t.Fatalf("expected isHidden == false for sample.json")
	}
	if runtime.GOOS != "windows" {
		if filesIsExecutable([]interface{}{newPath(f)}) != types.JavaBoolFalse {
			t.Fatalf("expected isExecutable == false for 0644 file")
		}
	}

	// probeContentType
	ct := filesProbeContentType([]interface{}{newPath(f)}).(*object.Object)
	if got := object.GoStringFromStringObject(ct); got != "application/json" {
		t.Fatalf("expected application/json, got %q", got)
	}
}

func TestFiles_Attributes_FileStore_Time_Owner_Posix(t *testing.T) {
	globals.InitGlobals("test")
	dir := t.TempDir()
	f := filepath.Join(dir, "attrs.txt")
	_ = os.WriteFile(f, []byte("12345"), 0o640)

	// getFileStore
	fsObj := filesGetFileStore([]interface{}{newPath(f)}).(*object.Object)
	if cls := object.GoStringFromStringPoolIndex(fsObj.KlassName); cls != "java/nio/file/FileStore" {
		t.Fatalf("expected FileStore, got %s", cls)
	}

	// setLastModifiedTime + getLastModifiedTime
	targetTime := time.Date(2025, 6, 15, 12, 0, 0, 0, time.UTC)
	ftIn := newFileTime(targetTime)
	if res := filesSetLastModifiedTime([]interface{}{newPath(f), ftIn}); res == nil {
		t.Fatalf("setLastModifiedTime returned nil")
	}
	ftOut := filesGetLastModifiedTime([]interface{}{newPath(f), object.Null}).(*object.Object)
	sec, _, _ := fileTimeToSecondsAndNanos(ftOut)
	if sec != targetTime.Unix() {
		t.Fatalf("expected mtime sec %d, got %d", targetTime.Unix(), sec)
	}

	// getOwner + setOwner
	ownerObj := filesGetOwner([]interface{}{newPath(f), object.Null}).(*object.Object)
	if cls := object.GoStringFromStringPoolIndex(ownerObj.KlassName); cls != "java/nio/file/attribute/UserPrincipal" {
		t.Fatalf("expected UserPrincipal, got %s", cls)
	}
	if res := filesSetOwner([]interface{}{newPath(f), ownerObj}); res == nil {
		t.Fatalf("setOwner returned nil")
	}

	// getPosixFilePermissions + setPosixFilePermissions
	permsObj := filesGetPosixFilePermissions([]interface{}{newPath(f), object.Null}).(*object.Object)
	if len(permsObj.FieldTable["entries"].Fvalue.([]*object.Object)) == 0 {
		t.Fatalf("expected non-empty posix permissions set")
	}
	if runtime.GOOS != "windows" {
		newPermSet := makePosixPermissionSet(0o755)
		if res := filesSetPosixFilePermissions([]interface{}{newPath(f), newPermSet}); res == nil {
			t.Fatalf("setPosixFilePermissions failed")
		}
		if filesIsExecutable([]interface{}{newPath(f)}) != types.JavaBoolTrue {
			t.Fatalf("expected executable after chmod 0755")
		}
	}

	// readAttributes(Class)
	clsCls := "java/lang/Class"
	bfaClass := object.MakeEmptyObjectWithClassName(&clsCls)
	bfaObj := filesReadAttributesClass([]interface{}{newPath(f), bfaClass, object.Null}).(*object.Object)
	if bfaSize([]interface{}{bfaObj}) != int64(5) {
		t.Fatalf("expected BasicFileAttributes.size() == 5")
	}

	// readAttributes(String)
	attrMap := filesReadAttributesMap([]interface{}{newPath(f), object.StringObjectFromGoString("basic:size,isRegularFile"), object.Null}).(*object.Object)
	hm := attrMap.FieldTable["map"].Fvalue.(types.DefHashMap)
	if len(hm) != 2 {
		t.Fatalf("expected 2 entries in attribute map, got %d", len(hm))
	}

	// getAttribute + setAttribute
	sizeAttr := filesGetAttribute([]interface{}{newPath(f), object.StringObjectFromGoString("basic:size"), object.Null}).(*object.Object)
	if sizeAttr.FieldTable["value"].Fvalue.(int64) != 5 {
		t.Fatalf("expected boxed size 5, got %v", sizeAttr.FieldTable["value"].Fvalue)
	}
	if geb, ok := filesGetAttribute([]interface{}{newPath(f), object.StringObjectFromGoString("noSuchAttr"), object.Null}).(*ghelpers.GErrBlk); !ok || geb.ExceptionType != excNames.IllegalArgumentException {
		t.Fatalf("expected IllegalArgumentException for unknown attribute, got %v", geb)
	}
	if res := filesSetAttribute([]interface{}{newPath(f), object.StringObjectFromGoString("basic:lastModifiedTime"), ftIn, object.Null}); res == nil {
		t.Fatalf("setAttribute(lastModifiedTime) failed")
	}

	// getFileAttributeView
	viewClassObj := object.MakeEmptyObjectWithClassName(&clsCls)
	viewClassObj.FieldTable["name"] = object.Field{Ftype: types.StringClassRef, Fvalue: object.StringObjectFromGoString("java.nio.file.attribute.BasicFileAttributeView")}
	viewObj := filesGetFileAttributeView([]interface{}{newPath(f), viewClassObj, object.Null}).(*object.Object)
	if cls := object.GoStringFromStringPoolIndex(viewObj.KlassName); cls != "java/nio/file/attribute/BasicFileAttributeView" {
		t.Fatalf("expected BasicFileAttributeView, got %s", cls)
	}
}
